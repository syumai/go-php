package p88

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p82"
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
	n = Fn3194(m, l)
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
	Fn4477(m, 8741369, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8986334
	goto e
h:
	C = 8986334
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
	y = Fn3194(m, h)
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
	B = 8986334
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8848438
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
	F = 8576197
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
	v = Fn3194(m, u)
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
	Fn4477(m, 8698337, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8986334
	goto i
l:
	O = 8986334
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
	J = Fn3194(m, q)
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
	N = 8986334
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8848438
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
	R = 8576197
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
	n = Fn3194(m, l)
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
	Fn4477(m, 8741369, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8986334
	goto e
h:
	C = 8986334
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
	y = Fn3194(m, h)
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
	B = 8986334
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8848438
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
	F = 8576197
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
	v = Fn3194(m, u)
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
	Fn4477(m, 8698337, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8986334
	goto i
l:
	O = 8986334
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
	J = Fn3194(m, q)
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
	N = 8986334
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8848438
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
	R = 8576197
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, f, i, j, d, e, k, l, n, o, p, g int32
	m.StepsLeft = b - 1
	c = Fn4934(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	f = c + 16
	if l1 != 0 {
		goto c
	}
d:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(i)
	j = m.G0
	d = j - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn17681(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(e))) = 657129996289
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	k = Fn4542(m, 13434588, c, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	m.G0 = d + 16
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, f, l0, l1)
	goto d
}
func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3210(m, p, h, q, c+16, d, d, d, d)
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
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	y = Fn528(m, l, l, 8518751, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
d:
	m.StepsLeft = b - 1
	Fn4652(m, c+16)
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
func Fn138(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn4469(m, 8192, 8898008, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == 0 {
		e = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn529(m, 8675977, c)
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
func Fn157(m *base.Module, l0 int32, l1 int32) {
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
	Fn4936(m, c)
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
	Fn4936(m, e)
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
	Fn157(m, d+8, l1)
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
	Fn17682(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn189(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn4439(m, l0, l1)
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
func Fn215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn212(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if v == 0 {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn206(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if B == 0 {
		goto c
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	f = i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn220(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn4510(m)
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
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = Fn4542(m, x, z, c)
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
	Fn671(m)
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
	t = Fn4504(m, g+h, r, 8848438, 2, i+h, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto e
}
func Fn288(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, k, l, f, n, o, g, p, q, r int32
	var d int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i != 2 {
		m.G0 = b + 32
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	m.StepsLeft = c - 1
	e = Fn4367(m, 13340408)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	l = k | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int32)(unsafe.Add(a, _consts[4])) = l0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn272(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = n
	goto c
}
func Fn334(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, e, f, d, k, l, n, o, p, q, r, s, g int32
	var t, u, v, w, x int32
	_, _, _, _ = n, r, u, w
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if i != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = j
d:
	d = f + 16
	k = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if k == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	q = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, p)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	g = *(*int32)(unsafe.Add(b, _consts[6]))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if t == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	w = m.T0[g].(func(*base.Module, int32, int32) int32)(m, 8639810, 8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto f
	}
	f = e
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	l = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 8831158, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	u = m.T0[g].(func(*base.Module, int32, int32) int32)(m, 8831299, 15)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn434(m *base.Module, l0 int32, l1 int32) {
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
	Fn4475(m, f, 8417991, f)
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
	Fn671(m)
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
	c = Fn3197(m)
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
	Fn4475(m, 0, 8399173, d)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn444(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, c, d, h, e, i, r, f, j, s, k, t, l int32
	var u, v, w, g, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = p
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(d == 0)
	if d == 0 {
		g = h
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if e == 0 {
		goto b
	}
	if e == 10 {
		goto d
	}
	f = c
	j = e
e:
	if j != 7 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if s == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if t&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn444(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if v == 0 {
		g = h
		goto a
	}
b:
	c = c + (o<<1&8 ^ 24)
	d = d - 1
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x & -33
	m.StepsLeft = b
	return g
a:
	goto h
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	f = i + 8
	j = r
	goto e
f:
	l = 0
	m.StepsLeft = b - 1
	Fn680(m, 2, 8407271, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = l
		goto a
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn474(m *base.Module, l0 int32, l1 int32) {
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
	r = 13434672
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
	v = 13434672
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = w - 1
	x = 13434688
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
	B = 13434688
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
	Fn671(m)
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
	n = 13434648
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4652(m, c)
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
func Fn484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, l, c, n, o, p, e, q, f, r, g, s int32
	var t, u int32
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn3226(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn4538(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	c = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8399173, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
	goto a
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, f, g, h, i, j, b, k int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn577(m, 20)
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
				b = 13433712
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
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn5017(m, l0, e, 0)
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
	Fn607(m, l0, l1, 0, l2)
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
	z = Fn5017(m, l0, i, 0)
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
	Fn620(m, l0, l1, l2)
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
func Fn636(m *base.Module, l0 int32, l1 int32) {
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
	Fn635(m, k)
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
	Fn635(m, 32)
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
	Fn4936(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn649(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c = Fn4969(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c, l0&255)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q | 67108864
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != 0 {
		goto b
	}
c:
	i = d + 60
	m.StepsLeft = b - 1
	Fn4749(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d + 4
	f = 0
	u = 13433788
	base.MemoryCopy(m, e, u, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(f)
	*(*int64)(unsafe.Add(a, _consts[23])) = -1
	*(*int64)(unsafe.Add(a, _consts[24])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[25])) = 64
	*(*uint16)(unsafe.Add(a, _consts[26])) = uint16(f)
	k = 0
	*(*int64)(unsafe.Add(a, _consts[27])) = k
	*(*int64)(unsafe.Add(a, _consts[28])) = k
	*(*int32)(unsafe.Add(a, _consts[29])) = -1
	v = 13433792
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	if w != 0 {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, _consts[31])) = j
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn4807(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	m.StepsLeft = b - 1
	Fn4780(m, base.B2i32(l0 == 2))
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1
	m.StepsLeft = b - 1
	Fn165(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4748(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4750(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[20])) = n
		m.G0 = d + 128
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn691(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4635(m, c)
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
	Fn4670(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn693(m, 8624165, l1)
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
	Fn4374(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn699(m *base.Module, l0 int32, l1 int32) float64 {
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
	f = Fn4726(m, j, d+12, d)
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
	n = Fn693(m, 8456512, l1)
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
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	f = Fn4984(m, l4&-8+24)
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
	C = Fn4549(m, n, l1, l2, c+8)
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
	A = Fn4558(m, n, z, c+8)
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
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	B = 8545443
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
		h = 9054016
		goto a
	}
	O = 8545412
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
		h = 9054052
		goto a
	}
	aa = 8408772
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
		h = 9054088
		goto a
	}
	am = 0
	an = 8629526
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
	h = 9054124
a:
	if l4 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aG = Fn4960(m)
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
	aL = int64(*(*int32)(unsafe.Add(b, _consts[33])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	az = Fn3123(m, h, c, l4, 8897268)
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
	Fn4936(m, c)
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
	aE = Fn4934(m, 32)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l != 9054944 {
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
	d = Fn3027(m, p)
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
	u = Fn3135(m, d, i+16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = Fn3124(m, w, 3)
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
	D = Fn3144(m, C, g, 0)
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
	G = Fn3135(m, f, l1, l2)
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
	Fn3062(m, 0, k, 8, 2, 1, 17, 8893986, 0)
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
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, o, p, q, r, c, g, h, i, s, j, t, d, u int32
	var v, e, w, x, y, z int32
	var k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = 20
	*(*int32)(unsafe.Add(a, uint32(l+n*f))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(o+p*f)+4)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	r = Fn17670(m, l3)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = r + c
	h = g + 1
	m.StepsLeft = b - 1
	i = Fn4985(m, q, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
	m.StepsLeft = b - 1
	j = Fn17670(m, l3)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		base.MemoryCopy(m, c+i, l3, j)
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = base.I64_extend_i32_u(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(d)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 20
	*(*int32)(unsafe.Add(a, uint32(u+v*e)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(w+x*e)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(y+z*e)+16)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k + 1
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
}
func Fn951(m *base.Module, l0 int32) {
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
	Fn4936(m, l0)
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
	Fn4936(m, c)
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
	Fn4936(m, d)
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
	Fn4936(m, e)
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
	Fn4936(m, f)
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
	Fn4936(m, g)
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
	Fn4936(m, h)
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
	Fn4936(m, i)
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
	Fn4936(m, j)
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
	Fn938(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = 9438864
	i = 8756842
	m.StepsLeft = a - 1
	j = Fn17670(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn17670(m, l0)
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
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[34]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[34]))))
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
	r = 8442797
	m.StepsLeft = a - 1
	s = Fn17670(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn17670(m, l0)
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
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[34]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[34]))))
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
	c = 9418784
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
	d = 9438880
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
	z = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn17670(m, h)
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
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[34]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[34]))))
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
func Fn1091(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1089(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4369(m, c, l0)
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
	v = Fn980(m, i)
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
	x = Fn980(m, j)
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
	z = Fn980(m, k)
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
	B = Fn983(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = B
	goto i
}
func Fn1180(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[35]))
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
	l = Fn711(m, i, g, 8596211, b)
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
	Fn1181(m, o, p, q, r, s)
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
func Fn1194(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if s == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	u = Fn711(m, r, h, 8802259, c)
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
	Fn975(m, d, 0)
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
	Fn1138(m, x)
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
	D = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn4475(m, D, 8534199, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1249(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, ad, e, f, x, y, z, g, A, B, h, i, C, D, E, j int32
	var F, G, k, l, H, I, J, n, K, L, o, p, N, O, P, q int32
	var Q, R, S, r, s, T, U, V, t, W, X, c, u, v, Y, Z int32
	var aa, w, ab, ac int32
	var ae int64
	d = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch ad - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 8:
		goto g
	case 13:
		goto h
	case 15:
		goto i
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 1
i:
	u = l0 + 16
	v = 8647233
	Y = 18
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Z == aa {
		goto k
	}
	ac = Z - aa
l:
	m.StepsLeft = a
	return base.B2i32(ac == 0)
h:
	S = 16
	r = l0 + S
	s = 8647265
	T = S
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if U == V {
		goto n
	}
	X = U - V
o:
	c = base.B2i32(X == 0)
	goto a
g:
	o = l0 + 16
	p = 8498082
	N = 11
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O == P {
		goto q
	}
	R = O - P
r:
	if R == 0 {
		goto b
	}
	c = d
	goto a
f:
	ae = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	if ae == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
c:
	k = l0 + 16
	l = 8710053
	H = 3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I == J {
		goto t
	}
	L = I - J
u:
	if L == 0 {
		goto b
	}
	c = d
	goto a
e:
	h = l0 + 16
	i = 8436623
	C = 7
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == E {
		goto w
	}
	G = D - E
x:
	if G == 0 {
		goto b
	}
	c = d
	goto a
d:
	e = l0 + 16
	f = 8429279
	x = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == z {
		goto z
	}
	B = y - z
A:
	if B != 0 {
		c = d
		goto a
	}
	goto b
z:
	g = 1
	A = x - g
	if A != 0 {
		e = e + g
		f = f + g
		x = A
		goto y
	}
	B = 0
	goto A
w:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto v
	}
	G = 0
	goto x
t:
	n = 1
	K = H - n
	if K != 0 {
		k = k + n
		l = l + n
		H = K
		goto s
	}
	L = 0
	goto u
q:
	q = 1
	Q = N - q
	if Q != 0 {
		o = o + q
		p = p + q
		N = Q
		goto p
	}
	R = 0
	goto r
n:
	t = 1
	W = T - t
	if W != 0 {
		r = r + t
		s = s + t
		T = W
		goto m
	}
	X = 0
	goto o
k:
	w = 1
	ab = Y - w
	if ab != 0 {
		u = u + w
		v = v + w
		Y = ab
		goto j
	}
	ac = 0
	goto l
}
func Fn1261(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn1365(m, r, c+4)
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
	Fn673(m, t, v, 0, s, u)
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
	Fn672(m, k, j)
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
	p = Fn690(m, g, 1)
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
func Fn1275(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn17654(m, n, c+12, l)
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
func Fn1307(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, e, o, p, d, q, r, s, t, c, f int32
	var u, g, v int32
	_, _, _ = j, n, q
	h = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if h&16 != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn1308(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	j = 13341792
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = k ^ 1048576
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	if l == 0 {
		goto c
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 13341760
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	if e <= 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	d = o + p*(e-1)
j:
	if d == 0 {
		goto c
	}
	q = 13341760
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = r - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	m.StepsLeft = b - 1
	Fn1309(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn420(m, 13341760)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
i:
	d = 0
	goto j
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	goto g
k:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1313(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4936(m, n)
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
	r = Fn1314(m, c, l1)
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
func Fn1449(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, d, i, j, g, k, l, n, o, p, q, e, r, s int32
	var t, u, v int32
	_ = n
	h = m.G0
	c = h - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[45]))
	if f != 0 {
		goto c
	}
	d = 8553154
d:
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn4993(m, 8962025)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
f:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	if r == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a - 1
	Fn4469(m, 2, 8514042, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4936(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	d = f + 16
	goto d
e:
	m.StepsLeft = a - 1
	i = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4984(m, i+j+128)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[46]))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a - 1
	n = Fn17640(m, g, 8949503, c+32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = g
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	s = *(*int32)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	Fn17629(m, s, 8513864, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1469(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn701(m, d, c+12, i)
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
	Fn673(m, l, j, 0, n, k)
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
	Fn672(m, g, g)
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
	y = Fn4676(m, e)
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
func Fn1470(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn701(m, d, c+12, i)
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
	Fn673(m, l, j, 0, n, k)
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
	Fn672(m, g, g)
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
	y = Fn4676(m, e)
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
func Fn1509(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn698(m, l1, d+12, 1)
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
	c = Fn4984(m, e&8+24)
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
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[49]))))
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
	Fn678(m, 1, 0, l1)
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
func Fn1531(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn4388(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	m.StepsLeft = b - 1
	r = Fn4538(m, e)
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
	v = Fn4510(m)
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
	y = Fn4548(m, x, 8491124, 8, c)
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
	G = Fn507(m, h, 8738514, h)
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
	Fn671(m)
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
	n = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto c
}
func Fn1563(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn690(m, f, o)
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
	Fn673(m, r, s, 0, t, q)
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
	c = Fn4987(m, h, 2, 24)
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
	Fn672(m, n, n)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	j = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(H)
	d = d + 2
	e = e + j
	i = i - j
	goto f
h:
	w = 6
	goto i
}
func Fn1590(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn703(m, b, 1)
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
	Fn678(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4652(m, l)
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
	j = Fn4736(m, g)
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
func Fn1592(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn703(m, b, 1)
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
	Fn678(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4652(m, l)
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
	j = Fn4735(m, g, 0)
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
func Fn1628(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, d, t, h, i, u, v, j, k, l, n int32
	var w, x, e, o, y, z, p, A int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	u = Fn697(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
f:
	n = 0
	m.StepsLeft = a - 1
	Fn673(m, l, j, n, n, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	if 256 <= uint32(e) {
		goto h
	}
	p = e
i:
	A = *(*int32)(unsafe.Add(b, uint32(p&255<<2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn672(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = 0
		l = f
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	e = h
	goto b
h:
	o = 0
	m.StepsLeft = a - 1
	Fn17415(m, o, 8192, 8859888, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	p = z
	goto i
}
func Fn1696(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, n, p, 0, o, l)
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
	Fn672(m, i, i)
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
	R = Fn507(m, u, 8453856, u)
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
	Fn718(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	N = Fn799(m, L, e, 8665550, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn1685(m, e-16, P)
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
func Fn1758(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4709(m, e, d)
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
	y = Fn4708(m, b+16, b)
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
func Fn1766(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn4709(m, e, d)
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
	x = Fn4708(m, b+16, b)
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
func Fn2024(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn673(m, o, p, r, s, q)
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
	Fn672(m, u, u)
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
	Q = *(*int32)(unsafe.Add(a, _consts[52]))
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
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, d, w, i, x int32
	e = 13435352
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = j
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
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (x - i) >> 4
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = s + 16
	goto b
e:
	m.StepsLeft = b - 1
	Fn4648(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[54]))
		c = o
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if h == t {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 8
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = w + 16
	goto d
h:
	m.StepsLeft = b - 1
	Fn4648(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	d = v
	goto i
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, o, c, e, g, p, q, h, r, s, t, f int32
	var u, v, i, w int32
	var x int64
	j = 13435352
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = k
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
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if h == r {
		goto d
	}
	f = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = v + 16
b:
	c = c + (l<<1&8 ^ 24)
	e = e - 1
	goto c
a:
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - i) >> 4
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4648(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[54]))
		f = t
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn2080(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, x, h, y, c, z, A, i, j, B, k, d, C, D, l, n int32
	var E, o, p, q, r, s, t, F, e, u, G, v, H, I, w, f int32
	g = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn690(m, c, i)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		o = c
		p = i
		goto f
	}
	k = j
g:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	l = 2
	m.StepsLeft = a - 1
	n = Fn690(m, d, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	o = d
	p = l
f:
	q = 4
	r = o
	s = p
	t = 9
i:
	m.StepsLeft = a - 1
	Fn673(m, t, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	u = Fn2076(m, e, 9622240)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		f = 2
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if v == 0 {
		f = 3
		goto c
	}
	m.StepsLeft = a - 1
	H = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	w = 2
k:
	f = w
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
d:
	h = 2
	m.StepsLeft = a - 1
	Fn672(m, h, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		q = 0
		r = g
		s = g
		t = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	k = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	e = D
	goto b
j:
	w = 3
	goto k
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ap = Fn2242(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn2239(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn2242(m, c, l1+1, l2)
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
	Fn2239(m, c, 2)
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
	Fn2239(m, c, N)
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
	Fn2239(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn2239(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn2239(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn2239(m, c, 5)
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
	Fn2239(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn2239(m, c, s&255)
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
	aE = Fn2242(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn2239(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn2242(m, c, d+2, l2)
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
	Fn2239(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn2239(m, c, 1)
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
	Fn2239(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn2239(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn2239(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn2239(m, c, 5)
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
	Fn2239(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn2239(m, c, x&255)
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
	aT = Fn2242(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn2239(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn2242(m, c, e+2, l2)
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
	Fn2239(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn2239(m, c, 1)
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
	Fn2239(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn2239(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn2239(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn2239(m, c, 5)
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
	Fn2239(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn2239(m, c, C&255)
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
	a8 = Fn2242(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn2239(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2242(m, c, f+2, l2)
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
	Fn2239(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn2239(m, c, 1)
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
	Fn2239(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn2239(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn2239(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn2239(m, c, 5)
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
	Fn2239(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn2239(m, c, H&255)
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
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2253(m, l0, b)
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
	k = Fn2260(m, l0, e, l2)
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
	Fn2253(m, l0, l2)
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
	d = Fn2257(m, l0, b, l2)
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
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if q == e {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	if s == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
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
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, 9631088, k)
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
	F = Fn2208(m, l0, d+8)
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
	B = Fn2216(m, l0)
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
	n = Fn2231(m, l0)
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
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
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
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9631088, l)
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
	E = Fn2208(m, l0+56, g+8)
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
	n = Fn2231(m, l0)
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
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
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
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9631088, l)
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
	E = Fn2208(m, l0 - -64, g+8)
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
	n = Fn2231(m, l0)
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
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, G, c, x, d, l, Y, H, n, y, o, Z, I, p, z int32
	var q, aa, A, r, B, s, ab, J, K, e, f, j, ac, t, C, ad int32
	var L, N, O, P, D, Q, E, g, h, u, R, ae, S, T, v, i int32
	var k, af, U, ag, ah, V, W, F int32
	m.StepsLeft = a - 1
	w = Fn2283(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	G = 1
	c = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if c == 0 {
		F = G
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if x == 0 {
		F = G
		goto d
	}
	d = x - c
	l = 0
	if base.B2i32(c&3 == l)|base.B2i32(d == l) == l {
		goto h
	}
	e = c
	f = d
	j = base.B2i32(d != l)
b:
	if j == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(58 == ac)|base.B2i32(uint32(f) < 4) == 0 {
		goto i
	}
	Q = e
	E = f
j:
	if E == 0 {
		goto e
	}
	g = Q
	h = E
a:
	u = g
	R = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if 58 == ae {
		goto l
	}
	S = 1
	T = R - S
	if T != 0 {
		u = u + S
		R = T
		goto k
	}
e:
	v = 0
m:
	if v == 0 {
		goto f
	}
	i = x + (v ^ -1)
	if i <= 0 {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn4984(m, i&2147483640+24)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	U = k + 16
	if i != 0 {
		goto n
	}
o:
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(i+U))) = uint8(ag)
	V = k
	W = 262
p:
	*(*int32)(unsafe.Add(b, uint32(l2))) = V
	F = W
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = F
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return -1
f:
	ah = *(*int32)(unsafe.Add(b, _consts[61]))
	V = ah
	W = 6
	goto p
h:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Y == 58 {
		goto q
	}
	H = 1
	n = d - H
	y = 0
	o = c + H
	if base.B2i32(o&3 == y)|base.B2i32(n == y) != 0 {
		e = o
		f = n
		j = base.B2i32(n != y)
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Z == 58 {
		g = o
		h = n
		goto a
	}
	I = 2
	p = d - I
	z = 0
	q = c + I
	if base.B2i32(q&3 == z)|base.B2i32(p == z) != 0 {
		e = q
		f = p
		j = base.B2i32(p != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aa == 58 {
		g = q
		h = p
		goto a
	}
	A = 3
	r = d - A
	B = 0
	s = c + A
	if base.B2i32(s&A == B)|base.B2i32(r == B) != 0 {
		e = s
		f = r
		j = base.B2i32(r != B)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ab == 58 {
		g = s
		h = r
		goto a
	}
	J = 4
	K = d - J
	e = c + J
	f = K
	j = base.B2i32(K != 0)
	goto b
q:
	g = c
	h = d
	goto a
i:
	t = e
	C = f
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = *(*int32)(unsafe.Add(b, uint32(t)))
	L = ad ^ 976894522
	N = -2139062144
	if (16843008-L|L)&N != N {
		g = t
		h = C
		goto a
	}
	O = 4
	P = t + O
	D = C - O
	if 3 < uint32(D) {
		t = P
		C = D
		goto r
	}
	Q = P
	E = D
	goto j
l:
	v = u
	goto m
n:
	base.MemoryCopy(m, U, v+1, i)
	goto o
}
func Fn2406(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var l, c, b, d, s, a, g, h, t, n, o, p, i, q, j, k int32
	var u, r int32
	l = 0
	if l0 != 59335 {
		goto c
	}
	r = 7457
d:
	m.StepsLeft = e
	return r
c:
	c = 207
	b = l
	d = l
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto e
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[62])))
	if uint32(g) < uint32(l0) {
		goto f
	}
	if uint32(l0) < uint32(g) {
		goto g
	}
	n = a
	o = g
h:
	j = o
	k = n
b:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[63])))
	r = u + l0 - j
	goto d
g:
	p = 0
	i = a - 1
	if i == p {
		c = p
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[62])))
	if uint32(l0) < uint32(q) {
		c = i
		b = a
		goto a
	}
	j = q
	k = i
	goto b
e:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[62])))
	n = b
	o = s
	goto h
f:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[62])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto b
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn2365(m, h, e, k)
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
	s = Fn2572(m, c, h, l2+1)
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
func Fn2627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = 10549152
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
	s = 10548896
	n = 10
	goto f
d:
	j = i
	l = 8
	p = 10557968
	goto e
h:
	b = 1
	a = 0
	goto a
}
func Fn2720(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn4551(m, i, 8607396, 3, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4556(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10621884
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn4556(m, A, c)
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
	Fn671(m)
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
	Fn2716(m, g)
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
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	j = Fn690(m, c, i)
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
	Fn673(m, k, n, 0, o, l)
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
	Fn795(m, z, p, l2, l3, d)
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
	Fn672(m, h, h)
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
func Fn2835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, g, z, h, d, k, l, n, o, i, j, p int32
	var q, r, s, A, B, C, D, t, e, f, E, u, F int32
	v = m.G0
	c = v - 272
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	y = m.G0
	g = y - 400
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn17543(m, g+10)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		i = -1
		goto a
	}
	h = 65
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+(g+75)))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+d))) = uint8(k)
	if k == 0 {
		n = d
		goto f
	}
	l = d + 1
	if h != l {
		d = l
		goto e
	}
	n = h
f:
	if n != h {
		i = 0
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+81-1))) = uint8(o)
	i = o
a:
	m.G0 = g + 400
	if i != 0 {
		goto g
	}
	t = c + 16
	m.StepsLeft = b - 1
	e = Fn17670(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4984(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(F)
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	if p == 0 {
		goto j
	}
	r = p
k:
	if uint32(j) <= 76 {
		goto l
	}
	s = 0
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[66]))))
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	C = Fn17571(m, A+12189400, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8512292, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	q = 30233424
	*(*int32)(unsafe.Add(a, _consts[65])) = q
	r = q
	goto k
l:
	s = j
	goto m
h:
	base.MemoryCopy(m, u, t, e)
	goto i
}
func Fn2843(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, t, c, u, v, o, p, w, f, g, x, q, h, i int32
	var j, k, y, z, r, l, A, B, s int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == d {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn690(m, c, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	h = 9
	i = o
	j = c
	k = 4
c:
	m.StepsLeft = a - 1
	Fn673(m, h, i, 0, k, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto g
	}
	r = 0
h:
	m.StepsLeft = a - 1
	l = Fn2844(m, f+16, z, r, g, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
d:
	n = 1
	m.StepsLeft = a - 1
	Fn672(m, n, -1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = n
		i = d
		j = d
		k = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	g = e - 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if x&8 == 0 {
		goto f
	}
	if g != 0 {
		goto k
	}
	q = 1
l:
	h = 10
	i = q
	j = c
	k = 0
	goto c
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	f = v
	goto b
k:
	q = e
	goto l
g:
	r = l0 - -64
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	B = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if B&64 != 0 {
		goto m
	}
	s = 262
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto j
m:
	s = 6
	goto n
}
func Fn2851(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn690(m, c, o)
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
	Fn673(m, i, j, 0, l, k)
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
	d = Fn2844(m, g+16, y, r, h, 1)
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
	Fn672(m, n, -1)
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
	B = Fn1311(m, d+16, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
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
func Fn2912(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, t, h, i, j, k, l, n, o, p, u, v, c, q int32
	var r, w, d, x, y, z, s, A int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto d
	}
	if f == 0 {
		c = e
		goto a
	}
	i = l0 + 48
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == j {
		goto e
	}
	if k == 1 {
		c = e
		goto a
	}
	l = 9
	n = i
	o = j
	p = 1
f:
	m.StepsLeft = b - 1
	Fn673(m, l, p, 0, o, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	if q == 0 {
		goto g
	}
	d = q
h:
	if c != 0 {
		goto i
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
j:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	c = v
	goto a
d:
	g = 1
	m.StepsLeft = b - 1
	Fn672(m, 0, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		l = g
		n = h
		o = e
		p = h
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	r = Fn3168(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = r
	d = r
	goto h
i:
	m.StepsLeft = b - 1
	x = Fn2905(m, d, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == -1 {
		goto j
	}
	goto c
	goto c
}
func Fn2936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, l, n, o, p, q, f, r, s, c int32
	var t, u, v, w, x int32
	_ = r
	d = *(*int32)(unsafe.Add(b, _consts[68]))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, _consts[69]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4568(m, 13430308)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4568(m, 13430444)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3156(m, 8545045)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3156(m, 8542691)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3156(m, 8542696)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1931(m, 13354116, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[70]))
	if f != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	r = Fn1293(m, l0, l1)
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
	Fn4568(m, 13428556)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4568(m, 13428600)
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
	Fn4568(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, _consts[68]))
		m.StepsLeft = a - 1
		Fn17682(m, h)
		b = m.M
		a = m.StepsLeft
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4568(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	Fn17682(m, j)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn17682(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[70])) = 0
	goto g
i:
	t = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[71])))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	Fn1379(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 8
	goto h
}
func Fn2959(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	d = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
d:
	m.StepsLeft = b - 1
	Fn4652(m, 13434400)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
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
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2985(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, f, h, l, n, c, o, i, p, q, r, s, d, t, j int32
	var u, v, w, x int32
	var k int64
	g = 0
	e = g
	f = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(l) <= uint32(e) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4652(m, h+f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4936(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4635(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn709(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4635(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4374(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4374(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2988(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn708(m, j, b+16, b - -64, b+12)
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
	Fn673(m, o, q, p, r, n)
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
	s = *(*int32)(unsafe.Add(c, _consts[76]))
	if s != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn709(m, b - -64)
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
	Fn672(m, h, h)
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
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if G != 0 {
		goto f
	}
	t = l4
g:
	m.StepsLeft = b - 1
	Fn2994(m, l0, l1, l2, l3, t)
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
	v = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 775
	*(*int32)(unsafe.Add(a, _consts[78])) = v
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
	E = Fn4542(m, o, e, 13429840)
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
	C = Fn4558(m, o, B, 13429840)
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
	t = 13429840
	goto g
}
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, l, r, d, h, n, s, e, g, t, u, v, o, w int32
	var x, y, z, f, A, i, B, j, p int32
	q = m.G0
	c = q - 272
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 <= l {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	y = Fn17636(m, l1, 1, l2, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if A != 1 {
		j = f
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	Fn2999(m, i, i, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = f
c:
	p = j
e:
	m.G0 = c + 272
	m.StepsLeft = b
	return p
d:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	h = Fn17502(m, l, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = s
g:
	m.G0 = d + 16
	if 0 <= e {
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	if g == 6 {
		p = 0
		goto e
	}
	if g == 27 {
		j = e
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if t&1 != 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn829(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	o = 0
	m.StepsLeft = b - 1
	Fn3063(m, l0, o, 8, o, 4, 8508697, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
	goto b
f:
	if h == 76 {
		goto h
	}
	n = h
i:
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	e = -1
	goto g
h:
	n = 8
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, c, n, o, p, g, q, r, h, i, s int32
	j = l5
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4960(m)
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
	Fn4936(m, l2)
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
	Fn17682(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn4993(m, l1)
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
	q = Fn4993(m, l3)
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
func Fn3090(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn673(m, l, o, 0, k, n)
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
	Fn3055(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+104))
	m.StepsLeft = b - 1
	Fn3058(m, p)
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
	Fn672(m, e, e)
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
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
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
func Fn3095(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn697(m, e, c+12, j)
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
	t = *(*int32)(unsafe.Add(a, _consts[83]))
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
	Fn673(m, k, f, 0, f, l)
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
	Fn672(m, 0, h)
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
	*(*int32)(unsafe.Add(a, _consts[83])) = 63
	goto h
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3227(m *base.Module, l0 int32) {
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
	F = Fn17657(m, h+16, e+16, w)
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
	J = Fn4544(m, j, I, c)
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
func Fn3247(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn3198(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3233(m, l0, k-20, l1, c+28, c+24)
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
	Fn4477(m, 8734745, c)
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
	Fn4936(m, e)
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
	Fn4936(m, d)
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
	Fn17682(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn3282(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4985(m, c, e<<3+8)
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
	Fn4936(m, c)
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
func Fn3382(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4714(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3298(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn3388(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4714(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o ^ 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3298(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn3430(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn3429(m, l0, l1, d, c)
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
func Fn3433(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn3429(m, l0, l1, d, c)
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
func Fn3441(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn3440(m, l0, l1, d, c)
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
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn3440(m, l0, l1, d, c)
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
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4565(m, k, j)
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
	Fn4936(m, c)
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
	g = Fn4674(m, f)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
		f = 13434128
		h = p
		goto l
	}
a:
	m.StepsLeft = b
	return 0
g:
	k = 13434296
	goto i
h:
	m.StepsLeft = b - 1
	v = Fn3226(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3787(m, h, p, 1, l1, l0)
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
	Fn4651(m, e)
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
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3787(m, h, l0+p, 8, l1, l0)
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
	Fn4651(m, e)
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
func Fn3807(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3808(m, h, p, 1, l1, l0)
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
	Fn4651(m, e)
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
func Fn3811(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3808(m, h, l0+p, 8, l1, l0)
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
	Fn4651(m, e)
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
func Fn3888(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3889(m, h, p, 1, l1, l0)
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
	Fn4651(m, e)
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
func Fn3891(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3889(m, h, l0+p, 8, l1, l0)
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
	Fn4651(m, e)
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
func Fn4054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, f, g, o, p, q, c, r, h, s, t, u, v, w int32
	var i, x, y, e, z, j, A, k, B, C, D int32
	_, _ = p, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn4677(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4651(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c+16, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4960(m)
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
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4960(m)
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
	e = Fn4960(m)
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
func Fn4065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, f, k, d, l, n, o, p, g, q, e, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(i+j<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	o = Fn4541(m, n, l, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4765(m, v, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
a:
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if g != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4764(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = d + 16
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto f
}
func Fn4093(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
f:
	m.StepsLeft = b - 1
	s = Fn3298(m, l0, j)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, p, d, q, r, e, s, t int32
	var f int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if n&16 != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn4106(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4469(m, 8, 8700343, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
}
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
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
		p = 8596925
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
	E = Fn668(m, h)
	a = m.M
	b = m.StepsLeft
	f = E
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4477(m, 8578626, d)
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
	Fn4651(m, K)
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
	p = 8638543
	goto b
i:
	f = 8651226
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
func Fn4188(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3269(m, l0)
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
		p = 8596925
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
	D = Fn668(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4477(m, 8578626, d)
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
	p = 8638543
	goto d
k:
	f = 8651226
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto a
}
func Fn4193(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4195(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if u != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	w = Fn3298(m, l0, k)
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
	o = Fn4194(m, n, e, l0)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4714(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if u != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	w = Fn3298(m, l0, l)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, e, f, n, g, o, h, p, q, r, s, t, u, i int32
	var j, v, w, x, k int32
	d = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(d) <= uint32(e) {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch p & 3 {
	case 0:
		goto f
	case 1:
		i = d
		goto g
	default:
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if v == 1 {
		goto h
	}
	k = j
i:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return l1 + 28
d:
	if e != 10 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 2 <= uint32(n) {
		goto b
	}
	g = f + 8
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r&4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	w = Fn3298(m, l0, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = w
	goto i
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn4449(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn4475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, l, n, e, o, p, f, q, g, r, s int32
	_ = o
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if i == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[87]))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l2
	m.StepsLeft = a - 1
	d = Fn4451(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if n&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if l0 != 0 {
		goto d
	}
	e = j
e:
	m.StepsLeft = a - 1
	o = Fn528(m, e, 0, 8790938, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4471(m, 1, 8790938, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l0
	goto e
}
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	q = ab
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4477(m, 8788227, c)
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
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if h != l0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4475(m, z, 8467088, z)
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
	L = Fn668(m, d)
	a = m.M
	b = m.StepsLeft
	g = L
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4477(m, 8390170, c+16)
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
	g = 8596925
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
	V = Fn668(m, e)
	a = m.M
	b = m.StepsLeft
	p = V
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4477(m, 8788189, c+32)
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
	p = 8596925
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
	q = 8596925
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = aa + 16
	goto c
}
func Fn4528(m *base.Module, l0 int32) {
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
	r = Fn4984(m, g)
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
	Fn4936(m, i)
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
	p = Fn4934(m, g)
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
	Fn17682(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4600(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4560(m, 13435304, int32(uint32(l0)>>3))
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
	f = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4509(m, f, g, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	q = Fn4555(m, f, e, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	s = Fn4555(m, f, l1, c)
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
	l = Fn4555(m, e&-4, l1, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4642(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, l, e, n, o, f, p, c, q, h, r, i, j, s int32
	var t int32
	_ = s
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[92]))
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	if e != n {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4636(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if f == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = f + 1
	c = f
a:
	q = *(*int32)(unsafe.Add(a, _consts[90]))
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
	s = 13433616
	t = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = t + 1
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[92])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	j = c&524287 | i
	goto g
}
func Fn4649(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, k, e, l, n, f, o, c, p, q, h, i, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[92]))
	l = *(*int32)(unsafe.Add(a, _consts[93]))
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4636(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	if f == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = f + 1
	c = f
a:
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 524288
	if uint32(h) <= uint32(c) {
		goto f
	}
	i = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q&-1073740801 + i<<10
	r = 13433616
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = s + 1
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(uint32(k) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[92])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	i = c&524287 | h
	goto g
}
func Fn4691(m *base.Module, l0 int32) int32 {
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
	t = Fn4692(m, c)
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
	Fn4668(m, 18)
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
func Fn4713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, c, l, d, n, e, o, p, f, q, g, r, s int32
	if l0 == l1 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h&64 == 0 {
		goto e
	}
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if j&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	c = Fn4596(m, l0, l1, 2807, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto i
	}
	if d&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4635(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if g == 0 {
		goto j
	}
	if f&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4635(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i + 1
	goto f
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + 1
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn4651(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn4651(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = 8449797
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[94]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[94]))))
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
	Fn4880(m, c+12, c+4)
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
func Fn4888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, q, f, r, s, g, h, t, u, c, v, i, w int32
	var x, y, j, z, k, l, n, A, B int32
	_, _ = q, A
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(base.B2i32(uint32(d-512) < 4)|base.B2i32(uint32(d-768) < 3) == 0)&base.B2i32(1 < uint32((d-263)&65535)) != 0 {
		goto a
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	if o < 0 {
		goto a
	}
	e = l1 + 8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	if l0 == p {
		goto a
	}
	q = 13434048
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	if f <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	g = r + s*(f-1)
d:
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+68))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + u*28
	v = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(i)
	if i == 1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	j = y
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if k == 263 {
		goto g
	}
	l = 0
h:
	if k == 264 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z | n
	A = 13434048
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = B - 1
	goto b
a:
	m.StepsLeft = b
	return
c:
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4784(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		j = w
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = 2
	goto h
i:
	n = 1
	goto j
}
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[19]))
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
	x = Fn416(m, 13433980, b+4)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 13433980
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	if k <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	l = A + B*(k-1)
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c - 1
	r = Fn4784(m, e)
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
	u = Fn4784(m, h)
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
	Fn17888(m, l0, b+j, j)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	l = 0
	goto i
}
func Fn4927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, p, q, r, e, f, s, t, u, g, h int32
	var i, v, w, x, j int32
	m.StepsLeft = b - 1
	c = Fn4783(m)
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
	p = Fn4784(m, l0+8)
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
	s = Fn4784(m, f)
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
	v = Fn4784(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto h
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn17670(m, l0)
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
	o = *(*int32)(unsafe.Add(b, _consts[103]))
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
	r = *(*int32)(unsafe.Add(b, _consts[101]))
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
	k = *(*int32)(unsafe.Add(b, _consts[102]))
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
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[102]))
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
	i = Fn5028(m, l3)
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
	o = Fn5086(m, l0, l1, l2, c)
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
	Fn5490(m, f, f, f, 14, f)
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
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn5162(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn5164(m, l0, f)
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
	F = Fn5164(m, l0, d)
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
	G = *(*int32)(unsafe.Add(a, _consts[101]))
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
	N = Fn5166(m, g, B)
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
	K = Fn5027(m, g, B)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	l = K
	goto t
}
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn5118(m, y, l1)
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
	C = Fn5118(m, B, l1)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		j = C
		goto j
	}
c:
	m.StepsLeft = b - 1
	af = Fn5182(m, l1)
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
	G = Fn5118(m, F, l1)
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
	J = Fn5118(m, I, l1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		k = J
		goto l
	}
d:
	m.StepsLeft = b - 1
	ah = Fn5182(m, l1)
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
	Y = Fn5031(m, l1, 8431190)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		e = d
		goto a
	}
	e = 12935008
	goto a
v:
	m.StepsLeft = b - 1
	W = Fn5031(m, l1, 8543946)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn5031(m, l1, 8477778)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		e = d
		goto a
	}
	f = 12934928
	goto e
w:
	m.StepsLeft = b - 1
	V = Fn5031(m, l1, 8447472)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		e = d
		goto a
	}
	f = 12934768
	goto e
x:
	m.StepsLeft = b - 1
	U = Fn5031(m, l1, 8443540)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		e = d
		goto a
	}
	f = 12934688
	goto e
z:
	f = 12934848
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
	N = Fn5118(m, L, l1)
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
	Q = Fn5118(m, P, l1)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		o = Q
		goto n
	}
f:
	m.StepsLeft = b - 1
	al = Fn5182(m, l1)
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
	t = Fn5118(m, s, l1)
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
	w = Fn5118(m, v, l1)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		n = w
		goto p
	}
g:
	m.StepsLeft = b - 1
	ac = Fn5182(m, l1)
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
	Fn6021(m, l0, 1, 103, 3, l1, l, l, l, 8951201, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
	m.StepsLeft = b
	return 0
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, f, t, d, e, u, g, h int32
	var i, j int32
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn5419(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = t
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	h = 65535
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(h) <= uint32(i) {
		goto i
	}
	j = i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	d = s
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	d = q
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	goto h
i:
	j = h
	goto j
}
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = 8891289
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
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[104]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[104]))))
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
	B = 8893968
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
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[104]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[104]))))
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
	G = 8891510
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
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[104]))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[104]))))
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
	L = Fn5166(m, r+l0, 0)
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
	P = Fn17512(m, N, s+12, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	Q = -1
	if P == Q {
		goto y
	}
	ai = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	aj = Fn17507(m, P, ai, O)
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
	al = *(*int32)(unsafe.Add(b, _consts[101]))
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
	*(*int32)(unsafe.Add(b, _consts[64])) = 44
	t = Q
	goto z
A:
	R = *(*int32)(unsafe.Add(b, _consts[64]))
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
	ak = *(*int32)(unsafe.Add(b, uint32(T<<2)+uint32(_consts[106])))
	U = ak
	goto C
}
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 8595984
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
	Fn5301(m, l2, 2)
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
	A = Fn5266(m, l0, 5, 8480841)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	C = Fn5266(m, l0, 2, 8934764)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn5265(m, l0, E, -1, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5266(m, l0, 1, 8936864)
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
	s = Fn5266(m, l0, 1, 8945671)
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
	v = Fn5266(m, l0, 6, 8847709)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	y = Fn5297(m, l0, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, X, v, g, w, x, Y, d, y, z, A, B, C, D, Z, l int32
	var h, n, E, F, G, H, aa, o, c, ab, i, I, ac, e, J, K int32
	var L, N, O, P, ad, p, j, q, Q, R, S, T, ae, r, f, s int32
	var t, U, V, af, W, u int32
	if l0 == 0 {
		goto g
	}
	if l1 == 0 {
		g = l0
		goto d
	}
	k = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = X - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		g = k
		goto d
	}
	k = k + 1
	goto h
g:
	m.StepsLeft = a
	return -1
d:
	w = 1
	x = -1
	Y = m.G0
	d = Y - 16
	m.G0 = d
	y = 58
	z = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if z < 0 {
		goto i
	}
	B = z & 255
	if y == B {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	C = B
j:
	D = 0
	m.StepsLeft = a - 1
	Z = Fn6075(m, C, D)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(x) < uint32(l) {
		goto e
	}
	h = g + l
	n = x - l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if 0 <= E {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	G = Fn5045(m, h, d+12)
	b = m.M
	a = m.StepsLeft
	if G < 0 {
		c = h
		goto a
	}
	H = G
m:
	m.StepsLeft = a - 1
	aa = Fn6074(m, H, D)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(n) < uint32(o) {
		goto e
	}
	h = h + o
	n = n - o
	goto k
c:
	m.StepsLeft = a
	return u
n:
	if base.B2i32(c == 0)|base.B2i32(g == c) != 0 {
		u = w
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab == 58 {
		goto o
	}
	s = c
p:
	if l1 != 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	W = af
r:
	u = base.B2i32(W&255 != 0)
	goto c
a:
	m.G0 = d + 16
	goto n
i:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	A = Fn5045(m, g, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= A {
		C = A
		goto j
	}
	c = g
	goto a
e:
	c = 0
	goto a
l:
	F = E & 255
	if y == F {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	H = F
	goto m
o:
	i = c + 1
	I = -1
	ac = m.G0
	e = ac - 16
	m.G0 = e
	J = 58
	K = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	if K < 0 {
		goto s
	}
	N = K & 255
	if J == N {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	O = N
t:
	P = 0
	m.StepsLeft = a - 1
	ad = Fn6075(m, O, P)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		f = i
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(I) < uint32(p) {
		goto f
	}
	j = i + p
	q = I - p
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	if 0 <= Q {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	S = Fn5045(m, j, e+12)
	b = m.M
	a = m.StepsLeft
	if S < 0 {
		f = j
		goto b
	}
	T = S
w:
	m.StepsLeft = a - 1
	ae = Fn6074(m, T, P)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		f = j
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(q) < uint32(r) {
		goto f
	}
	j = j + r
	q = q - r
	goto u
x:
	if base.B2i32(f == 0)|base.B2i32(i == f) != 0 {
		u = w
		goto c
	}
	s = f
	goto p
b:
	m.G0 = e + 16
	goto x
s:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	L = Fn5045(m, i, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= L {
		O = L
		goto t
	}
	f = i
	goto b
f:
	f = 0
	goto b
v:
	R = Q & 255
	if J == R {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	T = R
	goto w
q:
	t = s
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	V = U - 9
	if base.B2i32(23 < uint32(V))|base.B2i32(int32(1)<<(uint(V)%32)&8388627 == 0) != 0 {
		W = U
		goto r
	}
	t = t + 1
	goto y
}
func Fn5411(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn5143(m, l0, E)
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
	Fn5412(m, l0, c, 0)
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
	u = Fn5143(m, l0, t)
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
	Fn5412(m, l0, l1, 1)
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
	Fn5412(m, l0, l1, 0)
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
	k = Fn5118(m, j, f)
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
	o = Fn5118(m, n, f)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		e = o
		goto e
	}
c:
	m.StepsLeft = a - 1
	x = Fn5182(m, f)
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
	A = Fn5143(m, l0, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn5027(m, l1, f-1)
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
	r = Fn5444(m, l0, h, e+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[101]))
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
	v = Fn5458(m, l0, k, j, l2)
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
	x = Fn5458(m, l0, 0, l1, l2)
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
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5106(m, 10)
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
	Fn5490(m, z, 0, A, 12, l0+136)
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
	e = Fn5028(m, l2)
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
	k = Fn5111(m, s, l1, f, f, e, 2908, 1)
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
	Fn5490(m, u, 0, v, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[101]))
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
	p = Fn5126(m, j, l1, 2908)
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
func Fn5568(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5638(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[107]))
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
	Fn5639(m, 8948644, 0)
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
	v = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn5639(m, 8954813, c+16)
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
	Fn5639(m, 8954813, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	p = *(*int32)(unsafe.Add(a, _consts[101]))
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
	r = *(*int32)(unsafe.Add(a, _consts[101]))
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
	t = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn5994(m, l1, 8771741)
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
	r = Fn5997(m, g, l5, c+8, l6)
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
	i = Fn6007(m, h, u)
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
	Fn5993(m, x)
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
	o = Fn5997(m, g, l2, c+12, l3)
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
	Fn5993(m, h)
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
	Fn5993(m, j)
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
func Fn5749(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = Fn5031(m, Q, aj)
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
	as = Fn5031(m, Y, ar)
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
	an = Fn5031(m, z, am)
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
	ap = Fn5749(m, B, l1)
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
	aq = Fn5749(m, C, l1)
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
	av = Fn5031(m, E, au)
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
	ax = Fn5749(m, G, l1)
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
	ay = Fn5749(m, H, l1)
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
func Fn5771(m *base.Module, l0 int32) int32 {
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
	w = Fn5771(m, l0)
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
	r = Fn5760(m, l0)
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
func Fn5798(m *base.Module, l0 int32) int32 {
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
	o = Fn5512(m, v, n, -1)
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
	Fn5490(m, f, f, f, 1, f)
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
	j = Fn5512(m, r, 8891307, -1)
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
	Fn5490(m, e, e, e, 1, e)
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
	Fn6019(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn6019(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5799(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, h, o, p, i, q, e, r, j, s, k, t, l, u int32
	var f, v, w, x, y, g int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	if l0 == d {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn5462(m, 0, h, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		g = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	k = Fn5512(m, s, j, -1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto h
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5490(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	goto e
h:
	m.StepsLeft = a - 1
	Fn6019(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
f:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto j
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5490(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	goto g
j:
	m.StepsLeft = a - 1
	Fn6019(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, e, p, j, q, k, f, l, g, r, n, o, c int32
	h = 0
	d = -1
	if base.B2i32(l0 == h)|base.B2i32(l1|l2 == h) != 0 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if e == 0 {
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	j = 0
	if l2 == j {
		c = j
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		c = d
		goto a
	}
	f = 0
	if l2 == f {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn5456(m, k, 0)
	a = m.M
	b = m.StepsLeft
	if l <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	g = f
c:
	if l1 != 0 {
		goto k
	}
l:
	c = g
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto i
j:
	g = -1
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if n == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if o == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto l
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn5845(m, l0, l1, 3069, 2, n, g, g, 8979292, d)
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
	x = Fn5848(m, l0, e, l3, l4)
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
func Fn5883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5854(m, l0, 3003, l1, d, 8539366, d, d, d)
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
	l = Fn5883(m, l0, l1, g)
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
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(c))) = 25
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	n = Fn5867(m, l+48, 10, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, q, r, s, 16, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, g, h, i, 16, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return c
}
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[102]))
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
	p = Fn5867(m, o+48, 10, c)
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
	Fn5490(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn5490(m, i, j, k, 16, 0)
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
func Fn6108(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn6026(m, l0)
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
	w = Fn6068(m, l0)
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
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn6051(m)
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
	l = Fn6043(m, b, l0, l1, 2)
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
	Fn6050(m, b)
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
	Fn5509(m, h, 0)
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
	u = Fn6132(m, b, l)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
	goto g
}
func Fn6136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6129(m, l0)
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
	j = Fn6043(m, l0, l1, l2, 2)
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
	s = Fn6132(m, l0, j)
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
	Fn5509(m, f, 0)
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
func Fn6149(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(b, _consts[108])))
	if s&1 != 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6195(m, l0, 8763226, 1)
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
	c = Fn6145(m, g)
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
	l = Fn17648(m, k, 10676528, 157, 8, 2861)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
c:
	m.StepsLeft = a - 1
	r = Fn5289(m, 3028, 3029, g, d)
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
	A = Fn6174(m, g)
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
func Fn6218(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, f, l, e, n, o, g, p, h, q, r int32
	var s, t int64
	m.StepsLeft = b - 1
	c = Fn11706(m, 20, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto e
	}
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b
	return c
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e = Fn11706(m, l<<2, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto g
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11710(m, h, 8986334, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = o << 2
	if g != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		base.MemoryCopy(m, e, p, g)
		m.StepsLeft = b
		return c
	}
	m.StepsLeft = b
	return c
}
func Fn6331(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, d, h, f, i, g, p, j, q, k, l, e, r int32
	n = m.G0
	c = n - 128
	m.G0 = c
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = c + 128
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = d << 2
	f = *(*int32)(unsafe.Add(b, uint32(c+h)))
	i = c - -64 + h
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if 16 <= g {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = g + 1
	if f == 0 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f+g<<2)))
	if j == 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q-1 <= d {
		e = d
		goto a
	}
	k = d + 1
	l = k << 2
	*(*int32)(unsafe.Add(b, uint32(c+l))) = j
	*(*int32)(unsafe.Add(b, uint32(c - -64 + l))) = 0
	e = k
a:
	if 0 <= e {
		d = e
		goto d
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	goto c
e:
	if f != 0 {
		goto g
	}
h:
	e = d - 1
	goto a
g:
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto h
	}
f:
	m.StepsLeft = a
	return
}
func Fn6339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, d, o, e, y, f, z, p, A, B, q, C, D, r, E int32
	var F, g, h, i, s, j, k, t, u, G, H, v, l, w, x int32
	c = 0
	if l2 == c {
		goto a
	}
	n = l2 & 3
	if 4 <= uint32(l2) {
		goto b
	}
	i = c
	s = c
c:
	j = l0 + i
	k = l1 + i
	t = s
	u = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = G ^ H | t
	l = 1
	w = u - l
	if w != 0 {
		j = j + l
		k = k + l
		t = v
		u = w
		goto d
	}
	x = v
e:
	m.StepsLeft = a
	return x & 255
a:
	m.StepsLeft = a
	return 0
b:
	d = c
	o = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l0 + d
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	f = l1 + d
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	p = 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e+p))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f+p))))
	q = 2
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e+q))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f+q))))
	r = 3
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e+r))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f+r))))
	g = o | (y ^ z) | (A ^ B) | (C ^ D) | (E ^ F)
	h = d + 4
	if l2&-4 != h {
		d = h
		o = g
		goto f
	}
	if n == 0 {
		x = g
		goto e
	}
	i = h
	s = g
	goto c
}
func Fn6444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bf, bg, c, l, n, o, bh, ai, bi, p, d, aj, ak, al, q, am int32
	var an, r, s, ao, ap, t, u, aq, v, w, ar, x, y, as, at, au int32
	var av, aw, ax, ay, az, bj, z, aA, aB, A, aC, B, C, aD, D, E int32
	var aE, F, G, aF, aG, e, H, I, J, bk, aH, bl, K, f, aI, aJ int32
	var aK, L, aL, aM, N, O, aN, aO, P, Q, aP, R, S, aQ, T, U int32
	var aR, aS, aT, aU, aV, aW, aX, aY, bm, V, aZ, a0, W, a1, X, Y int32
	var a2, Z, aa, a3, ab, ac, a4, a5, g, ad, bn, bo, a6, bp, ae, bq int32
	var br, bs, bt, af, a7, a8, ag, h, bu, i, a9, j, ba, bb, bv, bc int32
	var bw, bd, be, k, ah, bx, by int32
	if l0 == l1 {
		goto g
	}
	m.StepsLeft = a - 1
	bf = Fn6471(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		m.StepsLeft = a
		return 0
	}
g:
	if 0 < l2 {
		goto h
	}
i:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
h:
	c = l2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	o = n - 1
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+16)))
	if bh&4 != 0 {
		goto k
	}
	if n == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l3)))
	z = *(*int32)(unsafe.Add(b, uint32(bj+o<<2)))
	aA = 0
	aB = 16
	A = int32(uint32(z) >> (uint(aB) % 32))
	if A != 0 {
		goto m
	}
	aC = aA
n:
	if A != 0 {
		goto o
	}
	B = z
p:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto q
	}
	aD = 0
r:
	if C != 0 {
		goto s
	}
	D = B
t:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto u
	}
	aE = 0
v:
	if E != 0 {
		goto w
	}
	F = D
x:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto y
	}
	aF = 0
z:
	if G != 0 {
		goto A
	}
	aG = F
B:
	e = o<<5 | base.B2i32(z != aA) | aC | aD | aE | aF + base.B2i32(1 < uint32(aG))
c:
	H = 0
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	J = I - 1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if bk&4 != 0 {
		goto C
	}
	if I == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(b, uint32(l0)))
	V = *(*int32)(unsafe.Add(b, uint32(bm+J<<2)))
	aZ = 0
	a0 = 16
	W = int32(uint32(V) >> (uint(a0) % 32))
	if W != 0 {
		goto E
	}
	a1 = aZ
F:
	if W != 0 {
		goto G
	}
	X = V
H:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto I
	}
	a2 = 0
J:
	if Y != 0 {
		goto K
	}
	Z = X
L:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto M
	}
	a3 = 0
N:
	if aa != 0 {
		goto O
	}
	ab = Z
P:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto Q
	}
	a4 = 0
R:
	if ac != 0 {
		goto S
	}
	a5 = ab
T:
	g = J<<5 | base.B2i32(V != aZ) | a1 | a2 | a3 | a4 + base.B2i32(1 < uint32(a5))
d:
	ad = e - g
	if ad < 0 {
		goto U
	}
	if e != g {
		goto V
	}
	m.StepsLeft = a - 1
	bs = Fn6424(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto W
	}
	af = c - 1
X:
	if l3 != 0 {
		goto Y
	}
	a7 = 0
Z:
	if a7 == 0 {
		goto aa
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ag != 0 {
		goto ab
	}
	h = 1
ac:
	bu = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if ag != bu {
		k = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if a9 < i {
		k = h
		goto b
	}
	if a9 <= i {
		goto ad
	}
ae:
	if ag != 0 {
		goto af
	}
	be = -1
ag:
	k = be
b:
	ah = k
e:
	if ah < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	bx = Fn6434(m, l0, l0, l3)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
k:
	ai = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if 0 < ai {
		goto ah
	}
	ay = l
ai:
	if n != 0 {
		goto aj
	}
	az = 0
ak:
	e = az
	goto c
ah:
	bi = *(*int32)(unsafe.Add(b, uint32(l3)))
	p = bi
	d = o
	aj = l
	ak = ai
	al = l
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto am
	}
	q = -1
an:
	am = 0
	an = 16
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	s = int32(uint32(r) >> (uint(an) % 32))
	if s != 0 {
		goto ao
	}
	ao = am
ap:
	ap = 0
	if s != 0 {
		goto aq
	}
	t = r
ar:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto as
	}
	aq = ap
at:
	if u != 0 {
		goto au
	}
	v = t
av:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto aw
	}
	ar = 0
ax:
	if w != 0 {
		goto ay
	}
	x = v
az:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto aA
	}
	as = 0
aB:
	if y != 0 {
		goto aC
	}
	at = x
aD:
	if d != 0 {
		goto aE
	}
	au = ao | base.B2i32(r != ap) | aq | ar | as + base.B2i32(1 < uint32(at))
aF:
	av = (q^-1)&32 + aj + au
	aw = 1
	ax = ak - aw
	if ax != 0 {
		p = p + 4
		d = d - aw
		aj = av
		ak = ax
		al = q
		goto al
	}
	ay = av
	goto ai
am:
	q = al
	goto an
ao:
	ao = an
	goto ap
aq:
	t = s
	goto ar
as:
	aq = 8
	goto at
au:
	v = u
	goto av
aw:
	ar = 4
	goto ax
ay:
	x = w
	goto az
aA:
	as = 2
	goto aB
aC:
	at = y
	goto aD
aE:
	au = am
	goto aF
aj:
	az = ay
	goto ak
l:
	e = 0
	goto c
m:
	aC = aB
	goto n
o:
	B = A
	goto p
q:
	aD = 8
	goto r
s:
	D = C
	goto t
u:
	aE = 4
	goto v
w:
	F = E
	goto x
y:
	aF = 2
	goto z
A:
	aG = G
	goto B
C:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < aH {
		goto aG
	}
	aX = H
aH:
	if I != 0 {
		goto aI
	}
	aY = 0
aJ:
	g = aY
	goto d
aG:
	bl = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = bl
	f = J
	aI = H
	aJ = aH
	aK = H
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto aL
	}
	L = -1
aM:
	aL = 0
	aM = 16
	N = *(*int32)(unsafe.Add(b, uint32(K)))
	O = int32(uint32(N) >> (uint(aM) % 32))
	if O != 0 {
		goto aN
	}
	aN = aL
aO:
	aO = 0
	if O != 0 {
		goto aP
	}
	P = N
aQ:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto aR
	}
	aP = aO
aS:
	if Q != 0 {
		goto aT
	}
	R = P
aU:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto aV
	}
	aQ = 0
aW:
	if S != 0 {
		goto aX
	}
	T = R
aY:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto aZ
	}
	aR = 0
a0:
	if U != 0 {
		goto a1
	}
	aS = T
a2:
	if f != 0 {
		goto a3
	}
	aT = aN | base.B2i32(N != aO) | aP | aQ | aR + base.B2i32(1 < uint32(aS))
a4:
	aU = (L^-1)&32 + aI + aT
	aV = 1
	aW = aJ - aV
	if aW != 0 {
		K = K + 4
		f = f - aV
		aI = aU
		aJ = aW
		aK = L
		goto aK
	}
	aX = aU
	goto aH
aL:
	L = aK
	goto aM
aN:
	aN = aM
	goto aO
aP:
	P = O
	goto aQ
aR:
	aP = 8
	goto aS
aT:
	R = Q
	goto aU
aV:
	aQ = 4
	goto aW
aX:
	T = S
	goto aY
aZ:
	aR = 2
	goto a0
a1:
	aS = U
	goto a2
a3:
	aT = aL
	goto a4
aI:
	aY = aX
	goto aJ
D:
	g = 0
	goto d
E:
	a1 = a0
	goto F
G:
	X = W
	goto H
I:
	a2 = 8
	goto J
K:
	Z = Y
	goto L
M:
	a3 = 4
	goto N
O:
	ab = aa
	goto P
Q:
	a4 = 2
	goto R
S:
	a5 = ac
	goto T
U:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8605210)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 3, 110, a6, a6)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
V:
	if uint32(ad) < uint32(c) {
		goto a5
	}
	ae = c
a6:
	m.StepsLeft = a - 1
	bq = Fn6426(m, l0, l0, ae)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto a7
	}
	af = c - ae
	goto X
a5:
	ae = ad
	goto a6
a7:
	m.StepsLeft = a
	return 0
W:
	m.StepsLeft = a
	return 0
f:
	if 0 < af {
		c = af
		goto j
	}
	goto i
Y:
	a7 = l0
	goto Z
aa:
	if l0 != 0 {
		goto a8
	}
	a8 = base.B2i32(l3 != 0)
a9:
	ah = a8
	goto e
a8:
	a8 = -1
	goto a9
ab:
	h = -1
	goto ac
ad:
	j = i<<2 - 4
	ba = i + 1
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ba - 1
	if bb <= 0 {
		goto bb
	}
	bv = *(*int32)(unsafe.Add(b, uint32(l0)))
	bc = *(*int32)(unsafe.Add(b, uint32(bv+j)))
	bw = *(*int32)(unsafe.Add(b, uint32(l3)))
	bd = *(*int32)(unsafe.Add(b, uint32(bw+j)))
	if uint32(bd) < uint32(bc) {
		k = h
		goto b
	}
	if uint32(bd) <= uint32(bc) {
		j = j - 4
		ba = bb
		goto ba
	}
	goto ae
bb:
	ah = 0
	goto e
af:
	be = 1
	goto ag
}
func Fn6480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, h, i, ap, E, aq, j, g, F, G, H, k, I, J, l, n int32
	var K, L, o, p, N, q, r, O, s, t, P, Q, R, S, T, U int32
	var V, W, ar, u, X, Y, v, Z, w, x, aa, y, z, ab, A, B int32
	var ac, ad, c, d, ae, af, ag, as, ah, C, ai, D, e, aj, at, au int32
	var ak, al, am, an, ao int32
	f = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = h - 1
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if ap&4 != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(ar+i<<2)))
	X = 0
	Y = 16
	v = int32(uint32(u) >> (uint(Y) % 32))
	if v != 0 {
		goto d
	}
	Z = X
e:
	if v != 0 {
		goto f
	}
	w = u
g:
	x = int32(uint32(w) >> 8)
	if x != 0 {
		goto h
	}
	aa = 0
i:
	if x != 0 {
		goto j
	}
	y = w
k:
	z = int32(uint32(y) >> 4)
	if z != 0 {
		goto l
	}
	ab = 0
m:
	if z != 0 {
		goto n
	}
	A = y
o:
	B = int32(uint32(A) >> 2)
	if B != 0 {
		goto p
	}
	ac = 0
q:
	if B != 0 {
		goto r
	}
	ad = A
s:
	c = i<<5 | base.B2i32(u != X) | Z | aa | ab | ac + base.B2i32(1 < uint32(ad))
a:
	d = base.I32_div_s(c+7, int32(8))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ae == 0 {
		goto t
	}
	if uint32(c+14) < 15 {
		goto u
	}
	af = 1
	ag = 0
	as = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ah = 2
	C = ag - as<<(uint(ah)%32)
	ai = ag
	D = d
	e = f
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 31
	at = *(*int32)(unsafe.Add(b, uint32(l0)))
	au = *(*int32)(unsafe.Add(b, uint32(at+e&-4)))
	ak = 255
	al = C >> (uint(aj) % 32) & int32(uint32(au)>>(uint(e<<3)%32)) & ak
	am = al + ai
	*(*uint8)(unsafe.Add(b, uint32(D+(l1-af)))) = uint8(am)
	an = 1
	ao = D - an
	if ao != 0 {
		C = C + an
		ai = base.B2i32(uint32(am&ak) < uint32(al))
		D = ao
		e = int32(uint32(e+(af-ae<<(uint(ah)%32)))>>(uint(aj)%32)) + e
		goto v
	}
w:
	m.StepsLeft = a
	return d
b:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < E {
		goto x
	}
	V = f
y:
	if h != 0 {
		goto z
	}
	W = 0
A:
	c = W
	goto a
x:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = aq
	g = i
	F = f
	G = E
	H = f
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto C
	}
	k = -1
D:
	I = 0
	J = 16
	l = *(*int32)(unsafe.Add(b, uint32(j)))
	n = int32(uint32(l) >> (uint(J) % 32))
	if n != 0 {
		goto E
	}
	K = I
F:
	L = 0
	if n != 0 {
		goto G
	}
	o = l
H:
	p = int32(uint32(o) >> 8)
	if p != 0 {
		goto I
	}
	N = L
J:
	if p != 0 {
		goto K
	}
	q = o
L:
	r = int32(uint32(q) >> 4)
	if r != 0 {
		goto M
	}
	O = 0
N:
	if r != 0 {
		goto O
	}
	s = q
P:
	t = int32(uint32(s) >> 2)
	if t != 0 {
		goto Q
	}
	P = 0
R:
	if t != 0 {
		goto S
	}
	Q = s
T:
	if g != 0 {
		goto U
	}
	R = K | base.B2i32(l != L) | N | O | P + base.B2i32(1 < uint32(Q))
V:
	S = (k^-1)&32 + F + R
	T = 1
	U = G - T
	if U != 0 {
		j = j + 4
		g = g - T
		F = S
		G = U
		H = k
		goto B
	}
	V = S
	goto y
C:
	k = H
	goto D
E:
	K = J
	goto F
G:
	o = n
	goto H
I:
	N = 8
	goto J
K:
	q = p
	goto L
M:
	O = 4
	goto N
O:
	s = r
	goto P
Q:
	P = 2
	goto R
S:
	Q = t
	goto T
U:
	R = I
	goto V
z:
	W = V
	goto A
c:
	c = 0
	goto a
d:
	Z = Y
	goto e
f:
	w = v
	goto g
h:
	aa = 8
	goto i
j:
	y = x
	goto k
l:
	ab = 4
	goto m
n:
	A = z
	goto o
p:
	ac = 2
	goto q
r:
	ad = B
	goto s
t:
	if uint32(c+14) < 15 {
		goto W
	}
	if d == 0 {
		goto w
	}
	base.MemoryFill(m, l1, int32(0), d)
	m.StepsLeft = a
	return d
W:
	m.StepsLeft = a
	return 0
u:
	m.StepsLeft = a
	return 0
}
func Fn6511(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, p, e, q, r, d, s, f, t, u, g, v, h int32
	var i, w, j, k, x, y int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if l&1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn6519(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = r | 13
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < d {
		goto g
	}
	g = d
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	k = Fn6265(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8542585)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 8, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6518(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
g:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	f = Fn6268(m, s, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = u
	goto h
i:
	m.StepsLeft = a - 1
	i = Fn6265(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	if i == 0 {
		goto b
	}
	goto j
k:
	m.StepsLeft = a
	return c
}
func Fn6685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, d, n, e, f, c, o, g, h, p, q, i, r int32
	j = int32(*(*int8)(unsafe.Add(b, uint32(l2+l3-1))))
	if j < 0 {
		goto d
	}
	if uint32(l3) < uint32(l1) {
		goto e
	}
	if l1 == l3 {
		goto b
	}
	f = l3 - l1
	c = l1 + l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8533776)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 126, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8735648)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 125, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
e:
	e = l1 - l3
	if e != 0 {
		goto h
	}
i:
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l2, l3)
	m.StepsLeft = a
	return 1
h:
	base.MemoryFill(m, l0+l3, int32(0), e)
	goto i
b:
	if l1 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l2, l1)
	goto c
g:
	g = 1
	h = f - g
	if h != 0 {
		f = h
		c = c + g
		goto f
	}
	goto b
	goto b
}
func Fn6689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, f, k, l, n, o, p, q, r, s, g, t, u int32
	var v, w, x, e, y, z, h, A int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) == c {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804335)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch l - 1 {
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
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804335)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 129, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804335)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 524291, h, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return 1
b:
	if e != 0 {
		goto i
	}
	goto h
g:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	w = Fn6481(m, d, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn6477(m, d, n, o, 1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto b
}
func Fn6798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, i, n, w, d, o, j, p, e, q, r, s, k, t int32
	var x, y, z, l, f, u, A, B, g int32
	h = 0
	v = m.G0
	c = v - 80
	m.G0 = c
	if l1 == h {
		goto b
	}
	i = 1
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n <= 0 {
		g = i
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = h
	o = n
	j = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j+w))))
	if p == 127 {
		k = 46
		goto c
	}
	e = base.I32_extend8_s(p)
	if 31 < e {
		k = e
		goto c
	}
	q = 10
	if e == q {
		goto f
	}
	r = 46
g:
	if e == 13 {
		goto h
	}
	s = r
i:
	k = s
c:
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(k)
	t = d + 1
	if d < 79 {
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn6296(m, l0, c, t)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = z
	f = 0
k:
	u = j + 1
	if u < l {
		d = f
		o = l
		j = u
		goto e
	}
	if f <= 0 {
		g = i
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6296(m, l0, c, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if 0 < A {
		g = i
		goto a
	}
b:
	g = 0
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return g
f:
	r = q
	goto g
h:
	s = 13
	goto i
j:
	l = o
	f = t
	goto k
d:
	m.StepsLeft = a
	return 0
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fA, aZ, fB, c, cb, fC, fD, a0, cc, fE, d, U, V, fF, fG, o int32
	var p, i, a1, a2, cd, ce, y, z, cf, cg, a3, ch, ci, a4, cj, ck int32
	var cl, cm, cn, a5, fH, co, cp, a6, cq, a7, cr, cs, ct, cu, cv, W int32
	var cw, fI, X, cx, cy, a8, a9, Y, cz, cA, fJ, Z, cB, cC, fK, aa int32
	var cD, cE, cF, cG, A, cH, fL, ab, cI, ba, bb, ac, cJ, cK, fM, ad int32
	var cL, cM, fN, ae, cN, cO, cP, B, bc, fO, bd, cQ, fP, e, af, ag int32
	var fQ, fR, q, r, j, be, bf, cR, cS, C, D, cT, cU, bg, cV, cW int32
	var bh, cX, cY, cZ, c0, c1, bi, fS, c2, c3, bj, c4, bk, c5, c6, c7 int32
	var c8, c9, ah, da, fT, ai, db, dc, bl, bm, aj, dd, de, fU, ak, df int32
	var dg, fV, al, dh, di, dj, dk, E, dl, fW, am, dm, bn, bo, an, dn int32
	var do, fX, ao, dp, dq, fY, ap, dr, ds, dt, F, bp, fZ, bq, du, f0 int32
	var f, aq, ar, f1, f2, s, t, k, br, bs, dv, dw, G, H, dx, dy int32
	var bt, dz, dA, bu, dB, dC, dD, dE, dF, bv, f3, dG, dH, bw, dI, bx int32
	var dJ, dK, dL, dM, dN, as, dO, f4, at, dP, dQ, by, bz, au, dR, dS int32
	var f5, av, dT, dU, f6, aw, dV, dW, dX, dY, I, dZ, f7, ax, d0, bA int32
	var bB, ay, d1, d2, f8, az, d3, d4, f9, aA, d5, d6, d7, J, bC, ga int32
	var bD, d8, gb, g, aB, aC, gc, gd, u, v, l, bE, bF, d9, ea, K int32
	var L, eb, ec, bG, ed, ee, bH, ef, eg, eh, ei, ej, bI, ge, ek, el int32
	var bJ, em, bK, en, eo, ep, eq, er, aD, es, gf, aE, et, eu, bL, bM int32
	var aF, ev, ew, gg, aG, ex, ey, gh, aH, ez, eA, eB, eC, N, eD, gi int32
	var aI, eE, bN, bO, aJ, eF, eG, gj, aK, eH, eI, gk, aL, eJ, eK, eL int32
	var O, bP, gl, bQ, eM, gm, h, aM, aN, gn, gp, w, x, n, bR, bS int32
	var eN, eO, P, Q, eP, eQ, bT, eR, eS, bU, eT, eU, eV, eW, eX, bV int32
	var gq, eY, eZ, bW, e0, bX, e1, e2, e3, e4, e5, aO, e6, gr, aP, e7 int32
	var e8, bY, bZ, aQ, e9, fa, gs, aR, fb, fc, gt, aS, fd, fe, ff, fg int32
	var R, fh, gu, aT, fi, b0, b1, aU, fj, fk, gv, aV, fl, fm, gw, aW int32
	var fn, fo, fp, S, b2, gx, fq, gy, fr, gz, T, gA, gB, fs, ft, gC int32
	var fu, b3, gD, aX, b4, aY, b5, fv, b6, fw, gE, gF, b7, b8, fx, b9 int32
	var gG, gH, ca, gI, gJ, fy, fz, gK int32
	if l4 != 0 {
		c = l4
		cb = 0
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aZ = Fn6397(m, fA)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if aZ != 0 {
		c = aZ
		cb = aZ
		goto h
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = 12972616
	a0 = 0
	if l1 != 0 {
		goto v
	}
	cc = a0
w:
	if cc == 0 {
		goto x
	}
	fE = m.G0
	d = fE - 16
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if fF&4 == 0 {
		goto y
	}
z:
	o = *(*int32)(unsafe.Add(a, _consts[111]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < p {
		goto A
	}
	i = p
B:
	if i <= 0 {
		W = a0
		goto C
	}
	a1 = V
	a2 = U
	cd = i
	ce = a0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	z = *(*int32)(unsafe.Add(a, uint32(a2)))
	cf = y ^ z
	cg = 31
	a3 = (y - z ^ z | cf ^ y) >> (uint(cg) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a3
	ch = -1
	ci = a3 ^ ch
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	a4 = (z ^ (y ^ (z - y) | cf)) >> (uint(cg) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	cj = a4 ^ ch
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cj
	ck = 1
	cl = cj&(a3|ce&ci) | a4&ck
	cm = 4
	cn = cd - ck
	if cn != 0 {
		a1 = a1 + cm
		a2 = a2 + cm
		cd = cn
		ce = cl
		goto D
	}
	W = cl
C:
	if o <= p {
		A = W
		goto i
	}
	cw = o - i
	if cw&1 != 0 {
		goto E
	}
	a8 = W
	a9 = i
F:
	if cw == 1 {
		A = a8
		goto i
	}
	Y = V + a9<<2
	cz = o - a9
	cA = a8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fJ != 0 {
		goto H
	}
	Z = -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	cB = -1
	cC = Z ^ cB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cC
	fK = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fK != 0 {
		goto J
	}
	aa = cB
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	cD = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD
	cE = 1
	cF = cD&cE | aa&(cC&cE|cA&Z)
	cG = cz - 2
	if cG != 0 {
		Y = Y + 8
		cz = cG
		cA = cF
		goto G
	}
	A = cF
i:
	if p <= o {
		B = A
		goto c
	}
	cH = p - i
	if cH&1 != 0 {
		goto L
	}
	ba = i
	bb = A
M:
	if cH == 1 {
		B = bb
		goto c
	}
	ac = U + ba<<2
	cJ = p - ba
	cK = bb
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fM != 0 {
		goto O
	}
	ad = -1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	cL = -1
	cM = ad ^ cL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cM
	fN = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if fN != 0 {
		goto Q
	}
	ae = cL
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	cN = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN
	cO = cN | ae&(cM|cK&ad)
	cP = cJ - 2
	if cP != 0 {
		ac = ac + 8
		cJ = cP
		cK = cO
		goto N
	}
	B = cO
c:
	bc = B
j:
	if bc == 0 {
		T = 3220
		goto b
	}
	fO = 12972636
	bd = 0
	if l1 != 0 {
		goto S
	}
	cQ = bd
T:
	if cQ == 0 {
		goto U
	}
	fP = m.G0
	e = fP - 16
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, _consts[112]))
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if fQ&4 == 0 {
		goto V
	}
W:
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q < r {
		goto X
	}
	j = r
Y:
	if j <= 0 {
		ah = bd
		goto Z
	}
	be = ag
	bf = af
	cR = j
	cS = bd
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	cT = C ^ D
	cU = 31
	bg = (C - D ^ D | cT ^ C) >> (uint(cU) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bg
	cV = -1
	cW = bg ^ cV
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cW
	bh = (D ^ (C ^ (D - C) | cT)) >> (uint(cU) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bh
	cX = bh ^ cV
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cX
	cY = 1
	cZ = cX&(bg|cS&cW) | bh&cY
	c0 = 4
	c1 = cR - cY
	if c1 != 0 {
		be = be + c0
		bf = bf + c0
		cR = c1
		cS = cZ
		goto aa
	}
	ah = cZ
Z:
	if q <= r {
		E = ah
		goto k
	}
	da = q - j
	if da&1 != 0 {
		goto ab
	}
	bl = ah
	bm = j
ac:
	if da == 1 {
		E = bl
		goto k
	}
	aj = ag + bm<<2
	dd = q - bm
	de = bl
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fU != 0 {
		goto ae
	}
	ak = -1
af:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	df = -1
	dg = ak ^ df
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dg
	fV = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if fV != 0 {
		goto ag
	}
	al = df
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	dh = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dh
	di = 1
	dj = dh&di | al&(dg&di|de&ak)
	dk = dd - 2
	if dk != 0 {
		aj = aj + 8
		dd = dk
		de = dj
		goto ad
	}
	E = dj
k:
	if r <= q {
		F = E
		goto d
	}
	dl = r - j
	if dl&1 != 0 {
		goto ai
	}
	bn = j
	bo = E
aj:
	if dl == 1 {
		F = bo
		goto d
	}
	an = af + bn<<2
	dn = r - bn
	do = bo
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(an)))
	if fX != 0 {
		goto al
	}
	ao = -1
am:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	dp = -1
	dq = ao ^ dp
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dq
	fY = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if fY != 0 {
		goto an
	}
	ap = dp
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	dr = ap ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dr
	ds = dr | ap&(dq|do&ao)
	dt = dn - 2
	if dt != 0 {
		an = an + 8
		dn = dt
		do = ds
		goto ak
	}
	F = ds
d:
	bp = F
l:
	if bp == 0 {
		T = 3221
		goto b
	}
	fZ = 12972656
	bq = 0
	if l1 != 0 {
		goto ap
	}
	du = bq
aq:
	if du == 0 {
		goto ar
	}
	f0 = m.G0
	f = f0 - 16
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, _consts[115]))
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if f1&4 == 0 {
		goto as
	}
at:
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s < t {
		goto au
	}
	k = t
av:
	if k <= 0 {
		as = bq
		goto aw
	}
	br = ar
	bs = aq
	dv = k
	dw = bq
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(br)))
	H = *(*int32)(unsafe.Add(a, uint32(bs)))
	dx = G ^ H
	dy = 31
	bt = (G - H ^ H | dx ^ G) >> (uint(dy) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bt
	dz = -1
	dA = bt ^ dz
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dA
	bu = (H ^ (G ^ (H - G) | dx)) >> (uint(dy) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bu
	dB = bu ^ dz
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dB
	dC = 1
	dD = dB&(bt|dw&dA) | bu&dC
	dE = 4
	dF = dv - dC
	if dF != 0 {
		br = br + dE
		bs = bs + dE
		dv = dF
		dw = dD
		goto ax
	}
	as = dD
aw:
	if s <= t {
		I = as
		goto m
	}
	dO = s - k
	if dO&1 != 0 {
		goto ay
	}
	by = as
	bz = k
az:
	if dO == 1 {
		I = by
		goto m
	}
	au = ar + bz<<2
	dR = s - bz
	dS = by
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f5 != 0 {
		goto aB
	}
	av = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	dT = -1
	dU = av ^ dT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dU
	f6 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if f6 != 0 {
		goto aD
	}
	aw = dT
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	dV = aw ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	dW = 1
	dX = dV&dW | aw&(dU&dW|dS&av)
	dY = dR - 2
	if dY != 0 {
		au = au + 8
		dR = dY
		dS = dX
		goto aA
	}
	I = dX
m:
	if t <= s {
		J = I
		goto e
	}
	dZ = t - k
	if dZ&1 != 0 {
		goto aF
	}
	bA = k
	bB = I
aG:
	if dZ == 1 {
		J = bB
		goto e
	}
	ay = aq + bA<<2
	d1 = t - bA
	d2 = bB
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if f8 != 0 {
		goto aI
	}
	az = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	d3 = -1
	d4 = az ^ d3
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d4
	f9 = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if f9 != 0 {
		goto aK
	}
	aA = d3
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	d5 = aA ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d5
	d6 = d5 | aA&(d4|d2&az)
	d7 = d1 - 2
	if d7 != 0 {
		ay = ay + 8
		d1 = d7
		d2 = d6
		goto aH
	}
	J = d6
e:
	bC = J
n:
	if bC == 0 {
		T = 3222
		goto b
	}
	ga = 12972676
	bD = 0
	if l1 != 0 {
		goto aM
	}
	d8 = bD
aN:
	if d8 == 0 {
		goto aO
	}
	gb = m.G0
	g = gb - 16
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, _consts[118]))
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if gc&4 == 0 {
		goto aP
	}
aQ:
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto aR
	}
	l = v
aS:
	if l <= 0 {
		aD = bD
		goto aT
	}
	bE = aC
	bF = aB
	d9 = l
	ea = bD
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(bE)))
	L = *(*int32)(unsafe.Add(a, uint32(bF)))
	eb = K ^ L
	ec = 31
	bG = (K - L ^ L | eb ^ K) >> (uint(ec) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bG
	ed = -1
	ee = bG ^ ed
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ee
	bH = (L ^ (K ^ (L - K) | eb)) >> (uint(ec) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bH
	ef = bH ^ ed
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ef
	eg = 1
	eh = ef&(bG|ea&ee) | bH&eg
	ei = 4
	ej = d9 - eg
	if ej != 0 {
		bE = bE + ei
		bF = bF + ei
		d9 = ej
		ea = eh
		goto aU
	}
	aD = eh
aT:
	if u <= v {
		N = aD
		goto o
	}
	es = u - l
	if es&1 != 0 {
		goto aV
	}
	bL = aD
	bM = l
aW:
	if es == 1 {
		N = bL
		goto o
	}
	aF = aC + bM<<2
	ev = u - bM
	ew = bL
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gg != 0 {
		goto aY
	}
	aG = -1
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aG
	ex = -1
	ey = aG ^ ex
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ey
	gh = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if gh != 0 {
		goto a0
	}
	aH = ex
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	ez = aH ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ez
	eA = 1
	eB = ez&eA | aH&(ey&eA|ew&aG)
	eC = ev - 2
	if eC != 0 {
		aF = aF + 8
		ev = eC
		ew = eB
		goto aX
	}
	N = eB
o:
	if v <= u {
		O = N
		goto f
	}
	eD = v - l
	if eD&1 != 0 {
		goto a2
	}
	bN = l
	bO = N
a3:
	if eD == 1 {
		O = bO
		goto f
	}
	aJ = aB + bN<<2
	eF = v - bN
	eG = bO
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if gj != 0 {
		goto a5
	}
	aK = -1
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aK
	eH = -1
	eI = aK ^ eH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eI
	gk = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if gk != 0 {
		goto a7
	}
	aL = eH
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	eJ = aL ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eJ
	eK = eJ | aL&(eI|eG&aK)
	eL = eF - 2
	if eL != 0 {
		aJ = aJ + 8
		eF = eL
		eG = eK
		goto a4
	}
	O = eK
f:
	bP = O
p:
	if bP == 0 {
		T = 3223
		goto b
	}
	gl = 12972696
	bQ = 0
	if l1 != 0 {
		goto a9
	}
	eM = bQ
ba:
	if eM == 0 {
		goto bb
	}
	gm = m.G0
	h = gm - 16
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, _consts[121]))
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if gn&4 == 0 {
		goto bc
	}
bd:
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w < x {
		goto be
	}
	n = x
bf:
	if n <= 0 {
		aO = bQ
		goto bg
	}
	bR = aN
	bS = aM
	eN = n
	eO = bQ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(bR)))
	Q = *(*int32)(unsafe.Add(a, uint32(bS)))
	eP = P ^ Q
	eQ = 31
	bT = (P - Q ^ Q | eP ^ P) >> (uint(eQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	eR = -1
	eS = bT ^ eR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eS
	bU = (Q ^ (P ^ (Q - P) | eP)) >> (uint(eQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bU
	eT = bU ^ eR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eT
	eU = 1
	eV = eT&(bT|eO&eS) | bU&eU
	eW = 4
	eX = eN - eU
	if eX != 0 {
		bR = bR + eW
		bS = bS + eW
		eN = eX
		eO = eV
		goto bh
	}
	aO = eV
bg:
	if w <= x {
		R = aO
		goto q
	}
	e6 = w - n
	if e6&1 != 0 {
		goto bi
	}
	bY = aO
	bZ = n
bj:
	if e6 == 1 {
		R = bY
		goto q
	}
	aQ = aN + bZ<<2
	e9 = w - bZ
	fa = bY
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gs != 0 {
		goto bl
	}
	aR = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aR
	fb = -1
	fc = aR ^ fb
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fc
	gt = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if gt != 0 {
		goto bn
	}
	aS = fb
bo:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aS
	fd = aS ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fd
	fe = 1
	ff = fd&fe | aS&(fc&fe|fa&aR)
	fg = e9 - 2
	if fg != 0 {
		aQ = aQ + 8
		e9 = fg
		fa = ff
		goto bk
	}
	R = ff
q:
	if x <= w {
		S = R
		goto g
	}
	fh = x - n
	if fh&1 != 0 {
		goto bp
	}
	b0 = n
	b1 = R
bq:
	if fh == 1 {
		S = b1
		goto g
	}
	aU = aM + b0<<2
	fj = x - b0
	fk = b1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if gv != 0 {
		goto bs
	}
	aV = -1
bt:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	fl = -1
	fm = aV ^ fl
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fm
	gw = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if gw != 0 {
		goto bu
	}
	aW = fl
bv:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aW
	fn = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fn
	fo = fn | aW&(fm|fk&aV)
	fp = fj - 2
	if fp != 0 {
		aU = aU + 8
		fj = fp
		fk = fo
		goto br
	}
	S = fo
g:
	b2 = S
r:
	if b2 == 0 {
		T = 3224
		goto b
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	fq = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, fq, 8634713)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	fr = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 135, fr, fr)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	fs = fq
bw:
	if c != 0 {
		goto bx
	}
s:
	m.StepsLeft = b - 1
	Fn6401(m, cb)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK == 0 {
		m.StepsLeft = b
		return fs
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = T
	m.StepsLeft = b - 1
	gA = Fn7005(m, l0, l1, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	fs = gA
	goto bw
v:
	cc = fD
	goto w
x:
	bc = base.B2i32(l1 == 0) - 0
	goto j
by:
	a5 = *(*int32)(unsafe.Add(a, _consts[111]))
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = a5 - fH
	if co != 0 {
		B = co
		goto c
	}
	cp = a5<<2 - 4
	a6 = cp + U
	cq = a5 + 1
	a7 = V + cp
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = cq - 1
	if cr <= 0 {
		goto bA
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a6)))
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	cu = 4
	if ct == cs {
		a6 = a6 - cu
		cq = cr
		a7 = a7 - cu
		goto bz
	}
	if uint32(cs) < uint32(ct) {
		goto bB
	}
	cv = -1
bC:
	B = cv
	goto c
y:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fG&4 == 0 {
		goto by
	}
	goto z
A:
	i = o
	goto B
bA:
	bc = 0
	goto j
bB:
	cv = 1
	goto bC
E:
	fI = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	if fI != 0 {
		goto bD
	}
	X = -1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	cx = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cx
	cy = 1
	a8 = cx&cy | X&W
	a9 = i + cy
	goto F
bD:
	X = 0
	goto bE
H:
	Z = 0
	goto I
J:
	aa = 0
	goto K
L:
	fL = *(*int32)(unsafe.Add(a, uint32(U+i<<2)))
	if fL != 0 {
		goto bF
	}
	ab = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	cI = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cI
	ba = i + 1
	bb = cI | ab&A
	goto M
bF:
	ab = 0
	goto bG
O:
	ad = 0
	goto P
Q:
	ae = 0
	goto R
S:
	cQ = fO
	goto T
U:
	bp = base.B2i32(l1 == 0) - 0
	goto l
bH:
	bi = *(*int32)(unsafe.Add(a, _consts[114]))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = bi - fS
	if c2 != 0 {
		F = c2
		goto d
	}
	c3 = bi<<2 - 4
	bj = c3 + af
	c4 = bi + 1
	bk = ag + c3
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = c4 - 1
	if c5 <= 0 {
		goto bJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c8 = 4
	if c7 == c6 {
		bj = bj - c8
		c4 = c5
		bk = bk - c8
		goto bI
	}
	if uint32(c6) < uint32(c7) {
		goto bK
	}
	c9 = -1
bL:
	F = c9
	goto d
V:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fR&4 == 0 {
		goto bH
	}
	goto W
X:
	j = q
	goto Y
bJ:
	bp = 0
	goto l
bK:
	c9 = 1
	goto bL
ab:
	fT = *(*int32)(unsafe.Add(a, uint32(ag+j<<2)))
	if fT != 0 {
		goto bM
	}
	ai = -1
bN:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	db = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = db
	dc = 1
	bl = db&dc | ai&ah
	bm = j + dc
	goto ac
bM:
	ai = 0
	goto bN
ae:
	ak = 0
	goto af
ag:
	al = 0
	goto ah
ai:
	fW = *(*int32)(unsafe.Add(a, uint32(af+j<<2)))
	if fW != 0 {
		goto bO
	}
	am = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	dm = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dm
	bn = j + 1
	bo = dm | am&E
	goto aj
bO:
	am = 0
	goto bP
al:
	ao = 0
	goto am
an:
	ap = 0
	goto ao
ap:
	du = fZ
	goto aq
ar:
	bC = base.B2i32(l1 == 0) - 0
	goto n
bQ:
	bv = *(*int32)(unsafe.Add(a, _consts[117]))
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = bv - f3
	if dG != 0 {
		J = dG
		goto e
	}
	dH = bv<<2 - 4
	bw = dH + aq
	dI = bv + 1
	bx = ar + dH
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = dI - 1
	if dJ <= 0 {
		goto bS
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bw)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	dM = 4
	if dL == dK {
		bw = bw - dM
		dI = dJ
		bx = bx - dM
		goto bR
	}
	if uint32(dK) < uint32(dL) {
		goto bT
	}
	dN = -1
bU:
	J = dN
	goto e
as:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f2&4 == 0 {
		goto bQ
	}
	goto at
au:
	k = s
	goto av
bS:
	bC = 0
	goto n
bT:
	dN = 1
	goto bU
ay:
	f4 = *(*int32)(unsafe.Add(a, uint32(ar+k<<2)))
	if f4 != 0 {
		goto bV
	}
	at = -1
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	dP = at ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dP
	dQ = 1
	by = dP&dQ | at&as
	bz = k + dQ
	goto az
bV:
	at = 0
	goto bW
aB:
	av = 0
	goto aC
aD:
	aw = 0
	goto aE
aF:
	f7 = *(*int32)(unsafe.Add(a, uint32(aq+k<<2)))
	if f7 != 0 {
		goto bX
	}
	ax = -1
bY:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	d0 = ax ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d0
	bA = k + 1
	bB = d0 | ax&I
	goto aG
bX:
	ax = 0
	goto bY
aI:
	az = 0
	goto aJ
aK:
	aA = 0
	goto aL
aM:
	d8 = ga
	goto aN
aO:
	bP = base.B2i32(l1 == 0) - 0
	goto p
bZ:
	bI = *(*int32)(unsafe.Add(a, _consts[120]))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ek = bI - ge
	if ek != 0 {
		O = ek
		goto f
	}
	el = bI<<2 - 4
	bJ = el + aB
	em = bI + 1
	bK = aC + el
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = em - 1
	if en <= 0 {
		goto b1
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ep = *(*int32)(unsafe.Add(a, uint32(bK)))
	eq = 4
	if ep == eo {
		bJ = bJ - eq
		em = en
		bK = bK - eq
		goto b0
	}
	if uint32(eo) < uint32(ep) {
		goto b2
	}
	er = -1
b3:
	O = er
	goto f
aP:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gd&4 == 0 {
		goto bZ
	}
	goto aQ
aR:
	l = u
	goto aS
b1:
	bP = 0
	goto p
b2:
	er = 1
	goto b3
aV:
	gf = *(*int32)(unsafe.Add(a, uint32(aC+l<<2)))
	if gf != 0 {
		goto b4
	}
	aE = -1
b5:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	et = aE ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = et
	eu = 1
	bL = et&eu | aE&aD
	bM = l + eu
	goto aW
b4:
	aE = 0
	goto b5
aY:
	aG = 0
	goto aZ
a0:
	aH = 0
	goto a1
a2:
	gi = *(*int32)(unsafe.Add(a, uint32(aB+l<<2)))
	if gi != 0 {
		goto b6
	}
	aI = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	eE = aI ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eE
	bN = l + 1
	bO = eE | aI&N
	goto a3
b6:
	aI = 0
	goto b7
a5:
	aK = 0
	goto a6
a7:
	aL = 0
	goto a8
a9:
	eM = gl
	goto ba
bb:
	b2 = base.B2i32(l1 == 0) - 0
	goto r
b8:
	bV = *(*int32)(unsafe.Add(a, _consts[123]))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eY = bV - gq
	if eY != 0 {
		S = eY
		goto g
	}
	eZ = bV<<2 - 4
	bW = eZ + aM
	e0 = bV + 1
	bX = aN + eZ
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = e0 - 1
	if e1 <= 0 {
		goto ca
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	e4 = 4
	if e3 == e2 {
		bW = bW - e4
		e0 = e1
		bX = bX - e4
		goto b9
	}
	if uint32(e2) < uint32(e3) {
		goto cb
	}
	e5 = -1
cc:
	S = e5
	goto g
bc:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gp&4 == 0 {
		goto b8
	}
	goto bd
be:
	n = w
	goto bf
ca:
	b2 = 0
	goto r
cb:
	e5 = 1
	goto cc
bi:
	gr = *(*int32)(unsafe.Add(a, uint32(aN+n<<2)))
	if gr != 0 {
		goto cd
	}
	aP = -1
ce:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
	e7 = aP ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e7
	e8 = 1
	bY = e7&e8 | aP&aO
	bZ = n + e8
	goto bj
cd:
	aP = 0
	goto ce
bl:
	aR = 0
	goto bm
bn:
	aS = 0
	goto bo
bp:
	gu = *(*int32)(unsafe.Add(a, uint32(aM+n<<2)))
	if gu != 0 {
		goto cf
	}
	aT = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	fi = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fi
	b0 = n + 1
	b1 = fi | aT&R
	goto bq
cf:
	aT = 0
	goto cg
bs:
	aV = 0
	goto bt
bu:
	aW = 0
	goto bv
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ft != 0 {
		goto ch
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fu = gC - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fu
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(gD+fu<<2)))
	if uint32(b3) <= uint32(aX) {
		goto t
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = b3 - aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4 - aY
	b5 = 1
	fv = (b4 - b5) & 15
	if aY&b5 == 0 {
		b7 = aY
		b8 = fv
		goto u
	}
	b6 = 1
	fw = aY - b6
	if b4&15 != b6 {
		b7 = fw
		b8 = fv - b6
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gF
	b7 = fw
	b8 = 15
u:
	if b3 == aX+b5 {
		goto t
	}
	fx = b7
	b9 = b8
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 == 0 {
		goto cj
	}
	ca = b9 - 1
ck:
	if ca != 0 {
		goto cl
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gJ
	fy = 15
cm:
	fz = fx - 2
	if fz != 0 {
		fx = fz
		b9 = fy
		goto ci
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aX
	goto s
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ft - 1
	goto s
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gH
	ca = 15
	goto ck
cl:
	fy = ca - 1
	goto cm
}
func Fn6960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, ag, g, ah, i, j, k, ai, E, aj, l, h, F, G, H, n int32
	var I, J, o, p, K, L, q, r, N, s, t, O, u, v, P, Q int32
	var R, S, T, U, V, W, ak, w, X, Y, x, Z, y, z, aa, A int32
	var B, ab, C, D, ac, ad, f, al, am, an, ao, ap, e, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, ae, aC, af, d int32
	c = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ah != c {
		d = c
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = j - 1
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if ai&4 != 0 {
		goto d
	}
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(ak+k<<2)))
	X = 0
	Y = 16
	x = int32(uint32(w) >> (uint(Y) % 32))
	if x != 0 {
		goto f
	}
	Z = X
g:
	if x != 0 {
		goto h
	}
	y = w
i:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto j
	}
	aa = 0
k:
	if z != 0 {
		goto l
	}
	A = y
m:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto n
	}
	ab = 0
o:
	if B != 0 {
		goto p
	}
	C = A
q:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto r
	}
	ac = 0
s:
	if D != 0 {
		goto t
	}
	ad = C
u:
	f = k<<5 | base.B2i32(w != X) | Z | aa | ab | ac + base.B2i32(1 < uint32(ad))
c:
	al = base.I32_div_s(f, int32(8))
	m.StepsLeft = a - 1
	am = Fn6667(m, l0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn6668(m, l0, 2, 1)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		d = c
		goto a
	}
	e = al + 1
	if 65535 < uint32(e) {
		d = c
		goto a
	}
	if 2040 <= f {
		goto v
	}
	if 1016 <= f {
		goto w
	}
x:
	m.StepsLeft = a - 1
	aw = Fn6668(m, l0, base.I64_extend_i32_u(e), 1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		d = c
		goto a
	}
y:
	m.StepsLeft = a - 1
	ay = Fn6657(m, l0, e, g+12)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn6660(m, l0)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		d = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if ae != 0 {
		goto z
	}
A:
	d = 1
a:
	m.G0 = g + 16
	m.StepsLeft = a
	return d
d:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 < E {
		goto B
	}
	V = i
C:
	if j != 0 {
		goto D
	}
	W = 0
E:
	f = W
	goto c
B:
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = aj
	h = k
	F = i
	G = E
	H = i
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto G
	}
	n = -1
H:
	I = 0
	J = 16
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	p = int32(uint32(o) >> (uint(J) % 32))
	if p != 0 {
		goto I
	}
	K = I
J:
	L = 0
	if p != 0 {
		goto K
	}
	q = o
L:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto M
	}
	N = L
N:
	if r != 0 {
		goto O
	}
	s = q
P:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto Q
	}
	O = 0
R:
	if t != 0 {
		goto S
	}
	u = s
T:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto U
	}
	P = 0
V:
	if v != 0 {
		goto W
	}
	Q = u
X:
	if h != 0 {
		goto Y
	}
	R = K | base.B2i32(o != L) | N | O | P + base.B2i32(1 < uint32(Q))
Z:
	S = (n^-1)&32 + F + R
	T = 1
	U = G - T
	if U != 0 {
		l = l + 4
		h = h - T
		F = S
		G = U
		H = n
		goto F
	}
	V = S
	goto C
G:
	n = H
	goto H
I:
	K = J
	goto J
K:
	q = p
	goto L
M:
	N = 8
	goto N
O:
	s = r
	goto P
Q:
	O = 4
	goto R
S:
	u = t
	goto T
U:
	P = 2
	goto V
W:
	Q = v
	goto X
Y:
	R = I
	goto Z
D:
	W = V
	goto E
e:
	f = 0
	goto c
f:
	Z = Y
	goto g
h:
	y = x
	goto i
j:
	aa = 8
	goto k
l:
	A = z
	goto m
n:
	ab = 4
	goto o
p:
	C = B
	goto q
r:
	ac = 2
	goto s
t:
	ad = D
	goto u
b:
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	aq = Fn6668(m, l0, 130, 1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn6668(m, l0, base.I64_extend_i32_u(e), 2)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto y
	}
	d = c
	goto a
w:
	m.StepsLeft = a - 1
	au = Fn6668(m, l0, 129, 1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		d = c
		goto a
	}
	goto x
z:
	if e < 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	aC = Fn6479(m, l1, ae, e, 0, 1)
	b = m.M
	a = m.StepsLeft
	af = aC
ab:
	if af != e {
		d = c
		goto a
	}
	goto A
aa:
	af = -1
	goto ab
}
func Fn7171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, c, e, k, f, l, n, o, p, q, r, s, i, t, u int32
	var v, g int32
	var h int64
	d = 0
	j = m.G0
	c = j - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	h = 0
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	if l0 == d {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	f = k
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if f != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8548353)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 59, 101, 8830219, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = d
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return g
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if p != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8548353)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 59, 786693, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	goto c
e:
	f = -1
	goto f
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	u = Fn7172(m, c+8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = base.B2i32(0 < u)
	goto c
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q != 0 {
		goto i
	}
	goto d
	goto d
}
func Fn7333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, l, h, n, o, e, p, q, i, r, j, k, s, t int32
	var d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = 1
	switch l1 - f {
	case 0:
		goto b
	case 1:
		goto e
	case 2:
		goto c
	case 3, 4, 5, 6, 7, 8:
		goto d
	case 9:
		goto f
	case 10, 11:
		d = f
		goto a
	default:
	}
	switch l1 - 128 {
	case 0:
		goto b
	default:
	case 5:
		goto c
	}
d:
	d = 0
a:
	m.StepsLeft = a
	return d
f:
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j != 0 {
		d = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if k == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn6299(m, k, 10, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = a
	return s
c:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a
	return r
b:
	e = 0
	if l2 < e {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	i = p + q
	if i < l2 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i - l2
	m.StepsLeft = a
	return 1
e:
	g = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g < l {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if h == 0 {
		d = 1
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6299(m, h, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
g:
	m.StepsLeft = a
	return 0
}
func Fn7398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, u, v, w, x, c, e, y, z, n, g, o, A, B, C int32
	var D, p, j, E, q, k, r, s, h, F, l, t, G, f int32
	d = 0
	if l0 == d {
		f = d
		goto a
	}
	switch l1 + 1 {
	case 0:
		goto e
	default:
		c = l1
	case 4:
		goto f
	}
b:
	e = -588
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[124])))
	if y == c {
		goto h
	}
i:
	s = e + 12
	if s != 0 {
		e = s
		goto g
	}
	f = d
a:
	m.StepsLeft = a
	return f
c:
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = G | t
	f = 1
	goto a
e:
	m.StepsLeft = a - 1
	x = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	c = x
	goto b
f:
	i = 3
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 68 {
		c = i
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if v != 73 {
		c = i
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if w != 82 {
		c = i
		goto b
	}
	t = 10502
	goto c
j:
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[125])))
	if base.B2i32(h == 0)|h&65536 != 0 {
		f = d
		goto a
	}
	if uint32(h) <= 30 {
		goto k
	}
	l = 0
l:
	if l == 0 {
		f = d
		goto a
	}
	t = l
	goto c
h:
	z = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[126])))
	n = 0
	if c == n {
		goto m
	}
	g = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = z + g
	A = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	B = Fn6252(m, A)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*int8)(unsafe.Add(b, uint32(l0+g))))
	m.StepsLeft = a - 1
	D = Fn6252(m, C)
	b = m.M
	a = m.StepsLeft
	p = B - D
	if p != 0 {
		k = p
		goto d
	}
	j = 0
	E = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if E == j {
		k = j
		goto d
	}
	q = g + 1
	if uint32(q) < uint32(c) {
		g = q
		goto n
	}
	k = j
d:
	r = k
o:
	if r == 0 {
		goto j
	}
	goto i
m:
	r = 0
	goto o
k:
	F = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[127])))
	l = F
	goto l
}
func Fn7435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, e, l, y, z, n, A, c, o, B, g, p, q, d, h int32
	var C, D, E, i, r, s, j, F, t, G, H, I, u, v, J, w int32
	var K, L, N, O, P, Q, R, S, T, k int32
	f = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	l = f
f:
	if l == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	g = B
i:
	p = 0
	if p < g {
		goto j
	}
	q = p
k:
	d = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == q {
		goto b
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(d < h) != 0 {
		i = h
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if C <= d {
		i = 0
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+d<<2)))
	i = E
c:
	r = d + 1
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	j = *(*int32)(unsafe.Add(b, uint32(s)+12))
	F = *(*int32)(unsafe.Add(b, uint32(o)+12))
	t = j - F
	if t != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(s)+16))
	H = *(*int32)(unsafe.Add(b, uint32(o)+16))
	m.StepsLeft = a - 1
	I = Fn17657(m, G, H, j)
	b = m.M
	a = m.StepsLeft
	u = I
o:
	v = u
p:
	if v != 0 {
		d = r
		goto l
	}
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, w, 8514288)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	N = Fn6538(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn6530(m, N)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = P
	m.StepsLeft = a - 1
	Fn11704(m, 11, 140, 8502959, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = w
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return k
e:
	l = l0
	goto f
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
	Fn11703(m, 8986334, 0, 8514288)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, n, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	S = Fn7434(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
	goto d
h:
	g = -1
	goto i
j:
	q = g
	goto k
m:
	u = t
	goto o
n:
	v = 0
	goto p
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, e, x, y, n, z, c, g, A, B, h, o, p, d, i int32
	var C, D, E, j, q, r, k, F, s, G, H, I, t, u, J, v int32
	var K, L, N, O, P, Q, l int32
	f = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	if l0 == f {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6528(m, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, v, 8821511)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn6530(m, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = L
	m.StepsLeft = a - 1
	Fn11704(m, 11, 140, 8502959, e)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = v
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return l
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8821511)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, n, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = f
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	P = Fn7437(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = P
	goto c
f:
	if c == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	h = B
i:
	o = 0
	if o < h {
		goto j
	}
	p = o
k:
	d = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == p {
		goto b
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(d < i) != 0 {
		j = i
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if C <= d {
		j = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+d<<2)))
	j = E
d:
	q = d + 1
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	k = *(*int32)(unsafe.Add(b, uint32(r)+12))
	F = *(*int32)(unsafe.Add(b, uint32(g)+12))
	s = k - F
	if s != 0 {
		goto m
	}
	if k == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(r)+16))
	H = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	I = Fn17657(m, G, H, k)
	b = m.M
	a = m.StepsLeft
	t = I
o:
	u = t
p:
	if u != 0 {
		d = q
		goto l
	}
	if q == 0 {
		goto b
	}
	goto g
h:
	h = -1
	goto i
j:
	p = h
	goto k
m:
	t = s
	goto o
n:
	u = 0
	goto p
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, d, s, e, f, t, c, i, u, v, w, g, l, x, j int32
	var n, y, z, A, o, B, C, D, E, p, F, G, q, H, I, k int32
	_ = D
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if l2 == h {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = s
e:
	m.StepsLeft = a - 1
	f = Fn6221(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8819054)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524303, q, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6219(m, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
d:
	e = -1
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	if 0 < e {
		goto g
	}
h:
	k = f
	goto b
g:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(c < i) != 0 {
		g = i
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if u <= c {
		g = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+c<<2)))
	g = w
c:
	l = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if l == 0 {
		goto j
	}
	j = l
k:
	m.StepsLeft = a - 1
	n = Fn6532(m, j, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	D = Fn6231(m, f, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = c + 1
	if e != p {
		c = p
		goto i
	}
	goto h
j:
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	j = x
	goto k
l:
	m.StepsLeft = a - 1
	Fn6234(m, f, 3474)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, o, 8819054)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	m.StepsLeft = a - 1
	Fn11704(m, 34, 110, 8514042, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = o
	goto b
}
func Fn7586(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, s, k, e, f, t, u, v, d, g, l, w, x int32
	var n, o, p, y, z, q, A, r, B, C, D, E, F, G, H, I int32
	var J int32
	_ = w
	h = 0
	if l0 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = i - j
	if j < i {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	k = s
f:
	if 0 < k {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn6219(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6234(m, C, 3550)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6247(m, 4, l0, l0 - -64)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn7545(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn11720(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
e:
	k = -1
	goto f
g:
	e = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(e < f) != 0 {
		d = f
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if t <= e {
		d = 0
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u+e<<2)))
	d = v
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if l != 0 {
		goto j
	}
	o = g
k:
	p = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = e + 1
	if c == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	r = A
m:
	if q < r {
		e = q
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	w = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if n == 0 {
		goto b
	}
	o = n
	goto k
a:
	m.StepsLeft = a
	return
l:
	r = -1
	goto m
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, i, d, c, j, k, g, l, n, o, p, q, h, r, s int32
	var t int32
	e = 0
	if l0|l1 == e {
		goto c
	}
	if l1 == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn6511(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn11707(m, 16, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	if g == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l0 == 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
i:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6518(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6518(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8413956)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524303, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = 16
	goto g
h:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto j
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, p, g, h, q, r, s, t, u, v, w, x, y, z, e int32
	var A, B, i, d, C, j, k, l, n, D, o, E int32
	f = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	c = Fn11707(m, 8, 8986334, 0)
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
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if c == g {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn7589(m, l1, 1, f, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 1 {
		goto f
	}
	o = h
g:
	m.StepsLeft = a - 1
	Fn7587(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
e:
	m.StepsLeft = a
	return -1
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, r)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	w = Fn7627(m, l1, v, -1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = y
	m.StepsLeft = a - 1
	Fn7587(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	e = Fn7593(m, l1, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn7628(m, l1, i, e, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		goto i
	}
	n = i
j:
	m.StepsLeft = a - 1
	Fn7649(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = n
	goto g
h:
	m.StepsLeft = a - 1
	Fn7587(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
i:
	j = 1
	k = *(*int32)(unsafe.Add(b, uint32(d)+112))
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = k + j
	if 0 < k {
		goto k
	}
	l = -1
l:
	n = l
	goto j
k:
	l = j
	goto l
}
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, i, d, j, f, g, e, h, k, l, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if i&2 == 0 {
		return 0
	}
c:
	d = a & 2
	if l2 != 0 {
		goto d
	}
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if k&136 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	if d == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if j&4 == 0 {
		return 0
	}
e:
	f = 1
	if a&f != 0 {
		goto f
	}
	g = 8256
	if base.B2i32(a&g == g)|d != 0 {
		c = f
		goto a
	}
	e = 0
	if a&8 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if h&7 == 0 {
		c = e
		goto a
	}
	return int32(uint32(h)>>2) & 1
f:
	return int32(uint32(a)>>4) & 1
b:
	if a&8 == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if l&128 == 0 {
		return 0
	}
g:
	c = 1
	goto a
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, i, e, j, f, g, d, h, k, l, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if i&17 == 0 {
		return 0
	}
c:
	if l2 != 0 {
		goto d
	}
	if a&8 == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if k&64 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	e = a & 2
	if e == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if j&4 == 0 {
		return 0
	}
e:
	f = 1
	if a&f != 0 {
		goto f
	}
	g = 8256
	if base.B2i32(a&g == g)|e != 0 {
		c = f
		goto a
	}
	d = 0
	if a&8 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if h&7 == 0 {
		c = d
		goto a
	}
	return int32(uint32(h)>>2) & 1
f:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if l&168 == 0 {
		return 0
	}
g:
	c = 1
	goto a
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, n, f, o, h, p, d, q, i, r, s, j, t, k, u int32
	var l, c int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	g = e & 2
	if l2 != 0 {
		goto c
	}
	d = 0
	if g == d {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if q&134 != 128 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn7423(m, l1, 83)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if i < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	j = Fn7405(m, s, i)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = base.B2i32(0 < t)
f:
	if k == 0 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+132)))
	if u&4 == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+140))
	if l&8 == 0 {
		c = d
		goto a
	}
	c = base.B2i32(l&257 == 0)
a:
	m.StepsLeft = a
	return c
c:
	if g == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&4 == 0 {
		m.StepsLeft = a
		return 0
	}
g:
	if e&1 != 0 {
		goto h
	}
	f = 8256
	o = base.B2i32(e&f == f)
	if e&f == f {
		goto i
	}
	h = 4
j:
	if g|o != 0 {
		c = h
		goto a
	}
	if e&8 == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if p&7 == 0 {
		goto b
	}
	m.StepsLeft = a
	return 5
h:
	m.StepsLeft = a
	return int32(uint32(e)>>4) & 1
i:
	h = 3
	goto j
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	k = 0
	goto f
}
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, c, f, o, i, p, j, d, q, r, s, t, k, u, v int32
	var g, w, x, y, z, A, B, C, D, l, E, F, e int32
	h = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if f == h {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	i = o
d:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = p
f:
	m.StepsLeft = b - 1
	d = Fn8376(m, i, l3, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn7919(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	g = Fn7921(m, d, c+12, c+8, l4, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < g {
		goto i
	}
	m.StepsLeft = b - 1
	Fn8375(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto b
	}
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11710(m, E, 8986334, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = l
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	i = 0
	goto d
e:
	j = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	e = -1
	goto b
h:
	m.StepsLeft = b - 1
	Fn8375(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = -1
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11712(m, x, y, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	Fn8375(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 1
	goto b
}
func Fn8069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, c, w, l, h, n, x, o, p, d, i, y, z, A, B int32
	var C, D, E, F, G, q, j, r, H, s, t, f, I, u, J, k int32
	var g int32
	e = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	if l1 == e {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	h = l1
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn17663(m, 8666157, n)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	o = h + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		h = o
		n = p
		goto f
	}
c:
	d = 0
h:
	if d != 0 {
		goto i
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	j = l1
	r = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn17663(m, 8566302, r)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto l
	}
	s = j + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		j = s
		r = t
		goto k
	}
d:
	f = 0
m:
	if f == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if I != 4 {
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if u == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	J = Fn6276(m, u, 8805014)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(J == 0)
o:
	if k == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = k
a:
	g = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
g:
	d = h
	goto h
i:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if y == i {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn6694(m, d, c+12, 0, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto p
	}
	if A == 0 {
		g = e
		goto b
	}
e:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11712(m, C, D, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = F
		G = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = G
		goto j
	}
p:
	m.StepsLeft = a
	return 0
l:
	f = j
	goto m
n:
	k = 0
	goto o
}
func Fn8077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, f, p, g, h, q, c, r, e, s, t, u, v, i, w int32
	var x, y, j, z, A, B, C, k, l, D, E, d int32
	m.StepsLeft = a - 1
	n = Fn8067(m, l2, base.B2i32(l1 == 8192))
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn8068(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l1
	m.StepsLeft = a - 1
	D = Fn8069(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	m.StepsLeft = a - 1
	c = Fn6397(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	e = 0
	if base.B2i32(g == e)|base.B2i32(h == e) == e {
		goto h
	}
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483922)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 203, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6401(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6401(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	z = Fn8067(m, l3, base.B2i32(l1 == 4096))
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = j
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8082(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	*(*int32)(unsafe.Add(b, uint32(l3)+32)) = l + 1
	if base.B2i32(k < l) == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l3
	goto f
h:
	m.StepsLeft = a - 1
	s = Fn8031(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn8107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, n, d, o, p, q, e, f, r, g, h, s, t int32
	var i, u, v, w int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if k != 12978404 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	c = Fn7270(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l1&4 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = t
	if l1&3 != 0 {
		goto b
	}
d:
	i = 84
	m.StepsLeft = a - 1
	u = Fn6245(m, 7, c+i, l0+i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn7271(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
f:
	d = 8
	m.StepsLeft = a - 1
	o = Fn7164(m, c+d, l0+d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = q
	if l1&2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn6470(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = f
	if f == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn6470(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = h
	if h == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, f, p, i, q, r, j, s, t, e, u, v, w, x, y int32
	var k, z, g, A, B, C, D, h, E, F, G, l, H, I, d, J int32
	var n int32
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	f = Fn7205(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = i
	if f == i {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)+48))
	m.StepsLeft = a - 1
	e = Fn6397(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	n = c
e:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8760028)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 224, j, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(f)+16))
	w = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	y = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if y != 2 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn8036(m, w, v, k, g, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	h = *(*int32)(unsafe.Add(b, uint32(D)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E != 113 {
		d = c
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if F != 120 {
		goto f
	}
	l = k
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = l
	m.StepsLeft = a - 1
	H = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
b:
	m.StepsLeft = a - 1
	Fn6401(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = d
	goto e
f:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if G != 121 {
		d = c
		goto b
	}
	l = g
	goto g
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, g, o, p, q, h, r, s, i, t, j, e, u, v int32
	var w, k, x, l, y, f int32
	_ = v
	d = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	g = Fn6565(m, c+16, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	m.StepsLeft = a - 1
	q = Fn6465(m, p)
	b = m.M
	a = m.StepsLeft
	h = base.I32_div_s(q+7, int32(8))
	if h-11 < g {
		goto c
	}
	j = h + 1
	m.StepsLeft = a - 1
	e = Fn11706(m, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	v = Fn6565(m, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn7821(m, g, e, l2, l4, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < k {
		goto d
	}
	l = d
e:
	m.StepsLeft = a - 1
	Fn11712(m, e, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = l
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8812302)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 112, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	l = 1
	goto e
}
func Fn8306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, n, o, d, g, h, p, q, i, j, r, s, t, u, k int32
	var v, l, w, x, f int32
	e = 0
	m.StepsLeft = b - 1
	c = Fn11707(m, 32, 8986334, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	o = 511
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(o)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	f = 1
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	h = Fn8022(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		f = e
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	j = Fn8083(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if j == 0 {
		f = e
		goto b
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	l = Fn6268(m, k, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	if l != 0 {
		goto h
	}
	f = e
	goto b
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, e, c, l, n, o, p, q, r, h, s, t, u, g, v int32
	var w, x, i, y, z, A, B, C, D, E, F, j, G, d int32
	f = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if l == 1 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if q != r {
		d = f
		goto a
	}
	h = e + 12
	m.StepsLeft = b - 1
	s = Fn8313(m, l0, 0, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		d = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	g = Fn11706(m, u, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if g == 0 {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn8313(m, l0, g, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != 0 {
		goto e
	}
	j = f
f:
	m.StepsLeft = b - 1
	Fn11712(m, g, i, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = j
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	n = Fn8313(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = n
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	d = 1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	E = Fn8296(m, l1, y, g, i, z, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	j = base.B2i32(E != 0)
	goto f
}
func Fn8430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, j, c, g, u, v, w, h, x, y, k, z, l, n, A int32
	var o, p, e, B, C, q, D, i, E, r, F, s, G, f int32
	d = 0
	if l0 == d {
		goto h
	}
	if l1 == 0 {
		f = d
		goto b
	}
	if l2&4 == 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = t
j:
	if j <= 0 {
		goto c
	}
	c = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(c < g) != 0 {
		h = g
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u <= c {
		h = 0
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+c<<2)))
	h = w
e:
	m.StepsLeft = a - 1
	x = Fn8428(m, h, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto l
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, r, 8428505)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, i, s, s)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = r
	goto b
h:
	i = 786690
	goto d
c:
	if l2&8 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn7619(m, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	m.StepsLeft = a
	return base.B2i32(0 < n)
i:
	j = -1
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	k = c + 1
	if l0 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = z
n:
	if k < l {
		c = k
		goto k
	}
	goto c
m:
	l = -1
	goto n
f:
	o = l2 & 1
	if o != 0 {
		goto o
	}
g:
	e = 1
	m.StepsLeft = a - 1
	B = Fn6225(m, l0, l1, int32(uint32(l2)>>(uint(e)%32))&e-e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		f = e
		goto b
	}
	q = 524303
	if o == 0 {
		i = q
		goto d
	}
	m.StepsLeft = a - 1
	Fn7772(m, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = q
	goto d
o:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	*(*int32)(unsafe.Add(b, uint32(l1)+112)) = p + 1
	if base.B2i32(0 < p) == 0 {
		f = d
		goto b
	}
	goto g
	goto g
}
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, d, e, k, l, f, g, n, o, h, p, i, q, b int32
	j = m.G0
	d = j - 96
	m.G0 = d
	e = 57
	if l0 == 0 {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn8208(m, l0, 8824340)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		b = e
		goto a
	}
	f = 58
	g = d + 16
	m.StepsLeft = a - 1
	n = Fn8212(m, l0, g, d+12)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6539(m, g)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h != 415 {
		goto d
	}
	if base.B2i32(l1 == 794)|base.B2i32(l1 == -1) == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+2)))
	if q&1 != 0 {
		goto c
	}
	b = 60
a:
	m.G0 = d + 96
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
c:
	b = 0
	goto a
f:
	*(*int32)(unsafe.Add(c, uint32(l2))) = i & -65537
	goto c
d:
	if h != 715 {
		b = f
		goto a
	}
	if base.B2i32(l1 == 795)|base.B2i32(l1 == -1) == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(c, uint32(l2)))
	if i&131072 != 0 {
		goto f
	}
	b = 60
	goto a
g:
	b = 59
	goto a
e:
	b = 59
	goto a
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, q, r, b, i, A, B, e, d, f, s, t, u, v, j, k int32
	var l, n, w, x, y, o, z, p, g int32
	h = 0
	if l1 != l3 {
		g = h
		goto a
	}
	q = l0 + l1
	r = l1 + l2
	b = -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = l1 + b
	if i == -1 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(c, uint32(b+q))))
	if A != 64 {
		goto e
	}
f:
	if b != 0 {
		goto g
	}
h:
	if i != 0 {
		j = i
		goto i
	}
d:
	j = l1
i:
	k = 0
	if j == k {
		p = k
		goto b
	}
	l = l0
	n = l2
	w = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if x == y {
		goto k
	}
	p = x - y
b:
	g = base.B2i32(p == 0)
a:
	m.StepsLeft = a
	return g
e:
	B = int32(*(*uint8)(unsafe.Add(c, uint32(b+r))))
	if B != 64 {
		b = b - 1
		goto c
	}
	goto f
g:
	e = b
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(e+q))))
	if d == 0 {
		g = h
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e+r))))
	if uint32((f-65)&255) < 26 {
		goto m
	}
	s = f
n:
	t = 255
	if uint32((d-65)&t) < 26 {
		goto o
	}
	u = d
p:
	if base.B2i32(f != d)&base.B2i32(s&t != u) != 0 {
		g = h
		goto a
	}
	v = e + 1
	if v != 0 {
		e = v
		goto l
	}
	goto h
m:
	s = f | 32
	goto n
o:
	u = d | 32
	goto p
k:
	o = 1
	z = w - o
	if z != 0 {
		l = l + o
		n = n + o
		w = z
		goto j
	}
	p = k
	goto b
}
func Fn8535(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, b, f, c, g, k, l, i, n, j, d int32
	h = 0
	if l0 == h {
		c = h
		goto a
	}
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b <= 649 {
		goto j
	}
	switch b - 650 {
	case 0, 3:
		goto c
	case 1, 4:
		goto d
	case 2, 5:
		goto e
	case 6, 7:
		goto f
	case 8, 9:
		goto g
	default:
		c = b
	}
a:
	m.StepsLeft = a - 1
	g = Fn6528(m, c)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	if g == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(e, uint32(g)+16))
	i = l
l:
	m.StepsLeft = a - 1
	Fn6518(m, g)
	e = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if i != 0 {
		goto m
	}
	j = 0
n:
	d = j
b:
	m.StepsLeft = a
	return d
g:
	m.StepsLeft = a
	return 61
o:
	if b == 166 {
		d = f
		goto b
	}
	c = b
	goto a
f:
	m.StepsLeft = a
	return 30
e:
	m.StepsLeft = a
	return 429
d:
	m.StepsLeft = a
	return 425
c:
	m.StepsLeft = a
	return 421
i:
	m.StepsLeft = a
	return 5
j:
	f = 37
	if b <= 96 {
		goto p
	}
	switch b - 421 {
	case 0:
		goto c
	case 1, 2, 3, 5, 6, 7:
		c = b
		goto a
	case 4:
		goto d
	case 8:
		goto e
	default:
	}
	switch b - 97 {
	case 0:
		goto i
	case 1:
		d = f
		goto b
	default:
		goto o
	}
p:
	switch b - 30 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		c = b
		goto a
	case 7:
		d = f
		goto b
	default:
	}
	if b == 5 {
		goto i
	}
	if b != 61 {
		c = b
		goto a
	}
	goto g
h:
	m.StepsLeft = a
	return 0
k:
	i = 0
	goto l
m:
	j = c
	goto n
}
func Fn8643(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, e, n, o, f, p, q, r, s, g, t int32
	var u, v, w, h, x, y int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 124, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn11718(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = 1
	f = *(*int32)(unsafe.Add(b, _consts[128]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = p & -1025
	m.StepsLeft = a - 1
	q = Fn6244(m, 9, c, c+80)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn8644(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8554120)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = *(*int32)(unsafe.Add(b, uint32(s)+28))
	if g == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8554120)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 786693, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn8644(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	_ = g
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn6247(m, 9, l0, l0+80)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	m.StepsLeft = a - 1
	Fn11720(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6468(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn6468(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn6466(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn6466(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn6466(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn6466(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6466(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn6466(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn8673(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn6234(m, E, 3721)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn7813(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	Fn7813(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, g, p, q, r, d, h, f, s, i, t, u int32
	var e int32
	var j, v, w int64
	k = m.G0
	c = k - 80
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8599749)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b - 1
	q = Fn8381(m, l0, 8827205)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	d = c + 32
	if l1|l2 != 0 {
		goto g
	}
	h = 8986334
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8599815
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	v = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	m.StepsLeft = b - 1
	i = Fn8385(m, l0, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i <= 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn11710(m, l1, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 1
	goto b
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&6 != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	e = -1
	goto b
g:
	h = l1
	goto h
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, f, l, n, o, p, g, q, r, h, s, t, u int32
	var i, v, w, x, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 3 {
		d = -2
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)+72))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 672
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	l = Fn7866(m, e, c+8, c+4, c, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8594496)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 786691, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = x
	d = 2
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o < 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p == 1 {
		goto f
	}
	g = 139
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8592392)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, g, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
g:
	g = 150
	goto h
}
func Fn8763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, l, n, o, d, q, r, s, t, u, v, w, x int32
	var y, g, z, A, p, h, B, C, D, E, e, F, i int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(b, uint32(f)+8))
	k = *(*int32)(unsafe.Add(b, uint32(f)+64))
	l = *(*int32)(unsafe.Add(b, uint32(f)+68))
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if base.B2i32(n == c)|(base.B2i32(j == c)|base.B2i32(o == c)) != 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7024(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	r = Fn7029(m, d, 8546494, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7029(m, d, 8541679, o)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn7029(m, d, 8630449, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		e = c
		goto b
	}
	if k != 0 {
		goto d
	}
	g = 4
e:
	if l != 0 {
		goto f
	}
	p = g
g:
	m.StepsLeft = a - 1
	h = Fn7034(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	C = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6855(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = C
b:
	m.StepsLeft = a - 1
	Fn7025(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = e
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	x = Fn7029(m, d, 8762959, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		goto b
	}
	g = 6
	goto e
f:
	m.StepsLeft = a - 1
	z = Fn7029(m, d, 8415061, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = c
		goto b
	}
	p = g | 1
	goto g
}
func Fn8823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, e, i, u, v, j, w, f, k, l, x, g, y, n, o int32
	var z, h, p, A, q, B, r, C, D, E, F, s, d int32
	c = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	i = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if i == c {
		goto c
	}
	h = i
d:
	if 8388607 < uint32(h) {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if uint32(p-256) < 4294967041 {
		d = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	r = l0
f:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	D = Fn6355(m, r, h<<8+p, C, l1, e+12)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if D != 0 {
		goto g
	}
	s = 0
h:
	d = s
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	u = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if u == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn8804(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	k = 58
	m.StepsLeft = a - 1
	l = Fn17662(m, f, k)
	b = m.M
	a = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if x == k {
		goto i
	}
	g = 0
j:
	if g == 0 {
		goto k
	}
	n = g - f
l:
	if j == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8808(m, j, f, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if o == 0 {
		d = c
		goto a
	}
	h = o
	goto d
b:
	m.StepsLeft = a
	return 0
i:
	g = l
	goto j
k:
	m.StepsLeft = a - 1
	y = Fn17670(m, f)
	b = m.M
	a = m.StepsLeft
	n = y
	goto l
e:
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	q = Fn11516(m, A, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if q == 0 {
		d = c
		goto a
	}
	r = q
	goto f
g:
	s = F
	goto h
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, k, w, l, n, c, x, y, d, o, g, p, z, q, r int32
	var e, A, B, h, i, C, D, E, F, G, s, H, t, u, v, I int32
	var J, K, L int32
	if l2 != 0 {
		d = l2
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	f = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn17663(m, 8761431, k)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto h
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto g
	}
c:
	c = 0
i:
	if c == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != 4 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = y
b:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	g = l1
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8496297, p)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto m
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto l
	}
d:
	e = 0
n:
	if e != 0 {
		goto o
	}
	h = 0
p:
	if d != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u != 0 {
		v = u
		goto e
	}
	m.StepsLeft = a
	return 1
h:
	c = f
	goto i
j:
	d = 0
	goto b
k:
	m.StepsLeft = a
	return 0
m:
	e = g
	goto n
o:
	A = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if A == 4 {
		B = *(*int32)(unsafe.Add(b, uint32(e)+8))
		h = B
		goto p
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	I = Fn8851(m, v, l1, 0, l3, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6985(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto f
q:
	m.StepsLeft = a - 1
	i = Fn8615(m, l4, d, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6985(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		goto s
	}
	s = 0
t:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	m.StepsLeft = a - 1
	Fn6726(m, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 0 {
		goto f
	}
	v = t
	goto e
a:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a - 1
	F = Fn8618(m, i)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = F
	goto t
r:
	m.StepsLeft = a
	return 1
}
func Fn8914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, f, g, i, s, t, u, j, d, k, l, n, o int32
	var p, h, v, w, x, y, z int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto b
	}
	o = l1
	p = l2
	h = l3
c:
	if h != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = l1
	f = l2
	g = l3
	i = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8898(m, f, e, 1073741824, s, l0+32, c+8, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j
	d = 1073741824
	k = e + d
	l = f + d
	n = g - d
	if g < d {
		e = k
		f = l
		g = n
		i = j
		goto f
	}
	o = k
	p = l
	h = n
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8898(m, p, o, h, w, l0+32, c+12, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = z
	goto e
}
func Fn8995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, f, s, t int32
	var u, v, w, x, y, c int32
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+788)) = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	h = g&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(h)
	if l3 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	x = Fn9006(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	m.StepsLeft = a
	return c
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if i != l4 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	n = Fn8879(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+776)) = 1
	goto d
g:
	if !(uint32(l4-16) <= 4294967280) {
		*(*int32)(unsafe.Add(b, uint32(l0)+64)) = l4
		goto h
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444889)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 109, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if p != l2 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto b
	}
	goto f
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444889)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, i, j, k, l, f, g, n, o, p, h, q, r, s, t int32
	var u, v, w, x, y, d int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	i = e&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(i)
	if l3 != 0 {
		goto d
	}
	if e&4 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 2
	if uint32(f) < uint32(l-f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, g)
b:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	x = Fn8863(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	j = Fn8879(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	d = c
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if n != l2 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	w = v | 8
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(w)
	goto f
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444263)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, h, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, g, aC, e, o, p, q, H, aD, r, c, aE, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, s, t, V, h, u, W, X, Y int32
	var Z, v, w, x, aF, aG, aH, i, aa, ab, j, ac, ad, ae, af, ag int32
	var k, f, ah, aI, y, d, aJ, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, z, A, av, l, B, aw, ax, ay, az, C, D, E int32
	var aK, aL, aM, n, F, aA, G, aN int32
	aB = m.G0
	g = aB - 16
	m.G0 = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		o = l1
		p = l2
		q = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			H = g + 12
			aD = m.G0
			r = 16
			c = aD - r
			m.G0 = c
			aE = *(*int32)(unsafe.Add(a, uint32(H)))
			I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(I)
			J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
			R = 8
			S = 24
			T = L | K<<(uint(R)%32) | J<<(uint(r)%32) | I<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
			U = Q | P<<(uint(R)%32) | O<<(uint(r)%32) | N<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(c))) = U
			s = p
			t = o
			V = 1073741824
			h = aE & 7
			u = 0
			W = T
			X = U
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					m.StepsLeft = b - 1
					Fn9242(m, c, l0+128, l0+256, l0+384)
					a = m.M
					b = m.StepsLeft
					Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
					Z = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
					v = u + 1
					w = Y
					x = Z
				} else {
					v = u
					w = W
					x = X
				}
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aH = aF ^ aG
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aH)
				i = 1
				aa = (h + i) & 7
				ab = V - i
				if ab != 0 {
					s = s + i
					t = t + i
					V = ab
					h = aa
					u = v
					W = w
					X = x
					continue
				}
				break
				break
			}
			if v == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
				*(*int32)(unsafe.Add(a, uint32(e))) = x
			}
			*(*int32)(unsafe.Add(a, uint32(H))) = aa
			m.G0 = c + 16
			j = 1073741824
			ac = o + j
			ad = p + j
			ae = q - j
			if q < j {
				o = ac
				p = ad
				q = ae
				continue
			}
			break
			break
		}
		af = ac
		ag = ad
		k = ae
	} else {
		af = l1
		ag = l2
		k = l3
	}
	if k != 0 {
		f = l0 + 32
		ah = g + 12
		aI = m.G0
		y = 16
		d = aI - y
		m.G0 = d
		aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ai)
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ap)
		aq = 8
		ar = 24
		as = al | ak<<(uint(aq)%32) | aj<<(uint(y)%32) | ai<<(uint(ar)%32)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
		at = ap | ao<<(uint(aq)%32) | an<<(uint(y)%32) | am<<(uint(ar)%32)
		*(*int32)(unsafe.Add(a, uint32(d))) = at
		au = aJ & 7
		if k == 0 {
			G = au
		} else {
			z = ag
			A = af
			av = k
			l = au
			B = 0
			aw = as
			ax = at
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn9242(m, d, l0+128, l0+256, l0+384)
					a = m.M
					b = m.StepsLeft
					ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
					az = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
					C = B + 1
					D = ay
					E = az
				} else {
					C = B
					D = aw
					E = ax
				}
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				aM = aK ^ aL
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aM)
				n = 1
				F = (l + n) & 7
				aA = av - n
				if aA != 0 {
					z = z + n
					A = A + n
					av = aA
					l = F
					B = C
					aw = D
					ax = E
					continue
				}
				break
				break
			}
			if C == 0 {
				G = F
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				G = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ah))) = G
		m.G0 = d + 16
	} else {
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aN
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn9271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, c, p, f, e, i, q, j, g, d, k, r, s, l, t int32
	var u, v, n int32
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(h)
	p = int32(*(*int8)(unsafe.Add(b, uint32(l0)+80)))
	if p < h {
		f = l3
	} else {
		f = l3 << 3
	}
	if f != 0 {
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = int32(uint32(e) >> 3)
			q = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
			j = 7
			g = e & j
			d = 1
			k = 128
			r = (0 - int32(uint32(q)>>(uint(g^j)%32))&d) & k
			*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(r)
			s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			m.StepsLeft = a - 1
			Fn9268(m, c+15, c+14, d, d, l0+128, l0+256, l0+384, l0+32, int32(uint32(s)>>(uint(d)%32))&d)
			b = m.M
			a = m.StepsLeft
			l = l1 + i
			t = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
			u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
			v = t&(int32(-129)>>(uint(g)%32)) | int32(uint32(u&k)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(v)
			n = e + d
			if f != n {
				e = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
}
func Fn9629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, l, n, o, d, p, q, r, s, e, t, f, u int32
	var v, g, w, x, y, z, A, B, C, h int32
	c = 0
	if l3 == c {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn9622(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		h = c
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	B = Fn9623(m, f, x, y, z, A, 1, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637405)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 132, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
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
	Fn11703(m, 8986334, 0, 8637405)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 136, e, e)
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
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637405)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 129, g, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9636(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, e, f, k, l, n, o, p, q, r, g, h, s, t, u int32
	var v, w int32
	var d, i int64
	j = m.G0
	c = j - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + 32
	m.StepsLeft = b - 1
	Fn8846(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11710(m, l, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn11712(m, o, p, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = r
d:
	h = 8884058
	m.StepsLeft = b - 1
	s = Fn17670(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8426038
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i
	m.StepsLeft = b - 1
	t = Fn8849(m, f, c, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 2048
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn8846(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, z, d, n, A, B, C, o, D, p, f, q, E, r, s, g int32
	var h, t, F, G, H, I, u, i, v, J, w, x, j, k, y, K int32
	var L, N, O, P, Q, c, R, e int32
	l = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	m.StepsLeft = a - 1
	A = Fn9726(m, l0, l1, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = l
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if C != 0 {
		e = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != 0 {
		goto g
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto d
	}
	f = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn17663(m, 8761431, q)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto j
	}
	r = f + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		f = r
		q = s
		goto i
	}
d:
	g = 0
k:
	if g != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto e
	}
	i = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn17663(m, 8426038, v)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto o
	}
	w = i + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		i = w
		v = x
		goto n
	}
e:
	j = 0
p:
	if j != 0 {
		goto q
	}
f:
	m.StepsLeft = a - 1
	P = Fn9725(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
c:
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	if R == 0 {
		e = c
		goto b
	}
	e = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
g:
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	if base.B2i32(D == 1) == 0 {
		e = 0
		goto b
	}
	goto h
j:
	g = f
	goto k
l:
	h = 0
	t = *(*int32)(unsafe.Add(b, uint32(n)))
	if t == h {
		c = h
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+8))
	m.StepsLeft = a - 1
	H = Fn6695(m, g, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = h
		goto c
	}
	goto m
o:
	j = i
	goto p
q:
	k = 0
	y = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if y == k {
		c = k
		goto c
	}
	m.StepsLeft = a - 1
	K = Fn8544(m, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn6695(m, j, K)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = k
		goto c
	}
	goto f
	goto f
}
func Fn9877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, z, k, e, l, A, n, o, f, p, B, C, D, E, F, q int32
	var G, r, g, s, H, t, u, h, I, J, v, i, w, K, x, y int32
	var j, L, N, O, P, Q, R, c int32
	d = 1
	if l1 == 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		c = d
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn17663(m, 8466905, l)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	p = l0 + 12
	m.StepsLeft = a - 1
	B = Fn6679(m, f, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	if 511 < uint32(D) {
		goto d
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
	Fn11703(m, 8986334, 0, 8483506)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 171, q, q)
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
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto e
	}
	g = l1
	s = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn17663(m, 8494245, s)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto n
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto m
	}
e:
	h = 0
o:
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	I = Fn6679(m, h, l0+20)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
j:
	f = e
	goto k
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto g
	}
	i = l1
	w = v
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn17663(m, 8704239, w)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto q
	}
	x = i + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		i = x
		w = y
		goto p
	}
g:
	j = 0
r:
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	L = Fn6689(m, j, l0+16)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
h:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if O != 4096 {
		c = d
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Q = Fn7863(m, l0+24, l0+44, l1, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = base.B2i32(Q != 0)
	goto b
q:
	j = i
	goto r
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, q, r, o, p, s, c, t, d, u, v, w, x, y int32
	var z, g, h, A, B, C, D, i, j, k, E, F, f int32
	var G, H, I, J, K, L int64
	e = 0
	if l0 == e {
		f = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 4096 {
		goto c
	}
	if l != 0 {
		f = e
		goto b
	}
	n = l0 + 24
	if n == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	G = *(*int64)(unsafe.Add(a, uint32(n)))
	H = *(*int64)(unsafe.Add(a, _consts[131]))
	I = *(*int64)(unsafe.Add(a, _consts[132]))
	J = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	o = base.B2i32(base.I64_extend_i32_u(q^r)|(G^H|(I^J)) == 0)
g:
	if o != 0 {
		goto c
	}
	p = 0
	i = p
	j = e
	k = p
d:
	m.StepsLeft = b - 1
	Fn6504(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8644(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = j
b:
	m.StepsLeft = b
	return f
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn8643(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	m.StepsLeft = b - 1
	d = Fn6503(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	y = Fn7835(m, c, v, w, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		i = d
		j = e
		k = c
		goto d
	}
	g = c + 52
	h = l0 + 24
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	B = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = B & -61441
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D | C
	i = d
	j = c
	k = 0
	goto d
f:
	o = 1
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5189
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto e
	goto e
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, g, q, r, s, t, e, u, f, v, w int32
	var x, y, z, A, d, B, h, i, C, D, E, F, G, H, j, I int32
	var J int32
	if l0 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8081(m, k, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
g:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if n == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	v = Fn6276(m, f, 8730162)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	x = Fn6276(m, f, 8730439)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	z = Fn6276(m, f, 8714236)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto o
	}
	d = -1
c:
	if d < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(B)+28)) = d
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8541930)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 177, j, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8082(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn9906(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	goto b
j:
	if g == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	q = Fn6276(m, g, 8445693)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	s = Fn6276(m, g, 8634990)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto s
	}
	e = -1
d:
	if e < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(u)+20)) = e
	goto k
q:
	e = 1
	goto d
r:
	r = *(*int32)(unsafe.Add(b, _consts[133]))
	e = r
	goto d
s:
	t = *(*int32)(unsafe.Add(b, _consts[134]))
	e = t
	goto d
l:
	d = 4
	goto c
m:
	w = *(*int32)(unsafe.Add(b, _consts[135]))
	d = w
	goto c
n:
	y = *(*int32)(unsafe.Add(b, _consts[136]))
	d = y
	goto c
o:
	A = *(*int32)(unsafe.Add(b, _consts[137]))
	d = A
	goto c
p:
	m.StepsLeft = a - 1
	i = Fn8096(m, c, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+60)))
	if D&3 != 0 {
		goto t
	}
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a
	return c
t:
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn8085(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
}
func Fn9937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, x, l, h, n, y, o, p, e, i, z, A, B, C int32
	var D, E, F, G, H, q, j, r, I, s, t, f, J, u, K, k int32
	var v, g int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l0 == d {
		g = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	h = l1
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn17663(m, 8666157, n)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto g
	}
	o = h + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		h = o
		n = p
		goto f
	}
c:
	e = 0
h:
	if e != 0 {
		goto i
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	j = l1
	r = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn17663(m, 8566302, r)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto l
	}
	s = j + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		j = s
		r = t
		goto k
	}
d:
	f = 0
m:
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if J != 4 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if u == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	K = Fn6276(m, u, 8805014)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(K == 0)
o:
	if k == 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = k
b:
	v = 1
p:
	g = v
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
g:
	e = h
	goto h
i:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	z = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if z == i {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if A == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	B = Fn6694(m, e, c+12, 0, c+8)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto q
	}
	if B == 0 {
		v = d
		goto p
	}
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11712(m, D, E, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = G
		H = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = H
		goto j
	}
q:
	m.StepsLeft = a
	return 0
l:
	f = j
	goto m
n:
	k = 0
	goto o
}
func Fn9945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, e, f, o, g, p, q, r, s, t, u, v int32
	var h, i, w, x, c int32
	d = 0
	if l1 == 8192 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn7325(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if n != 0 {
		goto f
	}
	e = 8849222
g:
	m.StepsLeft = b - 1
	f = Fn8053(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 8814352
	g = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = g + 1
	if base.B2i32(0 < g) == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if l3 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	m.StepsLeft = b - 1
	w = Fn9937(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
a:
	m.StepsLeft = b
	return c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if j == 0 {
		c = d
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	e = 8852085
	goto g
h:
	m.StepsLeft = b
	return -2
i:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if p != q {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if r != s {
		c = d
		goto a
	}
	if l1 == 4096 {
		goto k
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn7325(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	*(*int32)(unsafe.Add(a, uint32(l3)+80)) = i + 1
	if base.B2i32(h < i) == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if t == 0 {
		c = d
		goto a
	}
	goto c
	goto c
}
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, c, o, p, q, r, s, t, d, h, j, u, v, g, w int32
	var x, i, k, l, y, z, e, A int32
	f = 0
	n = m.G0
	c = n - 144
	m.G0 = c
	m.StepsLeft = a - 1
	o = Fn8401(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8407(m, l0, l3, 66)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8412(m, l0, c, 136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		e = f
		goto b
	}
	d = 0
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h+c))))
	m.StepsLeft = a - 1
	u = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, j&15, l4+d<<2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	g = d
e:
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, int32(uint32(j)>>4), l4+g<<2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	i = g
g:
	k = h + 1
	if k != 136 {
		d = i
		h = k
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	y = Fn8412(m, l0, c, 136)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = i
		h = l
		goto c
	}
	e = l
b:
	m.StepsLeft = a - 1
	Fn6378(m, c, 136)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 144
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
d:
	if !(254 < d) {
		g = d + 1
		goto e
	}
	e = 1
	goto b
f:
	if !(254 < g) {
		i = g + 1
		goto g
	}
	e = 1
	goto b
}
func Fn10079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var q, i, d, r, s, g, h, c, b, j, e, k, l, t, n, u int32
	var o, p, v int32
	q = m.G0
	i = 128
	d = q - i
	m.G0 = d
	m.StepsLeft = a - 1
	r = Fn10089(m, d, i, l1, l2, l3)
	f = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	g = l0
	h = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = 1
	b = int32(*(*uint8)(unsafe.Add(f, uint32(h+d))))
	j = 4
	e = 31
	k = int32(uint32(b)>>5)&c - int32(uint32(b)>>7) + int32(uint32(b)>>(uint(j)%32))&c + b<<25>>(uint(e)%32)
	l = 3329
	t = k>>(uint(e)%32)&l + k
	*(*uint16)(unsafe.Add(f, uint32(g+2))) = uint16(t)
	n = b&c + b<<28>>(uint(e)%32) + b<<29>>(uint(e)%32) + int32(uint32(b)>>(uint(c)%32))&c
	u = n>>(uint(e)%32)&l + n
	*(*uint16)(unsafe.Add(f, uint32(g))) = uint16(u)
	o = h + c
	if o != 128 {
		g = g + j
		h = o
		goto c
	}
	p = c
d:
	m.StepsLeft = a - 1
	Fn6378(m, d, 128)
	f = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.G0 = d + 128
		m.StepsLeft = a
		return p
	}
a:
	m.StepsLeft = a
	return 0
b:
	p = 0
	goto d
}
func Fn10081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, g, l, i, n, e, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, j, A, f int32
	d = 0
	k = m.G0
	c = k - 4096
	m.G0 = c
	if l4 == d {
		f = d
		goto b
	}
	g = 0
	l = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	if base.B2i32(l2 == g)|(base.B2i32(l3 == g)|(base.B2i32(l == g)|base.B2i32(l0 == g))) != 0 {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	n = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if l1 != n {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8399(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)+32))
	switch p - 1454 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	m.StepsLeft = a - 1
	Fn6378(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
h:
	m.StepsLeft = a - 1
	Fn8400(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 4096
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	if h != 0 {
		j = 1
		goto h
	}
	goto g
f:
	m.StepsLeft = a - 1
	w = Fn10082(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c, 4096)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = w
	goto c
e:
	m.StepsLeft = a - 1
	t = Fn10082(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c, 3072)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = t
	goto c
d:
	m.StepsLeft = a - 1
	q = Fn10082(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c, 2048)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = q
	goto c
}
func Fn10174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, g, n, c, o, p, q, i, r, j, h, s, t, u, v int32
	var w, x, f, y, k, z, A, e int32
	l = m.G0
	d = l - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(g)+144))
	c = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if l3 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+148))
	i = *(*int32)(unsafe.Add(b, uint32(q)+28))
	r = *(*int32)(unsafe.Add(b, uint32(g)+152))
	j = *(*int32)(unsafe.Add(b, uint32(r)+12))
	h = 0
	m.StepsLeft = a - 1
	s = Fn6657(m, l6, c, d+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l5, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l1, c, v, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = h
		goto b
	}
	f = l2 + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2+l3) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l5, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	z = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, k, c, k, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = f + 1
		goto d
	}
	e = h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	o = Fn6669(m, l6, l1, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = o
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	e = 1
	goto b
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, l, n, o, i, j, p, k, q, r, s, t, u, v, w int32
	var x, y, e, z, A, B, C, f, D, E, F, G, H, g, I, h int32
	c = 0
	if base.B2i32(l1&3 == c)|base.B2i32(l0 == c) != 0 {
		h = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7024(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		h = c
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if n == 0 {
		g = c
		goto b
	}
	if l1&1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if o != 0 {
		goto f
	}
	i = 0
g:
	if i == 0 {
		goto d
	}
	j = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if p != 0 {
		goto h
	}
	k = j
i:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	r = *(*int32)(unsafe.Add(b, uint32(q)+12))
	m.StepsLeft = a - 1
	s = Fn7037(m, d, j, 8415061, k, r<<2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		g = c
		goto b
	}
d:
	if l1&2 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	e = Fn7034(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		g = c
		goto b
	}
	m.StepsLeft = a - 1
	A = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	if C != 0 {
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn6855(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = A
b:
	m.StepsLeft = a - 1
	Fn7025(m, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = g
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
f:
	i = l0
	goto g
h:
	k = l0
	goto i
j:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	x = Fn7037(m, d, 0, 8762959, u, w<<1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		g = c
		goto b
	}
	goto k
l:
	f = e + 20
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(f-12)))
	E = *(*int32)(unsafe.Add(b, uint32(f-8)))
	m.StepsLeft = a - 1
	Fn6378(m, D, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	if G != 0 {
		f = f + 20
		goto m
	}
	goto e
	goto e
}
func Fn10345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, i, j, f, k, l, n, o, g, p, q, h, r, s, t int32
	var u, v, w, x, y, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if e&32 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 16384 {
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn10347(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8576931)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 239, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == 0 {
		d = c
		goto b
	}
	if e&8 == 0 {
		goto f
	}
	s = e & 223
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(s)
	m.StepsLeft = a - 1
	t = Fn8407(m, g, l4, l5)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn10346(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
e:
	m.StepsLeft = a - 1
	n = Fn10346(m, l0, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8646721)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 240, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, n, g, o, p, q, r, s, e, h, i, t, u int32
	var v, w, j, x, y, f int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l4 == d {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	r = Fn10764(m, l0, l2, l3, p, q, c+12, c+4, 0, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	i = Fn6630(m, 0, c+8, h, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, e, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410932)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410932)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 101, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, h, o, p, q, r, s, i, j, e, t, f, u, v, g int32
	var k, w, x, y, d, z, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	if l4 != 0 {
		goto c
	}
	i = h
	j = 0
d:
	m.StepsLeft = a - 1
	e = Fn11059(m, l1, l2, j, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	g = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	switch w - 6 {
	case 0:
		goto f
	default:
		d = g
	case 10:
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn7375(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = d
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
c:
	o = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	p = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, o, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = r
	j = s
	goto d
a:
	m.StepsLeft = a
	return 0
i:
	l = 0
	goto h
e:
	f = 0
	m.StepsLeft = a - 1
	u = Fn7130(m, 3726, 8777725, l0, e, f, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
g:
	m.StepsLeft = a - 1
	Fn6388(m, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = g
	goto b
f:
	m.StepsLeft = a - 1
	Fn6518(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = g
	goto b
}
func Fn10998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, d, I, J, K, L, N, O, P, k, e, Q, l, y, n int32
	var R, f, z, o, p, q, A, r, c, g, B, C, s, t, D, E int32
	var F, S, h, u, T, G, U, V, W, X, Y, Z, i int32
	var v, w, x, aa, ab, ac, ad int64
	j = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I == j {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	e = Fn11706(m, k, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e == 0 {
		i = j
		goto b
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == l {
		u = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if k != R {
		u = l
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 < z {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h = e + S
	aa = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	u = 1
c:
	if u != 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, G, 8401283)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	m.StepsLeft = b - 1
	Fn11704(m, 59, 786691, 8403830, d+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11710(m, Y, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = G
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401283)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	m.StepsLeft = b - 1
	Fn11704(m, 57, 220, 8677719, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		i = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	o = y
	p = z
	q = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	r = A
	c = A
	v = 0
	g = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = c + 12
	w = int64(*(*uint16)(unsafe.Add(a, uint32(r+o))))
	if c <= 51 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = w<<(uint(base.I64_extend_i32_u(c))%64) | v
	C = g + 8
	if B == 64 {
		goto k
	}
	x = int64(uint64(w) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	s = C
	t = c - 52
d:
	D = 2
	E = r + D
	if uint32(E-D) < 510 {
		r = E
		c = t
		v = x
		g = s
		goto i
	}
	F = 1
	if F < p {
		o = o + 512
		p = p - F
		q = q + 384
		goto h
	}
	goto g
j:
	x = w<<(uint(base.I64_extend_i32_u(c))%64) | v
	s = g
	t = B
	goto d
k:
	x = 0
	s = C
	t = 0
	goto d
}
func Fn11207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, B, g, c, C, n, D, h, o, E, i, p, F, j, d int32
	var q, G, H, r, s, t, I, u, v, e, w, x, y, f, z, A int32
	var J, K, L int32
	_, _, _ = F, G, K
	if l1 != 0 {
		goto d
	}
	k = 0
e:
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[64])) = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l != 0 {
		goto g
	}
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4104)))
	m.StepsLeft = a - 1
	c = Fn17681(m, g)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	n = 0
	if base.B2i32(C&3 == n)|base.B2i32(g == n) != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), g)
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		goto h
	}
	D = m.G0
	h = D - 16
	m.G0 = h
	m.StepsLeft = a - 1
	o = Fn17512(m, l1, h+12, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	if o == -1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	i = Fn17507(m, o, E, 67117060)
	b = m.M
	a = m.StepsLeft
	if i == -1 {
		j = 0
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn17508(m, i)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		j = p
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn17497(m, i)
	b = m.M
	a = m.StepsLeft
	j = 0
b:
	d = j
j:
	m.G0 = h + 16
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q))) = d
	if d != 0 {
		s = d
		goto c
	}
	G = 30233084
	H = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn17682(m, q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[64])) = H
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	m.StepsLeft = a
	return r
d:
	k = l0
	goto e
f:
	*(*int32)(unsafe.Add(b, _consts[64])) = 28
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	t = Fn17480(m, s)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = I + 4
	v = t + 9
	e = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = u + e
	x = v + e
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if y == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(y)
	f = e + 1
	if 4096 != f {
		e = f
		goto l
	}
	z = u + f
	A = v + f
n:
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(J)
	m.StepsLeft = a - 1
	K = Fn17670(m, A)
	b = m.M
	a = m.StepsLeft
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return L + 4
g:
	B = *(*int32)(unsafe.Add(b, uint32(l)))
	s = B
	goto c
h:
	*(*int32)(unsafe.Add(b, _consts[64])) = 48
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, _consts[64])) = 44
	d = 0
	goto j
k:
	m.StepsLeft = a
	return 0
m:
	z = w
	A = x
	goto n
}
func Fn11426(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F int32
	var G, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11707(m, 40, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn8853(m, n, o, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	t = Fn8853(m, r, s, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 4
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8846(m, c+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11710(m, A, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11712(m, C, D, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8404(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn11446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, N, O, P, Q, R, S, T, U, V, W, b, j, k, l, n int32
	var o, p, q, r, s, d, X, t, u, v, w, x, y, z, A, B int32
	var C, e, f, g, D, Y, Z, aa, E, F, ab, G, ac, h, H, ad int32
	var I, ae, af, J, K, L int32
	i = 0
	N = *(*int32)(unsafe.Add(a, _consts[138]))
	O = *(*int32)(unsafe.Add(a, _consts[139]))
	P = *(*int32)(unsafe.Add(a, _consts[140]))
	Q = *(*int32)(unsafe.Add(a, _consts[141]))
	R = *(*int32)(unsafe.Add(a, _consts[142]))
	S = *(*int32)(unsafe.Add(a, _consts[143]))
	T = *(*int32)(unsafe.Add(a, _consts[144]))
	U = *(*int32)(unsafe.Add(a, _consts[145]))
	V = *(*int32)(unsafe.Add(a, _consts[146]))
	W = *(*int32)(unsafe.Add(a, _consts[147]))
	b = l1
	j = N
	k = O
	l = P
	n = Q
	o = R
	p = S
	q = T
	r = U
	s = V
	d = W
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	switch X {
	case 0:
		goto e
	default:
		e = d
	case 40:
		goto f
	case 41:
		goto g
	case 42:
		goto h
	case 43:
		goto i
	case 44:
		goto j
	case 45:
		goto k
	case 46:
		goto l
	case 48:
		goto m
	case 49:
		goto n
	case 50:
		goto o
	}
a:
	b = b + 8
	d = e
	goto b
e:
	f = l1
	g = i
	D = i
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch Y {
	case 0:
		goto p
	default:
		E = g
	case 2:
		goto q
	case 4:
		goto r
	}
s:
	f = f + 8
	g = E
	goto d
l:
	if d != 0 {
		e = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[147])) = C
	e = C
	goto a
k:
	if s != 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[146])) = B
	b = b + 8
	s = B
	goto b
j:
	if r != 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[145])) = A
	b = b + 8
	r = A
	goto b
o:
	if q != 0 {
		e = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[144])) = z
	b = b + 8
	q = z
	goto b
m:
	if p != 0 {
		e = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[143])) = y
	b = b + 8
	p = y
	goto b
n:
	if o != 0 {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[142])) = x
	b = b + 8
	o = x
	goto b
i:
	if n != 0 {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[141])) = w
	b = b + 8
	n = w
	goto b
h:
	if l != 0 {
		e = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[140])) = v
	b = b + 8
	l = v
	goto b
g:
	if k != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[139])) = u
	b = b + 8
	k = u
	goto b
f:
	if j != 0 {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[138])) = t
	b = b + 8
	j = t
	goto b
p:
	if g == 0 {
		goto t
	}
	m.StepsLeft = c - 1
	F = Fn6614(m)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F != 0 {
		goto u
	}
	H = 0
v:
	m.StepsLeft = c - 1
	Fn6241(m, H)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	m.StepsLeft = c
	return I
r:
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = aa
	goto s
q:
	Z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	f = f + 8
	D = Z
	goto d
t:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c
	return 0
w:
	m.StepsLeft = c - 1
	ae = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if h != 0 {
		goto x
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J != 0 {
		goto z
	}
A:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K != 0 {
		goto B
	}
C:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13137776
	m.StepsLeft = c
	return 1
u:
	m.StepsLeft = c - 1
	G = Fn8834(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 0 {
		goto w
	}
	H = h
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(J))) = l0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = D
	goto E
}
func Fn11683(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, n, d, g, o, p, h, i, q, r, j, s int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = -64
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + e
	f = c + 384
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k&1 != 0 {
		goto e
	}
f:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c+256))) = d
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	*(*int32)(unsafe.Add(b, uint32(c+320))) = d
	*(*int32)(unsafe.Add(b, uint32(c+128))) = d
	*(*int32)(unsafe.Add(b, uint32(c+512))) = -1
	*(*int32)(unsafe.Add(b, uint32(c+192))) = d
	*(*int32)(unsafe.Add(b, uint32(c - -64))) = d
	g = c + 448
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	Fn11710(m, o, 8986334, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	i = c + 576
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn11710(m, q, 8986334, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	j = e + 4
	if j != 0 {
		e = j
		goto d
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(c+256)))
	m.StepsLeft = a - 1
	Fn11710(m, l, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
}
func Fn11722(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var c, a, g, h, l, n, o, p, i, j, f, e, k int32
	c = 3
	a = -2048
	g = 0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = g << 3
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))))
	if n == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))))
	if o == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))))
	if p == 0 {
		goto f
	}
	i = 4
	j = a + 32
	if j != 0 {
		c = c + i
		a = j
		g = g + i
		goto b
	}
	m.StepsLeft = d
	return 0
a:
	k = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+4)) = uint8(k)
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = d
	return k
f:
	f = c
	e = a + 13441672
	goto a
e:
	f = c - 1
	e = h + 13439616
	goto a
d:
	f = c - 2
	e = h + 13439608
	goto a
c:
	f = c - 3
	e = h + 13439600
	goto a
}
func Fn11822(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, i, v, j, w, k, c, l, g, n, o, e, p, q, x int32
	var r, y, s, h, t, u, z int32
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f == 0 {
		goto b
	}
	if f == 34 {
		goto e
	}
	j = base.I32_extend8_s(f)
	if uint32(j) <= 127 {
		goto f
	}
	k = 0
g:
	if k == 0 {
		c = d
		goto c
	}
	d = d + 1
	goto d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	l = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	if l <= 0 {
		goto a
	}
	g = c + l
	n = g - 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if o != 34 {
		goto h
	}
	t = n
	u = g
i:
	if u-2 == c {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(z)
	m.StepsLeft = a
	return c
b:
	goto a
e:
	i = d + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if v == 0 {
		goto b
	}
	c = i
	goto c
f:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[152]))))
	k = base.B2i32(8&w != 0)
	goto g
h:
	e = g - 2
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = base.I32_extend8_s(p)
	if uint32(q) <= 127 {
		goto k
	}
	r = 0
l:
	if r == 0 {
		goto m
	}
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(e+1))) = uint8(y)
	if uint32(e) < uint32(c) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	h = e - 1
	if s != 34 {
		e = h
		p = s
		goto j
	}
	t = h + 1
	u = h + 2
	goto i
k:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[152]))))
	r = base.B2i32(8&x != 0)
	goto l
m:
	m.StepsLeft = a
	return c
}
func Fn11915(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, n, o, p, q, e, r, s, f, t, g int32
	var u, h, v, w, x, y int32
	c = l0 + 4
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn6538(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d <= 204 {
		goto d
	}
	if d == 205 {
		goto e
	}
	if d == 786 {
		goto f
	}
	if d != 1059 {
		goto b
	}
g:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a
	return w + 8
h:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+8))
	m.StepsLeft = a
	return y + 4
c:
	m.StepsLeft = a
	return h
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	if r == 4 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, f, 8434808)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 152, g, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = f
	goto c
f:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	m.StepsLeft = a
	return q + 4
e:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a
	return o + 4
j:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a
	return l + 8
a:
	m.StepsLeft = a
	return 0
d:
	switch d - 21 {
	case 0:
		h = c
		goto c
	case 1, 4:
		goto h
	case 2:
		goto g
	default:
		goto b
	case 5:
		goto j
	}
i:
	m.StepsLeft = a
	return e + 4
}
func Fn12089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, j, k, f, g, h, i, b, c int32
	d = l0 - 6
	if 5 < uint32(d) {
		goto b
	}
	e = d << 2
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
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
func Fn12309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, U, c, d, V, y, h, i, j, z, A, B, k, C, l, D int32
	var W, X, n, o, E, F, G, p, H, I, Y, e, Z, J, q, r int32
	var s, K, L, N, t, O, u, v, w, P, Q, R, x, S, T, f int32
	g = 1
	U = *(*int32)(unsafe.Add(b, _consts[3]))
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
	X = Fn12269(m, D, W)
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
	w = 8679260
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
	o = 8679260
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
func Fn12377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[61]))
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
	i = Fn12379(m, l0, d+28)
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
	K = Fn17657(m, g+16, c+16, w)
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
	e = Fn4959(m)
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
	Q = Fn4544(m, i, c, d+8)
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
	F = Fn4490(m, c)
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
func Fn12471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, h, j, k, l, n, s, i, o, t, g, f, u, p, q int32
	var v, w, x, y, c, d int32
	e = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l3 < r {
		c = l3
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == 0 {
		c = l3
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		c = l3
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		c = l3
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		c = l3
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(n != s)|base.B2i32(n == -1) != 0 {
		c = l3
		d = e
		goto a
	}
	i = 0
	if h == i {
		g = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		g = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	g = t
b:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = l3 - y
	d = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	c = l3
	d = e
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = u - 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	q = f + 16
	if p == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if w&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4635(m, q)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4374(m, q)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
h:
	m.StepsLeft = b
	return
}
func Fn12719(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn12749(m, l0, l1)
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
	Fn12764(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8232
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
	l = Fn12775(m, l0, l1, k)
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
func Fn12750(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, D, c, k, l, n, e, f, o, p, q, E, r, d, s int32
	var t, F, u, v, G, H, w, x, I, J, y, g, K, L, z, h int32
	var A, B, N, O, C, P int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	c = D + j<<2 - 4
	k = j + 1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k - 1
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if base.B2i32(f != o)|base.B2i32(e != 2) == 0 {
		goto b
	}
	if base.B2i32(197 < uint32(f))|base.B2i32(7 < uint32(e)) == 0 {
		goto e
	}
	C = 0
f:
	if base.B2i32(C != 0) == 0 {
		c = c - 4
		k = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(E+q<<2-4)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = d - 142
	if int32(1)<<(uint(s)%32)&61451 != 0 {
		goto h
	}
	t = 0
i:
	if base.B2i32(t|(base.B2i32(d == 44)|base.B2i32(d == 113)) == 0)&base.B2i32(d != 53) != 0 {
		goto a
	}
	if o == d {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn12725(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v != 0 {
		goto m
	}
	w = 0
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != x {
		goto o
	}
	y = x
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	z = g
	h = K
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h - 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L+B<<2)))
	if N != y {
		z = A
		h = B
		goto q
	}
r:
	m.StepsLeft = b
	return
a:
	goto l
h:
	t = base.B2i32(uint32(s) <= 15)
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if F == 2 {
		goto a
	}
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(G+v<<2-4)))
	w = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		y = J
		goto p
	}
g:
	m.StepsLeft = b
	return
e:
	O = *(*int32)(unsafe.Add(a, uint32(f<<5+13198640+e<<2)))
	C = O & 2
	goto f
}
func Fn12758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, w, x, y, j, k, l, n, o, z, A, B, C, p, q int32
	var r, d, e, f, D, g, E, F, s, h, t, u, G, v, H, I int32
	var J, K int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c == 0 {
		goto c
	}
	j = c - 1
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	l = k + j<<2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if o != z {
		goto d
	}
	p = n
	q = o
e:
	r = 2
	d = p
	e = c<<(uint(r)%32) + k - 8
	f = c - r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == D {
		goto g
	}
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if H != 2 {
		d = v
		e = e - 4
		f = f - 1
		goto f
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = b
	return J
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn12764(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	p = C
	q = B
	goto e
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	s = g
	h = E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F+u<<2)))
	if G != d {
		s = t
		h = u
		goto h
	}
i:
	m.StepsLeft = b
	return 1
}
func Fn12875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn12967(m, l0, 8305, 8306, l2, 0)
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
	Fn12913(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn12913(m, l0)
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
	e = Fn12966(m, k)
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
	Fn12913(m, l0)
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
func Fn12880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 11199860
	m.StepsLeft = b - 1
	H = Fn12850(m, G, 8560591, e+16)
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
	y = x + 11199824
r:
	P = *(*int32)(unsafe.Add(a, uint32(y)+16))
	z = P
	goto l
q:
	y = x + 11199120
	goto r
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = 11199860
	m.StepsLeft = b - 1
	S = Fn12850(m, R, 8917086, e)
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
	Fn12898(m, d)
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
func Fn12888(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12897(m, y)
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
	q = Fn12854(m, l1, p, F)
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
	H = 11198128
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+f-1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[155]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[155]))))
	L = *(*int32)(unsafe.Add(a, _consts[156]))
	N = base.I32_rem_u_s(J*(r*r)+f, L)
	g = N<<4 + 11198144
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
	Fn12913(m, l0)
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
	O = Fn2584(m, s, i, f)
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
	T = Fn12851(m, R, S)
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
func Fn12895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, h, d, i, e, j, t, u, f, k, v, w, x int32
	var y, z, A, B, l, C, D, g, E, F, G, n, o, H, I, p int32
	var J, K int64
	m.StepsLeft = b - 1
	c = Fn12912(m, l0)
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
	Fn12913(m, l0)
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
	g = Fn2363(m, D, l)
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
	x = Fn12854(m, c, k, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12913(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
}
func Fn12947(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn12927(m, d+12, l1)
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[157]))))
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
	C = Fn12937(m, u)
	a = m.M
	b = m.StepsLeft
	v = C
	goto h
}
func Fn13098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, i, h, n, o, p, j, q, r, s, d, t, k, u, g int32
	var l, v, e, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn17670(m, f)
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
	n = Fn17670(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn13097(m, c, f, n, h)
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
	d = Fn4984(m, c&-8+24)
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
		s = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[51])))
		m.StepsLeft = a
		return s
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[158]))))
	r = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[51])))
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
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(x)
	e = e + 1
	goto i
}
func Fn13152(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, s, F, h, d, t, c, G, e, H, u, v, i, j, w int32
	var x, I, J, y, f, z, g, A, K, B, k, C, D, L, l, n int32
	var o, p, q, N, O int32
	r = 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != r {
		goto e
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 8 {
		goto f
	}
	B = t
g:
	k = 1
	if B == k {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, _consts[159]))
	if D == C {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(D)+4))
	l = k
	n = L + 16
	o = 4
	p = d
	q = 0
c:
	m.StepsLeft = a - 1
	Fn673(m, o, l, n, q, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn13151(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	s = 1
	m.StepsLeft = a - 1
	Fn672(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		h = 0
		l = h
		n = h
		o = r
		p = 0
		q = h
		goto c
	}
d:
	m.StepsLeft = a
	return
f:
	c = *(*int32)(unsafe.Add(b, _consts[159]))
	if c == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(G)+16))
	if e == c {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if H&1 != 0 {
		goto j
	}
	y = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(f == c)
	if f == c {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto k
	}
	g = z
b:
	A = g
l:
	if A != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	B = K
	goto g
j:
	u = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if u == 0 {
		goto m
	}
	v = u + 1
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		g = x
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+288))
	J = *(*int32)(unsafe.Add(b, uint32(I+i)))
	if J != c {
		v = j
		i = i + 4
		goto n
	}
	g = x
	goto b
m:
	A = 0
	goto l
i:
	l = k
	n = C
	o = 9
	p = d
	q = 19
	goto c
}
func Fn13175(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, k, o, 0, n, l)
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
	Fn13446(m, d, l1, q)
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
	Fn672(m, g, f)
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
	Fn4475(m, 0, 8788935, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13227(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn690(m, d, h)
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
	Fn673(m, j, l, 0, n, k)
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
	s = Fn5410(m, D, o+16)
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
	Fn13446(m, s, l1, q)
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
	Fn672(m, g, g)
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
	Fn4475(m, 0, 8788935, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn12408(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	e = 8521167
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
	Fn6170(m, d, l2, l3, 8949182, b+16)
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
	j = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[160])))
	e = j
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn6170(m, d, l2, l3, 8949281, b)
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
func Fn13385(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn5031(m, o, 8405424)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	x = Fn5031(m, o, 8448532)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(x != 0)
i:
	if p == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn13380(m, c, 8383)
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
	G = Fn13243(m, d, l0, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn5438(m, k, d)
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
	Fn12408(m, 11, 1)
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
	Fn12407(m, 3, 8629843, 1)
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
	z = Fn13243(m, d, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5441(m, i, d)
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
	Fn6192(m, j)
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
	Fn12407(m, 3, 8440823, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5454(m, l1, l2, i)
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
	d = Fn5454(m, f, l2, 0)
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
	Fn5401(m, c)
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
	s = Fn12385(m, l0, c, g)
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
func Fn13575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, y, i, j, k, a, d, h, e, f, z, A, l, B, n, C int32
	var o, D, p, q, r, s, t, u, v, w, x int32
	g = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[161])))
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
func Fn13661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn13757(m, l0, l2, l3, e&c, l, i&c, j&c, k&c)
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
func Fn13706(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, g, h, u, i, j, v, k, w, x, e, y, z, l, d int32
	var n, o, p, q, r, f, A, B, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	e = 0
	m.StepsLeft = b - 1
	y = Fn13700(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	s = e
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
c:
	g = 8
	h = c + g
	m.StepsLeft = b - 1
	Fn13693(m, l0, h, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	j = 768
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if v&32 != 0 {
		goto g
	}
	k = base.B2i32(i&2048 == 0)
h:
	if k == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	x = Fn2093(m, w, h, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = x
i:
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	k = base.B2i32(i&j != j)
	goto h
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(l&d, n) | base.I32_rotr(l, o)&d
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = base.I32_rotr(q&d, n) | base.I32_rotr(q, o)&d
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto j
	}
k:
	s = 3
	goto f
j:
	if p|r < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B | 262144
b:
	goto k
l:
	m.StepsLeft = b - 1
	Fn13656(m, l0, 8445404)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13854(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, g, l, n, o, p, q, r, d, s, h, i, e, f int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	m.StepsLeft = a - 1
	c = Fn13618(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[161])))
	if k != 0 {
		goto e
	}
	g = 65535
f:
	m.StepsLeft = a - 1
	Fn13626(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn13626(m, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn13626(m, p, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13853(m, l0, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d < s {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	g = 65534
	goto f
h:
	h = 0
	i = d << 2
	e = h
	f = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(e < t) {
		d = d + 1
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[161])))
	if u != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(z+i)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+e))))
	m.StepsLeft = a - 1
	Fn13625(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	e = e + 1
	f = f + 4
	goto i
j:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[162])))
	w = *(*int32)(unsafe.Add(b, uint32(v+i)))
	x = *(*int32)(unsafe.Add(b, uint32(w+f)))
	m.StepsLeft = a - 1
	Fn13627(m, x, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13981(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn672(m, u, u)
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
	O = *(*int32)(unsafe.Add(a, _consts[163]))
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
func Fn14001(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn672(m, u, u)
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
	O = *(*int32)(unsafe.Add(a, _consts[163]))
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
func Fn14002(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn672(m, u, u)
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
	O = *(*int32)(unsafe.Add(a, _consts[163]))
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
func Fn14011(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	j = Fn710(m, 1, 8802259, d)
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
	q = Fn13894(m, o, b, float32(1), float32(127))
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
func Fn14029(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn672(m, u, u)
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
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return
l:
	O = *(*int32)(unsafe.Add(a, _consts[163]))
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
func Fn14039(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[165]))))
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
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[165]))))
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
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[165]))))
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
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[165]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto y
}
func Fn14065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
						Fn14060(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn14064(m, l0)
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
				Fn14060(m, l0, ai, d+e&-8, 0, e&7)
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
					Fn14060(m, l0, R, Q, S, t)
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
			Fn14064(m, l0)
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
func Fn14153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, l, h, i, j, n, d, k int32
	e = 0
	base.MemoryFill(m, l0, e, int32(48))
	if l1 == e {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4506(m, l1, 8743739, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto b
	}
	h = c
	i = f
c:
	if i == 4 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn17415(m, j, 8192, 8890999, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	base.MemoryFill(m, l0, int32(0), int32(48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	k = 1640531535
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryFill(m, l0, int32(0), int32(48))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - 2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 606290984
	k = d + 1640531535
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = l
	goto c
e:
	m.StepsLeft = b
	return
}
func Fn14175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
					Fn14182(m, l0, i, j)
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
				Fn14182(m, l0, n, o)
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
func Fn14251(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, e, i, j, w, k, x, l, y, d, f, n int32
	var g, z, h, A, B, o, C, p, q, r, D int32
	_, _ = u, A
	s = m.G0
	c = s - 1088
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	u = Fn311(m, l1, t, 46, 101, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	if l2&1024 == 0 {
		d = e
		goto b
	}
	i = 46
	m.StepsLeft = b - 1
	j = Fn17662(m, c, i)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == i {
		goto c
	}
	k = 0
d:
	if k|base.B2i32(1074 < uint32(e)) != 0 {
		d = e
		goto b
	}
	x = 12334
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(x)
	l = e + 2
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(y)
	d = l
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = b - 1
	A = Fn5017(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = C
g:
	if d != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	m.G0 = c + 1088
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = j
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(z) {
		p = g
		q = f
		r = n
		goto g
	}
	h = g
	goto f
h:
	base.MemoryCopy(m, q+r+16, c, d)
	goto i
}
func Fn14462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14532(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[167])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8925500
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	u = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	k = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	l = Fn3144(m, k, e, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	d = Fn3150(m, o, -1)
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
	f = Fn14531(m, c+8, l1, g)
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[171])) = f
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
	*(*int32)(unsafe.Add(a, _consts[167])) = f
	goto f
}
func Fn14583(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn690(m, e, i)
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
	Fn673(m, s, v, 0, u, t)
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
	w = Fn14581(m, d, 2)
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
	Fn672(m, h, 2)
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
	o = Fn690(m, f, n)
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
	F = Fn14584(m, k, w)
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
func Fn14605(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn690(m, e, i)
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
	Fn673(m, s, v, 0, u, t)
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
	w = Fn14581(m, d, 2)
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
	Fn672(m, h, 2)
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
	o = Fn690(m, f, n)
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
	F = Fn14606(m, k, w)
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
func Fn14639(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4987(m, f, 4, 0)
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
	Fn680(m, 2, 8464850, 0)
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
	t = Fn4659(m, e, c+15)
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
	Fn4936(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn680(m, 2, 8434495, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = j
	goto b
}
func Fn14728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, c, B, C, D, r, s, E, F, t, G, j, d, k, H int32
	var u, f, l, I, J, g, n, K, L, h, v, e, w, x, N, y int32
	var o, O, P, z, Q, A, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = i - 56
	m.StepsLeft = b - 1
	c = Fn14677(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto f
	}
	r = i - 36
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto g
	}
	t = s
h:
	G = *(*int32)(unsafe.Add(a, _consts[172]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(G+t*12+4)))
	if uint32(d) < uint32(j) {
		goto i
	}
	k = d
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = H & 4
	if u != 0 {
		goto k
	}
	g = d
	n = d*24 + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+n))))
	if L != 0 {
		h = g
		goto d
	}
	g = g + 1
	n = n + 24
	goto l
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn671(m)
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
	Fn14691(m, c, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	t = F
	goto h
c:
	if e == 0 {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 12 {
		goto n
	}
	y = e
	o = w
o:
	if o == 10 {
		goto p
	}
	z = o
q:
	switch z - 7 {
	case 0:
		p = 3
		goto e
	case 1:
		goto r
	default:
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b
	return
i:
	k = j
	goto j
b:
	e = 0
	goto c
d:
	if uint32(j) <= uint32(h) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto s
	}
	e = v + h*24
	goto c
k:
	f = d
	l = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+l))))
	if J != 0 {
		h = f
		goto d
	}
	f = f + 1
	l = l + 16
	goto t
s:
	e = v + h<<4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	y = x
	o = N
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	z = P
	goto q
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if Q&4 != 0 {
		goto u
	}
	A = 3
v:
	p = A
	goto e
u:
	A = 2
	goto v
}
func Fn14790(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, l, n, o, c, f, p, g, q, r, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto e
	}
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o&-2 != 2 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 0 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4652(m, l0+88)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4652(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4652(m, l0+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn14895(m *base.Module, l0 int32, l1 int32) {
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
	Fn14892(m, c-4168)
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
	Fn671(m)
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
	Fn4475(m, g, 8716521, g)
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
	Fn4936(m, d)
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
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn14909(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn14908(m, e-4168)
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
c:
	g = e - 4104
	m.StepsLeft = b - 1
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn14948(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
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
	Fn671(m)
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
	n = Fn4452(m, 0, 8502536, c)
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
func Fn14989(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, f, g, o, p, q, h, r, s, t int32
	var u, v, w, x, y, z, A, i int32
	_ = v
	j = m.G0
	c = j - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	l = Fn710(m, k, 8602785, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = d - 4128
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p < 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	r = Fn3134(m, f, 10, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	z = Fn3148(m, x, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4475(m, g, 8716521, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn680(m, 1, 8890548, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(b, uint32(d-4152)))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	u = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	v = Fn528(m, u, 0, 8790294, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn15020(m *base.Module, l0 int32, l1 int32) {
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
	ac = *(*int32)(unsafe.Add(b, _consts[174]))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 12
	m.StepsLeft = a - 1
	ad = Fn710(m, ab, 8802259, d)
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
	as = Fn15015(m, i, ar)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	if as != -1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[1]))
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
func Fn15084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, j, k, g, l, n, f, o, p, q, r, s, h int32
	var t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	if l3&2 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto e
	}
f:
	if l3&1 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - g
	if l3&g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15068(m, l2, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j + 1
	goto i
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o + 1
	goto f
g:
	m.StepsLeft = b - 1
	Fn15070(m, l2, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15201(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8762103, c)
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
	Fn678(m, 1, 34, d)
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
	u = Fn4510(m)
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
	Fn15203(m, w, x)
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
	f = Fn15202(m, p, q)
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
func Fn15249(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, B, C, d, l, D, E, F, G, H, I, f, J, n, o int32
	var g, e, h, i, p, q, j, r, s, t, u, v, w, K, x, L int32
	var y, N, O, z, k, P int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = d - 24
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	if D == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	H = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	f = d - 80
	m.StepsLeft = a - 1
	Fn738(m, l1, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 8889516
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == 0 {
		goto f
	}
	g = f + 1
	e = n
	h = 5
	i = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(h == p)|(base.B2i32(i != q)|base.B2i32(q == p)) != 0 {
		t = e
		u = i
		goto h
	}
	j = 1
	r = e + j
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s != 0 {
		g = g + j
		e = r
		h = h - j
		i = s
		goto g
	}
	t = r
	u = 0
h:
	v = t
	w = u
i:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w-K == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	L = *(*int32)(unsafe.Add(b, uint32(x)))
	y = *(*int32)(unsafe.Add(b, uint32(L)+36))
	if y == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, x, d-88, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(O)+24))
	if 2 < z {
		goto b
	}
	k = z - 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn736(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = k + 1
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	Fn4475(m, 0, 8716299, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	v = n
	w = 0
	goto i
}
func Fn15255(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, b, h, i, j, d, k, l, n, o, p, f, q, r, s int32
	var t, u, v int32
	e = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	m.StepsLeft = c - 1
	i = Fn710(m, h, 8897295, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if k == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-74))))
	if p&2 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	u = Fn15254(m, d-88, r, 1, s, t)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn4475(m, 0, 8716299, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
d:
	f = 0
	m.StepsLeft = c - 1
	Fn4475(m, f, 8626723, f)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, d, o, p, v, w, x, e, y, z, A, f, B int32
	var C, D, E, h, q, i, j, k, g, r, l, n, F, G int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = d - 24
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto f
	}
	e = d - 88
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if z == 0 {
		goto g
	}
	f = d - 80
	B = int32(*(*uint16)(unsafe.Add(a, _consts[175])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	D = Fn15257(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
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
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn15285(m, p, e, 8885351, 8467005)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if base.B2i32(h == 0)|base.B2i32(h != q) != 0 {
		l = h
		n = q
		goto c
	}
	i = f + 1
	j = 8889517
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 0 {
		l = g
		n = k
		goto c
	}
	r = 1
	if g == k {
		i = i + r
		j = j + r
		goto i
	}
	l = g
	n = k
c:
	if l-n != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn15286(m, F, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, f, n, g, c, o, h, p, q, r, s, t, u, i, v int32
	var j, k, w, e, x int32
	var y int64
	_ = r
	l = m.G0
	d = l - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	c = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	y = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	r = Fn4413(m, q, c, d, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if j != 0 {
		goto f
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	g = 6
	goto e
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = 0
	m.StepsLeft = b - 1
	Fn3210(m, j, k, w, e, e, e, l3, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, f, k, l, g, n, o, p, h, q, r, s, i int32
	var t, u int32
	_ = t
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if base.B2i32(l1 == 3082)|base.B2i32(l1&251 != 10) == 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if p == 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	m.StepsLeft = b - 1
	r = Fn15399(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn15388(m, i, r, -1, 1, 10044)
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
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if e != 0 {
		goto h
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = g
	goto e
h:
	f = 0
	m.StepsLeft = b - 1
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, f, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = k
		goto i
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn15392(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if n == 0 {
		goto l
	}
	goto k
g:
	m.StepsLeft = b - 1
	h = Fn15398(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15453(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, f, c, q, r, s, t, g, u, h, v, i int32
	var j, d, w, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if l&144 != 0 {
		goto b
	}
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(p)
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if r != 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < t {
		goto d
	}
e:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(g)
	u = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = u + 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if h == g {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15384(m, h, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	j = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if j == 0 {
		goto a
	}
	d = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = w + 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if k != 0 {
		d = k
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn15389(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = o
		goto c
	}
f:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto e
}
func Fn15472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, p, h, i, q, c, e, r, s, j, t, u, v, d, k int32
	var l, n, w, x, y, o int32
	f = 12120032
	if l0 == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if g == 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(p) <= uint32(l1) {
		goto c
	}
	c = g + l1*40
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if e&2 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = s
a:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 25
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = i
	m.StepsLeft = b - 1
	Fn15392(m, h, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = f
		goto b
	}
e:
	m.StepsLeft = b
	return 0
d:
	if e&16 != 0 {
		goto i
	}
	if e&1 != 0 {
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn15446(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	d = u
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&1024 == 0 {
		d = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t + j
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto j
	}
f:
	m.StepsLeft = b - 1
	x = Fn15383(m, k, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	o = x
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	goto h
j:
	n = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if w == n {
		o = n
		goto k
	}
	goto f
	goto f
}
func Fn15560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, h, l, b, n, o, i, p, j, f, k int32
	var g, q int64
	e = l1
	d = l2
	g = l3
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+12))
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn17494(m, h, g, 0)
	c = m.M
	a = m.StepsLeft
	if q < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(c, _consts[179]))
	m.StepsLeft = a - 1
	b = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, e, d&131071)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = base.B2i32(b < 0)
	i = *(*int32)(unsafe.Add(c, _consts[64]))
	if o&base.B2i32(i == 27) != 0 {
		goto d
	}
	if b < 0 {
		j = b
		f = i
		goto a
	}
	if base.B2i32(b == 0)|base.B2i32(d <= b) != 0 {
		goto g
	}
	e = e + b
	d = d - b
	g = g + base.I64_extend_i32_u(b)
	goto c
h:
	m.StepsLeft = a
	return 778
b:
	*(*int32)(unsafe.Add(c, uint32(k))) = 0
	m.StepsLeft = a
	return 13
i:
	if f != 51 {
		goto h
	}
	k = l0 + 20
	goto b
g:
	if b < d {
		k = l0 + 20
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+20)) = f
	if j < d {
		goto i
	}
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(c, _consts[64]))
	j = -1
	f = p
	goto a
f:
	m.StepsLeft = a
	return 0
}
func Fn15623(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, l, e, n, f, o, p, d, g, q, r, s, t, u int32
	var v, w, x, y, z int32
	var A, h, i int64
	_, _ = u, w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	m.StepsLeft = b - 1
	Fn15464(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h
	m.StepsLeft = b - 1
	c = Fn15333(m, h+17)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	f = Fn15508(m, l0, e, n, c, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[180]))
	if q != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
b:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 7
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = c + p
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	m.StepsLeft = b
	return g
e:
	r = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13453036
	v = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = v - s
	w = 13453072
	x = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = x - 1
	goto f
}
func Fn15624(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, h, l, o, c, p, e, q, r, s, t, i, n, u int32
	var d, v, f, w, x, y, z int32
	j = 0
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j <= g {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	if g != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(u)+72))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if v&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn15378(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(z)
	goto c
d:
	k = g
	h = l0 + 120
	l = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if p&32 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn15378(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	i = t
j:
	n = l + 1
	if n < base.I32_extend8_s(i) {
		k = i
		h = h + 4
		l = n
		goto h
	}
	goto e
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r - 1
	i = k
	goto j
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = x - 1
	goto g
}
func Fn15762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, d, i, j, k, e, f, l int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	d = Fn15619(m, h, l1, b+47, b+40)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	switch d {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6:
		goto a
	case 7:
		goto e
	default:
	}
	if d != 3082 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	m.StepsLeft = c - 1
	Fn15668(m, l0, 8416548, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(l2 == e)&base.B2i32(f == l3) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	m.StepsLeft = c - 1
	Fn15668(m, l0, 8899220, b+16)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	m.StepsLeft = c
	return
}
func Fn15786(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _ = q, s
	m.StepsLeft = b - 1
	Fn15787(m, l0)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(e) <= uint32(l0) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(f) <= uint32(l0) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(h) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	l = *(*int32)(unsafe.Add(a, _consts[180]))
	if l != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 13453036
	r = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = r - o
	s = 13453072
	t = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = t - 1
	goto f
}
func Fn15840(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, i, l, n, d, f, j, o, p, k, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&67110912 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))))
	if e == i {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[186]))))
	if l == n {
		goto b
	}
	d = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[187]))))
	if f == j {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[186]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[186]))))
	if o != p {
		goto a
	}
h:
	d = d + 1
	goto f
a:
	m.StepsLeft = b
	return
i:
	q = 171
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k | g
	goto a
c:
	goto i
b:
	c = c + 1
	goto d
e:
	if e != 0 {
		goto b
	}
	k = 268435456
	goto c
g:
	if f != 0 {
		goto h
	}
	k = 536870912
	goto c
}
func Fn15872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, l, n, g, o, p, h, q, c, r, s, t int32
	var u, v, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn15869(m, e, 172, l2, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto c
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s - r
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t | 8
	m.StepsLeft = b - 1
	Fn15878(m, l0, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l3 != 1 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v | 4
	f = c
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if j <= k {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8783943, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	g = Fn15869(m, e, 172, l2, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn15505(m, e, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		goto b
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn15875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, e, s, t, f int32
	var d int64
	_, _ = k, n
	if l1 != 0 {
		goto c
	}
	f = l2
d:
	m.StepsLeft = b
	return f
c:
	if l2 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (g|h)&536870923 != 536870912 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn15940(m, l0, 10107, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn15940(m, l0, 10107, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn15347(m, j, 52)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	q = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(q)
	r = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 545261568
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(e)
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return l1
b:
	m.StepsLeft = b - 1
	s = Fn15838(m, l0, 44, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = s
		goto d
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
}
func Fn15906(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, g, j, k, l, h, n, b, f, o, p, q, r, d, s int32
	var t, u, v, w, x int32
	_ = p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto d
	}
	b = g
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o <= f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = r + f*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 4
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s | 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x | 1
b:
	m.StepsLeft = c
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	h = Fn15486(m, l0)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if h == 0 {
		goto b
	}
	b = h
	goto e
g:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	l = k | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(l)
	goto h
c:
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	p = Fn15499(m, b, 4, 0, e, -1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn15992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, f, s, i, c, j, g, t, u, k, d, v, l, n, o, h int32
	var p, q, w, x, e int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 135 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if i == 0 {
		goto a
	}
	c = i
	j = 0
	g = 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if t&8 != 0 {
		q = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch u - 173 {
	case 0:
		goto f
	case 1:
		o = c
		goto d
	default:
		e = j
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if w*g != 1 {
		e = 0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	e = base.B2i32(x&128 == 0)
	goto b
c:
	goto g
d:
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		c = p
		j = h
		g = h - g
		goto e
	}
	e = h
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto a
	}
	d = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if v&8 != 0 {
		q = d
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l != 173 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		d = n
		goto h
	}
	goto a
i:
	if l == 174 {
		o = d
		goto d
	}
	goto a
	goto a
}
func Fn15994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, s, d, n, e, t, g, c, h, i, o, j, u, v, w int32
	var x, p, y, z, k, A, B, C, q, D, E, r int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if f != 0 {
		goto b
	}
	d = 0
c:
	n = 1
	m.StepsLeft = a - 1
	e = Fn15995(m, l, d+n, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	if base.B2i32(e == g)|base.B2i32(d <= g) == g {
		goto d
	}
e:
	m.StepsLeft = a
	return e
b:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	d = s
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	c = f + 16
	h = e + 20
	i = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = c - 8
	j = *(*int32)(unsafe.Add(b, uint32(o)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j)+5)))
	if u&2 != 0 {
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(b, uint32(c+4))))
	m.StepsLeft = a - 1
	p = Fn15996(m, l0, l1, x-1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	k = p
i:
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	B = Fn16111(m, l0, j, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = B
	q = k
j:
	*(*int32)(unsafe.Add(b, uint32(h))) = q
	D = *(*int32)(unsafe.Add(b, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	*(*uint8)(unsafe.Add(b, uint32(D+i))) = uint8(E)
	r = i + 1
	if d != r {
		c = c + 16
		h = h + 4
		i = r
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	v = Fn15520(m, l0, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = v
	goto j
h:
	z = *(*int32)(unsafe.Add(b, uint32(l)+8))
	k = z
	goto i
}
func Fn16012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, k, l, c, n, g, o, p, q, r, d, s, t int32
	var u, v, w, x int32
	var h int64
	_, _, _ = j, p, w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i <= e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = l + e*20
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1)) = h
	n = 84
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+9)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o <= g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = r + g*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 85
f:
	m.StepsLeft = b - 1
	Fn16034(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	if u == 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	j = Fn15499(m, l0, 84, f, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	p = Fn15499(m, l0, 85, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	w = Fn15452(m, v, l2, -1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16039(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, d, e, u, n, v, w, h, i, j, o, x, y, p int32
	var q, f, r, s, z, A, B, c, t int32
	_ = z
	k = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if k < l {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = k
	e = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(g)+16))
	n = u + d<<4
	v = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if v == 0 {
		c = e
		goto a
	}
	if l1 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)))
	h = l1
	i = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if j == o {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[186]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[186]))))
	if x != y {
		c = e
		goto a
	}
h:
	p = 1
	h = h + p
	i = i + p
	goto f
a:
	t = d + 1
	if t < c {
		d = t
		e = c
		goto e
	}
	goto d
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if q != 0 {
		goto i
	}
	f = l0
j:
	r = *(*int32)(unsafe.Add(b, uint32(f)+92))
	s = int32(1) << (uint(d) % 32)
	if r&s != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+92)) = int32(int64(r) | int64(s))
	if d != 1 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn15401(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)+20))
	c = B
	goto a
g:
	if j != 0 {
		goto h
	}
	goto b
i:
	f = q
	goto j
k:
	m.StepsLeft = a
	return
}
func Fn16104(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, p, u, c, v, e, w, i, g, j, q, k, r, x, d int32
	var y, f, z, l, n, A, B, s, C, t int32
	if l0 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o <= 0 {
		goto f
	}
	h = l0 + 8
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	c = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v | -2147483648
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(e) <= 138 {
		goto l
	}
	switch e - 158 {
	case 0:
		i = c
		g = l1
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto d
	default:
	}
	if e != 139 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = w
	g = l1
g:
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	if q <= 0 {
		goto a
	}
	k = j + 8
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	d = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y | -2147483648
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(f) <= 138 {
		goto o
	}
	switch f - 158 {
	case 0:
		l = d
		n = g
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto b
	default:
	}
	if f != 139 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = z
	n = g
h:
	A = *(*int32)(unsafe.Add(b, uint32(l)+20))
	m.StepsLeft = a - 1
	Fn16104(m, A, n)
	b = m.M
	a = m.StepsLeft
i:
	s = r - 1
	if s != 0 {
		k = k + 16
		r = s
		goto m
	}
a:
	t = p - 1
	if t != 0 {
		h = h + 16
		p = t
		goto j
	}
f:
	m.StepsLeft = a
	return
d:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = C
	goto k
c:
	if l1 == 0 {
		goto a
	}
	switch e - 169 {
	case 0, 3:
		i = c
		g = 1
		goto g
	default:
		goto a
	}
l:
	if e == 36 {
		goto d
	}
	if e != 114 {
		goto c
	}
	goto d
b:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = B
	goto n
e:
	if g == 0 {
		goto i
	}
	switch f - 169 {
	case 0, 3:
		l = d
		n = 1
		goto h
	default:
		goto i
	}
o:
	if f == 36 {
		goto b
	}
	if f != 114 {
		goto e
	}
	goto b
	goto b
}
func Fn16142(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, g, l, p, q, r, b, i, s, t, n, h, u, v, w int32
	var x, e, f, y int32
	var z, A, j int64
	var k float64
	_, _ = q, x
	d = 0
	o = m.G0
	g = o - 16
	m.G0 = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	if l1 == d {
		goto d
	}
	m.StepsLeft = c - 1
	q = Fn15521(m, l, l1, p, 67, g+12)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if i&36 != 0 {
		goto f
	}
	if i&8 != 0 {
		goto g
	}
	if i&18 == 0 {
		e = d
		f = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		e = d
		f = b
		goto a
	}
	t = m.G0
	n = 16
	h = t - n
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = c - 1
	x = Fn15480(m, u, h+8, v, w)
	a = m.M
	c = m.StepsLeft
	A = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + n
	j = A
c:
	if j <= 0 {
		e = d
		f = b
		goto a
	}
h:
	e = 1
	f = b
a:
	m.StepsLeft = c - 1
	Fn15440(m, f)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.G0 = g + 16
	m.StepsLeft = c
	return e
d:
	e = d
	f = 0
	goto a
b:
	m.StepsLeft = c
	return 0
e:
	e = d
	f = 0
	goto a
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	j = z
	goto c
g:
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		e = d
		f = b
		goto a
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	j = base.I64_trunc_sat_f64_s(k)
	goto c
}
func Fn16153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, c, e, k, l, n, o, p, q, J, K, L, r, s, N int32
	var t, f, g, u, O, d, h, v, w, x, y, z, A, P, Q, R int32
	var B, C, S, D, i, T, E, F, U, G, H, V int32
	j = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < I {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = l2 + 8
	e = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == e {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if l&128 != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + 1
	p = 2
	q = 4
	*(*int32)(unsafe.Add(a, uint32(l1+k<<(uint(p)%32)+q))) = o
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l1+J<<(uint(p)%32)+q)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	r = L
	s = K
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	if r&4 == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if t == 0 {
		goto a
	}
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	u = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < O {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if G != 0 {
		f = G
		goto j
	}
a:
	H = e + 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < V {
		c = c + 48
		e = H
		goto f
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1+k<<2+4)))
	if n != 0 {
		r = l
		s = n
		goto i
	}
	goto h
k:
	d = g + 8
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 == h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if w&128 != 0 {
		goto n
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y + 1
	z = 2
	A = 4
	*(*int32)(unsafe.Add(a, uint32(l1+v<<(uint(z)%32)+A))) = y
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+P<<(uint(z)%32)+A)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	B = R
	C = Q
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if B&4 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D = *(*int32)(unsafe.Add(a, uint32(S)))
	if D == 0 {
		goto b
	}
	i = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	Fn16153(m, l0, l1, T, -1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E != 0 {
		i = E
		goto p
	}
b:
	F = h + 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < U {
		d = d + 48
		h = F
		goto m
	}
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1+v<<2+4)))
	if x != 0 {
		B = w
		C = x
		goto o
	}
	goto c
	goto c
}
func Fn16183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, j, o, g, p, q, r, h, s, i, t, u, d, k, e int32
	var v, w, x, y, z, A, B, l, C, f int32
	c = 0
	if l1&64 != 0 {
		f = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = *(*int32)(unsafe.Add(b, uint32(n)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if o == 44 {
		goto d
	}
	i = l3
e:
	t = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if t <= 0 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	d = u
	k = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v&1 != 0 {
		goto g
	}
	if l1&32 != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	x = Fn16082(m, j, e, i, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn16082(m, j, e, i, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d+10))))
	if B&128 != 0 {
		goto a
	}
	f = 1
b:
	m.StepsLeft = a
	return f
d:
	g = l3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	q = Fn16183(m, l0, l1, l2, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if s == 44 {
		g = h
		goto i
	}
	i = h
	goto e
c:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
a:
	l = k + 1
	C = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if l < C {
		d = d + 48
		k = l
		goto f
	}
	goto j
g:
	w = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if w == l0 {
		goto h
	}
	goto a
	goto a
}
func Fn16223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, q, r, i, s, c, d, e, j, t, u, v int32
	var f, k, w, l, x int32
	var y, z int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = int64(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if int64(1)<<(uint(y)%64)&-6148914691236517206 != 0 {
		goto a
	}
	if 2 <= l1 {
		goto c
	}
	l = g
d:
	m.StepsLeft = b - 1
	Fn15457(m, l0, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o != 0 {
		goto e
	}
	h = 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+104))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 4
	s = *(*int32)(unsafe.Add(a, uint32(q+r*20-i)))
	c = 0
	d = l2 + i
	e = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int64(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if int64(1)<<(uint(z)%64)&-6148914691236517206 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+c<<2)))
	m.StepsLeft = b - 1
	u = Fn15658(m, t, j, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u^h < 0 {
		goto h
	}
	f = e
i:
	k = e + 1
	if l1 != k {
		c = f
		d = d + 4
		e = k
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+f<<2)))
	l = w
	goto d
e:
	h = -1
	goto f
b:
	m.StepsLeft = b
	return
h:
	f = c
	goto i
}
func Fn16232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, g, h, n, o, p, q, e, i, r, s, j int32
	var t, u int32
	k = m.G0
	b = k - 48
	m.G0 = b
	if l1 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	h = 514
	if g&h != h {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if n != 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = o
d:
	if e == 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	r = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	s = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	j = b + 12
	m.StepsLeft = c - 1
	Fn15342(m, j, e, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn15459(m, l0, j, 1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	p = Fn15340(m, d, 1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = p
		goto d
	}
c:
	m.StepsLeft = c
	return
}
func Fn16338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, d, k, f, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _ = n, t, v
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 <= 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = int32(uint32(i)>>2) & 3
	if l1&1 == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))))
	m.StepsLeft = b - 1
	Fn16339(m, l0, l1, l2, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	d = Fn15352(m, 8463842, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn15388(m, l, d, -1, f, -1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[180]))
	if p != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 13453036
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = u - r
	v = 13453072
	w = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = w - 1
	goto e
}
func Fn16532(m *base.Module, l0 int32, l1 int32) {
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if h&128|base.B2i32(t != 1) == 0 {
		goto e
	}
	x = h & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	z = Fn16617(m, y, c+12)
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
	B = *(*int32)(unsafe.Add(a, _consts[192]))
	m.StepsLeft = b - 1
	C = Fn528(m, B, 0, 8514042, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4936(m, E)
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
	q = *(*int32)(unsafe.Add(a, _consts[190]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn528(m, q, g, 8453954, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[193]))
	i = 0
	m.StepsLeft = b - 1
	v = Fn528(m, u, i, 8398255, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16559(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, j, k, 0, n, l)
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
	Fn672(m, f, e)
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
	z = *(*int32)(unsafe.Add(b, _consts[190]))
	r = 0
	m.StepsLeft = a - 1
	A = Fn528(m, z, r, 8453954, r)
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
	Fn16620(m, c, l1, o, 8766359)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16575(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, j, k, 0, n, l)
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
	c = q + 24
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
	Fn672(m, f, e)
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
	z = *(*int32)(unsafe.Add(b, _consts[190]))
	r = 0
	m.StepsLeft = a - 1
	A = Fn528(m, z, r, 8454005, r)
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
	Fn16620(m, c, l1, o, 8766377)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16685(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8454132, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[194]))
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
	c = Fn17670(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn16692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, g, d, p, q, h, i, r, e, s, t int32
	var j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[195]))
	m.StepsLeft = b - 1
	l = Fn719(m, l3, k)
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
func Fn16841(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4510(m)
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
	Fn737(m, l1, d)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[194]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto h
}
func Fn16843(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4510(m)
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
	Fn737(m, l1, d)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[194]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto h
}
func Fn16850(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn17670(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8454132, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[194]))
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
func Fn16919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[194]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn16920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[194]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn16921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[194]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn16922(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[194]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn16942(m *base.Module, l0 int32, l1 int32) {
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
	Fn16710(m, c, l1, 0)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[194]))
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
func Fn16945(m *base.Module, l0 int32, l1 int32) {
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
	Fn4656(m, l1)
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8454132, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[194]))
	if o == p {
		goto a
	}
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	t = Fn3206(m, c, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn16967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = Fn17657(m, f+16, l1+16, C)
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
	G = *(*int32)(unsafe.Add(a, _consts[3]))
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
	af = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	ag = Fn528(m, af, 0, 8785457, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	S = 13434128
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return S
a:
	m.StepsLeft = b - 1
	ai = Fn4413(m, l0, l1, l2, l3)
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
	V = Fn4490(m, l1)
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
func Fn16973(m *base.Module, l0 int32) int32 {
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
	Fn16971(m, 13454456, o, o, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[196])) = e
	y = 0
	*(*uint8)(unsafe.Add(b, _consts[197])) = uint8(y)
	m.StepsLeft = a - 1
	z = Fn16972(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4652(m, f)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[197])))
	if u != 1 {
		goto f
	}
	v = 13434384
	w = *(*int32)(unsafe.Add(b, _consts[196]))
	d = c + 16
	*(*int32)(unsafe.Add(b, _consts[196])) = d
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
	Fn17474(m, g, D)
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
func Fn16999(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn710(m, j, 8792127, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[198]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[199]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, _consts[201]))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13454372, s, t, u)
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
	Fn4475(m, d, 8635412, d)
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
	Fn4475(m, f, 8530984, f)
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
	Fn17415(m, g, 2, 8583030, g)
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
func Fn17001(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn710(m, i, 8602785, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[198]))
	if l != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[199]))
	if e == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 13454372, r, c+8)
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
	Fn4475(m, d, 8635412, d)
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
	Fn4475(m, f, 8530984, f)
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
	Fn17415(m, g, 2, 8583030, g)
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
func Fn17033(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[196])) = d
	m.StepsLeft = a - 1
	Fn17052(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4460(m)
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
	w = 13434384
	x = *(*int32)(unsafe.Add(b, _consts[196]))
	e = c + 16
	*(*int32)(unsafe.Add(b, _consts[196])) = e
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
	z = *(*int32)(unsafe.Add(b, _consts[202]))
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
	Fn17052(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = -1
k:
	*(*int32)(unsafe.Add(b, _consts[196])) = d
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
	Fn17474(m, f, s)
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
func Fn17070(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 9609552
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 80
	*(*uint8)(unsafe.Add(a, uint32(l0)+326)) = uint8(b)
	return
}
func Fn17102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = Fn4984(m, l2&-8+24)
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
	d = Fn4547(m, l0, c)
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
	Fn4936(m, c)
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
	o = Fn4515(m, d, l3)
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
	l = Fn4557(m, k, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17130(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn17670(m, e)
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
	d = Fn4998(m, c, 1, 24)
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
	Fn671(m)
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
	Fn4475(m, g, 8735847, g)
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
	Fn4475(m, i, 8735847, i)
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
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, n, e, c)
	goto k
}
func Fn17228(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn17226(m, l1, l2, n, c+16)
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
	d = Fn4969(m)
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
	Fn3210(m, f, u, v, g, 2, c, g, g)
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
	Fn4936(m, z)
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
func Fn17233(m *base.Module, l0 int32, l1 int32) {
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
	Fn17226(m, l1, 0, n, c+16)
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
	d = Fn4969(m)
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
	Fn3210(m, f, u, v, g, 2, c, g, g)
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
	Fn4936(m, z)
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
func Fn17466(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn690(m, e, i)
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
	Fn673(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	v = *(*int32)(unsafe.Add(b, _consts[170]))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn936(m, 0, w+1)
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
	z = Fn3135(m, d, c+16, y)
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
	*(*int32)(unsafe.Add(b, _consts[170])) = d
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[203])) = E
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	h = 1
	m.StepsLeft = a - 1
	Fn672(m, h, h)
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
	C = Fn3125(m, d, 3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17583(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var B, j, k, C int32
	var n, b, o, p, q, h, a, r, c, s, t, u, e, v, w, d float64
	var x, y, z, f, A, g float64
	B = m.G0
	j = B - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1044816030 {
			g = float64(1)
		} else {
			n = float64(1)
			b = base.F64_mul(l0, l0)
			o = base.F64_mul(b, float64(0.5))
			p = base.F64_sub(n, o)
			q = base.F64_mul(b, b)
			g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			C = Fn17581(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch C&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				v = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(v, float64(0.16666666666666632)))))
			case 1:
				w = float64(1)
				d = base.F64_mul(a, a)
				x = base.F64_mul(d, float64(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(A, float64(0.16666666666666632))))
			default:
				r = float64(1)
				c = base.F64_mul(a, a)
				s = base.F64_mul(c, float64(0.5))
				t = base.F64_sub(r, s)
				u = base.F64_mul(c, c)
				g = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn17592(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
	Fn17695(m, d, l1, l2, 0, 4645181540655955968)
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
	F = Fn17688(m, h, f, C, C)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		m.StepsLeft = c - 1
		Fn17695(m, e, h, f, 0, 4645181540655955968)
		a = m.M
		c = m.StepsLeft
		I = *(*int64)(unsafe.Add(a, uint32(e)))
		J = *(*int64)(unsafe.Add(a, uint32(e)+8))
		m.StepsLeft = c - 1
		Fn17592(m, e+16, I, J, l3)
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
func Fn17602(m *base.Module, l0 float64) float64 {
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
			y = Fn17581(m, l0, j)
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
func Fn17670(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var v, e, w, f, x, k, g, y, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, z, d int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if v == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if w == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if x == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if y == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
a:
	l = b - 5
	n = b - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto d
	}
	s = p
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if z != 0 {
		s = u
		j = j + t
		goto e
	}
	d = u
b:
	m.StepsLeft = a
	return d - l0
c:
	m.StepsLeft = a
	return 0
}
func Fn17677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17692(m *base.Module, l0 int32, l1 float64) {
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
func Fn17755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, d, l, n, o, c, p, q, r, s, e, t, u int32
	var v, w, x, y, z, A, f, B, g, C int32
	_, _ = q, v
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l5)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, f, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+76))
	if n&4096 != 0 {
		goto f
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
	Fn11703(m, 8986334, 0, 8686043)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8686043)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8842(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = 0
	m.StepsLeft = a - 1
	t = Fn7131(m, 6001, l0, 8792275, c, l2, s, e, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn6285(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < t)
g:
	m.StepsLeft = a - 1
	q = Fn6285(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
