package p26

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p25"
	"math"
	"unsafe"
)

func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, w, P, Q, R, x, S, y, T, z, A, U, e, B, C int32
	var V, W, o, X, p, D, Y, Z, g, aa, ab, ac, d, ad, q, ae int32
	var E, af, F, ag, ah, G, H, r, c, h, I, i, ai, j, J, K int32
	var aj, ak, s, L, al, am, k, f, an, t, ao, N, ap, l, aq, ar int32
	var u, as, at int32
	var n int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
i:
	u = 0
e:
	m.StepsLeft = b
	return u
b:
	m.StepsLeft = b
	return -1
j:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if w != 0 {
		x = w
		goto k
	}
	m.StepsLeft = b - 1
	P = Fn320(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		u = -1
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	x = R
k:
	if x&255 == 1 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = S
m:
	if D != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	g = m.T0[Z].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	switch g + 1 {
	case 0:
		u = g
		goto e
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	ab = Fn5419(m, 1, g, 32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	d = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	q = Fn325(m, l0, ad+d, g-d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < q {
		d = q + d
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	k = d
	f = E
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if k != 0 {
		N = f
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	t = Fn5417(m, an, 32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	N = t
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = N + ap
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l))) = n
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	goto i
a:
	m.StepsLeft = b
	return 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto b
	}
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(T)
	z = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if -1 < z {
		A = z
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8
	A = -1
q:
	U = m.G0
	e = U - 32
	m.G0 = e
	m.StepsLeft = b - 1
	B = Fn6952(m, A, e+8)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		o = B
		goto d
	}
	C = 59
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V != 2 {
		o = C
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if W&36 != 0 {
		o = C
		goto d
	}
	p = 1
r:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 37
	D = p
	goto m
d:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	p = X
	goto r
f:
	F = 4096
	m.StepsLeft = b - 1
	ag = Fn5405(m, F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = 0
	H = F
	r = ag
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	c = G
	h = H
	I = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	i = Fn325(m, l0, I+c, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i < 1 {
		goto g
	}
	j = i + c
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = h - i
	if K != 0 {
		c = j
		h = K
		I = J
		goto t
	}
	m.StepsLeft = b - 1
	aj = Fn5421(m, J, j, 2, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = j
	H = j
	r = aj
	goto s
o:
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	if i < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		k = c
		f = s
		goto c
	}
	if 31 < uint32(h) {
		k = c
		f = s
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn5421(m, s, c, 1, 32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = am
	f = L
	goto c
	goto g
}
func Fn483(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, e, p, q, r, s, t, u, v int32
	var w, d, x, y, z, A, B, C, D, E, F, G, H, I, J, c int32
	var K, L, f, N int32
	var O, P, Q, R, S, T int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, _consts[4])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[5])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, _consts[6])) = l
	m.StepsLeft = b - 1
	Fn97(m, 11164580)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, _consts[7])) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, _consts[8])) = P
	m.StepsLeft = b - 1
	Fn97(m, 11164616)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, _consts[9])) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, _consts[10])) = R
	e = 11164596
	m.StepsLeft = b - 1
	Fn316(m, e, 87, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn313(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[11])) = r
	S = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, _consts[12])) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, _consts[13])) = T
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, _consts[14])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[15])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, _consts[16])) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn4879(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if d == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, _consts[18])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, _consts[19])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, _consts[17])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, _consts[20])) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[22])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[23])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, _consts[24])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, _consts[25])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, _consts[27])) = J
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	f = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, d, E, g, h, F, k, l, G, H, I, n, J, K, o int32
	var p, q, L, N, O, c, P, Q, i, r, R, S, s, T, U, V int32
	var W, f, X, t, Y, Z, aa, ab, e, u, v, w, ac, x, y, ad int32
	var ae, j, z, af, A, B int32
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	m.StepsLeft = b - 1
	d = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	h = Fn5420(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	l = h + 16
	if g == k {
		goto f
	}
	base.MemoryCopy(m, l, d+16, g)
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L == 6 {
		c = p
		goto g
	}
	m.StepsLeft = b - 1
	Fn5114(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = O
g:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = Q + q
	r = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto c
	}
	s = i&-8 + 24
	if r&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn5423(m, c, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X & -513
	j = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = af + 1
	if A == 0 {
		goto j
	}
	B = 16
	base.MemoryCopy(m, j+q+B, z+B, A)
j:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto k
	}
	o = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto b
k:
	o = 6
	goto l
c:
	t = i&-8 + 24
	if r&1 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Y = Fn5420(m, t)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	u = 150
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	w = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac + w
	if x == v {
		goto o
	}
	y = 16
	base.MemoryCopy(m, e+y, c+y, x)
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		j = e
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + -1
	j = e
	goto d
h:
	m.StepsLeft = b - 1
	V = Fn5417(m, c, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
	goto i
m:
	m.StepsLeft = b - 1
	aa = Fn5415(m, t)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
	u = 22
	goto n
}
func Fn724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, al, d, c, am, B, C, D, r, i, l, an, j, ao, E, F int32
	var G, H, ap, aq, ar, as, at, au, av, I, f, J, K, s, L, n int32
	var N, O, aw, ax, g, P, Q, t, R, o, S, T, ay, az, h, U int32
	var V, u, W, p, X, Y, aA, aB, e, Z, aa, v, aC, w, ab, aD int32
	var aE, aF, aG, aH, x, aI, aJ, y, ac, ad, aK, aL, aM, ae, af, z int32
	var ag, q, ah, ai, aN, aO, aj, aP, k int32
	var ak int64
	A = 0
	al = m.G0
	d = al - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = am
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l0
	C = 0
	if c+8 != l0 {
		k = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if D <= r {
		k = C
		goto b
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	l = d + 24
	an = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	j = Fn714(m, c, an+r, D-r, i, i)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if E == j {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F != 0 {
		goto l
	}
	G = l
m:
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
k:
	H = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, d+24, d+16, d+12, H)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	av = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(av) < uint32(at+au) {
		goto n
	}
	I = ar
o:
	switch I {
	case 0:
		goto c
	case 1:
		goto p
	case 2:
		goto q
	default:
		k = i
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return k
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	G = F
	goto m
r:
	aj = 0
	m.StepsLeft = b - 1
	Fn6840(m, aj, 2, 8516595, aj)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = -1
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		k = i
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(Z-aa) < uint32(v) {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	y = v
	ac = aa
	ad = aC
u:
	if y == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ad+ac, aK, y)
v:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL + aM
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	q = af
d:
	if q != 0 {
		ai = q
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto y
	}
	ai = ah
x:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aN
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn717(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto s
p:
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		k = i
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	p = V
e:
	if p != 0 {
		Y = p
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if X == 0 {
		goto C
	}
	Y = X
B:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aA
C:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	Fn717(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if f == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	n = K
g:
	if n != 0 {
		O = n
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if N == 0 {
		goto F
	}
	O = N
E:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aw
F:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn717(m, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
n:
	I = H
	goto o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P == 0 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	o = Q
h:
	if o != 0 {
		T = o
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if S == 0 {
		goto I
	}
	T = S
H:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ay
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Fn717(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
D:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L == 0 {
		n = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	n = s
	goto g
G:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		o = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	o = t
	goto h
A:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		p = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	p = u
	goto e
t:
	w = v + Z
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = w
	ab = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aD&1 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aE = Fn5423(m, ab, w)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	x = aE
K:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = aJ
	ac = aI
	ad = x
	goto u
J:
	m.StepsLeft = b - 1
	aG = Fn5417(m, ab, w)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	x = aG
	goto K
w:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag == 0 {
		q = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	q = z
	goto d
}
func Fn781(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, c, j, J, K, L, N, e, t, k, O, f int32
	var l, n, u, v, o, P, Q, R, S, g, w, p, x, y, q, T int32
	var U, V, W, r, z, s, X, Y, Z, aa, A, ab, ac int32
	var ad, B, C, h, d, ae, D, af, E int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i == F {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = G
f:
	switch c + -43 {
	case 0, 2:
		goto g
	default:
	}
	f = c
	l = 0
	n = c + -58
d:
	if uint32(n) < 4294967286 {
		goto b
	}
	if 9 < uint32(f+-48) {
		d = 0
		goto c
	}
	u = f
	v = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o == P {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g = Q
j:
	w = -48
	p = u + v*10 + w
	x = g + w
	if 9 < uint32(x) {
		goto k
	}
	if p < 214748364 {
		u = g
		v = p
		goto h
	}
k:
	B = base.I64_extend_i32_s(p)
	if 9 < uint32(x) {
		d = B
		goto c
	}
	y = g
	C = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q == T {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = U
n:
	h = base.I64_extend_i32_u(y) + C*10 + -48
	z = r + -48
	if 9 < uint32(z) {
		goto o
	}
	if h < 92233720368547758 {
		y = r
		C = h
		goto l
	}
o:
	if 9 < uint32(z) {
		d = h
		goto c
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s == X {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	A = Y
r:
	if uint32(A+-48) < 10 {
		goto p
	}
	d = h
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ae < 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab + -1
s:
	if l != 0 {
		goto t
	}
	D = d
u:
	E = D
v:
	m.StepsLeft = b
	return E
e:
	m.StepsLeft = b - 1
	H = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = H
		goto f
	}
a:
	m.StepsLeft = b
	return 0
b:
	af = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if af < 0 {
		E = int64(-9223372036854775807 - 1)
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac + -1
	m.StepsLeft = b
	return int64(-9223372036854775807 - 1)
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j == J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = K
x:
	t = base.B2i32(c == 45)
	k = e + -58
	if l1 == 0 {
		f = e
		l = t
		n = k
		goto d
	}
	if 4294967285 < uint32(k) {
		f = e
		l = t
		n = k
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ad < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + -1
	goto b
w:
	m.StepsLeft = b - 1
	L = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto x
i:
	m.StepsLeft = b - 1
	R = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto j
m:
	m.StepsLeft = b - 1
	V = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = V
	goto n
q:
	m.StepsLeft = b - 1
	Z = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = Z
	goto r
t:
	D = 0 - d
	goto u
}
func Fn886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, n, o, p, R, h, i, S, T, q, U, V, r, j, W int32
	var X, s, t, u, Y, Z, v, w, x, y, z, A, B, aa, k, ab int32
	var ac, l, ad, d, ae, C, af, f, ag, ah, D, ai, E, F, e, aj int32
	var G, ak, al, am, an, ao, ap, g, H, I, J, aq, ar, as, K, at int32
	var au, av, aw, L, N, O, ax, P int64
	Q = m.G0
	c = Q - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = -3
	if uint32(o) < uint32(n+o) {
		goto f
	}
	p = 1
	m.StepsLeft = b - 1
	Fn3420(m, p, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	y = p
	z = h
	A = h
	B = h
g:
	m.StepsLeft = b - 1
	Fn3421(m, y, A, 0, z, B)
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
c:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	k = 0
	goto c
f:
	i = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 6 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
k:
	r = 1
	if n == r {
		k = r
		goto c
	}
	j = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch W + -1 {
	case 0:
		s = 0
		t = 1
		goto d
	default:
	case 3:
		goto l
	}
	u = 2
	m.StepsLeft = b - 1
	Y = Fn3446(m, j, c, u)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto i
	}
	v = 1
	w = u
	x = j
m:
	y = 9
	z = v
	A = w
	B = x
	goto g
a:
	m.StepsLeft = b
	return
j:
	q = 1
	m.StepsLeft = b - 1
	U = Fn3453(m, i, c+12, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	v = 4
	w = q
	x = i
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	k = t
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	s = X
	t = 0
	goto d
h:
	m.StepsLeft = b - 1
	l = Fn873(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn643(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l
	if k != 0 {
		goto n
	}
	au = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	N = au
o:
	m.StepsLeft = b - 1
	Fn608(m, d, N)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	if E != 0 {
		F = E
		goto p
	}
	F = 9004296
p:
	m.StepsLeft = b - 1
	e = Fn786(m, D+16, ai, c+4, F, 178)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	Fn653(m, G)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn644(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn644(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	C = 0
	af = m.G0
	f = af - 16
	m.G0 = f
	m.StepsLeft = b - 1
	ag = Fn6931(m, f, C)
	a = m.M
	b = m.StepsLeft
	if ag == C {
		goto r
	}
	m.StepsLeft = b - 1
	av = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	L = av
s:
	m.G0 = f + 16
	N = L
	goto o
r:
	aw = *(*int64)(unsafe.Add(a, uint32(f)))
	L = aw
	goto s
q:
	m.StepsLeft = b - 1
	Fn810(m, e, d, 2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn642(m, e, l)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = c + 8
	O = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if 18446744069414584319 < uint64(O+-2147483648) {
		goto t
	}
	H = 0
	if g == H {
		I = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	J = 0
u:
	m.StepsLeft = b - 1
	Fn644(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn644(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if as == 0 {
		goto v
	}
	K = 0
	m.StepsLeft = b - 1
	Fn6840(m, K, 2, 8443261, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	J = I
	goto u
t:
	if g == 0 {
		P = O
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ax = *(*int64)(unsafe.Add(a, uint32(e)+176))
	P = ax
w:
	I = base.I32_wrap_i64(P)
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, c, x, y, j, z, A, B, C, k, D, l, E, n, F int32
	var G, H, I, J, K, L, o, p, e, N, g, O, P, Q, q, R int32
	var r, S, T, f, U, s, h, V, W, X, t, Y, u, Z, aa, v int32
	var ab, d int32
	_, _, _ = B, P, W
	i = 0
	w = m.G0
	c = w - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	m.StepsLeft = b - 1
	Fn822(m, l2, l3, c+60, c+56, c+52, c+48, c+44)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if j < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	B = Fn3405(m, A, z, 8559832, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn644(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn644(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn648(m, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn653(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	if o < j {
		d = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	g = 0
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	P = Fn3405(m, O, g, 8459687, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		d = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	r = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		d = g
		goto b
	}
	if q&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	d = g
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	goto c
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + s
	h = 0
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	W = Fn3405(m, V, h, 8459631, c+s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t&64 != 0 {
		d = h
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		d = h
		goto b
	}
	if t&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	d = h
	goto b
h:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn642(m, p, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn642(m, v, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	d = 1
	goto b
j:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = h
	goto b
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var u, v, w, k, a, x, i, g, y, z, l, A, I, J, K, L int32
	var N, O, d, B, n, o, e, p, f, q, r, h, C, s, j, D int32
	var E, P, F, G int32
	var t, H float64
	u = l0 + 16
	v = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	w = u + v
	k = v
	a = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(a) {
		goto c
	}
	x = int32(*(*int8)(unsafe.Add(c, uint32(a))))
	if x == 32 {
		goto j
	}
	if uint32(x+-14) <= 4294967290 {
		goto c
	}
j:
	k = k + -1
	a = a + 1
	goto i
c:
	i = k
	g = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(a) {
		goto k
	}
	y = -1
	z = i + y
	l = g + y
	A = int32(*(*int8)(unsafe.Add(c, uint32(l))))
	if A == 32 {
		i = z
		g = l
		goto d
	}
	if 4294967290 < uint32(A+-14) {
		i = z
		g = l
		goto d
	}
k:
	if i < 2 {
		d = a
		goto a
	}
	if l1 == 2 {
		goto l
	}
	if l1 == 8 {
		goto m
	}
	if l1 != 16 {
		d = a
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if I != 48 {
		d = a
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if J|32 != 120 {
		d = a
		goto a
	}
	d = a + 2
a:
	B = 2147483647
	n = base.I32_div_s(B, l1)
	o = 0
	e = d
	p = o
	f = o
	t = float64(0)
	q = o
	r = 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(e) {
		goto n
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	C = h + -48
	if uint32(C&255) < 10 {
		s = C
		goto e
	}
	if 25 < uint32((h+-65)&255) {
		goto o
	}
	s = h + -55
e:
	j = s & 255
	if l1 <= j {
		goto f
	}
	if r&1 == 0 {
		H = t
		goto g
	}
	if f < n {
		goto p
	}
	if f != n {
		goto h
	}
	if uint32(n*l1^B) < uint32(j) {
		goto h
	}
p:
	D = 1
	e = e + D
	f = f*l1 + j
	q = 0
	r = D
	goto b
l:
	N = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if N != 48 {
		d = a
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if O|32 != 98 {
		d = a
		goto a
	}
	d = a + 2
	goto a
m:
	K = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if K != 48 {
		d = a
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if L|32 != 111 {
		d = a
		goto a
	}
	d = a + 2
	goto a
f:
	G = 1
	e = e + G
	p = p + G
	goto b
n:
	if p < 1 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8505628, 0)
	c = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto r
	}
q:
	if q&1 == 0 {
		goto s
	}
	*(*float64)(unsafe.Add(c, uint32(l2))) = t
	F = 5
t:
	*(*int32)(unsafe.Add(c, uint32(l2)+8)) = F
	m.StepsLeft = b
	return
o:
	if 25 < uint32((h+-97)&255) {
		goto f
	}
	s = h + -87
	goto e
g:
	E = 1
	e = e + E
	t = base.F64_add(base.F64_mul(H, base.F64_convert_i32_u(l1)), base.F64_convert_i32_u(j))
	q = E
	r = 0
	goto b
h:
	H = base.F64_convert_i32_u(f)
	goto g
r:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	F = 4
	goto t
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, al, c, A, B, C, am, D, o, an, E, F, ao, ap, G, H int32
	var I, J, aq, ar, p, as, K, f, at, L, au, av, aw, N, d, ax int32
	var ay, az, aA, aB, aC, aD, aE, g, h, aF, O, P, q, r, Q, R int32
	var aG, aH, S, i, T, j, U, aI, V, W, aJ, e, X, aK, aL, s int32
	var t, aM, Y, u, Z, k, l, aN, aa, aO, aP, ab, v, ac, w, x int32
	var aQ, ad, aR, y, aS, aT, aU, aV, aW, aX, ae, af, ag, aY, ah, ai int32
	var aj, aZ, a0, a1, a2, ak, n, a3 int32
	_ = aK
	z = 0
	al = m.G0
	c = al - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = -3
	if uint32(B) < uint32(A+B) {
		goto k
	}
	C = 1
	m.StepsLeft = b - 1
	Fn3420(m, C, 2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	G = C
	H = D
	I = D
l:
	J = 0
	m.StepsLeft = b - 1
	Fn3421(m, G, I, J, J, H)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	f = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch at + -7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af != 10 {
		ah = f
		ai = af
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	ai = aY
p:
	aj = ai & 255
	switch aj {
	case 0:
		ak = 8464064
		goto g
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	a2 = Fn3416(m, aj)
	a = m.M
	b = m.StepsLeft
	n = a2
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8457086, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
h:
	if uint32(p) < 2 {
		K = p
		goto f
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8530857, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = ar
	goto h
k:
	if A == 1 {
		K = z
		goto f
	}
	o = l0 + 64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an != 4 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	p = E
	goto h
a:
	m.StepsLeft = b
	return
u:
	F = 2
	m.StepsLeft = b - 1
	ao = Fn3446(m, o, c+28, F)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto t
	}
	G = 9
	H = o
	I = F
	goto l
n:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if ay == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+76))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	if aD != 0 {
		goto b
	}
v:
	aE = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	if g == h {
		V = g
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aF&1 == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if O != 0 {
		goto y
	}
	U = 0
z:
	if U == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = aI
w:
	W = V + 40
	aJ = *(*int32)(unsafe.Add(a, _consts[34]))
	e = *(*int32)(unsafe.Add(a, uint32(aJ)+300))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X != 0 {
		s = X
		goto A
	}
	m.StepsLeft = b - 1
	aK = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = aL
A:
	t = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(t+(aM|s)<<2)))
	if Y == -1 {
		goto i
	}
	u = t + Y
	Z = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Z == e {
		w = u
		goto j
	}
	k = u
	l = Z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aN != s {
		goto e
	}
	if l == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aO {
		goto e
	}
	m.StepsLeft = b - 1
	aP = Fn7207(m, l+16, e+16, aa)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		w = k
		goto j
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ab == -1 {
		goto i
	}
	v = t + ab
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ac != e {
		k = v
		l = ac
		goto B
	}
	w = v
j:
	x = w
C:
	if x == 0 {
		ad = aE
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = aQ
D:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 0
	m.StepsLeft = b - 1
	Fn4818(m, ad, d, aR, c+8, y, y, y)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch aT {
	case 0:
		goto b
	default:
	case 4:
		goto E
	}
	m.StepsLeft = b - 1
	aV = Fn5109(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = aV
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if K != 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)+24))
	N = au
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
G:
	m.StepsLeft = b - 1
	av = Fn1193(m, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = av
	goto H
c:
	U = j
	goto z
x:
	S = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(i == h)
	if i == h {
		j = T
		goto c
	}
	if i != 0 {
		S = i
		goto I
	}
	j = T
	goto c
y:
	P = O + 1
	q = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = P + -1
	Q = 0
	R = base.B2i32(r != Q)
	if r == Q {
		j = R
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+q)))
	if aH != h {
		P = r
		q = q + 4
		goto J
	}
	j = R
	goto c
i:
	x = 0
	goto C
E:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = aU
	goto F
g:
	n = ak
	goto d
r:
	ak = 8477836
	goto g
q:
	n = 8481809
	goto d
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	n = a1 + 16
	goto d
}
func Fn1225(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, b, d, E, F, l, n, o, e, G, H, p, q, I, J, f int32
	var K, r, L, N, O, g, h, P, Q, s, t, u, i, R, S, v int32
	var w, T, U, V, W, X, Y, Z, j, x, y, z, A, aa, ab, ac int32
	var ad, k, B, C int32
	_, _ = I, T
	D = m.G0
	b = D - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = E
	o = 4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	q = 4
f:
	*(*int32)(unsafe.Add(a, _consts[35])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, _consts[36])) = b + 16
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	m.StepsLeft = c - 1
	I = Fn4816(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f&254 != 2 {
		A = f
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if K != 0 {
		g = f
		goto g
	}
	r = 0
	m.StepsLeft = c - 1
	Fn6840(m, r, 8192, 8448440, r)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = O
g:
	if g&255 != 2 {
		A = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = 4
	u = P
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	w = 4
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	m.StepsLeft = c - 1
	T = Fn4816(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if V != 4 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	j = W
m:
	x = -1
	if x < j {
		goto n
	}
	y = 1
o:
	if j != 0 {
		goto p
	}
	z = 0
q:
	C = z
r:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto s
	}
	l = 262
t:
	n = d
	o = l
	goto d
s:
	l = 6
	goto t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto u
	}
	p = 262
v:
	q = p
	goto f
u:
	p = 6
	goto v
a:
	m.StepsLeft = c
	return 0
b:
	if A&255 != 4 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	k = aa
x:
	B = 0
	C = base.B2i32(B < k) - base.B2i32(k < B)
	goto r
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&64 != 0 {
		goto y
	}
	s = 262
z:
	t = s
	u = h
	goto i
y:
	s = 6
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S&64 != 0 {
		goto A
	}
	v = 262
B:
	w = v
	goto k
A:
	v = 6
	goto B
l:
	m.StepsLeft = c - 1
	X = Fn5109(m, b, 0)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = X
	goto m
n:
	y = x
	goto o
p:
	z = y
	goto q
w:
	m.StepsLeft = c - 1
	ab = Fn5109(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = ab
	goto x
}
func Fn1443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, c, C, au, D, v, av, aw, E, ax, ay, w, az, aA, F int32
	var aB, aC, aD, G, H, I, aE, aF, J, K, e, L, x, g, h, N int32
	var O, P, Q, R, f, S, T, aG, i, U, V, y, z, W, X, Y int32
	var aH, Z, aI, d, n, o, A, aa, s, ab, aJ, aK, aL, aM, aN, j int32
	var aO, k, ac, ad, ae, af, t, u, l, aP, p, aQ, ag, ah, aR, q int32
	var r, aS, ai, aj, aT, ak, al, am, an, ao, ap, aq, ar, as, aU int32
	B = 0
	at = m.G0
	c = at - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C&-2 == 2 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 0
	ap = 1
	aq = D
	ar = B
	as = D
i:
	m.StepsLeft = b - 1
	Fn3421(m, ap, ar, 0, aq, as)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	v = l0 + 48
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if av != 6 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
k:
	w = l0 + 64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if az != 6 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
m:
	if C == 2 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aD + -2 {
	case 0:
		goto n
	case 1:
		G = 1
		goto e
	default:
	}
	H = 3
	I = l0 + 80
	m.StepsLeft = b - 1
	aE = Fn3443(m, I, c+7, H)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	am = 2
	an = H
	ao = I
o:
	ap = 9
	aq = am
	ar = an
	as = ao
	goto i
a:
	m.StepsLeft = b
	return
f:
	am = 4
	an = ak
	ao = al
	goto o
j:
	E = 1
	m.StepsLeft = b - 1
	ax = Fn3453(m, v, c+12, E)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		ak = E
		al = v
		goto f
	}
	goto k
l:
	F = 2
	m.StepsLeft = b - 1
	aB = Fn3453(m, w, c+8, F)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		ak = F
		al = w
		goto f
	}
	goto m
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = 16
	e = J + K
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = L + K
	g = *(*int32)(unsafe.Add(a, uint32(J)+12))
	h = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if h == 0 {
		t = e
		goto d
	}
	if uint32(h) <= uint32(g) {
		goto p
	}
	t = 0
d:
	u = t
q:
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(G)
	goto c
n:
	G = 0
	goto e
r:
	l = u - e
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aP != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	p = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ah = p + 16
	if l == ag {
		goto t
	}
	base.MemoryCopy(m, ah, e, l)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+l))) = uint8(aR)
	goto b
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[39]))))
	P = base.I32_extend8_s(O)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[40]))))
	R = base.I32_extend8_s(Q)
	m.StepsLeft = b - 1
	f = Fn7206(m, e, R, g)
	a = m.M
	b = m.StepsLeft
	if Q == O {
		i = 0
		goto u
	}
	if f != 0 {
		goto v
	}
	S = g
w:
	if h == 1 {
		goto x
	}
	T = g
y:
	m.StepsLeft = b - 1
	aG = Fn7206(m, e, P, T)
	a = m.M
	b = m.StepsLeft
	i = aG
u:
	if uint32(f) < uint32(i) {
		goto z
	}
	U = i
A:
	if f != 0 {
		goto B
	}
	V = i
C:
	if i != 0 {
		goto D
	}
	y = f
E:
	if h == 1 {
		af = y
		goto g
	}
	z = e + g - h
	W = h + -1
	X = x + W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[40]))))
	Z = 255
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[39]))))
	d = y
	n = i
	o = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if d == A {
		t = A
		goto d
	}
	if uint32(z) < uint32(d) {
		t = A
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+W))))
	if aH&Z == aa {
		goto G
	}
	if aI&Z != aa {
		goto H
	}
G:
	s = 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = x + s
	if uint32(X) <= uint32(ab) {
		af = d
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[40]))))
	if aK == aM {
		s = s + 1
		goto I
	}
H:
	if o != d {
		j = o
		goto J
	}
	m.StepsLeft = b - 1
	aN = Fn7206(m, o+1, R, z-o)
	a = m.M
	b = m.StepsLeft
	j = aN
J:
	if n != d {
		k = n
		goto K
	}
	m.StepsLeft = b - 1
	aO = Fn7206(m, n+1, P, z-n)
	a = m.M
	b = m.StepsLeft
	k = aO
K:
	if uint32(j) < uint32(k) {
		goto L
	}
	ac = k
M:
	if j != 0 {
		goto N
	}
	ad = k
O:
	if k != 0 {
		goto P
	}
	ae = j
Q:
	d = ae
	n = k
	o = j
	goto F
v:
	S = f - e
	goto w
x:
	T = S
	goto y
z:
	U = f
	goto A
B:
	V = U
	goto C
D:
	y = V
	goto E
g:
	u = af
	goto q
L:
	ac = j
	goto M
N:
	ad = ac
	goto O
P:
	ae = ad
	goto Q
s:
	q = g - l
	m.StepsLeft = b - 1
	r = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aj = r + 16
	if q == ai {
		goto R
	}
	base.MemoryCopy(m, aj, u, q)
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+q))) = uint8(aT)
	goto b
}
func Fn1460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, N, c, o, O, p, i, P, Q, q, R, S, j, T, U, r int32
	var V, W, X, s, t, u, Y, Z, v, k, aa, ab, w, l, x, y int32
	var ac, h, d, ad, e, ae, z, A, af, f, g, ag, B, C, ah, D int32
	var E, F, G, H, I, J, K, L, ai int32
	n = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 == 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	I = 1
	J = p
	K = n
	L = p
g:
	m.StepsLeft = b - 1
	Fn3421(m, I, K, 0, J, L)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	i = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
i:
	j = l0 + 64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 6 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
k:
	if o == 2 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch X + -2 {
	case 0:
		goto l
	case 1:
		s = 1
		goto d
	default:
	}
	t = 3
	u = l0 + 80
	m.StepsLeft = b - 1
	Y = Fn3443(m, u, c+7, t)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
	F = 2
	G = t
	H = u
m:
	I = 9
	J = F
	K = G
	L = H
	goto g
a:
	m.StepsLeft = b
	return
e:
	F = 4
	G = D
	H = E
	goto m
h:
	q = 1
	m.StepsLeft = b - 1
	R = Fn3453(m, i, c+12, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		D = q
		E = i
		goto e
	}
	goto i
j:
	r = 2
	m.StepsLeft = b - 1
	V = Fn3453(m, j, c+8, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		D = r
		E = j
		goto e
	}
	goto k
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = v + 16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto o
	}
	h = 0
p:
	if h != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(s)
	goto c
l:
	s = 0
	goto d
q:
	d = h - k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if ad != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = e + 16
	if d == z {
		goto s
	}
	base.MemoryCopy(m, A, k, d)
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(A+d))) = uint8(af)
	goto b
t:
	h = y
	goto p
o:
	x = l + -1
	y = x + k
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ac != ab&255 {
		l = x
		goto n
	}
	goto t
r:
	f = w - d
	m.StepsLeft = b - 1
	g = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if f == B {
		goto u
	}
	base.MemoryCopy(m, C, h, f)
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(ah)
	goto b
}
func Fn1467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, s, G, t, H, k, l, I, u, v, J, K, w, x, y int32
	var z, L, N, n, i, O, c, P, Q, A, o, e, j, p, B, R int32
	var g, S, T, h, U, V, f, W, C, D, X, Y, q, Z, r, E int32
	F = m.G0
	d = F - 16
	m.G0 = d
	s = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == s {
		goto g
	}
	t = 1
	m.StepsLeft = b - 1
	Fn3420(m, t, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	w = k
	x = s
	y = k
	z = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, x, w, 0, z, y)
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
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if i != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = N
	goto c
g:
	l = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	n = u
	goto c
a:
	m.StepsLeft = b
	return
k:
	v = 1
	m.StepsLeft = b - 1
	J = Fn3453(m, l, d+12, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto j
	}
	w = v
	x = 9
	y = l
	z = 4
	goto h
i:
	m.StepsLeft = b - 1
	c = Fn5419(m, 2, i, 24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = 16
	o = c + A
	e = o
	j = Q + A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == n+i+16 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = p + -36
	if 27 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&134218993 == 0 {
		goto d
	}
n:
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	r = e + 1
o:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	E = 1
	e = r + E
	j = j + E
	goto l
d:
	if 4 <= uint32(p+-91) {
		r = e
		goto o
	}
	goto n
m:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	g = e - o
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, c, g&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V & -513
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
e:
	m.StepsLeft = b - 1
	f = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	C = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	D = g + 1
	if D == C {
		goto p
	}
	base.MemoryCopy(m, f+16, o, D)
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		q = f
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + -1
	q = f
	goto f
}
func Fn1475(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, d, q, U, e, f, V, W, r, X, Y, s, Z, g, h int32
	var aa, ab, t, ac, ad, i, ae, af, u, ag, ah, j, ai, v, w, aj int32
	var ak, x, y, al, k, l, z, A, B, C, am, D, an, E, F, G int32
	var H, I, J, K, ao, ap, L, n, o, N, p, aq, ar, as, O, P int32
	var Q, R, at, au, S int32
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(d) {
		goto g
	}
	if d == 2 {
		goto h
	}
	q = 2
	m.StepsLeft = b - 1
	Fn3420(m, q, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	H = e
	I = 1
	J = e
	K = e
i:
	m.StepsLeft = b - 1
	Fn3421(m, I, K, 0, H, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aq != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ar = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto b
k:
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	L = 0
	n = L
	o = L
	N = ap
	goto d
e:
	H = E
	I = 9
	J = F
	K = G
	goto i
f:
	D = l0 + 64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 7 {
		goto k
	}
	E = 6
	F = D
	G = 2
	goto e
g:
	if d == 3 {
		goto l
	}
	s = 3
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = 0
	z = 1
	A = g
	B = g
	C = g
m:
	m.StepsLeft = b - 1
	Fn3421(m, z, C, 0, A, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
h:
	f = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	goto f
a:
	m.StepsLeft = b
	return
n:
	r = 1
	m.StepsLeft = b - 1
	X = Fn3453(m, f, c+8, r)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	E = 4
	F = f
	G = r
	goto e
l:
	h = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
p:
	i = l0 + 64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae != 6 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
r:
	j = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 6 {
		goto s
	}
	x = j
t:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = y + 16
	o = al
	N = 0
	goto d
c:
	z = 9
	A = 4
	B = k
	C = l
	goto m
o:
	t = 1
	m.StepsLeft = b - 1
	ac = Fn3453(m, h, c+8, t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		k = h
		l = t
		goto c
	}
	goto p
q:
	u = 2
	m.StepsLeft = b - 1
	ag = Fn3453(m, i, c+4, u)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		k = i
		l = u
		goto c
	}
	goto r
s:
	v = c + 12
	w = 3
	m.StepsLeft = b - 1
	aj = Fn3453(m, j, v, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		k = j
		l = w
		goto c
	}
	x = v
	goto t
j:
	if n != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1476(m, l1, p, N)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
u:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(P) < uint32(o) {
		goto v
	}
	Q = o
w:
	m.StepsLeft = b - 1
	R = Fn1477(m, p, O+16, n, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	au = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if au&64 != 0 {
		goto x
	}
	S = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
v:
	Q = P
	goto w
x:
	S = 6
	goto y
}
func Fn1477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, F, q, k, r, s, c, G, d, H, t, i, u, v int32
	var w, I, l, n, o, x, p, e, J, K, f, L, y, N, j, z int32
	var O, P, A, Q, B, R, S, C, T, U, h int32
	D = m.G0
	g = D - 256
	m.G0 = g
	switch l3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, g, int32(0), int32(256))
	l = l1
	n = l2
	o = l3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	x = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == e {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(x+e))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	if K == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if e == y {
		goto j
	}
	base.MemoryCopy(m, f+16, x, e)
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = e + 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	P = O + z
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(P)
	A = j + 1
	if uint32(j+-15) < uint32(N) {
		j = A
		goto k
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+A))) = uint8(Q)
	h = f
a:
	m.G0 = g + 256
	m.StepsLeft = b
	return h
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&64 != 0 {
		h = l0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	h = l0
	goto a
e:
	q = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == c {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	if G != s&255 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if c == t {
		goto n
	}
	base.MemoryCopy(m, d+16, q, c)
n:
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(r)
	i = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = d + i
	if k+-1 == i {
		goto p
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17+i))))
	if v == s&255 {
		goto q
	}
	w = v
r:
	*(*uint8)(unsafe.Add(a, uint32(u+17))) = uint8(w)
	i = i + 1
	goto o
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&64 != 0 {
		h = l0
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	h = l0
	goto a
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u+17))) = uint8(I)
	h = d
	goto a
m:
	c = c + 1
	goto l
c:
	m.StepsLeft = b
	return 0
q:
	w = r
	goto r
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	S = R - B
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(S)
	C = 1
	l = l + C
	n = n + C
	o = o + -1
	goto f
i:
	e = e + 1
	goto h
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, a4, al, h, U, i, am, a5, s, an, ao, t, a6, u, ap, aq int32
	var v, a7, w, ar, as, at, x, a8, au, j, d, e, a9, F, V, ba int32
	var av, aw, ax, W, X, G, o, p, H, ay, bb, az, Y, aA, aB, bc int32
	var aC, I, Z, bd, be, aD, n, bf, bg, bh, aE, aF, aa, bi, bj, aG int32
	var ab, bk, J, aH, aI, aJ, ac, bl, K, L, y, aK, bm, ad, c, N int32
	var aL, k, aM, bn, z, aN, aO, A, bo, B, aP, aQ, C, bp, D, aR int32
	var aS, aT, E, bq, aU, l, f, g, br, O, ae, bs, aV, aW, aX, af int32
	var ag, P, q, r, Q, aY, bt, aZ, R, ah, a0, a1, a2, a3, S, T int32
	var ai, aj, bu int32
	if l4 == 0 {
		goto n
	}
	ak = l0 + 16
	a4 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	al = 0
	h = ak
	U = al
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = ak + a4 - h
	am = 0
	if h&3 == am {
		goto h
	}
	if i == 0 {
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if a5 != l1&255 {
		goto p
	}
	o = h
	p = i
c:
	H = o
	ay = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bb != l1&255 {
		goto r
	}
	Y = H
s:
	if Y == 0 {
		aD = al
		n = U
		goto i
	}
	aA = 1
	h = Y + aA
	U = U + aA
	goto o
i:
	if n != 0 {
		goto t
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bf&64 != 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bg + 1
u:
	m.StepsLeft = a
	return l0
n:
	aB = l0 + 16
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[40]))))
	I = aB
	Z = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aB+bc) <= uint32(I) {
		aD = aC
		n = Z
		goto i
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(bd)+uint32(_consts[40]))))
	I = I + 1
	Z = Z + base.B2i32(be == aC)
	goto v
f:
	Y = 0
	goto s
a:
	if j == 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a9 == l1&255 {
		X = d
		G = e
		goto j
	}
	if uint32(e) < 4 {
		X = d
		G = e
		goto j
	}
	F = d
	V = e
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = *(*int32)(unsafe.Add(b, uint32(F)))
	av = ba ^ l1&255*16843009
	aw = -2139062144
	if (16843008-av|av)&aw != aw {
		o = F
		p = V
		goto c
	}
	ax = F + 4
	W = V + -4
	if 3 < uint32(W) {
		F = ax
		V = W
		goto w
	}
	X = ax
	G = W
j:
	if G == 0 {
		goto f
	}
	o = X
	p = G
	goto c
h:
	j = base.B2i32(i != am)
	d = h
	e = i
	goto a
p:
	s = i + -1
	an = 0
	ao = base.B2i32(s != an)
	t = h + 1
	if t&3 == an {
		j = ao
		d = t
		e = s
		goto a
	}
	if s == 0 {
		j = ao
		d = t
		e = s
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if a6 == l1&255 {
		o = t
		p = s
		goto c
	}
	u = i + -2
	ap = 0
	aq = base.B2i32(u != ap)
	v = h + 2
	if v&3 == ap {
		j = aq
		d = v
		e = u
		goto a
	}
	if u == 0 {
		j = aq
		d = v
		e = u
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if a7 == l1&255 {
		o = v
		p = u
		goto c
	}
	w = i + -3
	ar = 0
	as = base.B2i32(w != ar)
	at = 3
	x = h + at
	if x&at == ar {
		j = as
		d = x
		e = w
		goto a
	}
	if w == 0 {
		j = as
		d = x
		e = w
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a8 == l1&255 {
		o = x
		p = w
		goto c
	}
	au = i + -4
	j = base.B2i32(au != 0)
	d = h + 4
	e = au
	goto a
r:
	az = ay + -1
	if az != 0 {
		H = H + 1
		ay = az
		goto q
	}
	goto f
t:
	if l5 == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bh + n
x:
	if l3 == 0 {
		goto y
	}
	aE = l3 + -1
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aa = Fn5419(m, n, aE, aF&-8+24)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(aa)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aa))) = 94489280513
	J = aa
	aH = aF + n*aE
A:
	*(*int32)(unsafe.Add(b, uint32(J)+12)) = aH
	aI = 16
	aJ = J + aI
	ac = l0 + aI
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	K = ac + bl
	if l4 != 0 {
		goto B
	}
	L = ac
	y = aJ
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(K) <= uint32(L) {
		aj = y
		goto g
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[40]))))
	if aD != bm {
		goto D
	}
	if l3 == 0 {
		ad = l3
		goto k
	}
	base.MemoryCopy(m, y, l2, l3)
	ad = l3
k:
	L = L + 1
	y = y + ad
	goto C
y:
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aG = bj - n
	m.StepsLeft = a - 1
	ab = Fn5415(m, aG&-8+24)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		*(*int32)(unsafe.Add(b, uint32(ab)+8)) = 0
		*(*int64)(unsafe.Add(b, uint32(ab))) = 94489280513
		J = ab
		aH = aG
		goto A
	}
z:
	m.StepsLeft = a
	return 0
g:
	bu = 0
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(bu)
	m.StepsLeft = a
	return J
B:
	c = ac
	N = aJ
	aL = n
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = K - c
	aM = 0
	if c&3 == aM {
		goto l
	}
	if k == 0 {
		goto l
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bn != l1&255 {
		goto F
	}
	q = c
	r = k
d:
	Q = q
	aY = r
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bt != l1&255 {
		goto H
	}
	R = Q
I:
	if R == 0 {
		S = c
		T = N
		goto J
	}
	ah = R - c
	if ah == 0 {
		goto K
	}
	base.MemoryCopy(m, N, c, ah)
K:
	a0 = N + ah
	if l3 == 0 {
		goto L
	}
	base.MemoryCopy(m, a0, l2, l3)
L:
	a1 = R + 1
	a2 = a0 + l3
	a3 = aL + -1
	if a3 != 0 {
		c = a1
		N = a2
		aL = a3
		goto E
	}
	S = a1
	T = a2
J:
	if uint32(K) <= uint32(S) {
		aj = T
		goto g
	}
	ai = K - S
	if ai == 0 {
		goto M
	}
	base.MemoryCopy(m, T, S, ai)
M:
	aj = T + ai
	goto g
D:
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(aK)
	ad = 1
	goto k
e:
	R = 0
	goto I
b:
	if l == 0 {
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if br == l1&255 {
		ag = f
		P = g
		goto m
	}
	if uint32(g) < 4 {
		ag = f
		P = g
		goto m
	}
	O = f
	ae = g
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = *(*int32)(unsafe.Add(b, uint32(O)))
	aV = bs ^ l1&255*16843009
	aW = -2139062144
	if (16843008-aV|aV)&aW != aW {
		q = O
		r = ae
		goto d
	}
	aX = O + 4
	af = ae + -4
	if 3 < uint32(af) {
		O = aX
		ae = af
		goto N
	}
	ag = aX
	P = af
m:
	if P == 0 {
		goto e
	}
	q = ag
	r = P
	goto d
l:
	l = base.B2i32(k != aM)
	f = c
	g = k
	goto b
F:
	z = k + -1
	aN = 0
	aO = base.B2i32(z != aN)
	A = c + 1
	if A&3 == aN {
		l = aO
		f = A
		g = z
		goto b
	}
	if z == 0 {
		l = aO
		f = A
		g = z
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bo == l1&255 {
		q = A
		r = z
		goto d
	}
	B = k + -2
	aP = 0
	aQ = base.B2i32(B != aP)
	C = c + 2
	if C&3 == aP {
		l = aQ
		f = C
		g = B
		goto b
	}
	if B == 0 {
		l = aQ
		f = C
		g = B
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bp == l1&255 {
		q = C
		r = B
		goto d
	}
	D = k + -3
	aR = 0
	aS = base.B2i32(D != aR)
	aT = 3
	E = c + aT
	if E&aT == aR {
		l = aS
		f = E
		g = D
		goto b
	}
	if D == 0 {
		l = aS
		f = E
		g = D
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bq == l1&255 {
		q = E
		r = D
		goto d
	}
	aU = k + -4
	l = base.B2i32(aU != 0)
	f = c + 4
	g = aU
	goto b
H:
	aZ = aY + -1
	if aZ != 0 {
		Q = Q + 1
		aY = aZ
		goto G
	}
	goto e
	goto e
}
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, f, d, u, q, v, n, k, b, i, w, x, o, p, y, z int32
	var A, B, C, D, E, F, G, e, H, g, I, J, j, K, L, h int32
	var N, r, s, O, P, l int32
	t = m.G0
	f = t - 272
	m.G0 = f
	m.StepsLeft = c - 1
	d = Fn5419(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1415(m, l2, l3, f+16)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l0+l1) <= uint32(k) {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+16+i))))
	if w == 0 {
		p = b
		goto g
	}
	x = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	o = b + 1
	if uint32((i+-127)&255) <= 160 {
		goto h
	}
	p = o
g:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(i)
	e = p + 1
a:
	k = k + 1
	b = e
	goto e
b:
	m.StepsLeft = c
	return 0
f:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	g = b - n
	if uint32(g) < uint32(q) {
		goto i
	}
	l = d
c:
	m.G0 = f + 272
	m.StepsLeft = c
	return l
h:
	switch i + -7 {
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
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = c - 1
	F = Fn536(m, o, 4, 8449596, f)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = o + F
	goto a
o:
	E = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	e = b + 2
	goto a
k:
	D = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
n:
	C = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
j:
	B = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
p:
	A = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
l:
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
m:
	y = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	j = Fn5417(m, d, g&-8+24)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = L & -513
	l = j
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn5415(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = g + 1
	if s == r {
		goto q
	}
	base.MemoryCopy(m, h+16, n, s)
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		l = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + -1
	l = h
	goto c
}
func Fn1507(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, c, d, v, w, P, x, e, Q, R, y, S, T, z, A int32
	var f, U, B, C, V, W, D, g, E, h, X, F, G, Y, Z, H int32
	var I, aa, i, ab, ac, j, ad, ae, af, ag, ah, ai, aj, ak, k, l int32
	var n, J, al, K, am, L, an, ao, ap, N, o, p, q, r, s, t int32
	var aq int32
	u = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = -5
	if uint32(v) < uint32(d+v) {
		goto g
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, 4)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = 0
	q = w
	r = u
	s = x
	t = x
d:
	m.StepsLeft = b - 1
	Fn3421(m, q, r, 0, s, t)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	e = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q != 6 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
i:
	z = 34
	A = 0
	if d != 1 {
		goto j
	}
	k = 44
	l = z
	n = A
e:
	m.StepsLeft = b - 1
	J = Fn2898(m, n, 4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if J == -500 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	L = Fn2902(m, 0, base.I32_extend8_s(k), base.I32_extend8_s(l), J, am, K+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if L != 0 {
		N = L
		goto k
	}
	m.StepsLeft = b - 1
	ao = Fn2903(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = ao
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
a:
	m.StepsLeft = b
	return
c:
	q = 9
	r = o
	s = 4
	t = p
	goto d
h:
	y = 1
	m.StepsLeft = b - 1
	S = Fn3453(m, e, c+8, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		o = y
		p = e
		goto c
	}
	goto i
j:
	f = l0 + 64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 6 {
		goto l
	}
	D = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(d) < 3 {
		goto n
	}
	h = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X != 6 {
		goto o
	}
	H = h
p:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if d != 4 {
		goto f
	}
	i = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab != 6 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
f:
	if E == 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	B = c + 12
	C = 2
	m.StepsLeft = b - 1
	V = Fn3453(m, f, B, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		o = C
		p = f
		goto c
	}
	D = B
	goto m
r:
	if aa == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	if E != 1 {
		goto s
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	k = af
	l = z
	n = A
	goto e
o:
	F = c + 12
	G = 3
	m.StepsLeft = b - 1
	Y = Fn3453(m, h, F, G)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		o = G
		p = h
		goto c
	}
	H = F
	goto p
q:
	j = 4
	m.StepsLeft = b - 1
	ad = Fn3453(m, i, c+j, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	q = 9
	r = j
	s = 4
	t = i
	goto d
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aj
	l = ai
	n = ak
	goto e
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, ac, l, ad, f, n, o, g, ae, af, I, ag, ah, p, ai, q int32
	var r, s, aj, J, t, u, v, ak, K, w, h, i, c, al, am, an int32
	var ao, ap, aq, L, x, y, N, O, P, Q, R, z, S, A, T, ar int32
	var U, as, at, B, au, C, D, j, av, E, F, G, aw, k, H, d int32
	var V, W, X, Y, Z, aa, e int32
	if !(8 <= uint32(l1)) {
		m.StepsLeft = a
		return 4
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, ab, 8)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if l == 0 {
		goto d
	}
	f = 4
	n = l
	o = f
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	af = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = af
	I = 8
	switch g {
	case 0:
		K = I
		w = l1
		goto e
	case 1:
		goto j
	default:
		h = I
		i = g
	}
k:
	if uint32(i) < uint32(h) {
		e = f
		goto a
	}
	if uint32(l1) < uint32(i) {
		e = f
		goto a
	}
	c = l3 + 4
	al = *(*int32)(unsafe.Add(b, uint32(c)))
	if al == 1635018093 {
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)))
	if am == 1836345712 {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(c)))
	if an == 1634562153 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)))
	if ao == 1701868393 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)))
	if ap == 1769498992 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)))
	if aq != 1717924457 {
		goto l
	}
b:
	A = h | 4
	T = 1
m:
	if uint32(i) < uint32(A) {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+16)) = i - A
	ar = *(*int32)(unsafe.Add(b, uint32(l2)))
	U = ar + 1
	*(*int32)(unsafe.Add(b, uint32(l2))) = U
	if 4095 < uint32(U) {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = 0
	if T == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	B = m.T0[at].(func(*base.Module, int32, int32) int32)(m, as, 4)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if B == 0 {
		e = 2
		goto a
	}
	C = B
	D = 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = j
	E = B + 1
	F = 3
	G = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+12)) = G
	k = base.B2i32(j == 0)
	H = base.B2i32(uint32(j) < 2)
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 1836345712 {
		goto r
	}
	V = k | base.B2i32(d != 1635018093)
s:
	if d == 1634562153 {
		goto t
	}
	W = V
u:
	if d == 1701868393 {
		goto v
	}
	X = W
w:
	if d == 1769498992 {
		goto x
	}
	Y = X
y:
	if d == 1717924457 {
		goto z
	}
	Z = Y
A:
	if d == 1131967841 {
		goto B
	}
	aa = Z
C:
	if aa&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 1886089984
g:
	e = 0
a:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a
	return 0
i:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	n = n + 1
	o = o + -1
	g = g<<8 | ae
	goto h
f:
	m.StepsLeft = a
	return 3
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = w
	h = K
	i = w
	goto k
j:
	if uint32(l1) < 16 {
		e = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	p = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, ag, 8)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if p == 0 {
		goto d
	}
	q = p
	r = 4
	s = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto E
	}
	if s != 0 {
		goto f
	}
	J = 4
	t = p + J
	u = J
	v = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto G
	}
	K = 16
	w = v
	goto e
E:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	q = q + 1
	r = r + -1
	s = s<<8 | aj
	goto D
G:
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	t = t + 1
	u = u + -1
	v = v<<8 | ak
	goto F
l:
	L = 4
	x = c
	y = 8533502
	N = L
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if O != P {
		goto I
	}
	Q = 1
	R = N + -1
	if R != 0 {
		x = x + Q
		y = y + Q
		N = R
		goto H
	}
	z = 0
J:
	if z != 0 {
		goto K
	}
	S = h | L
L:
	A = S
	T = base.B2i32(z == 0)
	goto m
I:
	z = O - P
	goto J
K:
	S = h
	goto L
o:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	C = C + 1
	D = D + -1
	j = j<<8 | av
	goto n
q:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	E = E + 1
	F = F + -1
	G = G<<8 | aw
	goto p
r:
	V = H
	goto s
t:
	W = H
	goto u
v:
	X = k
	goto w
x:
	Y = k
	goto y
z:
	Z = H
	goto A
B:
	aa = k
	goto C
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, k, R, S, T, o, D, p, q, t, E, U, F, u, d, g int32
	var v, V, W, G, w, x, H, c, e, f, y, I, z, A, J, r int32
	var K, L, B, C, N, O, P, X, Y, h, i, j, l, n, Z, aa int32
	var s int32
	Q = m.G0
	k = Q - 8192
	m.G0 = k
	R = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if R != 123 {
		goto e
	}
	S = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if S != 125 {
		goto e
	}
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if T == 0 {
		goto f
	}
e:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == D {
		p = o
		goto i
	}
	if D != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto f
	}
	q = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = k + q
	E = l0 + q
	if E == p {
		goto k
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(U)
	q = q + 2
	goto j
c:
	m.G0 = k + 8192
	m.StepsLeft = a
	return s
f:
	m.StepsLeft = a - 1
	Z = Fn1708(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	s = Z
	goto c
k:
	F = 0
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(F)
	u = p + 2
	d = u
	g = F
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch v + -123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if v == 91 {
		goto o
	}
	if v != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn1708(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	s = V
	goto c
b:
	d = l + 2
	g = n
	goto l
n:
	if g != 0 {
		goto p
	}
	c = u
	e = 0
	f = u
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(d) {
		goto r
	}
	s = 0
	goto c
m:
	l = d
	n = g + 1
	goto b
o:
	G = d
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = G + 2
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if x == 93 {
		goto t
	}
	if x != 0 {
		G = w
		goto s
	}
t:
	if x != 0 {
		goto u
	}
	H = d
v:
	l = H
	n = g
	goto b
d:
	m.StepsLeft = a
	return 0
u:
	H = w
	goto v
p:
	l = d
	n = g + -1
	goto b
r:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch y + -123 {
	case 0:
		goto w
	case 1:
		h = c
		i = e
		j = f
		goto a
	case 2:
		goto x
	default:
	}
	if y == 44 {
		goto y
	}
	if y != 91 {
		h = c
		i = e
		j = f
		goto a
	}
	I = c
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = I + 2
	A = int32(*(*uint16)(unsafe.Add(b, uint32(z))))
	if A == 93 {
		goto A
	}
	if A != 0 {
		I = z
		goto z
	}
A:
	if A != 0 {
		goto B
	}
	J = c
C:
	h = J
	i = e
	j = f
a:
	c = h + 2
	e = i
	f = j
	goto q
g:
	r = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = t + r
	L = f + r
	if uint32(L) < uint32(c) {
		goto E
	}
	B = K
	C = d + 2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	*(*uint16)(unsafe.Add(b, uint32(B))) = uint16(N)
	O = 2
	if N != 0 {
		B = B + O
		C = C + O
		goto F
	}
	m.StepsLeft = a - 1
	P = Fn1707(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	switch P + 3 {
	case 0, 3:
		goto G
	default:
		s = P
		goto c
	}
y:
	if e != 0 {
		h = c
		i = e
		j = f
		goto a
	}
	goto g
x:
	if e == 0 {
		goto g
	}
	h = c
	i = e + -1
	j = f
	goto a
w:
	h = c
	i = e + 1
	j = f
	goto a
B:
	J = z
	goto C
E:
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	*(*uint16)(unsafe.Add(b, uint32(K))) = uint16(Y)
	r = r + 2
	goto D
G:
	h = c
	i = e
	j = c + 2
	goto a
}
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, y, z, A, Z, o, p, aa, B, ab, ac, ad, d, ae, C int32
	var e, af, k, ag, l, ah, n, ai, q, f, D, E, F, G, r, H int32
	var I, J, s, K, L, aj, i, N, g, O, P, Q, t, u, v, w int32
	var ak, al, am, an, R, S, ao, x, T, c, ap, aq, ar, as, at, au int32
	var av, U, j, aw, V, W, ax, ay, X, az, aA, aB, aC, aD int32
	_ = au
	Y = m.G0
	h = Y - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = -3
	if uint32(z) < uint32(y+z) {
		goto i
	}
	A = 1
	m.StepsLeft = b - 1
	Fn3420(m, A, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	t = o
	u = A
	v = o
	w = o
f:
	m.StepsLeft = b - 1
	Fn3421(m, u, w, 0, t, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
e:
	T = d + 16
	m.StepsLeft = b - 1
	c = Fn2965(m, T, 8, x)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
g:
	R = *(*int32)(unsafe.Add(a, _consts[42]))
	if R != 0 {
		x = R
		goto e
	}
	m.StepsLeft = b - 1
	S = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = S
	x = S
	goto e
k:
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	am = Fn4848(m, O, 8398149, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = am
	goto e
i:
	p = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	d = B
m:
	if d != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, 12))
	g = ae
o:
	if y == 1 {
		goto g
	}
	O = l0 + 64
	P = 9
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == P {
		goto k
	}
	if Q == 1 {
		goto g
	}
	t = 15
	u = P
	v = O
	w = 2
	goto f
a:
	m.StepsLeft = b
	return
h:
	t = 16
	u = 9
	v = p
	w = 1
	goto f
l:
	m.StepsLeft = b - 1
	ab = Fn3453(m, p, h+12, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = ad
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		goto p
	}
	N = e - e
q:
	if C == N {
		g = C
		goto o
	}
	goto h
c:
	N = i - e
	goto q
b:
	D = f + -5
	E = f + -4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	r = E + F
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = r
		goto r
	}
	J = G
	s = r
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aj != 0 {
		J = L
		s = s + K
		goto s
	}
	i = L
	goto c
p:
	k = d + 17
	if k&3 == 0 {
		f = k
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag == 0 {
		i = k
		goto c
	}
	l = d + 18
	if l&3 == 0 {
		f = l
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 0 {
		i = l
		goto c
	}
	n = d + 19
	if n&3 == 0 {
		f = n
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai == 0 {
		i = n
		goto c
	}
	q = d + 20
	if q&3 != 0 {
		i = q
		goto c
	}
	f = q
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq | 128
	ar = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn1722(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l2 == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	au = Fn3473(m, l1, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	j = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	W = j + 16
	if g == V {
		goto u
	}
	base.MemoryCopy(m, W, T, g)
u:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(W+g))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = j
	ay = *(*int32)(unsafe.Add(a, uint32(c)+80))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = 265
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = ay
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	aA = az | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aA)
	goto d
t:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	aD = aC | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aD)
	goto d
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, af, b, C, ag, g, D, k, ah, E, d, ai, h, F, aj, G int32
	var ak, l, al, am, e, H, an, n, ao, I, ap, f, J, r, K, aq int32
	var s, ar, t, as, i, at, au, av, L, o, aw, j, N, ax, O, u int32
	var ay, az, P, v int32
	var Q, R, S, T, U, aA, aB, aC, aD, V, aE, aF, w, aG, aH, x int64
	var p, W, aI, X, aJ, Y, Z, aa, y, ab, aK, ac, q, z, A, ad int64
	var ae int64
	_, _ = an, at
	B = 0
	Q = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = 32
	ag = m.G0
	g = ag - C
	m.G0 = g
	switch int32(2) {
	case 0:
		d = 3
		goto c
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
f:
	d = -1
c:
	m.G0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d | 4
	ai = m.G0
	h = ai - 32
	m.G0 = h
	switch int32(3) {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
a:
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	ak = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l6 == ak {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
r:
	if l == 26 {
		goto s
	}
	if l5 == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	al = Fn1793(m, l)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	P = al
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = P
g:
	v = -1
i:
	m.G0 = b + 96
	m.StepsLeft = c
	return v
o:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 36
	ah = *(*int32)(unsafe.Add(a, uint32(b+C)))
	m.StepsLeft = c - 1
	E = Fn6953(m, l0, ah&4095)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto u
	}
	d = 0
	goto c
n:
	m.StepsLeft = c - 1
	D = Fn6952(m, l0, g+8)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	goto f
m:
	d = 0
	goto c
v:
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	S = R & 64
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if R&16386 == 0 {
		goto w
	}
	if S == 0 {
		goto x
	}
	d = k | 335544320
	goto c
w:
	if S == 0 {
		goto y
	}
	d = k | 268435456
	goto c
x:
	d = k | 67108864
	goto c
y:
	d = k | 134217728
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 20
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	m.StepsLeft = c - 1
	G = Fn6953(m, l0, aj&4095)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto z
	}
	goto a
p:
	m.StepsLeft = c - 1
	F = Fn6952(m, l0, h+8)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(h)+16))
	U = T & 64
	if T&16386 == 0 {
		goto A
	}
	if U == 0 {
		goto a
	}
	goto a
A:
	if U == 0 {
		goto a
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	goto a
d:
	if l3 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aw = m.G0
	j = aw - 32
	m.G0 = j
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
b:
	m.G0 = j + 32
B:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l6 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
E:
	if u == 0 {
		v = o
		goto i
	}
	if l5 == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	ay = Fn1793(m, u)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto h
	}
	P = ay
	goto t
s:
	if l3 == 0 {
		goto F
	}
	v = 0
	goto i
h:
	m.StepsLeft = c
	return 0
F:
	if l4 != 0 {
		goto G
	}
	n = 0
	x = Q
	p = Q
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = 12291
	I = 0
	ap = m.G0
	f = ap - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	J = -1
	if n == I {
		r = J
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(n)))
	if 2147482 < uint64(W) {
		r = J
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	X = 1000
	aJ = base.I64_div_s(aI, X)
	r = base.I32_wrap_i64(aJ + W*X)
j:
	m.StepsLeft = c - 1
	K = Fn6925(m, f+8, 1, r)
	a = m.M
	c = m.StepsLeft
	aq = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < K {
		goto H
	}
	s = K
I:
	if -1 < s {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if ar == 27 {
		goto K
	}
	o = -1
	goto d
G:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	e = b + 56
	H = b + 72
	m.StepsLeft = c - 1
	an = Fn6931(m, e, 0)
	a = m.M
	c = m.StepsLeft
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	aD = *(*int64)(unsafe.Add(a, uint32(H)))
	V = aC + aD
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	aE = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(H)+8))
	w = aE + aF
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	if w < 1000000 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = V + 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w + -1000000
L:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	n = b + 72
	x = aG
	p = aH
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	o = 0
	goto d
J:
	if s != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	o = 0
	goto d
H:
	s = aq
	goto I
K:
	if l4 == 0 {
		goto e
	}
	t = b + 40
	as = m.G0
	i = as - 16
	m.G0 = i
	if t == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	at = Fn6949(m, 0, 1000, i+8)
	a = m.M
	c = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Z = 1000000000
	aa = base.I64_div_u_s(Y, Z)
	*(*int64)(unsafe.Add(a, uint32(t))) = aa
	au = base.I32_div_u_s(base.I32_wrap_i64(Y-aa*Z), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(au)
N:
	m.G0 = i + 16
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if y != p {
		goto O
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if ab < x {
		ac = ab
		goto l
	}
	goto k
l:
	q = x - ac
	if q < 0 {
		goto P
	}
	z = q
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = p + q>>63 - y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	if -1 < A {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z + -1000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A + 1
	goto e
O:
	if p <= y {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ac = aK
	goto l
P:
	z = q + 1000000
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	av = m.G0
	L = av - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, _consts[0])) = 50
	m.G0 = L + 32
	o = -1
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 4
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	O = Fn6953(m, l0, ax&4095)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		goto R
	}
	goto b
C:
	m.StepsLeft = c - 1
	N = Fn6952(m, l0, j+8)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ae = ad & 64
	if ad&16386 == 0 {
		goto S
	}
	if ae == 0 {
		goto b
	}
	goto b
S:
	if ae == 0 {
		goto b
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	goto b
}
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, t, u, j, N, O, P, Q, R, k, c, v, S, T, U int32
	var o, w, e, V, h, W, X, Y, x, f, y, Z, p, aa, z, ab int32
	var A, ac, ad, ae, q, B, r, C, n, af, i, ag, ah, ai, aj, D int32
	var E, F, G, ak, al, am, H, an, ao, ap, aq, ar, as, at, au, av int32
	var I, aw, ax, ay, s, J, l, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var K, d int32
	var aI int64
	_, _ = ao, as
	L = m.G0
	g = L - 96
	m.G0 = g
	t = 2
	if l0 == 0 {
		d = t
		goto a
	}
	u = 0
	if base.B2i32(l1 == u) == base.B2i32(l2 != u) {
		d = t
		goto a
	}
	if l3 != 0 {
		goto j
	}
	c = 10433448
k:
	if l1 == 0 {
		goto f
	}
	if l0 != 0 {
		goto l
	}
	w = 0
m:
	e = 0
	if l1 == e {
		f = e
		goto c
	}
	if l2 == 0 {
		f = e
		goto c
	}
	if w != 1 {
		goto n
	}
	if uint32(l2) <= uint32(l1) {
		f = e
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V != 47 {
		f = e
		goto c
	}
n:
	h = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(l2) {
		goto p
	}
	f = 1
c:
	if f != 0 {
		goto f
	}
	d = 1
a:
	m.G0 = g + 96
	m.StepsLeft = b
	return d
j:
	j = 0
	if l3 == j {
		k = j
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N == 0 {
		k = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if O == 0 {
		k = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P == 0 {
		k = j
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if Q == 0 {
		k = j
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = base.B2i32(R != 0)
d:
	if k == 1 {
		c = l3
		goto k
	}
	d = 10
	goto a
f:
	m.StepsLeft = b - 1
	y = Fn1838(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if y != 0 {
		d = y
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p
	if l1 == p {
		d = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aa != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	z = Fn1866(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if z != 0 {
		d = z
		goto a
	}
q:
	if l0 != 0 {
		goto r
	}
	B = 0
s:
	if B != 1 {
		goto t
	}
	r = l1 + 1
u:
	C = 3
	n = l2 - r
	if 4294967291 < uint32(n) {
		d = C
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, n+4)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if i == 0 {
		d = C
		goto a
	}
	ah = 0
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(ai)
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aj)
	D = i + 3
	if n == ah {
		goto v
	}
	base.MemoryCopy(m, D, r, n)
v:
	E = D + n
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	m.StepsLeft = b - 1
	G = Fn1890(m, g+12, i, E, F, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if G == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	d = G
	goto a
l:
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		o = v
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		o = v
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = base.B2i32(U != 0)
g:
	w = o
	goto m
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch W + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		x = h
	default:
		f = e
		goto c
	case 4:
		goto x
	}
y:
	h = x + 1
	goto o
x:
	if l2-h < 3 {
		f = e
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch X + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = e
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	switch Y + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		x = h + 2
		goto y
	default:
		f = e
		goto c
	}
b:
	m.StepsLeft = b
	return 0
t:
	if l1 == l2 {
		d = 0
		goto a
	}
	r = l1
	goto u
r:
	A = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		q = A
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad != 0 {
		q = A
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(ae != 0)
h:
	B = q
	goto s
w:
	m.StepsLeft = b - 1
	H = Fn1866(m, g+12, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if H == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ao = Fn1891(m, g+12, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	d = H
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aI = *(*int64)(unsafe.Add(a, uint32(g)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = 0
	m.StepsLeft = b - 1
	as = Fn1891(m, g+12, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if l0 != 0 {
		goto A
	}
	J = 0
B:
	if J == 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if az != aA {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
e:
	m.StepsLeft = b - 1
	aE = Fn1850(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		goto C
	}
	d = 3
	goto a
A:
	I = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw != 0 {
		s = I
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ax != 0 {
		s = I
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = base.B2i32(ay != 0)
i:
	J = s
	goto B
C:
	m.StepsLeft = b - 1
	aG = Fn1852(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto D
	}
	K = 3
E:
	d = K
	goto a
D:
	K = 0
	goto E
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, v, w, x, y, z, c, k, e, f, A, B, l, C, D int32
	var E, F, G, H, I, J, K, L, N, O, g, n, o, d, p, P int32
	var Q, R, h, q, S, T, U, V, W, X, Y, Z, i, r, s, aa int32
	var ab, t, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak int64
	_, _, _, _, _, _, _ = y, E, I, N, U, Y, ad
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u + -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn1981(m, x, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return w
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto h
	}
	if f == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A != l1 {
		l = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = B
j:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if C != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	E = Fn1981(m, D, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return k
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
g:
	if c == 0 {
		goto k
	}
	d = c
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		d = p
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != d {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h != 0 {
		t = l1
		goto d
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ad = Fn1981(m, ac, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
h:
	if f != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	I = Fn1981(m, H, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = K
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
p:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	m.StepsLeft = b
	return k
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ah
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	N = Fn1981(m, L, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = l1
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = h
	if h == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = ab
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	U = Fn1981(m, T, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = W
r:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
s:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	m.StepsLeft = b
	return k
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ak
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Y = Fn1981(m, X, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = l1
	goto r
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var B, d, b, n, o, C, D, f, E, p, F, G, q, H, I, g int32
	var J, h, K, L, r, N, s, t, O, u, P, Q, i, R, e, S int32
	var T, v, U, j, k, V, w, W, X, x, Y, Z, y, l, z, aa int32
	var ab, ac, ad, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = B
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) < uint32(l2) {
		goto d
	}
	A = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = c
	return A
f:
	A = 15
	goto e
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if 127 < uint32(b) {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = n + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) < uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(D+n))) = uint8(b)
b:
	d = d + 4
	goto c
a:
	goto f
g:
	if 2047 < uint32(b) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(f+2) {
		goto a
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(G)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(q+H))) = uint8(I)
	goto b
h:
	if 65535 < uint32(b) {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(J) < uint32(g+3) {
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(L)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 63
	t = 128
	O = int32(uint32(b)>>6)&s | t
	*(*uint8)(unsafe.Add(a, uint32(r+N))) = uint8(O)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + h
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = b&s | t
	*(*uint8)(unsafe.Add(a, uint32(u+P))) = uint8(Q)
	goto b
i:
	if 1114111 < uint32(b) {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) < uint32(i+4) {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(S+i))) = uint8(T)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 63
	k = 128
	V = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(v+U))) = uint8(V)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(w+W))) = uint8(X)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(x+Y))) = uint8(Z)
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		m.StepsLeft = c
		return 1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(l+z) <= uint32(aa)) {
		m.StepsLeft = c
		return 15
	}
	if l == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+z, y, l)
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	goto b
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, c, d, y, z, A, h, B, C, o, D, p, E, F, q int32
	var r, e, G, s, t, u, H, I, j, J, K, L, N, O, P, Q int32
	var R, S, T, U, g, v, V, W, k, X, Y, Z, l, aa, ab, ac int32
	var i, ad, w, ae, n int32
	_, _, _, _, _ = z, H, K, T, Y
	f = 0
	x = m.G0
	c = x - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+584)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+576)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+572)) = f
	*(*uint8)(unsafe.Add(b, uint32(c)+48)) = uint8(f)
	m.StepsLeft = a - 1
	d = Fn2428(m, l0, l1, l3, l5, c+588, c+584, c+580, c+576)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn2934(m, d, 8581268, 8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2429(m, d, c+48)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if uint32(h+-300) < 4294967196 {
		g = h
		goto b
	}
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+48)) = uint8(C)
	m.StepsLeft = a - 1
	o = Fn2430(m, d, c+32, c+572)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		g = h
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+572))
	if p != 0 {
		q = p
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+584))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	q = F + 16
f:
	r = 0
	m.StepsLeft = a - 1
	e = Fn1805(m, q, o, 6, r, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+584))
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	if t != 0 {
		goto g
	}
	u = 8556314
h:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	m.StepsLeft = a - 1
	H = Fn2942(m, d, 8581003, c+16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn2429(m, d, c+48)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 150 {
		goto i
	}
	if j != 125 {
		goto j
	}
i:
	m.StepsLeft = a - 1
	K = Fn2970(m, e, l5)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+576))
	if N == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn704(m, e, 57, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Q = Fn705(m, e, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if -1 < Q {
		goto c
	}
k:
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8491947, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	m.StepsLeft = a - 1
	T = Fn2924(m, e, 3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = j
b:
	v = *(*int32)(unsafe.Add(b, uint32(c)+584))
	if v == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn2348(m, v)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	if d == 0 {
		goto m
	}
	if l5 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l5)))
	if W == 0 {
		goto d
	}
	k = 0
	m.StepsLeft = a - 1
	Fn2929(m, l5, 9, 2, c+48, g, k, k, k)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Y = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
m:
	l = 0
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	if aa == l {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 48
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8429251, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = l
e:
	m.G0 = c + 592
	m.StepsLeft = a
	return n
c:
	m.StepsLeft = a - 1
	Fn2348(m, s)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5389(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(i))) = e
	m.StepsLeft = a - 1
	w = Fn2922(m, 10114288, i, 0, l2)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(b, uint32(i)+8)) = w
		n = w
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	u = t + 16
	goto h
}
func Fn2501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, i, H, s, I, j, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, t, c, Z, d, aa, k, ab, l, ac, n, ad int32
	var o, e, u, v, w, x, p, y, z, A, q, B, C, ae, g, f int32
	var h, af, D, E, ag, ah, ai, aj, ak, F, al, am, r, an, ao, ap int32
	var aq, ar, as int32
	G = m.G0
	i = G - 16
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 1 {
		goto e
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch K + -1 {
	case 0:
		goto f
	case 1, 2:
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
	case 8:
		goto m
	default:
	}
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto a
d:
	m.StepsLeft = b
	return
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	F = Fn5264(m, 11252012, ak)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto n
	}
	r = 0
o:
	if r == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	m.StepsLeft = b - 1
	an = Fn5314(m, 0, 8560078, i)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if Z&4 == 0 {
		goto q
	}
	d = c + 16
	if d&3 == 0 {
		e = d
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa != 0 {
		goto r
	}
	f = d - d
s:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	D = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if f == D {
		goto t
	}
	base.MemoryCopy(m, E, d, f)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(E+f))) = uint8(ag)
	goto a
k:
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+180))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto a
j:
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+116))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto a
i:
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto a
g:
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+208))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
f:
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+244))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
c:
	f = g - d
	goto s
b:
	u = e + -5
	v = e + -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	p = v + w
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = p
		goto v
	}
	A = x
	q = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ae != 0 {
		A = C
		q = q + B
		goto w
	}
	g = C
	goto c
r:
	k = c + 17
	if k&3 == 0 {
		e = k
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 0 {
		g = k
		goto c
	}
	l = c + 18
	if l&3 == 0 {
		e = l
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac == 0 {
		g = l
		goto c
	}
	n = c + 19
	if n&3 == 0 {
		e = n
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ad == 0 {
		g = n
		goto c
	}
	o = c + 20
	if o&3 != 0 {
		g = o
		goto c
	}
	e = o
	goto b
u:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+188))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	r = am
	goto o
}
func Fn2503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, p, q, r, s, J, t, j, K, u, v, L, N, w, x int32
	var y, z, O, P, e, k, A, Q, R, S, B, h, f, c, l, n int32
	var o, C, T, D, i, E, F, U, g, V, W, G, H, X, Y, Z int32
	var aa, ab int32
	I = m.G0
	d = I - 16
	m.G0 = d
	p = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = -3
	if uint32(r) < uint32(q+r) {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	w = s
	x = t
	y = t
g:
	z = 0
	m.StepsLeft = b - 1
	Fn3421(m, w, y, z, z, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	k = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto h
	}
	if e != 10 {
		goto i
	}
h:
	if A != 4 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	B = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	goto d
f:
	if q == 1 {
		e = p
		goto d
	}
	j = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K != 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	e = u
	goto d
a:
	m.StepsLeft = b
	return
m:
	v = 2
	m.StepsLeft = b - 1
	L = Fn3446(m, j, d+12, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto l
	}
	w = 9
	x = j
	y = v
	goto g
i:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if e&-3 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	l = -2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = h + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	C = o & 255
	if base.B2i32(C == 32)|base.B2i32(uint32(base.I32_extend8_s(o)+-9) < 5) != 1 {
		goto e
	}
	if f == c {
		goto e
	}
	c = c + 1
	l = l + -1
	goto n
j:
	m.StepsLeft = b - 1
	R = Fn5109(m, k, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = R
	goto k
b:
	m.StepsLeft = b - 1
	aa = Fn7204(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto c
e:
	if uint32(f-c) < 3 {
		goto b
	}
	switch C + -43 {
	case 0, 2:
		goto o
	default:
		D = o
		i = 0
		E = 1
	}
p:
	if D&255 != 48 {
		goto b
	}
	F = h + i + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F+17))))
	if U|32 != 98 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn5415(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if E != 0 {
		goto q
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
q:
	G = f - i - c + -2
	if G == 0 {
		goto r
	}
	base.MemoryCopy(m, g+i, F+18, G)
r:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+l))) = uint8(H)
	m.StepsLeft = b - 1
	X = Fn7204(m, g, H, 2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	D = T
	i = 1
	E = 0
	goto p
}
func Fn2563(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, l, U, V, W, n, o, g, p, q, h, r, D, d, X int32
	var E, Y, Z, aa, ab, F, s, t, u, v, G, e, w, f, x, H int32
	var y, i, z, ac, I, J, j, K, k, L, N, O, P, Q, ad, ae int32
	var R, S, A, B, af, ag, ah, C int32
	T = m.G0
	c = T - 48
	m.G0 = c
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	V = Fn3462(m, U, 8464123, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto d
	}
	C = o * g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		C = q * h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = base.B2i32(g == r) & base.B2i32(r == h) & base.B2i32(uint32(q) < uint32(o))
	if D != 0 {
		goto e
	}
	d = n
f:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	E = Fn5419(m, X+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aa = Fn5419(m, Z+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = -1
	t = E
	u = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != s {
		goto h
	}
	if D != 0 {
		goto i
	}
	v = p
j:
	G = 16
	w = E
	x = aa
	y = F
	z = 0
	e = w
	f = x
	H = y
	i = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(ac) <= uint32(i) {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I + h
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	j = 0
	K = I
	k = 4
	L = J
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(N) <= uint32(j) {
		goto n
	}
	O = L + g
	P = *(*int32)(unsafe.Add(a, uint32(e+k)))
	Q = P + h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v+G+i))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+G+j))))
	if ad == ae {
		goto o
	}
	R = r
p:
	S = R + K
	if Q < S {
		goto q
	}
	A = S
r:
	if O < A {
		goto s
	}
	B = A
t:
	*(*int32)(unsafe.Add(a, uint32(f+k))) = B
	j = j + 1
	K = P
	k = k + 4
	L = B
	goto m
e:
	d = p
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	s = s + 1
	t = t + 4
	u = u + g
	goto g
i:
	v = n
	goto j
l:
	af = *(*int32)(unsafe.Add(a, uint32(e+H<<2)))
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = af
	goto b
n:
	w = f
	x = e
	y = N
	z = i + 1
	e = w
	f = x
	H = y
	i = z
	goto k
o:
	R = 0
	goto p
q:
	A = Q
	goto r
s:
	B = O
	goto t
}
func Fn2567(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, c, av, C, aw, t, u, ax, D, ay, az, aA, d, aB, f, aC int32
	var l, aD, n, aE, o, aF, v, g, E, F, G, H, w, I, J, K int32
	var x, L, N, aG, j, O, y, aH, P, aI, aJ, aK, e, aL, h, aM int32
	var p, aN, q, aO, r, aP, z, i, Q, R, S, T, A, U, V, W int32
	var B, X, Y, aQ, k, Z, aa, ab, ac, ad, ae, af, ag, aR, ah, aS int32
	var aT, ai, aj, aU, aV, ak, aW, aX, aY, aZ, a0, al, a1, a2, a3, a4 int32
	var a5, a6, s, am, a7, a8, an, a9, ba, ao, bb, ap, aq, ar, as, at int32
	var bc, bd, be, bf int32
	_ = bb
	au = m.G0
	c = au - 8208
	m.G0 = c
	av = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if av == 2 {
		goto j
	}
	C = 2
	m.StepsLeft = a - 1
	Fn3420(m, C, C)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 0
	ad = 1
	ae = t
	af = t
	ag = t
k:
	m.StepsLeft = a - 1
	Fn3421(m, ad, af, 0, ae, ag)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = a
	return
g:
	ah = e + 16
	m.StepsLeft = a - 1
	aS = Fn2809(m, ah, c+4112)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto l
	}
	ai = 16
	aj = d + ai
	m.StepsLeft = a - 1
	aU = Fn2809(m, aj, c+ai)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto m
	}
l:
	ak = 0
	m.StepsLeft = a - 1
	Fn6840(m, ak, 2, 8390781, ak)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
j:
	u = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ax != 6 {
		goto n
	}
	D = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))) = D
	d = D
o:
	if d == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = d + 16
	if f&3 == 0 {
		g = f
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if aC != 0 {
		goto p
	}
	O = f - f
q:
	if aB == O {
		goto h
	}
r:
	aa = 9
	ab = 1
	ac = u
s:
	ad = aa
	ae = 16
	af = ab
	ag = ac
	goto k
a:
	m.StepsLeft = a
	return
h:
	y = l0 + 64
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aH != 6 {
		goto t
	}
	P = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))) = P
	e = P
u:
	if e == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(e)+12))
	h = e + 16
	if h&3 == 0 {
		i = h
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aM != 0 {
		goto v
	}
	Z = h - h
w:
	if aL == Z {
		goto g
	}
x:
	aa = 9
	ab = 2
	ac = y
	goto s
n:
	m.StepsLeft = a - 1
	ay = Fn3453(m, u, c+4112, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[47])))
	d = aA
	goto o
e:
	O = j - f
	goto q
c:
	E = g + -5
	F = g + -4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	H = E + G
	w = F + G
	I = *(*int32)(unsafe.Add(b, uint32(w)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = w
		goto y
	}
	K = H
	x = w
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 1
	N = K + L
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aG != 0 {
		K = N
		x = x + L
		goto z
	}
	j = N
	goto e
p:
	l = d + 17
	if l&3 == 0 {
		g = l
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aD == 0 {
		j = l
		goto e
	}
	n = d + 18
	if n&3 == 0 {
		g = n
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aE == 0 {
		j = n
		goto e
	}
	o = d + 19
	if o&3 == 0 {
		g = o
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aF == 0 {
		j = o
		goto e
	}
	v = d + 20
	if v&3 != 0 {
		j = v
		goto e
	}
	g = v
	goto c
t:
	m.StepsLeft = a - 1
	aI = Fn3453(m, y, c+4112, 2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[47])))
	e = aK
	goto u
f:
	Z = k - h
	goto w
d:
	Q = i + -5
	R = i + -4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 4
	T = Q + S
	A = R + S
	U = *(*int32)(unsafe.Add(b, uint32(A)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = A
		goto A
	}
	W = T
	B = A
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	Y = W + X
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aQ != 0 {
		W = Y
		B = B + X
		goto B
	}
	k = Y
	goto f
v:
	p = e + 17
	if p&3 == 0 {
		i = p
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aN == 0 {
		k = p
		goto f
	}
	q = e + 18
	if q&3 == 0 {
		i = q
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aO == 0 {
		k = q
		goto f
	}
	r = e + 19
	if r&3 == 0 {
		i = r
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aP == 0 {
		k = r
		goto f
	}
	z = e + 20
	if z&3 != 0 {
		k = z
		goto f
	}
	i = z
	goto d
m:
	m.StepsLeft = a - 1
	aX = Fn2961(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aZ = Fn2961(m, c+16, 0, 64)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto D
	}
C:
	al = 0
	m.StepsLeft = a - 1
	Fn6840(m, al, 2, 8527826, al)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
D:
	m.StepsLeft = a - 1
	a2 = Fn2813(m, c+16)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		goto b
	}
	m.StepsLeft = a - 1
	a4 = Fn2813(m, c+4112)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		goto b
	}
	a6 = m.G0
	s = a6 - 16
	m.G0 = s
	m.StepsLeft = a - 1
	am = Fn7001(m, aj, s+8, 28034736, 28034740, 1)
	b = m.M
	a = m.StepsLeft
	if am == -1 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[48]))
	a8 = 28034728
	m.StepsLeft = a - 1
	an = Fn7001(m, ah, s+12, a8, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if an == -1 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	ba = Fn6994(m, am, a7, an, a9, 0)
	b = m.M
	a = m.StepsLeft
	ao = ba
E:
	m.G0 = s + 16
	if ao != -1 {
		goto F
	}
	bb = 0
	ap = *(*int32)(unsafe.Add(b, _consts[0]))
	aq = *(*int32)(unsafe.Add(b, _consts[50]))
	if aq != 0 {
		as = aq
		goto G
	}
	ar = 28034768
	*(*int32)(unsafe.Add(b, _consts[50])) = ar
	as = ar
G:
	if 76 < uint32(ap) {
		goto H
	}
	at = ap
I:
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(at<<1)+uint32(_consts[51]))))
	bd = *(*int32)(unsafe.Add(b, uint32(as)+20))
	m.StepsLeft = a - 1
	be = Fn7088(m, bc+10414028, bd)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = be
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
F:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
i:
	*(*int32)(unsafe.Add(b, _consts[0])) = 44
	ao = -1
	goto E
H:
	at = 0
	goto I
}
func Fn2575(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, v, L, w, N, l, n, O, x, y, P, Q, z, A, B int32
	var C, R, S, j, o, T, g, U, p, D, E, k, c, d, F, q int32
	var G, e, f, H, r, I, s, V, W, h, J, t, X, Y, u int32
	K = m.G0
	i = K - 16
	m.G0 = i
	v = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == v {
		goto l
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	z = l
	A = v
	B = l
	C = l
m:
	m.StepsLeft = b - 1
	Fn3421(m, A, z, 0, C, B)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if o != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = S
	goto e
l:
	n = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 6 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	j = x
	goto e
a:
	m.StepsLeft = b
	return
p:
	y = 1
	m.StepsLeft = b - 1
	P = Fn3453(m, n, i+12, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto o
	}
	z = y
	A = 9
	B = n
	C = 4
	goto m
n:
	m.StepsLeft = b - 1
	g = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = 16
	E = j + D
	k = g + D
	c = p
	d = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if q == 61 {
		goto q
	}
	if q == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(q)
	u = c + 1
f:
	c = u
	d = d + 1
	goto b
c:
	h = c + 17
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = j + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch t + -9 {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3:
		goto i
	case 4:
		goto t
	default:
	}
	if t == 32 {
		goto g
	}
	if t != 0 {
		goto i
	}
	c = h + -16
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(W)
	goto d
q:
	G = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(E+G))))
	if e == 0 {
		goto c
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(F+2))))
	if f == 0 {
		goto c
	}
	if base.B2i32(uint32(e+-48) < 10)|base.B2i32(uint32(e|32+-97) < 6) == 0 {
		goto c
	}
	if base.B2i32(uint32(f+-48) < 10)|base.B2i32(uint32(f|32+-97) < 6) == 0 {
		goto c
	}
	H = e + -48
	if uint32(H) <= 9 {
		r = H
		goto j
	}
	if 5 < uint32(e+-65) {
		goto u
	}
	r = e + -55
j:
	I = f + -48
	if uint32(I) <= 9 {
		s = I
		goto k
	}
	if 5 < uint32(f+-65) {
		goto v
	}
	s = f + -55
k:
	V = base.I32_extend8_s(r)<<4 | base.I32_extend8_s(s)
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(V)
	u = c + 3
	goto f
u:
	r = e + -87
	goto j
v:
	s = f + -87
	goto k
i:
	Y = 61
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(Y)
	u = G
	goto f
h:
	c = h + -15
	goto b
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	if X != 10 {
		goto h
	}
	c = h + -14
	goto b
g:
	h = h + 1
	goto s
}
func Fn2583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, c, i, K, o, p, L, j, N, O, P, Q, R, q, r int32
	var s, t, k, S, T, u, v, U, V, w, x, W, l, X, Y, y int32
	var Z, aa, n, ab, z, A, ac, ad, d, e, f, g, ae, B, C, D int32
	var E, F, af, ag, ah, ai, G, H, I, aj, ak, al int32
	h = 0
	J = m.G0
	c = J - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(i+-5) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	d = 1
	e = h
	f = o
	g = o
b:
	m.StepsLeft = b - 1
	Fn3421(m, d, e, 0, f, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	ak = Fn707(m, S, x+16, W, aj, I, H)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto d
c:
	G = 0
	H = G
	I = G
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto c
	}
	E = 16
	F = C + E
	m.StepsLeft = b - 1
	af = Fn1797(m, F, D, c+E, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = ah
	I = c + 16
	goto e
h:
	p = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 9 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = *(*int32)(unsafe.Add(a, _consts[52]))
	if N == O {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	if P == Q {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[32]))
	if r != 0 {
		goto k
	}
	s = 9
l:
	if r != 0 {
		goto m
	}
	t = 14
n:
	d = s
	e = q
	f = t
	g = p
	goto b
a:
	m.StepsLeft = b
	return
g:
	k = l0 + 64
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 6 {
		goto o
	}
	w = k
p:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if i == 2 {
		goto c
	}
	l = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X != 4 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
r:
	if i != 4 {
		goto c
	}
	n = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab != 6 {
		goto s
	}
	B = n
	goto f
k:
	s = q
	goto l
m:
	t = 0
	goto n
o:
	u = c + 16
	v = 2
	m.StepsLeft = b - 1
	U = Fn3453(m, k, u, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		w = u
		goto p
	}
	d = 9
	e = v
	f = 4
	g = k
	goto b
q:
	y = 3
	m.StepsLeft = b - 1
	Z = Fn3446(m, l, c+76, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto r
	}
	d = 9
	e = y
	f = 0
	g = l
	goto b
s:
	z = c + 16
	A = 4
	m.StepsLeft = b - 1
	ac = Fn3453(m, n, z, A)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		B = z
		goto f
	}
	d = 9
	e = A
	f = 4
	g = n
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8415201, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn2595(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, s, D, E, F, d, G, o, t, e, H, f, I, J, K int32
	var u, v, w, L, N, p, x, q, y, z, O, P, Q, g, h, i int32
	var j, R, S, k, A, B, l, n, r, T, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	C = m.G0
	c = C - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 2 {
		d = s
		goto h
	}
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8511627, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, _consts[32]))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	d = F
h:
	if 4294967292 < uint32(d+-5) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	g = o
	h = 1
	i = o
	j = o
c:
	m.StepsLeft = a - 1
	Fn3421(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	r = Fn2594(m, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8397493, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	if d == 4 {
		goto k
	}
	A = 0
l:
	if k != 0 {
		goto m
	}
	B = 0
n:
	l = B
	n = A
	goto e
o:
	S = *(*int32)(unsafe.Add(b, uint32(q)))
	k = S
	goto d
i:
	t = l0 + 48
	e = 9
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H != e {
		g = 14
		h = e
		i = t
		j = 1
		goto c
	}
	f = l0 + 64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch I + -6 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	w = 2
	m.StepsLeft = a - 1
	L = Fn3453(m, f, c+8, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto r
	}
	g = 26
	h = e
	i = f
	j = w
	goto c
f:
	if d != 2 {
		goto s
	}
	x = 0
	l = x
	n = x
	goto e
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = u
	p = v
	goto f
q:
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	u = 0
	v = K
	goto g
p:
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	u = J
	v = 0
	goto g
r:
	p = 0
	goto f
s:
	q = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if y == 6 {
		goto o
	}
	if y == 1 {
		k = 0
		goto d
	}
	z = 3
	m.StepsLeft = a - 1
	O = Fn3453(m, q, c+12, z)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
		k = Q
		goto d
	}
	g = 5
	h = e
	i = q
	j = z
	goto c
k:
	A = l0 + 96
	goto l
m:
	B = k + 16
	goto n
j:
	if p == 0 {
		goto t
	}
	if l == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn3433(m, 3, 8393856, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
t:
	if l != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn3433(m, 3, 8472444, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	if n == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn3433(m, 4, 8393920, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = a - 1
	X = Fn2596(m, r, p)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
v:
	if n != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn3433(m, 4, 8472510, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
x:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn2976(m, r, ab+16, l, n)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
}
func Fn2622(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, c, f, I, t, g, J, u, v, K, L, w, N, h, O int32
	var x, i, y, P, Q, j, k, l, n, R, d, o, S, e, T, U int32
	var V, z, A, W, X, Y, Z, aa, B, C, ab, ac, ad, ae, p, af int32
	var D int32
	var E, F, G, q, r, ag, ah, ai, aj int64
	_, _ = T, V
	s = 0
	H = m.G0
	c = H - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(s)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) < 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 0
	j = s
	k = 1
	l = t
	n = t
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, j, 0, n, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + 56
	S = m.G0
	e = S - 16
	m.G0 = e
	if o == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	T = Fn6949(m, 0, 1000, e+8)
	a = m.M
	b = m.StepsLeft
	E = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = 1000000000
	G = base.I64_div_u_s(E, F)
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	U = base.I32_div_u_s(base.I32_wrap_i64(E-G*F), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(U)
g:
	m.G0 = e + 16
	q = *(*int64)(unsafe.Add(a, uint32(c)+64))
	r = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ag = *(*int64)(unsafe.Add(a, _consts[54]))
	if r != ag {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, _consts[55]))
	if q == ah {
		goto b
	}
h:
	V = 0
	*(*int64)(unsafe.Add(a, _consts[55])) = q
	*(*int64)(unsafe.Add(a, _consts[54])) = r
	ai = base.I64_rem_s(q, int64(1048576))
	z = base.I32_wrap_i64(ai)
	A = base.I32_wrap_i64(r)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+79)))
	if W != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	X = Fn1122(m, c+52, 4, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	C = Z
k:
	*(*float64)(unsafe.Add(a, uint32(c+16))) = base.F64_mul(base.F64_div(base.F64_convert_i32_u(C), float64(4.294967295e+09)), float64(10))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	ab = Fn5314(m, 0, 8530499, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = ab
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if af&64 != 0 {
		goto m
	}
	D = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto f
e:
	if f != 0 {
		goto o
	}
	d = 8581403
	goto b
a:
	m.StepsLeft = b
	return
o:
	g = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto p
	}
	w = g
q:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	h = N + 16
	if f != 2 {
		d = h
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch O + -2 {
	case 0:
		goto r
	case 1:
		x = 1
		goto d
	default:
	}
	i = 2
	y = l0 + 64
	m.StepsLeft = b - 1
	P = Fn3443(m, y, c+79, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = h
		goto b
	}
	j = i
	k = 9
	l = y
	n = i
	goto c
p:
	u = c + 56
	v = 1
	m.StepsLeft = b - 1
	K = Fn3453(m, g, u, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		w = u
		goto q
	}
	j = v
	k = 9
	l = g
	n = 4
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(x)
	d = h
	goto b
r:
	x = 0
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	ad = Fn5314(m, 0, 8395050, c+32)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = ad
	goto l
j:
	m.StepsLeft = b - 1
	aj = Fn1383(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = base.I32_wrap_i64(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	C = B
	goto k
m:
	D = 6
	goto n
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, E, ag, F, i, u, v, ah, n, o, ai, w, x, G int32
	var p, g, aj, H, I, ak, J, f, al, am, an, ao, ap, h, K, aq int32
	var L, N, j, ar, as, O, P, k, at, l, au, av, aw, Q, ax, R int32
	var ay, S, T, q, az, aA, r, aB, aC, aD, aE, aF, e, U, V, aG int32
	var aH, y, z, aI, W, A, X, s, t, aJ, Y, aK, aL, Z, B, aa int32
	var C, D, aM, aN, aO, aP, aQ, aR, d, aS, aT, ab, aU, ac, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, ad, a3, a4, a5, a6, a7, a8, a9 int32
	_, _, _, _, _ = am, ao, aG, a5, a8
	ae = m.G0
	c = ae - 16
	m.G0 = c
	switch l3 + -1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(K) {
		goto p
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	N = aq
q:
	if 57 < base.I32_extend8_s(N) {
		e = h
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	ar = Fn5102(m, h+16, K, j, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 4 {
		e = O
		goto e
	}
	P = 0
	m.StepsLeft = b - 1
	k = Fn7203(m, O+16, P, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if au&4 == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(av) <= uint32(k) {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Q = aw + k<<4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if ax != 0 {
		r = Q
		goto i
	}
h:
	r = 0
i:
	if r != 0 {
		d = r
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aE = Fn5239(m, aD, k, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
f:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS == 7 {
		goto s
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aT == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	aX = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
s:
	if l2 == 0 {
		goto t
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aZ != 6 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if a1 != 0 {
		goto k
	}
t:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a2 == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a5 = Fn5240(m, a4, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
n:
	if l1 == 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if af == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 47 < u {
		goto w
	}
	if u != 45 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ah+-58)&255) < 246 {
		goto d
	}
w:
	n = i + 16
	o = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(ai == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if uint32(v) < 2 {
		goto x
	}
	if x == 48 {
		f = o
		goto c
	}
x:
	G = v - w
	if 10 < G {
		f = o
		goto c
	}
	if x < 51 {
		goto y
	}
	if G == 10 {
		f = o
		goto c
	}
y:
	p = w + 1
	g = x + -48
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if v != p {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj != 45 {
		goto B
	}
	H = 0
	if g+-1 < H {
		f = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - g
C:
	f = 1
c:
	if f == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	am = Fn5242(m, F, al, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	ao = Fn5226(m, F, i, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	J = (ak + -48) & 255
	if 9 < uint32(J) {
		f = o
		goto c
	}
	p = p + 1
	g = g*10 + J
	goto z
B:
	I = 0
	if g < I {
		f = I
		goto c
	}
	goto C
a:
	m.StepsLeft = b
	return
e:
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V != 0 {
		y = V
		goto D
	}
	m.StepsLeft = b - 1
	aG = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aH
D:
	z = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z+(aI|y)<<2)))
	if W == -1 {
		goto l
	}
	A = z + W
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X == e {
		C = A
		goto m
	}
	s = A
	t = X
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aJ != y {
		goto g
	}
	if t == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y != aK {
		goto g
	}
	m.StepsLeft = b - 1
	aL = Fn7207(m, t+16, e+16, Y)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		C = s
		goto m
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == -1 {
		goto l
	}
	B = z + Z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa != e {
		s = B
		t = aa
		goto E
	}
	C = B
m:
	D = C
F:
	if D != 0 {
		d = D
		goto f
	}
	m.StepsLeft = b - 1
	aM = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aQ = Fn5228(m, aO, aP, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto f
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if L == 48 {
		e = h
		goto e
	}
	N = L
	goto q
r:
	R = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = R + (ay|k)<<2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == -1 {
		goto h
	}
	q = R + T
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if az != k {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aA == 0 {
		r = q
		goto i
	}
H:
	S = q + 12
	goto G
l:
	D = 0
	goto F
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a8 = Fn3496(m, a7, l2, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aA, c, aB, J, y, K, aC, aD, aE, aF, L, z, aG, aH, aI, d int32
	var aJ, l, aK, n, aL, o, aM, A, e, N, O, P, Q, B, R, S int32
	var T, C, U, V, aN, i, W, aO, aP, aQ, aR, aS, aT, p, aU, q int32
	var aV, X, r, aW, D, f, Y, Z, aa, ab, E, ac, ad, ae, F, af int32
	var ag, aX, j, ah, ai, g, aY, aZ, s, a0, t, a1, aj, u, a2, G int32
	var h, ak, al, am, an, H, ao, ap, aq, I, ar, as, a3, k, v, w int32
	var at, a4, a5, au, av, a6, a7, aw, a8, a9, ba, bb, bc, bd, ax, ay int32
	var be, az int32
	var bf, bg, x int64
	aA = m.G0
	c = aA - 8240
	m.G0 = c
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aB != 0 {
		goto l
	}
	az = -1
m:
	m.G0 = c + 8240
	m.StepsLeft = a
	return az
l:
	J = c + 32
	y = *(*int32)(unsafe.Add(b, _consts[56]))
	if J != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	K = Fn7217(m, y)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		L = K
		goto h
	}
	aC = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = 48
	z = aC
i:
	if z != 0 {
		goto o
	}
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(aG)
o:
	m.StepsLeft = a - 1
	aH = Fn5425(m, c+32)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = aH
	d = c + 32
	if d&3 == 0 {
		e = d
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aJ != 0 {
		goto p
	}
	W = d - d
q:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = W
	m.StepsLeft = a - 1
	aO = Fn267(m, c+24, l0, 0, 2)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	aQ = Fn1122(m, c+4136, 8, 0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto r
	}
	m.StepsLeft = a - 1
	bf = Fn1383(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[57]))) = bf
r:
	if l1&3 == 0 {
		f = l1
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aT != 0 {
		goto s
	}
	ah = l1 - l1
t:
	ai = ah + 14
	m.StepsLeft = a - 1
	g = Fn5415(m, ai)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l1&3 == 0 {
		h = l1
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aZ != 0 {
		goto u
	}
	v = l1 - l1
v:
	if v == 0 {
		goto w
	}
	base.MemoryCopy(m, g, l1, v)
w:
	bg = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[57])))
	w = g + v
	x = bg
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = w + 1
	if uint32(g+ai) <= uint32(at) {
		goto y
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(x)&31)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(a4)
	w = at
	x = int64(uint64(x) >> 5)
	goto x
h:
	z = L
	goto i
n:
	m.StepsLeft = a - 1
	aD = Fn7221(m, y)
	b = m.M
	a = m.StepsLeft
	if !(uint32(aD+1) <= 4096) {
		aE = 0
		*(*int32)(unsafe.Add(b, _consts[0])) = 68
		z = aE
		goto i
	}
	m.StepsLeft = a - 1
	aF = Fn7215(m, J, y)
	b = m.M
	a = m.StepsLeft
	L = aF
	goto h
a:
	m.StepsLeft = a
	return 0
e:
	W = i - d
	goto q
b:
	N = e + -5
	O = e + -4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	B = O + P
	R = *(*int32)(unsafe.Add(b, uint32(B)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = B
		goto z
	}
	T = Q
	C = B
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aN != 0 {
		T = V
		C = C + U
		goto A
	}
	i = V
	goto e
p:
	l = c + 33
	if l&3 == 0 {
		e = l
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aK == 0 {
		i = l
		goto e
	}
	n = c + 34
	if n&3 == 0 {
		e = n
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aL == 0 {
		i = n
		goto e
	}
	o = c + 35
	if o&3 == 0 {
		e = o
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aM == 0 {
		i = o
		goto e
	}
	A = c + 36
	if A&3 != 0 {
		i = A
		goto e
	}
	e = A
	goto b
k:
	m.StepsLeft = a - 1
	Fn5416(m, ay)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	az = ax
	goto m
j:
	bd = *(*int32)(unsafe.Add(b, uint32(c)+24))
	ax = -1
	ay = bd
	goto k
f:
	ah = j - l1
	goto t
c:
	Y = f + -5
	Z = f + -4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	E = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(E)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = E
		goto B
	}
	ae = ab
	F = E
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aX != 0 {
		ae = ag
		F = F + af
		goto C
	}
	j = ag
	goto f
s:
	p = l1 + 1
	if p&3 == 0 {
		f = p
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aU == 0 {
		j = p
		goto f
	}
	q = l1 + 2
	if q&3 == 0 {
		f = q
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aV == 0 {
		j = q
		goto f
	}
	X = 3
	r = l1 + X
	if r&X == 0 {
		f = r
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aW == 0 {
		j = r
		goto f
	}
	D = l1 + 4
	if D&3 != 0 {
		j = D
		goto f
	}
	f = D
	goto c
g:
	v = k - l1
	goto v
d:
	ak = h + -5
	al = h + -4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 4
	an = ak + am
	H = al + am
	ao = *(*int32)(unsafe.Add(b, uint32(H)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = H
		goto D
	}
	aq = an
	I = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = aq + ar
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if a3 != 0 {
		aq = as
		I = I + ar
		goto E
	}
	k = as
	goto g
u:
	s = l1 + 1
	if s&3 == 0 {
		h = s
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a0 == 0 {
		k = s
		goto g
	}
	t = l1 + 2
	if t&3 == 0 {
		h = t
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if a1 == 0 {
		k = t
		goto g
	}
	aj = 3
	u = l1 + aj
	if u&aj == 0 {
		h = u
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if a2 == 0 {
		k = u
		goto g
	}
	G = l1 + 4
	if G&3 != 0 {
		k = G
		goto g
	}
	h = G
	goto d
y:
	a5 = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(a5)
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[57]))) = x
	au = -1
	av = *(*int32)(unsafe.Add(b, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(av+a6+au))))
	*(*int32)(unsafe.Add(b, uint32(c))) = av
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if a7 == 47 {
		goto F
	}
	aw = 8556314
G:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aw
	m.StepsLeft = a - 1
	a8 = Fn536(m, c+4144, 4096, 8519813, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 4096 {
		goto H
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto j
F:
	aw = 8581403
	goto G
H:
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	bb = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn5416(m, bb)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ax = au
	ay = g
	goto k
}
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, ac, c, C, D, E, s, g, t, u, j, v, ad, ae, F, G int32
	var H, I, k, l, af, ag, ah, J, K, w, h, x, y, n, z, ai int32
	var aj, L, N, O, P, o, p, ak, al, am, Q, d, an, ao, R, e int32
	var ap, aq, ar, q, S, as, at, T, au, av, U, aw, V, ax, ay, az int32
	var A, W, X, aA, aB, aC, Y, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, B, Z, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, i, a2, a3, a4, aa, ab, a5, f int32
	_ = aR
	r = 0
	ac = m.G0
	c = ac - 480
	m.G0 = c
	if l1 == r {
		f = r
		goto b
	}
	if l2 == 0 {
		f = r
		goto b
	}
	C = 0
	D = 8556296
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if E == 0 {
		I = D
		goto g
	}
	s = l1 + 1
	g = D
	t = 6
	u = E
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = u & 255
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v == 0 {
		k = g
		l = j
		goto d
	}
	if t == 0 {
		k = g
		l = j
		goto d
	}
	if u&255 == v {
		goto i
	}
	m.StepsLeft = a - 1
	ad = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ae = Fn7086(m, v)
	b = m.M
	a = m.StepsLeft
	if ad != ae {
		k = g
		l = j
		goto d
	}
i:
	F = 1
	G = g + F
	H = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if H != 0 {
		s = s + F
		g = G
		t = t + -1
		u = H
		goto h
	}
	I = G
g:
	k = I
	l = 0
d:
	m.StepsLeft = a - 1
	af = Fn7086(m, l)
	b = m.M
	a = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	ah = Fn7086(m, ag)
	b = m.M
	a = m.StepsLeft
	J = 8556296
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if K == 0 {
		P = J
		goto j
	}
	w = l2 + 1
	h = J
	x = 6
	y = K
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = y & 255
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if z == 0 {
		o = h
		p = n
		goto e
	}
	if x == 0 {
		o = h
		p = n
		goto e
	}
	if y&255 == z {
		goto l
	}
	m.StepsLeft = a - 1
	ai = Fn7086(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn7086(m, z)
	b = m.M
	a = m.StepsLeft
	if ai != aj {
		o = h
		p = n
		goto e
	}
l:
	L = 1
	N = h + L
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if O != 0 {
		w = w + L
		h = N
		x = x + -1
		y = O
		goto k
	}
	P = N
j:
	o = P
	p = 0
e:
	m.StepsLeft = a - 1
	ak = Fn7086(m, p)
	b = m.M
	a = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	am = Fn7086(m, al)
	b = m.M
	a = m.StepsLeft
	if af-ah != 0 {
		goto m
	}
	Q = 7
n:
	d = l1 + Q
	m.StepsLeft = a - 1
	an = Fn2813(m, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		f = C
		goto b
	}
	if ak-am != 0 {
		goto o
	}
	R = 7
p:
	e = l2 + R
	m.StepsLeft = a - 1
	ap = Fn2813(m, e)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		f = C
		goto b
	}
	ar = m.G0
	q = ar - 16
	m.G0 = q
	m.StepsLeft = a - 1
	S = Fn7001(m, d, q+8, 28034736, 28034740, 1)
	b = m.M
	a = m.StepsLeft
	if S == -1 {
		goto f
	}
	as = *(*int32)(unsafe.Add(b, _consts[48]))
	at = 28034728
	m.StepsLeft = a - 1
	T = Fn7001(m, e, q+12, at, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if T == -1 {
		goto f
	}
	au = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	av = Fn6995(m, S, as, T, au)
	b = m.M
	a = m.StepsLeft
	U = av
q:
	m.G0 = q + 16
	if U != -1 {
		goto r
	}
	aw = 0
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	if V != 75 {
		goto s
	}
	m.StepsLeft = a - 1
	ax = Fn2895(m, d, e)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto t
	}
	az = m.G0
	A = az - 16
	m.G0 = A
	m.StepsLeft = a - 1
	W = Fn7001(m, d, A+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	X = -1
	if W != X {
		goto u
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 44
	Y = X
v:
	m.G0 = A + 16
	if Y != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	aD = 0
	aE = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	aF = Fn1803(m, aE, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aF
	m.StepsLeft = a - 1
	Fn6843(m, 0, d, e, 2, 8435481, c+16)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, _consts[0]))
	if aI != 63 {
		i = aD
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	aJ = 0
	aK = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	aL = Fn1803(m, aK, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = aL
	m.StepsLeft = a - 1
	Fn6843(m, 0, d, e, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, _consts[0]))
	if aO != 63 {
		i = aJ
		goto c
	}
	aP = m.G0
	B = aP - 16
	m.G0 = B
	m.StepsLeft = a - 1
	Z = Fn7001(m, d, B+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if Z != -1 {
		goto x
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 44
y:
	m.G0 = B + 16
	i = 1
c:
	f = i
b:
	m.G0 = c + 480
	m.StepsLeft = a
	return f
m:
	Q = 0
	goto n
a:
	m.StepsLeft = a
	return 0
o:
	R = 0
	goto p
r:
	aa = 1
	ab = 0
	m.StepsLeft = a - 1
	Fn2447(m, aa, ab, ab)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = aa
	goto b
f:
	*(*int32)(unsafe.Add(b, _consts[0])) = 44
	U = -1
	goto q
s:
	m.StepsLeft = a - 1
	a2 = Fn1803(m, V, c+224, 256)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = a2
	m.StepsLeft = a - 1
	Fn6843(m, 0, d, e, 2, 8435481, c+64)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = aw
	goto b
t:
	aX = 0
	aY = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	aZ = Fn1803(m, aY, c+224, 256)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aZ
	m.StepsLeft = a - 1
	Fn6843(m, 0, d, e, 2, 8435481, c+48)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	i = aX
	goto c
w:
	aS = 0
	aT = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	aU = Fn1803(m, aT, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = aU
	m.StepsLeft = a - 1
	Fn6843(m, 0, d, e, 2, 8435481, c+32)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	i = aS
	goto c
u:
	aA = 0
	aB = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	aC = Fn6992(m, W, aB, c+80, aA)
	b = m.M
	a = m.StepsLeft
	Y = aC
	goto v
x:
	aQ = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	aR = Fn6996(m, Z, aQ)
	b = m.M
	a = m.StepsLeft
	goto y
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bd, c, be, d, bf, G, v, H, aj, e, I, q, g, ak, h, bg int32
	var bh, bi, bj, bk, bl, bm, bn, o, bo, al, J, bp, am, K, bq, an int32
	var L, br, ao, N, bs, ap, O, bt, aq, ar, bu, P, as, bv, at, au int32
	var w, bw, Q, bx, by, R, i, bz, av, aw, ax, ay, az, S, aA, aB int32
	var T, U, V, aC, f, bA, x, bB, y, bC, aD, z, bD, W, p, aE int32
	var aF, aG, aH, X, aI, aJ, aK, Y, aL, aM, bE, r, aN, aO, Z, aP int32
	var aa, aQ, aR, j, bF, bG, aS, aT, aU, ab, aV, ac, ad, bH, bI, bJ int32
	var bK, bL, aW, ae, aX, af, aY, aZ, k, a0, bM, bN, s, a1, A, ag int32
	var B, a2, a3, bO, bP, bQ, bR, bS, bT, bU, bV, a4, l, a5, bW, bX int32
	var t, a6, C, ah, D, a7, a8, bY, bZ, b0, n, a9, b1, b2, u, ba int32
	var E, ai, F, bb, bc, b3, b4, b5, b6 int32
	_, _ = bJ, bL
	bd = m.G0
	c = bd - 304
	m.G0 = c
	be = *(*int32)(unsafe.Add(b, _consts[32]))
	if be != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5425(m, l1)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l0 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	G = *(*int32)(unsafe.Add(b, _consts[59]))
	if G == 0 {
		goto i
	}
	v = c + 48
	H = 4
	aj = 0
	e = 5381
	I = aj
	q = aj
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = v + I
	ak = H + q
	if uint32(ak) < 8 {
		goto v
	}
	h = 33
	bg = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	bh = int32(*(*int8)(unsafe.Add(b, uint32(g+1))))
	bi = int32(*(*int8)(unsafe.Add(b, uint32(g+2))))
	bj = int32(*(*int8)(unsafe.Add(b, uint32(g+3))))
	bk = int32(*(*int8)(unsafe.Add(b, uint32(g+4))))
	bl = int32(*(*int8)(unsafe.Add(b, uint32(g+5))))
	bm = int32(*(*int8)(unsafe.Add(b, uint32(g+6))))
	bn = int32(*(*int8)(unsafe.Add(b, uint32(g+7))))
	e = (((((((e*h+bg)*h+bh)*h+bi)*h+bj)*h+bk)*h+bl)*h+bm)*h + bn
	I = I + 8
	q = q + -8
	goto u
d:
	m.G0 = c + 304
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto d
t:
	if d != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8497905
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	Fn6842(m, 0, d, 2, 8434143, c)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto j
i:
	if l0 != 11157616 {
		a4 = 8507140
		goto y
	}
	bT = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	bU = Fn1803(m, bT, c+48, 256)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a4 = bU
y:
	if d != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	m.StepsLeft = a - 1
	Fn6842(m, 0, d, 2, 8434143, c+16)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto j
B:
	if R == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(R)))
	bz = *(*int32)(unsafe.Add(b, uint32(i)+8))
	av = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if av != 0 {
		goto C
	}
	aw = 1
D:
	ax = bz + -1
	ay = c + 48
	if ay != 0 {
		goto E
	}
	az = i + 24
F:
	S = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(az))) = S
	if S != 0 {
		goto G
	}
	aA = 0
H:
	aB = 0
	T = aA
	U = aB
	V = aB
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 0 {
		goto J
	}
	if U < ax {
		goto K
	}
	aC = 0
L:
	f = *(*int32)(unsafe.Add(b, uint32(T)))
	if f&3 == 0 {
		p = f
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bA != 0 {
		goto M
	}
	aN = f - f
N:
	aO = c + 48
	if aO != 0 {
		goto O
	}
	Z = i + 24
P:
	aP = *(*int32)(unsafe.Add(b, uint32(Z)))
	if aP != 0 {
		goto Q
	}
	aR = 0
R:
	T = aR
	U = U + 1
	V = aC + V + aN
	goto I
v:
	o = v - q
	switch ak {
	default:
		P = e
	case 1:
		goto S
	case 2:
		ap = e
		O = o
		goto k
	case 3:
		goto T
	case 4:
		an = e
		L = o
		goto l
	case 5:
		goto U
	case 6:
		al = e
		J = o
		goto m
	case 7:
		goto V
	}
W:
	as = *(*int32)(unsafe.Add(b, uint32(G)+16))
	bv = *(*int32)(unsafe.Add(b, uint32(G)+12))
	at = as + (bv|P)<<2
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(at)))
	if au != -1 {
		goto Y
	}
	R = 0
Z:
	goto B
n:
	bu = int32(*(*int8)(unsafe.Add(b, uint32(ar))))
	P = aq*33 + bu
	goto W
k:
	bt = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	aq = ap*33 + bt
	ar = O + 1
	goto n
o:
	bs = int32(*(*int8)(unsafe.Add(b, uint32(N))))
	ap = ao*33 + bs
	O = N + 1
	goto k
l:
	br = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	ao = an*33 + br
	N = L + 1
	goto o
p:
	bq = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	an = am*33 + bq
	L = K + 1
	goto l
m:
	bp = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	am = al*33 + bp
	K = J + 1
	goto p
V:
	bo = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	al = e*33 + bo
	J = v - q + 1
	goto m
S:
	aq = e
	ar = o
	goto n
T:
	ao = e
	N = o
	goto o
U:
	am = e
	K = o
	goto p
Y:
	w = as + au
	bw = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if bw != P|-2147483648 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(w)+20))
	if Q == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	if bx != H {
		goto e
	}
	m.StepsLeft = a - 1
	by = Fn7207(m, Q+16, v, H)
	b = m.M
	a = m.StepsLeft
	if by == 0 {
		R = w
		goto Z
	}
e:
	at = w + 12
	goto X
C:
	aw = 7
	goto D
E:
	az = ay
	goto F
G:
	aA = S + 8
	goto H
J:
	m.StepsLeft = a - 1
	j = Fn5415(m, V+1)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(bG)
	if av != 0 {
		goto aa
	}
	aS = 8581385
ab:
	aT = c + 48
	if aT != 0 {
		goto ac
	}
	aU = i + 24
ad:
	ab = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(aU))) = ab
	if ab != 0 {
		goto ae
	}
	aV = 0
af:
	ac = aV
	ad = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac == 0 {
		goto ah
	}
	bH = *(*int32)(unsafe.Add(b, uint32(ac)))
	m.StepsLeft = a - 1
	bI = Fn7221(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bJ = Fn7215(m, j+bI, bH)
	b = m.M
	a = m.StepsLeft
	if !(ax <= ad) {
		m.StepsLeft = a - 1
		bK = Fn7221(m, j)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		bL = Fn7215(m, j+bK, aS)
		b = m.M
		a = m.StepsLeft
	}
	aW = c + 48
	if aW != 0 {
		goto ai
	}
	ae = i + 24
aj:
	aX = *(*int32)(unsafe.Add(b, uint32(ae)))
	if aX != 0 {
		goto ak
	}
	aZ = 0
al:
	ac = aZ
	ad = ad + 1
	goto ag
K:
	aC = aw
	goto L
c:
	aN = r - f
	goto N
b:
	aE = p + -5
	aF = p + -4
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = 4
	aH = aE + aG
	X = aF + aG
	aI = *(*int32)(unsafe.Add(b, uint32(X)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = X
		goto am
	}
	aK = aH
	Y = X
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = 1
	aM = aK + aL
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bE != 0 {
		aK = aM
		Y = Y + aL
		goto an
	}
	r = aM
	goto c
M:
	x = f + 1
	if x&3 == 0 {
		p = x
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bB == 0 {
		r = x
		goto c
	}
	y = f + 2
	if y&3 == 0 {
		p = y
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bC == 0 {
		r = y
		goto c
	}
	aD = 3
	z = f + aD
	if z&aD == 0 {
		p = z
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bD == 0 {
		r = z
		goto c
	}
	W = f + 4
	if W&3 != 0 {
		r = W
		goto c
	}
	p = W
	goto b
Q:
	aa = *(*int32)(unsafe.Add(b, uint32(aP)))
	*(*int32)(unsafe.Add(b, uint32(Z))) = aa
	if aa != 0 {
		goto ao
	}
	aQ = 0
ap:
	aR = aQ
	goto R
O:
	Z = aO
	goto P
ao:
	aQ = aa + 8
	goto ap
aa:
	aS = 8579942
	goto ab
ac:
	aU = aT
	goto ad
ae:
	aV = ab + 8
	goto af
ah:
	if d != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l2
	m.StepsLeft = a - 1
	Fn6842(m, 0, d, 2, 8434143, c+32)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, j)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
ak:
	af = *(*int32)(unsafe.Add(b, uint32(aX)))
	*(*int32)(unsafe.Add(b, uint32(ae))) = af
	if af != 0 {
		goto as
	}
	aY = 0
at:
	aZ = aY
	goto al
ai:
	ae = aW
	goto aj
as:
	aY = af + 8
	goto at
aq:
	k = d
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if a0 == 58 {
		goto av
	}
	if a0 == 0 {
		goto f
	}
q:
	k = k + 1
	goto au
f:
	goto ar
av:
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	if bM != 47 {
		goto q
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(k)+2)))
	if bN != 47 {
		goto q
	}
	s = k + 3
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a1 == 0 {
		goto f
	}
	if a1 != 64 {
		goto ax
	}
	A = 3
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = k + A
	if 2 < uint32(A+-3) {
		goto az
	}
	if uint32(ag) < uint32(s) {
		goto aA
	}
az:
	B = 0
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = ag + B
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(s+B))))
	if a3 == 0 {
		goto aC
	}
	*(*uint8)(unsafe.Add(b, uint32(a2))) = uint8(a3)
	B = B + 1
	goto aB
ax:
	s = s + 1
	goto aw
aA:
	bP = 46
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(bP)
	A = A + 1
	goto ay
aC:
	bO = 0
	*(*uint8)(unsafe.Add(b, uint32(a2))) = uint8(bO)
	goto f
z:
	l = d
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if a5 == 58 {
		goto aE
	}
	if a5 == 0 {
		goto g
	}
r:
	l = l + 1
	goto aD
g:
	goto A
aE:
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(l)+1)))
	if bW != 47 {
		goto r
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(l)+2)))
	if bX != 47 {
		goto r
	}
	t = l + 3
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if a6 == 0 {
		goto g
	}
	if a6 != 64 {
		goto aG
	}
	C = 3
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = l + C
	if 2 < uint32(C+-3) {
		goto aI
	}
	if uint32(ah) < uint32(t) {
		goto aJ
	}
aI:
	D = 0
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = ah + D
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(t+D))))
	if a8 == 0 {
		goto aL
	}
	*(*uint8)(unsafe.Add(b, uint32(a7))) = uint8(a8)
	D = D + 1
	goto aK
aG:
	t = t + 1
	goto aF
aJ:
	bZ = 46
	*(*uint8)(unsafe.Add(b, uint32(ah))) = uint8(bZ)
	C = C + 1
	goto aH
aL:
	bY = 0
	*(*uint8)(unsafe.Add(b, uint32(a7))) = uint8(bY)
	goto g
w:
	n = d
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if a9 == 58 {
		goto aN
	}
	if a9 == 0 {
		goto h
	}
s:
	n = n + 1
	goto aM
h:
	goto x
aN:
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	if b1 != 47 {
		goto s
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(n)+2)))
	if b2 != 47 {
		goto s
	}
	u = n + 3
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ba == 0 {
		goto h
	}
	if ba != 64 {
		goto aP
	}
	E = 3
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = n + E
	if 2 < uint32(E+-3) {
		goto aR
	}
	if uint32(ai) < uint32(u) {
		goto aS
	}
aR:
	F = 0
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ai + F
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(u+F))))
	if bc == 0 {
		goto aU
	}
	*(*uint8)(unsafe.Add(b, uint32(bb))) = uint8(bc)
	F = F + 1
	goto aT
aP:
	u = u + 1
	goto aO
aS:
	b4 = 46
	*(*uint8)(unsafe.Add(b, uint32(ai))) = uint8(b4)
	E = E + 1
	goto aQ
aU:
	b3 = 0
	*(*uint8)(unsafe.Add(b, uint32(bb))) = uint8(b3)
	goto h
}
func Fn3053(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, d, q, g, E, F, G, h, H, i, j, I, r, k, l int32
	var n, s, t, u, v, w, o, x, J, p, K, y, L, N, z, O int32
	var e, P, A, Q, R, S, T, U, V, f, B, W, C, X int32
	var Y int64
	D = m.G0
	c = D - 112
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if q&4194304 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + -48
a:
	m.G0 = c + 112
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&262144 == 0 {
		e = d
		goto d
	}
	if q&776 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, _consts[61]))
	if F != G {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, _consts[34]))
	i = *(*int32)(unsafe.Add(a, uint32(H)+96))
	if h == i {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != I {
		goto b
	}
	r = 16
	k = 0
	if j == k {
		o = k
		goto e
	}
	l = h + r
	n = i + r
	s = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if t != u {
		goto i
	}
	v = 1
	w = s + -1
	if w != 0 {
		l = l + v
		n = n + v
		s = w
		goto h
	}
	o = k
e:
	if o != 0 {
		goto b
	}
g:
	if d != 11253396 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = x
	*(*int32)(unsafe.Add(a, _consts[63])) = x
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
d:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if P&776 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 776
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = A
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	Fn3037(m, l0, e, Q, R, c+96)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
m:
	if e != c+8 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&64 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	if B&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	y = 0
	base.MemoryFill(m, c+8, y, int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1454
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g & 22544
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(L)
	Y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	if g&16384 == y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 11157680
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	if d != 11253396 {
		goto p
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = z
	*(*int32)(unsafe.Add(a, _consts[63])) = z
	e = c + 8
	goto d
i:
	o = t - u
	goto e
j:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto k
	}
c:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	e = c + 8
	goto d
l:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn3037(m, l0, e, T, U, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, o, k, G, H, af, ag, I, u, p, ah, ai, l, g, aj, J int32
	var ak, q, al, am, r, s, K, L, an, N, O, v, P, n, t, c int32
	var Q, ao, ap, h, w, aq, R, ar, S, as, x, at, y, au, T, av int32
	var U, aw, V, ax, e, i, ay, W, z, A, B, az, aA, X, Y, Z int32
	var C, aB, aC, d, aa, D, aD, aE, aF, aG, aH, E, ab, f, j, ac int32
	var ad, F int32
	var aI int64
	ae = m.G0
	o = ae - 16
	m.G0 = o
	k = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	G = k & 256
	if G == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	H = Fn3058(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn3064(m, H, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	F = 2
i:
	m.G0 = o + 16
	m.StepsLeft = a
	return F
h:
	I = int32(uint32(G) >> 8)
	u = 0
	if k&4096 == u {
		l = I
		g = u
		goto j
	}
	m.StepsLeft = a - 1
	p = Fn3058(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if p != 0 {
		goto o
	}
	l = 1
	g = u
j:
	if k&32768 == 0 {
		r = l
		s = g
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if aj&32 == 0 {
		r = l
		s = g
		goto d
	}
	if g != 0 {
		q = g
		goto k
	}
	m.StepsLeft = a - 1
	J = Fn3058(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if J != 0 {
		q = J
		goto k
	}
	r = 1
	s = 0
d:
	if k&4194304 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(b, uint32(l3)))
	L = K + 4
	an = *(*int32)(unsafe.Add(b, uint32(K)))
	N = L
	O = L + an<<3
q:
	v = k & 524288
	P = l1 + 16
	n = N
	t = r
	c = s
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if Q&524288 == 0 {
		goto s
	}
	aI = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = aI
	m.StepsLeft = a - 1
	ao = Fn3062(m, l0, l1, l2, o+8)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch ao + 1 {
	default:
		f = 1
		j = c
	case 1:
		ab = c
		goto l
	case 2:
		goto t
	case 3:
		E = c
		goto e
	}
b:
	ac = n + 8
	if uint32(ac) < uint32(O) {
		n = ac
		t = f
		c = j
		goto r
	}
	if f&1 != 0 {
		goto u
	}
	ad = int32(uint32(v) >> 18)
v:
	F = ad
	goto i
a:
	m.StepsLeft = a
	return 0
w:
	m.StepsLeft = a - 1
	Fn3064(m, p, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
o:
	ai = *(*int32)(unsafe.Add(b, _consts[61]))
	if p == ai {
		goto w
	}
	l = I
	g = p
	goto j
k:
	if q != l0 {
		r = l
		s = q
		goto d
	}
	m.StepsLeft = a - 1
	Fn3064(m, q, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
p:
	N = l3
	O = l3 + 8
	goto q
l:
	if v == 0 {
		f = t
		j = ab
		goto b
	}
	F = 0
	goto i
e:
	if v != 0 {
		f = t
		j = E
		goto b
	}
	goto c
s:
	if Q&16777216 != 0 {
		goto x
	}
	f = t
	j = c
	goto b
t:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h = *(*int32)(unsafe.Add(b, uint32(n)))
	w = *(*int32)(unsafe.Add(b, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(b, _consts[34]))
	R = *(*int32)(unsafe.Add(b, uint32(aq)+260))
	ar = *(*int32)(unsafe.Add(b, uint32(R)+12))
	if w != ar {
		goto f
	}
	S = 16
	m.StepsLeft = a - 1
	as = Fn5150(m, h+S, w, R+S, w)
	b = m.M
	a = m.StepsLeft
	if as != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if x == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+18)))
	if at&2 != 0 {
		V = x
		goto m
	}
	e = x
g:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if i != ay {
		goto y
	}
	W = e + 16
	if P != W {
		goto z
	}
	C = 0
n:
	if C == 0 {
		E = c
		goto e
	}
y:
	if c != 0 {
		d = c
		goto A
	}
	m.StepsLeft = a - 1
	aB = Fn3058(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
A:
	aa = 1
	m.StepsLeft = a - 1
	D = Fn3058(m, l2, e)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		f = aa
		j = d
		goto b
	}
	if D == 0 {
		f = aa
		j = d
		goto b
	}
	m.StepsLeft = a - 1
	aE = Fn3059(m, d, D)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		ab = d
		goto l
	}
	m.StepsLeft = a - 1
	Fn3064(m, d, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3064(m, D, e)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = d
	goto e
m:
	ax = *(*int32)(unsafe.Add(b, uint32(V)+4))
	e = ax
	goto g
f:
	y = *(*int32)(unsafe.Add(b, uint32(h)+12))
	au = *(*int32)(unsafe.Add(b, _consts[34]))
	T = *(*int32)(unsafe.Add(b, uint32(au)+256))
	av = *(*int32)(unsafe.Add(b, uint32(T)+12))
	if y != av {
		e = h
		goto g
	}
	U = 16
	m.StepsLeft = a - 1
	aw = Fn5150(m, h+U, y, T+U, y)
	b = m.M
	a = m.StepsLeft
	if aw != 0 {
		e = h
		goto g
	}
	V = l2
	goto m
z:
	z = P
	A = W
	B = i
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto C
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	X = 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[40]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[40]))))
	if Y == Z {
		z = z + X
		A = A + X
		B = B + -1
		goto B
	}
	C = Y - Z
	goto n
C:
	C = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto n
u:
	ad = -1
	goto v
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, w, n, O, x, y, o, z, g, h, P, A, Q, R, B int32
	var p, C, q, i, e, r, d, s, S, D, T, U, V, W, X, Y int32
	var f, Z, aa, ab, ac, ad, t, E, F, ae, u, j, af, ag, ah, ai int32
	var aj, k, G, ak, al, v, l, am, an, ao, H, I, J, K, L, ap int32
	_ = aa
	N = m.G0
	c = N - 96
	m.G0 = c
	w = l0 + 128
	n = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(n+(O|x)<<2)))
	if y == -1 {
		goto f
	}
	o = n + y
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z == l2 {
		q = o
		goto g
	}
	g = o
	h = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if P != x {
		goto c
	}
	if h == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A != Q {
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn7207(m, h+16, l2+16, A)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		q = g
		goto g
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B == -1 {
		goto f
	}
	p = n + B
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C != l2 {
		g = p
		h = C
		goto h
	}
	q = p
g:
	i = q
i:
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == s {
		goto j
	}
	if e&32 != 0 {
		goto k
	}
	if s != l0 {
		goto l
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 7
	if uint32(e&D) < uint32(S&D) {
		goto m
	}
	if e&4 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if T&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn3085(m, l1, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	switch U + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return base.B2i32(i == 0)
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if v&2 == 0 {
		goto p
	}
	l = 8406502
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao&1 != 0 {
		goto q
	}
	H = 8442684
r:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = H
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c+I))) = an + I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if e&4 != 0 {
		goto s
	}
	J = 8502116
t:
	if e&1 != 0 {
		goto u
	}
	K = J
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	L = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + L
	*(*int32)(unsafe.Add(a, uint32(c))) = al + L
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8427619, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 == 0 {
		goto w
	}
	j = 8406510
e:
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = 16
	G = l2 + k
	*(*int32)(unsafe.Add(a, uint32(c+52))) = G
	*(*int32)(unsafe.Add(a, uint32(c+48))) = aj + k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah + k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag + k
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8411824, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = 16
	E = l2 + t
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad + t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ac + t
	F = 64
	m.StepsLeft = b - 1
	Fn5345(m, F, 8427155, c+F)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	goto i
n:
	m.StepsLeft = b - 1
	X = Fn3081(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5403(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b - 1
	aa = Fn5240(m, X, c+80)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn3086(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
w:
	if u&1 != 0 {
		j = 8495796
		goto e
	}
	if u&268435456 != 0 {
		j = 8461127
		goto e
	}
	j = 8416206
	goto e
p:
	if v&1 != 0 {
		l = 8495726
		goto d
	}
	if v&268435456 != 0 {
		l = 8461071
		goto d
	}
	l = 8415985
	goto d
q:
	H = 8581403
	goto r
s:
	J = 8480924
	goto t
u:
	K = 8514846
	goto v
}
func Fn3102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, d, F, G, s, t, u, o, p, H, v, i, I, j, w int32
	var x, g, e, k, J, y, K, f, L, N, h, q, z, O, A, P int32
	var l, Q, R, r, S, T, U, V, B, W, X, C, D, Y, Z, aa int32
	var c int32
	var ab, ac, ad, ae int64
	n = 0
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(F) < uint32(G) {
		c = n
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&4096 != 0 {
		goto h
	}
	if s&4096 != 0 {
		c = n
		goto a
	}
h:
	u = 16384
	o = s & u
	p = t & u
	if p != 0 {
		goto i
	}
	if o != 0 {
		c = n
		goto a
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	v = 14
	i = H + int32(uint32(o)>>(uint(v)%32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = I + int32(uint32(p)>>(uint(v)%32))
	if uint32(j) < uint32(i) {
		goto j
	}
	w = j
k:
	x = 0
	g = x
	e = 2
	k = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == g {
		goto m
	}
	if uint32(i) <= uint32(g) {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	f = J + k
c:
	if uint32(j) <= uint32(g) {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = L + k
p:
	if f == 0 {
		r = e
		goto d
	}
	q = 0
	if h == q {
		c = q
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if z&33554431 == 0 {
		l = e
		goto b
	}
	if z&262143 == 1022 {
		l = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O&33554431 == 0 {
		c = q
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	m.StepsLeft = b - 1
	A = Fn3056(m, l3, d+24, l1, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	switch A {
	case 0:
		c = A
		goto a
	default:
	case 2:
		l = e
		goto b
	}
	l = -1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if (Q^R)&100663296 != 0 {
		c = 0
		goto a
	}
	r = l
d:
	g = g + 1
	e = r
	k = k + 16
	goto l
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
j:
	w = i
	goto k
f:
	c = 0
	goto a
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if S&32 == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if T&32 != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+-5))))
	if V&32 == 0 {
		goto f
	}
	if e == 2 {
		goto r
	}
	B = e
s:
	c = B
	goto a
n:
	y = 0
	if o == y {
		f = y
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	f = K + i<<4 + -16
	goto c
t:
	if f == 0 {
		r = e
		goto d
	}
	goto f
o:
	if p == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = N + j<<4 + -16
	goto p
e:
	m.StepsLeft = b
	return 0
g:
	c = e
	goto a
q:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = -12
	ad = *(*int64)(unsafe.Add(a, uint32(X+C)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(W+C)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ae
	m.StepsLeft = b - 1
	D = Fn3056(m, l1, d+8, l3, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	switch D {
	case 0:
		goto u
	default:
		c = D
		goto a
	case 2:
		goto g
	}
r:
	B = 1
	goto s
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+-8)))
	c = int32(uint32(aa)>>29) & 1
	goto a
}
func Fn3200(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, b, k, l, n, o, e, p, f, g, q, r, s, t, u int32
	var v, d, w, x, y, h int32
	_ = y
	i = 0
	j = m.G0
	b = j - 352
	m.G0 = b
	base.MemoryFill(m, b+24, i, int32(328))
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8494540, 13, 1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 10147712
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	o = 0
	m.StepsLeft = c - 1
	e = Fn3526(m, b+24, o, 536879136)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 1496
	f = 11249620
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = f
	base.MemoryCopy(m, f, int32(10147600), int32(104))
	g = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 1497
	*(*int32)(unsafe.Add(a, _consts[67])) = 1498
	*(*int32)(unsafe.Add(a, _consts[68])) = 8
	*(*int32)(unsafe.Add(a, _consts[69])) = g
	q = *(*int32)(unsafe.Add(a, _consts[70]))
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	base.MemoryFill(m, b+24, g, int32(328))
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = c - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 8447955, 7, 1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 10147888
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	m.StepsLeft = c - 1
	d = Fn3526(m, b+24, 0, 536879136)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	m.StepsLeft = c - 1
	Fn3528(m, d, 3, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = 0
		*(*int32)(unsafe.Add(a, _consts[72])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+252)) = 1499
		*(*int32)(unsafe.Add(a, uint32(d)+248)) = 1500
		h = 11249728
		*(*int32)(unsafe.Add(a, uint32(d)+236)) = h
		base.MemoryCopy(m, h, int32(10147600), int32(100))
		*(*int32)(unsafe.Add(a, _consts[73])) = 1501
		*(*int32)(unsafe.Add(a, _consts[74])) = 1502
		*(*int32)(unsafe.Add(a, _consts[75])) = 1503
		*(*int32)(unsafe.Add(a, _consts[76])) = 1504
		*(*int32)(unsafe.Add(a, _consts[77])) = 1505
		*(*int32)(unsafe.Add(a, _consts[78])) = 1506
		*(*int32)(unsafe.Add(a, _consts[79])) = 1507
		*(*int32)(unsafe.Add(a, _consts[80])) = 48
		*(*int32)(unsafe.Add(a, _consts[81])) = 1508
		*(*int32)(unsafe.Add(a, _consts[82])) = 1509
		m.G0 = b + 352
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn3319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ah, c, G, ai, H, w, aj, ak, I, al, am, an, J, K, L int32
	var ao, ap, x, y, z, A, aq, N, O, P, Q, d, g, R, ar, k int32
	var S, T, l, as, n, U, V, o, at, p, W, X, Y, q, au, Z int32
	var h, e, f, av, r, B, aw, aa, ab, ac, C, D, s, i, j, t int32
	var ad, ax, ae, u, ay, az, aA, aB, aC, aD, af, aE, aF, aG, aH, ag int32
	var aI, E, aJ, aK, v, aL, aM, aN, aO int32
	F = 0
	ah = m.G0
	c = ah - 64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G&-2 == 2 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 0
	x = H
	y = F
	z = 1
	A = H
h:
	m.StepsLeft = b - 1
	Fn3421(m, z, y, 0, x, A)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	m.G0 = c + 64
	m.StepsLeft = b
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(O) < 2 {
		goto f
	}
	P = N + 16
	Q = P + O
	d = P
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q+-2) < uint32(d) {
		goto f
	}
	g = Q + -1 - d
	R = 0
	if d&3 == R {
		goto i
	}
	if g == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar != 58 {
		goto o
	}
	i = d
	j = g
c:
	t = i
	ad = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ax != 58 {
		goto q
	}
	u = t
r:
	if u == 0 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ay != 58 {
		d = u + 1
		goto n
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8405103, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
m:
	w = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 6 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ak
t:
	if G == 2 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch an + -2 {
	case 0:
		goto u
	case 1:
		J = 1
		goto j
	default:
	}
	K = 3
	L = l0 + 80
	m.StepsLeft = b - 1
	ao = Fn3443(m, L, c+39, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto e
	}
	x = 2
	y = K
	z = 9
	A = L
	goto h
a:
	m.StepsLeft = b
	return
s:
	I = 1
	m.StepsLeft = b - 1
	al = Fn3453(m, w, c+60, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto t
	}
	x = 4
	y = I
	z = 9
	A = w
	goto h
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(J)
	goto e
u:
	J = 0
	goto j
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if aA != 1 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8501558, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC != 7 {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if aD == 0 {
		goto k
	}
	af = l0 + 64
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	aF = Fn3320(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3321(m, c, af)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2147483392
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aL&64 != 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	m.StepsLeft = b - 1
	aN = Fn242(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
g:
	u = 0
	goto r
b:
	if h == 0 {
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av == 58 {
		D = e
		s = f
		goto l
	}
	if uint32(f) < 4 {
		D = e
		s = f
		goto l
	}
	r = e
	B = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = aw ^ 976894522
	ab = -2139062144
	if (16843008-aa|aa)&ab != ab {
		i = r
		j = B
		goto c
	}
	ac = r + 4
	C = B + -4
	if 3 < uint32(C) {
		r = ac
		B = C
		goto z
	}
	D = ac
	s = C
l:
	if s == 0 {
		goto g
	}
	i = D
	j = s
	goto c
i:
	h = base.B2i32(g != R)
	e = d
	f = g
	goto b
o:
	k = g + -1
	S = 0
	T = base.B2i32(k != S)
	l = d + 1
	if l&3 == S {
		h = T
		e = l
		f = k
		goto b
	}
	if k == 0 {
		h = T
		e = l
		f = k
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if as == 58 {
		i = l
		j = k
		goto c
	}
	n = g + -2
	U = 0
	V = base.B2i32(n != U)
	o = d + 2
	if o&3 == U {
		h = V
		e = o
		f = n
		goto b
	}
	if n == 0 {
		h = V
		e = o
		f = n
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 58 {
		i = o
		j = n
		goto c
	}
	p = g + -3
	W = 0
	X = base.B2i32(p != W)
	Y = 3
	q = d + Y
	if q&Y == W {
		h = X
		e = q
		f = p
		goto b
	}
	if p == 0 {
		h = X
		e = q
		f = p
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 58 {
		i = q
		j = p
		goto c
	}
	Z = g + -4
	h = base.B2i32(Z != 0)
	e = d + 4
	f = Z
	goto b
q:
	ae = ad + -1
	if ae != 0 {
		t = t + 1
		ad = ae
		goto p
	}
	goto g
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if ag&65280 == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ + 1
A:
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn3350(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, A, b, q, r, s, B, d, C, e, t, u, D, E, f, v int32
	var w, F, g, G, H, x, I, J, K, h, i, j, k, l, L, N int32
	var n, O, y, P, Q, R, S, T, U, z, V, o, W, X int32
	_, _ = Q, S
	p = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 30719
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	r = -3
	if uint32(r) < uint32(q+r) {
		goto f
	}
	s = 1
	m.StepsLeft = c - 1
	Fn3420(m, s, 2)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	h = d
	i = d
	j = s
	k = p
	l = d
c:
	m.StepsLeft = c - 1
	Fn3421(m, j, h, k, i, l)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return
b:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if N == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if y&65280 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
e:
	m.StepsLeft = c - 1
	Q = Fn92(m, 11252944, 11252904)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	S = Fn92(m, 11252960, 11252912)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	goto d
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 1 {
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
i:
	m.StepsLeft = c - 1
	Fn3458(m, b+12)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q == 1 {
		goto b
	}
	g = l0 + 64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G != 4 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	goto b
a:
	m.StepsLeft = c
	return
h:
	t = l0 + 48
	u = 0
	m.StepsLeft = c - 1
	D = Fn3457(m, t, u, b+32, b+12, u, b+4)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto k
	}
	v = 13
l:
	if f != 0 {
		goto m
	}
	w = 9
n:
	h = 1
	i = v
	j = w
	k = f
	l = t
	goto c
k:
	v = 0
	goto l
m:
	w = 12
	goto n
j:
	x = 2
	m.StepsLeft = c - 1
	I = Fn3446(m, g, b+8, x)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = x
	i = 0
	j = 9
	k = K
	l = g
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[83])) = z
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[85])) = V
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[84])) = o
	if z&65280 == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[86])) = X
	goto d
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, f, p, k, G, H, I, J, q, l, K, L, h, r, N int32
	var s, O, P, t, u, v, n, Q, c, d, w, R, o, x, y, S int32
	var z, T, A, B, i, C, j, D, E, U, V, e int32
	var W, X int64
	F = m.G0
	g = F - 16
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&268435539 == 0 {
		goto f
	}
	if f&1 == 0 {
		goto g
	}
	k = 8433487
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, k, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
f:
	if f&4096 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn3467(m, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
	goto b
g:
	if f&2 != 0 {
		k = 8429149
		goto c
	}
	if f&268435456 != 0 {
		goto h
	}
	p = 8429411
i:
	k = p
	goto c
h:
	p = 8431507
	goto i
a:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	l = Fn3221(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l2 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3470(m, l, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	e = 0
	goto b
j:
	m.StepsLeft = b - 1
	U = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto l
k:
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == h {
		e = h
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if N&2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	P = *(*int32)(unsafe.Add(a, uint32(O+s)))
	t = P
m:
	u = l + 32
	v = r << 4
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q == 1 {
		goto n
	}
	c = n
	d = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	R = *(*int32)(unsafe.Add(a, uint32(c+w)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 8
	y = *(*int32)(unsafe.Add(a, uint32(c+x)))
	*(*int32)(unsafe.Add(a, uint32(d+x))) = y
	*(*int32)(unsafe.Add(a, uint32(d+w))) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if y&65280 == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
p:
	z = 12
	T = *(*int32)(unsafe.Add(a, uint32(c+z)))
	*(*int32)(unsafe.Add(a, uint32(d+z))) = T
	A = 16
	B = c + A
	if B != n+v {
		c = B
		d = d + A
		goto o
	}
	e = h
	goto b
e:
	t = l1 + 28
	goto m
n:
	i = n
	C = v
	j = u
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = X
	D = 16
	E = C + -16
	if E != 0 {
		i = i + D
		C = E
		j = j + D
		goto q
	}
	e = h
	goto b
}
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, i, j, E, g, p, q, F, k, v, l, G, r, s, w, n int32
	var f, H, x, y, I, z, e, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, o, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, d, t, ao, A, ap, h int32
	var c, B, u, C float64
	D = m.G0
	i = D - 16
	m.G0 = i
	j = -1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch E + j {
	case 0:
		goto h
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
	default:
	case 8:
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+180))
	m.StepsLeft = b - 1
	Fn5352(m, ak, l1, 1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = j
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
b:
	if d == 0 {
		h = j
		goto d
	}
	t = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ao == t {
		h = t
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
	h = t
	goto d
e:
	m.StepsLeft = b - 1
	am = Fn5226(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
h:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[32]))
	if af != 0 {
		h = j
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ah = Fn5226(m, l0, ag, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto b
l:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(c, base.F64_convert_i32_s(o)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	ac = Fn5242(m, l0, o, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn5242(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto b
j:
	m.StepsLeft = b - 1
	U = Fn5242(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto b
i:
	m.StepsLeft = b - 1
	S = Fn5242(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto b
n:
	m.StepsLeft = b - 1
	Fn3616(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	Q = Fn5242(m, l0, P, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < p {
		goto p
	}
	if p != 45 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((F+-58)&255) < 246 {
		goto e
	}
p:
	k = g + 16
	v = i + 12
	l = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	r = base.B2i32(G == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(k+r))))
	if uint32(q) < 2 {
		goto q
	}
	if s == 48 {
		e = l
		goto c
	}
q:
	w = q - r
	if 10 < w {
		e = l
		goto c
	}
	if s < 51 {
		goto r
	}
	if w == 10 {
		e = l
		goto c
	}
r:
	n = r + 1
	f = s + -48
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	if q != n {
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 45 {
		goto u
	}
	x = 0
	if f+-1 < x {
		e = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - f
v:
	e = 1
c:
	if e == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	K = Fn5242(m, l0, J, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	z = (I + -48) & 255
	if 9 < uint32(z) {
		e = l
		goto c
	}
	n = n + 1
	f = f*10 + z
	goto s
u:
	y = 0
	if f < y {
		e = y
		goto c
	}
	goto v
a:
	m.StepsLeft = b
	return 0
o:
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
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto y
	}
	C = u
z:
	o = base.I32_trunc_sat_f64_u(C)
	goto g
x:
	o = base.I32_trunc_sat_f64_s(c)
	goto g
y:
	C = base.F64_add(base.F64_ceil(u), B)
	goto z
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, f, E, p, F, q, r, s, h, i, j, G, H, t int32
	var u, v, k, I, J, K, L, N, O, P, Q, g, w, l, x, y int32
	var n, e, R, d, S, T, U, V, W, X, Y, Z, aa, ab, z, ac int32
	var ad, A, ae, af, ag, o, B, ah int32
	var ai, aj int64
	_ = L
	C = m.G0
	c = C - 48
	m.G0 = c
	if l3&1 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&1 != 0 {
		goto g
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if f != F {
		goto h
	}
	q = 16
	r = l1 + q
	s = p + q
	if r != s {
		goto i
	}
	k = 0
c:
	if k == 0 {
		goto j
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 6 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if K&64 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn4884(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	P = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aj
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T != 11 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U&-16781313 | 16777216
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V != 1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if W != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = X
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	Z = Fn5225(m, l0+128, l1, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + o
	if af == 1 {
		goto l
	}
	B = 64
m:
	m.StepsLeft = b - 1
	Fn5345(m, B, 8427084, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == 1 {
		goto n
	}
	A = 64
o:
	m.StepsLeft = b - 1
	Fn5345(m, A, 8473828, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + z
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + z
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8514739, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = r
	i = s
	j = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[40]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[40]))))
	if u == v {
		h = h + t
		i = i + t
		j = j + -1
		goto p
	}
	k = u - v
	goto c
q:
	k = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto c
a:
	m.StepsLeft = b
	return 0
k:
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(uint32(w-l) < 40) {
		*(*int32)(unsafe.Add(a, uint32(g))) = l + 40
		d = l
		goto e
	}
	x = w - g
	y = 56
	if uint32(y) < uint32(x) {
		goto r
	}
	n = y
s:
	m.StepsLeft = b - 1
	e = Fn5415(m, n)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[88])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + n
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	d = e + 16
	goto e
r:
	n = x
	goto s
n:
	A = 16
	goto o
l:
	B = o
	goto m
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, I, J, l, K, s, t, n, c, L, u, N, v, O, P int32
	var e, w, Q, x, R, S, T, d, U, o, p, y, V, W, X, Y int32
	var h, q, Z, aa, z, ab, A, ac, ad, ae, f, B, af, i, ag, ah int32
	var C, ai, D, r, E, j, aj, ak, F, al, G, am, H int32
	g = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if I <= g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+92))
	l = J + g*12
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(l1) < uint32(K) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(s) <= uint32(l1) {
		goto a
	}
	if base.B2i32(l2 != 0)&base.B2i32(uint32(l2) < uint32(s)) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	n = t & -8
	c = l0 + n
	switch t & 7 {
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
	default:
	}
a:
	g = g + 1
	goto i
d:
	m.StepsLeft = b
	return
l:
	am = *(*int32)(unsafe.Add(a, _consts[89]))
	if am&-4438 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = H
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+64))
	f = ae + l1*28
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if B&254 != 54 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if af == n {
		goto q
	}
p:
	f = f + -28
	goto o
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 7 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	o = U + d*12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 4294967293 < uint32(p+-1) {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	if y == 255 {
		goto e
	}
	V = y + -1
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(V)
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if W == d {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5219(m, d)
	a = m.M
	b = m.StepsLeft
r:
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	if d != X+-1 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	h = d
	q = d*12 + Y + -12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z != 0 {
		goto g
	}
	h = h + -1
	q = q + -12
	goto s
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w | 256
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = N + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
t:
	if w&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
f:
	goto c
g:
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	goto f
q:
	if B != 54 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	C = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(f+16)))
	r = l0 + (n + D<<2)
	E = D + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
h:
	G = E + -1
	if G != 0 {
		r = r + -4
		E = G
		goto v
	}
	goto a
	goto a
}
func Fn3866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, i, j, p, q, r, c, k, e, z, A, B, C, s, D, E int32
	var F, G, t, H, I, J, K, L, f, N, O, P, Q, R, u, S int32
	var T, d, g, U, v, V, W, X, Y, l, Z, h, aa, ab, ac, w int32
	var ad, ae, n, af, ag, o, x, ah, ai, aj, ak int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j != 7 {
		goto g
	}
	d = i
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(U) {
		goto h
	}
	l = g
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn5240(m, l, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 1
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ak + 56
g:
	if j != 10 {
		c = i
		k = j
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		d = q
		goto c
	}
	c = q
	k = r
j:
	switch k + -6 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if 2 < uint32(k) {
		goto m
	}
	if j != 10 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if H == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn3623(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F&6 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	goto b
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, e, 0, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	s = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
d:
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if O != 2 {
		d = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
h:
	m.StepsLeft = b - 1
	v = Fn5221(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		l = v
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + -1
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Y
	goto e
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ac == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ag
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if x&65280 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	goto b
}
func Fn3883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, h, J, K, d, o, p, L, N, f, O, q, P, r, s, Q int32
	var i, R, S, j, T, U, V, W, X, Y, c, t, Z, aa, u, ab int32
	var ac, v, ad, ae, af, w, ag, ah, e, x, y, z, ai, k, A, aj int32
	var g, ak, B, C, D, al, l, am, E, an, F, ao, ap, aq, n, ar int32
	var G, as, H, at, au, av int32
	var aw int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 12 {
		d = h
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	d = K
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if L != 0 {
		f = p
		goto j
	}
	m.StepsLeft = b - 1
	Fn3627(m, o, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 11252440
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch O + -8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, d, l0+W, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	e = 11252440
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&65280 == 0 {
		g = e
		goto e
	}
	if x&255 != 10 {
		k = e
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = y + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ai == 0 {
		g = z
		goto e
	}
	k = z
n:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
	g = k
e:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+B))) = aw
	C = ak
	D = B
o:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = C
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if am == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ar == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av + 56
a:
	m.StepsLeft = b
	return 0
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z != 10 {
		u = f
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	u = aa + 8
p:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	v = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	w = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	e = v
	goto m
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if R != 6 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	t = S
	goto h
k:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if P != 8 {
		goto l
	}
	r = q + 8
	goto d
q:
	m.StepsLeft = b - 1
	j = Fn5118(m, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j != 0 {
		c = j
		t = j
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = 0
	D = V
	goto o
}
func Fn3887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, h, O, P, d, n, o, Q, R, f, S, p, T, q, r, s int32
	var t, u, U, V, i, v, W, w, x, X, Y, y, Z, aa, j, ab int32
	var ac, ad, c, z, ae, af, A, ag, ah, B, ai, aj, ak, C, al, am int32
	var e, D, E, F, an, k, G, ao, g, ap, H, I, J, aq, l, ar int32
	var K, as, L, at, au, av int32
	var aw int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if O != 12 {
		d = h
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	d = P
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + n
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if Q != 0 {
		f = o
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 11252440
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch S + -8 {
	case 0:
		q = d
		goto d
	default:
	case 2:
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if X != 0 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	Fn3627(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 11252440
l:
	m.StepsLeft = b - 1
	Fn3875(m, d, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto b
	}
	e = 11252440
m:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D&65280 == 0 {
		g = e
		goto e
	}
	if D&255 != 10 {
		k = e
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = E + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if an == 0 {
		g = F
		goto e
	}
	k = F
n:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
	g = k
e:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+H))) = aw
	I = H
	J = ap
o:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = J
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ar == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	L = as + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av + 56
a:
	m.StepsLeft = b
	return 0
g:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ae != 10 {
		A = f
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	A = af + 8
p:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	m.StepsLeft = b - 1
	B = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, A, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto b
	}
	if B == 0 {
		goto b
	}
	e = B
	goto m
q:
	m.StepsLeft = b - 1
	j = Fn5118(m, i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j != 0 {
		c = j
		z = j
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac&6 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = ad
	J = 0
	goto o
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		i = t
		v = u
		goto r
	}
	m.StepsLeft = b - 1
	Fn3627(m, s, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	i = 11252440
	v = V
r:
	if v&255 != 6 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	z = W
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if T != 8 {
		goto k
	}
	q = p + 8
	goto d
}
func Fn3906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, e, I, o, J, p, q, K, g, L, N, h, O, P, i int32
	var Q, r, R, s, S, T, U, V, W, X, Y, c, t, j, Z, aa int32
	var u, ab, ac, v, ad, ae, af, w, ag, ah, d, x, y, z, ai, k int32
	var A, aj, f, ak, B, al, am, l, an, C, ao, D, ap, aq, ar, n int32
	var as, E, at, F, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch I + -8 {
	case 0:
		p = e
		goto e
	default:
	case 2:
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+W, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto c
	}
	d = 11252440
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&65280 == 0 {
		f = d
		goto f
	}
	if x&255 != 10 {
		k = d
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = y + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ai == 0 {
		f = z
		goto f
	}
	k = z
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
	f = k
f:
	ax = *(*int64)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(B))) = ax
c:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ao + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto g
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
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
h:
	j = l0 + G
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z != 10 {
		u = j
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	u = aa + 8
n:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	v = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	w = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto c
	}
	if v == 0 {
		goto c
	}
	d = v
	goto l
e:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if L != 6 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	t = N
	goto h
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto k
	}
	p = o + 8
	goto e
o:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		c = h
		t = h
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Q == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, e, K, l, L, n, o, p, q, r, N, O, g, s, P int32
	var t, u, Q, R, v, S, T, h, U, V, i, W, w, X, x, Y int32
	var Z, aa, ab, c, y, ac, ad, z, ae, af, ag, A, ah, ai, d, B int32
	var C, D, aj, j, E, ak, f, al, F, am, an, k, ao, G, ap, H int32
	var aq, ar, as int32
	var at int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch K + -8 {
	case 0:
		n = e
		goto e
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Q != 0 {
		v = u
		goto k
	}
	m.StepsLeft = b - 1
	Fn3627(m, t, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 11252440
k:
	m.StepsLeft = b - 1
	Fn3875(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto c
	}
	d = 11252440
l:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B&65280 == 0 {
		f = d
		goto f
	}
	if B&255 != 10 {
		j = d
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if aj == 0 {
		f = D
		goto f
	}
	j = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
	f = j
f:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + al
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(F))) = at
c:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ao == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return as + 56
g:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	z = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+I, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto c
	}
	if z == 0 {
		goto c
	}
	d = z
	goto l
n:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h != 0 {
		c = h
		y = h
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if W == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		g = q
		s = r
		goto o
	}
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	g = 11252440
	s = O
o:
	if s&255 != 6 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	y = P
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if L != 8 {
		goto j
	}
	n = l + 8
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, e, N, n, O, o, p, q, r, s, P, Q, g, t, R int32
	var u, v, S, T, w, U, V, h, W, X, i, Y, x, Z, y, aa int32
	var ab, ac, ad, c, z, j, ae, af, A, ag, ah, B, ai, aj, ak, C int32
	var al, am, d, D, E, F, an, k, G, ao, f, ap, H, aq, ar, l int32
	var as, I, at, J, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch N + -8 {
	case 0:
		o = e
		goto e
	default:
	case 2:
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S != 0 {
		w = v
		goto k
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 11252440
k:
	m.StepsLeft = b - 1
	Fn3875(m, e, w, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto c
	}
	d = 11252440
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&65280 == 0 {
		f = d
		goto f
	}
	if D&255 != 10 {
		k = d
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if an == 0 {
		f = F
		goto f
	}
	k = F
m:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
	f = k
f:
	ax = *(*int64)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(H))) = ax
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if as == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
g:
	j = l0 + K
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ae != 10 {
		A = j
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	A = af + 8
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	m.StepsLeft = b - 1
	B = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, z, A, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	d = B
	goto l
o:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h != 0 {
		c = h
		z = h
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Y == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Z + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac&6 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 0
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		g = r
		t = s
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, q, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	g = 11252440
	t = Q
p:
	if t&255 != 6 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	z = R
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if O != 8 {
		goto j
	}
	o = n + 8
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3943(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, q, i, r, D, E, c, s, t, F, u, j, v, G int32
	var H, k, I, J, h, K, w, l, x, L, N, O, P, Q, R, d int32
	var y, S, T, U, V, W, e, X, n, Y, Z, o, z, aa, ab, ac int32
	var ad, p, ae, A, af, B, ag, ah, ai int32
	_ = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 == 0 {
		goto i
	}
	c = l0 + g
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch s + -8 {
	case 0:
		u = f
		goto g
	case 1:
		goto d
	case 2:
		goto j
	default:
	}
	if s != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3875(m, f, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ac&6 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ae == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 56
i:
	if i == 8 {
		goto k
	}
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
k:
	r = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		c = r
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = 11252440
		goto c
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn3937(m, j, v, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + Z
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if z&65280 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if y == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3936(m, y, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, v, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if w == 15 {
		goto n
	}
	if w != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	x = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = x
		goto h
	}
	m.StepsLeft = b - 1
	Fn3917(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = x
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if F != 8 {
		goto d
	}
	u = t + 8
	goto g
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[93])))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn4086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, q, C, D, e, E, F, r, G, H, c, I, h, J, K, L int32
	var N, k, O, d, g, P, s, t, l, Q, R, u, S, T, n, i int32
	var U, v, V, w, x, y, W, o, X, p, Y, Z, f, z, A, aa int32
	var j, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	q = Fn4831(m, 0, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + D
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
a:
	m.StepsLeft = b
	return 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 2 {
		n = t
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 == 0 {
		u = l
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	u = R
g:
	if u != 0 {
		n = 2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = T
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = i + U + 3
	if n&255 == 1 {
		y = v
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) < uint32(i) {
		goto i
	}
	x = i
j:
	y = V + v - x
h:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	o = y << 4
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(o) <= uint32(X-p) {
		goto k
	}
	m.StepsLeft = b - 1
	Y = Fn3574(m, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	z = 2360072
l:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
	j = f
	goto b
m:
	k = h<<4 + 48
	O = *(*int32)(unsafe.Add(a, _consts[94]))
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(k) <= uint32(O-d) {
		goto n
	}
	m.StepsLeft = b - 1
	g = Fn3574(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10154368
	j = g
	goto b
e:
	m.StepsLeft = b - 1
	E = Fn3473(m, e, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if J == 60 {
		K = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return K + 56
	}
o:
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	if L == 0 {
		goto m
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[95])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10154368
	j = d
	goto b
i:
	x = w
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[95])) = p + o
	f = p
	z = 2097928
	goto l
}
func Fn4171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, al, I, am, l, an, J, K, ao, L, ap, N, e, i, aq int32
	var ar, f, u, v, as, n, O, o, at, w, x, P, p, j, au, Q int32
	var R, av, S, g, aw, ax, ay, az, aA, c, T, aB, aC, y, z, aD int32
	var U, A, V, q, r, aE, W, aF, aG, X, B, Y, C, D, aH, k int32
	var aI, aJ, aK, Z, aL, aa, aM, ab, ac, s, aN, aO, E, aP, F, aQ int32
	var h, ad, ae, af, aR, G, ag, aS, t, aT, ah, aU, aV, H, aW, ai int32
	var aX, aj, aY, aZ, a0 int32
	var a1 int64
	_ = aB
	ak = m.G0
	d = ak - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch an + -7 {
	case 0:
		N = l
		goto h
	default:
		L = l
	case 3:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4169(m, L, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aW == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return a0 + 28
h:
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	i = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aq + -4 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	m.StepsLeft = b - 1
	ax = Fn3621(m, e, i, d, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	switch ax + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
j:
	h = 11252440
d:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ad&65280 == 0 {
		t = h
		goto k
	}
	if ad&255 != 10 {
		G = h
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = ae + 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aR == 0 {
		t = af
		goto k
	}
	G = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
	t = G
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(t)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(ah))) = a1
	goto p
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = J + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ao == 7 {
		N = K
		goto h
	}
	L = K
	goto o
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI&4 == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aJ) <= uint32(k) {
		F = k
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = aK + k<<4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aL == 0 {
		F = k
		goto f
	}
	h = Z
	goto d
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		y = T
		goto y
	}
	m.StepsLeft = b - 1
	aB = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aC
y:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z+(aD|y)<<2)))
	if U == -1 {
		goto l
	}
	A = z + U
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V == c {
		C = A
		goto m
	}
	q = A
	r = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aE != y {
		goto g
	}
	if r == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aF {
		goto g
	}
	m.StepsLeft = b - 1
	aG = Fn7207(m, r+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		C = q
		goto m
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto l
	}
	B = z + X
	Y = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Y != c {
		q = B
		r = Y
		goto z
	}
	C = B
m:
	D = C
A:
	if D != 0 {
		h = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3611(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto j
t:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aw + 8
	goto q
s:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < u {
		goto B
	}
	if u != 45 {
		c = f
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((as+-58)&255) < 246 {
		c = f
		goto c
	}
B:
	n = f + 16
	O = d + 12
	o = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(at == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if uint32(v) < 2 {
		goto C
	}
	if x == 48 {
		g = o
		goto a
	}
C:
	P = v - w
	if 10 < P {
		g = o
		goto a
	}
	if x < 51 {
		goto D
	}
	if P == 10 {
		g = o
		goto a
	}
D:
	p = w + 1
	j = x + -48
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	if v != p {
		goto F
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if au != 45 {
		goto G
	}
	Q = 0
	if j+-1 < Q {
		g = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - j
H:
	g = 1
a:
	if g != 0 {
		goto e
	}
	c = f
	goto c
r:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	goto e
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	S = (av + -48) & 255
	if 9 < uint32(S) {
		g = o
		goto a
	}
	p = p + 1
	j = j*10 + S
	goto E
G:
	R = 0
	if j < R {
		g = R
		goto a
	}
	goto H
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	goto e
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	c = az
	goto c
l:
	D = 0
	goto A
f:
	m.StepsLeft = b - 1
	Fn3609(m, F)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto j
x:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = aa + (aM|k)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != -1 {
		goto J
	}
	E = 0
K:
	if E != 0 {
		h = E
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aP
	goto f
J:
	s = aa + ac
	aN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aN != k {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aO == 0 {
		E = s
		goto K
	}
L:
	ab = s + 12
	goto I
}
func Fn4173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, al, I, am, l, an, J, K, ao, L, ap, N, e, i, aq int32
	var ar, f, u, v, as, n, O, o, at, w, x, P, p, j, au, Q int32
	var R, av, S, g, aw, ax, ay, az, aA, c, T, aB, aC, y, z, aD int32
	var U, A, V, q, r, aE, W, aF, aG, X, B, Y, C, D, aH, k int32
	var aI, aJ, aK, Z, aL, aa, aM, ab, ac, s, aN, aO, E, aP, F, aQ int32
	var h, ad, ae, af, aR, G, ag, aS, t, aT, ah, aU, aV, H, aW, ai int32
	var aX, aj, aY, aZ, a0 int32
	var a1 int64
	_ = aB
	ak = m.G0
	d = ak - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch an + -7 {
	case 0:
		N = l
		goto h
	default:
		L = l
	case 3:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4169(m, L, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aW == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return a0 + 28
h:
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	i = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aq + -4 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	m.StepsLeft = b - 1
	ax = Fn3621(m, e, i, d, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	switch ax + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
j:
	h = 11252440
d:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ad&65280 == 0 {
		t = h
		goto k
	}
	if ad&255 != 10 {
		G = h
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = ae + 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aR == 0 {
		t = af
		goto k
	}
	G = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
	t = G
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(t)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(ah))) = a1
	goto p
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = J + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ao == 7 {
		N = K
		goto h
	}
	L = K
	goto o
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI&4 == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aJ) <= uint32(k) {
		F = k
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = aK + k<<4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aL == 0 {
		F = k
		goto f
	}
	h = Z
	goto d
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		y = T
		goto y
	}
	m.StepsLeft = b - 1
	aB = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aC
y:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z+(aD|y)<<2)))
	if U == -1 {
		goto l
	}
	A = z + U
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V == c {
		C = A
		goto m
	}
	q = A
	r = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aE != y {
		goto g
	}
	if r == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aF {
		goto g
	}
	m.StepsLeft = b - 1
	aG = Fn7207(m, r+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		C = q
		goto m
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto l
	}
	B = z + X
	Y = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Y != c {
		q = B
		r = Y
		goto z
	}
	C = B
m:
	D = C
A:
	if D != 0 {
		h = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3611(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto j
t:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aw + 8
	goto q
s:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < u {
		goto B
	}
	if u != 45 {
		c = f
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((as+-58)&255) < 246 {
		c = f
		goto c
	}
B:
	n = f + 16
	O = d + 12
	o = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(at == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if uint32(v) < 2 {
		goto C
	}
	if x == 48 {
		g = o
		goto a
	}
C:
	P = v - w
	if 10 < P {
		g = o
		goto a
	}
	if x < 51 {
		goto D
	}
	if P == 10 {
		g = o
		goto a
	}
D:
	p = w + 1
	j = x + -48
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	if v != p {
		goto F
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if au != 45 {
		goto G
	}
	Q = 0
	if j+-1 < Q {
		g = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - j
H:
	g = 1
a:
	if g != 0 {
		goto e
	}
	c = f
	goto c
r:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	goto e
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	S = (av + -48) & 255
	if 9 < uint32(S) {
		g = o
		goto a
	}
	p = p + 1
	j = j*10 + S
	goto E
G:
	R = 0
	if j < R {
		g = R
		goto a
	}
	goto H
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	goto e
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	c = az
	goto c
l:
	D = 0
	goto A
f:
	m.StepsLeft = b - 1
	Fn3609(m, F)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto j
x:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = aa + (aM|k)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != -1 {
		goto J
	}
	E = 0
K:
	if E != 0 {
		h = E
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aP
	goto f
J:
	s = aa + ac
	aN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aN != k {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aO == 0 {
		E = s
		goto K
	}
L:
	ab = s + 12
	goto I
}
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, o, p, q, r, s, t, u, K, L, N, O, v, w, P int32
	var h, Q, R, i, S, T, d, x, y, U, V, W, c, X, Y, Z int32
	var z, aa, ab, A, B, C, ac, j, D, ad, g, ae, E, af, ag, e int32
	var F, ah, ai, k, l, aj, G, ak, al, n, am, H, an, I, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch o + -8 {
	case 0:
		v = f
		goto d
	default:
		t = f
		u = o
	case 2:
		goto g
	}
h:
	if u != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3414(m, t, l0+L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q != 6 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	x = R
k:
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	c = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, x, y, y, l0+U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+ab {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		g = c
		goto f
	}
	if A&255 != 10 {
		j = c
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if ac == 0 {
		g = C
		goto f
	}
	j = C
m:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
	g = j
f:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(E))) = ar
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 8
	r = p + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if s == q {
		v = r
		goto d
	}
	t = r
	u = s
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		d = i
		x = i
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto b
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != 1 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = F + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if G&65280 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	goto b
}
func Fn4223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, z, d, Q, R, S, f, T, o, g, U, e, A, B, V int32
	var p, W, X, Y, Z, aa, q, ab, r, ac, C, ad, ae, af, ag, h int32
	var D, ah, ai, E, F, aj, s, j, t, ak, G, H, u, I, k, l int32
	var al, J, am, an, K, v, L, w, x, N, ao, ap, y, aq, ar, as int32
	var i, at, au, n, av, aw, ax, ay, az, O, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + P
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = R + S
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != T {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o < 16 {
		goto j
	}
	g = d + o
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&7296 == 0 {
		goto a
	}
	if A&128 != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	if B != 0 {
		p = B
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	p = V
l:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if W != p {
		goto m
	}
	q = 1
e:
	if q != 0 {
		goto a
	}
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab != 8 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m.StepsLeft = b - 1
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 2, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if y != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 2, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if i != c {
		goto p
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn5410(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto b
j:
	if 0 < o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(D) < 2 {
		s = h
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		E = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + -1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ai
r:
	m.StepsLeft = b - 1
	F = Fn5221(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
q:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t+(ak|G)<<2)))
	if H == -1 {
		goto f
	}
	u = t + H
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto g
	}
	k = u
	l = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != G {
		goto d
	}
	if l == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != am {
		goto d
	}
	m.StepsLeft = b - 1
	an = Fn7207(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto g
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto f
	}
	v = t + K
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		k = v
		l = L
		goto s
	}
	w = v
g:
	x = w
t:
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if X&8 == 0 {
		q = 0
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aa = Fn3122(m, Z, p)
	a = m.M
	b = m.StepsLeft
	q = aa
	goto e
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&128 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
u:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto v
	}
c:
	m.StepsLeft = b
	return 0
f:
	x = 0
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto a
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if az != 15 {
		O = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	if ay == 0 {
		O = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, p, H, q, r, I, h, J, K, i, L, N, O, d int32
	var s, P, Q, R, c, S, T, U, t, V, W, u, v, w, X, j int32
	var x, Y, f, Z, y, aa, ab, e, z, ac, ad, k, l, ae, A, af int32
	var ag, n, ah, B, ai, C, aj, ak, al, o, am, D, an, E, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch G + -8 {
	case 0:
		q = g
		goto d
	default:
	case 2:
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if am == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, s, 3, 0, l0+P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+W {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		f = c
		goto h
	}
	if u&255 != 10 {
		j = c
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if X == 0 {
		f = w
		goto h
	}
	j = w
l:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
	f = j
h:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(y))) = ar
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 6 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	s = K
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if H != 8 {
		goto j
	}
	q = p + 8
	goto d
m:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if i != 0 {
		d = i
		s = i
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 1 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = z + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if A&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto a
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, d, u, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E + -8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+X {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 != 10 {
		j = c
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto b
l:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		d = i
		u = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		h = r
		t = s
		goto m
	}
	m.StepsLeft = b - 1
	Fn3627(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	h = 11252440
	t = H
m:
	if t&255 != 6 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	u = I
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != 1 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = B + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto b
}
func Fn4303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, z, d, Q, R, S, f, T, o, g, U, e, A, B, V int32
	var p, W, X, Y, Z, aa, q, ab, r, ac, C, ad, ae, af, ag, h int32
	var D, ah, ai, E, F, aj, s, j, t, ak, G, H, u, I, k, l int32
	var al, J, am, an, K, v, L, w, x, N, ao, ap, y, aq, ar, as int32
	var i, at, au, n, av, aw, ax, ay, az, O, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + P
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = R + S
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != T {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o < 16 {
		goto j
	}
	g = d + o
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&7296 == 0 {
		goto a
	}
	if A&128 != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	if B != 0 {
		p = B
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	p = V
l:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if W != p {
		goto m
	}
	q = 1
e:
	if q != 0 {
		goto a
	}
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab != 8 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m.StepsLeft = b - 1
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 5, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if y != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 5, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if i != c {
		goto p
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn5410(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto b
j:
	if 0 < o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(D) < 2 {
		s = h
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		E = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + -1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ai
r:
	m.StepsLeft = b - 1
	F = Fn5221(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
q:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t+(ak|G)<<2)))
	if H == -1 {
		goto f
	}
	u = t + H
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto g
	}
	k = u
	l = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != G {
		goto d
	}
	if l == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != am {
		goto d
	}
	m.StepsLeft = b - 1
	an = Fn7207(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto g
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto f
	}
	v = t + K
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		k = v
		l = L
		goto s
	}
	w = v
g:
	x = w
t:
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if X&8 == 0 {
		q = 0
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aa = Fn3122(m, Z, p)
	a = m.M
	b = m.StepsLeft
	q = aa
	goto e
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&128 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
u:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto v
	}
c:
	m.StepsLeft = b
	return 0
f:
	x = 0
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto a
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if az != 15 {
		O = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	if ay == 0 {
		O = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, O, t, u, P, Q, R, v, w, S, T, x, U, V, W int32
	var X, n, d, i, Y, y, z, o, p, A, B, Z, aa, C, j, D int32
	var k, E, ab, c, F, ac, ad, e, ae, af, q, ag, ah, ai, aj, r int32
	var ak, G, H, al, I, am, l, h, an, J, ao, ap, aq, s, ar, K int32
	var as, at, au, av, L, aw, ax, f int32
	_ = ah
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3378(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if t != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if P != 1 {
		f = u
		goto c
	}
	L = u
i:
	m.StepsLeft = b - 1
	aw = Fn3659(m, l0, L)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = aw
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(Q+R&-2)))
	if v != 0 {
		n = t
		d = v
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn4835(m, S, T, 384)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(V+W&-2))) = x
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	n = X
	d = x
j:
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == d {
		c = n
		goto k
	}
	if d == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Y&1 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if y != 0 {
		goto m
	}
	E = 0
n:
	if E == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[32]))
	c = ab
k:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ae == 0 {
		s = e
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af != 10 {
		l = e
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ag == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ah = Fn3636(m, e, g, 2, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = av + 28
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
p:
	I = q + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if am == 0 {
		s = I
		goto f
	}
	l = I
	goto g
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aj&1 == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if ak == 149 {
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = r
	G = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	f = G
	goto c
d:
	E = k
	goto n
l:
	C = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == d)
	if j == d {
		k = D
		goto d
	}
	if j != 0 {
		C = j
		goto t
	}
	k = D
	goto d
m:
	z = y + 1
	o = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z + -1
	A = 0
	B = base.B2i32(p != A)
	if p == A {
		k = B
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+284))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	if aa != d {
		z = p
		o = o + 4
		goto u
	}
	k = B
	goto d
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if al == 1 {
		L = H
		goto i
	}
	f = H
	goto c
r:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ap&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if at&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, f, g, c, l, n, h, o, p, q, i, r, s, j int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e + -8 {
	case 0:
		c = d
		goto b
	default:
		i = e
	case 2:
		goto d
	}
e:
	if i != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if s != 0 {
		goto c
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8414865, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
b:
	m.StepsLeft = b - 1
	Fn3377(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
g:
	m.StepsLeft = b - 1
	Fn3408(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3378(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g != 8 {
		i = g
		goto e
	}
	c = f + 8
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, V, f, W, s, t, u, X, g, Y, v, w, Z, x, y int32
	var z, aa, ab, ac, ad, A, h, ae, af, k, ag, B, ah, C, ai, aj int32
	var D, l, E, ak, F, al, G, am, an, n, ao, H, ap, I, aq, ar int32
	var as, d, J, K, at, i, L, au, o, j, e, N, av, p, aw, ax int32
	var ay, az, q, aA, O, aB, P, aC, aD, aE, aF, aG, aH, Q, aI, r int32
	var aJ, R, aK, S, aL, aM, aN, aO, T int32
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch W + -8 {
	case 0:
		D = f
		goto f
	default:
		g = f
	case 2:
		goto l
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if v != 10 {
		x = g
		y = v
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	y = Z
n:
	z = y & 255
	switch z {
	case 0:
		A = 8464064
		goto g
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	ad = Fn3416(m, z)
	a = m.M
	b = m.StepsLeft
	h = ad
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn5353(m, 8457689, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aO
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return T
f:
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+20))
	F = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if F != 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al + G
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429930, c+G)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ao == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = s + t
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if X == t {
		D = u
		goto f
	}
	g = u
	goto m
g:
	h = A
	goto d
p:
	A = 8477836
	goto g
o:
	h = 8481809
	goto d
q:
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = ac + 16
	goto d
a:
	m.StepsLeft = b
	return 0
s:
	d = *(*int32)(unsafe.Add(a, uint32(E)+192))
	if d == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&1 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if K == i {
		goto c
	}
	if J&4 != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L == 0 {
		o = K
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = au
t:
	j = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto v
	}
	e = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = base.B2i32(e != 0)
	if e == o {
		p = N
		goto e
	}
	if e == 0 {
		p = N
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e = av
	goto w
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	aG = m.T0[F].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aJ == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aN + 28
	goto r
i:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3156(m, d, ax, i)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aA == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
	goto b
x:
	if p != 0 {
		goto c
	}
	goto i
y:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = aw
	goto u
e:
	goto x
v:
	if j != i {
		goto y
	}
	p = 1
	goto e
}
func Fn4346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, x, y, e, z, n, A, o, B, C, D, E, g, F, G int32
	var p, i, H, I, d, J, K, h, L, N, O, j, P, q, Q, r int32
	var R, S, T, s, U, V, f, W, X, t, Y, u, k, Z, v, aa int32
	var w, ab, ac, ad, ae int32
	var af, ag, ah, ai int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	if c != 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	ad = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b
	return ad
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + p
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if H != 12 {
		d = i
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = I
f:
	if l != 1 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
		ah = *(*int64)(unsafe.Add(a, uint32(d)))
		N = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ah
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(c))) = h
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 10 {
		af = *(*int64)(unsafe.Add(a, uint32(e)))
		E = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(c))) = af
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto a
c:
	if c == 0 {
		u = p
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 10 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = Y
h:
	k = l0 + u
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if P == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	f = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149698
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	t = f
	goto j
}
func Fn4361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, U, V, x, W, X, Y, y, z, c, A, l, B int32
	var C, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, D, al int32
	var n, am, an, E, ao, e, ap, aq, F, G, g, ar, H, I, o, p int32
	var J, K, as, at, L, h, N, i, O, au, q, j, k, av, P, aw int32
	var ax, Q, R, S, r, ay, s, az, aA, aB, aC, f, T, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if v != 0 {
		y = t
		z = u
		c = v
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn4835(m, U, V, 512)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = Y
	z = X
	c = x
i:
	A = *(*int32)(unsafe.Add(a, uint32(y+z+4)))
	if A != 0 {
		e = A
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if C == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Z = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
k:
	if d != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[32]))
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3612(m, c, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
e:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, _consts[95])) = s + r
	f = s
	T = j
	goto e
a:
	m.StepsLeft = b
	return 0
b:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&16 != 0 {
		q = c
		j = 0
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aq != 8 {
		goto g
	}
	F = 776
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if g != c {
		goto n
	}
	q = G
	j = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	P = k + av + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw == 1 {
		S = P
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Q) < uint32(k) {
		goto p
	}
	R = k
q:
	S = ax + P - R
o:
	r = S << 4
	ay = *(*int32)(unsafe.Add(a, _consts[94]))
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(r) <= uint32(ay-s) {
		goto m
	}
	m.StepsLeft = b - 1
	az = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = az
	T = j | 262144
	goto e
j:
	m.StepsLeft = b - 1
	ab = Fn3160(m, c, B, l+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
	goto k
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ag&12 != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ai&2 != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aj + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = c
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 2 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 == 0 {
		E = n
		goto r
	}
	am = *(*int32)(unsafe.Add(a, _consts[87]))
	an = *(*int32)(unsafe.Add(a, uint32(am+n)))
	E = an
r:
	if E != 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = d
	goto b
g:
	m.StepsLeft = b - 1
	Fn3613(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar&1 == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if H != 0 {
		goto t
	}
	O = 0
u:
	if O == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = au
	j = F
	goto f
c:
	O = i
	goto u
s:
	L = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(h == c)
	if h == c {
		i = N
		goto c
	}
	if h != 0 {
		L = h
		goto v
	}
	i = N
	goto c
t:
	I = H + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = I + -1
	J = 0
	K = base.B2i32(p != J)
	if p == J {
		i = K
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+284))
	at = *(*int32)(unsafe.Add(a, uint32(as+o)))
	if at != c {
		I = p
		o = o + 4
		goto w
	}
	i = K
	goto c
p:
	R = Q
	goto q
}
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, u, v, T, U, k, V, W, X, d, Y, l, w, x, Z int32
	var n, y, z, aa, ab, ac, ad, c, ae, af, ag, ah, o, ai, aj, A int32
	var ak, al, am, B, C, f, an, D, E, p, q, F, G, ao, ap, H int32
	var g, I, h, J, aq, r, i, j, ar, K, as, at, L, N, O, s int32
	var au, t, av, aw, e, P, ax, ay, az, aA, Q, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(R+S)))
	if u != 0 {
		d = u
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	k = Fn4835(m, T, U, 512)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = k
	d = k
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w + -6 {
	case 0:
		n = l
		goto e
	case 1, 2, 3:
		goto d
	case 4:
		goto k
	default:
	}
	if w == 0 {
		goto l
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn5351(m, Q, 8472805, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[32]))
	if aA != 0 {
		goto b
	}
	goto d
f:
	if c != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[32]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3612(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	ac = Fn3160(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if z == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Z != 6 {
		goto d
	}
	n = x + 8
	goto e
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 == 0 {
		A = o
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
o:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&16 != 0 {
		r = d
		i = 0
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto i
	}
	B = 776
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if f != d {
		goto p
	}
	r = C
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = j + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 1 {
		O = K
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(j) {
		goto r
	}
	N = j
s:
	O = at + K - N
q:
	s = O << 4
	au = *(*int32)(unsafe.Add(a, _consts[94]))
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(s) <= uint32(au-t) {
		goto t
	}
	m.StepsLeft = b - 1
	av = Fn3574(m, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	P = i | 262144
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
p:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if D != 0 {
		goto w
	}
	J = 0
x:
	if J == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = aq
	i = B
	goto h
c:
	J = h
	goto x
v:
	H = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(g == d)
	if g == d {
		h = I
		goto c
	}
	if g != 0 {
		H = g
		goto y
	}
	h = I
	goto c
w:
	E = D + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E + -1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		h = G
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != d {
		E = q
		p = p + 4
		goto z
	}
	h = G
	goto c
r:
	N = L
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[95])) = t + s
	e = t
	P = i
	goto u
}
func Fn4369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, S, u, T, U, n, v, w, V, W, X, Y, d int32
	var Z, aa, ab, ac, ad, ae, af, ag, x, ah, o, ai, aj, y, ak, e int32
	var al, am, z, A, i, an, B, C, p, q, D, E, ao, ap, F, j int32
	var G, k, H, aq, ar, r, as, I, at, au, h, g, l, av, J, aw int32
	var ax, K, L, N, s, ay, t, az, aA, f, O, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn4831(m, 0, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = R + S
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if T != c {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e = U
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&16 != 0 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto f
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if i != c {
		goto j
	}
	h = A
	g = z
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	J = l + av + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw == 1 {
		N = J
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+56))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(K) < uint32(l) {
		goto l
	}
	L = l
m:
	N = ax + J - L
k:
	s = N << 4
	ay = *(*int32)(unsafe.Add(a, _consts[94]))
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(s) <= uint32(ay-t) {
		goto n
	}
	m.StepsLeft = b - 1
	az = Fn3574(m, s)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = az
	O = g | 262144
o:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
a:
	m.StepsLeft = b
	return 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if w == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	V = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
q:
	if d != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3612(m, c, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	X = Fn3160(m, c, v, n+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto q
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ac&12 != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if ae&2 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = af + ag
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah != 2 {
		e = d
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 == 0 {
		y = o
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	y = aj
s:
	if y != 0 {
		e = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = d
	goto e
i:
	r = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1 < uint32(as&15+-1) {
		h = c
		g = r
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if at != 8 {
		h = I
		g = r
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)+16))
	h = au
	g = r
	goto c
f:
	m.StepsLeft = b - 1
	Fn3613(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an&1 == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if B != 0 {
		goto u
	}
	H = 0
v:
	if H == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = aq
	g = z
	goto c
d:
	H = k
	goto v
t:
	F = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto d
	}
	if j != 0 {
		F = j
		goto w
	}
	k = G
	goto d
u:
	C = B + 1
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C + -1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		k = E
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+284))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != c {
		C = q
		p = p + 4
		goto x
	}
	k = E
	goto d
l:
	L = K
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[95])) = t + s
	f = t
	O = g
	goto o
}
func Fn4372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, l, u, v, T, n, w, x, U, V, W, X, c int32
	var Y, Z, aa, ab, o, ac, ad, y, ae, af, ag, z, A, h, ah, B int32
	var C, p, q, D, E, ai, aj, F, i, G, j, H, ak, al, r, am int32
	var I, an, ao, g, f, k, ap, J, aq, ar, K, L, N, s, as, t int32
	var at, au, e, O, av, aw, ax, P, ay, az int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4831(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u + -6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto e
	case 4:
		goto j
	default:
	}
	if u == 0 {
		goto k
	}
e:
	P = 0
	m.StepsLeft = b - 1
	Fn5351(m, P, 8472805, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return az
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
	if ax != 0 {
		goto b
	}
	goto e
g:
	if c != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[32]))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3612(m, d, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	W = Fn3160(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if x == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	U = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto g
j:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if T != 6 {
		goto e
	}
	n = v + 8
	goto f
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 == 0 {
		y = o
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+o)))
	y = ad
n:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&16 != 0 {
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ag != 8 {
		goto i
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if h != d {
		goto p
	}
	g = A
	f = z
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = k + ap + 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq == 1 {
		N = J
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(K) < uint32(k) {
		goto r
	}
	L = k
s:
	N = ar + J - L
q:
	s = N << 4
	as = *(*int32)(unsafe.Add(a, _consts[94]))
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(s) <= uint32(as-t) {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn3574(m, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	O = f | 262144
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
o:
	r = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1 < uint32(am&15+-1) {
		g = d
		f = r
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if an != 8 {
		g = I
		f = r
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+16))
	g = ao
	f = r
	goto c
i:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ah&1 == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if B != 0 {
		goto w
	}
	H = 0
x:
	if H == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ak
	f = z
	goto c
d:
	H = j
	goto x
v:
	F = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto d
	}
	if i != 0 {
		F = i
		goto y
	}
	j = G
	goto d
w:
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C + -1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+284))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+p)))
	if aj != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto d
r:
	L = K
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[95])) = t + s
	e = t
	O = f
	goto u
}
func Fn4373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, K, L, N, O, P, k, l, Q, s, t, n, u, h, i int32
	var R, v, S, T, w, o, x, p, f, U, V, W, j, X, y, Y int32
	var Z, z, c, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, A, B int32
	var q, al, am, an, d, g, ao, ap, C, aq, D, E, ar, F, as, G int32
	var H, at, au int32
	var r, av, I float64
	_ = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K&10 == 0 {
		goto j
	}
	k = 11252608
k:
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l+(Q|s)<<2)))
	if t == -1 {
		goto e
	}
	n = l + t
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if u == e {
		p = n
		goto f
	}
	h = n
	i = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if R != s {
		goto d
	}
	if i == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != S {
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn7207(m, i+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		p = h
		goto f
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == -1 {
		goto e
	}
	o = l + w
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x != e {
		h = o
		i = x
		goto l
	}
	p = o
f:
	f = p
m:
	if f != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = U
g:
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if L&16 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	N = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = P
	goto k
c:
	m.StepsLeft = b
	return 0
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 12 {
		j = f
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	j = W
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&1 == 0 {
		goto r
	}
	c = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aa + -3 {
	case 0:
		goto b
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	}
A:
	d = 0
a:
	g = d ^ 1
	goto g
e:
	f = 0
	goto m
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y != 10 {
		z = y
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	z = Z
B:
	g = base.B2i32(1 < uint32(z&255))
	goto g
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(an != 0)
	goto a
b:
	d = 1
	goto a
u:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(r, r) != 0 {
		I = r
		goto C
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	I = av
C:
	if base.F64_ne(I, float64(0)) != 0 {
		goto b
	}
	goto A
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 1 < uint32(B) {
		goto b
	}
	q = 0
	if B == q {
		d = q
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if al == 48 {
		d = q
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	d = base.B2i32(ak != 0)
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if ag == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	d = ah
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = base.B2i32(ad != 0)
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ab + 8
	goto s
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C == 18 {
		goto D
	}
	if C == 34 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto F
	}
	D = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = D
	m.StepsLeft = b
	return l1 + 28
h:
	m.StepsLeft = b - 1
	at = Fn3659(m, l0, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = b
	return at
i:
	m.StepsLeft = b
	return G
E:
	if g&1 != 0 {
		goto H
	}
	m.StepsLeft = b
	return l1 + 56
D:
	if g&1 == 0 {
		goto I
	}
	m.StepsLeft = b
	return l1 + 56
F:
	D = 3
	goto G
I:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if ar != 1 {
		G = E
		goto i
	}
	H = E
	goto h
H:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if as == 1 {
		H = F
		goto h
	}
	G = F
	goto i
}
func Fn4401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, r, H, I, s, h, J, K, L, t, d, u, v, N int32
	var i, w, x, j, O, P, k, f, y, l, Q, R, z, S, T, n int32
	var g, U, A, V, B, C, D, o, W, p, X, Y, e, E, Z, aa int32
	var ab, ac, ad, ae, af, ag, F int32
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if H != 0 {
		s = r
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, q, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 11252440
e:
	h = 0
	m.StepsLeft = b - 1
	J = Fn3537(m, s, h, h, h, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	if L != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&4194304 == 0 {
		goto g
	}
	v = d + -48
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto h
	}
	w = 37748736
i:
	if i != 0 {
		goto j
	}
	x = t
k:
	k = x
	f = w | u&8388608
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 2 {
		n = y
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 == 0 {
		z = l
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	z = R
l:
	if z != 0 {
		n = 2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = T
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+44))
	A = g + U + 3
	if n&255 == 1 {
		D = A
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+56))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(B) < uint32(g) {
		goto n
	}
	C = g
o:
	D = V + A - C
m:
	o = D << 4
	W = *(*int32)(unsafe.Add(a, _consts[94]))
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(o) <= uint32(W-p) {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn3574(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	E = f | 262144
q:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	F = l1 + 28
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
a:
	m.StepsLeft = b
	return 0
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ag
	goto r
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8435159, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != 0 {
		goto s
	}
	k = t
	f = 33554432
	goto c
h:
	w = 37749512
	goto i
j:
	x = i
	goto k
s:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = P
	f = 35652360
	goto c
n:
	C = B
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[95])) = p + o
	e = p
	E = f
	goto q
}
func Fn4492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Q, R, h, A, k, B, S, p, C, D, T, q, r, U, V int32
	var W, n, X, E, Y, F, i, G, H, s, l, t, Z, aa, ab, ac int32
	var ad, j, d, u, I, J, o, v, w, ae, x, af, ag, ah, K, ai int32
	var aj, y, L, f, g, N, e, ak, z, al, O, am, P, an, ao, ap int32
	var aq int32
	c = *(*int32)(unsafe.Add(a, _consts[98]))
	if c != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn4493(m, l0, l1, -1, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = b
	return Q
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h)+64))
	k = base.I32_div_s(c-A, int32(28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if B == 127 {
		goto j
	}
	if B != 70 {
		goto e
	}
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 == 0 {
		goto e
	}
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if p < C {
		goto k
	}
	D = p
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = D
	r = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, 8))
	F = U
	i = V
o:
	G = i - k
	if uint32(i) < uint32(G) {
		goto p
	}
	H = G
q:
	s = H
	l = k*28 + A + 25
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		j = h
		d = i
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	if t == 70 {
		goto f
	}
	if t == 127 {
		goto f
	}
	if t != 62 {
		j = h
		d = i
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z&6 == 0 {
		j = h
		d = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+-21)))
	m.StepsLeft = b - 1
	Fn5095(m, l0+aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F)+8))
	j = ac
	d = ad
d:
	u = 0
	I = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if u < I {
		goto s
	}
	J = u
t:
	o = u
	v = 12
	w = -1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == o {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+96))
	x = ae + v
	af = *(*int32)(unsafe.Add(a, uint32(x+-12)))
	if uint32(d) < uint32(af) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+-8)))
	if uint32(d) < uint32(ag) {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ah) <= uint32(d) {
		K = w
		goto w
	}
v:
	K = o
w:
	o = o + 1
	v = v + 16
	w = K
	goto u
c:
	m.StepsLeft = b
	return 0
e:
	j = h
	d = k
	goto d
k:
	D = C
	goto l
n:
	W = *(*int32)(unsafe.Add(a, uint32(h)+92))
	n = W + r
	X = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(k) < uint32(X) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if uint32(E) <= uint32(k) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if T == Y&-8 {
		F = n
		i = E
		goto o
	}
h:
	q = q + -1
	r = r + 12
	goto m
p:
	H = 0
	goto q
f:
	s = s + -1
	l = l + 28
	goto r
s:
	J = I
	goto t
g:
	m.StepsLeft = b - 1
	Fn3651(m, l0, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aj&6 == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	L = y + -54
	if 18 < uint32(L) {
		goto x
	}
	if int32(1)<<(uint(L)%32)&262147 != 0 {
		goto b
	}
x:
	if uint32(y+-146) < 2 {
		goto b
	}
	if y == 109 {
		goto b
	}
	f = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if uint32(g+-16) < 6 {
		e = f
		goto a
	}
	N = g + -122
	if 26 < uint32(N) {
		goto y
	}
	if int32(1)<<(uint(N)%32)&67174403 != 0 {
		e = f
		goto a
	}
y:
	if uint32(g+-114) < 2 {
		e = f
		goto a
	}
	switch g + -194 {
	case 0, 2:
		e = f
		goto a
	case 1:
		goto z
	default:
	}
	if g == 48 {
		e = f
		goto a
	}
	if g == 154 {
		e = f
		goto a
	}
	if g == 180 {
		e = f
		goto a
	}
	if g == 189 {
		e = f
		goto a
	}
z:
	e = 0
a:
	if e != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if al == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	P = am + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	ap = Fn4493(m, l0, l1, w, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	m.StepsLeft = b
	return ap
}
func Fn4499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, A, n, e, f, c, B, C, o, p, i, D, E, F, G int32
	var H, I, J, K, L, N, O, P, d, Q, R, j, S, q, T, r int32
	var U, V, W, X, Y, g, Z, aa, s, ab, ac, t, ad, u, ae, af int32
	var ag, ah, k, ai, v, aj, w, ak, al, x int32
	var l, am, y float64
	var an int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if A != 10 {
		e = 0
		f = h
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	e = n
	f = n + 8
h:
	c = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B + -3 {
	case 0:
		goto c
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	}
q:
	d = 0
a:
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	if Q == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if S == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	r = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X
c:
	d = 1
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(P != 0)
	goto a
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	c = O + 8
	goto i
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = base.B2i32(N != 0)
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	if I == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = J
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	d = base.B2i32(F != 0)
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 1 < uint32(p) {
		goto c
	}
	i = 0
	if p == i {
		d = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if D == 48 {
		d = i
		goto a
	}
	goto c
k:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(l, l) != 0 {
		y = l
		goto s
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)))
	y = am
s:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto q
b:
	m.StepsLeft = b
	return 0
r:
	if d == 0 {
		goto t
	}
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(g))) = an
	if e == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if ae != 1 {
		x = u
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b
	return af
f:
	m.StepsLeft = b
	return x
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ai == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
g:
	x = l1 + 28
	goto f
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ac == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
	goto d
}
func Fn4531(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 == 0 {
		goto d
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
d:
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
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 == 0 {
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 == 0 {
		t = l
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
i:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto h
e:
	if g != 0 {
		f = d
		o = g
		goto l
	}
	m.StepsLeft = c - 1
	Fn3627(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	f = 11252440
	o = G
l:
	if o&255 != 10 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
m:
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto k
}
func Fn4548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, d, ac, c, ad, r, ae, af, F, ag, ah, j, k, ai, aj, s int32
	var ak, G, t, u, v, H, I, J, K, L, w, x, al, N, O, y int32
	var P, l, n, am, Q, an, ao, R, z, S, A, o, B, ap, aq, ar int32
	var as, at, au, av, aw, h, T, p, U, q, C, D, ax, i, g, ay int32
	var az, E, aA, e, aB, f, aC, V, aD, aE, aF, W, aG, X, aH, Y int32
	var Z, aI, aa, aJ int32
	var aK int64
	ab = 11252608
	d = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = d + 16
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	F = af + -1
	ag = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(ag*24) <= uint32(F) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[100]))
	j = ah + F
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == c {
		h = j
		goto d
	}
	if k == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != ak {
		goto b
	}
	G = 16
	t = 0
	if s == t {
		w = t
		goto f
	}
	u = k + G
	v = c + G
	H = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I != J {
		goto m
	}
	K = 1
	L = H + -1
	if L != 0 {
		u = u + K
		v = v + K
		H = L
		goto l
	}
	w = t
f:
	if w == 0 {
		h = j
		goto d
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[100]))
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x+(al|N)<<2)))
	if O == -1 {
		goto g
	}
	y = x + O
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == c {
		A = y
		goto h
	}
	l = y
	n = P
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if am != N {
		goto e
	}
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != an {
		goto e
	}
	m.StepsLeft = b - 1
	ao = Fn7207(m, n+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		A = l
		goto h
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if R == -1 {
		goto g
	}
	z = x + R
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != c {
		l = z
		n = S
		goto n
	}
	A = z
h:
	o = A
o:
	if o != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	B = Fn5228(m, ab, c, 11252440)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = B - as + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	q = B
	C = at
i:
	if C&255 != 10 {
		i = q
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	E = D
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aB == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	V = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[32]))
	if aE == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF
t:
	m.StepsLeft = b
	return aa
j:
	m.StepsLeft = b - 1
	g = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149698
	aK = *(*int64)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	E = g
	goto q
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 12 {
		q = h
		C = T
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if U != 0 {
		q = p
		C = U
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	i = p
	goto j
m:
	w = I - J
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(au+av))) = o - aw + 1
	h = o
	goto d
g:
	o = 0
	goto o
c:
	m.StepsLeft = b
	return 0
a:
	aa = d + 28
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+52))))
	if aJ == 168 {
		d = aa
		goto k
	}
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	goto a
s:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W != 26 {
		Y = W
		Z = f
		goto u
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if aG&2 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = aH
	Z = X
u:
	if Y&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, Z)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, R, h, c, S, T, v, U, V, l, w, n, i, j, x, o int32
	var y, z, W, e, p, A, X, Y, B, Z, aa, C, D, ab, E, ac int32
	var F, G, H, q, I, J, f, k, r, s, t, K, L, ad, g, u int32
	var N, ae, af, O, ag, ah, P, ai, Q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = Fn5201(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + T
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	m.StepsLeft = b - 1
	Fn5205(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = V + l<<4
	if uint32(h) < uint32(d) {
		goto d
	}
	F = 0
	G = l
	H = w
	q = l0 + 48
e:
	I = d - F
	if uint32(d) < uint32(I) {
		goto f
	}
	J = I
g:
	f = 0
	k = G
	r = J
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto i
	}
	s = H + f
	t = *(*int32)(unsafe.Add(a, uint32(q+f+8)))
	if t != 0 {
		goto j
	}
	P = 1
k:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = P
	f = f + 16
	k = k + 1
	r = r + -1
	goto h
b:
	m.StepsLeft = b
	return l1 + 28
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(Q))) = 10170688
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	n = h
	i = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = w + i
	if n == 0 {
		goto m
	}
	x = l0 + i
	o = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if o != 0 {
		goto n
	}
	C = 1
o:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = C
	n = n + -1
	i = i + 16
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+56))
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = h
	G = h + l
	H = j
	q = l0 + ab<<(uint(E)%32) + ac<<(uint(E)%32) + 48
	goto e
n:
	y = x + 48
	if o&255 != 10 {
		e = y
		p = o
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(z)+16))
	e = z + 8
	p = W
p:
	if p&65280 == 0 {
		B = p
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = Y
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	*(*int32)(unsafe.Add(a, uint32(j+4))) = Z
	C = B
	goto o
f:
	J = 0
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	goto b
j:
	K = q + f
	if t&255 != 10 {
		g = K
		u = t
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)+16))
	g = L + 8
	u = ad
r:
	if u&65280 == 0 {
		O = u
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = af
s:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	*(*int32)(unsafe.Add(a, uint32(s+4))) = ag
	P = O
	goto k
}
func Fn4571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, J, K, h, L, r, N, s int32
	var O, P, Q, t, R, S, T, i, U, u, V, v, W, X, Y, Z int32
	var e, w, f, aa, d, x, ab, ac, ad, j, k, ae, af, ag, l, ah int32
	var y, ai, z, aj, ak, al, am, c, g, an, ao, ap, aq, A, ar, as int32
	var at, n, au, B, av, C, aw, ax, ay, az int32
	_ = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	e = Z
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if f&6 != 0 {
		goto g
	}
	if f == 8 {
		goto g
	}
	if f != 1 {
		d = 0
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	c = 0
	g = aa
d:
	m.StepsLeft = b - 1
	an = Fn3164(m, e, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if as&6 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if au == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	C = av + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ay + 28
a:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return az
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	t = Fn4831(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if t != 0 {
		e = t
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if S&6 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if U == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	v = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E+F)))
	if o != 0 {
		e = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	q = Fn4835(m, G, H, 512)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q != 0 {
		e = q
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if J&6 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if L == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 6 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	g = ab
	goto d
g:
	d = l0 + w
	goto h
l:
	if f != 8 {
		j = d
		goto i
	}
	if x != 0 {
		j = d
		goto i
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if ad == 6 {
		goto m
	}
	j = 11252440
i:
	m.StepsLeft = b - 1
	k = Fn5118(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if k != 0 {
		c = k
		g = k
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if af&6 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ah == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[102]))
	c = al
	g = am
	goto d
}
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, h, e, u, f, v, w, ac, n, G, o, ad, x, y, H, p int32
	var i, ae, I, J, af, K, g, ag, ah, ai, aj, ak, al, am, k, an int32
	var ao, ap, L, aq, N, ar, as, at, au, av, aw, ax, d, O, ay, az int32
	var z, A, aA, P, B, Q, q, r, aB, R, aC, aD, S, C, T, D int32
	var U, aE, l, j, aF, aG, aH, V, aI, W, aJ, X, Y, s, aK, aL int32
	var E, t int32
	var c, Z, F, aa float64
	_ = ay
	ab = m.G0
	h = ab - 16
	m.G0 = h
	e = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch u + -2 {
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
	case 7:
		goto v
	case 8:
		goto w
	}
	if 1 < uint32(u) {
		goto x
	}
	if u != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3620(m, l2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
z:
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	d = ax
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != 0 {
		z = O
		goto A
	}
	m.StepsLeft = b - 1
	ay = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = az
A:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A+(aA|z)<<2)))
	if P == -1 {
		goto i
	}
	B = A + P
	Q = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Q == d {
		D = B
		goto j
	}
	q = B
	r = Q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != z {
		goto e
	}
	if r == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != aC {
		goto e
	}
	m.StepsLeft = b - 1
	aD = Fn7207(m, r+16, d+16, R)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		D = q
		goto j
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if S == -1 {
		goto i
	}
	C = A + S
	T = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if T != d {
		q = C
		r = T
		goto B
	}
	D = C
j:
	U = D
C:
	t = base.B2i32(U != 0)
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aF&4 == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aG) <= uint32(j) {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = aH + j<<4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aI != 0 {
		E = V
		goto l
	}
k:
	E = 0
l:
	t = base.B2i32(E != 0)
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	j = l
	goto g
m:
	t = 0
	goto f
x:
	m.StepsLeft = b - 1
	Fn4125(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
v:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	l = au
	goto d
r:
	l = 1
	goto d
q:
	l = 0
	goto d
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aj&64 != 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
E:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = 0
n:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto h
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto h
	}
	if base.F64_eq(c, base.F64_convert_i32_s(k)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ao&64 != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	if L != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5253(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
w:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ai + 8
	goto p
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ah
	goto d
u:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		d = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < v {
		goto G
	}
	if v != 45 {
		d = f
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ac+-58)&255) < 246 {
		d = f
		goto c
	}
G:
	n = f + 16
	G = h + 12
	o = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = base.B2i32(ad == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(n+x))))
	if uint32(w) < 2 {
		goto H
	}
	if y == 48 {
		g = o
		goto b
	}
H:
	H = w - x
	if 10 < H {
		g = o
		goto b
	}
	if y < 51 {
		goto I
	}
	if H == 10 {
		g = o
		goto b
	}
I:
	p = x + 1
	i = y + -48
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	if w != p {
		goto K
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ae != 45 {
		goto L
	}
	I = 0
	if i+-1 < I {
		g = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - i
M:
	g = 1
b:
	if g == 0 {
		d = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = ag
	goto g
K:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	K = (af + -48) & 255
	if 9 < uint32(K) {
		g = o
		goto b
	}
	p = p + 1
	i = i*10 + K
	goto J
L:
	J = 0
	if i < J {
		g = J
		goto b
	}
	goto M
F:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto N
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto O
	}
N:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Z = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(F, float64(0)) != 0 {
		goto P
	}
	aa = F
Q:
	k = base.I32_trunc_sat_f64_u(aa)
	goto n
a:
	m.StepsLeft = b
	return 0
O:
	k = base.I32_trunc_sat_f64_s(c)
	goto n
P:
	aa = base.F64_add(base.F64_ceil(F), Z)
	goto Q
o:
	N = 0
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	if ar == N {
		j = k
		goto g
	}
	t = N
	goto f
y:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8510010, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto z
i:
	U = 0
	goto C
D:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = W + (aJ|j)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto k
	}
	s = W + Y
	aK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aK != j {
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aL == 0 {
		E = s
		goto l
	}
S:
	X = s + 12
	goto R
}
func Fn4774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, p, d, q, w, r, x, H, h, i, I, y, J, K, j, k int32
	var L, z, N, O, c, A, P, e, Q, R, s, S, T, U, V, W int32
	var B, X, f, Y, Z, l, g, t, aa, C, ab, ac, D, ad, ae, af int32
	var n, ag, ah, o, u, ai, E, aj, ak, v, F, al, am int32
	_ = V
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = l0 + G
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	w = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(w) < uint32(d) {
		goto g
	}
	r = w
h:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if H&4 == 0 {
		goto i
	}
	h = x + d<<4
	i = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != i {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = l1 + I
	J = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if J != 1 {
		v = y
		goto c
	}
	F = y
l:
	m.StepsLeft = b - 1
	al = Fn3659(m, l0, F)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = b
	return al
g:
	r = d
	goto h
c:
	m.StepsLeft = b
	return v
d:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Q == 0 {
		n = e
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R != 10 {
		f = e
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	V = Fn3636(m, e, c, 8, int32(uint32(U)>>31))
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ak + 28
	goto c
n:
	c = h
	A = i + 1
	goto d
i:
	j = x + d*24
	k = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != k {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = l1 + L
	N = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if N == 1 {
		F = z
		goto l
	}
	v = z
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if K != 0 {
		goto n
	}
	h = h + 16
	i = i + 1
	goto j
q:
	c = j
	A = k + 1
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if O != 0 {
		goto q
	}
	j = j + 24
	k = k + 1
	goto o
e:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 10 {
		o = c
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	o = ah + 8
r:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	if E&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	goto a
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != 10 {
		l = c
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Z + 8
s:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if C&65280 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
t:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
m:
	B = s + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if X == 0 {
		n = B
		goto e
	}
	f = B
	goto f
b:
	m.StepsLeft = b
	return 0
u:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4790(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, g, l, e, n, o, p, q, r, c, h, s, t int32
	var u, v, w, x, y, z, A int32
	var B, f int64
	_, _, _ = n, o, p
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	*(*int32)(unsafe.Add(a, _consts[105])) = 15
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(d)
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[108])) = d
	*(*int32)(unsafe.Add(a, _consts[109])) = d
	*(*int32)(unsafe.Add(a, _consts[110])) = 11252472
	*(*int32)(unsafe.Add(a, _consts[111])) = 11252600
	B = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, _consts[113])) = B
	m.StepsLeft = b - 1
	Fn3572(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, 11252608, 64, 80, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn137(m, 11249468, 2671)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5199(m, 11252652, 8, g, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = e
	*(*int32)(unsafe.Add(a, _consts[83])) = e
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	*(*int32)(unsafe.Add(a, _consts[116])) = e
	n = 11252944
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	*(*int64)(unsafe.Add(a, _consts[118])) = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = 4
	o = 11252960
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	*(*int64)(unsafe.Add(a, _consts[121])) = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = 16
	p = 11252976
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
	*(*int64)(unsafe.Add(a, _consts[124])) = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = 16
	m.StepsLeft = b - 1
	Fn3225(m, 11253020, 1024)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn104(m, 11253036)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, _consts[32])) = f
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(c)
	*(*uint16)(unsafe.Add(a, _consts[127])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[62])) = c
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	h = 11253200
	*(*int32)(unsafe.Add(a, _consts[90])) = h
	*(*int64)(unsafe.Add(a, _consts[128])) = 16
	base.MemoryFill(m, h, c, int32(192))
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, _consts[130])) = t
	u = *(*int32)(unsafe.Add(a, _consts[113]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, _consts[131])) = v
	w = *(*int32)(unsafe.Add(a, _consts[132]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, _consts[133])) = x
	*(*int64)(unsafe.Add(a, _consts[134])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[135])) = f
	*(*int64)(unsafe.Add(a, _consts[136])) = f
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	m.StepsLeft = b - 1
	Fn3296(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3178(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = 1
		*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(A)
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn4923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, X, e, Y, z, j, Z, d, A, aa, ab, k, l, ac int32
	var B, n, C, h, i, ad, D, ae, af, E, o, F, p, q, r, ag int32
	var G, ah, H, ai, aj, ak, al, I, s, t, J, K, L, u, v, f int32
	var am, w, N, O, P, an, x, Q, ao, ap, c, y, R, S, aq, T int32
	var ar, as, at, au, U, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	_ = aa
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = W + X<<4
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = base.I32_div_s(l1-Y, int32(28))
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	if j == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != 0 {
		k = A
		goto j
	}
	m.StepsLeft = b - 1
	aa = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = ab
j:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l+(ac|k)<<2)))
	if B == -1 {
		goto d
	}
	n = l + B
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C == d {
		p = n
		goto e
	}
	h = n
	i = C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != k {
		goto a
	}
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != ae {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn7207(m, i+16, d+16, D)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		p = h
		goto e
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == -1 {
		goto d
	}
	o = l + E
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F != d {
		h = o
		i = F
		goto k
	}
	p = o
e:
	q = p
l:
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ag == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ah + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5416(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[141]))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	I = l1 + 16
	s = Z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	if t != al {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = 0
	if K < J {
		goto o
	}
	L = K
p:
	u = L
	v = 12
	f = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	w = am + v
	N = *(*int32)(unsafe.Add(a, uint32(w+-12)))
	if uint32(z) < uint32(N) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	if O == 0 {
		x = f
		goto h
	}
	if uint32(O+-1) <= uint32(z) {
		x = f
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	x = f - (base.B2i32(uint32(P) < uint32(N)) | base.B2i32(uint32(an) < uint32(P)))
h:
	u = u + -1
	v = v + 16
	f = x
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[142])) = l0
	aC = 1
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, _consts[16])) = aD
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8499928, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[142])) = l0
	ay = 1
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, _consts[16])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8564104, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = 0
	goto l
b:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	c = l1 + -28
	y = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = -1
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = R
	*(*int64)(unsafe.Add(a, uint32(c+8))) = -1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[144]))))
	T = *(*int32)(unsafe.Add(a, _consts[145]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T+S<<2)+2)))
	if ar&128 == R {
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(at) <= uint32(as) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4778(m, c)
	a = m.M
	b = m.StepsLeft
i:
	au = *(*int32)(unsafe.Add(a, _consts[146]))
	U = 2
	av = *(*int32)(unsafe.Add(a, uint32(T+aq<<(uint(U)%32))))
	m.StepsLeft = b - 1
	aw = Fn4779(m, av, c)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(au+aw<<(uint(U)%32))))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	c = c + -28
	y = y + -1
	goto s
n:
	if t == -1 {
		goto r
	}
	Q = ak + t*20
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	I = Q + 12
	s = s + (ao^-1)>>31
	goto m
o:
	L = J
	goto p
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, y, z, A, B, C, D, E, F, g, h, G int32
	var H, e, I, J, K, L, N, i, j, k, O, P, Q, R, l, S int32
	var T, U, d, V, W, X, Y, Z, aa, ab, n, ac, ad, o, ae, af int32
	var ag, p, ah, f, ai, q, r, aj, ak, al, s, am, an, t, ao, ap int32
	var aq int64
	_ = ae
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	if v < 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[142]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	y = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 151
	*(*uint8)(unsafe.Add(a, uint32(y)+24)) = uint8(A)
	if l3 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if B == 1 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	if C&2 == 0 {
		goto c
	}
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if E&64 != 0 {
		g = 6
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + 1
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	h = 0
	m.StepsLeft = b - 1
	G = Fn4918(m, h, 61, h, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = G
g:
	j = *(*int32)(unsafe.Add(a, _consts[142]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O != 1 {
		o = l1
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Q = Fn450(m, 8563827, P, 8563825)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn422(m, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if U != 549 {
		n = l
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(W)
	aq = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	X = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = X
	m.StepsLeft = b - 1
	Y = Fn422(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn428(m, 549, Y, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = aa
i:
	m.StepsLeft = b - 1
	ac = Fn440(m, l1, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = ac
h:
	m.StepsLeft = b - 1
	ae = Fn5036(m, l0, o, l3, l4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 28
	p = *(*int32)(unsafe.Add(a, _consts[142]))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+64))
	f = ah + x*ag
	ai = *(*int32)(unsafe.Add(a, uint32(p)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(q)
	r = l0 + 8
	if q != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn4920(m, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	s = aj
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	if l3 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if am&64 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = an + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	goto l
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	e = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(J)
	K = 69
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(K)
	m.StepsLeft = b - 1
	L = Fn5055(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	i = e
	goto g
j:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	s = al
	goto k
}
func Fn5110(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, d, v, w, x, h, y, z, A, B int32
	var i, C, D, E, F, G, H, I, J, K, L, j, N, e, k, O int32
	var P, f, g, Q, l, R int32
	var S, n, T, o float64
	var U int64
	p = m.G0
	c = p - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch q + -1 {
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto a
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 1 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, i, c+16, 5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != -1 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
l:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	T = *(*float64)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if N == j {
		goto m
	}
	o = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	if A != 0 {
		goto o
	}
	n = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	S = Fn143(m, d+16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(u)
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(s)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
b:
	m.StepsLeft = b
	return
o:
	n = float64(1)
	goto p
m:
	o = T
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = k + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l&65280 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto c
}
func Fn5113(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, j, A, k, B, C, l, n, d, D, E int32
	var f, F, G, o, H, I, J, K, p, q, L, N, O, P, Q, R int32
	var S, T, U, V, r, s, e, t, W, X, g, h, Y, u, Z int32
	var i float64
	var aa int64
	v = m.G0
	c = v - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch w + -1 {
	default:
	case 1, 2:
		goto a
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 1 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+72))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, q, c+16, 18)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != -1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
m:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r&-2 == 2 {
		goto n
	}
	s = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto p
	}
	p = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto a
g:
	n = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch D {
	case 0:
		f = n
		goto d
	case 1:
		goto r
	default:
	}
s:
	f = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
f:
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(i, i) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
t:
	if base.F64_ne(i, float64(0)) != 0 {
		goto u
	}
	l = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto w
	}
	k = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto y
	}
	j = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto a
b:
	m.StepsLeft = b
	return
y:
	j = 3
	goto z
w:
	k = 3
	goto x
u:
	l = 3
	goto v
r:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if E == 48 {
		f = n
		goto d
	}
	goto s
p:
	p = 3
	goto q
n:
	s = r
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = t + -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if u&65280 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
	goto c
}
func Fn5114(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, u, v, w, g, x, y, h, z, A int32
	var B, C, D, E, F, i, G, H, I, J, K, L, N, O, P, Q int32
	var j, R, S, T, k, d, l, U, V, e, f, W, n, X, Y int32
	var Z float64
	var aa, ab int64
	o = m.G0
	c = o - 48
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch p {
	default:
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto b
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 1 {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+72))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, i, c+32, 6)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = L
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto b
g:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8455113, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto b
f:
	Z = *(*float64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn5116(m, Z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn5115(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y&64 != 0 {
		goto n
	}
	h = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	t = Fn5314(m, 0, 8512805, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto b
a:
	m.StepsLeft = b
	return
n:
	h = 6
	goto o
l:
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q + j
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8472027, c+j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	k = 6
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = l + -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if n&65280 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	goto c
}
func Fn5148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, i, n, o, p, d, q, D, E, r, F, G, H, I, J int32
	var K, s, j, L, e, k, l, t, u, v, g, w, N, O, x, P int32
	var Q, R, S, T, U, y, z, V, h, W, X, Y, A, Z, aa, ab int32
	var B, ac, c, ad int32
	_ = aa
	C = m.G0
	f = C - 16
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		j = l1
		goto c
	}
	if i != 10 {
		d = l1
		q = i
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = n + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if p == 4 {
		j = o
		goto c
	}
	d = o
	q = p
j:
	if q != 8 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	r = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	F = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = 0
		goto b
	}
d:
	m.StepsLeft = b - 1
	H = Fn5103(m, d, f+15)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if J != 1 {
		e = d
		k = H
		goto e
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8549702, d, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = -1
	if l0 == d {
		c = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = s
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8444259, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 4 {
		z = l2
		goto g
	}
	if l != 10 {
		g = l2
		w = l
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 4 {
		z = u
		goto g
	}
	g = u
	w = v
k:
	if w != 8 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	x = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	P = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, e, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = 0
		goto b
	}
h:
	m.StepsLeft = b - 1
	R = Fn5103(m, g, f+14)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if T != 1 {
		h = R
		goto i
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8549702, e, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = -1
	if l0 == e {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = y
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	e = j
	k = L
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	if uint32(h) < 32 {
		goto l
	}
	if h < 1 {
		goto m
	}
	if e != l0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k >> 31
o:
	c = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	h = V
	goto i
l:
	if e != l0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k >> (uint(h) % 32)
	goto o
m:
	X = *(*int32)(unsafe.Add(a, _consts[116]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if Y&1 != 0 {
		goto f
	}
	A = 0
	Z = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	aa = Fn3405(m, Z, A, 8444259, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if e == l0 {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = B
	goto b
}
func Fn5247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, t, T, u, h, v, U, w, i, x, j, c, d, V, k int32
	var W, l, n, o, y, z, A, B, C, p, D, X, E, Y, F, G int32
	var Z, aa, ab, ac, H, I, J, ad, e, q, ae, af, K, L, ag, ah int32
	var ai, r, g, aj, N, O, P, ak, al, Q, am, an, R, s int32
	var ao int64
	S = m.G0
	f = S - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		h = t
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	u = Fn5286(m, l1+16, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	h = u
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = v + (U|h)<<2
	i = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = -1
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == x {
		s = x
		goto b
	}
	c = v + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == l1 {
		goto h
	}
	if d == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V != h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != W {
		goto a
	}
	l = 0
	if k == l {
		p = l
		goto e
	}
	n = d + 16
	o = l1 + 16
	y = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z != A {
		goto j
	}
	B = 1
	C = y + -1
	if C != 0 {
		n = n + B
		o = o + B
		y = C
		goto i
	}
	p = l
e:
	if p != 0 {
		goto a
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	E = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	if D&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = I + H
	ad = base.I32_div_u_s(j, int32(24))
	if J != ad {
		goto d
	}
	e = J
	q = I*24 + -40
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+q))))
	if af == 0 {
		e = e + -1
		q = q + -24
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(K) < uint32(e) {
		goto p
	}
	L = e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[91]))
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	r = ah * 12
	g = ai
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj != l0 {
		goto s
	}
	N = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) < uint32(e) {
		goto t
	}
	P = e
u:
	*(*int32)(unsafe.Add(a, uint32(N))) = P
s:
	r = r + -12
	g = g + 12
	goto r
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return s
v:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	s = R
	goto b
a:
	w = c + 12
	i = c
	goto g
j:
	p = z - A
	goto e
k:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto c
	}
w:
	m.StepsLeft = b
	return 0
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+(aa|ab)<<2))) = G
	goto m
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ak == 0 {
		goto v
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(f))) = ao
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto w
	}
	s = Q
	goto b
p:
	L = K
	goto q
t:
	P = O
	goto u
}
func Fn5284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, ag, J, v, w, x, ah, k, y, z, ai, l, K, n int32
	var aj, A, B, L, o, g, ak, N, O, al, P, c, Q, am, an, ao int32
	var ap, aq, C, ar, as, at, d, D, R, S, au, h, T, U, i, V int32
	var E, av, W, aw, p, X, ax, q, F, G, ay, r, Y, s, az, H int32
	var I, Z, t, j, aA, aa, ab, aB, ac, e, aC, ad, aD, aE, aF, aG int32
	var u int32
	_, _ = aD, aF
	ae = m.G0
	f = ae - 16
	m.G0 = f
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if af&4 != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = ag * 24
	w = J
	x = J + 20
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ah == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if k == 0 {
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 47 < y {
		goto m
	}
	if y != 45 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((ai+-58)&255) < 246 {
		goto c
	}
m:
	l = k + 16
	K = f + 12
	n = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	A = base.B2i32(aj == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(l+A))))
	if uint32(z) < 2 {
		goto n
	}
	if B == 48 {
		c = n
		goto a
	}
n:
	L = z - A
	if 10 < L {
		c = n
		goto a
	}
	if B < 51 {
		goto o
	}
	if L == 10 {
		c = n
		goto a
	}
o:
	o = A + 1
	g = B + -48
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	if z != o {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ak != 45 {
		goto r
	}
	N = 0
	if g+-1 < N {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0 - g
s:
	c = 1
a:
	if c != 0 {
		goto t
	}
c:
	Q = 24
	v = v + -24
	w = w + Q
	x = x + Q
	goto l
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return u
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	C = Fn5201(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = at
	D = as * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto v
	}
	u = C
	goto d
g:
	if l1 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	am = Fn5221(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	u = am
	goto d
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+o))))
	P = (al + -48) & 255
	if 9 < uint32(P) {
		c = n
		goto a
	}
	o = o + 1
	g = g*10 + P
	goto p
r:
	O = 0
	if g < O {
		c = O
		goto a
	}
	goto s
w:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ao&64 != 0 {
		u = l0
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
	u = l0
	goto d
e:
	m.StepsLeft = b
	return 0
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if R != 12 {
		h = d
		T = R
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	h = S
	T = au
x:
	if T&255 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	i = *(*int32)(unsafe.Add(a, uint32(d+20)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if V&65280 == 0 {
		q = h
		goto i
	}
	if V&255 != 10 {
		p = h
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if av != 1 {
		p = h
		goto j
	}
	W = E + 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if aw == 0 {
		q = W
		goto i
	}
	p = W
j:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
	q = p
i:
	if i == 0 {
		ad = U
		goto y
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < F {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 47 < F {
		goto z
	}
	if F != 45 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ay+-58)&255) < 246 {
		goto f
	}
z:
	r = i + 16
	Y = f + 12
	s = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = base.B2i32(az == 45)
	I = int32(*(*int8)(unsafe.Add(a, uint32(r+H))))
	if uint32(G) < 2 {
		goto A
	}
	if I == 48 {
		e = s
		goto b
	}
A:
	Z = G - H
	if 10 < Z {
		e = s
		goto b
	}
	if I < 51 {
		goto B
	}
	if Z == 10 {
		e = s
		goto b
	}
B:
	t = H + 1
	j = I + -48
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	if G != t {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA != 45 {
		goto E
	}
	aa = 0
	if j+-1 < aa {
		e = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0 - j
k:
	e = 1
b:
	if e == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = aC
y:
	m.StepsLeft = b - 1
	aD = Fn5242(m, C, ad, q)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
h:
	d = d + 24
	D = D + -24
	goto u
f:
	m.StepsLeft = b - 1
	aF = Fn5226(m, C, i, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	goto h
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	ac = (aB + -48) & 255
	if 9 < uint32(ac) {
		e = s
		goto b
	}
	t = t + 1
	j = j*10 + ac
	goto C
E:
	ab = 0
	if j < ab {
		e = ab
		goto b
	}
	goto k
	goto k
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, h, c, j, i, d, y, e, T, U, V, W, X, Y, Z int32
	var aa, g, ab, z, k, ac, A, l, ad, B, n, ae, C, o, af, D int32
	var p, ag, E, F, ah, q, G, ai, H, aj, I, J, r, ak, s, al int32
	var t, u, v, K, L, N, O, P, w, f, am, Q, an, ao, ap, R int32
	_, _ = ai, ao
	x = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	c = 5381
	j = x
	i = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	y = l1 + i
	if !(uint32(y) < 8) {
		e = 33
		T = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		U = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
		V = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
		W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
		X = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
		Y = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
		Z = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
		aa = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
		c = (((((((c*e+T)*e+U)*e+V)*e+W)*e+X)*e+Y)*e+Z)*e + aa
		j = j + 8
		i = i + -8
		goto k
	}
	g = l0 - i
	switch y {
	default:
		q = c
	case 1:
		goto l
	case 2:
		D = c
		p = g
		goto a
	case 3:
		goto m
	case 4:
		B = c
		n = g
		goto b
	case 5:
		goto n
	case 6:
		z = c
		k = g
		goto c
	case 7:
		goto o
	}
p:
	G = q | -2147483648
	ai = 0
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	aj = *(*int32)(unsafe.Add(a, _consts[155]))
	I = H + (q|aj)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto r
	}
	r = H + J
	ak = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ak != G {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if al != l1 {
		goto d
	}
	t = 0
	if l1 == t {
		w = t
		goto e
	}
	u = s + 16
	v = l0
	K = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L != N {
		goto t
	}
	O = 1
	P = K + -1
	if P != 0 {
		u = u + O
		v = v + O
		K = P
		goto s
	}
	w = t
e:
	if w == 0 {
		R = s
		goto f
	}
d:
	I = r + 12
	goto q
g:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	q = E*33 + ah
	goto p
a:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	E = D*33 + ag
	F = p + 1
	goto g
h:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	D = C*33 + af
	p = o + 1
	goto a
b:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = B*33 + ae
	o = n + 1
	goto h
i:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	B = A*33 + ad
	n = l + 1
	goto b
c:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	A = z*33 + ac
	l = k + 1
	goto i
o:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	z = c*33 + ab
	k = l0 - i + 1
	goto c
l:
	E = c
	F = g
	goto g
m:
	C = c
	o = g
	goto h
n:
	A = c
	l = g
	goto i
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return R
r:
	m.StepsLeft = b - 1
	f = Fn5420(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	Q = f + 16
	if l1 == 0 {
		goto u
	}
	base.MemoryCopy(m, Q, l0, l1)
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+l1))) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b - 1
	ao = Fn5228(m, 11253844, f, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto j
	}
	R = f
	goto f
t:
	w = L - N
	goto e
j:
	m.StepsLeft = b
	return 0
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, h, d, O, P, s, e, t, i, Q, n, u, R, S, T, v int32
	var U, w, j, V, c, W, X, Y, Z, aa, ab, ac, o, x, ad, ae int32
	var y, g, z, f, af, A, B, ag, p, C, D, E, F, ah, ai, aj int32
	var ak, al, am, G, an, ao, ap, aq, ar, q, as, r, H, I, J, K int32
	var L, k, at, l int32
	_, _ = ag, al
	N = m.G0
	h = N - 16
	m.G0 = h
	m.StepsLeft = b - 1
	d = Fn5386(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if uint32(l2) < 2093057 {
		goto a
	}
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	e = (l2 + s + -1) & (P - s)
	if e != d {
		goto g
	}
	t = l0 + 156
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != l1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
i:
	l = l1
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b
	return 0
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	q = ar + c
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = as + c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(q) < uint32(H) {
		goto k
	}
	I = q
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(J) {
		goto m
	}
	K = r
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = l0 + 156
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	if k == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if at != l1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
p:
	l = l1
	goto c
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn5374(m, l0, 8559299, ap, l2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(d) < uint32(l3) {
		goto s
	}
	G = l3
t:
	m.StepsLeft = b - 1
	an = Fn5383(m, l0, l1, l2, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	l = an
	goto c
g:
	if uint32(d) <= uint32(e) {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l1, d, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	v = d - e
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = T - v
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U - v
	w = l0 + 156
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != l1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
w:
	l = l1
	goto c
j:
	t = i + 8
	goto h
u:
	c = e - d
	W = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(c) <= uint32(W-X) {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5369(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(c) <= uint32(aa-ab) {
		goto f
	}
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ac == 0 {
		goto r
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if x == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l1, d, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto a
	}
	goto e
x:
	w = j + 8
	goto v
z:
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	f = -1
d:
	if f != -1 {
		goto B
	}
	B = 8572794
C:
	ag = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	if C != 0 {
		E = C
		goto D
	}
	D = 28034768
	*(*int32)(unsafe.Add(a, _consts[50])) = D
	E = D
D:
	if 76 < uint32(p) {
		goto E
	}
	F = p
F:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[51]))))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	aj = Fn7088(m, ah+10414028, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	ak = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	al = Fn7168(m, ak, B, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
B:
	if f == l1+d {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if af == c {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	A = -1
H:
	if A == 0 {
		goto a
	}
	B = 8572825
	goto C
A:
	y = c + 24
	if !(uint32(c) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		f = -1
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn7235(m, y)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		f = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	z = g + 24
	if c == 0 {
		goto I
	}
	base.MemoryFill(m, z, int32(0), c)
I:
	f = z
	goto d
G:
	m.StepsLeft = b - 1
	Fn7238(m, f+-24)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto H
E:
	F = 0
	goto F
s:
	G = d
	goto t
k:
	I = H
	goto l
m:
	K = J
	goto n
q:
	L = k + 8
	goto o
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, e, g, p, h, F, q, r, i, s, t, f, j, G, H int32
	var u, v, I, J, K, L, N, O, c, w, P, k, Q, x, l, R int32
	var y, z, A, n, B, S, T, C, U, D, E, V, W, X int32
	o = 8
	if uint32(o) < uint32(l2) {
		goto d
	}
	d = o
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 3072 < uint32(l2) {
		goto f
	}
	g = d + -1
	if 64 < uint32(l2) {
		goto g
	}
	h = int32(uint32(g) >> 3)
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = h << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	i = F + r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if uint32(i) < uint32(e) {
		goto i
	}
	s = i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	t = l0 + q + 20
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(f+r+-4)))
	u = G ^ H
	v = 16711935
	if j != base.I32_rotr(u&v, int32(8))|base.I32_rotr(u, int32(24))&v {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	c = f
b:
	if l3 == 0 {
		goto n
	}
	base.MemoryCopy(m, c, l1, l3)
n:
	w = l1 & 2097151
	if w != 0 {
		goto o
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5380(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(D) < uint32(e) {
		goto p
	}
	E = D
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	m.StepsLeft = b
	return c
d:
	d = l2
	goto e
r:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 2093056 < uint32(l2) {
		goto t
	}
	m.StepsLeft = b - 1
	K = Fn5378(m, l0, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
g:
	p = base.I32_clz(g)
	h = int32(uint32(g)>>(uint(29-p)%32)) - p<<2 + 104
	goto h
i:
	s = e
	goto j
k:
	m.StepsLeft = b - 1
	I = Fn5377(m, l0, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		c = I
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	N = Fn5379(m, l0, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
o:
	k = l1 & -2097152
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != l0 {
		goto s
	}
	x = int32(uint32(w) >> 12)
	l = *(*int32)(unsafe.Add(a, uint32(k|x<<2)+416))
	if !(-1 < l) {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		y = l << 2 & 124
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R - z
		A = l0 + y
		n = *(*int32)(unsafe.Add(a, uint32(A)+20))
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		B = 16711935
		S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l1+z+-4))) = base.I32_rotr(n&B, int32(8)) | base.I32_rotr(n, int32(24))&B ^ S
		*(*int32)(unsafe.Add(a, uint32(A)+20)) = l1
		goto c
	}
	if l1&4095 != 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = l & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T - C<<12
	m.StepsLeft = b - 1
	Fn5381(m, l0, k, x, C)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
p:
	E = e
	goto q
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var J, g, h, b, s, K, t, u, L, v, N, O, w, P, Q, n int32
	var R, S, T, i, x, U, y, V, z, W, A, B, X, c, e, Y int32
	var Z, aa, f, C, o, D, p, j, q, ab, r, k, l, ac, ad, ae int32
	var E, F, af, ag, G, ah, ai, aj, H, I, ak, al int32
	J = m.G0
	g = J - 16
	m.G0 = g
	h = l0 + 20
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = h + int32(uint32(b)>>3)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = 1
	u = b & 7
	L = int32(int64(K) | int64(t<<(uint(u)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
	v = l1 + t
	if l3 == 0 {
		c = b
		e = v
		goto a
	}
	if uint32(b) < 192 {
		c = b
		e = v
		goto a
	}
	if b&32 != 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b<<6&1984 | N&63
	e = l1 + 2
a:
	if l2 == 0 {
		goto b
	}
	if l4|l3 == 0 {
		goto d
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[159]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+Y<<8+c&127<<1))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z*12)+uint32(_consts[160])))
	f = aa + c
	if l3 == 0 {
		goto e
	}
	C = g + 10
	o = 0
	D = *(*int32)(unsafe.Add(a, _consts[161]))
	if o < D {
		goto f
	}
	p = o
g:
	j = o
	q = 10181840
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if p == j {
		r = p
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if ab < f {
		goto j
	}
	r = j
i:
	k = f
	l = r
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if l < 1 {
		goto l
	}
	ac = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(C+l))) = uint8(ac)
	k = int32(uint32(k) >> 6)
	l = l + -1
	goto k
c:
	if b&16 == 0 {
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		w = 63
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		c = O&w<<6 | b<<12&61440 | P&w
		e = l1 + 3
		goto a
	}
	if b&8 == 0 {
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		n = 63
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		c = Q&n<<12 | u<<18 | R&n<<6 | S&n
		e = l1 + 4
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = 63
	x = T & i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	y = U & i
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	z = V & i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	A = W & i
	if b&4 == 0 {
		c = A<<18 | b<<24&50331648 | z<<12 | y<<6 | x
		e = l1 + 5
		goto a
	}
	B = 6
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	c = A<<24 | b<<30&1073741824 | z<<18 | y<<12 | x<<(uint(B)%32) | X&63
	e = l1 + B
	goto a
b:
	m.G0 = g + 16
	m.StepsLeft = d
	return e
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aj+c)+256)))
	I = h + int32(uint32(H)>>3)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = int32(int64(int32(1)<<(uint(H&7)%32)) | int64(ak))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(al)
	goto b
e:
	if 255 < uint32(f) {
		goto b
	}
	G = h + int32(uint32(f)>>3)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(int64(ah) | int64(int32(1)<<(uint(f&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ai)
	goto b
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	F = h + int32(uint32(E)>>3)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(int64(int32(1)<<(uint(E&7)%32)) | int64(af))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ag)
	goto b
f:
	p = D
	goto g
j:
	j = j + 1
	q = q + 4
	goto h
l:
	ad = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[162])))
	ae = ad | k
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ae)
	goto m
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, i, u, g, v, w, x, y, z, j, A int32
	var h, B, k, d, e, C, l, n, D, E, F, G, f, H, o, I int32
	var J, K, L, N int32
	_ = L
	p = m.G0
	c = p - 48
	m.G0 = c
	if l2 != -1 {
		goto f
	}
	if l5 == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if q != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if r&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5546(m, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	if l4 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5548(m, l0, l4, c+32, base.B2i32(l2 == -1))
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	L = Fn5241(m, l0, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	k = l1 + l2
	d = l3 - l2
	if uint32(d) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d == l {
		goto k
	}
	base.MemoryCopy(m, n, k, d)
k:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(n+d))) = uint8(D)
	f = e
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	if H&64 != 0 {
		goto l
	}
	o = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	m.StepsLeft = b - 1
	I = Fn5202(m, c+16, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	goto b
g:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if w != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if x&1 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5547(m, c+32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	u = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	g = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	if i&65280 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	goto b
h:
	m.StepsLeft = b - 1
	Fn5546(m, 11255144)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	A = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	h = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	if j&65280 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn5547(m, 11255160)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
j:
	if l3 == l2 {
		E = *(*int32)(unsafe.Add(a, _consts[41]))
		f = E
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[163])))
	f = G
	goto d
l:
	o = 6
	goto m
}
func Fn5620(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var P, c, C, D, E, F, G, H, I, J, f, g, n, h, p, o int32
	var q, d, r, i, s, t, u, e, v, j, w, x, y, k, z, Q int32
	var R, K, l, A, S, T, L, B, U, N, O int32
	P = m.G0
	c = P - 320
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			N = *(*int32)(unsafe.Add(a, uint32(l1+f)))
			O = 16711935
			*(*int32)(unsafe.Add(a, uint32(c+256+f))) = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
			f = f + 4
			continue
		}
		break
		break
	}
	g = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 64 {
			U = *(*int32)(unsafe.Add(a, uint32(c+256+g)))
			*(*int32)(unsafe.Add(a, uint32(c+g))) = U
			g = g + 4
			continue
		}
		break
		break
	}
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n != 192 {
			l = c + n
			A = *(*int32)(unsafe.Add(a, uint32(l+56)))
			S = *(*int32)(unsafe.Add(a, uint32(l+36)))
			T = *(*int32)(unsafe.Add(a, uint32(l)))
			L = 4
			B = *(*int32)(unsafe.Add(a, uint32(l+L)))
			*(*int32)(unsafe.Add(a, uint32(l+64))) = base.I32_rotl(A, int32(15)) ^ base.I32_rotl(A, int32(13)) ^ int32(uint32(A)>>10) + S + T + (base.I32_rotl(B, int32(25)) ^ base.I32_rotl(B, int32(14)) ^ int32(uint32(B)>>3))
			n = n + L
			continue
		}
		break
		break
	}
	p = 0
	q = E
	r = J
	s = H
	u = G
	v = F
	w = D
	y = C
	z = I
	h = p
	o = q
	d = r
	i = s
	t = u
	e = v
	j = w
	x = y
	k = z
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 256 {
			break
		}
		Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
		R = *(*int32)(unsafe.Add(a, uint32(c+h)))
		K = x + (base.I32_rotl(e, int32(26)) ^ base.I32_rotl(e, int32(21)) ^ base.I32_rotl(e, int32(7))) + ((o^j)&e ^ j) + Q + R
		p = h + 4
		q = e
		r = base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (k&i ^ d&(k^i)) + K
		s = k
		u = i
		v = K + t
		w = o
		y = j
		z = d
		h = p
		o = q
		d = r
		i = s
		t = u
		e = v
		j = w
		x = y
		k = z
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x + C
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + I
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + J
	base.MemoryFill(m, c+256, int32(0), int32(64))
	m.G0 = c + 320
	m.StepsLeft = b
	return
}
func Fn5764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var A, B, e, C, f, g, D, E, F, G, H, I, J, K, L, N int64
	var r, s, t, u, O, h, i, j, v, P, w, Q, x, R, y int64
	var c, S, k, z, T, l, b, p, n, o, q int32
	if l1 == 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A + base.I64_extend_i32_u(l2)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 31 < uint32(c+l2) {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+c+40, l1, l2)
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = S + l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q
a:
	m.StepsLeft = d
	return
c:
	k = l1 + l2
	if c == 0 {
		l = l1
		goto e
	}
	z = 32 - c
	if z == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+40+c, l1, z)
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	B = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	e = -4417276706812531889
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = 31
	g = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(B*e+C, f) * g
	D = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_rotl(D*e+E, f) * g
	F = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F*e+G, f) * g
	H = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(H*e+I, f) * g
	l = l1 - T + 32
e:
	if uint32(k) < uint32(l+32) {
		n = l
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b = l
	r = J
	s = K
	t = L
	u = N
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	h = -4417276706812531889
	i = 31
	j = -7046029288634856825
	v = base.I64_rotl(O*h+u, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b+8)))
	w = base.I64_rotl(P*h+t, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = base.I64_rotl(Q*h+s, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	R = *(*int64)(unsafe.Add(a, uint32(b+24)))
	y = base.I64_rotl(R*h+r, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	p = b + 32
	if uint32(p) <= uint32(k+-32) {
		b = p
		r = y
		s = x
		t = w
		u = v
		goto h
	}
	n = p
g:
	if uint32(k) <= uint32(n) {
		goto a
	}
	o = k - n
	if o == 0 {
		q = o
		goto b
	}
	base.MemoryCopy(m, l0+40, n, o)
	q = o
	goto b
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Y, c, o, Z, aa, B, p, q, C, D, E, r, i, F, e int32
	var G, H, I, J, K, L, N, O, s, t, u, v, w, x, P, ab int32
	var d, Q, f, j, R, ac, ad, g, ae, S, T, af, ag, ah, ai, y int32
	var k, l, aj, ak, al, am, an, ao, U, V, W, X, ap, aq, n, ar int32
	var z int32
	var as, at, au, av, h, aw int64
	_, _, _ = ah, ak, an
	A = 0
	Y = m.G0
	c = Y - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == A {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	B = l2
	p = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if q == 0 {
		goto g
	}
	if q == 46 {
		goto m
	}
	C = c + 44
	D = c + 40
	E = c + 36
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch i + -73 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	F = 2
	switch i + -81 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	switch i + -105 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	switch i + -113 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	I = (e + -1) & H
	if I != 0 {
		goto n
	}
	J = G
o:
	*(*int32)(unsafe.Add(a, uint32(D))) = J + H
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(e) < uint32(K) {
		goto p
	}
	L = e
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = L
	N = r + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32((O+-48)&255) <= 9 {
		goto r
	}
	d = 1
	Q = N
s:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = d*f + j
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if uint32(ad) < uint32(R) {
		goto f
	}
	if uint32((q+-65)&255) < 26 {
		n = R
		goto j
	}
	if uint32(d) < 2 {
		goto k
	}
	if f != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	S = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	T = g + 16
	if d == S {
		goto t
	}
	base.MemoryCopy(m, T, o+j, d)
t:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(T+d))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ah = Fn5240(m, ag, c+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = j + d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = ar
	p = n
	goto l
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return z
f:
	z = -1
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	z = 0
	goto d
m:
	U = -1
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	W = (V + U) & p
	if W != 0 {
		goto u
	}
	X = 0
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if X+p != aq {
		z = U
		goto d
	}
	goto g
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 8
	goto c
h:
	e = 4
	goto c
n:
	J = e - I
	goto o
p:
	L = K
	goto q
r:
	t = G
	v = N
	x = O
	s = t
	u = v
	w = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((w+-48)&255) {
		d = s
		Q = u
		goto s
	}
	P = u + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	t = s*10 + w&255 + -48
	v = P
	x = ab
	s = t
	u = v
	w = x
	goto w
k:
	y = d
	k = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		n = k
		goto j
	}
	l = o + k
	switch f + -2 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = av
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(h)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ak = Fn5240(m, aj, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if f != 8 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	aw = int64(uint64(h) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(aw)
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn5240(m, am, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
B:
	y = y + -1
	k = k + f
	goto x
A:
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	h = au
	goto e
z:
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	h = at
	goto e
y:
	as = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
	h = as
	goto e
u:
	X = V - W
	goto v
}
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, av, c, aw, z, O, A, e, B, P, Q, R, C, t, S, d int32
	var T, U, V, W, X, Y, Z, aa, D, E, F, G, H, I, ab, ax int32
	var f, ac, j, k, ad, ay, az, l, aA, aB, aC, ae, aD, af, aE, ag int32
	var ah, u, aF, aG, n, aH, ai, aI, J, h, g, o, aJ, aK, aL, aj int32
	var aM, ak, aN, al, am, v, aO, aP, p, aQ, q, w, r, aR, aS, aT int32
	var an, aU, ao, aV, ap, aq, x, aW, aX, s, aY, K, ar, as, at, au int32
	var aZ, a0, y, L, a1, i int32
	var a2 int64
	N = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aw == 7 {
		goto s
	}
	i = -1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = l2
	A = N
	e = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if B == 0 {
		goto d
	}
	if B == 46 {
		goto u
	}
	P = c + 12
	Q = c + 8
	R = c + 4
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch t + -73 {
	case 0, 3:
		goto e
	case 1, 2:
		goto b
	default:
	}
	S = 2
	switch t + -81 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	switch t + -105 {
	case 0, 3:
		goto e
	case 1, 2:
		goto b
	default:
	}
	switch t + -113 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	d = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = (d + -1) & U
	if V != 0 {
		goto v
	}
	W = T
w:
	*(*int32)(unsafe.Add(a, uint32(Q))) = W + U
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d) < uint32(X) {
		goto x
	}
	Y = d
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = Y
	Z = C + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32((aa+-48)&255) <= 9 {
		goto z
	}
	f = 1
	ac = Z
A:
	*(*int32)(unsafe.Add(a, uint32(P))) = ac
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = f*j + k
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if uint32(az) < uint32(ad) {
		goto g
	}
	if 26 <= uint32((B+-65)&255) {
		goto B
	}
	y = ad
	L = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = a1
	A = y
	e = L
	goto t
g:
	i = -999
	goto a
d:
	i = 0
	goto a
u:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = (as + -1) & A
	if at != 0 {
		goto C
	}
	au = 0
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	if au+A != a0 {
		goto g
	}
	goto d
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = 8
	goto c
e:
	d = 4
	goto c
v:
	W = d - V
	goto w
x:
	Y = X
	goto y
z:
	E = T
	G = Z
	I = aa
	D = E
	F = G
	H = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((H+-48)&255) {
		f = D
		ac = F
		goto A
	}
	ab = F + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	E = D*10 + H&255 + -48
	G = ab
	I = ax
	D = E
	F = G
	H = I
	goto E
B:
	if uint32(f) < 2 {
		goto i
	}
	if j != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA&4 == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aB) <= uint32(e) {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aC + e<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aD != 0 {
		n = ae
		goto k
	}
j:
	n = 0
k:
	if n == 0 {
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aH != 6 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aI == f {
		goto G
	}
l:
	i = -1000 - k
	goto a
i:
	J = f
	h = k
	g = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		y = h
		L = g
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aJ&4 == 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(aK) <= uint32(g) {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = aL + g<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if aM != 0 {
		p = aj
		goto n
	}
m:
	p = 0
n:
	if p == 0 {
		goto J
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aQ == 4 {
		goto K
	}
J:
	i = -1000 - h
	goto a
G:
	if f == 0 {
		goto L
	}
	base.MemoryCopy(m, z+k, ai+16, f)
L:
	y = k + f
	L = e + 1
	goto h
F:
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aE|e)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto j
	}
	u = af + ah
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aF != e {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aG == 0 {
		n = u
		goto k
	}
N:
	ag = u + 12
	goto M
K:
	q = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if j != 8 {
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aR&4 == 0 {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(aS) <= uint32(q) {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	an = aT + q<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aU != 0 {
		s = an
		goto p
	}
o:
	s = 0
p:
	if s == 0 {
		goto Q
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aY == 4 {
		goto R
	}
Q:
	i = -1000 - h
	goto a
I:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	al = ak + (aN|g)<<2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == -1 {
		goto m
	}
	v = ak + am
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aO != g {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aP == 0 {
		p = v
		goto n
	}
T:
	al = v + 12
	goto S
q:
	J = J + -1
	h = h + j
	g = ar
	goto H
O:
	K = z + h
	switch j + -2 {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(w)
r:
	ar = q
	goto q
R:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(z+h))) = a2<<32 | base.I64_extend_i32_u(w)
	ar = g + 2
	goto q
P:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = ao + (aV|q)<<2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto o
	}
	x = ao + aq
	aW = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aW != q {
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aX == 0 {
		s = x
		goto p
	}
X:
	ap = x + 12
	goto W
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	goto r
U:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(w)
	goto r
C:
	au = as - at
	goto D
}
func Fn5840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, c, u, v, w, x, d, y, z, A, B, C, o, D, E int32
	var F, G, H, h, e, I, J, K, L, p, q, r, N, f, O, g int32
	var n, i, P, Q, R, S, T, U, V, W, j, k, s, X, Y, Z int32
	var aa int32
	_ = G
	l = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	m.StepsLeft = b - 1
	v = Fn3462(m, u, 8470404, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5821(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8461743, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if A&1 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if B&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8501016, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	F = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	G = Fn3473(m, l1, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	e = Fn5831(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, e, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-12))) = e
	*(*int32)(unsafe.Add(a, uint32(h+-16))) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = h + -4
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(h+-8))) = p
	if p&1 == r {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn5415(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g == 0 {
		goto g
	}
	base.MemoryFill(m, f, int32(0), g)
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(i) <= uint32(g) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, e, n+16, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, f, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, e, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	j = W
d:
	k = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == k {
		goto j
	}
	s = f + k
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Y = X ^ 54
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	k = k + 1
	goto i
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if D != 0 {
		goto c
	}
k:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8500975, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	if i == 0 {
		j = g
		goto d
	}
	base.MemoryCopy(m, f, n+16, i)
	j = g
	goto d
j:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, e, f, j)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto b
}
func Fn5844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, c, A, B, C, D, E, k, d, F, G, e, H, f, g int32
	var I, q, h, J, K, L, N, O, i, P, Q, l, R, r, S, T int32
	var U, V, W, X, Y, Z, s, aa, ab, ac, ad, t, ae, af, ag, ah int32
	var ai, aj, ak, al, am, u, an, ao, ap, aq, ar, as, j, at, v, w int32
	var n, o, p, au, av, x, aw, ax, ay, az int32
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(y)
	B = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	C = Fn3462(m, A, 8515537, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	d = k + -12
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = k + -16
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+32))
	m.StepsLeft = b - 1
	g = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	h = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, h, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+-8))))
	if O&1 == 0 {
		goto c
	}
	i = k + -4
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	l = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == l {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	r = R + l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	T = S ^ 106
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(T)
	l = l + 1
	goto e
c:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if as != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, U, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+32))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ad, h, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, h, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if u == 0 {
		goto h
	}
	base.MemoryFill(m, al, int32(0), u)
h:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5416(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn5419(m, f, 2, 24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = f << 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	w = j + 16
	n = w
	o = h
	p = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>4))+uint32(_consts[172]))))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(av)
		x = 1
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw&15)+uint32(_consts[172]))))
		*(*uint8)(unsafe.Add(a, uint32(n+x))) = uint8(ax)
		n = n + 2
		o = o + x
		p = p + -1
		goto i
	}
j:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(ay)
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
	goto j
}
func Fn5937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, t, e, z, T, U, A, V, W, X, B, Y, Z int32
	var aa, h, i, o, ab, ac, ad, ae, af, ag, j, k, ah, ai, u, aj int32
	var v, ak, al, c, am, p, an, q, ao, C, r, ap, w, f, D, E int32
	var F, G, x, H, I, J, y, K, L, aq, l, g, n, ar, N, O int32
	var as, s, at, au, P, av, aw, ax int32
	_, _ = af, aw
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if e != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	if z == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+16))
	U = *(*int32)(unsafe.Add(a, _consts[173]))
	if T == U {
		goto d
	}
h:
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8408976, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = int32(uint32(W)>>14)&1 + X
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	Z = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	h = Y
	i = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == i {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5938(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t+-24))))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ae = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	af = Fn3473(m, d, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	k = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(base.B2i32(uint32(i) < uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j+-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(j+-16))) = k
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(j+-12))) = ai
	if ac == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+-32)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(j+-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(j+-32))) = u
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ak != 1 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if al&4 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c&3 == 0 {
		f = c
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 0 {
		goto k
	}
	g = c - c
l:
	m.StepsLeft = b - 1
	n = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	N = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	O = n + 16
	if g == N {
		goto m
	}
	base.MemoryCopy(m, O, c, g)
m:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(O+g))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = n
n:
	P = 262
o:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = P
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aw = Fn5241(m, av, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = h + 16
	i = i + 1
	goto i
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if at&64 != 0 {
		P = 6
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	goto n
c:
	g = l - c
	goto l
b:
	D = f + -5
	E = f + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	x = E + F
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = x
		goto p
	}
	J = G
	y = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aq != 0 {
		J = L
		y = y + K
		goto q
	}
	l = L
	goto c
k:
	p = c + 1
	if p&3 == 0 {
		f = p
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an == 0 {
		l = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		f = q
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ao == 0 {
		l = q
		goto c
	}
	C = 3
	r = c + C
	if r&C == 0 {
		f = r
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap == 0 {
		l = r
		goto c
	}
	w = c + 4
	if w&3 != 0 {
		l = w
		goto c
	}
	f = w
	goto b
}
func Fn6042(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, c, r, s, t, L, j, N, u, v, w, x, O, y, z int32
	var P, k, Q, A, B, R, S, C, D, E, F, T, e, f, d, U int32
	var g, V, W, G, X, Y, Z, H, aa, ab, ac, l, n, h, o, ad int32
	var ae, af, ag, ah, ai, I, i, aj, ak, J, p int32
	_ = ah
	q = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 == q {
		goto f
	}
	s = 1
	if r == s {
		goto g
	}
	t = 1
	m.StepsLeft = b - 1
	Fn3420(m, t, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	u = j
	v = j
	w = s
	x = j
h:
	m.StepsLeft = b - 1
	Fn3421(m, w, x, 0, u, v)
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
c:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	o = Fn4823(m, l)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, _consts[32]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 16
	ag = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	ah = Fn3405(m, ag, -1, 8399538, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ac
	n = l0 + 16
	h = ab + -32
	goto d
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = H
	n = l0 + 16
	h = aa + -32
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e + -32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto l
	}
	l = 0
	n = l0 + 16
	h = f
	goto d
f:
	y = 1
	if r == y {
		goto m
	}
	z = 1
	m.StepsLeft = b - 1
	Fn3420(m, z, z)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	C = k
	D = k
	E = y
	F = k
n:
	m.StepsLeft = b - 1
	Fn3421(m, E, D, 0, C, F)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto e
	}
	u = 18
	v = l0 + 48
	w = 9
	x = 1
	goto h
a:
	m.StepsLeft = b
	return
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Q + -6 {
	case 0:
		goto k
	default:
	case 2:
		goto e
	}
	A = 1
	B = l0 + 48
	m.StepsLeft = b - 1
	R = Fn3453(m, B, c+12, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto j
	}
	C = 32
	D = A
	E = 9
	F = B
	goto n
l:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		G = 6
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	G = 262
o:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = G
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e+-16))) = X
	if l1 == 0 {
		p = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e+-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	p = f
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aj&64 != 0 {
		J = 6
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
	J = 262
p:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	p = h
	goto c
}
func Fn6106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, A, ag, B, ah, h, e, C, ai, f, D, i, aj, E, F int32
	var o, p, G, H, ak, al, I, j, J, k, K, am, L, N, q, an int32
	var ao, ap, aq, O, ar, r, s, t, u, v, as, w, P, Q, R, S int32
	var at, x, T, au, av, aw, ax, ay, az, d, aA, aB, U, aC, aD, aE int32
	var aF, aG, g, V, aH, aI, W, aJ, aK, X, Y, y, z, Z, aa, aL int32
	var aM, ab, l, ac, n, ad, ae int32
	_, _ = ay, aE
	af = m.G0
	c = af - 32
	m.G0 = c
	A = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag == A {
		goto k
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	r = h
	s = A
	t = h
	u = h
	v = h
f:
	m.StepsLeft = b - 1
	Fn3421(m, s, v, r, u, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aA&1 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB + U
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	aE = Fn3405(m, aD, aC, 8495661, c+U)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	T = Fn4823(m, x)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if T != 0 {
		d = T
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 16
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	ay = Fn3405(m, ax, aw, 8399599, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
h:
	R = *(*int32)(unsafe.Add(a, uint32(Q+-16)))
	if R != 0 {
		d = R
		goto g
	}
	S = 0
	m.StepsLeft = b - 1
	Fn5351(m, S, 8408908, S)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == w {
		x = w
		goto e
	}
	Q = P
	goto h
k:
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 8 {
		L = C
		goto j
	}
	ai = 0
	f = *(*int32)(unsafe.Add(a, _consts[175]))
	if f == ai {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if i != f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	Q = D
	goto h
a:
	m.StepsLeft = b
	return
j:
	if L&255 != 6 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	x = N
	goto e
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aj&1 == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if E != 0 {
		goto p
	}
	K = 0
q:
	if K != 0 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	L = am
	goto j
c:
	K = k
	goto q
o:
	I = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(j == f)
	if j == f {
		k = J
		goto c
	}
	if j != 0 {
		I = j
		goto r
	}
	k = J
	goto c
p:
	F = E + 1
	o = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F + -1
	G = 0
	H = base.B2i32(p != G)
	if p == G {
		k = H
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+284))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if al != f {
		F = p
		o = o + 4
		goto s
	}
	k = H
	goto c
n:
	q = 1
	m.StepsLeft = b - 1
	an = Fn3453(m, e, c+28, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
		x = ap
		goto e
	}
	aq = 0
	O = *(*int32)(unsafe.Add(a, _consts[175]))
	if O == 0 {
		r = aq
		s = 9
		t = e
		u = 32
		v = q
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = ar + 16
	s = 5
	t = e
	u = 0
	v = q
	goto f
l:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(aG+-16)))
	if g != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	if V == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aI = *(*int32)(unsafe.Add(a, _consts[173]))
	if aH == aI {
		goto b
	}
u:
	W = 0
	m.StepsLeft = b - 1
	Fn5351(m, W, 8408976, W)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
t:
	if g == d {
		goto v
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aK&1 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if X != 0 {
		goto x
	}
	ad = 0
y:
	if ad == 0 {
		ae = 2
		goto z
	}
v:
	ae = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
d:
	ad = n
	goto y
w:
	ab = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(l == d)
	if l == d {
		n = ac
		goto d
	}
	if l != 0 {
		ab = l
		goto A
	}
	n = ac
	goto d
x:
	Y = X + 1
	y = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = Y + -1
	Z = 0
	aa = base.B2i32(z != Z)
	if z == Z {
		n = aa
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+y)))
	if aM != d {
		Y = z
		y = y + 4
		goto B
	}
	n = aa
	goto d
}
func Fn6392(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, i, j, r, s, k, t, u, v, w, x, y, g int32
	var z, A, B, C, D, E, F, G, H, I, h, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, l, X, e, Y, Z, aa, ab, n int32
	var ac, f, ad, ae, af, ag, d, ah int32
	_, _, _ = u, z, J
	o = m.G0
	c = o - 48
	m.G0 = c
	m.StepsLeft = b - 1
	p = Fn6354(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i | 65536
	if i&256 == 0 {
		goto g
	}
	j = l0 + 32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if r != 10 {
		k = j
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	k = s + 8
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	u = Fn3496(m, t, l0+48, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if w != 3 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	m.StepsLeft = b - 1
	z = Fn349(m, x, y, g, 8459877, 11, c+32, g, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if B == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if D&16 != 0 {
		goto e
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i & -65537
	goto d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l&9 == 0 {
		goto j
	}
	if l&8 == 0 {
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X != 6 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		d = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
j:
	m.StepsLeft = b - 1
	Fn6360(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	E = Fn5140(m, c+32)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	m.StepsLeft = b - 1
	J = Fn349(m, H, I, h, 8459861, 11, c, h, h, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	if L == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if O&16 != 0 {
		goto e
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	S = Fn3474(m, l0+88, R, 2, c, Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if S != -1 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if V&16 == 0 {
		goto d
	}
	goto e
k:
	n = l0 + 32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ac != 6 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		d = f
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	d = f
	goto b
l:
	m.StepsLeft = b - 1
	aa = Fn5123(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	goto b
n:
	m.StepsLeft = b - 1
	af = Fn5123(m, n)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
	goto b
}
func Fn6617(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, d, ac, ad, ae, aG, j, k, af, e, aH, H, l, aI, ag, ah int32
	var I, J, ai, aj, aJ, aK, ak, n, al, o, am, aL, p, K, aM, aN int32
	var L, an, aO, ao, ap, aP, aQ, q, r, s, t, u, aR, aS, v, N int32
	var aq, aT, ar, aU, as, at, au, aV, c, av, aw, ax, w, x, aW, y int32
	var O, aX, aY, z, P, aZ, a0, A, Q, f, R, a1, ay, B, S, a2 int32
	var a3, C, T, a4, a5, D, az, E, aA, aB, a6, a7, a8, a9, ba, bb int32
	var bc, g, h, U, bd, aC, F, V, be, bf, G, W, bg, bh, i, X int32
	var Y, aD, bi, bj, Z, aa, aE, bk, bl, ab, bm, bn, bo, bp, bq int32
	_, _, _ = bb, bm, bp
	aF = m.G0
	d = aF - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = -3
	if uint32(ad) < uint32(ac+ad) {
		goto u
	}
	ae = 1
	m.StepsLeft = b - 1
	Fn3420(m, ae, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = 0
	q = ae
	r = j
	s = j
	t = j
	u = j
c:
	m.StepsLeft = b - 1
	Fn3421(m, q, r, u, t, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bp = Fn6585(m, bo+-64, p, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	w = ax + -16
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 == 0 {
		goto v
	}
	y = 0
	O = 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == y {
		A = x
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+O))))
	if aY == 0 {
		goto x
	}
	A = y
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(f) < uint32(Q) {
		goto z
	}
	R = f
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = a1 & 4
	if ay == 0 {
		goto B
	}
	B = f
	S = f<<4 | 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == B {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+S))))
	if a3 != 0 {
		D = B
		goto k
	}
	B = B + 1
	S = S + 16
	goto C
l:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = at
	av = 4
	aw = aV
	ax = au
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = as + -64
	au = as
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = N + -64
	if v == 0 {
		at = aq
		au = N
		goto l
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aT&64 != 0 {
		goto E
	}
	ar = 262
F:
	c = aq
	av = ar
	aw = v
	ax = N
	goto j
G:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = aS
	goto m
u:
	k = l0 + 48
	af = 0
	e = *(*int32)(unsafe.Add(a, _consts[177]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aH != 8 {
		L = e
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		p = H
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if l == e {
		p = H
		goto o
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aI&1 == 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if ag != 0 {
		goto I
	}
	am = 0
J:
	if am == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	p = aL
o:
	if ac == 1 {
		goto i
	}
	K = l0 + 64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aM + -1 {
	case 0:
		goto i
	default:
	case 3:
		goto D
	case 5:
		goto L
	}
	ap = 2
	m.StepsLeft = b - 1
	aP = Fn3455(m, K, d+12, d+8, ap)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto G
	}
	q = 9
	r = ap
	s = K
	t = 29
	u = af
	goto c
a:
	m.StepsLeft = b
	return
L:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	v = ao
	goto m
n:
	an = 1
	if L != 0 {
		goto M
	}
	q = 9
	r = an
	s = k
	t = 18
	u = af
	goto c
K:
	aN = *(*int32)(unsafe.Add(a, _consts[177]))
	L = aN
	goto n
b:
	am = o
	goto J
H:
	ak = l
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(n == e)
	if n == e {
		o = al
		goto b
	}
	if n != 0 {
		ak = n
		goto N
	}
	o = al
	goto b
I:
	ah = ag + 1
	I = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ah + -1
	ai = 0
	aj = base.B2i32(J != ai)
	if J == ai {
		o = aj
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+284))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+I)))
	if aK != e {
		ah = J
		I = I + 4
		goto O
	}
	o = aj
	goto b
M:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = 3
	r = an
	s = k
	t = 0
	u = aO + 16
	goto c
E:
	ar = 6
	goto F
v:
	z = 0
	P = 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == z {
		A = x
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+P))))
	if a0 == 0 {
		goto Q
	}
	A = z
	goto e
x:
	y = y + 1
	O = O + 16
	goto w
Q:
	z = z + 1
	P = P + 24
	goto P
R:
	m.StepsLeft = b - 1
	bm = Fn6585(m, c, p, d+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
g:
	if E == 0 {
		goto R
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if aA != a6 {
		goto p
	}
	if uint32(aA) < 4 {
		goto S
	}
	m.StepsLeft = b - 1
	a7 = Fn5164(m, d+16, aB+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto p
	}
S:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	bb = Fn3385(m, ba, 8439123, a9)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
z:
	R = Q
	goto A
f:
	E = 0
	goto g
k:
	if uint32(Q) <= uint32(D) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ay == 0 {
		goto T
	}
	E = az + D<<4
	goto g
B:
	C = f
	T = f*24 + 8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == C {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+T))))
	if a5 != 0 {
		D = C
		goto k
	}
	C = C + 1
	T = T + 24
	goto U
T:
	E = az + D*24
	goto g
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(h) < uint32(g) {
		goto V
	}
	U = h
W:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = bd & 4
	if aC == 0 {
		goto X
	}
	F = h
	V = h<<4 | 8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == F {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+V))))
	if bf != 0 {
		i = F
		goto q
	}
	F = F + 1
	V = V + 16
	goto Y
r:
	goto y
V:
	U = g
	goto W
h:
	goto r
q:
	if uint32(g) <= uint32(i) {
		goto h
	}
	if aC == 0 {
		goto Z
	}
	X = i
	Y = i<<4 + 24
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g+-1 == X {
		goto s
	}
	aD = X + 1
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+Y))))
	if bj == 0 {
		X = aD
		Y = Y + 16
		goto aa
	}
	ab = aD
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	goto r
X:
	G = h
	W = h*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == G {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+W))))
	if bh != 0 {
		i = G
		goto q
	}
	G = G + 1
	W = W + 24
	goto ab
s:
	ab = g
	goto t
Z:
	Z = i
	aa = i*24 + 32
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g+-1 == Z {
		goto s
	}
	aE = Z + 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+aa))))
	if bl == 0 {
		Z = aE
		aa = aa + 24
		goto ac
	}
	ab = aE
	goto t
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, B, e, C, D, E, F, G, q, H, I, c, f, k, l, r int32
	var s, j, J, t, K, L, N, u, O, P, i, v, w, Q, R, S int32
	var x, n, g, h, T, y, U, z, V, A, d, o int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		o = -1
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B | 2
	if l1 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 32 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = H + I*q
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(int32(uint32(p+-1)>>1)) <= uint32(f) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 1
	s = f << (uint(r) % 32)
	j = s | r
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == J {
		i = j
		v = k
		w = l
		goto h
	}
	t = s + 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l+k*t, l+k*j, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 < L {
		goto i
	}
	u = j
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = u
	v = O
	w = P
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, w+v*i, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if -1 < R {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = x + n*i
	h = x + n*f
	if n != 32 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	f = i
	goto d
a:
	m.StepsLeft = b
	return o
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
g:
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ab
	goto c
b:
	m.StepsLeft = b
	return 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = T & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	if U == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y | 1
l:
	z = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = V + A*f
	if d == c {
		o = z
		goto a
	}
	if A != 32 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	m.StepsLeft = b
	return 0
i:
	u = t
	goto j
k:
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ah
	f = i
	goto d
m:
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = an
	o = z
	goto a
}
func Fn7100(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var b, h, a, i, c, j, k, e, l, g, n, o float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if 1071644671 < uint32(d) {
		goto d
	}
	if uint32(d+-1048576) < 1044381696 {
		o = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l0)
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return o
d:
	h = float64(1)
	a = base.F64_mul(base.F64_sub(h, base.F64_abs(l0)), float64(0.5))
	i = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), h))
	c = base.F64_sqrt(a)
	if uint32(d) < 1072640819 {
		goto e
	}
	j = base.F64_add(base.F64_mul(c, i), c)
	g = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(j, j), float64(-6.123233995736766e-17)))
f:
	if f < 0 {
		goto g
	}
	n = g
h:
	o = n
	goto a
e:
	k = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	l = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	g = base.F64_add(base.F64_sub(base.F64_sub(k, base.F64_add(e, e)), base.F64_sub(base.F64_mul(base.F64_add(c, c), i), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(l, l)))), k)
	goto f
g:
	n = base.F64_neg(g)
	goto h
}
func Fn7124(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var T, v, w, U, h int32
	_, _ = T, U
	d = base.I64_reinterpret_f64(l0)
	if !(854320534781951 < uint64(d+-4606619468846596096)) {
		b = base.F64_add(l0, float64(-1))
		l = base.F64_mul(b, float64(1.34217728e+08))
		e = base.F64_sub(base.F64_add(b, l), l)
		T = 0
		n = *(*float64)(unsafe.Add(a, _consts[190]))
		o = base.F64_mul(base.F64_mul(e, e), n)
		p = base.F64_add(b, o)
		f = base.F64_mul(b, b)
		g = base.F64_mul(b, f)
		x = *(*float64)(unsafe.Add(a, _consts[191]))
		y = *(*float64)(unsafe.Add(a, _consts[192]))
		z = *(*float64)(unsafe.Add(a, _consts[193]))
		A = *(*float64)(unsafe.Add(a, _consts[194]))
		B = *(*float64)(unsafe.Add(a, _consts[195]))
		C = *(*float64)(unsafe.Add(a, _consts[196]))
		D = *(*float64)(unsafe.Add(a, _consts[197]))
		E = *(*float64)(unsafe.Add(a, _consts[198]))
		F = *(*float64)(unsafe.Add(a, _consts[199]))
		G = *(*float64)(unsafe.Add(a, _consts[200]))
		return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(v+-32752) {
		i = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return u
a:
	j = i + -4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	U = 0
	H = *(*float64)(unsafe.Add(a, _consts[179]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[184]))
	O = *(*float64)(unsafe.Add(a, _consts[185]))
	P = *(*float64)(unsafe.Add(a, _consts[186]))
	Q = *(*float64)(unsafe.Add(a, _consts[187]))
	R = *(*float64)(unsafe.Add(a, _consts[188]))
	S = *(*float64)(unsafe.Add(a, _consts[189]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
	goto b
c:
	if d == 9218868437227405312 {
		u = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	w = 32752
	if v&w != w {
		goto e
	}
d:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
e:
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
