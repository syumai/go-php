package p37

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p31"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, e, L, p, N, O, c, A, i, P, Q, B, R, S, T int32
	var U, j, C, q, V, k, g, h, l, n, W, X, Y, D, Z, aa int32
	var ab, r, E, ac, ad, ae, F, G, s, t, u, af, ag, v, w, H int32
	var I, x, y, ah, ai, aj, ak, al, d, z, am, an, ao, J, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var o, aC int64
	_, _, _, _, _, _, _ = R, ac, al, aq, as, aw, ay
	f = 0
	K = m.G0
	e = K - 160
	m.G0 = e
	if l4 != 0 {
		goto e
	}
	j = f
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if C == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn4978(m, C<<4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	g = f
	h = f
	l = l2 + 32
	n = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(W) <= uint32(k) {
		s = q
		t = g
		u = h
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn234(m, e, l2, k, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto i
	}
	v = q
	w = g
	H = h
	I = -1
j:
	x = v
	y = H
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4647(m, x)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = x + 16
	y = y - 1
	goto k
e:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-p) <= 239 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = p + 240
	c = p
	A = f
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = o
	P = 60
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	B = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	R = 12716208
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	base.MemoryFill(m, B, i, int32(156))
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U<<30&-2147483648 | 262144
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	j = c
	goto f
m:
	m.StepsLeft = b - 1
	N = Fn3225(m, 240)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		c = N
		A = 262144
		goto n
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	af = Fn719(m, l0, l1, u, s, t)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = s
	w = t
	H = u
	I = af
	goto j
g:
	s = 0
	t = f
	u = f
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		goto o
	}
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aC
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ae
	F = g
	G = h + 1
p:
	k = k + 1
	g = F
	h = G
	l = l + 24
	n = n + 16
	goto h
o:
	if g == 0 {
		goto q
	}
	r = g
	E = D
r:
	m.StepsLeft = b - 1
	ac = Fn4539(m, r, E, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = r
	G = h
	goto p
q:
	m.StepsLeft = b - 1
	Z = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	r = Z
	E = ab
	goto r
l:
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if w != 0 {
		goto s
	}
t:
	if l4 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	if ak&4 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j
b:
	m.G0 = e + 160
	m.StepsLeft = b
	return I
s:
	m.StepsLeft = b - 1
	Fn4565(m, w)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
u:
	al = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, _consts[1])) = am
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	*(*int32)(unsafe.Add(a, _consts[3])) = z
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = ao - d
	if J == 16384 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	if 31 < uint32(au) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	if J == av {
		aw = 12717308
		ax = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
		*(*int32)(unsafe.Add(a, _consts[6])) = d
		ay = 12717312
		az = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = az + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
v:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if 31 < uint32(ap) {
		goto d
	}
	aq = 12717316
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	as = 12717320
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = at + 1
	goto b
}
func Fn435(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, g, aa, ab, c, ac, y, ad, ae, af, e, ag, ah, ai, z, aj int32
	var A, ak, f, B, al, am, k, an, d, ao, p, C, q, l, n, D int32
	var r, E, F, ap, s, h, G, aq, ar, H, as, at, I, J, au, K int32
	var av, L, N, t, O, P, Q, i, u, o, v, w, R, S, aw, x int32
	var j, T, ax, ay, U, az, aA, V, W, X, Y, aB, aC, aD int32
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ac&1 == 0 {
		goto c
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8549688, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if af&2 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8395296, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&64 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	if z&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	m.StepsLeft = b - 1
	B = Fn4508(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	Fn4514(m, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = ao + p<<4
	if uint32(f) <= uint32(k) {
		goto h
	}
	q = k
	l = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = C + l
	if q != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(J)+60))
	K = 4
	av = *(*int32)(unsafe.Add(a, uint32(J)+44))
	L = n
	N = k
	t = c + au<<(uint(K)%32) + av<<(uint(K)%32) + 48
	O = k + p
k:
	P = f - N
	if uint32(P) <= uint32(f) {
		goto l
	}
	Q = 0
m:
	i = 0
	u = Q
	o = 0 - O
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto o
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	Y = X - o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC - aB - o
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = f
	goto a
h:
	L = C
	N = 0
	t = c + 48
	O = p
	goto k
j:
	D = c + l
	r = *(*int32)(unsafe.Add(a, uint32(D+56)))
	if r == 0 {
		goto p
	}
	E = D + 48
	if r&255 == 10 {
		goto q
	}
	s = r
	h = E
r:
	if s&65280 != 0 {
		goto s
	}
	H = s
t:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	*(*int32)(unsafe.Add(a, uint32(n+4))) = as
	I = H
u:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = I
	q = q - 1
	l = l + 16
	goto i
p:
	I = 1
	goto u
q:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	s = ap
	h = F + 8
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = ar
	goto t
l:
	Q = P
	goto m
o:
	v = i + L
	w = *(*int32)(unsafe.Add(a, uint32(i+t+8)))
	if w == 0 {
		goto v
	}
	R = i + t
	if w&255 == 10 {
		goto w
	}
	x = w
	j = R
x:
	if x&65280 != 0 {
		goto y
	}
	U = x
z:
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	*(*int32)(unsafe.Add(a, uint32(v+4))) = az
	V = U
A:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = V
	W = 1
	i = i + 16
	u = u - W
	o = o - W
	goto n
v:
	V = 1
	goto A
w:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aw = *(*int32)(unsafe.Add(a, uint32(S)+16))
	x = aw
	j = S + 8
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = ay
	goto z
}
func Fn489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, N, O, P, Q, R, t, S, T, f, U, V int32
	var W, i, o, d, X, u, Y, Z, v, w, x, aa, ab, j, p, ac int32
	var e, ad, ae, q, r, g, af, ag, ah, y, ai, aj, k, ak, z, A int32
	var B, al, am, an, ao, ap, aq, C, ar, as, D, at, au, l, s, av int32
	var h, aw, n, ax, E, F, G, ay, az, aA, aB, aC, aD, H int32
	_, _ = ap, aC
	I = 0
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(I)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 31
	m.StepsLeft = b - 1
	L = Fn709(m, K, 8607212, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if Q == 1 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	at = *(*int32)(unsafe.Add(a, uint32(D)+20))
	au = *(*int32)(unsafe.Add(a, uint32(D)+16))
	l = au
	s = at * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if av == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if E&65280 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F&15 != 8 {
		goto i
	}
	G = 0
j:
	if G == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4651(m, c+8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	aC = Fn4539(m, aA, aB, c+8)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	H = 24
	l = l + H
	s = s - H
	goto h
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	t = Fn4986(m, R+2, 16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	f = Fn4978(m, T<<2+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8512871
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	i = W
	o = V * 24
	d = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+d<<2))) = 8470542
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	j = ab
	p = aa * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if X != 0 {
		goto p
	}
	v = d
q:
	w = 24
	i = i + w
	o = o - w
	d = v
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(f+Y<<2))) = Z
	v = d + 1
	goto q
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ac == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = int32(uint32(ae) >> 8)
	if q != 8388607 {
		goto r
	}
	r = d
s:
	g = t + r<<4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if af == 0 {
		goto t
	}
u:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if z&65280 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A&15 != 8 {
		goto v
	}
	B = 0
w:
	if B == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4651(m, c+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	ap = Fn4539(m, an, ao, c+8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	C = 24
	j = j + C
	p = p - C
	goto n
r:
	if uint32(d) < uint32(q) {
		goto c
	}
	r = q
	goto s
t:
	m.StepsLeft = b - 1
	ag = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	y = *(*int32)(unsafe.Add(a, uint32(f+r<<2)))
	m.StepsLeft = b - 1
	ai = Fn10596(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn728(m, l1, y, ai, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto u
v:
	B = A & 128
	goto w
x:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	goto f
i:
	G = F & 128
	goto j
k:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ay + 1
	goto e
}
func Fn601(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, e, N, O, p, P, t, Q, R, u, S, T, U, l, V int32
	var W, v, X, w, Y, Z, aa, ab, x, y, g, n, z, q, A, B int32
	var ac, ad, ae, C, af, ag, ah, ai, f, aj, r, ak, D, o, al, am int32
	var an, ao, ap, h, aq, ar, E, i, as, at, F, au, G, av, aw, ax int32
	var H, I, j, k, J, K, ay, az, aA, L, s int32
	c = l0
	b = l1
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch e + -64 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if e&128 != 0 {
		goto f
	}
	if e != 3 {
		goto g
	}
	an = 3
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(an)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto h
	}
	E = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto j
	}
	F = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c = av
	b = G
	goto c
a:
	m.StepsLeft = d
	return s
l:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	H = 8
	I = int32(uint32(e)>>6) & 1020
	j = 0
	k = b + I + H
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j == I {
		s = k
		goto a
	}
	J = j + b
	K = j + (c + H)
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 0
	L = k
o:
	j = j + 4
	k = L
	goto m
e:
	T = 65
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(U)
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if V&64 != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	v = 262
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if X&65534 == 64 {
		goto r
	}
	w = 4
s:
	Y = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	s = b + 24
	goto a
d:
	N = 64
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(O)
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if t&65280 != 0 {
		goto t
	}
u:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if R&65534 == 64 {
		goto v
	}
	u = 4
w:
	S = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	m.StepsLeft = d
	return b + 24
t:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	goto u
v:
	u = 20
	goto w
p:
	v = 6
	goto q
r:
	w = 20
	goto s
f:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	x = 12
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = b + y<<2 + x
	n = x
	z = y
	q = 0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(z) <= uint32(q) {
		s = g
		goto a
	}
	A = b + n
	B = c + n
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = g
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = C
	n = n + 4
	z = af
	q = q + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = d - 1
	ae = Fn601(m, ad, g)
	a = m.M
	d = m.StepsLeft
	C = ae
	goto z
g:
	if e != 66 {
		goto l
	}
	ag = 66
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj == 2 {
		goto A
	}
B:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
b:
	m.StepsLeft = d
	return b + 12
A:
	r = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if r != 0 {
		goto C
	}
D:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = D
	goto B
C:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	goto D
h:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aq&64 == 0 {
		goto E
	}
F:
	E = h
	goto i
E:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	goto F
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if as&64 == 0 {
		goto G
	}
H:
	F = i
	goto k
G:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
	goto H
n:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = k
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = d - 1
	aA = Fn601(m, az, k)
	a = m.M
	d = m.StepsLeft
	L = aA
	goto o
}
func Fn711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, s, F, G, t, e, ae, d, af, H, ag, ah, ai, aj, ak int32
	var i, u, al, c, g, I, j, am, k, J, v, K, L, w, f, an int32
	var x, n, ao, N, ap, aq, O, ar, P, Q, as, at, o, R, au, av int32
	var y, z, aw, S, A, T, p, q, ax, U, ay, az, V, B, W, C int32
	var D, aA, aB, aC, X, aD, aE, Y, r, Z, aa, aF, l, aG, aH, aI int32
	var aJ, aK, aL, aM, ab, aN, ac, aO, aP, aQ, aR, ad int32
	_ = au
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 48 <= uint32(E-s) {
		goto k
	}
	F = 64
	G = E - h
	if uint32(G) <= uint32(F) {
		goto l
	}
	t = G
m:
	m.StepsLeft = b - 1
	e = Fn4978(m, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[13])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + t
	*(*int32)(unsafe.Add(a, uint32(e))) = e - -64
	d = e + 16
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	H = 0
	m.StepsLeft = b - 1
	Fn4504(m, d, af, H, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn4524(m, d, ah, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	i = ak
	u = aj * 24
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	X = *(*int32)(unsafe.Add(a, uint32(aB+aC)))
	if X != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aD = Fn712(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = aD
r:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	m.StepsLeft = b
	return d
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 48
	d = s
	goto n
l:
	t = F
	goto m
a:
	m.StepsLeft = b
	return 0
c:
	ad = 24
	i = i + ad
	u = u - ad
	goto o
b:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z + 1
	aa = Z * 24
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = aa + aF
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH & -17
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aI&64 == 0 {
		goto t
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		aM = Fn4486(m, c+16, aL)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = (ab | aN) << 2
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(ac+aO)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ+ac))) = aa
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aR + 1
	goto c
d:
	r = n
	goto b
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if al == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(i+20)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if l0 == j {
		goto v
	}
	if I != 11 {
		r = g
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if aq&1 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if O == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[14]))
	P = *(*int32)(unsafe.Add(a, uint32(ar+O)))
	if P != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	as = Fn711(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = as
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto y
	}
	y = R
z:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z+(aw|y)<<2)))
	if S == -1 {
		goto g
	}
	A = S + z
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == c {
		C = A
		goto h
	}
	p = A
	q = T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(ax != y) != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != ay {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn10583(m, q+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		C = p
		goto h
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto g
	}
	B = V + z
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W != c {
		p = B
		q = W
		goto A
	}
	C = B
h:
	D = C
B:
	if D == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	r = aA
	goto b
v:
	if I == 11 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if am&8 != 0 {
		goto j
	}
	n = g
D:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ao == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
	goto d
j:
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 40 <= uint32(J-v) {
		goto E
	}
	K = 56
	L = J - k
	if uint32(L) <= uint32(K) {
		goto F
	}
	w = L
G:
	m.StepsLeft = b - 1
	f = Fn4978(m, w)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + w
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	x = f + 16
H:
	base.MemoryCopy(m, x, g, int32(40))
	n = x
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 40
	x = v
	goto H
F:
	w = K
	goto G
e:
	o = j + 132
	goto f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		o = Q
		goto f
	}
	goto x
y:
	m.StepsLeft = b - 1
	au = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = av
	goto z
g:
	D = 0
	goto B
C:
	r = 0
	goto b
q:
	Y = X
	goto r
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	goto u
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, h, S, s, o, T, U, V, t, u, W, v, w, x, X int32
	var y, Y, Z, z, p, aa, f, g, A, ab, q, B, C, ac, D, ad int32
	var E, F, j, k, G, r, H, ae, af, e, ag, ah, I, ai, aj, ak int32
	var l, al, am, an, J, K, i, L, ao, ap, aq, n, N, O, ar, as int32
	var at, P, au, av, aw, ax, ay, Q, d int32
	var az, aA int64
	R = m.G0
	c = R - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&268435539 != 0 {
		goto g
	}
	if h&4096 == 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if t == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ae = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+64))
	m.StepsLeft = b - 1
	I = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	P = 0
	m.StepsLeft = b - 1
	Fn3205(m, I, e, l1, c+32, l2, l3, l4, P)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if av == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = P
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
d:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	d = -1
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	if h&1 != 0 {
		o = 8625580
		goto e
	}
	if h&2 != 0 {
		o = 8621687
		goto e
	}
	if h&268435456 != 0 {
		goto m
	}
	s = 8621901
n:
	o = s
e:
	m.StepsLeft = b - 1
	Fn4470(m, 0, o, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
m:
	s = 8623692
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	U = Fn714(m, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	goto i
j:
	m.StepsLeft = b - 1
	u = Fn4362(m, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v == 0 {
		goto c
	}
	w = u + 32
	x = v << 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if X&2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if y == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+y)))
	z = Z
o:
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa != 1 {
		goto p
	}
	j = w
	k = p
	G = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	r = 16
	H = G - r
	if H != 0 {
		j = j + r
		k = k + r
		G = H
		goto q
	}
	goto c
f:
	z = l1 + 32
	goto o
p:
	f = w
	g = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	ab = *(*int32)(unsafe.Add(a, uint32(g+A)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 8
	C = *(*int32)(unsafe.Add(a, uint32(g+B)))
	*(*int32)(unsafe.Add(a, uint32(f+B))) = C
	*(*int32)(unsafe.Add(a, uint32(f+A))) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if C&65280 != 0 {
		goto s
	}
t:
	D = 12
	ad = *(*int32)(unsafe.Add(a, uint32(g+D)))
	*(*int32)(unsafe.Add(a, uint32(f+D))) = ad
	E = 16
	F = g + E
	if F != p+x {
		f = f + E
		g = F
		goto r
	}
	goto c
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	goto t
k:
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	if aj != 0 {
		goto u
	}
	l = 0
	if l4 == l {
		d = l
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if al == 0 {
		d = l
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	an = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	J = 0
	K = am + 1
	i = an
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K - 1
	if L == 0 {
		d = l
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if ap&4 != 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	n = aq
	N = i + 24
x:
	O = 0
	if base.B2i32(ao == O)|base.B2i32(n == O) != 0 {
		J = n
		K = L
		i = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8621340, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as | 256
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = -1
	goto b
u:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = -1
	goto b
w:
	n = J
	N = i + 16
	goto x
l:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw | 256
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = -1
	goto b
}
func Fn854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, y, Y, n, Z, z, A, aa, B, o, C, ab, ac, D, E int32
	var ad, F, G, H, ae, f, I, J, K, L, g, h, i, j, af, ag int32
	var ah, ai, p, N, O, aj, s, t, k, ak, al, am, an, ao, ap, u int32
	var aq, ar, as, d, v, at, l, P, Q, au, c, av, R, e, aw, S int32
	var T, U, ax, ay, V, w, x, W, az, aA, aB, X, aC, aD, aE, aF int32
	var aG, aH, aI int32
	_, _ = am, aE
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-4) <= 4294967292 {
		goto i
	}
	n = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		o = B
		goto f
	}
	D = 0
k:
	E = 1
	if r == E {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ad - 2 {
	case 0:
		goto m
	case 1:
		f = E
		goto g
	default:
	}
	F = 2
	G = l0 - -64
	m.StepsLeft = b - 1
	H = Fn693(m, G, F)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if H == 2 {
		goto n
	}
	f = base.B2i32(H != 0)
g:
	I = 3
	if r != I {
		p = f
		goto c
	}
	J = l0 + 80
	K = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == K {
		goto o
	}
	if L == 1 {
		p = f
		goto c
	}
	g = K
	h = J
	i = I
	j = 15
b:
	m.StepsLeft = b - 1
	Fn672(m, g, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	k = Fn3160(m, D+16, 8477598, 776, 0, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if al != 7 {
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	u = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+16))
	as = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d = ar
	v = as
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aE = Fn3120(m, k, 3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	if N != 0 {
		s = N
		t = p
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = O
	s = O
	t = p
	goto d
o:
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	ah = Fn85(m, J, 8403716, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = ah
	t = f
	goto d
i:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, 3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		g = y
		h = q
		i = q
		j = q
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ac = Fn10596(m, o+C)
	a = m.M
	b = m.StepsLeft
	if ab == ac {
		D = o
		goto k
	}
	g = 9
	h = n
	i = 1
	j = C
	goto b
j:
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, n, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		o = A
		goto f
	}
	g = 9
	h = n
	i = z
	j = 16
	goto b
l:
	p = 0
	goto c
m:
	f = 0
	goto g
n:
	g = 9
	h = G
	i = 2
	j = F
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	am = Fn3120(m, k, 3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	d = d + (aq<<1&8 ^ 24)
	v = v - 1
	goto r
h:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aG&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn734(m, l1, l)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at != 6 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto h
	}
	P = 58
	m.StepsLeft = b - 1
	Q = Fn10588(m, l+16, P)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if au == P {
		goto v
	}
	c = 0
w:
	if c == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	e = R
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c+1)))))
	S = aw - 9
	T = 0
	if base.B2i32(23 < uint32(S))|base.B2i32(int32(1)<<(uint(S)%32)&8388639 == T) == T {
		goto y
	}
	U = e + c + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	V = ay + 16
	m.StepsLeft = b - 1
	w = Fn4501(m, ax, V, c-V)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4669(m, w)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Fn736(m, w, U, aC+X-c-e+15)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
A:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(av)
	goto e
v:
	c = Q
	goto w
y:
	e = e + 1
	goto x
z:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	W = x + 16
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn727(m, l1, W, c-W, U, az+x-c-e+15)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto A
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
	goto u
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ag, c, o, ah, ai, F, aj, G, ak, al, am, an, H, ao, I int32
	var ap, aq, x, ar, as, J, at, K, au, av, y, aw, L, ax, ay, az int32
	var g, aA, aB, h, p, N, z, aC, i, aD, O, aE, A, aF, aG, q int32
	var j, r, P, Q, aH, e, R, k, S, T, U, f, aI, V, W, aJ int32
	var aK, X, l, Y, d, s, t, B, Z, aa, aL, aM, aN, aO, aP, ab int32
	var ac, ad, aQ, aR, u, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, v, C, a5, n, a6, af, a7, D, a8, a9, w int32
	var ba int64
	_ = aW
	E = 0
	ag = m.G0
	c = ag - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	if uint32(l0) <= 2 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
	if l0 != 3 {
		goto b
	}
	g = l1
n:
	if g == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	aB = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto o
	}
	h = aA + 16
p:
	p = c + 20
	if g != 0 {
		z = g
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		z = N
		goto f
	}
	q = 0
c:
	j = q
	r = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	o = Fn4507(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	switch l0 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ai == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn4646(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[21])) = 775
	*(*int32)(unsafe.Add(a, _consts[20])) = o
	m.StepsLeft = b - 1
	Fn1350(m, c+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	ax = Fn4987(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = ax
	goto n
u:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if as == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn4646(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, _consts[24])) = 775
	*(*int32)(unsafe.Add(a, _consts[23])) = o
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	if y == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aw == 0 {
		goto b
	}
	L = y
	goto h
t:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if an == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn4646(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[28])) = 775
	*(*int32)(unsafe.Add(a, _consts[27])) = o
	x = *(*int32)(unsafe.Add(a, _consts[29]))
	if x == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ar != 0 {
		L = x
		goto h
	}
	goto b
o:
	h = 8829857
	goto p
f:
	m.StepsLeft = b - 1
	aC = Fn10603(m, z, h)
	a = m.M
	b = m.StepsLeft
	i = aC + z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aD == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aE = Fn10591(m, i, h)
	a = m.M
	b = m.StepsLeft
	A = aE + i
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aF != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = i
	goto c
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	q = O
	goto c
w:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	q = i
	goto c
k:
	v = c + 20
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if C != 0 {
		goto x
	}
	w = 0
d:
	j = w
	r = ae
	goto q
y:
	if e != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8762000
	u = 0
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	aT = Fn4988(m, aS, u)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aT
	if aB == 0 {
		goto A
	}
B:
	aX = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, c+44, u, c+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto C
	}
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4930(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = r + 1
	goto k
r:
	P = 61
	m.StepsLeft = b - 1
	Q = Fn10588(m, j, P)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aH == P {
		goto E
	}
	e = 0
F:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	R = base.B2i32(l0 != 2)
	if R == 0 {
		goto G
	}
	f = j
H:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aI != 0 {
		goto I
	}
	V = 12726108
J:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if r < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8684674, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
E:
	e = Q
	goto F
G:
	k = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = S - 9
	U = 0
	if base.B2i32(23 < uint32(T))|base.B2i32(int32(1)<<(uint(T)%32)&8388639 == U) == U {
		goto L
	}
	if base.B2i32(S == 0)|base.B2i32(k == e) != 0 {
		ae = r
		goto k
	}
	f = k
	goto H
L:
	k = k + 1
	goto K
I:
	V = 12624232
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e + 1
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(X)
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Y = Fn10596(m, l)
	a = m.M
	b = m.StepsLeft
	if R != X {
		m.StepsLeft = b - 1
		aR = Fn845(m, l, l, Y)
		a = m.M
		b = m.StepsLeft
		u = aR
		goto l
	}
	d = l
	s = Y
	t = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l + t
	if s == 0 {
		goto N
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = s - 1
	if base.B2i32(Z != 37)|base.B2i32(uint32(aa) < 2) != 0 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.StepsLeft = b - 1
	aM = Fn10496(m, aL)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	m.StepsLeft = b - 1
	aO = Fn10496(m, aN)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aP = Fn846(m, d+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aP)
	ab = d + 2
	ac = s - 3
O:
	ad = 1
	d = ab + ad
	s = ac
	t = t + ad
	goto M
P:
	u = t
	goto l
N:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aQ)
	goto P
e:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Z)
	ab = d
	ac = aa
	goto O
A:
	m.StepsLeft = b - 1
	aV = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aW = Fn845(m, f, f, aV)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn857(m, f, a0, a1, c+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto D
x:
	m.StepsLeft = b - 1
	a5 = Fn10603(m, C, h)
	a = m.M
	b = m.StepsLeft
	n = a5 + C
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if a6 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a7 = Fn10591(m, n, h)
	a = m.M
	b = m.StepsLeft
	D = a7 + n
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a8 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = n
	goto d
Q:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	w = af
	goto d
R:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
	w = n
	goto d
}
func Fn1221(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, B, b, C, j, D, E, l, n, F, G, H, o, I, J, K int32
	var L, N, O, P, f, d, p, Q, q, R, r, s, S, t, u, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, v, ah int32
	var ai, aj, ak, al, k, am, an, ao, h, ap, aq, w, x, ar, as, at int32
	var y, z, au, av, aw, ax, ay, az, A, aA, aB, aC, aD, aE, aF, aG int32
	var i int64
	e = 0
	B = m.G0
	b = B - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+68))) = j
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 96
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	l = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	m.StepsLeft = c - 1
	F = Fn704(m, C, 8508368, b+48)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+40))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	m.StepsLeft = c - 1
	J = Fn704(m, H, 8508382, b+16)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	m.StepsLeft = c - 1
	N = Fn704(m, L, 8508345, b)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4472(m, 8431947, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = f - 32
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if q != 0 {
		goto h
	}
i:
	r = f - 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto j
	}
k:
	t = f - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto l
	}
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad - 8
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	if ai != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = c - 1
	Fn1133(m, aj)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn973(m, p)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn973(m, q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn973(m, s)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = c - 1
	Fn977(m, u)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
d:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn1220(m, d, aE, aF)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = c - 1
	Fn4464(m, 8192, 8601864, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	aa = Fn1219(m, d, X, Y, Z, b+96)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	goto b
o:
	af = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = c - 1
	Fn1133(m, af)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k-8))))
	if am == 0 {
		goto p
	}
	m.StepsLeft = c - 1
	h = Fn972(m)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, aq, int32(224))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if x != 0 {
		goto q
	}
	y = w
r:
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if z != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(f-28))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k-16)))
	m.StepsLeft = c - 1
	ay = Fn978(m, ax)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA-8)))
	m.StepsLeft = c - 1
	aC = Fn975(m, aB)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	goto d
p:
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn1133(m, an)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = c - 1
	ar = Fn4987(m, x)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	y = at
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = z
	goto t
}
func Fn1227(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, cp, e, I, cq, H, J, cr, cs, a2, ct, cu, K, a3, a4, a5 int32
	var cv, a6, L, cw, i, g, a7, cx, cy, a8, a9, j, cz, cA, ba, cB int32
	var cC, h, N, cD, d, cE, cF, bb, cG, cH, cI, cJ, cK, c, bc, bd int32
	var O, k, P, l, Q, be, cL, cM, R, bf, bg, bh, S, T, cN, cO int32
	var cP, bi, bj, U, n, V, o, W, bk, cQ, cR, X, bl, bm, bn, Y int32
	var Z, cS, cT, cU, bo, bp, aa, p, ab, q, ac, bq, cV, cW, ad, br int32
	var bs, bt, ae, af, cX, cY, cZ, bu, bv, ag, r, ah, s, ai, bw, c0 int32
	var c1, aj, bx, by, bz, ak, al, c2, c3, c4, bA, bB, am, t, an, u int32
	var ao, bC, c5, c6, ap, bD, bE, bF, aq, ar, c7, c8, c9, bG, bH, as int32
	var v, at, w, au, bI, da, db, av, bJ, bK, bL, aw, ax, dc, dd, de int32
	var bM, bN, ay, x, az, y, aA, bO, df, dg, aB, bP, bQ, bR, aC, aD int32
	var dh, di, dj, bS, bT, aE, z, aF, A, aG, bU, dk, dl, aH, bV, bW int32
	var bX, aI, aJ, dm, dn, do, bY, bZ, aK, B, aL, C, aM, b0, dp, dq int32
	var aN, b1, b2, b3, aO, aP, dr, ds, dt, b4, b5, aQ, D, aR, E, aS int32
	var b6, du, dv, aT, b7, b8, b9, aU, aV, dw, dx, dy, ca, cb, aW, F int32
	var aX, G, aY, cc, dz, dA, aZ, cd, ce, cf, a0, a1, dB, dC, dD, dE int32
	var cg, dF, dG, ch, dH, ci, cj, ck, cl, cm, cn, co, dI int32
	f = 0
	cp = m.G0
	e = cp - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 2047
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(I) {
		goto t
	}
	H = 1
	if I == 0 {
		i = H
		g = f
		goto c
	}
	J = l0 + 48
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cr == 4 {
		goto u
	}
	a2 = 1
	m.StepsLeft = a - 1
	ct = Fn696(m, J, e+8, a2)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if ct != 0 {
		goto e
	}
	ci = 9
	cj = J
	ck = a2
v:
	cl = ci
	cm = cj
	cn = ck
	co = 0
w:
	m.StepsLeft = a - 1
	Fn672(m, cl, cn, 0, co, cm)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
t:
	m.StepsLeft = a - 1
	Fn671(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq == 0 {
		ci = 1
		cj = f
		ck = f
		goto v
	}
b:
	m.StepsLeft = a
	return
c:
	a7 = 0
	cx = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if base.B2i32(i == a7)|base.B2i32(cx != 4096) == a7 {
		goto x
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(b, _consts[35]))
	if a9 == a8 {
		goto y
	}
	j = a9
z:
	cz = *(*int32)(unsafe.Add(b, uint32(j)+4))
	*(*int32)(unsafe.Add(b, uint32(e+12))) = cz
	cA = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	ba = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ba
	m.StepsLeft = a - 1
	Fn4514(m, ba)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	h = cA
	N = a8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if cD <= N {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+8))
	switch d - 4095 {
	case 0:
		goto g
	case 1:
		goto B
	default:
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if d&1 != 0 {
		goto C
	}
D:
	if d&2 != 0 {
		goto E
	}
F:
	if d&4 != 0 {
		goto G
	}
H:
	if d&8 != 0 {
		goto I
	}
J:
	if d&16 != 0 {
		goto K
	}
L:
	if d&32 != 0 {
		goto M
	}
N:
	if d&64 != 0 {
		goto O
	}
P:
	if d&128 != 0 {
		goto Q
	}
R:
	if d&256 != 0 {
		goto S
	}
T:
	if d&512 != 0 {
		goto U
	}
V:
	if d&1024 == 0 {
		goto d
	}
	ca = 8646866
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cb != 0 {
		goto W
	}
	cf = ca
X:
	a0 = cf
	a1 = 0
h:
	m.StepsLeft = a - 1
	dB = Fn10497(m, a1)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	m.StepsLeft = a - 1
	dD = Fn10497(m, dC)
	b = m.M
	a = m.StepsLeft
	if dB-dD != 0 {
		goto d
	}
a:
	dE = *(*int32)(unsafe.Add(b, uint32(j)+12))
	cg = 4
	dF = *(*int32)(unsafe.Add(b, uint32(h+cg)))
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(dE+dF+cg))))
	if dG != 1 {
		goto d
	}
	ch = c
Y:
	m.StepsLeft = a - 1
	Fn735(m, l1, ch)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
d:
	h = h + 8
	N = N + 1
	goto A
e:
	if I != 2 {
		i = H
		g = f
		goto c
	}
	K = l0 - -64
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if a3 != 6 {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(K)))
	if a6 == 0 {
		i = H
		g = f
		goto c
	}
	L = a6
aa:
	cw = *(*int32)(unsafe.Add(b, uint32(L)+12))
	i = base.B2i32(cw != 2)
	g = L + 16
	goto c
u:
	cs = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = cs
	goto e
Z:
	if a3 == 1 {
		i = H
		g = f
		goto c
	}
	a4 = 2
	m.StepsLeft = a - 1
	a5 = Fn689(m, K, a4)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if a5 != 0 {
		L = a5
		goto aa
	}
	cl = 9
	cm = K
	cn = a4
	co = 5
	goto w
x:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8614653, 0)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	goto f
y:
	j = 9192484
	goto z
g:
	cK = *(*int32)(unsafe.Add(b, uint32(h)))
	ch = cK
	goto Y
B:
	cE = *(*int32)(unsafe.Add(b, uint32(j)+12))
	cF = *(*int32)(unsafe.Add(b, uint32(h+4)))
	bb = cE + cF
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(bb+5))))
	cH = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if cG != cH {
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(bb+6))))
	cJ = int32(*(*int8)(unsafe.Add(b, uint32(g)+1)))
	if cI != cJ {
		goto d
	}
	goto g
C:
	bc = 8680955
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bd != 0 {
		goto ab
	}
	bh = bc
ac:
	S = bh
	T = 0
i:
	m.StepsLeft = a - 1
	cN = Fn10497(m, T)
	b = m.M
	a = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	cP = Fn10497(m, cO)
	b = m.M
	a = m.StepsLeft
	if cN-cP == 0 {
		goto a
	}
	goto D
ab:
	O = c + 1
	k = bc
	P = 6
	l = bd
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	be = 0
	if base.B2i32(Q == be)|base.B2i32(P == be) != 0 {
		S = k
		T = l
		goto i
	}
	if l != Q {
		goto ae
	}
af:
	R = 1
	bf = k + R
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bg != 0 {
		O = O + R
		k = bf
		P = P - R
		l = bg
		goto ad
	}
	bh = bf
	goto ac
ae:
	m.StepsLeft = a - 1
	cL = Fn10497(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cM = Fn10497(m, Q)
	b = m.M
	a = m.StepsLeft
	if cL != cM {
		S = k
		T = l
		goto i
	}
	goto af
E:
	bi = 8680963
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bj != 0 {
		goto ag
	}
	bn = bi
ah:
	Y = bn
	Z = 0
j:
	m.StepsLeft = a - 1
	cS = Fn10497(m, Z)
	b = m.M
	a = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	cU = Fn10497(m, cT)
	b = m.M
	a = m.StepsLeft
	if cS-cU == 0 {
		goto a
	}
	goto F
ag:
	U = c + 1
	n = bi
	V = 7
	o = bj
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bk = 0
	if base.B2i32(W == bk)|base.B2i32(V == bk) != 0 {
		Y = n
		Z = o
		goto j
	}
	if o != W {
		goto aj
	}
ak:
	X = 1
	bl = n + X
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bm != 0 {
		U = U + X
		n = bl
		V = V - X
		o = bm
		goto ai
	}
	bn = bl
	goto ah
aj:
	m.StepsLeft = a - 1
	cQ = Fn10497(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cR = Fn10497(m, W)
	b = m.M
	a = m.StepsLeft
	if cQ != cR {
		Y = n
		Z = o
		goto j
	}
	goto ak
G:
	bo = 8680943
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bp != 0 {
		goto al
	}
	bt = bo
am:
	ae = bt
	af = 0
k:
	m.StepsLeft = a - 1
	cX = Fn10497(m, af)
	b = m.M
	a = m.StepsLeft
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	m.StepsLeft = a - 1
	cZ = Fn10497(m, cY)
	b = m.M
	a = m.StepsLeft
	if cX-cZ == 0 {
		goto a
	}
	goto H
al:
	aa = c + 1
	p = bo
	ab = 10
	q = bp
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	bq = 0
	if base.B2i32(ac == bq)|base.B2i32(ab == bq) != 0 {
		ae = p
		af = q
		goto k
	}
	if q != ac {
		goto ao
	}
ap:
	ad = 1
	br = p + ad
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bs != 0 {
		aa = aa + ad
		p = br
		ab = ab - ad
		q = bs
		goto an
	}
	bt = br
	goto am
ao:
	m.StepsLeft = a - 1
	cV = Fn10497(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cW = Fn10497(m, ac)
	b = m.M
	a = m.StepsLeft
	if cV != cW {
		ae = p
		af = q
		goto k
	}
	goto ap
I:
	bu = 8680909
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bv != 0 {
		goto aq
	}
	bz = bu
ar:
	ak = bz
	al = 0
l:
	m.StepsLeft = a - 1
	c2 = Fn10497(m, al)
	b = m.M
	a = m.StepsLeft
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	m.StepsLeft = a - 1
	c4 = Fn10497(m, c3)
	b = m.M
	a = m.StepsLeft
	if c2-c4 == 0 {
		goto a
	}
	goto J
aq:
	ag = c + 1
	r = bu
	ah = 6
	s = bv
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	bw = 0
	if base.B2i32(ai == bw)|base.B2i32(ah == bw) != 0 {
		ak = r
		al = s
		goto l
	}
	if s != ai {
		goto at
	}
au:
	aj = 1
	bx = r + aj
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if by != 0 {
		ag = ag + aj
		r = bx
		ah = ah - aj
		s = by
		goto as
	}
	bz = bx
	goto ar
at:
	m.StepsLeft = a - 1
	c0 = Fn10497(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c1 = Fn10497(m, ai)
	b = m.M
	a = m.StepsLeft
	if c0 != c1 {
		ak = r
		al = s
		goto l
	}
	goto au
K:
	bA = 8680926
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bB != 0 {
		goto av
	}
	bF = bA
aw:
	aq = bF
	ar = 0
m:
	m.StepsLeft = a - 1
	c7 = Fn10497(m, ar)
	b = m.M
	a = m.StepsLeft
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	m.StepsLeft = a - 1
	c9 = Fn10497(m, c8)
	b = m.M
	a = m.StepsLeft
	if c7-c9 == 0 {
		goto a
	}
	goto L
av:
	am = c + 1
	t = bA
	an = 4
	u = bB
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	bC = 0
	if base.B2i32(ao == bC)|base.B2i32(an == bC) != 0 {
		aq = t
		ar = u
		goto m
	}
	if u != ao {
		goto ay
	}
az:
	ap = 1
	bD = t + ap
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bE != 0 {
		am = am + ap
		t = bD
		an = an - ap
		u = bE
		goto ax
	}
	bF = bD
	goto aw
ay:
	m.StepsLeft = a - 1
	c5 = Fn10497(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c6 = Fn10497(m, ao)
	b = m.M
	a = m.StepsLeft
	if c5 != c6 {
		aq = t
		ar = u
		goto m
	}
	goto az
M:
	bG = 8680899
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bH != 0 {
		goto aA
	}
	bL = bG
aB:
	aw = bL
	ax = 0
n:
	m.StepsLeft = a - 1
	dc = Fn10497(m, ax)
	b = m.M
	a = m.StepsLeft
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	m.StepsLeft = a - 1
	de = Fn10497(m, dd)
	b = m.M
	a = m.StepsLeft
	if dc-de == 0 {
		goto a
	}
	goto N
aA:
	as = c + 1
	v = bG
	at = 8
	w = bH
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	bI = 0
	if base.B2i32(au == bI)|base.B2i32(at == bI) != 0 {
		aw = v
		ax = w
		goto n
	}
	if w != au {
		goto aD
	}
aE:
	av = 1
	bJ = v + av
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bK != 0 {
		as = as + av
		v = bJ
		at = at - av
		w = bK
		goto aC
	}
	bL = bJ
	goto aB
aD:
	m.StepsLeft = a - 1
	da = Fn10497(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	db = Fn10497(m, au)
	b = m.M
	a = m.StepsLeft
	if da != db {
		aw = v
		ax = w
		goto n
	}
	goto aE
O:
	bM = 8680932
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bN != 0 {
		goto aF
	}
	bR = bM
aG:
	aC = bR
	aD = 0
o:
	m.StepsLeft = a - 1
	dh = Fn10497(m, aD)
	b = m.M
	a = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	m.StepsLeft = a - 1
	dj = Fn10497(m, di)
	b = m.M
	a = m.StepsLeft
	if dh-dj == 0 {
		goto a
	}
	goto P
aF:
	ay = c + 1
	x = bM
	az = 9
	y = bN
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bO = 0
	if base.B2i32(aA == bO)|base.B2i32(az == bO) != 0 {
		aC = x
		aD = y
		goto o
	}
	if y != aA {
		goto aI
	}
aJ:
	aB = 1
	bP = x + aB
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bQ != 0 {
		ay = ay + aB
		x = bP
		az = az - aB
		y = bQ
		goto aH
	}
	bR = bP
	goto aG
aI:
	m.StepsLeft = a - 1
	df = Fn10497(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dg = Fn10497(m, aA)
	b = m.M
	a = m.StepsLeft
	if df != dg {
		aC = x
		aD = y
		goto o
	}
	goto aJ
Q:
	bS = 8680887
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bT != 0 {
		goto aK
	}
	bX = bS
aL:
	aI = bX
	aJ = 0
p:
	m.StepsLeft = a - 1
	dm = Fn10497(m, aJ)
	b = m.M
	a = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	m.StepsLeft = a - 1
	do = Fn10497(m, dn)
	b = m.M
	a = m.StepsLeft
	if dm-do == 0 {
		goto a
	}
	goto R
aK:
	aE = c + 1
	z = bS
	aF = 6
	A = bT
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bU = 0
	if base.B2i32(aG == bU)|base.B2i32(aF == bU) != 0 {
		aI = z
		aJ = A
		goto p
	}
	if A != aG {
		goto aN
	}
aO:
	aH = 1
	bV = z + aH
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bW != 0 {
		aE = aE + aH
		z = bV
		aF = aF - aH
		A = bW
		goto aM
	}
	bX = bV
	goto aL
aN:
	m.StepsLeft = a - 1
	dk = Fn10497(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dl = Fn10497(m, aG)
	b = m.M
	a = m.StepsLeft
	if dk != dl {
		aI = z
		aJ = A
		goto p
	}
	goto aO
S:
	bY = 8680879
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bZ != 0 {
		goto aP
	}
	b3 = bY
aQ:
	aO = b3
	aP = 0
q:
	m.StepsLeft = a - 1
	dr = Fn10497(m, aP)
	b = m.M
	a = m.StepsLeft
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	m.StepsLeft = a - 1
	dt = Fn10497(m, ds)
	b = m.M
	a = m.StepsLeft
	if dr-dt == 0 {
		goto a
	}
	goto T
aP:
	aK = c + 1
	B = bY
	aL = 6
	C = bZ
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	b0 = 0
	if base.B2i32(aM == b0)|base.B2i32(aL == b0) != 0 {
		aO = B
		aP = C
		goto q
	}
	if C != aM {
		goto aS
	}
aT:
	aN = 1
	b1 = B + aN
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b2 != 0 {
		aK = aK + aN
		B = b1
		aL = aL - aN
		C = b2
		goto aR
	}
	b3 = b1
	goto aQ
aS:
	m.StepsLeft = a - 1
	dp = Fn10497(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dq = Fn10497(m, aM)
	b = m.M
	a = m.StepsLeft
	if dp != dq {
		aO = B
		aP = C
		goto q
	}
	goto aT
U:
	b4 = 8680917
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b5 != 0 {
		goto aU
	}
	b9 = b4
aV:
	aU = b9
	aV = 0
r:
	m.StepsLeft = a - 1
	dw = Fn10497(m, aV)
	b = m.M
	a = m.StepsLeft
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	m.StepsLeft = a - 1
	dy = Fn10497(m, dx)
	b = m.M
	a = m.StepsLeft
	if dw-dy == 0 {
		goto a
	}
	goto V
aU:
	aQ = c + 1
	D = b4
	aR = 7
	E = b5
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	b6 = 0
	if base.B2i32(aS == b6)|base.B2i32(aR == b6) != 0 {
		aU = D
		aV = E
		goto r
	}
	if E != aS {
		goto aX
	}
aY:
	aT = 1
	b7 = D + aT
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if b8 != 0 {
		aQ = aQ + aT
		D = b7
		aR = aR - aT
		E = b8
		goto aW
	}
	b9 = b7
	goto aV
aX:
	m.StepsLeft = a - 1
	du = Fn10497(m, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dv = Fn10497(m, aS)
	b = m.M
	a = m.StepsLeft
	if du != dv {
		aU = D
		aV = E
		goto r
	}
	goto aY
W:
	aW = c + 1
	F = ca
	aX = 2
	G = cb
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	cc = 0
	if base.B2i32(aY == cc)|base.B2i32(aX == cc) != 0 {
		a0 = F
		a1 = G
		goto h
	}
	if G != aY {
		goto a0
	}
s:
	aZ = 1
	cd = F + aZ
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if ce != 0 {
		aW = aW + aZ
		F = cd
		aX = aX - aZ
		G = ce
		goto aZ
	}
	cf = cd
	goto X
a0:
	m.StepsLeft = a - 1
	dz = Fn10497(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn10497(m, aY)
	b = m.M
	a = m.StepsLeft
	if dz != dA {
		a0 = F
		a1 = G
		goto h
	}
	goto s
	goto s
}
func Fn1404(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, W, j, c, X, y, Y, Z, aa, ab, z, ac, ad, p, q, ae int32
	var A, r, B, k, l, af, C, ag, ah, D, s, E, t, g, F, G int32
	var ai, H, I, u, aj, ak, d, n, v, J, al, am, an, K, L, h int32
	var N, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, w, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, O, P, aP int32
	var i, Q, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, R, a0, a1 int32
	var a2, S, a3, f, o, a4, T, a5, a6, a7, U, a8, a9, ba, bb, bc int32
	var V, bd, be, bf, bg, bh, bi, bj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ab, ac, aq, as, au, ax, az, aF, aI, aL, aN, aS, aW, a5, a9
	_, _ = bf, bh
	x = 0
	W = m.G0
	j = W - 16
	m.G0 = j
	m.StepsLeft = a - 1
	c = Fn4978(m, l1&8+24)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	y = c + 16
	if l1 != 0 {
		goto j
	}
k:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+y))) = uint8(Y)
	m.StepsLeft = a - 1
	Z = Fn4769(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 12716056
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if z == 0 {
		goto l
	}
	p = z
m:
	q = *(*int32)(unsafe.Add(b, _consts[36]))
	ae = *(*int32)(unsafe.Add(b, _consts[37]))
	A = *(*int32)(unsafe.Add(b, uint32(q+(ae|p)<<2)))
	if A == -1 {
		goto e
	}
	r = A + q
	B = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if B == c {
		t = r
		goto f
	}
	k = r
	l = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(af != p) != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(b, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != ag {
		goto g
	}
	m.StepsLeft = a - 1
	ah = Fn10583(m, l+16, c+16, C)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		t = k
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if D == -1 {
		goto e
	}
	s = D + q
	E = *(*int32)(unsafe.Add(b, uint32(s)+20))
	if E != c {
		k = s
		l = E
		goto n
	}
	t = s
f:
	g = t
o:
	if g == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if F == 10 {
		goto p
	}
	H = g
	I = F
q:
	if I&255 != 7 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(H)))
	aj = *(*int32)(unsafe.Add(b, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(b, uint32(u)+16))
	d = ak
	n = x
	v = aj
	J = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(u)+8)))
	if al&4 != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)+20))
	an = *(*int32)(unsafe.Add(b, uint32(d)+16))
	K = an
	L = n
	h = am
	N = d + 24
t:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if ao == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(b, _consts[38]))
	if ap == 0 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	au = Fn1306(m, 8708082, 1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn1306(m, l0, aw)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn1306(m, 8707154, 2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if h != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = K
	m.StepsLeft = a - 1
	Fn1392(m, 8402459, j)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	aI = Fn1306(m, 8614304, 2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(b, _consts[38]))
	if aK == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	aN = Fn1306(m, 8723153, 4)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
y:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if O == 10 {
		goto z
	}
	i = d
	Q = O
A:
	switch Q&255 - 6 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	m.StepsLeft = a - 1
	S = Fn4671(m, i)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = S
	o = S
D:
	a4 = *(*int32)(unsafe.Add(b, _consts[38]))
	if a4 == 0 {
		goto E
	}
	U = o + 16
	m.StepsLeft = a - 1
	a8 = Fn10596(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a9 = Fn1306(m, U, a8)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	if f == 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if bb&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(b, uint32(f)))
	V = bc - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = V
	if V != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	be = *(*int32)(unsafe.Add(b, _consts[38]))
	if be == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	bh = Fn1306(m, 8761975, 1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
d:
	d = N
	n = L
	v = v - 1
	J = h
	goto r
a:
	m.StepsLeft = a
	return
j:
	base.MemoryCopy(m, y, l0, l1)
	goto k
c:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.G0 = j + 16
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	ac = Fn4485(m, c)
	b = m.M
	a = m.StepsLeft
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	p = ad
	goto m
e:
	g = 0
	goto o
p:
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(G)+16)))
	H = G + 8
	I = ai
	goto q
s:
	K = n
	L = n + 1
	h = J
	N = d + 16
	goto t
u:
	m.StepsLeft = a - 1
	aq = Fn1306(m, 8648810, 4)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn1306(m, 8664267, 14)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto v
w:
	w = h + 16
	aB = *(*int32)(unsafe.Add(b, _consts[38]))
	if aB == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	aE = Fn10596(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aF = Fn1306(m, w, aE)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
G:
	aC = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn1405(m, w, aC)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = a - 1
	aL = Fn1306(m, 8664117, 19)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
B:
	a2 = *(*int32)(unsafe.Add(b, uint32(i)))
	f = 0
	o = a2
	goto D
C:
	aQ = *(*int32)(unsafe.Add(b, _consts[38]))
	if aQ == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	Fn4451(m, i)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
z:
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(P)+16)))
	i = P + 8
	Q = aP
	goto A
H:
	m.StepsLeft = a - 1
	e = Fn4448(m, i)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aS = Fn1306(m, 8649356, 5)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn1405(m, e+16, aU)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aW = Fn1306(m, 8649369, 6)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if aY&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(e)))
	R = aZ - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = R
	if R != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
E:
	T = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if T == 0 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn1405(m, o+16, T)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto i
I:
	m.StepsLeft = a - 1
	a5 = Fn1306(m, 8649060, 15)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto i
F:
	m.StepsLeft = a - 1
	bf = Fn1306(m, 8747036, 11)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bh, e, K, bi, bj, bk, L, bl, d, bm, aj, ak, bn, q, bo int32
	var al, bp, c, bq, br, am, N, an, bs, bt, ao, O, r, P, ap, aq int32
	var ar, as, s, at, au, av, t, aw, ax, ay, az, u, aA, f, g, o int32
	var h, bu, v, w, Q, R, aB, S, aC, aD, T, x, y, z, j, k int32
	var l, A, B, aE, aF, U, aG, aH, aI, C, D, bv, bw, aJ, bx, V int32
	var by, bz, aK, aL, aM, W, bA, bB, aN, E, bC, bD, X, bE, aO, aP int32
	var bF, aQ, Y, bG, bH, bI, Z, aR, bJ, bK, bL, aS, bM, i, aa, F int32
	var bN, aT, bO, bP, aU, bQ, n, aV, aW, ab, G, ac, ad, aX, aY, ae int32
	var aZ, a0, a1, a2, a3, a4, bR, a5, bS, bT, a6, a7, af, H, ag, ah int32
	var a8, a9, ai, ba, bb, bc, bd, be, bf, bU, bg, p, bV, bW, bX, bY int32
	var I int32
	_ = bw
	J = 0
	bh = m.G0
	e = bh - 32
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, _consts[39]))
	if K == J {
		I = J
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bi == 0 {
		I = J
		goto f
	}
	m.StepsLeft = b - 1
	bj = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(bj) {
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn4987(m, K)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm == 0 {
		goto i
	}
	aj = 58
	m.StepsLeft = b - 1
	ak = Fn10588(m, d, aj)
	a = m.M
	b = m.StepsLeft
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bn == aj {
		goto s
	}
	q = 0
t:
	if q != 0 {
		goto u
	}
	al = 0
v:
	bp = m.G0
	c = bp - 16432
	m.G0 = c
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 46 {
		goto j
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if br != 0 {
		goto j
	}
	am = c + 4112
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	if am == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn10596(m, N)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(bs+1) {
		goto x
	}
	m.StepsLeft = b - 1
	bt = Fn10590(m, am, N)
	a = m.M
	b = m.StepsLeft
	ao = bt
y:
	O = ao
k:
	if O != 0 {
		goto z
	}
j:
	r = c + 4112
	P = 4095
	if (r^d)&3 != 0 {
		goto A
	}
	ap = 0
	if base.B2i32(d&3 == ap)|0 == ap {
		goto B
	}
	f = d
	g = P
	o = 1
	h = r
c:
	if o == 0 {
		C = f
		D = h
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bu == 0)|base.B2i32(uint32(g) < 4) != 0 {
		x = f
		y = h
		z = g
		goto l
	}
	v = f
	w = h
	Q = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = -2139062144
	if (16843008-R|R)&aB != aB {
		j = v
		k = w
		l = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	S = 4
	aC = w + S
	aD = v + S
	T = Q - S
	if 3 < uint32(T) {
		v = aD
		w = aC
		Q = T
		goto C
	}
	x = aD
	y = aC
	z = T
l:
	if z == 0 {
		C = x
		D = y
		goto g
	}
	j = x
	k = y
	l = z
b:
	A = j
	B = k
	aE = l
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aF)
	if aF == 0 {
		C = A
		D = B
		goto g
	}
	U = 1
	aG = B + U
	aH = A + U
	aI = aE - U
	if aI != 0 {
		A = aH
		B = aG
		aE = aI
		goto D
	}
	C = aH
	D = aG
g:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bv)
	m.StepsLeft = b - 1
	bw = Fn10596(m, C)
	a = m.M
	b = m.StepsLeft
z:
	aJ = -1
	m.StepsLeft = b - 1
	bx = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	if 4095 < uint32(bx) {
		p = aJ
		goto d
	}
	V = c + 12320
	m.StepsLeft = b - 1
	by = Fn1421(m, l0, V)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		p = aJ
		goto d
	}
	m.StepsLeft = b - 1
	aK = Fn10596(m, V)
	a = m.M
	b = m.StepsLeft
	aL = aK + 1
	if aL != 0 {
		goto E
	}
F:
	aM = aK
	W = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bA = Fn1419(m, c, c+12320)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto H
	}
	aQ = aM
I:
	Y = c + 8208
	m.StepsLeft = b - 1
	bG = Fn1421(m, c+4112, Y)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bI = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn10596(m, Y)
	a = m.M
	b = m.StepsLeft
	aR = Y + Z
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+bI-1))))
	if bJ == 47 {
		goto J
	}
K:
	bL = 47
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bL)
	aS = Z + 1
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+(c+8208)))) = uint8(bM)
	i = aS
L:
	aa = c + 12320
	m.StepsLeft = b - 1
	F = Fn10596(m, aa)
	a = m.M
	b = m.StepsLeft
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+aQ-1))))
	if bN != 47 {
		n = F
		goto m
	}
	aT = F + aa
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aT-1))))
	if bO == 47 {
		n = F
		goto m
	}
	bP = 47
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bP)
	aU = F + 1
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+aU))) = uint8(bQ)
	n = aU
m:
	aV = c + 12320
	if i == 0 {
		goto M
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if aW == 0 {
		goto N
	}
	ab = c + 8209
	G = aV
	ac = i - 1
	ad = aW
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(ac == aX)|(base.B2i32(ad != aY)|base.B2i32(aY == aX)) != 0 {
		a1 = G
		a2 = ad
		goto P
	}
	ae = 1
	aZ = G + ae
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a0 != 0 {
		ab = ab + ae
		G = aZ
		ac = ac - ae
		ad = a0
		goto O
	}
	a1 = aZ
	a2 = 0
P:
	a3 = a1
	a4 = a2
Q:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = a4 - bR
R:
	if a5 == 0 {
		goto S
	}
	if i != n+1 {
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+i)+uint32(_consts[42]))))
	if bT != 47 {
		goto e
	}
	a6 = c + 12320
	if n == 0 {
		goto T
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if a7 == 0 {
		goto U
	}
	af = c + 8209
	H = a6
	ag = n - 1
	ah = a7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(ag == a8)|(base.B2i32(ah != a9)|base.B2i32(a9 == a8)) != 0 {
		bc = H
		bd = ah
		goto W
	}
	ai = 1
	ba = H + ai
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bb != 0 {
		af = af + ai
		H = ba
		ag = ag - ai
		ah = bb
		goto V
	}
	bc = ba
	bd = 0
W:
	be = bc
	bf = bd
X:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bg = bf - bU
Y:
	if bg == 0 {
		goto h
	}
e:
	p = -1
d:
	m.G0 = c + 16432
	if p != 0 {
		d = al
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	I = 0
f:
	m.G0 = e + 32
	m.StepsLeft = b
	return I
n:
	I = -1
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = 4096
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8460044, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		*(*int32)(unsafe.Add(a, _consts[43])) = 28
		goto n
	}
a:
	m.StepsLeft = b
	return 0
i:
	if l1 != 0 {
		goto Z
	}
o:
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 63
	goto n
s:
	q = ak
	goto t
u:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bo)
	al = q + 1
	goto v
w:
	m.StepsLeft = b - 1
	an = Fn10592(m, N)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		ao = an
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	O = 0
	goto k
x:
	*(*int32)(unsafe.Add(a, _consts[43])) = 68
	O = 0
	goto k
A:
	x = d
	y = r
	z = P
	goto l
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(aq)
	if aq == 0 {
		goto aa
	}
	ar = 4094
	as = c + 4113
	s = d + 1
	if base.B2i32(s&3 == 0)|0 != 0 {
		f = s
		g = ar
		o = 1
		h = as
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = uint8(at)
	if at == 0 {
		j = s
		k = as
		l = ar
		goto b
	}
	au = 4093
	av = c + 4114
	t = d + 2
	if base.B2i32(t&3 == 0)|0 != 0 {
		f = t
		g = au
		o = 1
		h = av
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(aw)
	if aw == 0 {
		j = t
		k = av
		l = au
		goto b
	}
	ax = 4092
	ay = 3
	az = c + 4115
	u = d + ay
	if base.B2i32(u&ay == 0)|0 != 0 {
		f = u
		g = ax
		o = 1
		h = az
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(aA)
	if aA == 0 {
		j = u
		k = az
		l = ax
		goto b
	}
	f = d + 4
	g = 4091
	o = 1
	h = c + 4116
	goto c
aa:
	j = d
	k = r
	l = P
	goto b
E:
	base.MemoryCopy(m, c, V, aL)
	goto F
h:
	p = 0
	goto d
H:
	if W != 0 {
		goto p
	}
	aN = c + 8208
	m.StepsLeft = b - 1
	E = Fn10448(m, c, aN, 4095)
	a = m.M
	b = m.StepsLeft
	if E == -1 {
		goto p
	}
	if E != 0 {
		goto ab
	}
ac:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(bC)
p:
	m.StepsLeft = b - 1
	bD = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn10584(m, c, 47, bD+1)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto e
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bE)
	aO = 1
	aP = X - c + aO
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bF != 0 {
		aM = aP
		W = W - aO
		goto G
	}
	aQ = aP
	goto I
ab:
	base.MemoryCopy(m, c, aN, E)
	goto ac
J:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aR-1))))
	if bK == 47 {
		i = Z
		goto L
	}
	goto K
M:
	a5 = 0
	goto R
N:
	a3 = aV
	a4 = 0
	goto Q
S:
	if uint32(n) <= uint32(i) {
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+i)+uint32(_consts[48]))))
	if bS != 47 {
		p = -1
		goto d
	}
	goto h
T:
	bg = 0
	goto Y
U:
	be = a6
	bf = 0
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	bW = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bW
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8689895, e+16)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, k, Y, v, Z, aa, ab, F, ac, l, G, ad, ae, n, d int32
	var o, af, w, ag, ah, ai, H, aj, I, ak, al, x, p, J, K, y int32
	var e, L, N, O, q, P, am, an, z, r, ao, ap, s, t, aq, Q int32
	var ar, R, as, S, g, A, B, at, u, h, C, f, au, av, aw, i int32
	var ax, T, ay, j, az, U, D, V, W, aA, E, aB int32
	X = m.G0
	c = X - 288
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y == 6 {
		n = l1
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	if v&65280 != 0 {
		goto h
	}
	F = v
i:
	if F&255 == 6 {
		goto j
	}
	l = c + 16
	m.StepsLeft = b - 1
	G = Fn702(m, l, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != 0 {
		n = l
		d = G
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, l)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	V = l
	W = l2
k:
	m.StepsLeft = b - 1
	Fn4647(m, V)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = W
l:
	if E == c {
		goto m
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if af == 6 {
		x = l2
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	if w&65280 != 0 {
		goto n
	}
	H = w
o:
	if H&255 == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	I = Fn702(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if I != 0 {
		x = c
		p = I
		goto c
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = c
q:
	if n != c+16 {
		E = D
		goto l
	}
	V = n
	W = D
	goto k
h:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	F = ab
	goto i
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = c + 16
	d = ac
	goto b
a:
	m.StepsLeft = b
	return
c:
	J = 16
	K = p + J
	y = d + J
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = y + e
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if N == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1567(m, K, N, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = e
	r = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto t
	}
	s = L
u:
	t = d + e + 15
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == t+1 {
		R = s
		goto w
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Q = t - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(c+32)))))
	if ar != 0 {
		t = Q
		goto v
	}
	R = Q + 2
w:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = R
	h = s
	C = as
f:
	f = u - h
	if f == C {
		goto x
	}
	if u == h {
		goto y
	}
	m.StepsLeft = b - 1
	i = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = i + 16
	if f != 0 {
		goto z
	}
A:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(T+f))) = uint8(ay)
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if az&64 != 0 {
		goto B
	}
	U = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	D = x
	goto q
n:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	H = ai
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	x = c
	p = aj
	goto c
g:
	A = d + e + 17
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if g == B {
		goto E
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(A-2))))
	if at == O {
		A = B
		goto D
	}
	u = B
	h = g
	C = e
	goto f
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	q = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == e {
		goto G
	}
	P = q + y
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if am != O {
		g = P
		goto g
	}
	q = q + 1
	goto F
G:
	g = L
	goto g
H:
	S = 1
	z = z - S
	r = r + S
	goto s
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+(c+32)))))
	if ap != 0 {
		goto H
	}
	s = r
	goto u
E:
	u = g
	h = g
	C = e
	goto f
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 != 0 {
		j = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	j = d
	goto d
y:
	aw = *(*int32)(unsafe.Add(a, _consts[49]))
	j = aw
	goto d
z:
	base.MemoryCopy(m, T, h, f)
	goto A
B:
	U = 6
	goto C
m:
	m.StepsLeft = b - 1
	Fn4647(m, E)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1672(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, c, q, D, X, r, Y, Z, E, F, aa, f, s, ab, ac int32
	var G, ad, ae, t, H, I, J, af, K, u, ag, d, k, ah, L, ai int32
	var aj, ak, N, O, al, am, P, i, v, Q, an, ao, l, w, ap, aq int32
	var R, S, x, g, h, y, ar, j, n, o, as, at, au, p, T, U int32
	var V, z, A, B, C, av int32
	e = 0
	W = m.G0
	c = W - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-4) <= 4294967292 {
		goto p
	}
	r = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto q
	}
	E = 1
	m.StepsLeft = b - 1
	F = Fn689(m, r, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if F != 0 {
		f = F
		goto h
	}
	z = 9
	A = r
	B = E
	C = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, z, B, 0, C, A)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return
j:
	z = T
	A = U
	B = V
	C = 0
	goto i
p:
	D = 1
	m.StepsLeft = b - 1
	Fn671(m, D, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		T = D
		U = e
		V = e
		goto j
	}
a:
	m.StepsLeft = b
	return
h:
	if q == 1 {
		goto k
	}
	s = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto r
	}
	G = 2
	m.StepsLeft = b - 1
	ad = Fn696(m, s, c+12, G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto l
	}
	T = 9
	U = s
	V = G
	goto j
q:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	f = Z
	goto h
c:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch ah {
	case 0:
		goto s
	case 1, 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8536182, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
k:
	d = e
	k = 0
	goto c
l:
	if q != 3 {
		goto k
	}
	t = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H != 6 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 0 {
		u = K
		goto m
	}
	d = e
	k = 0
	goto c
r:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = u + 16
	k = ag
	goto c
u:
	if H == 1 {
		d = e
		k = 0
		goto c
	}
	I = 3
	m.StepsLeft = b - 1
	J = Fn689(m, t, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if J != 0 {
		u = J
		goto m
	}
	z = 9
	A = t
	B = I
	C = 5
	goto i
n:
	if d != 0 {
		goto v
	}
	P = O
w:
	i = f + 16
	v = P + i
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if Q != 45 {
		goto x
	}
	if d == 0 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	if ao != 0 {
		l = i
		goto e
	}
d:
	l = f + 17
e:
	w = v - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ap == 45 {
		goto y
	}
	x = v
z:
	g = l
	h = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) <= uint32(g) {
		goto B
	}
	if y != 0 {
		goto C
	}
D:
	j = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = j + g
	if uint32(x) <= uint32(n) {
		goto o
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(o|32-97) < 26 {
		goto f
	}
	if d != 0 {
		goto F
	}
G:
	if o == 45 {
		goto f
	}
	if o != 39 {
		goto o
	}
f:
	j = j + 1
	goto E
t:
	m.StepsLeft = b - 1
	aj = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		goto b
	}
	O = N
	goto n
s:
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L != 0 {
		O = L
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
v:
	m.StepsLeft = b - 1
	Fn1567(m, d, k, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = am
	goto w
x:
	if Q != 39 {
		l = i
		goto e
	}
	if d == 0 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if an == 0 {
		goto d
	}
	l = i
	goto e
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	if aq != 0 {
		goto H
	}
	R = w
I:
	if d != 0 {
		goto J
	}
	S = w
K:
	x = S
	goto z
H:
	R = v
	goto I
J:
	S = R
	goto K
B:
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
C:
	ar = *(*int32)(unsafe.Add(a, _consts[50]))
	if ar != 0 {
		goto b
	}
	goto D
L:
	if uint32(n) <= uint32(g) {
		p = h
		goto g
	}
	switch y - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	p = h + 1
g:
	g = n + 1
	h = p
	goto A
o:
	goto L
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+o))))
	if as != 0 {
		goto f
	}
	goto G
N:
	m.StepsLeft = b - 1
	Fn732(m, l1, g-i, g, j)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = h
	goto g
M:
	m.StepsLeft = b - 1
	Fn736(m, l1, g, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = h
	goto g
}
func Fn1810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, al, am, d, o, w, H, an, ao, ap, k, e, I, J, K, aq int32
	var f, L, x, N, ar, O, y, P, p, q, as, Q, at, au, R, z int32
	var S, A, h, T, av, aw, ax, ay, az, aA, aB, U, aC, V, aD, W int32
	var X, r, aE, aF, g, Y, aG, aH, aI, aJ, B, aK, c, C, s, t int32
	var aL, aM, aN, aO, aP, aQ, u, aR, Z, aS, aT, i, aU, aV, aa, aW int32
	var aX, D, aY, aZ, a0, ab, a1, v, l, a2, a3, a4, a5, a6, a7, ac int32
	var a8, E, a9, ba, bb, ad, bc, bd, be, bf, ae, bg, bh, af, bi, ag int32
	var j, bj, bk, n, ah, F, bl, ai, bm, aj, ak int32
	var bn int64
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = am
	o = G
	w = al
	H = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto s
	}
	ag = 1
t:
	m.StepsLeft = b
	return ag
e:
	d = J
	o = I
	w = w - 1
	H = e
	goto r
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if bj == 0 {
		goto l
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(bk != 10)|base.B2i32(ah != 1) == 0 {
		goto u
	}
	aj = ah
	ak = n
v:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
l:
	goto e
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an&4 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = ap
	e = ao
	I = o
	J = d + 24
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 0 {
		goto e
	}
	if K == 10 {
		goto y
	}
	f = d
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != 0 {
		goto A
	}
	if L != 7 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az&4 != 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aD|k)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto f
	}
	r = X + V
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k == aE {
		goto D
	}
E:
	W = r + 12
	goto C
w:
	k = o
	e = H
	I = o + 1
	J = d + 16
	goto x
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aq + 8
	goto z
g:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if aM&32 != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if aO&32 != 0 {
		goto m
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aP != 10 {
		goto F
	}
	if t == 0 {
		v = s
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ != u {
		i = u
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aR&1 == 0 {
		i = u
		goto h
	}
m:
	Z = 0
	m.StepsLeft = b - 1
	Fn4470(m, Z, 8581762, Z)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	c = B
	C = aK + 8
	s = 10
	t = 1
	goto g
A:
	if L != 7 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(x+(N|ar)<<2)))
	if O == -1 {
		goto o
	}
	y = O + x
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == e {
		A = y
		goto p
	}
	p = y
	q = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(as != N) != 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != at {
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn10583(m, q+16, e+16, Q)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		A = p
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if R == -1 {
		goto o
	}
	z = R + x
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != e {
		p = z
		q = S
		goto G
	}
	A = z
p:
	h = A
H:
	if h == 0 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch T - 7 {
	case 0:
		c = h
		C = h
		s = T
		t = 0
		goto g
	default:
	case 3:
		goto I
	}
i:
	m.StepsLeft = b - 1
	ax = Fn4537(m, l0, e, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = ax
	goto k
o:
	h = 0
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if aw == 7 {
		B = h
		goto n
	}
	goto i
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	aI = Fn4553(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
	goto k
J:
	if g == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Y - 7 {
	case 0:
		c = g
		C = g
		s = Y
		t = 0
		goto g
	default:
		goto c
	case 3:
		goto K
	}
j:
	goto J
f:
	g = 0
	goto j
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA) <= uint32(k) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aB + k<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aC != 0 {
		g = U
		goto j
	}
	goto f
D:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aF == 0 {
		g = r
		goto j
	}
	goto E
K:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH == 7 {
		B = g
		goto n
	}
	goto c
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 != 0 {
		goto L
	}
M:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a9 != 0 {
		goto N
	}
	ad = E
O:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bd = Fn1810(m, bc, ad)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bf != 0 {
		goto P
	}
Q:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bh != 0 {
		goto R
	}
S:
	if bd != 0 {
		goto e
	}
	ag = 0
	goto t
d:
	if v&255 != 7 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(a2) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn4533(m, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a5&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 - 1
	goto b
h:
	bn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aV - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa == 0 {
		goto T
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&255 == 7 {
		goto U
	}
	if D&65280 == 0 {
		v = D
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	goto b
F:
	if t == 0 {
		v = s
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aT
	goto h
T:
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = aX
	goto d
U:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aZ = Fn4533(m, aY)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	goto b
L:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8 | 32
	goto M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ba | 32
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bb
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bg & -33
	goto Q
R:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bi & -33
	goto S
u:
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if ai&65280 == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = bm
	ak = F
	goto v
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, X, c, Y, s, t, p, u, Z, aa, ab, v, ac, ad, ae, af int32
	var d, w, l, x, q, y, n, z, A, ag, ah, B, C, D, g, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, E, F, G, j, as, H, I int32
	var J, K, at, au, av, aw, ax, ay, L, az, h, N, aA, aB, aC, aD int32
	var O, P, k, r, i, aE, Q, R, S, aF, T, aG, aH, aI, aJ, f int32
	var U, aK, aL, aM, V, aN, W, aO, aP, aQ, aR, aS, aT, o int32
	e = 0
	X = m.G0
	c = X - 112
	m.G0 = c
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if Y != 0 {
		o = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s | t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	p = l1 + 8
	u = s & t
	m.StepsLeft = b - 1
	Z = Fn1978(m, l0, p, c+12, u)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ae == 0 {
		D = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = af
	w = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		D = w
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		n = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	n = q
f:
	if n == 0 {
		goto l
	}
	A = n
m:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != 0 {
		goto o
	}
	C = l2
p:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	d = l
	w = l
	goto j
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == 0 {
		o = e
		goto b
	}
	v = 0
	m.StepsLeft = b - 1
	Fn10345(m, v, 2, 8565340, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1979(m, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = e
	goto b
e:
	m.StepsLeft = b - 1
	g = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	al = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	am = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	an = Fn82(m, l2, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 265
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aq = Fn82(m, l3, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 265
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	if l4 != 0 {
		goto q
	}
	F = D
	G = 1
r:
	m.StepsLeft = b - 1
	j = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	H = 2
	I = l5 & H
	if int32(uint32(I)>>1) != 0 {
		goto s
	}
	J = H
t:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	K = c + 96
	m.StepsLeft = b - 1
	at = Fn3202(m, p, K, c+80, 4, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	switch at + 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		h = e
	}
d:
	N = c + 48
	if l4 != 0 {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P == 0 {
		goto g
	}
	if I|base.B2i32(h != 1) == 0 {
		goto y
	}
	T = 0
	m.StepsLeft = b - 1
	Fn10345(m, T, 2, 8565340, T)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1979(m, l2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	if h == 2 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1979(m, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn786(m, aK, U, f+16, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	W = aN - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto c
	}
	if V&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, N)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aT&-129 | u
	o = h
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	n = x
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto n
	}
	A = z
	goto m
o:
	C = B
	goto p
q:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	F = E
	G = 4
	goto r
s:
	J = 3
	goto t
u:
	L = 0
	m.StepsLeft = b - 1
	Fn10345(m, L, 2, 8488687, L)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = e
	goto d
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if aw == 0 {
		h = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn4659(m, c+80)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+80))
	h = ay
	goto d
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aA == 4 {
		goto A
	}
	m.StepsLeft = b - 1
	aC = Fn4660(m, N, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = aC
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	goto x
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = aB
	goto B
y:
	k = l1 + 48
	r = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	i = Fn1376(m, r)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i != Q {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = aF
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R != 0 {
		goto F
	}
	S = k
G:
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	goto E
F:
	S = R
	goto G
z:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2139(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bi, o, ad, bj, ae, bk, t, bl, af, ag, bm, bn, C, ah, bo int32
	var D, bp, E, F, G, H, bq, br, bs, bt, k, p, I, J, ai, aj int32
	var bu, bv, K, ak, al, bw, bx, am, by, an, bz, d, L, c, bA, bB int32
	var ao, ap, aq, bC, ar, bD, as, N, at, au, av, e, bE, q, bF, aw int32
	var ax, O, ay, az, P, aA, aB, aC, Q, aD, g, l, u, aE, aF, aG int32
	var R, aH, aI, S, v, aJ, T, w, x, U, aK, aL, aM, aN, bG, f int32
	var bH, aO, aP, aQ, V, aR, aS, aT, W, aU, X, aV, Y, aW, aX, h int32
	var n, y, aY, aZ, a0, Z, a1, a2, aa, z, a3, ab, A, B, ac, a4 int32
	var a5, a6, a7, bI, bJ, bK, bL, r, a8, a9, ba, bb, bc, bM, bN, bO int32
	var bP, bQ, i, bR, bd, bS, be, bT, j, bU, bf, bV, bg, bW, bh int32
	_ = bI
	s = 0
	bi = m.G0
	o = bi - 16
	m.G0 = o
	ad = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bj != ad {
		goto p
	}
	t = l0 + 48
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bl != 6 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	C = bn
r:
	ah = 16
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = C + ah
	m.StepsLeft = b - 1
	bp = Fn10596(m, D)
	a = m.M
	b = m.StepsLeft
	if bo == bp {
		goto s
	}
	E = 9
	F = t
	G = 1
	H = ah
j:
	m.StepsLeft = b - 1
	Fn672(m, E, G, 0, H, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	m.G0 = o + 16
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	br = Fn1424(m, D)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto t
	}
	bt = m.G0
	k = bt - 160
	m.G0 = k
	p = -1
	m.StepsLeft = b - 1
	I = Fn10440(m, D, k+156, 29503472, 29503476, 1)
	a = m.M
	b = m.StepsLeft
	if I == p {
		r = p
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	ai = k + 8
	aj = 0
	if I != -2 {
		goto u
	}
v:
	bv = m.G0
	K = bv - 16
	m.G0 = K
	m.StepsLeft = b - 1
	ak = Fn10440(m, J, K+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	al = -1
	if ak == al {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	bx = Fn10438(m, ak, bw, ai, aj)
	a = m.M
	b = m.StepsLeft
	am = bx
x:
	m.G0 = K + 16
	an = am
y:
	if an == -1 {
		r = p
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if bz&61440 != 16384 {
		goto z
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+156))
	m.StepsLeft = b - 1
	L = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bA != 46 {
		goto k
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB != 0 {
		goto k
	}
	ao = 1
	ap = L + ao
	as = ap
	N = 0
	at = ap
	au = ao
	av = 0
A:
	m.StepsLeft = b - 1
	e = Fn10607(m, as+av+1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto B
	}
	bE = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bE)
	q = e + 1
	if (d^q)&3 != 0 {
		goto C
	}
	if d&3 == 0 {
		g = d
		l = q
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aw)
	if aw == 0 {
		goto b
	}
	ax = e + 2
	O = d + 1
	if O&3 == 0 {
		goto D
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay == 0 {
		goto b
	}
	bh = 3
	az = e + bh
	P = d + 2
	if P&bh == 0 {
		goto E
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	if aA == 0 {
		goto b
	}
	aB = 3
	aC = e + 4
	Q = d + aB
	if Q&aB == 0 {
		goto F
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD == 0 {
		goto b
	}
	g = d + 4
	l = e + 5
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = -2139062144
	if (16843008-u|u)&aE != aE {
		T = g
		w = u
		x = l
		goto l
	}
	aF = g
	aG = u
	R = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	aH = 4
	aI = R + aH
	S = aF + aH
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = -2139062144
	if (16843008-v|v)&aJ == aJ {
		aF = S
		aG = v
		R = aI
		goto G
	}
	T = S
	w = v
	x = aI
l:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(w)
	if w&255 == 0 {
		goto b
	}
	U = T + 1
	aK = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	aM = aK + aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aN)
	if aN != 0 {
		U = U + aL
		aK = aM
		goto H
	}
b:
	if N != 0 {
		goto I
	}
J:
	if au == 0 {
		goto K
	}
L:
	bI = 12619764
	bJ = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if bK != 0 {
		goto M
	}
N:
	bL = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(bL)
	r = 0
d:
	m.G0 = k + 160
	if r != 0 {
		goto O
	}
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	if i == 0 {
		goto m
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bR == 47 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bd&64 != 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	be = bS - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto h
	}
	if bd&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
m:
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	if j == 0 {
		goto n
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bU == 47 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&64 != 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = bV - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto i
	}
	if bf&128 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
p:
	ae = 1
	m.StepsLeft = b - 1
	Fn671(m, ae, ae)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		E = ad
		F = s
		G = s
		H = s
		goto j
	}
a:
	m.StepsLeft = b
	return
q:
	af = 1
	m.StepsLeft = b - 1
	ag = Fn689(m, t, af)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ag != 0 {
		C = ag
		goto r
	}
	E = 9
	F = t
	G = af
	H = 16
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
R:
	m.StepsLeft = b - 1
	by = Fn10438(m, I, J, ai, aj)
	a = m.M
	b = m.StepsLeft
	an = by
	goto y
u:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bu != 47 {
		goto R
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[43])) = 44
	am = al
	goto x
z:
	*(*int32)(unsafe.Add(a, _consts[43])) = 54
	r = p
	goto d
k:
	aq = L + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ar = base.B2i32(bC != 0)
	m.StepsLeft = b - 1
	bD = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	as = aq + ar
	N = ar
	at = aq
	au = s
	av = bD
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	r = p
	goto d
C:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = d
	w = bF
	x = q
	goto l
D:
	g = O
	l = ax
	goto e
E:
	g = P
	l = az
	goto e
F:
	g = Q
	l = aC
	goto e
I:
	bG = 47
	*(*uint8)(unsafe.Add(a, uint32(e+at))) = uint8(bG)
	goto J
K:
	f = L + q + N
	if (c^f)&3 != 0 {
		goto S
	}
	if c&3 == 0 {
		h = c
		n = f
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aO)
	if aO == 0 {
		goto c
	}
	aP = 1
	aQ = f + aP
	V = c + aP
	if V&3 == 0 {
		goto T
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aR)
	if aR == 0 {
		goto c
	}
	aS = 2
	aT = f + aS
	W = c + aS
	if W&3 == 0 {
		goto U
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	if aU == 0 {
		goto c
	}
	X = 3
	aV = f + X
	Y = c + X
	if Y&X == 0 {
		goto V
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(aW)
	if aW == 0 {
		goto c
	}
	aX = 4
	h = c + aX
	n = f + aX
f:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = -2139062144
	if (16843008-y|y)&aY != aY {
		ab = h
		A = y
		B = n
		goto o
	}
	aZ = h
	a0 = y
	Z = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0
	a1 = 4
	a2 = Z + a1
	aa = aZ + a1
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = -2139062144
	if (16843008-z|z)&a3 == a3 {
		aZ = aa
		a0 = z
		Z = a2
		goto W
	}
	ab = aa
	A = z
	B = a2
o:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(A)
	if A&255 == 0 {
		goto c
	}
	ac = ab + 1
	a4 = B
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 1
	a6 = a4 + a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	if a7 != 0 {
		ac = ac + a5
		a4 = a6
		goto X
	}
c:
	goto L
S:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ab = c
	A = bH
	B = f
	goto o
T:
	h = V
	n = aQ
	goto f
U:
	h = W
	n = aT
	goto f
V:
	h = Y
	n = aV
	goto f
M:
	m.StepsLeft = b - 1
	Fn10608(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	a8 = *(*int32)(unsafe.Add(a, _consts[43]))
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a9 == 0 {
		goto Y
	}
	bb = a9
Z:
	if uint32(a8) <= 76 {
		goto aa
	}
	bc = 0
ab:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[61]))))
	bN = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	m.StepsLeft = b - 1
	bO = Fn10499(m, bM+11740984, bN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	bP = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bP
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693742, o)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
Y:
	ba = 29503808
	*(*int32)(unsafe.Add(a, _consts[60])) = ba
	bb = ba
	goto Z
aa:
	bc = a8
	goto ab
P:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
Q:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn2141(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, c, x, y, Z, i, aa, z, A, ab, B, ac, j, C, D int32
	var ad, E, F, k, ae, af, G, ag, ah, H, I, J, l, n, o, p int32
	var ai, aj, K, L, ak, N, al, am, an, ao, ap, aq, q, e, r, s int32
	var ar, O, as, at, au, av, aw, ax, P, Q, ay, az, aA, aB, aC, R int32
	var f, g, aD, S, aE, aF, aG, aH, T, d, U, aI, aJ, t, u, aK int32
	var aL, aM, V, v, w, W, aN, aO, X, aP, aQ int32
	_ = aG
	h = 0
	Y = m.G0
	c = Y - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto i
	}
	i = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		j = B
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, 12))
	E = 0
	F = ac
k:
	if x == 1 {
		goto c
	}
	k = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 4 {
		goto l
	}
	G = 2
	m.StepsLeft = b - 1
	ag = Fn696(m, k, c+220, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto c
	}
	H = k
	I = G
	J = 0
m:
	l = 9
	n = H
	o = I
	p = J
f:
	m.StepsLeft = b - 1
	Fn672(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
c:
	if 4096 <= uint32(F) {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if K&-1073746109 != 0 {
		goto o
	}
	N = c + 172
	base.MemoryFill(m, N, int32(0), int32(48))
	m.StepsLeft = b - 1
	al = Fn2117(m, E+16, K&4284, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch al + 3 {
	case 0:
		goto d
	default:
	case 3:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		l = y
		n = h
		o = h
		p = h
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	ad = Fn10596(m, j+C)
	a = m.M
	b = m.StepsLeft
	if D == ad {
		E = j
		F = D
		goto k
	}
	l = 9
	n = i
	o = 1
	p = C
	goto f
j:
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, i, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		j = A
		goto e
	}
	H = i
	I = z
	J = 16
	goto m
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = af
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4096
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8438838, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	L = 0
	m.StepsLeft = b - 1
	Fn10345(m, L, 2, 8505497, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	m.StepsLeft = b - 1
	ap = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	q = 0
	e = q
	r = q
	s = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if uint32(ar) <= uint32(s) {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, _consts[39]))
	if O == 0 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+188))
	au = *(*int32)(unsafe.Add(a, uint32(at+e)))
	m.StepsLeft = b - 1
	av = Fn1422(m, au, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		T = 1
		goto t
	}
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	if ax&64 != 0 {
		goto u
	}
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	R = *(*int32)(unsafe.Add(a, uint32(aC+e)))
	m.StepsLeft = b - 1
	f = Fn10596(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	S = g + 16
	if f != 0 {
		goto w
	}
x:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aG = Fn4552(m, aF, c+152)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	T = r
t:
	e = e + 4
	r = T
	s = s + 1
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
p:
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ao != 0 {
		goto q
	}
	goto d
s:
	d = c + 172
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U != 0 {
		goto y
	}
z:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aM != 0 {
		goto A
	}
B:
	if r&1 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if aP != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	P = c + 8
	Q = 0
	base.MemoryFill(m, P, Q, int32(144))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+188))
	az = *(*int32)(unsafe.Add(a, uint32(ay+e)))
	m.StepsLeft = b - 1
	aA = Fn10672(m, az, P, Q)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aB&61440 != 16384 {
		goto h
	}
	goto v
w:
	base.MemoryCopy(m, S, R, f)
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U + aI<<2
	u = aJ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
		m.StepsLeft = b - 1
		Fn10608(m, aL)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn10608(m, aK)
	a = m.M
	b = m.StepsLeft
	t = t + 4
	u = u - 1
	goto C
A:
	V = 0
	v = V
	w = V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(uint32(aN) <= uint32(w)) {
		aO = *(*int32)(unsafe.Add(a, uint32(v+W)))
		m.StepsLeft = b - 1
		Fn10608(m, aO)
		a = m.M
		b = m.StepsLeft
		v = v + 4
		w = w + 1
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn10608(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto B
	goto E
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, S, j, k, T, l, n, U, o, V, W, X, p, Y, Z int32
	var aa, q, r, e, d, s, ab, ac, f, t, c, u, v, w, x, ad int32
	var y, z, ae, A, B, C, D, af, ag, ah, E, ai, F, aj, G, H int32
	var ak, I, J, al, K, am, an, ao, L, g, N, O, P, Q, R int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if S == i {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto j
	}
	q = h
	r = 0
k:
	e = r
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto l
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l1 != 0 {
		goto n
	}
	c = t<<8 + d
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto p
	}
	v = c - 56320
	if uint32(v) <= 1023 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ae) < uint32(A+B) {
		goto r
	}
	D = A << 2
	if D != 0 {
		goto s
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = ag + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(ai) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
a:
	m.StepsLeft = b
	return 15
e:
	R = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	m.StepsLeft = b
	return R
d:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return Q
h:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == j {
		Q = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(T) < uint32(l+n) {
		goto u
	}
	o = l << 2
	if o != 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + X
	goto i
u:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(U)
	goto a
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, V+n<<2, k, o)
	goto w
x:
	q = p - 1
	r = 1
	goto k
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(Y) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(Z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto x
y:
	P = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O + 1
	Q = P
	goto f
g:
	N = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(N) < uint32(l3) {
		goto z
	}
	goto y
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(s) {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ac) <= uint32(ab) {
		goto a
	}
	g = s
	goto g
A:
	m.StepsLeft = b
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(L) {
		goto e
	}
	g = L
	goto g
b:
	e = 0
	goto c
p:
	if c&-2048 != 55296 {
		goto C
	}
	G = 56320
	if c&G != G {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ak) < uint32(I+J) {
		goto D
	}
	K = I << 2
	if K != 0 {
		goto E
	}
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an + ao
	goto b
n:
	c = d<<8 | t
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad+w<<2))) = x
	goto b
r:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + C
	goto a
s:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, af+B<<2, z, D)
	goto t
C:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+F<<2))) = c
	goto b
D:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(al)
	goto a
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, am+J<<2, H, K)
	goto F
z:
	e = 1
	d = O
	goto c
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ax, c, o, p, d, ay, i, C, D, az, s, aA, aB, aC, E int32
	var aD, aE, aF, aG, F, G, aH, aI, aJ, aK, t, q, u, H, I, J int32
	var aL, K, L, N, O, P, v, Q, R, S, T, aM, U, w, V, W int32
	var X, aN, Y, aO, aP, Z, x, y, aa, h, aQ, aR, aS, aT, aU, l int32
	var aV, r, aW, e, j, f, ab, ac, ad, ae, aX, af, ag, aY, aZ, a0 int32
	var a1, k, g, ah, ai, aj, ak, a2, al, am, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, n int32
	var an, ao, bb, bc, bd, be, bf, ap, aq, ar, bg, bh, bi, bj, bk, bl int64
	var bm, as, bn, at, au, av, bo, bp, bq, br, bs, bt, bu, aw, z, A int64
	var bv, bw int64
	_, _, _, _ = aD, aV, a5, a9
	B = 0
	ax = m.G0
	c = ax - 704
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = B
	o = -1
	if l3 == B {
		n = o
		goto b
	}
	p = 0
	m.StepsLeft = b - 1
	d = Fn2773(m, l0, l1, p, l4, p, c+700, p, p)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if d != 0 {
		goto f
	}
	if i == 0 {
		n = o
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn2672(m, i)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if d == 0 {
		n = o
		goto b
	}
	m.StepsLeft = b - 1
	a9 = Fn3120(m, d, 3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = o
b:
	m.G0 = c + 704
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 420
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if C != 0 {
		goto g
	}
	D = 8683458
h:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761607, c - -64)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = c + 176
	m.StepsLeft = b - 1
	aA = Fn2774(m, d, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(aA-300) < 4294967196 {
		goto i
	}
	E = 16457
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aC | E
	m.StepsLeft = b - 1
	aD = Fn3130(m, d, 8761843, 8)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn2774(m, d, s)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if uint32(aF-300) < 4294967196 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if F != 0 {
		goto k
	}
	G = 8683458
l:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761597, c+48)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn2774(m, d, s)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if uint32(aI-300) <= 4294967195 {
		goto m
	}
	t = c + 176 | 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = t + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	H = u & 255
	if base.B2i32(H == 32)|base.B2i32(4294967290 < uint32(u-14)) != 0 {
		t = q
		goto n
	}
	I = 1
	switch H - 43 {
	case 0:
		J = I
		goto e
	default:
	case 2:
		goto o
	}
	K = q - 1
	L = u
	N = I
p:
	O = 0
	P = L - 48
	if uint32(P) <= 9 {
		goto q
	}
	w = O
r:
	if N != 0 {
		goto s
	}
	V = w
t:
	an = base.I64_extend_i32_s(V)
u:
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = an
	W = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if W != 0 {
		goto v
	}
	X = 8683458
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	m.StepsLeft = b - 1
	Fn3138(m, d, 8761587, c+32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = c + 176
	m.StepsLeft = b - 1
	aO = Fn2774(m, d, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 213 {
		goto c
	}
	Z = Y | 3
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = Z + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32((y-58)&255) < 246 {
		goto y
	}
	aa = 0
z:
	if aa != 0 {
		Z = x
		goto x
	}
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 132
	h = c + 128
	*(*int32)(unsafe.Add(a, uint32(c+20))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 148
	m.StepsLeft = b - 1
	aQ = Fn10566(m, x, 8602891, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 6 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aS - 1900
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = -1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aT - 1
	aU = m.G0
	l = aU - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ao = 1000000000
	m.StepsLeft = b - 1
	aV = Fn10427(m, 0, ao, l+8)
	a = m.M
	b = m.StepsLeft
	bb = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bc = base.I64_div_u_s(bb, ao)
	m.G0 = l + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bc
	r = c + 80
	bd = *(*int64)(unsafe.Add(a, uint32(c+72)))
	m.StepsLeft = b - 1
	aW = Fn10474(m, bd, r)
	a = m.M
	b = m.StepsLeft
	if aW < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 11742710
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	e = r
B:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	be = *(*int64)(unsafe.Add(a, uint32(c)+72))
	j = m.G0
	f = j + -64
	m.G0 = f
	m.StepsLeft = b - 1
	bf = Fn10478(m, e)
	a = m.M
	b = m.StepsLeft
	ab = j + -16
	ac = j + -12
	ad = j + -52
	ae = j + -8
	m.StepsLeft = b - 1
	Fn10475(m, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ag != aY {
		goto C
	}
	ap = 0
D:
	if 0 <= ag {
		goto E
	}
	aq = 0
F:
	ar = bf - (aq + base.I64_extend_i32_s(af))
	m.StepsLeft = b - 1
	Fn10475(m, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	bg = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	m.StepsLeft = b - 1
	aZ = Fn10474(m, ar+bg, j+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= aZ {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 61
	as = -1
H:
	m.G0 = f - -64
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a1 + base.I32_wrap_i64(be-as)
	k = m.G0
	g = k + -64
	m.G0 = g
	m.StepsLeft = b - 1
	bn = Fn10478(m, h)
	a = m.M
	b = m.StepsLeft
	ah = k + -16
	ai = k + -12
	aj = k + -52
	ak = k + -8
	m.StepsLeft = b - 1
	Fn10475(m, ah, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)+52))
	am = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if am != a3 {
		goto I
	}
	at = 0
J:
	if 0 <= am {
		goto K
	}
	au = 0
L:
	av = bn - (au + base.I64_extend_i32_s(al))
	m.StepsLeft = b - 1
	Fn10475(m, ah, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	bo = int64(*(*int32)(unsafe.Add(a, uint32(g)+52)))
	m.StepsLeft = b - 1
	a4 = Fn10474(m, av+bo, k+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= a4 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 61
	aw = -1
N:
	m.G0 = g - -64
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = aw
O:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	A = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	bw = base.I64_div_s(bv+4095, int64(4096))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = base.I64_extend32_s(bw)
	m.StepsLeft = b - 1
	a5 = Fn3120(m, d, 3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2672(m, i)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = 0
	goto b
g:
	D = C + 16
	goto h
i:
	E = 32768
	goto j
k:
	G = F + 16
	goto l
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if aK&64 != 0 {
		an = 0
		goto u
	}
	goto d
e:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	K = q
	L = aL
	N = J
	goto p
o:
	J = 0
	goto e
q:
	v = K + 1
	Q = P
	R = O
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 10
	T = R*S - Q
	aM = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	U = aM - 48
	if uint32(U) < uint32(S) {
		v = v + 1
		Q = U
		R = T
		goto P
	}
	w = T
	goto r
s:
	V = 0 - w
	goto t
v:
	X = W + 16
	goto w
c:
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = -1
	goto O
y:
	aa = y
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[43])) = 61
	e = 0
	goto B
C:
	ap = base.I64_extend_i32_s(aX - af)
	goto D
E:
	aq = ap
	goto F
G:
	bh = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bm
	as = ar
	goto H
I:
	at = base.I64_extend_i32_s(a2 - al)
	goto J
K:
	au = at
	goto L
M:
	bp = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = bu
	aw = av
	goto N
}
func Fn2886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, c, n, R, x, S, T, o, U, V, W, X, y, z, A int32
	var B, p, C, Y, Z, D, aa, ab, q, r, ac, ad, E, ae, af, F int32
	var j, ag, ah, k, ai, aj, ak, h, g, s, al, e, am, an, ao, ap int32
	var aq, d, G, H, I, J, ar, as, at, au, l, av, K, i, aw, ax int32
	var ay, L, az, N, aA, aB, O, P, t, u, v, w, aC int32
	_ = ai
	f = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967292 {
		goto h
	}
	x = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 9 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	if y != 0 {
		goto k
	}
	z = 14
l:
	A = 1
	if y != 0 {
		goto m
	}
	B = 9
n:
	t = x
	u = z
	v = A
	w = B
e:
	m.StepsLeft = b - 1
	Fn672(m, w, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		t = f
		u = f
		v = f
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	p = l0 - -64
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto o
	}
	D = 2
	m.StepsLeft = b - 1
	aa = Fn696(m, p, c+8, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		O = p
		P = D
		goto g
	}
p:
	q = 0
	if n == 2 {
		h = q
		g = q
		goto c
	}
	r = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 4 {
		goto q
	}
	E = 3
	m.StepsLeft = b - 1
	ae = Fn696(m, r, c+4, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		O = r
		P = E
		goto g
	}
r:
	if n != 4 {
		h = q
		g = 0
		goto c
	}
	F = l0 + 96
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ag != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4648(m, j+8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	h = F
	g = c + 12
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 0 {
		goto t
	}
	m.StepsLeft = b - 1
	e = Fn4978(m, s&2147483640+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G0
	d = aq - 80
	m.G0 = d
	G = 0
	base.MemoryFill(m, d+12, G, int32(68))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	H = e + 16
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	if g != 0 {
		goto u
	}
	I = G
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(I)
	J = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	m.StepsLeft = b - 1
	ar = Fn3129(m, C, J, 0, d+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto w
	}
	l = -1
x:
	m.G0 = d + 80
	m.StepsLeft = b - 1
	Fn3053(m, C)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 <= l {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T == U {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == W {
		goto f
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
k:
	z = 0
	goto l
m:
	B = A
	goto n
g:
	t = O
	u = 0
	v = P
	w = 9
	goto e
o:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	goto r
s:
	ah = m.G0
	k = ah - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	m.StepsLeft = b - 1
	ai = Fn773(m, j, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = k + 16
	h = F
	g = c + 12
	goto c
t:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
u:
	I = 2
	goto v
w:
	if g != 0 {
		goto z
	}
A:
	au = *(*int32)(unsafe.Add(a, uint32(d)+72))
	l = au
	goto x
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	goto A
y:
	if h == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aw != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4648(m, i+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	az = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if az&64 != 0 {
		goto C
	}
	N = 262
D:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(aA)
	goto b
B:
	m.StepsLeft = b - 1
	Fn777(m, i, K)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
C:
	N = 6
	goto D
}
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, g, d, r, s, t, ag, f, i, u, v, w, x, j, ah, y int32
	var e, ai, aj, ak, al, z, A, B, C, D, E, F, am, an, G, H int32
	var ao, I, J, K, L, h, k, N, O, P, Q, R, S, ap, aq, l int32
	var ar, n, as, at, T, U, V, W, au, av, X, aw, ax, Y, Z, aa int32
	var ab, ay, ac, ad, o, az, aA, aB, ae, aC, aD, c int32
	var p, aE, q int64
	af = m.G0
	g = af - 48
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ag
f:
	i = -2
	switch l1 - 1 {
	case 0:
		goto g
	default:
		c = i
	case 2:
		goto h
	case 5:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 13:
		goto m
	}
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
e:
	s = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if s < 0 {
		goto n
	}
	t = s
o:
	f = t
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	t = -1
	goto o
c:
	c = 0
	goto a
l:
	ad = -1
	if f == ad {
		c = ad
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	m.StepsLeft = b - 1
	az = Fn10411(m, f, 3, g+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn723(m, l3, 8404408, 9, o)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn723(m, l3, 8594304, 7, base.B2i32(az&4 == 0))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	ae = 3
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn723(m, l3, 8530665, ae, int32(uint32(aC&8)>>(uint(ae)%32)))
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	c = o
	goto a
k:
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		c = i
		goto a
	}
m:
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
		c = -1
		goto a
	}
u:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if n == 0 {
		c = -1
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if as != at {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10608(m, n-24)
	a = m.M
	b = m.StepsLeft
w:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	c = T
	goto a
x:
	p = *(*int64)(unsafe.Add(a, uint32(d)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p < base.I64_extend_i32_u(K) {
		goto y
	}
	h = K
	q = p
z:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.I64_extend_i32_u(k) <= q-base.I64_extend_i32_u(h) {
		goto A
	}
	N = 0
B:
	if N == 0 {
		goto C
	}
	P = k
D:
	Q = -1
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(R) {
		c = Q
		goto a
	}
	S = R << 2
	ap = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[64])))
	aq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	m.StepsLeft = b - 1
	l = Fn10400(m, P, ap, aq, f, base.I64_extend_i32_u(h))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l
	if l == -1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	goto c
d:
	c = -1
	goto a
j:
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto u
	default:
		c = i
		goto a
	}
i:
	z = -1
	if f == z {
		c = z
		goto a
	}
	if l3 == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	if l3 == 0 {
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		c = -1
		goto a
	}
g:
	u = -1
	if f == u {
		c = u
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	m.StepsLeft = b - 1
	w = Fn10411(m, f, 3, g+16)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto K
	}
	x = 4
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = w&-5 | x
	j = -1
	m.StepsLeft = b - 1
	ah = Fn10411(m, f, 4, g)
	a = m.M
	b = m.StepsLeft
	if ah == j {
		goto M
	}
	y = int32(uint32(w^j)>>2) & 1
N:
	c = y
	goto a
K:
	x = v
	goto L
M:
	y = j
	goto N
J:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al | 64
	c = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	aj = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aj == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 10
O:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak | 64
	c = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai | 64
	c = 0
	goto a
G:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0|D&16 != 0 {
		goto P
	}
	E = C
Q:
	if E == 0 {
		goto R
	}
	J = C
S:
	if J == 0 {
		goto x
	}
	goto d
F:
	A = -1
	if f == A {
		goto T
	}
	B = 0
U:
	c = B
	goto a
T:
	B = A
	goto U
P:
	E = D & 4
	goto Q
R:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = an
W:
	m.StepsLeft = b - 1
	H = Fn10416(m, G, d+32)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 0 {
		goto X
	}
	I = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao&-5 | I
	J = H
	goto S
V:
	m.StepsLeft = b - 1
	am = Fn10548(m, F)
	a = m.M
	b = m.StepsLeft
	G = am
	goto W
X:
	I = 0
	goto Y
y:
	L = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	aE = *(*int64)(unsafe.Add(a, uint32(d)+80))
	h = L
	q = aE
	goto z
A:
	N = k
	goto B
C:
	O = base.I32_wrap_i64(q) - h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = O
	P = O
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
	c = Q
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[43])) = 28
	goto w
t:
	m.StepsLeft = b - 1
	aw = Fn3035(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto Z
	}
	Y = 0
aa:
	c = Y
	goto a
s:
	W = 0
	m.StepsLeft = b - 1
	au = Fn3035(m, l0, W)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		goto ab
	}
	X = W
ac:
	c = X
	goto a
r:
	U = -1
	if f == U {
		goto ad
	}
	V = 0
ae:
	c = V
	goto a
ad:
	V = U
	goto ae
b:
	m.StepsLeft = b
	return 0
ab:
	X = -1
	goto ac
Z:
	Y = -1
	goto aa
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab < 0 {
		c = -1
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn10422(m, f, base.I64_extend_i32_u(ab))
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto af
	}
	ac = 0
ag:
	c = ac
	goto a
p:
	Z = -1
	if f == Z {
		goto ah
	}
	aa = 0
ai:
	c = aa
	goto a
ah:
	aa = Z
	goto ai
af:
	ac = -1
	goto ag
}
func Fn3079(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, c, v, w, J, x, K, L, o, N, O, P, Q, y, z int32
	var A, B, j, p, R, C, S, T, q, r, s, t, U, V, D, k int32
	var W, X, h, e, Y, E, Z, aa, ab, F, ac, ad, ae, u, af, d int32
	var ag, G, ah, ai, aj, ak, al, f, am, an, ao, i, ap, aq, g, ar int32
	var H, as, at, l int32
	n = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto i
	}
	x = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 9 {
		goto j
	}
k:
	y = 1
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if z != 0 {
		goto l
	}
	A = 9
m:
	if z != 0 {
		goto n
	}
	B = 14
o:
	q = A
	r = x
	s = y
	t = B
d:
	m.StepsLeft = b - 1
	Fn672(m, q, s, 0, t, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u <= 0 {
		goto p
	}
	m.StepsLeft = b - 1
	d = Fn4978(m, u&2147483640+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = d + 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ai = Fn3135(m, j, G, ah, c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if ai == 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(int32(uint32(am)>>1)) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	l = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	goto e
f:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	k = Fn3135(m, j, D, D, c+8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	e = Fn4992(m, h, 1, 24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
i:
	w = 1
	m.StepsLeft = b - 1
	Fn671(m, w, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		q = w
		r = n
		s = n
		t = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if v == 1 {
		goto f
	}
	p = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch R - 1 {
	case 0:
		goto v
	default:
	case 3:
		goto s
	}
	C = 2
	m.StepsLeft = b - 1
	S = Fn696(m, p, c+12, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto e
	}
	q = 9
	r = p
	s = C
	t = 1
	goto d
j:
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L == N {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[63]))
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O == P {
		goto g
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
l:
	A = y
	goto m
n:
	B = 0
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	E = e + 16
	if h != 0 {
		goto w
	}
x:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(Z)
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&64 != 0 {
		goto y
	}
	F = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto b
w:
	base.MemoryCopy(m, E, k, h)
	goto x
y:
	F = 6
	goto z
p:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aq & -513
	l = i
	goto c
h:
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = f + 1
	if H != 0 {
		goto A
	}
B:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		l = g
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at - 1
	l = g
	goto c
A:
	base.MemoryCopy(m, g+16, G, H)
	goto B
}
func Fn3097(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, e, v, w, d, x, y, z, A, B, f, C, D int32
	var E, g, F, G, H, h, I, J, K, i, L, N, O, j, P, Q int32
	var R, k, S, T, U, l, V, W, X, n, Y, Z, aa, o, ab, ac int32
	var ad, p, ae, af, ag, q, ah, ai, aj, r, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = C, F, I, L, P, S, V, Y, ab, ae, ah, ak, an
	s = m.G0
	c = s - 352
	m.G0 = c
	m.StepsLeft = b - 1
	t = Fn3133(m, l0, c+208)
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
	e = Fn4508(m, 26)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4516(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	aP = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*uint32)(unsafe.Add(a, uint32(c)+192)) = uint32(aP)
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*uint32)(unsafe.Add(a, uint32(c)+176)) = uint32(aQ)
	x = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = x
	aR = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*uint32)(unsafe.Add(a, uint32(c)+144)) = uint32(aR)
	y = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = z
	aS = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*uint32)(unsafe.Add(a, uint32(c)+96)) = uint32(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(aT)
	aU = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*uint32)(unsafe.Add(a, uint32(c)+64)) = uint32(aU)
	aV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(aV)
	aW = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(aW)
	A = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	aX = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(aX)
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = c + 192
	m.StepsLeft = b - 1
	C = Fn4552(m, B, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = c + 176
	m.StepsLeft = b - 1
	F = Fn4552(m, E, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = c + 160
	m.StepsLeft = b - 1
	I = Fn4552(m, H, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = c + 144
	m.StepsLeft = b - 1
	L = Fn4552(m, K, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + 128
	m.StepsLeft = b - 1
	P = Fn4552(m, O, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + 112
	m.StepsLeft = b - 1
	S = Fn4552(m, R, k)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c + 96
	m.StepsLeft = b - 1
	V = Fn4552(m, U, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = c + 80
	m.StepsLeft = b - 1
	Y = Fn4552(m, X, n)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = c - -64
	m.StepsLeft = b - 1
	ab = Fn4552(m, aa, o)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = c + 48
	m.StepsLeft = b - 1
	ae = Fn4552(m, ad, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = c + 32
	m.StepsLeft = b - 1
	ah = Fn4552(m, ag, q)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = c + 16
	m.StepsLeft = b - 1
	ak = Fn4552(m, aj, r)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn4552(m, am, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, ap, 8401530, 3, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, ar, 8481847, 3, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, at, 8563585, 4, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, av, 8514462, 5, i)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, ax, 8575442, 3, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, az, 8576199, 3, k)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aB, 8401529, 4, l)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aD, 8532417, 4, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aF, 8551367, 5, o)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aH, 8551203, 5, p)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aJ, 8551357, 5, q)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aL, 8532199, 7, r)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aN, 8444601, 6, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	m.G0 = c + 352
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3243(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, k, ao, ap, e, aq, A, ar, as, at, B, C, D, p, au int32
	var q, av, aw, c, E, F, G, H, ax, ay, r, g, az, I, J, K int32
	var aA, s, L, aB, l, aC, N, O, P, Q, aD, aE, t, h, aF, R int32
	var S, T, aG, u, U, aH, n, aI, V, W, X, Y, aJ, aK, v, i int32
	var aL, Z, aa, ab, aM, w, ac, aN, o, aO, ad, ae, x, aP, aQ, af int32
	var aR, ag, aS, aT, aU, aV, aW, aX, aY, ah, aZ, ai, aj, j, a0, ak int32
	var a1, al, a2, a3, am, a4, a5, f, y, a6, a7, a8, an, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn int64
	_, _, _, _, _ = a5, ba, bc, bg, bi
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	k = (z + 52) & 255
	ao = *(*int32)(unsafe.Add(a, _consts[66]))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	A = k + aq + 3
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if as != 1 {
		goto m
	}
	D = A
n:
	p = D << 4
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-q) < uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = q + p
	c = q
	E = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	switch z - 205 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	ae = l0 + ar
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if x&1 != 0 {
		goto s
	}
	af = x
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aR == 1 {
		goto u
	}
	ag = 12620864
v:
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn142(m, c, af+aS<<2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, c, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	if aW == c {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	if aY == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	if aZ == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12716576
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ai != 0 {
		goto y
	}
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a4&4 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	m.StepsLeft = b
	return
m:
	at = *(*int32)(unsafe.Add(a, uint32(e)+60))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(B) < uint32(k) {
		goto B
	}
	C = k
C:
	D = at + A - C
	goto n
B:
	C = B
	goto C
o:
	m.StepsLeft = b - 1
	av = Fn3225(m, p)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		c = av
		E = 262144
		goto p
	}
a:
	m.StepsLeft = b
	return
b:
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	Y = d + 4
	if base.I32_popcnt(X) != 1 {
		v = W
		goto e
	}
	switch base.I32_ctz(X) {
	case 0:
		goto D
	case 1, 2, 3:
		goto E
	default:
		v = W
	}
e:
	i = v
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Z&65280 == 0 {
		o = i
		goto f
	}
	if Z&255 == 10 {
		goto H
	}
	w = i
I:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
	o = w
f:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c+0)+48)) = bn
	ad = aO
J:
	*(*int32)(unsafe.Add(a, uint32(c+0)+56)) = ad
	goto r
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	P = d + 8
	Q = 0
	if base.I32_popcnt(O) != 1 {
		t = Q
		goto g
	}
	switch base.I32_ctz(O) {
	case 0:
		goto K
	case 1, 2, 3:
		goto L
	default:
		t = Q
	}
g:
	h = t
M:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aF == 0 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if R&65280 == 0 {
		n = h
		goto h
	}
	if R&255 == 10 {
		goto O
	}
	u = h
P:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
	n = u
h:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c+16)+48)) = bm
	V = aI
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16)+56)) = V
	goto b
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	G = d + 32
	H = 0
	if base.I32_popcnt(F) != 1 {
		r = H
		goto i
	}
	switch base.I32_ctz(F) {
	case 0:
		goto R
	case 1, 2, 3:
		goto S
	default:
		r = H
	}
i:
	g = r
T:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if az == 0 {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&65280 == 0 {
		l = g
		goto j
	}
	if I&255 == 10 {
		goto V
	}
	s = g
W:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
	l = s
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c+32)+48)) = bl
	N = aC
X:
	*(*int32)(unsafe.Add(a, uint32(c+32)+56)) = N
	goto c
S:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	r = l0 + ay
	goto i
R:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	g = ax
	goto T
U:
	N = 1
	goto X
V:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aA == 0 {
		l = K
		goto j
	}
	s = K
	goto W
L:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	t = l0 + aE
	goto g
K:
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	h = aD
	goto M
N:
	V = 1
	goto Q
O:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = S + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if aG == 0 {
		n = T
		goto h
	}
	u = T
	goto P
E:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = l0 + aK
	goto e
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = aJ
	goto F
G:
	ad = 1
	goto J
H:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = aa + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aM == 0 {
		o = ab
		goto f
	}
	w = ab
	goto I
s:
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+x)))
	af = aQ
	goto t
u:
	ag = 12620868
	goto v
w:
	m.StepsLeft = b - 1
	Fn146(m, c, ae)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto x
y:
	aj = ai
	j = c + 48
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if a0 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	am = aj - 1
	if am != 0 {
		aj = am
		j = j + 16
		goto Y
	}
	goto z
A:
	a5 = 12716200
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[1])) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a7
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = a8 - f
	if an == 16384 {
		goto Z
	}
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	if 31 < uint32(be) {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	if an == bf {
		bg = 12717308
		bh = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bh
		*(*int32)(unsafe.Add(a, _consts[6])) = f
		bi = 12717312
		bj = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = bj + 1
		m.StepsLeft = b
		return
	}
l:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return
Z:
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if 31 < uint32(a9) {
		goto l
	}
	ba = 12717316
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bb
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	bc = 12717320
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = bd + 1
	m.StepsLeft = b
	return
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, f, d, B, o, ab, ac, j, g, p, q, r, ad, s, t int32
	var u, C, D, E, v, F, w, ae, af, ag, ah, x, ai, aj, G, c int32
	var H, ak, al, I, am, J, an, K, L, ao, N, ap, k, l, n, aq int32
	var O, ar, as, P, at, h, Q, R, S, T, y, U, V, au, W, X int32
	var z, A, Y, Z, av, i int32
	aa = m.G0
	e = aa - 48
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = B | 1
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == ab {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = 0
	p = B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != j {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&16384 == 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ai - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	c = j
a:
	if c != -1 {
		goto o
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	H = 0
	m.StepsLeft = b - 1
	Fn4470(m, H, 8621340, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	i = H
c:
	m.G0 = e + 48
	m.StepsLeft = b
	return i
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if al == c {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(k) <= uint32(c) {
		goto q
	}
	W = f + c<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+56))))
	if X != 0 {
		goto r
	}
	z = W + 48
	A = c + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	i = z
	goto c
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = ac
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != l1 {
		goto s
	}
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ae - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		c = g
		goto a
	}
g:
	g = g + 1
	p = p + 20
	goto j
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != ad {
		goto g
	}
	s = 0
	if r == s {
		w = s
		goto h
	}
	t = l1 + 16
	u = q + 16
	C = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D == E {
		goto x
	}
	w = D - E
h:
	if w != 0 {
		goto g
	}
	goto t
x:
	v = 1
	F = C - v
	if F != 0 {
		t = t + v
		u = u + v
		C = F
		goto w
	}
	w = s
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	c = g
	goto a
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ah&8 != 0 {
		c = g
		goto a
	}
	goto d
v:
	af = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if af == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ag&64 == 0 {
		goto d
	}
	c = g
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = G
	c = G
	goto a
m:
	if x&524288 != 0 {
		c = j
		goto a
	}
	goto e
n:
	if x&4194304 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aj == 0 {
		goto e
	}
	c = j
	goto a
b:
	m.StepsLeft = b
	return 0
p:
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if I&134217728 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I | 134217728
	m.StepsLeft = b - 1
	J = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
	K = J
z:
	m.StepsLeft = b - 1
	L = Fn4549(m, K, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if L == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 1
	i = L
	goto c
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)+44))
	K = am
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	N = 0
	m.StepsLeft = b - 1
	Fn4470(m, N, 8414924, e+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	i = N
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1
	if X == 20 {
		goto B
	}
	Y = 8415332
C:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	Z = 0
	m.StepsLeft = b - 1
	Fn4470(m, Z, 8455776, e+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	i = Z
	goto c
q:
	l = c + 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	n = l - k
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n) < uint32((aq-O)>>4) {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	P = Fn3284(m, as, k, n)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	h = P
E:
	Q = c << 4
	R = h + Q + 48
	if uint32(n) < 2 {
		z = R
		A = l
		goto f
	}
	S = k << 4
	T = Q - S
	y = S + h + 56
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	U = 16
	V = T - U
	if V != 0 {
		T = V
		y = y + U
		goto F
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = au | 67108864
	z = R
	A = l
	goto f
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = O + n<<4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ar
	goto E
B:
	Y = 8473633
	goto C
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, i, t, u, v, c, k, e, K, L, N, O, l, P, w int32
	var Q, x, R, S, T, y, U, V, W, n, X, z, Y, A, Z, aa int32
	var ab, ac, B, ad, ae, af, ag, o, ah, C, ai, D, aj, ak, al, am int32
	var f, an, ao, ap, aq, ar, E, as, at, d, g, au, F, av, aw, ax int32
	var ay, p, az, j, aA, aB, aC, q, aD, aE, r, G, aF, aG, s, aH int32
	var H, aI, I, aJ, aK, aL, aM, aN int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 7 {
		goto k
	}
	if i == 10 {
		goto l
	}
	c = h
	k = i
m:
	switch k - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(k) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aH == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aI - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 56
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(au) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	F = Fn4533(m, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aw&64 != 0 {
		p = F
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax - 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	p = ay
g:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	j = Fn4551(m, p, l0+az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if j == 0 {
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aE
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if G&65280 == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aF + 1
	goto b
k:
	d = h
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	k = v
	goto m
n:
	m.StepsLeft = b - 1
	Fn3469(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if X == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, e, 0, l0+L, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if P == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Q - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	y = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	if i != 10 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if ad == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn3267(m, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ah == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+am)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	f = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ao != 2 {
		d = c
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
q:
	p = g
	goto g
r:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, i, w, x, y, z, o, d, N, O, P, Q, R, c, S, T int32
	var U, V, W, A, X, Y, Z, g, e, aa, B, ab, ac, ad, ae, h int32
	var af, j, ag, k, p, C, ah, ai, f, aj, q, D, ak, al, l, am int32
	var an, ao, ap, n, aq, r, ar, as, s, E, at, au, av, t, aw, F int32
	var ax, G, ay, az, aA, aB, u, aC, H, aD, I, aE, aF, aG, aH, aI int32
	var v, aJ, J, aK, K, aL, aM, aN int32
	_ = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch w - 7 {
	case 0:
		g = i
		goto f
	default:
		o = w
		d = i
	case 3:
		goto k
	}
l:
	if o == 8 {
		goto m
	}
	if uint32(o) <= 2 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3528(m, d, l0+Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 1
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aJ == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aK - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 56
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3531(m, h, l0+af, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto o
	}
	if p != 8 {
		goto p
	}
	C = l0 + k
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ah != 0 {
		f = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = 12715888
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aj != 10 {
		l = j
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	D = q + 8
	ak = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ak == 0 {
		l = D
		goto i
	}
	m.StepsLeft = b - 1
	Fn3520(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = D
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + as
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aw == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ax - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aa) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	B = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		h = B
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad - 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ae
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		g = y
		goto f
	}
	o = z
	d = y
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3527(m, N, l0+O, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if T != 2 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
s:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto t
r:
	h = e
	goto c
o:
	f = l0 + k
	goto d
p:
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = l
	goto q
}
func Fn3537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, i, v, w, x, y, o, d, N, O, P, Q, R, c, S, T int32
	var U, V, W, z, X, A, B, Y, Z, C, aa, g, e, ab, D, ac int32
	var ad, ae, af, h, ag, j, ah, k, p, E, ai, aj, f, ak, q, F int32
	var al, am, l, an, ao, ap, aq, n, ar, r, as, at, s, G, au, av int32
	var aw, t, ax, H, ay, I, az, aA, aB, aC, u, aD, J, aE, K, aF int32
	var aG, aH, aI, aJ int32
	_ = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch v - 7 {
	case 0:
		g = i
		goto f
	default:
		o = v
		d = i
	case 3:
		goto j
	}
k:
	if o == 8 {
		goto l
	}
	if uint32(o) <= 2 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3270(m, A, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 12715888
o:
	m.StepsLeft = b - 1
	Fn3528(m, d, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aB&6 == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aD == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aE - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aJ + 56
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3531(m, h, l0+ag, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto p
	}
	if p != 8 {
		goto q
	}
	E = l0 + k
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ai != 0 {
		f = E
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 12715888
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ak != 10 {
		l = j
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	F = q + 8
	al = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if al == 0 {
		l = F
		goto h
	}
	m.StepsLeft = b - 1
	Fn3520(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = F
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + at
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if G&65280 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ax == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ab) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	D = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ad&64 != 0 {
		h = D
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae - 1
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	h = af
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		g = x
		goto f
	}
	o = y
	d = x
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3527(m, N, l0+O, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if T != 2 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	z = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
t:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
n:
	C = B
	goto o
s:
	h = e
	goto c
p:
	f = l0 + k
	goto d
q:
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = l
	goto r
}
func Fn3542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, L, l, N, O, g, x, y, P, Q, h, j, n, z, R int32
	var S, c, T, A, U, B, o, V, W, p, X, Y, Z, aa, q, e int32
	var ab, ac, k, ad, C, r, D, ae, af, ag, ah, f, s, ai, aj, ak int32
	var al, am, an, i, ao, t, ap, aq, u, E, ar, as, at, au, F, av int32
	var aw, ax, v, ay, G, az, H, aA, aB, aC, w, aD, I, aE, J, aF int32
	var aG, aH int32
	_ = am
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if N == 12 {
		goto l
	}
	g = l
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if P == 0 {
		goto n
	}
	h = y
o:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto p
	}
	if n != 8 {
		goto q
	}
	z = l0 + j
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if R != 0 {
		c = z
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 12715888
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch T - 8 {
	case 0:
		B = g
		goto g
	default:
	case 2:
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn3488(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if ay == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	H = az - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aD == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aH + 56
l:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	g = O
	goto m
n:
	m.StepsLeft = b - 1
	Fn3270(m, x, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		h = 12715888
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	c = l0 + j
	goto d
q:
	if n != 1 {
		c = 0
		goto d
	}
	c = j
	goto d
i:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, q, 2, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if k != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3540(m, o, q, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	F = au - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if V == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	p = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p != 0 {
		q = p
		e = p
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if U != 8 {
		goto s
	}
	B = A + 8
	goto g
u:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	q = W
	e = 0
	goto i
t:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 15 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 1
	goto c
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + aq
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if E&65280 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ai&33554431 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3539(m, s, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = f
	goto f
v:
	if C != 10 {
		f = k
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	D = r + 8
	ae = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ae == 0 {
		f = D
		goto j
	}
	m.StepsLeft = b - 1
	Fn3520(m, r, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = D
	goto f
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = f
	goto f
}
func Fn3549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, v, L, N, O, w, P, x, j, g, Q, R, S, T, U int32
	var V, W, X, Y, y, Z, aa, h, d, ab, z, ac, l, ad, ae, af int32
	var ag, ah, n, ai, aj, ak, al, am, o, an, A, ao, B, ap, aq, k int32
	var p, C, ar, as, e, at, q, D, au, av, f, aw, ax, ay, az, aA int32
	var aB, i, aC, r, aD, aE, s, E, aF, aG, aH, t, aI, F, aJ, G int32
	var aK, aL, aM, aN, aO, aP, aQ, u, aR, H, aS, I, aT, aU, aV, J int32
	_, _ = V, aA
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if L != 1 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch N {
	case 0:
		goto n
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = b - 1
	y = Fn3268(m, c+20, v, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = y
	d = aa
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ab&28 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	if z == 0 {
		goto o
	}
	l = z
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l == ad {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ae&8 == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = Fn4392(m, ag, l)
	a = m.M
	b = m.StepsLeft
	n = ah
j:
	if n != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395837)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 != 0 {
		goto s
	}
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ao - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aV
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
g:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 != 0 {
		goto v
	}
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aP&6 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aR == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = P + v
	j = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if j == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(x+8)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 0 {
		h = j
		d = g
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if R&33554431 == 0 {
		h = j
		d = g
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	V = Fn4767(m, U, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8489927, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 1
	if uint32(w) < uint32(O&15-w) {
		goto d
	}
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto x
	}
	if p != 8 {
		goto y
	}
	C = l0 + k
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		e = C
		goto c
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = 12715888
c:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if at != 10 {
		f = h
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = q + 8
	au = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if au == 0 {
		f = D
		goto k
	}
	m.StepsLeft = b - 1
	Fn3520(m, q, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = D
l:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aE
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aI == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aM + 56
	goto u
o:
	m.StepsLeft = b - 1
	ac = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	l = ac
	goto p
q:
	n = 1
	goto j
r:
	n = 0
	goto j
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto t
x:
	e = l0 + k
	goto c
y:
	if p != 1 {
		e = 0
		goto c
	}
	e = k
	goto c
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw&33554431 != 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, f, f, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = f
	goto l
z:
	m.StepsLeft = b - 1
	Fn3539(m, d, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = f
	goto l
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto w
}
func Fn3582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, t, S, T, U, u, V, v, w, x, y, W, X, Y int32
	var j, Z, z, aa, A, ab, ac, ad, ae, f, B, e, af, C, ag, k int32
	var ah, ai, aj, ak, al, l, am, an, ao, n, ap, D, aq, E, ar, as int32
	var at, au, av, aw, ax, F, ay, i, az, aA, o, aB, aC, p, h, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, g, aM, q, aN, aO, r, G, aP int32
	var d, aQ, H, aR, I, aS, J, aT, K, L, aU, aV, aW, s, aX, N int32
	var aY, O, aZ, a0, a1, P int32
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = R & -2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if S != 1 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch T {
	case 0:
		goto p
	case 1:
		goto j
	default:
	}
c:
	x = c + 12
	m.StepsLeft = b - 1
	y = Fn3268(m, x, t, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		f = y
		B = x
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if X&6 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 0
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = av
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return P
l:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	F = c + 4
	if aw == 8 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	o = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aB != 12 {
		p = o
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aC
m:
	h = p
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aD != 4 {
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aE&1 == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aF == 10 {
		goto f
	}
	m.StepsLeft = b - 1
	aG = Fn3551(m, f, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		g = f
		goto g
	}
	g = 12715888
g:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aO
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if G&65280 == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	H = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I == 26 {
		goto u
	}
	K = d
	L = I
v:
	if L&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, K)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aV&6 == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	s = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aX == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aY - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = a1 + 56
	goto q
k:
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if af&28 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	if C == 0 {
		goto w
	}
	k = C
x:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if k == ah {
		goto y
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ai&8 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	m.StepsLeft = b - 1
	al = Fn4392(m, ak, k)
	a = m.M
	b = m.StepsLeft
	l = al
o:
	if l != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if an&6 == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ap == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto e
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = V + t
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if w == 0 {
		goto c
	}
	f = w
	B = v + 8
	goto k
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = 1
	if uint32(u) < uint32(U&15-u) {
		goto c
	}
	goto j
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	ag = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	k = ag
	goto x
y:
	l = 1
	goto o
z:
	l = 0
	goto o
r:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	i = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az != 0 {
		p = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	h = i
	goto s
f:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aI&33554431 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3552(m, f, h, c+8)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = f
	goto g
A:
	m.StepsLeft = b - 1
	aJ = Fn3584(m, e, f, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = aJ
	goto g
t:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aS&2 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	L = aT
	goto v
}
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, j, L, e, d, q, N, r, O, P, s, Q, R, t, S int32
	var T, U, u, g, V, v, n, W, w, X, x, Y, Z, y, aa, f int32
	var ab, k, ac, ad, ae, af, c, z, ag, ah, ai, A, aj, B, ak, al int32
	var C, am, D, h, an, E, o, ao, F, ap, aq, ar, G, as, at, H int32
	var au, av, p, aw, I, ax, J, ay, az, aA, i int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if L == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ab == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	ae = Fn4671(m, j)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = am + z
	m.StepsLeft = b - 1
	h = Fn4978(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	E = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto i
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = ao + 1
	if F != 0 {
		goto k
	}
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ar
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq&ap&512 | 22
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	H = at - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
m:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aw == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ax - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aA
b:
	m.StepsLeft = b
	return i + 28
f:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = U + q
	m.StepsLeft = b - 1
	g = Fn4978(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = W + 1
	if w != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S&T&512 | 22
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + X
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 262
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		i = l1
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		i = l1
		goto b
	}
s:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = l1
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + N
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	s = 262
u:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		i = l1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto s
	}
	i = l1
	goto b
t:
	s = 6
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	base.MemoryCopy(m, v, e+16, n)
	goto p
q:
	base.MemoryCopy(m, v+n, d+16, w)
	goto r
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ac&64 != 0 {
		c = k
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
	c = k
	goto d
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ag != 0 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj&64 != 0 {
		goto x
	}
	B = 262
y:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto m
	}
	goto c
v:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
	goto w
x:
	B = 6
	goto y
i:
	base.MemoryCopy(m, E, f+16, o)
	goto j
k:
	base.MemoryCopy(m, E+o, c+16, F)
	goto l
}
func Fn3842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, s, an, I, ao, J, e, ap, aq, ar, g, as, h, at, au, j int32
	var av, d, K, aw, ax, k, l, ay, az, t, aA, L, u, v, w, N int32
	var O, P, x, Q, y, aB, z, A, R, aC, S, B, T, n, o, aD int32
	var U, aE, aF, V, C, W, D, p, aG, aH, aI, X, Y, aJ, f, Z int32
	var aa, ab, aK, E, ac, aL, q, aM, ad, aN, aO, aP, aQ, aR, aS, c int32
	var aT, aU, ae, af, ag, aV, F, ah, aW, r, aX, ai, aY, aZ, i, aj int32
	var a0, a1, G, H, a2, ak, a3, a4, al int32
	var a5, a6, a7 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch an - 8 {
	case 0:
		J = s
		goto e
	default:
	case 2:
		goto n
	}
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a4
p:
	m.StepsLeft = b
	return al + 28
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	c = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, aP, 3, g, l0+aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+aU {
		goto q
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aZ != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj - 1
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if ak&65280 == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a3 + 1
	goto a
c:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z&65280 == 0 {
		q = f
		goto g
	}
	if Z&255 == 10 {
		goto s
	}
	E = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
	q = E
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(ad))) = a5
	al = l1
	goto p
h:
	Y = X + e
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aJ == 0 {
		goto b
	}
	f = Y
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap != as {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		X = h
		goto h
	}
	if 0 < h {
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if h != -1 {
		goto v
	}
	z = j
w:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A+(R|aC)<<2)))
	if S == -1 {
		goto i
	}
	B = S + A
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T == d {
		D = B
		goto j
	}
	n = B
	o = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aD != R) != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != aE {
		goto k
	}
	m.StepsLeft = b - 1
	aF = Fn10583(m, o+16, d+16, U)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		D = n
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V == -1 {
		goto i
	}
	C = V + A
	W = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if W != d {
		n = C
		o = W
		goto x
	}
	D = C
j:
	p = D
y:
	if p == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH - p - 2
	f = p
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if ao != 8 {
		goto o
	}
	J = I + 8
	goto e
u:
	if h&2 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	X = au
	goto h
v:
	K = -2 - h
	aw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aw*24) <= uint32(K) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ax + K
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		f = k
		goto c
	}
	if l == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != az {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t != aA {
		goto d
	}
	L = 16
	u = 0
	if t == u {
		y = u
		goto l
	}
	v = l + L
	w = d + L
	N = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O == P {
		goto A
	}
	y = O - P
l:
	if y == 0 {
		f = k
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	z = aB
	goto w
A:
	x = 1
	Q = N - x
	if Q != 0 {
		v = v + x
		w = w + x
		N = Q
		goto z
	}
	y = u
	goto l
i:
	p = 0
	goto y
s:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aa + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aK == 0 {
		q = ab
		goto g
	}
	E = ab
	goto t
f:
	m.StepsLeft = b
	return 0
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae&65280 == 0 {
		r = c
		goto m
	}
	if ae&255 == 10 {
		goto B
	}
	F = c
C:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
	r = F
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + aX
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(ai))) = a6
	goto a
B:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = af + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aV == 0 {
		r = ag
		goto m
	}
	F = ag
	goto C
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3933(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, t, c, o, F, u, G, l, i, v, H, I, J, f, p int32
	var K, L, N, w, O, n, P, Q, q, R, S, r, d, T, U, V int32
	var W, j, X, Y, Z, x, aa, ab, h, ac, ad, y, ae, af, s, ag int32
	var z, ah, A, ai, aj, g, k, ak, al, am, an, B, ao, ap, aq, ar int32
	var C, as, D, at, au, av, aw, ax int32
	var ay, az, aA, aB int64
	E = m.G0
	e = E - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto j
	}
	c = e + 16
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if o&3 == 0 {
		goto l
	}
m:
	u = 0
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567139, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto n
	}
	if i != 8 {
		goto o
	}
	v = l0 + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if H != 0 {
		g = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn3722(m, l, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	f = 12715888
	p = J
f:
	if p&255 != 4 {
		g = f
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 10 {
		g = f
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ay
b:
	ap = *(*int32)(unsafe.Add(a, _consts[67]))
	if ap == l0 {
		goto p
	}
g:
	if c != e+16 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if ar == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3932(m, l0, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return aw
j:
	c = t
	goto k
c:
	m.StepsLeft = b - 1
	k = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149697
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if am != 1 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if an == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	w = e + 12
	if o == 8 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	q = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if R != 12 {
		r = q
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
i:
	d = r
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T != 4 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if U != 1 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V == 10 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567139, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	az = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	goto b
l:
	if o != 4 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F != 2 {
		goto h
	}
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	f = l0 + l
	p = i
	goto f
o:
	if i != 1 {
		f = u
		p = i
		goto f
	}
	g = l
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if P != 0 {
		r = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	d = n
	goto r
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z == 10 {
		goto s
	}
	m.StepsLeft = b - 1
	h = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	y = h
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ag == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ab
	goto t
p:
	m.StepsLeft = b - 1
	Fn146(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3943(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, e, S, T, i, u, v, U, g, j, V, c, w, W, X, Y int32
	var d, Z, aa, ab, ac, ad, ae, x, af, ag, ah, k, ai, y, aj, z int32
	var ak, al, l, am, A, an, B, ao, ap, n, aq, ar, C, as, o, at int32
	var au, D, av, aw, ax, E, p, h, ay, F, az, aA, G, H, I, q int32
	var aB, r, aC, aD, f, J, aE, aF, aG, aH, s, aI, K, aJ, L, aK int32
	var aL, N, aM, aN, t, aO, O, aP, P, aQ, aR, aS, Q int32
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch u - 6 {
	case 0:
		g = i
		goto d
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	default:
	}
	if u == 0 {
		goto h
	}
c:
	N = 0
	m.StepsLeft = b - 1
	Fn4470(m, N, 8526454, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aO == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = aS
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return Q
h:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aI == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == c {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = am + A
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	B = an - A
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap != 2 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto k
	}
	C = n
l:
	if C != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&16 == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	D = au - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	E = w
	p = 0
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	F = h + ay + 3
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if az != 1 {
		goto q
	}
	I = F
r:
	q = I << 4
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-r) < uint32(q) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = r + q
	f = r
	J = p
t:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	Q = l1 + 28
	goto i
u:
	m.StepsLeft = b - 1
	Fn3938(m, j, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ai == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
d:
	j = l0 + S
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if V != 8 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	d = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e+12, W, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	if aa == 0 {
		goto v
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto c
	}
	g = v + 8
	goto d
a:
	m.StepsLeft = b
	return 0
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn3257(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto w
k:
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+n)))
	C = ar
	goto l
m:
	E = o
	p = 2097928
	goto p
n:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn4369(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	if ax != 0 {
		goto b
	}
	goto o
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(h) {
		goto x
	}
	H = h
y:
	I = aA + F - H
	goto r
x:
	H = G
	goto y
s:
	m.StepsLeft = b - 1
	aC = Fn3225(m, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
	J = p | 262144
	goto t
}
func Fn3948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, Z, f, aa, t, ab, ac, j, ad, u, ae, v, af, ag, ah int32
	var g, w, x, y, z, A, B, C, ai, aj, ak, k, al, D, am, E int32
	var an, ao, F, ap, aq, l, ar, G, as, H, at, au, I, h, J, av int32
	var aw, ax, c, ay, az, aA, aB, aC, aD, n, aE, K, aF, L, aG, aH int32
	var aI, o, aJ, aK, N, aL, aM, p, aN, O, aO, P, aP, aQ, aR, Q int32
	var aS, aT, R, q, i, aU, S, aV, aW, T, U, V, r, aX, s, aY int32
	var aZ, e, W, a0, a1, X int32
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa != 6 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + ah
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch w - 8 {
	case 0:
		I = g
		goto c
	default:
		B = w
		C = g
	case 2:
		goto h
	}
i:
	if B != 0 {
		F = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	if aj == 0 {
		F = 12715888
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if al == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = a1
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return X
g:
	t = 0
	m.StepsLeft = b - 1
	Fn4470(m, t, 8526454, t)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ad == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ae - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	m.StepsLeft = b - 1
	c = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, d+12, av, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 2 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	N = o
m:
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aN == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aO - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&16 != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = aT
	q = 2097928
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = i + aU + 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aV != 1 {
		goto p
	}
	V = S
q:
	r = V << 4
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-s) < uint32(r) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = s + r
	e = s
	W = q
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	X = l1 + 28
	goto j
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 8
	z = x + y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if A == y {
		I = z
		goto c
	}
	B = A
	C = z
	goto i
d:
	m.StepsLeft = b - 1
	Fn3938(m, F, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ar == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
k:
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	if az == 0 {
		goto t
	}
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aE == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aF - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3257(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
l:
	aJ = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+o)))
	N = aK
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	R = J
	q = 0
	goto o
p:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(T) < uint32(i) {
		goto v
	}
	U = i
w:
	V = aW + S - U
	goto q
v:
	U = T
	goto w
r:
	m.StepsLeft = b - 1
	aY = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = aY
	W = q | 262144
	goto s
}
func Fn3973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, n, an, w, ao, q, ap, f, i, aq, c, x, y, ar, r, L int32
	var o, as, z, A, N, O, j, s, at, au, P, k, av, Q, p, aw int32
	var ax, ay, R, az, S, aA, T, U, t, aB, aC, B, aD, aE, aF, aG int32
	var V, aH, aI, C, D, aJ, W, E, X, u, v, aK, Y, aL, aM, Z int32
	var F, aa, G, ab, h, ac, aN, H, ad, aO, aP, d, aQ, aR, aS, ae int32
	var af, I, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, g, e, a9, J, ba, ag, bb, ah, bc, bd, be, bf, ai, bg int32
	var aj, ak, bh, bi, bj, l int32
	var K, bk, al float64
	_ = aH
	am = m.G0
	n = am - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ap == 7 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a4&1 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	a7 = Fn3968(m, q, w, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	e = a7
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ba == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bb - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4646(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
k:
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	if be != 0 {
		goto r
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 18 {
		goto s
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bh != 1 {
		l = ak
		goto e
	}
	m.StepsLeft = b - 1
	bi = Fn3293(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	l = bi
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
b:
	e = g ^ 1
	goto a
f:
	g = 1
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	i = w
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aq - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 6:
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn3966(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG == 0 {
		h = aE
		goto h
	}
	e = 0
	goto a
h:
	ac = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aN&ac == 0 {
		goto y
	}
	if h == 0 {
		e = ac
		goto a
	}
	d = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aQ - 3 {
	case 0:
		goto f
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
	case 6:
		goto F
	case 7:
		goto G
	default:
	}
H:
	g = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto I
	}
	C = V
J:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(D+(aJ|C)<<2)))
	if W == -1 {
		goto l
	}
	E = W + D
	X = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if X == c {
		G = E
		goto m
	}
	u = E
	v = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aK != C) != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aL {
		goto n
	}
	m.StepsLeft = b - 1
	aM = Fn10583(m, v+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		G = u
		goto m
	}
n:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto l
	}
	F = Z + D
	aa = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aa != c {
		u = F
		v = aa
		goto K
	}
	G = F
m:
	ab = G
L:
	h = ab
	goto h
x:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aD + 8
	goto u
o:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aw&4 != 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S + (aA|p)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto i
	}
	t = U + S
	aB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aB {
		goto O
	}
P:
	T = t + 12
	goto N
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	p = Q
	goto o
w:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= 47 {
		goto Q
	}
R:
	r = c + 16
	L = n + 12
	o = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = base.B2i32(as == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(r+z))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		k = o
		goto d
	}
	N = y - z
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= A) != 0 {
		k = o
		goto d
	}
	j = A - 48
	s = z + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	if y == s {
		goto T
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	P = (au - 48) & 255
	if 9 < uint32(P) {
		k = o
		goto d
	}
	j = j*10 + P
	s = s + 1
	goto S
Q:
	if x != 45 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((ar-58)&255) < 246 {
		goto g
	}
	goto R
U:
	if k == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = av
	goto o
d:
	goto U
T:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 45 {
		goto V
	}
	if j < 0 {
		k = o
		goto d
	}
W:
	k = 1
	goto d
V:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - j
	goto W
X:
	h = B
	goto h
j:
	goto X
i:
	B = 0
	goto j
M:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(ax) <= uint32(p) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = ay + p<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if az != 0 {
		B = R
		goto j
	}
	goto i
O:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aC == 0 {
		B = t
		goto j
	}
	goto P
c:
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b - 1
	aH = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aI
	goto J
l:
	ab = 0
	goto L
y:
	H = 0
	if h == H {
		e = H
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ad) < 2 {
		e = H
		goto a
	}
	if ad != 10 {
		e = 1
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	e = base.B2i32(aP != 1)
	goto a
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a3 + 8
	goto z
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	g = base.B2i32(a2 != 0)
	goto b
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aY == 17 {
		goto f
	}
	m.StepsLeft = b - 1
	aZ = Fn4686(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	g = aZ
	goto b
D:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	g = base.B2i32(aV != 0)
	goto b
C:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 1 < uint32(af) {
		goto f
	}
	I = 0
	if af == I {
		g = I
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if aT == 48 {
		g = I
		goto b
	}
	goto f
B:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(K, K) != 0 {
		goto Y
	}
	al = K
Z:
	if base.F64_ne(al, float64(0)) != 0 {
		goto f
	}
	goto H
A:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(aR != 0)
	goto b
Y:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	bk = *(*float64)(unsafe.Add(a, uint32(d)))
	al = bk
	goto Z
q:
	m.StepsLeft = b - 1
	a5 = Fn3967(m, q, w, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	e = a5
	goto a
r:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bf
	goto e
aa:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto t
s:
	if ai == 34 {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto ab
	}
	aj = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+bg)+8)) = aj
	l = l1 + 28
	goto e
ab:
	aj = 3
	goto ac
}
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, f, al, r, am, an, ao, F, ap, G, aq, H, I, n, ar int32
	var as, g, s, at, au, av, J, aw, K, ax, L, N, o, ay, az, h int32
	var O, P, aA, Q, R, aB, t, u, S, v, aC, T, U, aD, k, V int32
	var w, aE, i, aF, j, aG, W, X, aH, aI, aJ, aK, e, aL, aM, aN int32
	var aO, aP, aQ, p, aR, aS, Y, aT, aU, Z, aV, aW, aX, x, aY, aZ int32
	var a0, a1, a2, a3, y, a4, a5, aa, ab, a6, d, ac, z, ad, A, a7 int32
	var a8, ae, a9, ba, B, bb, af, bc, ag, ah, ai, C, bd, l, D, be int32
	var q, aj, bf, c int32
	E = 0
	ak = m.G0
	f = ak - 16
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == 2 {
		goto i
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn4470(m, aj, 8432728, aj)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = E
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
i:
	r = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am&4 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (aq|r)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	n = I + G
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r == ar {
		goto l
	}
m:
	H = n + 12
	goto k
n:
	s = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if at&4 != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = K + (ax|s)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto d
	}
	o = N + K
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if s == ay {
		goto q
	}
r:
	L = o + 12
	goto p
e:
	goto n
c:
	g = 0
	goto e
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(an) <= uint32(r) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ao + 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ap != 0 {
		g = F
		goto e
	}
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if as == 0 {
		g = n
		goto e
	}
	goto m
s:
	if h != 0 {
		goto t
	}
	O = 0
u:
	if O == 0 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 10 {
		goto w
	}
	t = Q
	u = g
x:
	S = t & 255
	if base.B2i32(S == 6)|base.B2i32(S == 8) == 0 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T == 10 {
		goto z
	}
	k = h
	V = T
A:
	if V&255 != 6 {
		goto B
	}
	if t&255 == 6 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+60))
	m.StepsLeft = b - 1
	x = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, f+12, aV, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if x == 0 {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if a4&16 != 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	aa = 35652360
	ab = f + 12
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = x
	ac = a6
	z = aa
G:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 2 {
		B = ad
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if A&1 != 0 {
		goto H
	}
	ae = A
I:
	if ae != 0 {
		B = 2
		goto g
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = ba
g:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	af = l1 + bb + 3
	if B&255 != 1 {
		goto J
	}
	ai = af
K:
	C = ai << 4
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bd-l) < uint32(C) {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l + C
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	q = l
M:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	c = q
	goto b
f:
	goto s
d:
	h = 0
	goto f
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(au) <= uint32(s) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = av + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aw != 0 {
		h = J
		goto f
	}
	goto d
q:
	az = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if az == 0 {
		h = o
		goto f
	}
	goto r
t:
	O = g
	goto u
v:
	P = 0
	m.StepsLeft = b - 1
	Fn4470(m, P, 8678209, P)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		c = E
		goto b
	}
a:
	m.StepsLeft = b
	return 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	t = aB
	u = R + 8
	goto x
y:
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8424833, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = v
	goto b
z:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	k = U + 8
	V = aD
	goto A
B:
	w = 0
	m.StepsLeft = b - 1
	Fn4470(m, w, 8571703, w)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = w
	goto b
C:
	i = 0
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	j = Fn3219(m, aF, i, 512)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == 0 {
		c = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+260))
	if X != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	aJ = Fn4429(m, j, W, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = aJ
O:
	if e == 0 {
		goto P
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&16 != 0 {
		d = e
		ac = j
		z = 33554432
		goto G
	}
	m.StepsLeft = b - 1
	Fn3258(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aQ&4 == 0 {
		c = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aR&64 != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = aS - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4422(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = i
	goto b
N:
	m.StepsLeft = b - 1
	aH = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = aH
	goto O
P:
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	if aL != 0 {
		c = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3257(m, j, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = i
	goto b
D:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aZ == 0 {
		goto Q
	}
R:
	c = 0
	goto b
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3257(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto R
E:
	aa = 33554432
	ab = y + 16
	goto F
H:
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+A)))
	ae = a8
	goto I
J:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ag) < uint32(l1) {
		goto S
	}
	ah = l1
T:
	ai = bc + af - ah
	goto K
S:
	ah = ag
	goto T
L:
	m.StepsLeft = b - 1
	D = Fn3225(m, C)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = z | 262144
	q = D
	goto M
}
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, H, I, J, K, L, N, f, q, O, P, Q, d, r, R, S int32
	var i, T, s, U, t, V, W, e, X, Y, u, Z, j, aa, v, ab int32
	var w, ac, ad, g, k, ae, x, af, ag, l, ah, y, ai, z, aj, ak int32
	var A, B, C, al, am, n, D, an, h, o, ao, p, ap, aq, E, F int32
	var ar, as, at, G int32
	var au, av int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if H&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	if P&16 != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 10 {
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if C != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3270(m, A, l0)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	n = 12715888
	D = am
i:
	if D&255 == 10 {
		goto j
	}
	h = n
k:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if p&65280 != 0 {
		goto l
	}
	E = p
m:
	if E&255 != 4 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F <= ar {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
c:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	I = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = c
		return I
	}
a:
	m.StepsLeft = c
	return 0
f:
	if q == 12 {
		goto p
	}
	d = f
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R == 1 {
		goto r
	}
	if r != 10 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aa == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	Fn4646(m, ac)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Q
	goto q
s:
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	u = e
	goto u
r:
	if r == 10 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if s&65280 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto d
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if x&65280 != 0 {
		goto v
	}
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ah == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ai - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	Fn4646(m, aj)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
v:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	goto w
h:
	n = B
	D = C
	goto i
j:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	h = an + 8
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	E = aq
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1
	goto o
}
func Fn4219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, s, e, g, i, I, J, j, t, K, L, c, f, h, k, N int32
	var O, l, u, P, Q, d, R, S, T, n, U, v, V, w, W, X int32
	var Y, Z, o, aa, x, ab, y, ac, ad, ae, af, z, A, p, ag, ah int32
	var B, ai, C, aj, ak, al, am, an, ao, ap, aq, q, ar, D, as, E int32
	var at, au, av, aw, ax, ay, r, az, F, aA, G, aB, aC, aD, aE, aF int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto i
	}
	if g != 8 {
		goto j
	}
	j = l0 + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3722(m, e, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = 12715888
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if h&6 != 0 {
		goto l
	}
	if h != 8 {
		goto m
	}
	l = l0 + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if u != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3722(m, f, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 12715888
c:
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if R != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(af+z<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if p&1 != 0 {
		goto p
	}
	B = p
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai == 1 {
		goto r
	}
	C = 12620864
s:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = *(*int32)(unsafe.Add(a, uint32(B+aj<<2)))
	if ak != 3 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, _consts[73]))
	an = *(*int32)(unsafe.Add(a, uint32(am+z<<2)))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, s, c, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ap&6 == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ar == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if av&6 != 0 {
		goto v
	}
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ax&6 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aA - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aD == 1 {
		goto x
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 28
i:
	if g == 2 {
		goto y
	}
	i = l0 + e
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I != 10 {
		c = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	c = J + 8
	goto b
y:
	c = l0 + e
	goto b
j:
	if g != 1 {
		c = 0
		goto b
	}
	c = e
	goto b
k:
	if t != 10 {
		c = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	c = K + 8
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if h == 2 {
		goto z
	}
	k = l0 + f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 10 {
		d = k
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	d = O + 8
	goto c
z:
	d = l0 + f
	goto c
m:
	if h != 1 {
		d = 0
		goto c
	}
	d = f
	goto c
n:
	if u != 10 {
		d = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	d = P + 8
	goto c
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if S&6 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if U == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if Y&6 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aa == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae
p:
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+p)))
	B = ah
	goto q
r:
	C = 12620868
	goto s
t:
	m.StepsLeft = b - 1
	Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto u
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	goto w
x:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, r, i, s, t, u, K, j, v, L, h, N, O, P, Q int32
	var w, R, S, x, y, T, d, U, V, W, z, A, k, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, f, l, aj, B, ak, al, am int32
	var C, an, e, ao, ap, aq, D, E, n, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, g, aC, o, aD, F, aE, aF, aG, aH, G int32
	var p, aI, H, q, aJ, I float64
	J = m.G0
	c = J - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(r)+248))
	if i != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4413(m, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = 0
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return G
b:
	l = c + 16
	m.StepsLeft = b - 1
	Fn4647(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	if base.B2i32(l2 == B)|base.B2i32(f == B) != 0 {
		o = f
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if ak != 0 {
		o = f
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 0
	m.StepsLeft = b - 1
	Fn3205(m, al, l0, am, l, 1, c, C, C)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = l
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ao - 3 {
	case 0:
		goto d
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
	default:
	}
s:
	g = 0
c:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = g
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = aD - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	if F == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = o
	goto j
e:
	f = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s&65280 == 0 {
		h = l1
		goto h
	}
	if s&255 == 10 {
		goto u
	}
	j = l1
v:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	h = j
h:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = c + 16
	y = 0
	m.StepsLeft = b - 1
	Fn3205(m, R, l0, S, x, w, c, y, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch U - 3 {
	case 0:
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	}
E:
	f = 0
	goto b
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = t + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if K == 0 {
		h = u
		goto h
	}
	j = u
	goto v
a:
	m.StepsLeft = b
	return 0
D:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ah + 8
	goto w
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	f = base.B2i32(ag != 0)
	goto b
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if ac == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn4686(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	f = base.B2i32(Z != 0)
	goto b
z:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 1 < uint32(A) {
		goto e
	}
	k = 0
	if A == k {
		f = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if X == 48 {
		f = k
		goto b
	}
	goto e
y:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto F
	}
	H = p
G:
	if base.F64_ne(H, float64(0)) != 0 {
		goto e
	}
	goto E
x:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	f = base.B2i32(V != 0)
	goto b
F:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(d)))
	H = aI
	goto G
H:
	g = 1
	goto c
d:
	goto H
r:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	e = aB + 8
	goto k
q:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	g = base.B2i32(aA != 0)
	goto c
p:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if aw == 17 {
		goto d
	}
	m.StepsLeft = b - 1
	ax = Fn4686(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = ax
	goto c
o:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	g = base.B2i32(at != 0)
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if 1 < uint32(E) {
		goto d
	}
	n = 0
	if E == n {
		g = n
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if ar == 48 {
		g = n
		goto c
	}
	goto d
m:
	q = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(q, q) != 0 {
		goto I
	}
	I = q
J:
	if base.F64_ne(I, float64(0)) != 0 {
		goto d
	}
	goto s
l:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(ap != 0)
	goto c
I:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(e)))
	I = aJ
	goto J
t:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4565(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, v, w, ao, ap, q, aq, r, x, ar, s, as, at, y, z, au int32
	var av, aw, ax, ay, t, A, az, aA, B, aB, aC, aD, g, aE, aF, l int32
	var C, n, D, aG, c, aH, E, aI, F, aJ, G, aK, H, I, aL, J int32
	var K, o, L, aM, d, aN, N, aO, O, aP, P, aQ, Q, R, aR, S int32
	var T, aS, h, U, aT, aU, e, aV, V, aW, W, aX, X, aY, Y, Z int32
	var aZ, i, a0, a1, aa, a2, ab, ac, a3, j, ad, a4, f, a5, ae, a6 int32
	var af, a7, ag, a8, ah, ai, a9, k, ba, bb, aj, bc, ak, al, bd, be int32
	var bf, bg, bh, bi, p, u, bj, am, bk int32
	_, _, _, _, _ = as, au, ax, az, aB
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1024 <= uint32(an) {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 17
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a3&8 != 0 {
		goto i
	}
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4930(m, bd+be<<2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
i:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bg != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4975(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v & 1023
	w = int32(uint32(v)>>10) & 1048575
	ao = *(*int32)(unsafe.Add(a, _consts[74]))
	if 524288 <= uint32(ao) {
		goto o
	}
	ax = 12715352
	ay = *(*int32)(unsafe.Add(a, _consts[75]))
	t = 2
	A = ay + w<<(uint(t)%32)
	az = 12715360
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA<<(uint(t)%32) | B
	aB = 12715376
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = aC - B
	aD = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[76])) = (A - aD) >> (uint(t) % 32)
p:
	goto k
o:
	ap = *(*int32)(unsafe.Add(a, _consts[75]))
	q = ap + w<<2
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if aq&-4 != l0 {
		goto q
	}
	s = q
r:
	as = 12715360
	at = *(*int32)(unsafe.Add(a, _consts[76]))
	y = 2
	z = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = at<<(uint(y)%32) | z
	au = 12715376
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = av - z
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[76])) = (s - aw) >> (uint(y) % 32)
	goto p
q:
	r = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = r + 2097152
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	if l0 != ar&-4 {
		r = x
		goto s
	}
	s = x
	goto r
t:
	j = l
	ad = g * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if a4 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af == 26 {
		goto w
	}
	ah = f
	ai = af
x:
	if ai&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, ah)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if k == 0 {
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ba&64 != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = bb - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
h:
	ak = 24
	al = ad - ak
	if al != 0 {
		j = j + ak
		ad = al
		goto u
	}
	goto b
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE != 131 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C&4 != 0 {
		goto z
	}
	if C&16 != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == aS {
		goto t
	}
	h = l
	U = g * 24
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aT == 0 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aU == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aV - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == 26 {
		goto D
	}
	Y = e
	Z = W
E:
	if Z&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, Y)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if i == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	ab = 24
	ac = U - ab
	if ac != 0 {
		h = h + ab
		U = ac
		goto B
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn4563(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
z:
	n = l
	D = g << 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aG == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 26 {
		goto H
	}
	H = c
	I = F
I:
	if I&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, H)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	J = 16
	K = D - J
	if K != 0 {
		n = n + J
		D = K
		goto F
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
H:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aJ&2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = G
	I = aK
	goto I
A:
	o = l
	L = g * 24
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if aM == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 26 {
		goto L
	}
	Q = d
	R = O
M:
	if R&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, Q)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
g:
	S = 24
	T = L - S
	if T != 0 {
		o = o + S
		L = T
		goto J
	}
	goto b
K:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
L:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aP&2 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = P
	R = aQ
	goto M
C:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
D:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aX&2 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	Z = aY
	goto E
v:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
w:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if a7&2 == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = ag
	ai = a8
	goto x
m:
	bh = *(*int32)(unsafe.Add(a, _consts[79]))
	bi = *(*int32)(unsafe.Add(a, _consts[80]))
	p = bi
	u = bh * 12
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == bj {
		goto O
	}
P:
	am = 12
	p = p + am
	u = u - am
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	goto P
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, g, p, H, I, J, K, c, L, N, d, q, O, r, k int32
	var s, i, P, Q, R, t, S, u, T, U, V, W, X, v, Y, Z int32
	var aa, ab, ac, ad, w, ae, x, y, af, ag, z, ah, ai, aj, ak, al int32
	var am, A, an, B, ao, l, n, j, h, ap, f, C, aq, ar, as, at int32
	var au, D, av, E, aw, F, ax, ay, e int32
	o = 0
	G = m.G0
	g = G - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 4 {
		c = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = K & J
h:
	e = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	h = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	f = 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(f-16) < uint32(aq) {
		goto m
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(D)
	if l0 != c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if av == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = D
	goto b
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L == 10 {
		goto n
	}
	d = l2
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if q != 8 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	v = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, c, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = o
		goto b
	}
f:
	m.StepsLeft = b - 1
	aa = Fn4655(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ac != 1 {
		x = aa
		goto i
	}
	m.StepsLeft = b - 1
	Fn4675(m, 8707933, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = H + 8
	goto c
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = N + 8
	goto o
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	B = an
s:
	if l0 == c {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B & x
	goto h
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ae
	goto i
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(k) < uint32(i) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if i != 1 {
		l = c
		n = d
		j = i
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if R == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(P&Q<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto h
v:
	l = d
	n = c
	j = k
	goto d
w:
	l = c
	n = d
	j = i
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	if y != 8 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ah = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = o
		goto b
	}
j:
	m.StepsLeft = b - 1
	aj = Fn4655(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if al != 1 {
		B = aj
		goto s
	}
	m.StepsLeft = b - 1
	Fn4675(m, 8707933, c, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		e = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = A
	goto b
t:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+f))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	au = as & at
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(au)
	f = f + 1
	goto l
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, g, p, H, I, J, K, c, L, N, d, q, O, r, k int32
	var s, i, P, Q, R, t, S, u, T, U, V, W, X, v, Y, Z int32
	var aa, ab, ac, ad, w, ae, x, y, af, ag, z, ah, ai, aj, ak, al int32
	var am, A, an, B, ao, l, n, j, h, ap, f, C, aq, ar, as, at int32
	var au, D, av, E, aw, F, ax, ay, e int32
	o = 0
	G = m.G0
	g = G - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 4 {
		c = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = K ^ J
h:
	e = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	h = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	f = 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(f-16) < uint32(aq) {
		goto m
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(D)
	if l0 != c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if av == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = D
	goto b
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L == 10 {
		goto n
	}
	d = l2
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if q != 8 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	v = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, c, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = o
		goto b
	}
f:
	m.StepsLeft = b - 1
	aa = Fn4655(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ac != 1 {
		x = aa
		goto i
	}
	m.StepsLeft = b - 1
	Fn4675(m, 8613970, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = H + 8
	goto c
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = N + 8
	goto o
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	B = an
s:
	if l0 == c {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B ^ x
	goto h
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ae
	goto i
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(k) < uint32(i) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if i != 1 {
		l = c
		n = d
		j = i
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if R == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32((P^Q)<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto h
v:
	l = d
	n = c
	j = k
	goto d
w:
	l = c
	n = d
	j = i
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	if y != 8 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ah = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = o
		goto b
	}
j:
	m.StepsLeft = b - 1
	aj = Fn4655(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if al != 1 {
		B = aj
		goto s
	}
	m.StepsLeft = b - 1
	Fn4675(m, 8613970, c, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		e = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = A
	goto b
t:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+f))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	au = as ^ at
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(au)
	f = f + 1
	goto l
}
func Fn4872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, p, ai, q, r, aj, L, ak, al, s, N, am, k, d int32
	var t, g, u, f, an, v, w, x, y, ao, ap, O, P, z, h, aq int32
	var ar, as, Q, R, at, au, av, l, S, aw, ax, ay, A, B, az, T int32
	var aA, aB, C, U, D, aC, V, aD, aE, e, aF, aG, i, aH, j, W int32
	var E, aI, F, G, H, X, Y, Z, I, aa, J, ab, ac, aJ, aK, aL int32
	var K, aM, aN, aO, ad, aP, aQ, aR, aS, aT, ae, af, n, o int32
	ag = m.G0
	c = ag - 48
	m.G0 = c
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ah == 1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = d + 16
	g = 10398960
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if f == an {
		goto p
	}
q:
	g = g + 12
	goto o
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	goto c
g:
	n = int32(1) << (uint(af) % 32)
	o = ae
	goto d
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if p != 15 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	if ai != 0 {
		goto h
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[83]))
	if r == q {
		s = q
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aj&64 != 0 {
		s = q
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[82]))
	if L == 0 {
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	s = base.B2i32(al&2 == 0)
i:
	N = s
s:
	if N == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8533847, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = l0 + 4
	switch p - 13 {
	case 0:
		goto u
	default:
		ae = k
		af = p
		goto g
	case 3:
		goto v
	case 5:
		n = 12
		o = k
		goto d
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = base.B2i32(ak != 0)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ae = l0 + 4
	af = 15
	goto g
a:
	m.StepsLeft = b
	return
v:
	n = 1022
	o = k
	goto d
u:
	n = 2097152
	o = k
	goto d
w:
	m.StepsLeft = b - 1
	aR = Fn4729(m, d, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8594641, c+32)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if at == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	av = Fn4768(m, au)
	a = m.M
	b = m.StepsLeft
	l = av
y:
	if l == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4877(m, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	if B == A {
		C = A
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if az&64 != 0 {
		C = A
		goto j
	}
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	if T == 0 {
		goto A
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	C = base.B2i32(aB&2 == 0)
j:
	U = C
B:
	if U == 0 {
		e = d
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	aC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	V = aC & 4
	if l == 1 {
		goto C
	}
	if V != 0 {
		e = d
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = aE
e:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aF&64 != 0 {
		i = e
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
	i = e
k:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aH != 1 {
		goto b
	}
	j = 10399136
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == aI {
		goto E
	}
F:
	j = j + 12
	goto D
G:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if h == 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aq&1 == 0 {
		goto w
	}
	if h == 13 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if h == 16 {
		goto I
	}
	Q = int32(1) << (uint(h) % 32)
J:
	if h == 18 {
		goto K
	}
	R = Q
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	goto c
p:
	if t == u {
		goto M
	}
	v = t
	w = u
	x = f
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto O
	}
	y = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[84]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[84]))))
	if O == P {
		v = v + y
		w = w + y
		x = x - y
		goto N
	}
	z = O - P
l:
	if z == 0 {
		goto G
	}
	goto q
M:
	z = 0
	goto l
O:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 18874496
	ar = *(*int32)(unsafe.Add(a, _consts[85]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+256))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	goto c
I:
	Q = 1022
	goto J
K:
	R = 12
	goto L
x:
	l = 0
	goto y
z:
	m.StepsLeft = b - 1
	S = Fn4794(m, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4738(m, S, 8553641)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = S
	goto k
A:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	U = base.B2i32(aA != 0)
	goto B
C:
	if V != 0 {
		e = d
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = aD
	goto e
b:
	aO = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	ad = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4477(m, ad)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto c
P:
	ab = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	if ac != 0 {
		goto Q
	}
R:
	aL = *(*int32)(unsafe.Add(a, _consts[88]))
	if aL != 0 {
		goto S
	}
	K = 8762000
T:
	if ab != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4464(m, 128, 8527219, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	F = 0
	if E == F {
		J = F
		goto m
	}
	G = t
	H = W
	X = E
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if Y == Z {
		goto W
	}
	J = Y - Z
m:
	if J == 0 {
		goto P
	}
	goto F
W:
	I = 1
	aa = X - I
	if aa != 0 {
		G = G + I
		H = H + I
		X = aa
		goto V
	}
	J = F
	goto m
Q:
	m.StepsLeft = b - 1
	aJ = Fn4502(m, ac, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	goto R
S:
	K = 8714745
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn4464(m, 128, 8527117, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, d, ah, ai, e, aj, u, ak, al, v, am, w, E, an, F int32
	var ao, j, G, x, q, H, I, ap, aq, r, J, ar, as, K, L, N int32
	var at, y, au, av, aw, ax, k, z, ay, az, A, aA, O, aB, aC, aD int32
	var f, P, Q, g, l, R, aE, aF, aG, aH, aI, s, S, T, h, B int32
	var C, aJ, n, aK, aL, U, aM, aN, aO, aP, aQ, aR, c, aS, aT, V int32
	var W, X, Y, aU, aV, Z, aW, aX, aa, ab, ac, t, aY, aZ, a0, a1 int32
	var D, ad, o, i, ae, a2, a3, af, a4, a5, a6, a7 int32
	var a8, a9, ba int64
	p = 0
	ag = m.G0
	d = ag - 48
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aj != 256 {
		j = p
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ak != 64 {
		j = p
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if al != 6 {
		j = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, _consts[85]))
	w = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if v == w {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+12))
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if E != an {
		j = p
		goto c
	}
	F = 16
	m.StepsLeft = b - 1
	ao = Fn10583(m, v+F, w+F, E)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(ao == 0)
c:
	G = j
m:
	if G != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	av = Fn4894(m, au)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto o
	}
p:
	k = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if z != 512 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k = aI
	goto q
e:
	m.StepsLeft = b - 1
	Fn4814(m, d, ah)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4889(m, l0, 82, d+24, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aT == 1 {
		goto s
	}
t:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if o == 173 {
		goto u
	}
	i = 3
v:
	switch l2 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
	}
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
l:
	G = 1
	goto m
n:
	x = 0
	q = 12715548
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		r = x
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I&16 != 0 {
		r = x
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ap != 0 {
		goto C
	}
	if I&4194304 == 0 {
		r = x
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	q = aq
	goto B
h:
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at | 131072
	goto e
D:
	if r != 0 {
		goto E
	}
	J = 0
	m.StepsLeft = b - 1
	ar = Fn4776(m, d+24, 184, J, J)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto F
	default:
		goto h
	}
G:
	goto D
d:
	goto G
C:
	r = 1
	goto d
E:
	L = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto h
a:
	m.StepsLeft = b
	return 0
F:
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(ar)+27)) = uint8(K)
	L = K
	goto H
o:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	ax = aw | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ax)
	goto p
i:
	m.StepsLeft = b - 1
	Fn4899(m, d+24, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
f:
	S = f - s
	if uint32(S) <= uint32(f) {
		goto I
	}
	T = 0
J:
	h = Q + s*28
	B = T
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto i
	}
	C = h + 24
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aJ != 0 {
		goto L
	}
M:
	h = h + 28
	B = B - 1
	goto K
N:
	s = l
	goto f
r:
	if base.B2i32(z != 257)&base.B2i32(z != 517) == 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	A = Fn4883(m, d+24, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	switch O - 84 {
	case 0, 3:
		goto j
	case 1, 2:
		goto g
	default:
	}
	switch O - 93 {
	case 0, 3:
		goto j
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn4846(m, d+24, e, l2)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if ai != 514 {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aC != 2 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(f) < uint32(y) {
		goto Q
	}
	P = y
R:
	Q = *(*int32)(unsafe.Add(a, _consts[90]))
	g = Q + f*28 - 24
	l = f
	R = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(y) {
		s = P
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	if aE != 2 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF != R {
		goto k
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	if aG == 2 {
		goto T
	}
	s = l - 1
	goto f
k:
	goto N
O:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	az = ay | 32768
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(az)
	goto P
j:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 3
	goto g
Q:
	P = f
	goto R
T:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g - 28
	l = l - 1
	R = aH
	goto S
I:
	T = S
	goto J
L:
	m.StepsLeft = b - 1
	n = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(n))) = a9
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aL
	U = h + 16
	ba = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ba
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, _consts[83]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = base.I32_div_s(n-aO, int32(28))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
	goto M
s:
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+124))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = W + X<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aU != 6 {
		goto U
	}
	aa = V
	ab = W
	ac = X
V:
	t = *(*int32)(unsafe.Add(a, uint32(ac<<4+ab)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aY == 0 {
		goto W
	}
	D = aa
X:
	ad = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = ad + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	goto t
U:
	m.StepsLeft = b - 1
	Fn4664(m, Y)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+124))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = Z
	ab = aW
	ac = aX
	goto V
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	a0 = Fn4486(m, t+16, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[83]))
	D = a1
	goto X
u:
	i = 1
	goto v
A:
	a7 = i*5 + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a7)
	goto b
z:
	a6 = i<<2 + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a6)
	goto b
y:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	a5 = a4 + i*3
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a5)
	goto b
x:
	a3 = i<<1 + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a3)
	goto b
w:
	a2 = i + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a2)
	goto b
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, e, w, O, x, y, c, P, Q, k, R, z, S, A, B, d int32
	var T, U, l, V, g, W, C, f, D, X, Y, Z, aa, ab, E, F int32
	var h, ac, G, r, ad, ae, s, af, n, ag, ah, H, t, i, ai, aj int32
	var I, j, ak, J, u, al, am, v, an, o, ao, ap, K, L, aq, p int32
	var ar, q, as int32
	N = m.G0
	e = N - 32
	m.G0 = e
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 0 < g {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g < h {
		goto h
	}
	if h <= 0 {
		goto i
	}
	if 107374182 < uint32(h) {
		goto j
	}
	G = 1
	r = int32(uint32(h+G)>>(uint(G)%32)) + h
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	s = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ad, r*20)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if s == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = s
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = s
	t = ah
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = t + 1
	i = H + t*20
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l4
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if I < j {
		goto n
	}
	if j <= 0 {
		goto o
	}
	if 536870911 < uint32(j) {
		goto p
	}
	J = 1
	u = int32(uint32(j+J)>>(uint(J)%32)) + j
q:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	am = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	v = m.T0[am].(func(*base.Module, int32, int32) int32)(m, al, u<<2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if v == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = v
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	K = v
	L = ap
s:
	*(*int32)(unsafe.Add(a, uint32(K+L<<2))) = aj
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = aq + 1
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return
d:
	w = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 8635583
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	c = 0
	m.StepsLeft = b - 1
	P = Fn5494(m, c, c, c, c, c, 14, w, 3, c, y, x, c, O-x, 8735765, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	m.StepsLeft = b - 1
	Fn5484(m, k, k, k, 14, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	z = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 8635533
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	d = 0
	m.StepsLeft = b - 1
	T = Fn5494(m, d, d, d, d, d, 14, z, 3, d, B, A, d, S-A, 8735765, e+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if 0 <= T {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	m.StepsLeft = b - 1
	Fn5484(m, l, l, l, 14, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
f:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = 20
	f = W + g*C - C
	D = g + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X != l2 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if Y != Z {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aa != l4 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ab == l5 {
		goto a
	}
c:
	E = 1
	F = D - E
	if uint32(E) < uint32(F) {
		f = f - 20
		D = F
		goto t
	}
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	q = 0
	m.StepsLeft = b - 1
	Fn5484(m, q, q, q, 14, q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	p = 0
	m.StepsLeft = b - 1
	Fn5484(m, p, p, p, 14, p)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	H = ac
	t = g
	goto m
i:
	r = 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	m.StepsLeft = b - 1
	Fn5484(m, n, n, n, 14, n)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	K = ak
	L = I
	goto s
o:
	u = 8
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	o = 0
	m.StepsLeft = b - 1
	Fn5484(m, o, o, o, 14, o)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, g, G, H, I, f, J, h, aj, ak, al, am, an, ao, i, j int32
	var l, K, ap, k, aq, L, ar, as, at, au, p, q, r, s, av, aw int32
	var N, ax, O, P, Q, t, u, R, ay, S, az, aA, v, w, x, y int32
	var T, aB, U, n, V, z, aC, W, A, aD, o, X, B, aE, c, aF int32
	var Y, aG, aH, aI, aJ, C, Z, aK, aa, aL, ab, ac, ad, D, ae, aM int32
	var aN, af, ag, e, ah, aO, aP, aQ, aR, E, F, d int32
	ai = m.G0
	g = ai - 16
	m.G0 = g
	if l7 != 0 {
		goto l
	}
m:
	G = 115
	H = 0
	if base.B2i32(l0 == H)|base.B2i32(l2 == H) != 0 {
		d = G
		goto a
	}
	if l1 != 0 {
		goto n
	}
	I = 44
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if f == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch l3 - 1 {
	case 0, 1, 2:
		goto q
	case 3, 4:
		goto r
	default:
		d = G
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
l:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	goto m
n:
	I = 48
	goto o
p:
	d = 522
	goto a
d:
	X = 2
	B = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aE = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	c = m.T0[aE].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if c != 0 {
		goto s
	}
	ag = 0
t:
	e = ag
u:
	if e == 0 {
		d = X
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn5104(m, o, l2, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if ah < 0 {
		goto v
	}
	if ah == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	aR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aR
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if E == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = e
y:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	F = 0
	if l7 == F {
		d = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = e
	d = F
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if W != 0 {
		o = W
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn5101(m, 0, J)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = A
	if A != 0 {
		o = A
		goto d
	}
	d = 2
	goto a
q:
	h = 0
	if l2 == h {
		i = h
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch aj - 97 {
	case 0:
		goto z
	default:
		i = h
	case 6:
		goto A
	case 11:
		goto B
	case 16:
		goto C
	}
c:
	j = i
e:
	if j == 0 {
		goto g
	}
	l = 117
	if base.B2i32(l6 == 0)|base.B2i32(l3 != 1) != 0 {
		d = l
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+40))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if K != k {
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	if aq != 0 {
		goto h
	}
	L = k - 34
	if 28 < uint32(L) {
		goto h
	}
	if int32(1)<<(uint(L)%32)&268435489 != 0 {
		goto g
	}
h:
	if K != 38 {
		d = l
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	if ar != 35 {
		d = l
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+2)))
	if as == 120 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 3878960
	u = 10
	R = base.I32_div_u_s(k, u)
	ay = base.I32_rem_u_s(R, u)
	S = 48
	az = ay | S
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(az)
	aA = k - R*u | S
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(aA)
	v = l6 + 2
	w = g + 8
	if v == w {
		goto E
	}
	if v == 0 {
		goto F
	}
	if w == 0 {
		goto G
	}
	x = v
	y = w
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if T != aB {
		goto I
	}
	U = 1
	if T != 0 {
		x = x + U
		y = y + U
		goto H
	}
	n = 1
f:
	if n == 0 {
		d = l
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if V != 0 {
		o = V
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn5101(m, 0, J)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = z
	if z != 0 {
		o = z
		goto d
	}
	d = 2
	goto a
C:
	m.StepsLeft = b - 1
	ao = Fn5025(m, l2, 8410684)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		i = h
		goto c
	}
	i = 12486592
	goto c
z:
	m.StepsLeft = b - 1
	am = Fn5025(m, l2, 8479246)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	an = Fn5025(m, l2, 8441307)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		i = h
		goto c
	}
	j = 12486512
	goto e
A:
	m.StepsLeft = b - 1
	al = Fn5025(m, l2, 8421492)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		i = h
		goto c
	}
	j = 12486352
	goto e
B:
	m.StepsLeft = b - 1
	ak = Fn5025(m, l2, 8419865)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		i = h
		goto c
	}
	j = 12486272
	goto e
J:
	j = 12486432
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3878960
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(au)
	p = l6 + 3
	q = g + 12
	if p != q {
		goto K
	}
L:
	Q = 0
M:
	t = Q
j:
	if t == 0 {
		goto g
	}
	d = l
	goto a
K:
	if p == 0 {
		goto N
	}
	if q == 0 {
		goto O
	}
	r = p
	s = q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[94]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[94]))))
	O = aw - ax
	if O != 0 {
		Q = O
		goto M
	}
	P = 1
	if N != 0 {
		r = r + P
		s = s + P
		goto P
	}
	goto L
N:
	t = -1
	goto j
O:
	t = 1
	goto j
E:
	n = 1
	goto f
F:
	n = 0
	goto f
G:
	n = 0
	goto f
I:
	n = 0
	goto f
b:
	m.StepsLeft = b
	return 0
s:
	base.MemoryFill(m, c, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	if B != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	aG = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	C = aG
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	if C == 0 {
		goto i
	}
	if l4 != 0 {
		goto T
	}
U:
	if l5 != 0 {
		goto V
	}
W:
	if l6 == 0 {
		goto X
	}
	if l6 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	ab = Fn10596(m, l6)
	a = m.M
	b = m.StepsLeft
	ac = 0
	if ac < ab {
		goto Z
	}
	ad = ac
aa:
	D = ad
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	m.StepsLeft = b - 1
	ae = Fn5021(m, l6, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	if ae != 0 {
		goto k
	}
i:
	m.StepsLeft = b - 1
	Fn5174(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	e = 0
	goto u
ac:
	m.StepsLeft = b - 1
	aI = Fn5506(m, Y, l2, -1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	C = aI
	goto S
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if Y != 0 {
		goto ac
	}
	goto R
k:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	ag = c
	goto t
X:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto k
T:
	m.StepsLeft = b - 1
	Z = Fn5022(m, l4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	if Z == 0 {
		goto i
	}
	goto U
V:
	m.StepsLeft = b - 1
	aa = Fn5022(m, l5)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	if aa == 0 {
		goto i
	}
	goto W
Y:
	D = 0
	goto ab
Z:
	ad = ab
	goto aa
v:
	m.StepsLeft = b - 1
	Fn5174(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	d = X
	goto a
w:
	m.StepsLeft = b - 1
	Fn5174(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	d = 107
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	goto y
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bq, c, j, ad, ae, af, br, ag, ah, ai, bs, s, bt, aj, ak, al int32
	var am, bu, an, ao, ap, bv, t, u, bw, bx, aq, by, v, bz, bA, w int32
	var bB, ar, e, as, at, x, p, au, av, bC, aw, ax, ay, az, bD, aA int32
	var aB, aC, bE, y, z, bF, bG, bH, A, bI, bJ, q, C, D, aD, bK int32
	var aE, k, h, aF, aG, aH, aI, aJ, aK, aL, E, aM, F, aN, aO, G int32
	var aP, aQ, aR, aS, H, I, J, K, aT, aU, L, aV, aW, aX, f, N int32
	var aY, bL, aZ, bM, bN, bO, bP, bQ, a0, O, P, a1, bR, l, a2, n int32
	var i, a3, a4, a5, a6, a7, a8, a9, Q, ba, R, bb, bc, S, bd, be int32
	var bf, bg, T, U, V, W, bh, bi, X, bj, bk, bl, g, Y, bm, bS int32
	var bn, bT, bU, bV, bW, bX, bo, Z, aa, bp, bY, o, B, bZ, b0, b1 int32
	var b2, b3, ab, b4, b5, b6, r, b7, ac, b8, b9, d int32
	_, _, _, _, _ = bw, bz, bF, bI, bZ
	bq = m.G0
	c = bq - 80
	m.G0 = c
	j = 1
	switch l3 - 5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		d = j
	case 5:
		goto A
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
h:
	b8 = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	d = ac
	goto a
B:
	if l0 != 0 {
		goto C
	}
	r = 0
	m.StepsLeft = b - 1
	Fn5484(m, r, r, r, 23, r)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	d = r
	goto a
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aE == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	if k == 0 {
		goto k
	}
	h = 0
	if base.B2i32(k == h)|base.B2i32(l4 == h) != 0 {
		l = h
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aF == 0 {
		l = h
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = base.I32_rotl(aG, int32(15))
	aI = aG ^ 15104
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aJ != 0 {
		goto D
	}
	G = aI
	aP = aH
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = G * 81
	aS = 7
	H = 5
	I = base.I32_rotl(aR+base.I32_rotl(aP+G*9, aS)*H, aS) * H
	J = I ^ aR + base.I32_rotl(I, int32(14))
	K = J ^ I + base.I32_rotl(J, int32(26))
	aT = K ^ J + base.I32_rotl(K, H)
	aU = aT ^ K + base.I32_rotl(aT, int32(24))
	L = aF - 1
	aV = aU & L
	aW = aQ + aV*20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		l = h
		goto c
	}
	f = aW
	N = 0
	aY = aX
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != aU|-2147483648 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(bL == 0)|base.B2i32(aZ != l4) != 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bM != 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bN == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	bO = Fn10589(m, aZ, l4)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bP != 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bQ == 0 {
		goto m
	}
i:
	a0 = N + (aV + 1)
	if a0&L != 0 {
		goto G
	}
	O = aQ
H:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		l = h
		goto c
	}
	a1 = N + 1
	if uint32(a1) <= uint32((a0-P)&L) {
		f = O
		N = a1
		aY = P
		goto F
	}
	l = h
c:
	if l != 0 {
		d = j
		goto a
	}
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a2 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	if n == 0 {
		goto n
	}
	i = 0
	if base.B2i32(n == i)|base.B2i32(l4 == i) != 0 {
		o = i
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a3 == 0 {
		o = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = base.I32_rotl(a4, int32(15))
	a6 = a4 ^ 15104
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a7 != 0 {
		goto I
	}
	S = a6
	bd = a5
J:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = S * 81
	bg = 7
	T = 5
	U = base.I32_rotl(bf+base.I32_rotl(bd+S*9, bg)*T, bg) * T
	V = U ^ bf + base.I32_rotl(U, int32(14))
	W = V ^ U + base.I32_rotl(V, int32(26))
	bh = W ^ V + base.I32_rotl(W, T)
	bi = bh ^ W + base.I32_rotl(bh, int32(24))
	X = a3 - 1
	bj = bi & X
	bk = be + bj*20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		o = i
		goto d
	}
	g = bk
	Y = 0
	bm = bl
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != bi|-2147483648 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(bS == 0)|base.B2i32(bn != l4) != 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bT != 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bU == 0 {
		goto p
	}
o:
	m.StepsLeft = b - 1
	bV = Fn10589(m, bn, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bW != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bX == 0 {
		goto p
	}
j:
	bo = Y + (bj + 1)
	if bo&X != 0 {
		goto L
	}
	Z = be
M:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		o = i
		goto d
	}
	bp = Y + 1
	if uint32(bp) <= uint32((bo-aa)&X) {
		g = Z
		Y = bp
		bm = aa
		goto K
	}
	o = i
d:
	if o != 0 {
		d = j
		goto a
	}
n:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	bZ = Fn5330(m, l0, l1, 537, 2, l2, l4, B, B, 8759510, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	d = B
	goto a
z:
	m.StepsLeft = b - 1
	w = Fn5022(m, l4)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if w == 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ar == 0 {
		ac = j
		goto h
	}
	e = w
	as = ar
	at = j
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = as
	p = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = x & 255
	switch au {
	case 0, 9, 10, 13, 32:
		goto P
	default:
	}
	av = p + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	x = bC
	p = av
	goto O
y:
	if l1 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ad == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if ae == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	af = Fn5112(m, ae, l4)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		s = af
		goto r
	}
q:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if br == 1 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ag == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if ah == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ai = Fn5112(m, ah, l4)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		s = ai
		goto r
	}
e:
	m.StepsLeft = b - 1
	bs = Fn5176(m, l4)
	a = m.M
	b = m.StepsLeft
	s = bs
r:
	if s != 0 {
		aq = s
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bt == 1 {
		goto Q
	}
R:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	m.StepsLeft = b - 1
	bw = Fn5330(m, l0, l1, 535, 2, l2, l4, u, u, 8759043, c+48)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	d = u
	goto a
s:
	by = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if by == 3 {
		d = j
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	m.StepsLeft = b - 1
	bz = Fn5330(m, l0, l1, 511, 2, l2, l4, v, v, 8741224, c - -64)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	d = v
	goto a
Q:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = aj
	if l1 == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ak == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if al == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	am = Fn5112(m, al, l4)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		t = am
		goto u
	}
t:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bu == 1 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if an == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if ao == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn5112(m, ao, l4)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		t = ap
		goto u
	}
f:
	m.StepsLeft = b - 1
	bv = Fn5176(m, l4)
	a = m.M
	b = m.StepsLeft
	t = bv
u:
	if t != 0 {
		aq = t
		goto s
	}
	goto R
b:
	m.StepsLeft = b
	return 0
S:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aw)
	if l1 == aw {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ax == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if ay == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	az = Fn5112(m, ay, e)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		y = az
		goto w
	}
v:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bD == 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	if aB == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aC = Fn5112(m, aB, e)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		y = aC
		goto w
	}
g:
	m.StepsLeft = b - 1
	bE = Fn5176(m, e)
	a = m.M
	b = m.StepsLeft
	y = bE
w:
	if y == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if bH == 3 {
		q = at
		goto x
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	m.StepsLeft = b - 1
	bI = Fn5330(m, l0, l1, 511, 2, l2, e, A, A, 8741284, c+32)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	q = A
x:
	if au == 0 {
		ac = q
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	C = p
	D = x
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch D & 255 {
	case 0:
		ac = q
		goto h
	default:
		e = C
		as = D
		at = q
		goto N
	case 9, 10, 13, 32:
		goto V
	}
P:
	goto S
T:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	bF = Fn5330(m, l0, l1, 535, 2, l2, e, z, z, 8759097, c+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	q = z
	goto x
V:
	aD = C + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	C = aD
	D = bK
	goto U
D:
	aK = aJ
	aL = aI
	E = l4 + 1
	aM = aH
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = (aL + aK&255) * 9
	aN = base.I32_rotl(F+aM, int32(7)) * 5
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO != 0 {
		aK = aO
		aL = F
		E = E + 1
		aM = aN
		goto W
	}
	G = F
	aP = aN
	goto E
X:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = bR
	goto c
m:
	goto X
G:
	O = f + 20
	goto H
I:
	a8 = a7
	a9 = a6
	Q = l4 + 1
	ba = a5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = (a9 + a8&255) * 9
	bb = base.I32_rotl(R+ba, int32(7)) * 5
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bc != 0 {
		a8 = bc
		a9 = R
		Q = Q + 1
		ba = bb
		goto Y
	}
	S = R
	bd = bb
	goto J
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = bY
	goto d
p:
	goto Z
L:
	Z = g + 20
	goto M
C:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b1&2 != 0 {
		goto aa
	}
	ab = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, ab, b4, b5, 23, ab)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	d = ab
	goto a
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	d = 0
	goto a
}
func Fn5528(m *base.Module, l0 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, O, P, r, Q, s, t, av, u, aw, R, ax, ay, az float64
	var c, v, S, T, U, V, f, w, W, x, X, Y, Z, y, d, z int32
	var aa, g, A, B, ab, h, k, l, ac, ad, ae, af, ag, n, o, ah int32
	var C, D, ai, E, aj, e, F, ak, p, aA, i, G, H, al, am, q int32
	var I, J, K, an, ao, ap, aq, ar, L, as, N, at, aB, au int32
	j = float64(0)
	if l0 == 0 {
		goto e
	}
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = v - 9
	T = 0
	if base.B2i32(23 < uint32(S))|base.B2i32(int32(1)<<(uint(S)%32)&8388627 == T) == T {
		goto g
	}
	U = base.B2i32(v == 45)
	V = c + U
	f = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if base.B2i32(f != 46)&base.B2i32(uint32((f-58)&255) < 246) == 0 {
		goto h
	}
	ay = *(*float64)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a
	return ay
e:
	m.StepsLeft = a
	return float64(0)
g:
	c = c + 1
	goto f
a:
	az = *(*float64)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a
	return az
h:
	w = f - 48
	if uint32(w&255) <= 9 {
		goto i
	}
	d = V
	z = f
	r = j
j:
	if z == 46 {
		goto k
	}
	e = d
	F = z
	u = r
l:
	if F|32 != 101 {
		goto m
	}
	p = 0
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	switch aA - 43 {
	case 0:
		goto n
	default:
		i = e + 1
		G = p
	case 2:
		goto o
	}
b:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if uint32((H-48)&255) <= 9 {
		goto p
	}
	an = i
	ao = H
	ap = p
q:
	aq = an
	ar = ao
	L = ap
	as = G
r:
	N = aq + 1
	at = ar
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch at {
	case 0:
		goto t
	default:
	case 9, 10, 13, 32:
		goto u
	}
	aw = *(*float64)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a
	return aw
i:
	W = f
	x = U
	O = j
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 48
	P = base.F64_add(base.F64_mul(O, float64(10)), base.F64_convert_i32_u(W-X))
	Y = 1
	Z = x + Y
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+x+Y))))
	if uint32((y-X)&255) < 10 {
		W = y
		x = Z
		O = P
		goto v
	}
	d = c + Z
	z = y
	r = P
	goto j
k:
	aa = d + 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 48 <= uint32(g) {
		goto w
	}
	if 10 <= uint32(w&255) {
		goto a
	}
	h = 0
	k = g
	l = aa
c:
	if 9 < uint32((k-48)&255) {
		C = h
		D = l
		t = j
		goto d
	}
	ac = h
	ad = k
	ae = l
	Q = j
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 48
	s = base.F64_add(base.F64_mul(Q, float64(10)), base.F64_convert_i32_u(ad-af))
	ag = 1
	n = ac + ag
	o = ae + ag
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if 9 < uint32((ah-af)&255) {
		C = n
		D = o
		t = s
		goto d
	}
	if uint32(n) < uint32(h+20) {
		ac = n
		ad = ah
		ae = o
		Q = s
		goto x
	}
	C = n
	D = o
	t = s
d:
	ai = D - 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = ai + 1
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if uint32((aj-48)&255) < 10 {
		ai = E
		goto y
	}
	m.StepsLeft = a - 1
	av = Fn10526(m, float64(10), base.F64_convert_i32_u(C))
	b = m.M
	a = m.StepsLeft
	e = E
	F = aj
	u = base.F64_add(r, base.F64_div(t, av))
	goto l
z:
	A = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(d+A+2))))
	if ab == 48 {
		A = B
		goto A
	}
	h = B
	k = ab
	l = B + d + 1
	goto c
w:
	if base.B2i32(10 <= uint32(w&255))&base.B2i32(58 <= uint32(g)) != 0 {
		goto a
	}
	if g == 48 {
		goto z
	}
	h = 0
	k = g
	l = aa
	goto c
m:
	ak = 0
	aq = e
	ar = F
	L = ak
	as = ak
	goto r
n:
	i = e + 2
	G = p
	goto b
o:
	i = e + 2
	G = 1
	goto b
p:
	al = i
	am = H
	q = p
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q < 1000000 {
		goto C
	}
	I = q
D:
	J = al + 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if uint32((K-48)&255) < 10 {
		al = J
		am = K
		q = I
		goto B
	}
	an = J
	ao = K
	ap = I
	goto q
C:
	I = q*10 + am - 48
	goto D
t:
	if v == 45 {
		goto E
	}
	R = u
F:
	if as != 0 {
		goto G
	}
	au = L
H:
	m.StepsLeft = a - 1
	ax = Fn10526(m, float64(10), base.F64_convert_i32_s(au))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.F64_mul(R, ax)
u:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	N = N + 1
	at = aB
	goto s
E:
	R = base.F64_neg(u)
	goto F
G:
	au = 0 - L
	goto H
}
func Fn5534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aa, k, ab, c, ac, z, p, ad, d, q, A, ae, l, af, ag int32
	var ah, ai, r, s, t, u, B, aj, C, i, D, f, ak, E, F, G int32
	var H, v, al, am, I, an, ao, w, ap, aq, e, ar, J, K, as, L int32
	var N, at, au, av, aw, ax, ay, O, P, Q, x, R, j, az, g, aA int32
	var S, aB, T, aC, aD, U, aE, aF, aG, aH, aI, h, V, aJ, W, aK int32
	var aL, aM, aN, n, X, aO, Y, aP, Z int32
	var y int64
	o = 0
	if l0 == o {
		goto l
	}
	c = l0
m:
	if l1 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac <= 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ad+p<<2)))
	if base.B2i32(z <= 0) == 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if f <= ak {
		goto q
	}
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao != 18 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ap == 18 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	e = m.T0[aq].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 18
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != 0 {
		goto v
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	N = Fn5022(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	if N != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
x:
	ax = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto y
	}
z:
	aM = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return Z
l:
	aa = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	k = m.T0[aa].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if k == 0 {
		Z = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	c = k
	goto m
a:
	m.StepsLeft = b
	return 0
e:
	Z = c
	goto j
g:
	Y = p + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y < aP {
		p = Y
		goto n
	}
	goto e
o:
	q = 0
	A = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(ae+q)))
	if l == d {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if af != 18 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag != 18 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah != ai {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == s {
		goto B
	}
	if r == 0 {
		goto C
	}
	if s == 0 {
		goto D
	}
	t = r
	u = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if B != aj {
		goto F
	}
	C = 1
	if B != 0 {
		t = t + C
		u = u + C
		goto E
	}
	i = 1
b:
	if i != 0 {
		goto g
	}
h:
	D = A - 1
	if D != 0 {
		q = q + 4
		A = D
		goto A
	}
	goto p
B:
	i = 1
	goto b
C:
	i = 0
	goto b
D:
	i = 0
	goto b
F:
	i = 0
	goto b
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aO+X<<2))) = n
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	n = e
	goto c
q:
	if f <= 0 {
		goto G
	}
	if 9999999 < uint32(f) {
		goto f
	}
	E = 10000000
	F = 1
	G = int32(uint32(f+F) >> (uint(F) % 32))
	if uint32(E-G) < uint32(f) {
		goto H
	}
	H = G + f
I:
	v = H
J:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	I = m.T0[am].(func(*base.Module, int32, int32) int32)(m, al, v<<2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if I == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	goto r
G:
	v = 10
	goto J
H:
	H = E
	goto I
s:
	n = d
	goto c
t:
	n = d
	goto c
u:
	n = d
	goto c
v:
	m.StepsLeft = b - 1
	K = Fn5022(m, J)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	if K == 0 {
		goto x
	}
	goto w
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < P {
		goto K
	}
	W = O
L:
	aK = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto z
K:
	Q = 0
	x = Q
	R = Q
	j = P
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(az+x)))
	if g == 0 {
		h = j
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aA != 18 {
		h = j
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S == 0 {
		h = j
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aB == 18 {
		h = j
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if T != 0 {
		goto N
	}
O:
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U != 0 {
		goto P
	}
k:
	aG = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aI
d:
	V = R + 1
	if V < h {
		x = x + 4
		R = V
		j = h
		goto M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = aJ
	goto L
N:
	aC = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto O
P:
	aE = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5580(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, E, F, o, G, p, H, I, J, u, h, i, K, L, N int32
	var O, c, P, Q, R, S, q, T, U, V, W, X, r, Y, v, w int32
	var x, Z, y, z, j, A, aa, ab, s, ac, ad, ae, af, B, k, l int32
	var ag, ah, C, ai, d, aj, ak, al, t, am, an, ao, n, ap int32
	var f, g int64
	D = m.G0
	e = D - 48
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r <= 0 {
		goto h
	}
	v = 1
	w = r - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != v {
		goto i
	}
	y = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if j == A {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab == 4 {
		n = j
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn5529(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s == 0 {
		goto l
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, ae, j)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+200))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	ag = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = s
	ah = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ah - 1
	n = l
c:
	m.StepsLeft = b - 1
	Fn5525(m, l0, n)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	o = Fn5441(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	K = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = o
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L - 1
	m.StepsLeft = b - 1
	Fn5525(m, l0, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	c = m.T0[O].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn5525(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+132))
	I = *(*int32)(unsafe.Add(a, uint32(p)+128))
	m.StepsLeft = b - 1
	Fn5484(m, H, 0, I, 12, p+136)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	m.StepsLeft = b - 1
	Fn5525(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(q)+132))
	U = *(*int32)(unsafe.Add(a, uint32(q)+128))
	m.StepsLeft = b - 1
	Fn5484(m, T, 0, U, 12, q+136)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, e+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Z = *(*int32)(unsafe.Add(a, uint32(x+r<<2-8)))
	y = Z
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, e+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto m
e:
	C = 0
	ai = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	d = m.T0[ai].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		n = C
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)+132))
	an = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	Fn5484(m, am, 0, an, 12, t+136)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = C
	goto c
s:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	n = d
	goto c
}
func Fn5596(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, T, c, U, x, V, y, W, X, z, Y, Z, A, h, B, C int32
	var D, aa, E, F, ab, q, ac, G, r, s, ad, ae, i, af, ag, ah int32
	var j, H, t, I, k, J, u, K, v, L, N, O, P, Q, w, ai int32
	var aj, l, ak, al, R, g, e, am, an, S, ao, d, ap, n, aq, ar int32
	var as, o, at int32
	var f int64
	p = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	if l0 == p {
		goto b
	}
	if l1 != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x <= 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if W == 4 {
		h = x
		goto f
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y == 4 {
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if G == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	s = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ad = Fn5454(m, s, 8529696, 8568525, c+44)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+128))
	m.StepsLeft = b - 1
	Fn5484(m, af, 0, ag, 12, i+136)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if H != 0 {
		s = H
		goto o
	}
	l = 0
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, ak, q)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(R)+200))
	if g == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an - 1
	o = e
d:
	m.StepsLeft = b - 1
	Fn5525(m, l0, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
f:
	B = 1
	C = h - B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != B {
		goto q
	}
	E = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = D + C<<2
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	q = ab
	goto g
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < A {
		h = A
		goto f
	}
	q = p
	goto g
q:
	aa = *(*int32)(unsafe.Add(a, uint32(D+h<<2-8)))
	E = aa
	goto r
n:
	l = 0
	goto i
p:
	t = 0
	if r == t {
		w = t
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I == 0 {
		goto s
	}
	k = 0
	J = I
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = J & 255
	if uint32(u-97) < 26 {
		goto u
	}
	K = u
v:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if uint32(v-97) < 26 {
		goto w
	}
	L = v
x:
	if K != L {
		w = t
		goto j
	}
	N = k + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+(r+1)))))
	if O != 0 {
		k = N
		J = O
		goto t
	}
	P = N
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+j))))
	w = base.B2i32(Q == 0) | base.B2i32(Q == 45)
j:
	ai = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = w
	goto i
s:
	P = 0
	goto y
u:
	K = u & 95
	goto v
w:
	L = v & 95
	goto x
c:
	S = 0
	ao = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	d = m.T0[ao].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if d != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		o = S
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5484(m, aq, 0, ar, 12, n+136)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = S
	goto d
z:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	o = d
	goto d
}
func Fn6010(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, N, O, P, Q, f, R, n, S, T, g, U, o, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h, w int32
	var x, y, p, z, A, B, i, am, q, j, an, C, D, E, F, k int32
	var l, G, r, ao, s, H, t, u, ap, I, aq, J, e, K, L int32
	var d, c int64
	_, _, _, _ = P, Q, S, T
	v = 0
	N = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if N == v {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn5511(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = 12718004
	Q = 12718000
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	R = *(*int32)(unsafe.Add(a, _consts[99]))
	n = f ^ R
	*(*int32)(unsafe.Add(a, _consts[99])) = base.I32_rotl(n, int32(13))
	*(*int32)(unsafe.Add(a, _consts[98])) = n<<9 ^ base.I32_rotl(f, int32(26)) ^ n
	*(*int32)(unsafe.Add(a, _consts[100])) = (f*-957401248 | int32(uint32(f*-1640531525)>>27)) * 5
	S = 12718004
	T = 12718000
	g = *(*int32)(unsafe.Add(a, _consts[98]))
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	o = g ^ U
	*(*int32)(unsafe.Add(a, _consts[99])) = base.I32_rotl(o, int32(13))
	*(*int32)(unsafe.Add(a, _consts[98])) = o<<9 ^ base.I32_rotl(g, int32(26)) ^ o
	d = 0
	*(*int64)(unsafe.Add(a, _consts[101])) = d
	*(*int32)(unsafe.Add(a, _consts[102])) = (g*-957401248 | int32(uint32(g*-1640531525)>>27)) * 5
	*(*int64)(unsafe.Add(a, _consts[103])) = d
	*(*int64)(unsafe.Add(a, _consts[104])) = d
	*(*int64)(unsafe.Add(a, _consts[105])) = d
	*(*int64)(unsafe.Add(a, _consts[106])) = d
	*(*int64)(unsafe.Add(a, _consts[107])) = d
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[110])) = V
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = W
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[114])) = X
	Y = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[116])) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[118])) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[120])) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[124])) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[126])) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[128])) = ae
	af = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[130])) = af
	ag = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[132])) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[134])) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[136])) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[140])) = ak
	al = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[142])) = al
	*(*int64)(unsafe.Add(a, _consts[143])) = 9218868437227405312
	*(*int64)(unsafe.Add(a, _consts[96])) = 9221120237041090560
	*(*int64)(unsafe.Add(a, _consts[144])) = -4503599627370496
	c = -1
	*(*int64)(unsafe.Add(a, _consts[145])) = c
	*(*int64)(unsafe.Add(a, _consts[146])) = c
	*(*int64)(unsafe.Add(a, _consts[147])) = c
	*(*int64)(unsafe.Add(a, _consts[148])) = c
	*(*int64)(unsafe.Add(a, _consts[149])) = c
	*(*int64)(unsafe.Add(a, _consts[150])) = c
	*(*int64)(unsafe.Add(a, _consts[151])) = c
	*(*int64)(unsafe.Add(a, _consts[152])) = c
	h = v
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[153])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x != 0 {
		goto f
	}
	i = 5
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[145]))))
	if am == 255 {
		goto h
	}
	q = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q <= 62 {
		goto j
	}
	j = 0
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))))
	if an != 255 {
		q = j
		goto i
	}
	C = j + 12718048
l:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(h)
	D = h + 1
	if D != 27 {
		h = D
		goto e
	}
	E = 2876
	*(*int32)(unsafe.Add(a, _consts[154])) = E
	F = 1
	*(*int32)(unsafe.Add(a, _consts[155])) = F
	*(*int32)(unsafe.Add(a, _consts[156])) = F
	*(*int32)(unsafe.Add(a, _consts[157])) = E
	k = 8639090
	l = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn10588(m, k, 61)
	a = m.M
	b = m.StepsLeft
	if k == G {
		goto m
	}
	r = G - k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[158]))))
	if ao != 0 {
		e = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[159]))
	if s == 0 {
		e = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == 0 {
		e = l
		goto a
	}
	t = H
	u = s + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ap = Fn10598(m, k, t, r)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto o
	}
p:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J != 0 {
		t = J
		u = u + 4
		goto n
	}
	e = l
a:
	K = e
q:
	if K != 0 {
		goto r
	}
s:
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(L)
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(L)
	goto c
d:
	m.StepsLeft = b
	return
f:
	y = x
	p = w + 1
	z = 5381
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z*33 + y&255
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 0 {
		y = B
		p = p + 1
		z = A
		goto t
	}
	i = A & 63
	goto g
h:
	C = i + 12718048
	goto l
j:
	j = q + 1
	goto k
m:
	K = 0
	goto q
u:
	e = I + 1
	goto a
o:
	I = t + r
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq == 61 {
		goto u
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, _consts[161])) = 1
	goto s
}
func Fn6031(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var W, e, X, B, Y, Z, C, aa, ab, f, ac, D, a, E, p, F int32
	var q, k, ad, r, ae, af, ag, g, ah, ai, G, s, H, b, i, aj int32
	var ak, al, I, am, l, n, J, t, o, u, v, an, ao, K, ap, L int32
	var N, O, w, P, aq, ar, as, Q, at, j, au, R, S, T, x, av int32
	var U, aw, y, z, A, ax, ay, h, V, az, aA int32
	W = m.G0
	e = W - 48
	m.G0 = e
	X = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(c, uint32(X)+52))
	if B&1 != 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+362)))
	if Y&32 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if Z != 0 {
		goto p
	}
	C = 1
q:
	aa = *(*int32)(unsafe.Add(c, uint32(l0)+512))
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+516))
	m.StepsLeft = d - 1
	f = Fn5239(m, l1, C, aa, ab, e+44)
	c = m.M
	d = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if f != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(c, uint32(e)+44))
	m.StepsLeft = d - 1
	g = Fn6027(m, af, ag)
	c = m.M
	d = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	switch g - 1524 {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	case 19:
		s = 2
		goto h
	default:
	}
	if g == 0 {
		goto t
	}
	if g != 1500 {
		goto g
	}
s:
	ai = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if ai != 0 {
		goto u
	}
	G = 1
v:
	s = G
h:
	switch g - 1 {
	case 0:
		goto w
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		H = 8536861
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 19:
		goto G
	case 20:
		goto H
	case 22:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 31:
		goto L
	case 32:
		goto M
	case 33:
		goto N
	case 35, 36:
		goto O
	case 37:
		goto P
	case 38:
		goto Q
	case 42:
		goto R
	case 43:
		goto S
	case 45:
		goto T
	case 47:
		goto U
	case 48:
		goto V
	case 49:
		goto W
	case 50:
		goto X
	case 51:
		goto Y
	case 53:
		goto Z
	case 54:
		goto aa
	case 55:
		goto ab
	case 56:
		goto ac
	case 58:
		goto ad
	case 59:
		goto ae
	case 60:
		goto af
	case 61:
		goto ag
	case 63:
		goto ah
	case 66:
		goto ai
	case 68:
		goto aj
	case 69:
		goto ak
	case 70:
		goto al
	case 72:
		goto am
	case 73:
		goto an
	case 74:
		goto ao
	case 77:
		goto ap
	case 78:
		goto aq
	case 79:
		goto ar
	case 80:
		goto as
	case 81:
		goto at
	case 82:
		goto au
	case 83:
		goto av
	case 84:
		goto aw
	case 85:
		goto ax
	case 87:
		goto ay
	case 88:
		goto az
	case 91:
		goto aA
	case 94:
		goto aB
	case 95:
		goto aC
	case 109:
		goto aD
	case 113:
		goto aE
	case 114:
		goto i
	case 115:
		goto aF
	case 116:
		goto aG
	case 117:
		goto aH
	default:
	}
	switch g - 1500 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8:
		goto aQ
	case 9:
		goto aR
	case 10:
		goto aS
	case 11:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 14:
		goto aW
	case 15:
		goto i
	case 16:
		goto aX
	case 17:
		goto aY
	case 18:
		goto aZ
	case 19:
		goto a0
	case 20:
		goto a1
	case 21:
		goto a2
	case 22:
		goto a3
	case 23:
		goto a4
	case 24:
		goto a5
	case 25:
		goto a6
	case 26:
		goto a7
	case 27:
		goto a8
	case 28:
		goto a9
	case 29:
		goto ba
	case 30:
		goto bb
	case 31:
		goto bc
	case 32:
		goto bd
	case 33:
		goto be
	case 34:
		goto bf
	case 35:
		goto bg
	case 36:
		goto bh
	case 37:
		goto bi
	case 38:
		goto bj
	case 39:
		goto bk
	case 40:
		goto bl
	case 41:
		goto bm
	case 42:
		goto bn
	case 43:
		goto bo
	case 44:
		goto bp
	case 45:
		goto bq
	case 46:
		goto br
	case 47:
		goto bs
	case 48:
		goto bt
	case 49:
		goto bu
	case 50:
		goto bv
	case 51:
		goto bw
	case 52:
		goto bx
	case 53:
		goto by
	case 54:
		goto bz
	case 55:
		goto bA
	case 56:
		goto bB
	case 57:
		goto bC
	default:
	}
x:
	H = 8561202
A:
	b = H
a:
	i = 0
	*(*int32)(unsafe.Add(c, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(c, uint32(e))) = b
	m.StepsLeft = d - 1
	Fn6015(m, l0, 8, g, s, i, i, i, i, 8736387, e)
	c = m.M
	d = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
j:
	ak = *(*int32)(unsafe.Add(c, _consts[95]))
	m.StepsLeft = d - 1
	m.T0[ak].(func(*base.Module, int32))(m, l1)
	c = m.M
	d = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
bD:
	m.G0 = e + 48
	m.StepsLeft = d
	return
d:
	V = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	if V != 0 {
		goto bE
	}
k:
	*(*int32)(unsafe.Add(c, uint32(l0)+24)) = h
	goto bD
f:
	switch B&14 - 2 {
	case 0:
		l = 10466656
		n = 8666661
		goto e
	default:
		h = l1
		goto d
	case 2:
		goto bF
	case 4:
		goto bG
	}
t:
	I = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	am = *(*int32)(unsafe.Add(c, uint32(I)+52))
	*(*int32)(unsafe.Add(c, uint32(I)+52)) = am | 16
	h = l1
	goto d
p:
	C = 5
	goto q
c:
	m.StepsLeft = d
	return
r:
	switch f - 1 {
	case 0:
		goto bH
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		D = 8536861
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 17:
		goto bP
	case 18:
		goto bQ
	case 19:
		goto bR
	case 20:
		goto bS
	case 22:
		goto bT
	case 23:
		goto bU
	case 24:
		goto bV
	case 31:
		goto bW
	case 32:
		goto bX
	case 33:
		goto bY
	case 35, 36:
		goto bZ
	case 37:
		goto b0
	case 38:
		goto b1
	case 42:
		goto b2
	case 43:
		goto b3
	case 45:
		goto b4
	case 47:
		goto b5
	case 48:
		goto b6
	case 49:
		goto b7
	case 50:
		goto b8
	case 51:
		goto b9
	case 53:
		goto ca
	case 54:
		goto cb
	case 55:
		goto cc
	case 56:
		goto cd
	case 58:
		goto ce
	case 59:
		goto cf
	case 60:
		goto cg
	case 61:
		goto ch
	case 63:
		goto ci
	case 66:
		goto cj
	case 68:
		goto ck
	case 69:
		goto cl
	case 70:
		goto cm
	case 72:
		goto cn
	case 73:
		goto co
	case 74:
		goto cp
	case 77:
		goto cq
	case 78:
		goto cr
	case 79:
		goto cs
	case 80:
		goto ct
	case 81:
		goto cu
	case 82:
		goto cv
	case 83:
		goto cw
	case 84:
		goto cx
	case 85:
		goto cy
	case 87:
		goto cz
	case 88:
		goto cA
	case 91:
		goto cB
	case 94:
		goto cC
	case 95:
		goto cD
	case 109:
		goto cE
	case 113:
		goto cF
	case 114:
		goto l
	case 115:
		goto cG
	case 116:
		goto cH
	case 117:
		goto cI
	default:
	}
	switch f - 1500 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	case 3:
		goto cM
	case 4:
		goto cN
	case 5:
		goto cO
	case 6:
		goto cP
	case 7:
		goto cQ
	case 8:
		goto cR
	case 9:
		goto cS
	case 10:
		goto cT
	case 11:
		goto cU
	case 12:
		goto cV
	case 13:
		goto cW
	case 14:
		goto cX
	case 15:
		goto l
	case 16:
		goto cY
	case 17:
		goto cZ
	case 18:
		goto c0
	case 19:
		goto c1
	case 20:
		goto c2
	case 21:
		goto c3
	case 22:
		goto c4
	case 23:
		goto c5
	case 24:
		goto c6
	case 25:
		goto c7
	case 26:
		goto c8
	case 27:
		goto c9
	case 28:
		goto da
	case 29:
		goto db
	case 30:
		goto dc
	case 31:
		goto dd
	case 32:
		goto de
	case 33:
		goto df
	case 34:
		goto dg
	case 35:
		goto dh
	case 36:
		goto di
	case 37:
		goto dj
	case 38:
		goto dk
	case 39:
		goto dl
	case 40:
		goto dm
	case 41:
		goto dn
	case 42:
		goto do
	case 43:
		goto dp
	case 44:
		goto dq
	case 45:
		goto dr
	case 46:
		goto ds
	case 47:
		goto dt
	case 48:
		goto du
	case 49:
		goto dv
	case 50:
		goto dw
	case 51:
		goto dx
	case 52:
		goto dy
	case 53:
		goto dz
	case 54:
		goto dA
	case 55:
		goto dB
	case 56:
		goto dC
	case 57:
		goto dD
	default:
	}
bI:
	D = 8561202
bL:
	a = D
b:
	E = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if E != 0 {
		goto dE
	}
	p = 1
dF:
	if f == 32 {
		goto dG
	}
	F = 3
dH:
	if E != 0 {
		goto dI
	}
	q = 3
dJ:
	if l1 == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(c, uint32(e)+36)) = l1
	*(*int32)(unsafe.Add(c, uint32(e)+32)) = a
	r = 0
	m.StepsLeft = d - 1
	Fn6015(m, l0, p, f, q, l1, r, r, r, 8735623, e+32)
	c = m.M
	d = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto j
dD:
	a = 8509094
	goto b
dC:
	a = 8395357
	goto b
dB:
	a = 8541695
	goto b
dA:
	a = 8541710
	goto b
dz:
	a = 8513568
	goto b
dy:
	a = 8587074
	goto b
dx:
	a = 8582616
	goto b
dw:
	a = 8423195
	goto b
dv:
	a = 8466188
	goto b
du:
	a = 8510071
	goto b
dt:
	a = 8404284
	goto b
ds:
	a = 8466202
	goto b
dr:
	a = 8466161
	goto b
dq:
	a = 8465729
	goto b
dp:
	a = 8390632
	goto b
do:
	a = 8514525
	goto b
dn:
	a = 8404418
	goto b
dm:
	a = 8435876
	goto b
dl:
	a = 8514844
	goto b
dk:
	a = 8506699
	goto b
dj:
	a = 8560064
	goto b
di:
	a = 8549817
	goto b
dh:
	a = 8578995
	goto b
dg:
	a = 8435398
	goto b
df:
	a = 8491011
	goto b
de:
	a = 8580056
	goto b
dd:
	a = 8389756
	goto b
dc:
	a = 8392452
	goto b
db:
	a = 8581155
	goto b
da:
	a = 8568055
	goto b
c9:
	a = 8569219
	goto b
c8:
	a = 8558029
	goto b
c7:
	a = 8465648
	goto b
c6:
	a = 8392282
	goto b
c5:
	a = 8568079
	goto b
c4:
	a = 8506626
	goto b
c3:
	a = 8523187
	goto b
c2:
	a = 8518534
	goto b
c1:
	a = 8444569
	goto b
c0:
	a = 8450232
	goto b
cZ:
	a = 8392578
	goto b
cY:
	a = 8465629
	goto b
cX:
	a = 8510521
	goto b
cW:
	a = 8435376
	goto b
cV:
	a = 8560187
	goto b
cU:
	a = 8435474
	goto b
cT:
	a = 8431040
	goto b
cS:
	a = 8465987
	goto b
cR:
	a = 8596379
	goto b
cQ:
	a = 8448591
	goto b
cP:
	a = 8593569
	goto b
cO:
	a = 8391779
	goto b
cN:
	a = 8561251
	goto b
cM:
	a = 8462345
	goto b
cL:
	a = 8557857
	goto b
cK:
	a = 8594437
	goto b
cJ:
	a = 8466413
	goto b
bO:
	a = 8470357
	goto b
bW:
	a = 8529055
	goto b
cH:
	a = 8390663
	goto b
cG:
	a = 8451822
	goto b
l:
	a = 8415225
	goto b
cF:
	a = 8596455
	goto b
ct:
	a = 8528733
	goto b
cE:
	a = 8523205
	goto b
cD:
	a = 8494748
	goto b
cy:
	a = 8514176
	goto b
cx:
	a = 8596998
	goto b
bK:
	a = 8415494
	goto b
bJ:
	a = 8389776
	goto b
cq:
	a = 8704950
	goto b
cr:
	a = 8553600
	goto b
bX:
	a = 8718239
	goto b
bY:
	a = 8707803
	goto b
cp:
	a = 8707440
	goto b
co:
	a = 8572085
	goto b
cg:
	a = 8582693
	goto b
bT:
	a = 8707457
	goto b
cu:
	a = 8550141
	goto b
cd:
	a = 8582332
	goto b
cc:
	a = 8589205
	goto b
ce:
	a = 8588367
	goto b
cC:
	a = 8581964
	goto b
cf:
	a = 8422340
	goto b
cI:
	a = 8422480
	goto b
cv:
	a = 8582257
	goto b
cn:
	a = 8707427
	goto b
bS:
	a = 8422419
	goto b
cb:
	a = 8582411
	goto b
ca:
	a = 8582449
	goto b
ck:
	a = 8582294
	goto b
b9:
	a = 8582371
	goto b
b8:
	a = 8491178
	goto b
cj:
	a = 8491138
	goto b
b7:
	a = 8491096
	goto b
cB:
	a = 8577371
	goto b
cw:
	a = 8589123
	goto b
b6:
	a = 8491580
	goto b
b5:
	a = 8544582
	goto b
ci:
	a = 8553812
	goto b
b4:
	a = 8553188
	goto b
cs:
	a = 8690984
	goto b
cm:
	a = 8524269
	goto b
cl:
	a = 8524420
	goto b
ch:
	a = 8412874
	goto b
b3:
	a = 8582514
	goto b
b2:
	a = 8582484
	goto b
b0:
	a = 8447071
	goto b
b1:
	a = 8582590
	goto b
cz:
	a = 8422377
	goto b
bZ:
	a = 8582561
	goto b
cA:
	a = 8478844
	goto b
bV:
	a = 8707482
	goto b
bU:
	a = 8553465
	goto b
bR:
	a = 8522376
	goto b
bQ:
	a = 8522346
	goto b
bP:
	a = 8415439
	goto b
bH:
	a = 8466106
	goto b
bN:
	a = 8537388
	goto b
bM:
	a = 8536896
	goto b
dE:
	p = 5
	goto dF
dG:
	F = 2
	goto dH
dI:
	q = F
	goto dJ
dK:
	*(*int32)(unsafe.Add(c, uint32(e)+16)) = a
	k = 0
	m.StepsLeft = d - 1
	Fn6015(m, l0, p, f, q, k, k, k, k, 8736387, e+16)
	c = m.M
	d = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto j
g:
	s = 3
	goto h
u:
	G = 2
	goto v
bC:
	b = 8509094
	goto a
bB:
	b = 8395357
	goto a
bA:
	b = 8541695
	goto a
bz:
	b = 8541710
	goto a
by:
	b = 8513568
	goto a
bx:
	b = 8587074
	goto a
bw:
	b = 8582616
	goto a
bv:
	b = 8423195
	goto a
bu:
	b = 8466188
	goto a
bt:
	b = 8510071
	goto a
bs:
	b = 8404284
	goto a
br:
	b = 8466202
	goto a
bq:
	b = 8466161
	goto a
bp:
	b = 8465729
	goto a
bo:
	b = 8390632
	goto a
bn:
	b = 8514525
	goto a
bm:
	b = 8404418
	goto a
bl:
	b = 8435876
	goto a
bk:
	b = 8514844
	goto a
bj:
	b = 8506699
	goto a
bi:
	b = 8560064
	goto a
bh:
	b = 8549817
	goto a
bg:
	b = 8578995
	goto a
bf:
	b = 8435398
	goto a
be:
	b = 8491011
	goto a
bd:
	b = 8580056
	goto a
bc:
	b = 8389756
	goto a
bb:
	b = 8392452
	goto a
ba:
	b = 8581155
	goto a
a9:
	b = 8568055
	goto a
a8:
	b = 8569219
	goto a
a7:
	b = 8558029
	goto a
a6:
	b = 8465648
	goto a
a5:
	b = 8392282
	goto a
a4:
	b = 8568079
	goto a
a3:
	b = 8506626
	goto a
a2:
	b = 8523187
	goto a
a1:
	b = 8518534
	goto a
a0:
	b = 8444569
	goto a
aZ:
	b = 8450232
	goto a
aY:
	b = 8392578
	goto a
aX:
	b = 8465629
	goto a
aW:
	b = 8510521
	goto a
aV:
	b = 8435376
	goto a
aU:
	b = 8560187
	goto a
aT:
	b = 8435474
	goto a
aS:
	b = 8431040
	goto a
aR:
	b = 8465987
	goto a
aQ:
	b = 8596379
	goto a
aP:
	b = 8448591
	goto a
aO:
	b = 8593569
	goto a
aN:
	b = 8391779
	goto a
aM:
	b = 8561251
	goto a
aL:
	b = 8462345
	goto a
aK:
	b = 8557857
	goto a
aJ:
	b = 8594437
	goto a
aI:
	b = 8466413
	goto a
D:
	b = 8470357
	goto a
L:
	b = 8529055
	goto a
aG:
	b = 8390663
	goto a
aF:
	b = 8451822
	goto a
i:
	b = 8415225
	goto a
aE:
	b = 8596455
	goto a
as:
	b = 8528733
	goto a
aD:
	b = 8523205
	goto a
aC:
	b = 8494748
	goto a
ax:
	b = 8514176
	goto a
aw:
	b = 8596998
	goto a
z:
	b = 8415494
	goto a
y:
	b = 8389776
	goto a
ap:
	b = 8704950
	goto a
aq:
	b = 8553600
	goto a
M:
	b = 8718239
	goto a
N:
	b = 8707803
	goto a
ao:
	b = 8707440
	goto a
an:
	b = 8572085
	goto a
af:
	b = 8582693
	goto a
I:
	b = 8707457
	goto a
at:
	b = 8550141
	goto a
ac:
	b = 8582332
	goto a
ab:
	b = 8589205
	goto a
ad:
	b = 8588367
	goto a
aB:
	b = 8581964
	goto a
ae:
	b = 8422340
	goto a
aH:
	b = 8422480
	goto a
au:
	b = 8582257
	goto a
am:
	b = 8707427
	goto a
H:
	b = 8422419
	goto a
aa:
	b = 8582411
	goto a
Z:
	b = 8582449
	goto a
aj:
	b = 8582294
	goto a
Y:
	b = 8582371
	goto a
X:
	b = 8491178
	goto a
ai:
	b = 8491138
	goto a
W:
	b = 8491096
	goto a
aA:
	b = 8577371
	goto a
av:
	b = 8589123
	goto a
V:
	b = 8491580
	goto a
U:
	b = 8544582
	goto a
ah:
	b = 8553812
	goto a
T:
	b = 8553188
	goto a
ar:
	b = 8690984
	goto a
al:
	b = 8524269
	goto a
ak:
	b = 8524420
	goto a
ag:
	b = 8412874
	goto a
S:
	b = 8582514
	goto a
R:
	b = 8582484
	goto a
P:
	b = 8447071
	goto a
Q:
	b = 8582590
	goto a
ay:
	b = 8422377
	goto a
O:
	b = 8582561
	goto a
az:
	b = 8478844
	goto a
K:
	b = 8707482
	goto a
J:
	b = 8553465
	goto a
G:
	b = 8522376
	goto a
F:
	b = 8522346
	goto a
E:
	b = 8415439
	goto a
w:
	b = 8466106
	goto a
C:
	b = 8537388
	goto a
B:
	b = 8536896
	goto a
e:
	J = *(*int32)(unsafe.Add(c, uint32(l)))
	if J != 0 {
		goto dL
	}
dM:
	m.StepsLeft = d - 1
	Fn6052(m, l0, 113, 8757874, l1, n)
	c = m.M
	d = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(c, _consts[95]))
	m.StepsLeft = d - 1
	m.T0[ar].(func(*base.Module, int32))(m, l1)
	c = m.M
	d = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	m.StepsLeft = d - 1
	Q = Fn5022(m, n)
	c = m.M
	d = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if Q != 0 {
		h = Q
		goto d
	}
	if l0 == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+172)) = -1
	R = 2
	*(*int32)(unsafe.Add(c, uint32(l0)+84)) = R
	*(*int32)(unsafe.Add(c, uint32(l0)+212)) = R
	S = 0
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(c, uint32(l0)+496))
	if T != 0 {
		goto dO
	}
	x = *(*int32)(unsafe.Add(c, uint32(l0)))
	av = *(*int32)(unsafe.Add(c, uint32(x)+108))
	if av != -554844497 {
		goto m
	}
	U = *(*int32)(unsafe.Add(c, uint32(x)+124))
	if U == 0 {
		goto m
	}
	y = 0
	z = U
	A = 4
n:
	ax = *(*int32)(unsafe.Add(c, uint32(l0+A)))
	m.StepsLeft = d - 1
	Fn5484(m, z, y, ax, 1, l0+384)
	c = m.M
	d = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	h = S
	goto d
bG:
	l = 10466688
	n = 8644845
	goto e
bF:
	l = 10466672
	n = 8643791
	goto e
dL:
	t = l + 4
	o = J
dP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if l1 != o {
		goto dQ
	}
dR:
	O = 0
dS:
	w = O
o:
	if w == 0 {
		h = l1
		goto d
	}
	P = *(*int32)(unsafe.Add(c, uint32(t)))
	if P != 0 {
		t = t + 4
		o = P
		goto dP
	}
	goto dM
dQ:
	if l1 == 0 {
		goto dT
	}
	if o == 0 {
		goto dU
	}
	u = l1
	v = o
dV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	an = int32(*(*uint8)(unsafe.Add(c, uint32(u))))
	ao = int32(*(*uint8)(unsafe.Add(c, uint32(an)+uint32(_consts[94]))))
	K = int32(*(*uint8)(unsafe.Add(c, uint32(v))))
	ap = int32(*(*uint8)(unsafe.Add(c, uint32(K)+uint32(_consts[94]))))
	L = ao - ap
	if L != 0 {
		O = L
		goto dS
	}
	N = 1
	if K != 0 {
		u = u + N
		v = v + N
		goto dV
	}
	goto dR
dT:
	w = -1
	goto o
dU:
	w = 1
	goto o
dN:
	j = 0
	m.StepsLeft = d - 1
	Fn5484(m, j, j, j, 1, j)
	c = m.M
	d = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	h = j
	goto d
dO:
	y = 0
	z = T
	A = 500
	goto n
m:
	aw = *(*int32)(unsafe.Add(c, uint32(x)+88))
	y = aw
	z = 0
	A = 4
	goto n
bE:
	az = *(*int32)(unsafe.Add(c, _consts[95]))
	m.StepsLeft = d - 1
	m.T0[az].(func(*base.Module, int32))(m, V)
	c = m.M
	d = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	goto k
	goto k
}
func Fn6053(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var C, D, E, Q, R, S, T, s, F, t, g, n, u, h, o, v int32
	var G, w, H, c, d, I, J, U, x, K, i, p, L, j, y, V int32
	var z, N, q, A, e, W, X, Y, r, k, B, O, P, l, f int32
	C = 0
	if l0 == C {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch D - 73 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto i
	default:
	}
	E = D - 105
	if E == 0 {
		goto j
	}
	if E == 15 {
		goto k
	}
c:
	t = C
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = t + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0+t))))
	if uint32((n&223-65)&255) < 26 {
		t = g
		goto l
	}
	u = g - 1
	if 4 <= u {
		goto m
	}
	if u < 2 {
		goto a
	}
	h = 1
	if n == 0 {
		f = h
		goto b
	}
	if n != 45 {
		goto a
	}
	o = l0 + g
	v = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if uint32((v-48)&255) < 10 {
		goto n
	}
	if uint32((v&223-65)&255) <= 25 {
		goto o
	}
	c = o
	d = v
p:
	I = c - l0
	J = I - g
	switch J - 2 {
	case 0:
		r = c
		k = d
		goto e
	default:
	case 2:
		j = c
		y = d
		goto q
	}
	if uint32(J-5) < 4 {
		l = d
		goto f
	}
	if I-3 != g {
		goto a
	}
	if d == 0 {
		f = h
		goto b
	}
	if d != 45 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if uint32((U-48)&255) < 10 {
		goto r
	}
	x = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	i = x + K
	p = int32(*(*uint8)(unsafe.Add(b, uint32(x+c+K))))
	if uint32((p&223-65)&255) < 26 {
		x = i
		goto s
	}
	L = i + c
	if i == 3 {
		r = L
		k = p
		goto e
	}
	if uint32(i-6) < 4 {
		l = p
		goto f
	}
	if i != 5 {
		goto a
	}
	j = L
	y = p
q:
	if y == 0 {
		f = h
		goto b
	}
	if y != 45 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if uint32((V-48)&255) < 10 {
		goto t
	}
	z = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	q = z + N
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z+j+N))))
	if uint32((A&223-65)&255) < 26 {
		z = q
		goto u
	}
	if uint32(q-6) < 4 {
		l = A
		goto f
	}
	if q != 3 {
		goto a
	}
	r = q + j
	k = A
e:
	if k == 0 {
		f = h
		goto b
	}
	if k != 45 {
		goto a
	}
	B = h
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = B + 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(r+B))))
	if uint32((P&223-65)&255) < 26 {
		B = O
		goto v
	}
	if uint32(O-11) < 4294967292 {
		f = 0
		goto b
	}
	l = P
f:
	m.StepsLeft = a
	return base.B2i32(l == 0) | base.B2i32(l == 45)
b:
	m.StepsLeft = a
	return f
a:
	f = 0
	goto b
d:
	s = l0 + 2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if uint32((F&223-65)&255) < 26 {
		s = s + 1
		goto w
	}
	m.StepsLeft = a
	return base.B2i32(F == 0)
j:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if T != 45 {
		goto c
	}
	goto d
i:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if S == 45 {
		goto d
	}
	goto c
k:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if R != 45 {
		goto c
	}
	goto d
h:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if Q != 45 {
		goto c
	}
	goto d
m:
	m.StepsLeft = a
	return base.B2i32(n == 0) & base.B2i32(uint32(u) < 9)
g:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if 9 < uint32((W-48)&255) {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if 9 < uint32((X-48)&255) {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+3)))
	r = e + 3
	k = Y
	goto e
n:
	e = o
	goto g
o:
	G = o
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = G + 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if uint32((H&223-65)&255) < 26 {
		G = w
		goto x
	}
	c = w
	d = H
	goto p
r:
	e = c + 1
	goto g
t:
	e = j + 1
	goto g
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var n, b, g, d, t, f, u, h, e, o, i, w, x, j, y, v int32
	var z, A, p, B, C, D, E, q, F, r, s, k, l int32
	n = l1
	b = l0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n == 0 {
		goto g
	}
	g = n - 1
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= d {
		k = g
		l = b
		goto a
	}
	if uint32(d) <= 4294967231 {
		goto h
	}
	if 4294967294 <= uint32(d) {
		goto i
	}
	t = d & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(t&63)+uint32(_consts[162]))))
	if uint32(g) < uint32(f) {
		goto j
	}
k:
	h = b + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if e&192 != 128 {
		goto l
	}
	o = g - f
	switch f - 1 {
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
	if uint32(f) < 4 {
		goto c
	}
	r = h
	s = -14
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r - (l0 + f)
	m.StepsLeft = c
	return s
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -10
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -9
b:
	goto r
g:
	m.StepsLeft = c
	return 0
a:
	n = k
	b = l + 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -22
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -23
c:
	k = o
	l = h
	goto a
s:
	k = o
	l = i
	goto a
t:
	k = o
	l = j
	goto a
u:
	m.StepsLeft = c
	return -3 - u&255
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	u = f + (g ^ -1)
	if uint32(u&255) < 5 {
		goto u
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + (l0 ^ -1)
	m.StepsLeft = c
	return -8
q:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= C {
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -64 <= D {
		goto e
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -64 <= E {
		goto v
	}
	q = b + 5
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	if -64 <= F {
		goto w
	}
	if e&60|base.B2i32(d != -4) != 0 {
		r = q
		s = -14
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q - l0 - 5
	m.StepsLeft = c
	return -21
p:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= z {
		goto b
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -64 <= A {
		goto e
	}
	p = b + 4
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -64 <= B {
		goto x
	}
	if e&56|base.B2i32(d != -8) != 0 {
		r = p
		s = -13
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p - l0 - 4
	m.StepsLeft = c
	return -20
o:
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= x {
		goto b
	}
	j = b + 3
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -64 <= y {
		goto y
	}
	if e&48|base.B2i32(d != -16) == 0 {
		goto z
	}
	v = -12
	if (base.B2i32(d != v)|base.B2i32(uint32(e) < 144))&base.B2i32(uint32(d) <= uint32(v)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0 - 3
	m.StepsLeft = c
	return -15
n:
	i = b + 2
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= w {
		goto A
	}
	if e&32|base.B2i32(d != -32) == 0 {
		goto B
	}
	if base.B2i32(d != -19)|base.B2i32(uint32(e) < 160) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i - l0 - 2
	m.StepsLeft = c
	return -16
m:
	if t&62 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + (l0 ^ -1)
	m.StepsLeft = c
	return -17
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i - l0 - 2
	m.StepsLeft = c
	return -9
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i - l0 - 2
	m.StepsLeft = c
	return -18
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0 - 3
	m.StepsLeft = c
	return -10
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0 - 3
	m.StepsLeft = c
	return -19
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p - l0 - 4
	m.StepsLeft = c
	return -11
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -11
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q - l0 - 5
	m.StepsLeft = c
	return -12
}
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ae, aR, c, h, aS, i, f, aT, aU, af, j, k, d, u, g, e int32
	var ag, ah, v, ai, aj, ak, al, w, am, an, aV, x, y, z, A, ao int32
	var ap, aq, B, C, D, E, ar, as, at, au, F, G, H, I, av, aw int32
	var ax, J, K, L, N, ay, az, aA, aB, O, P, Q, R, aC, aD, aE int32
	var S, T, U, V, aF, aG, aH, l, aI, aJ, W, aK, aW, aX, o, aL int32
	var aY, p, X, aZ, q, r, Y, Z, a0, aa, ab, ac, ad, aM, aN, n int32
	var a1, aO, aP, a2, aQ, a3, s, t int32
	_ = a1
	ae = 0
	aR = m.G0
	c = aR + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(aS) <= uint32(h) {
		s = h
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = h + 1
	if i == 123 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+i))))
	if aX&2 != 0 {
		goto k
	}
	o = f
c:
	s = o
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 146
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
g:
	t = 0
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return t
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[163]))
	q = aZ
	r = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(r) {
		goto m
	}
	Y = int32(uint32(q+r) >> 1)
	Z = Y * 6
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[164]))))
	aa = c
	ab = a0 + 10469440
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac|ad == 0 {
		goto o
	}
	aM = 1
	if ac == ad {
		aa = aa + aM
		ab = ab + aM
		goto n
	}
	if uint32(ad) < uint32(ac) {
		goto p
	}
	aN = -1
q:
	n = aN
r:
	if n != 0 {
		goto s
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[165]))))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(a2)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[166]))))
	if (X^-1)&base.B2i32(p != 255) == 0 {
		goto t
	}
	switch aQ - 4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
k:
	if uint32(i-65) < 26 {
		goto w
	}
	aL = i
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aL)
	p = 255
	X = 1
	goto e
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(aT) <= uint32(f) {
		o = f
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU == 94 {
		goto y
	}
	af = f
z:
	j = af
	k = ae
	d = ae
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 49 {
		o = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(u) <= uint32(j) {
		o = j
		goto c
	}
	g = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch e {
	case 0:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto D
	case 9, 10, 11, 12, 13:
		goto h
	default:
	}
	if base.B2i32(e == 32)|base.B2i32(e == 45)|base.B2i32(e == 95) != 0 {
		goto h
	}
	if e == 125 {
		goto E
	}
D:
	ag = c + k
	if uint32(e-65) < 26 {
		goto F
	}
	ah = e
G:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if d != 0 {
		goto H
	}
	v = ag
I:
	if e == 61 {
		goto J
	}
	ai = d
K:
	if e == 58 {
		goto L
	}
	aj = ai
M:
	ak = 1
	j = g + ak
	k = k + ak
	d = aj
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	af = h + 2
	goto z
C:
	s = g + 1
	goto b
h:
	aK = g + 1
	if aK != u {
		g = aK
		goto B
	}
	s = u
	goto b
E:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + al
	w = c + k
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	an = 255
	if d == am {
		p = an
		X = al
		goto e
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	x = c
	y = 8436088
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z|A == 0 {
		goto O
	}
	ao = 1
	if z == A {
		x = x + ao
		y = y + ao
		goto N
	}
	if uint32(A) < uint32(z) {
		goto P
	}
	ap = -1
Q:
	aq = ap
R:
	if aq == 0 {
		goto i
	}
	B = c
	C = 8606658
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D|E == 0 {
		goto T
	}
	ar = 1
	if D == E {
		B = B + ar
		C = C + ar
		goto S
	}
	if uint32(E) < uint32(D) {
		goto U
	}
	as = -1
V:
	at = as
W:
	if at == 0 {
		goto i
	}
	au = 4
	F = c
	G = 8410533
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H|I == 0 {
		goto Y
	}
	av = 1
	if H == I {
		F = F + av
		G = G + av
		goto X
	}
	if uint32(I) < uint32(H) {
		goto Z
	}
	aw = -1
aa:
	ax = aw
ab:
	if ax == 0 {
		l = au
		goto a
	}
	J = c
	K = 8604753
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L|N == 0 {
		goto ad
	}
	ay = 1
	if L == N {
		J = J + ay
		K = K + ay
		goto ac
	}
	if uint32(N) < uint32(L) {
		goto ae
	}
	az = -1
af:
	aA = az
ag:
	if aA == 0 {
		l = au
		goto a
	}
	aB = 5
	O = c
	P = 8442777
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q|R == 0 {
		goto ai
	}
	aC = 1
	if Q == R {
		O = O + aC
		P = P + aC
		goto ah
	}
	if uint32(R) < uint32(Q) {
		goto aj
	}
	aD = -1
ak:
	aE = aD
al:
	if aE == 0 {
		l = aB
		goto a
	}
	S = c
	T = 8399306
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U|V == 0 {
		goto an
	}
	aF = 1
	if U == V {
		S = S + aF
		T = T + aF
		goto am
	}
	if uint32(V) < uint32(U) {
		goto ao
	}
	aG = -1
ap:
	aH = aG
aq:
	if aH == 0 {
		l = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
F:
	ah = e | 32
	goto G
H:
	v = d
	goto I
J:
	ai = v
	goto K
L:
	aj = v
	goto M
f:
	p = W
	X = 0
	goto e
i:
	aJ = w - d
	if aJ != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1768188258
	W = an
	goto f
O:
	aq = 0
	goto R
P:
	ap = 1
	goto Q
T:
	at = 0
	goto W
U:
	as = 1
	goto V
a:
	aI = w - d
	if aI == 0 {
		W = l
		goto f
	}
	base.MemoryCopy(m, c, d+1, aI)
	W = l
	goto f
Y:
	ax = 0
	goto ab
Z:
	aw = 1
	goto aa
ad:
	aA = 0
	goto ag
ae:
	az = 1
	goto af
ai:
	aE = 0
	goto al
aj:
	aD = 1
	goto ak
an:
	aH = 0
	goto aq
ao:
	aG = 1
	goto ap
ar:
	base.MemoryCopy(m, c|4, d+1, aJ)
	goto as
w:
	aL = i | 32
	goto x
o:
	n = 0
	goto r
p:
	aN = 1
	goto q
s:
	a1 = base.B2i32(0 < n)
	if 0 < n {
		goto at
	}
	aO = r
au:
	if 0 < n {
		goto av
	}
	aP = Y
aw:
	q = aP
	r = aO
	goto l
at:
	aO = Y + 1
	goto au
av:
	aP = q
	goto aw
t:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aQ)
	t = 1
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(p)
	t = 1
	goto d
u:
	a3 = 4
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(a3)
	t = 1
	goto d
}
func Fn6380(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, L, N, O, P, t, Q, R, j, u, S, v, w, n, g int32
	var T, x, U, k, o, V, p, q, e, y, z, A, l, W, X, h int32
	var Y, Z, i, aa, ab, B, C, ac, ad, r, d, ae, s, af, D, E int32
	var F, ag, ah, G, H, ai, aj, ak, I, al, am, J, an, K, ao, ap int32
	_ = aj
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f+-32))) = f + -16
	N = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -12
	m.StepsLeft = b - 1
	O = Fn709(m, L, 8508344, f+-48)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 6 <= uint32(t) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if u|base.B2i32(t == 4) == 0 {
		goto f
	}
	v = 64
	w = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(u), float64(1.015))) + 23
	if uint32(w) <= uint32(v) {
		goto g
	}
	n = w
h:
	m.StepsLeft = b - 1
	g = Fn4990(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k = j - 76
	*(*int32)(unsafe.Add(a, uint32(k))) = g + 16
	o = j - 88
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j-84))) = V
	p = j - 72
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	e = g
	y = q
	z = base.B2i32(q == x)
	A = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto j
	}
	d = e
k:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	s = Fn6320(m, o, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch s {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	J = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	if uint32(s-3) < 4294967287 {
		goto n
	}
	K = 2 - s
o:
	ao = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8689546, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8638394, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	goto b
g:
	n = v
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H - d - 16
	m.StepsLeft = b - 1
	aj = Fn6318(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak&64 != 0 {
		goto p
	}
	I = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F - d - 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah&64 != 0 {
		goto s
	}
	G = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto b
j:
	l = y - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, e, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z & -513
	r = h
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = 64
	*(*int32)(unsafe.Add(a, uint32(k))) = r + A + 16
	d = r
	goto k
d:
	m.StepsLeft = b - 1
	i = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = ab + 1
	if B != 0 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 == 0 {
		goto x
	}
y:
	r = i
	goto u
v:
	C = 16
	base.MemoryCopy(m, i+C, e+C, B)
	goto w
x:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad - 1
	goto y
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == 0 {
		e = d
		y = D
		z = 1
		A = D - E
		goto i
	}
	goto r
s:
	G = 6
	goto t
p:
	I = 6
	goto q
n:
	K = 9
	goto o
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, k, u, S, T, U, h, V, c, W, X, v, i, w, Y int32
	var Z, aa, x, ab, ac, o, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var y, p, f, z, q, A, an, ao, r, ap, d, aq, ar, B, j, C int32
	var as, at, au, av, aw, D, ax, ay, az, aA, E, F, aB, aC, aD, aE int32
	var l, aF, G, aG, aH, aI, n, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, H, aT, aU, aV, e, aW, I, aX, aY, aZ, J, K, L, a0, a1 int32
	var a2, s, t, a3, N, O, a4, a5, a6, P, Q, a7, a8, a9 int32
	g = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 3593
	k = *(*int32)(unsafe.Add(a, uint32(g)+56))
	switch k - 10 {
	case 0:
		goto j
	case 1:
		goto b
	case 2:
		goto k
	default:
	}
	switch k - 1 {
	case 0:
		goto l
	case 1, 2:
		goto b
	case 3:
		goto m
	default:
	}
	switch k - 18 {
	case 0:
		goto n
	case 1, 2:
		goto b
	case 3:
		goto o
	default:
	}
	if k != 28 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 1 < uint32(aX) {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = J - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(J-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a1
	m.StepsLeft = b
	return 1
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = a8
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b
	return Q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+51)) = uint8(P)
	Q = P
	goto e
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = a2 + 16
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 12
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s-8))))
	if a3 != 1 {
		s = t
		goto p
	}
	N = t - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = a5
	goto f
c:
	switch e {
	case 0:
		Q = 1
		goto e
	default:
		goto b
	case 2:
		goto q
	}
m:
	m.StepsLeft = b - 1
	aU = Fn7031(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = aU
	goto c
j:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if H != 0 {
		g = H
		goto i
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+56))
	switch G - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if G != 18 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+56))
	switch aK - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto f
	}
o:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn7025(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto c
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(z)+24))
	A = q & -512
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if an == 0 {
		r = A | (q&511 + 1)
		goto g
	}
	if uint32(q) < 512 {
		r = 1
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ao != 1 {
		goto v
	}
	r = A | 1
g:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = r
v:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	d = Fn7037(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if j != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d
y:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = d
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	D = Fn6994(m, g, d+8, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if D != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn7034(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = az
A:
	F = E
B:
	e = F
	goto c
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch u - 42 {
	case 0:
		goto C
	case 1, 2, 3:
		goto b
	case 4:
		goto D
	default:
	}
	if u != 124 {
		goto b
	}
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	c = Fn7037(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if i != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c
G:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	x = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	o = Fn2358(m, ac, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if o != 0 {
		goto H
	}
	y = 2
I:
	p = y
h:
	e = p
	goto c
D:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn7024(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		e = T
		goto c
	}
a:
	m.StepsLeft = b
	return 0
E:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	p = 1
	goto h
F:
	w = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if w != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	Y = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = c
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = c
	goto K
H:
	ae = 42
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+1)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 42 {
		goto L
	}
	m.StepsLeft = b - 1
	al = Fn7035(m, l0, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = al
	goto I
L:
	m.StepsLeft = b - 1
	aj = Fn7034(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = aj
	goto h
w:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	F = 1
	goto B
x:
	C = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if C != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	as = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = d
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = d
	goto N
z:
	E = D
	goto A
s:
	m.StepsLeft = b - 1
	aQ = Fn7030(m, l0, l, 3593)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = aQ
	goto c
r:
	m.StepsLeft = b - 1
	aG = Fn7026(m, l0, l)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	goto c
u:
	m.StepsLeft = b - 1
	aO = Fn7029(m, l0, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto c
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 3594
	m.StepsLeft = b - 1
	aM = Fn7028(m, l0, n)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto c
q:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
}
func Fn7283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, g, G, ai, H, aj, I, k, e, ak, al, l, am, J, K int32
	var q, r, L, N, an, ao, O, n, P, o, Q, ap, s, R, aq, t int32
	var u, v, w, x, ar, y, S, T, as, at, au, U, V, av, aw, ax int32
	var c, d, W, z, X, Y, Z, A, ay, az, aA, aa, aB, aC, aD, aE int32
	var aF, aG, ab, ac, aH, aI, ad, aJ, ae, aK, af, i, aL, aM, aN, aO int32
	var B, aP, aQ, aR, C, f, aS, j, aT, aU, aV, aW, aX, aY, aZ, D int32
	var a0, a1, E, a2, a3, a4, h, F, a5, ag, a6, a7 int32
	_ = aB
	p = 0
	ah = m.G0
	g = ah - 32
	m.G0 = g
	G = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != G {
		goto m
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[169]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 8 {
		goto n
	}
	s = e
o:
	R = 1
	if s == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = R
	u = 3
	v = k
	w = aq + 16
	x = 0
g:
	m.StepsLeft = b - 1
	Fn672(m, u, t, w, x, v)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = g + 32
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = y - 16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if V == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(W))|int32(base.Ui32(int32(10855))>>(uint(W)%32)))&1 == 0 {
		goto s
	}
	z = y - 12
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if X != 0 {
		goto t
	}
u:
	Z = 10786296
v:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	m.StepsLeft = b - 1
	ay = Fn7274(m, d, c, A, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aA != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aa == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aB = Fn5423(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn7270(m, c, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aF != 0 {
		goto x
	}
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ab - 2 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	switch ab - 11 {
	case 0:
		goto B
	default:
	case 3:
		goto C
	}
i:
	m.StepsLeft = b - 1
	E = Fn5432(m, d, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn7635(m, a3, E)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = E
c:
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if F == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ag = a5 + 1
	if ag == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ag
j:
	m.StepsLeft = b - 1
	Fn7586(m, h, l1, S)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
m:
	H = 1
	m.StepsLeft = b - 1
	Fn671(m, H, H)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		I = 0
		t = I
		u = G
		v = p
		w = p
		x = I
		goto g
	}
a:
	m.StepsLeft = b
	return
n:
	if e == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if l == e {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if am&1 != 0 {
		goto D
	}
	O = l
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(n == e)
	if n == e {
		o = P
		goto f
	}
	if n != 0 {
		O = n
		goto E
	}
	o = P
f:
	Q = o
F:
	if Q != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[169]))
	s = ap
	goto o
D:
	J = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if J == 0 {
		goto G
	}
	K = J + 1
	q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = K - 1
	L = 0
	N = base.B2i32(r != L)
	if r == L {
		o = N
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+q)))
	if ao != e {
		K = r
		q = q + 4
		goto H
	}
	o = N
	goto f
G:
	Q = 0
	goto F
p:
	t = R
	u = 9
	v = k
	w = p
	x = 18
	goto g
q:
	as = *(*int32)(unsafe.Add(a, uint32(y)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	av = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aw
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, g+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y != 0 {
		Z = Y
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	m.StepsLeft = b - 1
	Fn5434(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto y
e:
	m.StepsLeft = b - 1
	Fn6548(m, 11, A)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	if aY != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	D = Fn5432(m, d, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+44)) = D
	h = D
	goto c
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto J
	}
K:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn7637(m, aV, f, aR)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = f
	goto c
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ae != 0 {
		goto L
	}
	af = 0
M:
	m.StepsLeft = b - 1
	i = Fn5469(m, d, aJ, af)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if base.B2i32(i == 0)|base.B2i32(c == i) != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aM == 16 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5434(m, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6186(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	B = Fn5432(m, d, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6528(m, B)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = B
	goto c
A:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ac == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aH != 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aI != 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(ad)+24)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	h = c
	goto c
L:
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = aK
	goto M
J:
	if C == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = f
O:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	j = f
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == aT {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = aU
	goto P
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto O
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto K
l:
	goto Q
I:
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8546172, A)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, bt, e, bu, aH, D, ac, E, bv, aI, F, ad, G, bw, ae, H int32
	var af, I, bx, aJ, aK, f, g, x, by, J, ag, bz, aL, aM, aN, aO int32
	var ah, aP, ai, n, o, K, aQ, bA, aR, aS, aT, L, bB, aU, N, aj int32
	var O, bC, aV, P, ak, Q, bD, al, R, am, S, bE, aW, aX, h, i int32
	var y, bF, T, an, bG, aY, aZ, a0, a1, ao, a2, ap, p, q, U, a3 int32
	var bH, a4, a5, z, r, A, a6, a7, bI, aq, s, j, ar, as, V, W int32
	var at, a8, X, bJ, a9, ba, bb, au, bc, bd, bK, av, be, bL, bf, bg int32
	var bh, Y, k, c, t, B, bM, aw, bN, bi, bj, bk, u, ax, ay, C int32
	var Z, az, aA, bl, bm, bn, aB, bo, aC, v, w, aD, aa, bp, bq, ab int32
	var aE, br, aF, aG, bO, bP, bQ, bs, bR, bS, d int32
	l = 0
	bt = m.G0
	e = bt - 16
	m.G0 = e
	if base.B2i32(l0&3 == l)|base.B2i32(l1 == l) == l {
		goto p
	}
	f = l0
	g = l1
	x = base.B2i32(l1 != l)
d:
	if x == 0 {
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(58 == by)|base.B2i32(uint32(g) < 4) == 0 {
		goto q
	}
	aP = f
	ai = g
r:
	if ai == 0 {
		goto h
	}
	n = aP
	o = ai
b:
	K = n
	aQ = o
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if 58 == bA {
		goto t
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		K = K + aR
		aQ = aS
		goto s
	}
h:
	aT = 0
u:
	if aT == 0 {
		d = l
		goto a
	}
	L = 0
	if base.B2i32(l0&3 == L)|base.B2i32(l1 == L) == L {
		goto v
	}
	h = l0
	i = l1
	y = base.B2i32(l1 != L)
e:
	if y == 0 {
		goto i
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(46 == bF)|base.B2i32(uint32(i) < 4) == 0 {
		goto w
	}
	a2 = h
	ap = i
x:
	if ap == 0 {
		goto i
	}
	p = a2
	q = ap
c:
	U = p
	a3 = q
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if 46 == bH {
		goto z
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		U = U + a4
		a3 = a5
		goto y
	}
i:
	z = 0
A:
	if z != 0 {
		goto B
	}
	bf = l1
	bg = l
	bh = 0
C:
	Y = l0 + bf
	k = l0
	c = bh
	t = bg
	B = -1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(k) {
		goto E
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bM != 58 {
		goto F
	}
	aw = k + 1
	if uint32(Y) <= uint32(aw) {
		d = t
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if bN == 58 {
		goto G
	}
	if l0 == k {
		d = t
		goto a
	}
	u = c
	ax = B
	ay = aw
j:
	C = t
	Z = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = Z + ay
	if uint32(Y) <= uint32(az) {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	bl = (aA - 48) & 255
	if uint32(bl) <= 9 {
		goto I
	}
	bm = (aA - 97) & 255
	if uint32(bm) <= 5 {
		goto J
	}
	bn = (aA - 65) & 255
	if 5 < uint32(bn) {
		goto k
	}
	aB = bn + C<<4 + 10
l:
	C = aB
	Z = Z + 1
	goto H
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
p:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bu == 58 {
		goto K
	}
	aH = 1
	D = l1 - aH
	ac = 0
	E = l0 + aH
	if base.B2i32(E&3 == ac)|base.B2i32(D == ac) != 0 {
		f = E
		g = D
		x = base.B2i32(D != ac)
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bv == 58 {
		n = E
		o = D
		goto b
	}
	aI = 2
	F = l1 - aI
	ad = 0
	G = l0 + aI
	if base.B2i32(G&3 == ad)|base.B2i32(F == ad) != 0 {
		f = G
		g = F
		x = base.B2i32(F != ad)
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bw == 58 {
		n = G
		o = F
		goto b
	}
	ae = 3
	H = l1 - ae
	af = 0
	I = l0 + ae
	if base.B2i32(I&ae == af)|base.B2i32(H == af) != 0 {
		f = I
		g = H
		x = base.B2i32(H != af)
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bx == 58 {
		n = I
		o = H
		goto b
	}
	aJ = 4
	aK = l1 - aJ
	f = l0 + aJ
	g = aK
	x = base.B2i32(aK != 0)
	goto d
K:
	n = l0
	o = l1
	goto b
q:
	J = f
	ag = g
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(J)))
	aL = bz ^ 976894522
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		n = J
		o = ag
		goto b
	}
	aN = 4
	aO = J + aN
	ah = ag - aN
	if 3 < uint32(ah) {
		J = aO
		ag = ah
		goto L
	}
	aP = aO
	ai = ah
	goto r
t:
	aT = K
	goto u
v:
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bB == 46 {
		goto M
	}
	aU = 1
	N = l1 - aU
	aj = 0
	O = l0 + aU
	if base.B2i32(O&3 == aj)|base.B2i32(N == aj) != 0 {
		h = O
		i = N
		y = base.B2i32(N != aj)
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bC == 46 {
		p = O
		q = N
		goto c
	}
	aV = 2
	P = l1 - aV
	ak = 0
	Q = l0 + aV
	if base.B2i32(Q&3 == ak)|base.B2i32(P == ak) != 0 {
		h = Q
		i = P
		y = base.B2i32(P != ak)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bD == 46 {
		p = Q
		q = P
		goto c
	}
	al = 3
	R = l1 - al
	am = 0
	S = l0 + al
	if base.B2i32(S&al == am)|base.B2i32(R == am) != 0 {
		h = S
		i = R
		y = base.B2i32(R != am)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bE == 46 {
		p = S
		q = R
		goto c
	}
	aW = 4
	aX = l1 - aW
	h = l0 + aW
	i = aX
	y = base.B2i32(aX != 0)
	goto e
M:
	p = l0
	q = l1
	goto c
w:
	T = h
	an = i
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = *(*int32)(unsafe.Add(b, uint32(T)))
	aY = bG ^ 774778414
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		p = T
		q = an
		goto c
	}
	a0 = 4
	a1 = T + a0
	ao = an - a0
	if 3 < uint32(ao) {
		T = a1
		an = ao
		goto N
	}
	a2 = a1
	ap = ao
	goto x
z:
	z = U
	goto A
B:
	r = z
	A = z - l0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(r) <= uint32(l0) {
		goto P
	}
	a6 = 1
	a7 = r - a6
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if bI != 58 {
		r = a7
		A = A - a6
		goto O
	}
P:
	aq = 0
	s = r + (l1 - A)
	j = r
	ar = aq
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(j) {
		goto m
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if uint32((as-58)&255) < 246 {
		goto m
	}
	V = 0
	W = (as - 48) & 255
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = j + V
	if V == s-1-j {
		goto S
	}
	a8 = 1
	X = V + a8
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(at+a8))))
	a9 = (bJ - 48) & 255
	if uint32(a9) <= 9 {
		goto T
	}
	bb = X
	au = j + X
U:
	if W|base.B2i32(1 < uint32(bb)) != 0 {
		goto V
	}
	bc = 0
W:
	if bc != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(e+ar<<2))) = W
	bd = ar + 1
	if bd == 4 {
		goto X
	}
	if uint32(s) <= uint32(at+1) {
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if bK == 46 {
		j = at + 2
		ar = bd
		goto Q
	}
f:
	av = 0
n:
	if base.B2i32(av == 0)|base.B2i32(uint32(A) < 2) != 0 {
		d = aq
		goto a
	}
	be = 2
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(r-be))))
	bf = A - base.B2i32(bL != 58)
	bg = aq
	bh = be
	goto C
m:
	av = 0
	goto n
S:
	bb = s - j
	au = s
	goto U
T:
	ba = W*10 + a9
	if 255 < uint32(ba) {
		goto f
	}
	if uint32(X) <= 2 {
		V = X
		W = ba
		goto R
	}
	goto f
V:
	bc = base.B2i32(as == 48)
	goto W
X:
	av = base.B2i32(s == au)
	goto n
o:
	aD = 0
	if base.B2i32(l2 == aD)|base.B2i32(z == aD) == aD {
		goto Y
	}
	bp = 0
	if base.B2i32(l2 == bp)|base.B2i32(w < bp) != 0 {
		goto g
	}
	bq = w - v + 8
	ab = l2 + 28
	aE = 7
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE <= bq {
		goto aa
	}
	bO = *(*int32)(unsafe.Add(b, uint32(v<<2+ab-32)))
	*(*int32)(unsafe.Add(b, uint32(ab))) = bO
	ab = ab - 4
	aE = aE - 1
	goto Z
ab:
	if 7 < c {
		d = t
		goto a
	}
	v = bj
	w = c
	goto o
E:
	v = c
	w = B
	goto o
F:
	u = c
	ax = B
	ay = k
	goto j
G:
	if 0 <= B {
		d = t
		goto a
	}
	bi = 0
	if base.B2i32(l2 == bi)|base.B2i32(7 < c) == bi {
		goto ac
	}
ad:
	bj = c + 1
	bk = k + 2
	if bk == Y {
		goto ab
	}
	u = bj
	ax = c
	ay = bk
	goto j
ac:
	*(*int32)(unsafe.Add(b, uint32(l2+c<<2))) = -1
	goto ad
ae:
	bo = 0
	if base.B2i32(l2 == bo)|base.B2i32(7 < u) == bo {
		goto af
	}
ag:
	aC = 0
	if uint32(Z-5) < 4294967292 {
		d = aC
		goto a
	}
	if base.B2i32(7 < u) == 0 {
		k = az
		c = u + 1
		t = aC
		B = ax
		goto D
	}
	d = aC
	goto a
k:
	goto ae
I:
	aB = C<<4 | bl
	goto l
J:
	aB = bm + C<<4 + 10
	goto l
af:
	*(*int32)(unsafe.Add(b, uint32(l2+u<<2))) = C
	goto ag
g:
	d = base.B2i32(v < 9)&base.B2i32(0 <= w) | base.B2i32(v == 8)
	goto a
ah:
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 65535
	bP = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(b, uint32(e)))
	bs = 8
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = bP + bQ<<(uint(bs)%32)
	bR = *(*int32)(unsafe.Add(b, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+28)) = bR + bS<<(uint(bs)%32)
	goto g
Y:
	aa = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa == 20 {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(l2+aa))) = 0
	aa = aa + 4
	goto ai
aa:
	br = 2
	aF = w<<(uint(br)%32) - v<<(uint(br)%32) + l2 + 32
	aG = bq
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG < w {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(aF))) = 0
	aF = aF - 4
	aG = aG - 1
	goto aj
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, z, i, ad, j, A, ae, af, k, ag, l, ah, g, n, B int32
	var d, h, s, e, o, ai, aj, ak, al, am, C, p, D, an, ao, ap int32
	var aq, t, ar, E, F, as, G, at, au, H, av, I, J, aw, K, ax int32
	var ay, az, L, N, aA, O, aB, aC, aD, P, Q, aE, R, aF, aG, aH int32
	var u, S, v, q, w, f, T, aI, U, V, aJ, W, aK, aL, x, y int32
	var aM, aN, r, aO, X, Y, aP, Z, aQ, aR, aa, ab, aS, aT, aU, aV int32
	ac = m.G0
	c = ac - 1136
	m.G0 = c
	z = c + 1040
	m.StepsLeft = b - 1
	i = Fn7807(m, l0, l2, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8570685)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8522932)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8494089)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
h:
	j = l1 + 1
	if 4 <= uint32(j) {
		goto j
	}
	A = i + z
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(ae)
	af = int32(base.Ui32(int32(16777472)) >> (uint(j<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(af)
	if l3 != 0 {
		goto k
	}
	k = 8762000
l:
	m.StepsLeft = b - 1
	ag = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	if l4 != 0 {
		goto m
	}
	l = 8762000
n:
	m.StepsLeft = b - 1
	ah = Fn10596(m, l)
	a = m.M
	b = m.StepsLeft
	if l5 != 0 {
		goto o
	}
	g = 8762000
p:
	m.StepsLeft = b - 1
	n = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	B = 2147483647
	d = ag + 1
	h = i + 3
	if uint32(2147483644-i) < uint32(d) {
		goto q
	}
	s = d + h
r:
	e = ah + 1
	if uint32(s^2147483647) < uint32(e) {
		goto s
	}
	o = s + e
t:
	if j&1 != 0 {
		goto u
	}
	if uint32(o^2147483647) < uint32(n) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	C = n
v:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = 1951945833
	p = C + o
	*(*uint8)(unsafe.Add(a, uint32(c)+1131)) = uint8(p)
	D = 8
	an = int32(uint32(p) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1130)) = uint8(an)
	ao = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+1129)) = uint8(ao)
	ap = int32(uint32(p) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1128)) = uint8(ap)
	m.StepsLeft = b - 1
	Fn7797(m, l0, c+1128, D)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1767135348
	t = 0
	m.StepsLeft = b - 1
	ar = Fn2088(m, t, t, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	F = 768
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if as&32 != 0 {
		goto w
	}
	G = base.B2i32(E&2048 == 0)
x:
	if G == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	au = Fn2088(m, at, c+1132, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = au
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if h != 0 {
		goto z
	}
A:
	if d != 0 {
		goto B
	}
C:
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7797(m, l0, l, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Q = 768
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aE&32 != 0 {
		goto D
	}
	R = base.B2i32(P&2048 == 0)
E:
	if R == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	aG = Fn2088(m, aF, l, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aG
b:
	if j&1 != 0 {
		goto F
	}
	if l0 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7797(m, l0, g, r)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Y = 768
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aP&32 != 0 {
		goto G
	}
	Z = base.B2i32(X&2048 == 0)
H:
	if Z == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	aR = Fn2088(m, aQ, g, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aR
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ab = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = base.I32_rotr(aa&ab, int32(8)) | base.I32_rotr(aa, int32(24))&ab
	m.StepsLeft = b - 1
	Fn7797(m, l0, c+1128, 4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
I:
	m.G0 = c + 1136
	m.StepsLeft = b
	return
k:
	k = l3
	goto l
m:
	l = l4
	goto n
o:
	g = l5
	goto p
q:
	s = B
	goto r
s:
	o = B
	goto t
u:
	m.StepsLeft = b - 1
	ai = Fn7826(m, l0, 1767135348, c+4, o)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn7785(m, l0, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = ak
	goto v
w:
	G = base.B2i32(E&F != F)
	goto x
z:
	H = c + 1040
	m.StepsLeft = b - 1
	Fn7797(m, l0, H, h)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	J = 768
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aw&32 != 0 {
		goto K
	}
	K = base.B2i32(I&2048 == 0)
L:
	if K == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	ay = Fn2088(m, ax, H, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ay
e:
	goto A
K:
	K = base.B2i32(I&J != J)
	goto L
B:
	m.StepsLeft = b - 1
	Fn7797(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	N = 768
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aA&32 != 0 {
		goto M
	}
	O = base.B2i32(L&2048 == 0)
N:
	if O == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	aC = Fn2088(m, aB, k, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aC
f:
	goto C
M:
	O = base.B2i32(L&N != N)
	goto N
D:
	R = base.B2i32(P&Q != Q)
	goto E
c:
	if l0 == 0 {
		goto I
	}
	goto d
F:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 1024
	S = l0 + 288
	v = c + 16
	q = aH
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(u) < uint32(q) {
		goto P
	}
	f = q
Q:
	T = 0
	if base.B2i32(l0 == 0)|base.B2i32(f == T) == T {
		goto R
	}
S:
	x = q - f
	y = 0
	if base.B2i32(x == y)|base.B2i32(w == y) == y {
		goto T
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8610182)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	f = u
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7797(m, l0, v, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	V = 768
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aJ&32 != 0 {
		goto U
	}
	W = base.B2i32(U&2048 == 0)
V:
	if W == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	aL = Fn2088(m, aK, v, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aL
g:
	goto S
U:
	W = base.B2i32(U&V != V)
	goto V
T:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	u = aM
	S = w
	v = w + 4
	q = x
	goto O
G:
	Z = base.B2i32(X&Y != Y)
	goto H
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, e, v, ai, E, aj, ak, A, al, f, am, P, Q, an, R, ao int32
	var ap, p, aq, ar, as, at, S, T, U, F, c, i, au, g, V, j int32
	var W, k, q, G, X, av, aw, ax, ay, Y, Z, aa, H, d, l, az int32
	var h, ab, n, ac, o, r, aA, aB, aC, aD, ad, w, x, I, B, aE int32
	var y, aF, s, aG, ae, aH, aI, J, C, aJ, z, aK, t, aL, af, aM int32
	var aN, K, L, D, aO, aP, N, O, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var ag, aY, aZ, a0, u int32
	_ = aY
	ah = m.G0
	e = ah - 16
	m.G0 = e
	v = l2 + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(ai) < uint32(v) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if E != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	A = Fn7782(m, l0, v)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if A == 0 {
		goto l
	}
	if v != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = A
	f = A
u:
	m.StepsLeft = b - 1
	Fn7833(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Q = 768
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if an&32 != 0 {
		goto v
	}
	R = base.B2i32(P&2048 == 0)
w:
	if R == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	ap = Fn2088(m, ao, f, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ap
m:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(p)
	m.StepsLeft = b - 1
	aq = Fn7840(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		u = p
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32((as-1)&255) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	S = e + 8
	T = e + 12
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	F = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(l2) <= uint32(F) {
		k = U
		q = F
		goto d
	}
	c = U
	i = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	switch au - 43 {
	case 0:
		g = 4
		goto g
	default:
		k = c
		q = i
	case 2:
		goto z
	case 3:
		goto A
	case 5:
		goto B
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	case 26, 58:
		goto D
	}
d:
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	if int32(uint32(k)>>3)&1 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l2) <= uint32(G) {
		goto n
	}
	X = G + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
	if av == 0 {
		goto E
	}
n:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8427537)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = p
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return u
l:
	ag = 0
	m.StepsLeft = b - 1
	aY = Fn7840(m, l0, l2, ag)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8393314)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = ag
	goto f
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(v) <= uint32(aj) {
		f = E
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn7779(m, l0, E)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return 0
s:
	base.MemoryFill(m, A, int32(0), v)
	goto t
v:
	R = base.B2i32(P&Q != Q)
	goto w
x:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8420072)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = p
	goto f
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&392 != 264 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Y = e + 8
	Z = e + 12
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	H = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(l2) <= uint32(H) {
		o = aa
		r = H
		goto e
	}
	d = aa
	l = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+l))))
	switch az - 43 {
	case 0:
		h = 4
		goto h
	default:
		o = d
		r = l
	case 2:
		goto H
	case 3:
		goto I
	case 5:
		goto J
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto K
	case 26, 58:
		goto L
	}
e:
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	if int32(uint32(o)>>3)&1 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8427447)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = p
	goto f
O:
	k = j
	q = l2
	goto d
g:
	switch g&60 | c&3 - 4 {
	case 0:
		goto P
	default:
		k = c
		q = i
		goto d
	case 2:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 12:
		goto U
	case 28:
		goto V
	case 29:
		goto W
	}
D:
	g = 32
	goto g
C:
	g = 264
	goto g
B:
	g = 8
	goto g
A:
	g = 16
	goto g
z:
	g = 132
	goto g
b:
	W = i + 1
	if l2 != W {
		c = j
		i = W
		goto y
	}
	goto O
T:
	j = c | 72
	goto b
Q:
	if c&60 != 0 {
		k = c
		q = i
		goto d
	}
	j = c | 4
	goto b
W:
	if c&8 == 0 {
		k = c
		q = i
		goto d
	}
	j = c&448 | 2
	goto b
S:
	j = c | g | 64
	goto b
V:
	if c&8 == 0 {
		k = c
		q = i
		goto d
	}
	j = c&448 | 2
	goto b
R:
	if c&16 != 0 {
		goto X
	}
	V = c
Y:
	j = V | g | 64
	goto b
U:
	if c&16 != 0 {
		k = c
		q = i
		goto d
	}
	if c&8 != 0 {
		j = c | g
		goto b
	}
	j = c&448 | g | 1
	goto b
P:
	if c&60 != 0 {
		k = c
		q = i
		goto d
	}
	j = c | g
	goto b
X:
	V = c&384 | 17
	goto Y
F:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8518926)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = p
	goto f
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aC&392 != 264 {
		goto aa
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = f + 1
	x = f + X
	I = 0
	if base.B2i32(l0 == I)|base.B2i32(l1 == I) == I {
		goto ab
	}
k:
	u = 3
	goto f
ac:
	o = n
	r = l2
	goto e
h:
	switch h&60 | d&3 - 4 {
	case 0:
		goto ad
	default:
		o = d
		r = l
		goto e
	case 2:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 12:
		goto ai
	case 28:
		goto aj
	case 29:
		goto ak
	}
L:
	h = 32
	goto h
K:
	h = 264
	goto h
J:
	h = 8
	goto h
I:
	h = 16
	goto h
H:
	h = 132
	goto h
c:
	ac = l + 1
	if l2 != ac {
		d = n
		l = ac
		goto G
	}
	goto ac
ah:
	n = d | 72
	goto c
ae:
	if d&60 != 0 {
		o = d
		r = l
		goto e
	}
	n = d | 4
	goto c
ak:
	if d&8 == 0 {
		o = d
		r = l
		goto e
	}
	n = d&448 | 2
	goto c
ag:
	n = d | h | 64
	goto c
aj:
	if d&8 == 0 {
		o = d
		r = l
		goto e
	}
	n = d&448 | 2
	goto c
af:
	if d&16 != 0 {
		goto al
	}
	ab = d
am:
	n = ab | h | 64
	goto c
ai:
	if d&16 != 0 {
		o = d
		r = l
		goto e
	}
	if d&8 != 0 {
		n = d | h
		goto c
	}
	n = d&448 | h | 1
	goto c
ad:
	if d&60 != 0 {
		o = d
		r = l
		goto e
	}
	n = d | h
	goto c
al:
	ab = d&384 | 17
	goto am
M:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA == l2 {
		goto Z
	}
	goto N
aa:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8421382)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	u = p
	goto f
i:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8421402)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8518945)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8420085)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if uint32(ad-3) <= 4294967293 {
		goto an
	}
	if w == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	B = Fn10596(m, w)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aE == 45 {
		goto j
	}
	y = 0
	aF = m.G0
	s = aF - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	m.StepsLeft = b - 1
	aG = Fn7898(m, w, B, s+12, s+8)
	a = m.M
	b = m.StepsLeft
	if aG == y {
		J = y
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if B != ae {
		goto ao
	}
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	J = aI
o:
	m.G0 = s + 16
	if J == 0 {
		goto j
	}
	if x == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn10596(m, x)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ == 45 {
		goto i
	}
	z = 0
	aK = m.G0
	t = aK - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	m.StepsLeft = b - 1
	aL = Fn7898(m, x, C, t+12, t+8)
	a = m.M
	b = m.StepsLeft
	if aL == z {
		K = z
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if C != af {
		goto aq
	}
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = aN
p:
	m.G0 = t + 16
	if K == 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+220)) = uint8(ad)
	L = B + 1
	m.StepsLeft = b - 1
	D = Fn7784(m, l0, L)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = D
	if D == 0 {
		goto as
	}
	if L != 0 {
		goto at
	}
au:
	N = C + 1
	m.StepsLeft = b - 1
	O = Fn7784(m, l0, N)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+228)) = O
	if O == 0 {
		goto av
	}
	if N != 0 {
		goto aw
	}
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aT | 256
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aU | 16384
	goto k
ao:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w+ae))))
	if aH != 0 {
		J = y
		goto o
	}
	goto ap
aq:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x+af))))
	if aM != 0 {
		K = z
		goto p
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8636679)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
at:
	base.MemoryCopy(m, D, w, L)
	goto au
av:
	m.StepsLeft = b - 1
	Fn7779(m, l0, D)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = 0
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8636679)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto k
aw:
	base.MemoryCopy(m, O, x, N)
	goto ax
}
func Fn7887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, P, Q, f, v, R, S, T, U, w, d, aA, e, x, aB int32
	var y, aC, V, W, z, aD, X, Y, Z, aE, aa, A, aF, ab, B, aG int32
	var aH, aI, aJ, i, C, ac, D, E, ad, n, ae, o, aK, g, af, ag int32
	var ah, F, G, ai, p, aj, k, aL, h, ak, al, am, H, I, an, q int32
	var ao, l, aM, j, ap, aq, ar, J, K, as, r, at, s, aN, aO, au int32
	var t, aP, aQ, av, aw, L, ax, N, ay, aR, O, aS, u int32
	var aT int64
	az = m.G0
	c = az - 1040
	m.G0 = c
	P = 0
	Q = -1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 1 {
		goto i
	}
	U = P
j:
	w = 0
	if U != 0 {
		u = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 4054
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = c + 16
	d = c + 184
	aA = m.G0
	e = aA - 128
	m.G0 = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if x != 49 {
		goto k
	}
l:
	if x == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if y != 46 {
		goto m
	}
n:
	V = 46
	W = base.B2i32(y == V) + base.B2i32(x == V)
	if base.B2i32(y == 0)|base.B2i32(1 < uint32(W)) != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if z != 54 {
		goto o
	}
p:
	X = W + base.B2i32(z == 46)
	if base.B2i32(z == 0)|base.B2i32(1 < uint32(X)) != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	Z = base.B2i32(Y == 46)
	if Z == 0 {
		goto q
	}
r:
	aa = X + Z
	if base.B2i32(Y == 0)|base.B2i32(1 < uint32(aa)) != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if A != 53 {
		goto s
	}
t:
	ab = aa + base.B2i32(A == 46)
	if base.B2i32(A == 0)|base.B2i32(1 < uint32(ab)) != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if B != 57 {
		goto u
	}
v:
	if base.B2i32(B == 0)|base.B2i32(1 < uint32(ab+base.B2i32(B == 46))) != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if aH == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aI | 131072
a:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+222)))
	if aJ&2 != 0 {
		goto w
	}
	au = 1
x:
	m.G0 = e + 128
	if au == 0 {
		u = w
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn7784(m, d, 856)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	if t == 0 {
		u = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = 4087
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4088
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = 0
	base.MemoryCopy(m, t, c+184, int32(856))
	u = t
b:
	m.G0 = c + 1040
	m.StepsLeft = b
	return u
f:
	aQ = int32(m.ExcTag)
	aT = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	m.StepsLeft = b
	return 0
i:
	f = c + 184
	base.MemoryFill(m, f, int32(0), int32(856))
	*(*int64)(unsafe.Add(a, uint32(c)+972)) = 34359738368001000
	*(*int64)(unsafe.Add(a, uint32(c)+964)) = 4294967297000000
	if f != 0 {
		goto A
	}
B:
	if f != 0 {
		goto C
	}
D:
	R = c + 16
	S = c + 12
	T = 0
	if 0|base.B2i32(S == T) == T {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+756)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = v
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = 4097
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = 4096
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = l0
	goto D
F:
	U = 0
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	goto F
k:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aB | 131072
	goto l
m:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aC | 131072
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aD | 131072
	goto p
q:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aE | 131072
	goto r
s:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aF | 131072
	goto t
u:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aG | 131072
	goto v
w:
	i = 0
	C = 128
	if base.B2i32(e == i)|0 == i {
		goto G
	}
	g = i
H:
	af = 0
	if base.B2i32(e == af)|base.B2i32(uint32(C) <= uint32(g)) == af {
		goto I
	}
	h = g
J:
	ak = 0
	if base.B2i32(e == ak)|base.B2i32(uint32(C) <= uint32(h)) == ak {
		goto K
	}
	j = h
L:
	ap = 0
	if base.B2i32(e == ap)|base.B2i32(uint32(C) <= uint32(j)) == ap {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn7787(m, d, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	au = i
	goto x
G:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if ac == 0 {
		o = i
		goto g
	}
	D = 8686412
	E = i
	ad = ac
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(ad)
	n = E + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae == 0 {
		o = n
		goto g
	}
	if uint32(n) < 127 {
		D = D + 1
		E = n
		ad = ae
		goto O
	}
	o = n
g:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(aK)
	g = o
	goto H
I:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if ag == 0 {
		k = g
		goto c
	}
	ah = 127
	if uint32(ah) <= uint32(g) {
		k = g
		goto c
	}
	F = 8665294
	G = g
	ai = ag
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ai)
	p = G + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aj == 0 {
		k = p
		goto c
	}
	if uint32(p) < uint32(ah) {
		F = F + 1
		G = p
		ai = aj
		goto P
	}
	k = p
c:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(aL)
	h = k
	goto J
K:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if al == 0 {
		l = h
		goto d
	}
	am = 127
	if uint32(am) <= uint32(h) {
		l = h
		goto d
	}
	H = 8721264
	I = h
	an = al
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(e+I))) = uint8(an)
	q = I + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao == 0 {
		l = q
		goto d
	}
	if uint32(q) < uint32(am) {
		H = H + 1
		I = q
		an = ao
		goto Q
	}
	l = q
d:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(aM)
	j = l
	goto L
M:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if aq == 0 {
		s = j
		goto e
	}
	ar = 127
	if uint32(ar) <= uint32(j) {
		s = j
		goto e
	}
	J = 8665294
	K = j
	as = aq
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(as)
	r = K + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if at == 0 {
		s = r
		goto e
	}
	if uint32(r) < uint32(ar) {
		J = J + 1
		K = r
		as = at
		goto R
	}
	s = r
e:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(aN)
	goto N
y:
	av = int32(aT)
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	L = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = c + 12
	N = 0
	ay = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if base.B2i32(ay == N)|base.B2i32(ax == N) == N {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if O == 0 {
		goto U
	}
	P = aw
	Q = O
	goto h
S:
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if aR == ax {
		goto V
	}
	O = 0
W:
	goto T
V:
	O = ay
	goto W
U:
	m.StepsLeft = b - 1
	Fn10404(m, L, aw)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8058(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Y, c, Z, C, aa, k, j, ab, ac, l, ad, D, E, p, q int32
	var F, G, ae, af, H, n, I, o, J, ag, r, K, s, ah, ai, L int32
	var aj, ak, al, t, am, an, N, ao, ap, u, O, aq, ar, as, at, v int32
	var au, av, P, aw, ax, w, ay, az, Q, aA, aB, x, aC, aD, R, aE int32
	var aF, y, aG, aH, S, aI, aJ, z, aK, T, U, aL, aM, e, f, g int32
	var h, i, aN, aO, V, aP, aQ, aR, aS, aT, aU, A, aV, W, B, aW int32
	var X, aX, aY int32
	d = 0
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 9 {
		goto m
	}
	k = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[179]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 8 {
		goto n
	}
	r = j
o:
	K = 1
	if r != 0 {
		goto p
	}
	e = 18
	f = k
	g = K
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP-40)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = base.I32_rem_s(A, int32(360))
	if A < 0 {
		goto r
	}
	W = A
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = base.I32_rem_s(B, int32(360))
	if B < 0 {
		goto t
	}
	X = B
u:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn7738(m, aQ, aR, aS, aT, aU, W, X, aX, V)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto q
v:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aO
	goto e
m:
	C = 9
	m.StepsLeft = b - 1
	Fn671(m, C, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	t = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 4 {
		goto w
	}
	N = 3
	m.StepsLeft = b - 1
	ao = Fn696(m, t, c+24, N)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		goto g
	}
	e = 0
	f = t
	g = N
	h = d
	i = 9
	goto a
p:
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = 0
	f = k
	g = K
	h = al + 16
	i = 3
	goto a
c:
	s = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto x
	}
	L = 2
	m.StepsLeft = b - 1
	aj = Fn696(m, s, c+28, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto f
	}
	e = 0
	f = s
	g = L
	h = d
	i = 9
	goto a
n:
	if j == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if l == j {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ad&1 != 0 {
		goto y
	}
	H = l
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(n == j)
	if n == j {
		o = I
		goto d
	}
	if n != 0 {
		H = n
		goto z
	}
	o = I
d:
	J = o
A:
	if J != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[179]))
	r = ag
	goto o
y:
	D = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if D == 0 {
		goto B
	}
	E = D + 1
	p = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E - 1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		o = G
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+288))
	af = *(*int32)(unsafe.Add(a, uint32(ae+p)))
	if af != j {
		E = q
		p = p + 4
		goto C
	}
	o = G
	goto d
B:
	J = 0
	goto A
x:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	goto f
g:
	u = l0 + 96
	O = 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aq == O {
		goto D
	}
	m.StepsLeft = b - 1
	as = Fn696(m, u, c+20, 4)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto h
	}
	e = 0
	f = u
	g = O
	h = d
	i = 9
	goto a
w:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	goto g
h:
	v = l0 + 112
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if au == 4 {
		goto E
	}
	P = 5
	m.StepsLeft = b - 1
	aw = Fn696(m, v, c+16, P)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto i
	}
	e = 0
	f = v
	g = P
	h = d
	i = 9
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	goto h
i:
	w = l0 + 128
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ay == 4 {
		goto F
	}
	Q = 6
	m.StepsLeft = b - 1
	aA = Fn696(m, w, c+12, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto j
	}
	e = 0
	f = w
	g = Q
	h = d
	i = 9
	goto a
E:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	goto i
j:
	x = l0 + 144
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aC == 4 {
		goto G
	}
	R = 7
	m.StepsLeft = b - 1
	aE = Fn696(m, x, c+8, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		goto k
	}
	e = 0
	f = x
	g = R
	h = d
	i = 9
	goto a
F:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	goto j
k:
	y = l0 + 160
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aG == 4 {
		goto H
	}
	S = 8
	m.StepsLeft = b - 1
	aI = Fn696(m, y, c+4, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto l
	}
	e = 0
	f = y
	g = S
	h = d
	i = 9
	goto a
G:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	goto k
l:
	z = l0 + 176
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if aK == 4 {
		goto I
	}
	U = 9
	m.StepsLeft = b - 1
	aL = Fn696(m, z, c, U)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto v
	}
	e = 0
	f = z
	g = U
	h = d
	i = 9
	goto a
H:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	goto l
I:
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	V = T
	goto e
r:
	W = aV
	goto s
t:
	X = aW
	goto u
}
func Fn8109(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, c, z, W, k, i, X, Y, l, Z, A, B, q, r, C int32
	var D, aa, ab, E, n, F, o, G, ac, s, H, ad, t, ae, af, I int32
	var ag, ah, J, u, ai, aj, K, ak, al, L, v, N, am, an, ao, ap int32
	var O, w, aq, ar, P, as, at, Q, x, au, av, R, aw, ax, S, d int32
	var e, f, g, h, ay, T, az, aA, aB, aC, aD, aE, aF, y, aG, U int32
	var aH, p, aI, aJ, aK int32
	j = 0
	V = m.G0
	c = V - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-7) <= 4294967293 {
		goto l
	}
	k = l0 + 48
	i = *(*int32)(unsafe.Add(a, _consts[179]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 8 {
		goto m
	}
	s = i
n:
	H = 1
	if s == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = 0
	e = k
	f = ad + 16
	g = H
	h = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, h, g, f, d, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 256 <= uint32(T) {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 256 <= uint32(aA) {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 256 <= uint32(aC) {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 128 <= uint32(aE) {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if y < 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(aG-40)))
	aH = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aH <= y {
		goto g
	}
	p = U + y<<2
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+1040)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+2064)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180]))) = aK
	goto c
l:
	m.StepsLeft = b - 1
	Fn671(m, 5, 6)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		d = 0
		e = j
		f = j
		g = j
		h = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 4 {
		goto t
	}
	I = 2
	m.StepsLeft = b - 1
	ag = Fn696(m, t, c+76, I)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
	J = 0
	d = J
	e = t
	f = J
	g = I
	h = 9
	goto b
m:
	if i == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if l == i {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if Z&1 != 0 {
		goto u
	}
	E = l
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == i)
	if n == i {
		o = F
		goto f
	}
	if n != 0 {
		E = n
		goto v
	}
	o = F
f:
	G = o
w:
	if G != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[179]))
	s = ac
	goto n
u:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto x
	}
	B = A + 1
	q = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = B - 1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		o = D
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+q)))
	if ab != i {
		B = r
		q = q + 4
		goto y
	}
	o = D
	goto f
x:
	G = 0
	goto w
o:
	d = 18
	e = k
	f = 0
	g = H
	h = 9
	goto b
h:
	u = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 4 {
		goto z
	}
	K = 3
	m.StepsLeft = b - 1
	ak = Fn696(m, u, c+72, K)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto i
	}
	L = 0
	d = L
	e = u
	f = L
	g = K
	h = 9
	goto b
t:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af
	goto h
i:
	v = l0 + 96
	N = 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if am == N {
		goto A
	}
	m.StepsLeft = b - 1
	ao = Fn696(m, v, c+68, 4)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto j
	}
	O = 0
	d = O
	e = v
	f = O
	g = N
	h = 9
	goto b
z:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aj
	goto i
j:
	w = l0 + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aq == 4 {
		goto B
	}
	P = 5
	m.StepsLeft = b - 1
	as = Fn696(m, w, c - -64, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto k
	}
	Q = 0
	d = Q
	e = w
	f = Q
	g = P
	h = 9
	goto b
A:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = an
	goto j
k:
	if z == 5 {
		goto d
	}
	x = l0 + 128
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if au == 4 {
		goto C
	}
	R = 6
	m.StepsLeft = b - 1
	aw = Fn696(m, x, c+60, R)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto d
	}
	S = 0
	d = S
	e = x
	f = S
	g = R
	h = 9
	goto b
B:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	goto k
C:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, c+16)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 5, 8691698, c+32)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 127
	m.StepsLeft = b - 1
	Fn679(m, 6, 8691698, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn8137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, an, c, ao, H, ap, n, j, aq, ar, o, as, I, J, v, w int32
	var K, L, at, au, N, p, O, q, P, Q, x, R, k, l, av, aw int32
	var r, ax, S, T, y, z, U, V, ay, az, W, s, X, t, Y, aA int32
	var A, Z, aa, aB, ab, ac, ad, aC, u, B, aD, aE, ae, aF, aG, aH int32
	var C, af, aI, aJ, aK, aL, D, aM, aN, ag, aO, aP, E, aQ, aR, ah int32
	var aS, aT, F, aU, aV, ai, aW, aX, G, aY, aj, ak, aZ, a0, e, f int32
	var g, h, i, a1, a2, al, a3, am, a4, a5, a6, a7, a8, a9, ba, bb int32
	d = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ao != 8 {
		goto n
	}
	n = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[179]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 8 {
		goto o
	}
	x = j
p:
	R = 1
	if x != 0 {
		goto q
	}
	e = 18
	f = n
	g = R
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	am = 40
	a4 = *(*int32)(unsafe.Add(a, uint32(a3-am)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5-am)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn7746(m, a4, a6, a7, a8, a9, ba, bb, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto r
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = a2
	goto f
n:
	H = 8
	m.StepsLeft = b - 1
	Fn671(m, H, H)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	C = l0 + 96
	af = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aI == af {
		goto t
	}
	m.StepsLeft = b - 1
	aK = Fn696(m, C, c+8, 4)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto h
	}
	e = 0
	f = C
	g = af
	h = d
	i = 9
	goto a
q:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = 0
	f = n
	g = R
	h = aH + 16
	i = 3
	goto a
c:
	B = l0 + 80
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aD == 4 {
		goto u
	}
	ae = 3
	m.StepsLeft = b - 1
	aF = Fn696(m, B, c+12, ae)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto g
	}
	e = 0
	f = B
	g = ae
	h = d
	i = 9
	goto a
v:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = 0
	f = l
	g = Z
	h = aC + 16
	i = 3
	goto a
i:
	e = ad
	f = ac
	g = ab
	h = d
	i = 9
	goto a
w:
	aa = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 8 {
		u = aa
		goto c
	}
	ab = 2
	ac = aa
	ad = 18
	goto i
j:
	l = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 8 {
		goto x
	}
	A = k
y:
	Z = 2
	if A != 0 {
		goto v
	}
	ab = Z
	ac = l
	ad = 18
	goto i
o:
	if j == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if o == j {
		k = j
		goto j
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if as&1 != 0 {
		goto z
	}
	N = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(p == j)
	if p == j {
		q = O
		goto d
	}
	if p != 0 {
		N = p
		goto A
	}
	q = O
d:
	P = q
B:
	Q = *(*int32)(unsafe.Add(a, _consts[179]))
	if P != 0 {
		k = Q
		goto j
	}
	x = Q
	goto p
z:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto C
	}
	J = I + 1
	v = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = J - 1
	K = 0
	L = base.B2i32(w != K)
	if w == K {
		q = L
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+288))
	au = *(*int32)(unsafe.Add(a, uint32(at+v)))
	if au != j {
		J = w
		v = v + 4
		goto D
	}
	q = L
	goto d
C:
	P = 0
	goto B
x:
	if k == 0 {
		u = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if r == k {
		u = l
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if ax&1 != 0 {
		goto E
	}
	W = r
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(s == k)
	if s == k {
		t = X
		goto e
	}
	if s != 0 {
		W = s
		goto F
	}
	t = X
e:
	Y = t
G:
	if Y != 0 {
		u = l
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[179]))
	A = aA
	goto y
E:
	S = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if S == 0 {
		goto H
	}
	T = S + 1
	y = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = T - 1
	U = 0
	V = base.B2i32(z != U)
	if z == U {
		t = V
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+288))
	az = *(*int32)(unsafe.Add(a, uint32(ay+y)))
	if az != k {
		T = z
		y = y + 4
		goto I
	}
	t = V
	goto e
H:
	Y = 0
	goto G
u:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	goto g
h:
	D = l0 + 112
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aM == 4 {
		goto J
	}
	ag = 5
	m.StepsLeft = b - 1
	aO = Fn696(m, D, c+28, ag)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		goto k
	}
	e = 0
	f = D
	g = ag
	h = d
	i = 9
	goto a
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	goto h
k:
	E = l0 + 128
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aQ == 4 {
		goto K
	}
	ah = 6
	m.StepsLeft = b - 1
	aS = Fn696(m, E, c+24, ah)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		goto l
	}
	e = 0
	f = E
	g = ah
	h = d
	i = 9
	goto a
J:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	goto k
l:
	F = l0 + 144
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aU == 4 {
		goto L
	}
	ai = 7
	m.StepsLeft = b - 1
	aW = Fn696(m, F, c+20, ai)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto m
	}
	e = 0
	f = F
	g = ai
	h = d
	i = 9
	goto a
K:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aR
	goto l
m:
	G = l0 + 160
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aY == 4 {
		goto M
	}
	ak = 8
	m.StepsLeft = b - 1
	aZ = Fn696(m, G, c+16, ak)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto s
	}
	e = 0
	f = G
	g = ak
	h = d
	i = 9
	goto a
L:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	goto m
M:
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	al = aj
	goto f
}
func Fn8159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, c, an, L, ao, r, g, ap, aq, s, ar, N, O, x, y int32
	var P, Q, as, at, R, t, S, u, T, au, z, U, av, A, B, aw int32
	var C, ax, V, ay, D, az, W, aA, h, i, j, k, l, aB, aC, aD int32
	var aE, aF, d, E, p, aG, aH, aI, X, aJ, Y, aK, Z, aa, v, aL int32
	var aM, n, ab, ac, aN, F, ad, aO, ae, f, G, q, aP, aQ, aR, af int32
	var aS, ag, aT, ah, ai, w, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, aj, a4, a5 int32
	var a6, H, I, a7, J, K, a8, a9, ak float64
	var al float32
	e = 0
	am = m.G0
	c = am - 80
	m.G0 = c
	base.MemoryFill(m, c+32, e, int32(36))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != 4 {
		goto m
	}
	r = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[179]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto n
	}
	z = g
o:
	U = 1
	if z == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = 3
	i = r
	j = U
	k = av + 16
	l = 0
c:
	m.StepsLeft = b - 1
	Fn672(m, h, j, k, l, i)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
k:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if aD == 3 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8398011, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
m:
	L = 4
	m.StepsLeft = b - 1
	Fn671(m, L, L)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		h = 1
		i = e
		j = e
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	A = l0 - -64
	B = 9
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw != 7 {
		goto r
	}
	C = l0 + 80
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ax == 5 {
		goto s
	}
	V = 3
	m.StepsLeft = b - 1
	H = Fn699(m, C, V)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if base.F64_eq(H, H) != 0 {
		I = H
		goto l
	}
	h = B
	i = C
	j = V
	k = e
	l = 20
	goto c
n:
	if g == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if s == g {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ar&1 != 0 {
		goto t
	}
	R = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(t == g)
	if t == g {
		u = S
		goto e
	}
	if t != 0 {
		R = t
		goto u
	}
	u = S
e:
	T = u
v:
	if T != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[179]))
	z = au
	goto o
t:
	N = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if N == 0 {
		goto w
	}
	O = N + 1
	x = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = O - 1
	P = 0
	Q = base.B2i32(y != P)
	if y == P {
		u = Q
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+288))
	at = *(*int32)(unsafe.Add(a, uint32(as+x)))
	if at != g {
		O = y
		x = x + 4
		goto x
	}
	u = Q
	goto e
w:
	T = 0
	goto v
p:
	h = 9
	i = r
	j = U
	k = e
	l = 18
	goto c
r:
	h = B
	i = A
	j = 2
	k = e
	l = 6
	goto c
l:
	D = l0 + 96
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if az == 5 {
		goto y
	}
	W = 4
	m.StepsLeft = b - 1
	J = Fn699(m, D, W)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		K = J
		goto k
	}
	h = B
	i = D
	j = W
	k = e
	l = 20
	goto c
s:
	a6 = *(*float64)(unsafe.Add(a, uint32(C)))
	I = a6
	goto l
y:
	a7 = *(*float64)(unsafe.Add(a, uint32(D)))
	K = a7
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn679(m, 2, 8432942, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE-40)))
	d = 0
	E = c + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 3 {
		goto B
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(I)&9223372036854775807) {
		goto C
	}
	al = base.F32_demote_f64(I)
	if base.F32_eq(al, float32(0)) != 0 {
		goto D
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto E
	}
	m.StepsLeft = b - 1
	a2 = Fn8034(m, aF, c+32, al, base.F32_demote_f64(K))
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto F
	}
	aj = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	goto b
B:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aG&4 != 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = Y + (aK|d)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		goto f
	}
	v = aa + Y
	aL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if d == aL {
		goto J
	}
K:
	Z = v + 12
	goto I
g:
	d = d + 1
	E = E + 12
	goto A
L:
	if n == 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ab == 10 {
		goto M
	}
	F = n
	ad = ab
N:
	if ad&255 != 7 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if ae != 3 {
		goto z
	}
	f = 0
	G = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 3 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aP&4 != 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ah = ag + (aT|f)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == -1 {
		goto h
	}
	w = ai + ag
	aU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if f == aU {
		goto R
	}
S:
	ah = w + 12
	goto Q
i:
	goto L
f:
	n = 0
	goto i
H:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aH) <= uint32(d) {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = aI + d<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aJ != 0 {
		n = X
		goto i
	}
	goto f
J:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aM == 0 {
		n = v
		goto i
	}
	goto K
M:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	F = ac + 8
	ad = aN
	goto N
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn679(m, 2, 8687401, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
U:
	if o != 0 {
		goto V
	}
	goto T
j:
	goto U
h:
	o = 0
	goto j
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(aQ) <= uint32(f) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = aR + f<<4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if aS != 0 {
		o = af
		goto j
	}
	goto h
R:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aV == 0 {
		o = w
		goto j
	}
	goto S
V:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aW == 5 {
		goto W
	}
	m.StepsLeft = b - 1
	a9 = Fn4670(m, o)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ak = a9
X:
	*(*float32)(unsafe.Add(a, uint32(G))) = base.F32_demote_f64(ak)
	f = f + 1
	G = G + 4
	goto O
W:
	a8 = *(*float64)(unsafe.Add(a, uint32(o)))
	ak = a8
	goto X
C:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8539651, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8680711, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8539651, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
F:
	aj = 3
	goto G
}
func Fn8249(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var aF, aG, aH, aI, aJ, aK, aL, aM, I, J, K, L, N, O, P, Q int32
	var k, l, n, o, p, q, r, R, S, T, U, V, W, s, X, h int32
	var Y, Z, f, g, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, i, G, j, H, b, c, aa, ab, ac, ad, ae, d, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE int32
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aG
	l = aH
	n = aI
	o = aJ
	p = aK
	q = aL
	r = aM
	R = K
	S = L
	T = N
	U = O
	V = P
	W = Q
	s = aF
	X = I
	h = 0
	Y = J
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if h != 8 {
			Z = h << 11
			f = Z + 10851712
			g = Z + 10850688
			t = k
			u = l
			v = n
			w = o
			x = p
			y = q
			z = r
			A = R
			B = S
			C = T
			D = U
			E = V
			F = W
			i = -16
			G = s
			j = X
			H = Y
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				if i != 0 {
					b = 255
					c = 2
					aa = *(*int32)(unsafe.Add(a, uint32(g+j&b<<(uint(c)%32))))
					ab = aa ^ H
					ac = *(*int32)(unsafe.Add(a, uint32(g+ab&b<<(uint(c)%32))))
					ad = ac ^ A
					ae = *(*int32)(unsafe.Add(a, uint32(f+ad&b<<(uint(c)%32))))
					d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
					af = ae ^ B
					ag = *(*int32)(unsafe.Add(a, uint32(f+af&b<<(uint(c)%32))))
					ah = ag ^ C
					ai = *(*int32)(unsafe.Add(a, uint32(g+ah&b<<(uint(c)%32))))
					aj = ai ^ D
					ak = *(*int32)(unsafe.Add(a, uint32(g+aj&b<<(uint(c)%32))))
					al = ak ^ E
					am = *(*int32)(unsafe.Add(a, uint32(f+al&b<<(uint(c)%32))))
					an = am ^ F
					ao = *(*int32)(unsafe.Add(a, uint32(f+an&b<<(uint(c)%32))))
					ap = ao ^ z
					aq = *(*int32)(unsafe.Add(a, uint32(g+ap&b<<(uint(c)%32))))
					ar = aq ^ y
					as = *(*int32)(unsafe.Add(a, uint32(g+ar&b<<(uint(c)%32))))
					at = as ^ x
					au = *(*int32)(unsafe.Add(a, uint32(f+at&b<<(uint(c)%32))))
					av = au ^ w
					aw = *(*int32)(unsafe.Add(a, uint32(f+av&b<<(uint(c)%32))))
					ax = aw ^ v
					ay = *(*int32)(unsafe.Add(a, uint32(g+ax&b<<(uint(c)%32))))
					az = ay ^ u
					aA = *(*int32)(unsafe.Add(a, uint32(g+az&b<<(uint(c)%32))))
					aB = aA ^ t
					aC = *(*int32)(unsafe.Add(a, uint32(f+aB&b<<(uint(c)%32))))
					aD = aC ^ (aa ^ G)
					aE = *(*int32)(unsafe.Add(a, uint32(f+aD&b<<(uint(c)%32))))
					t = base.I32_rotr(aE^aB, d)
					u = base.I32_rotr(aC^az, d)
					v = base.I32_rotr(aA^ax, d)
					w = base.I32_rotr(ay^av, d)
					x = base.I32_rotr(aw^at, d)
					y = base.I32_rotr(au^ar, d)
					z = base.I32_rotr(as^ap, d)
					A = base.I32_rotr(ag^ad, d)
					B = base.I32_rotr(ai^af, d)
					C = base.I32_rotr(ak^ah, d)
					D = base.I32_rotr(am^aj, d)
					E = base.I32_rotr(ao^al, d)
					F = base.I32_rotr(aq^an, d)
					i = i + 4
					G = base.I32_rotr(aD, d)
					j = base.I32_rotr(j^ac^aE, d)
					H = base.I32_rotr(ae^ab, d)
					continue
				}
				break
				break
			}
			k = t
			l = u
			n = v
			o = w
			p = x
			q = y
			r = z
			R = A
			S = B
			T = C
			U = D
			V = E
			W = F
			s = G
			X = j
			h = h + 1
			Y = H
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p ^ O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o ^ N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l ^ K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k ^ J
	*(*int32)(unsafe.Add(a, uint32(l0))) = s ^ I
	m.StepsLeft = e
	return
}
func Fn8405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, d, r, s, L, N, O, P, e, Q, R, S, T, U int32
	var i, V, W, X, Y, Z, aa, ab, j, ac, ad, t, ae, af, u, ag int32
	var v, w, k, ah, ai, aj, ak, al, am, x, y, z, f, an, A, ao int32
	var ap, aq, B, C, ar, as, g, D, E, l, F, G, n, o, H, I int32
	var J, at, au, h, K int32
	var av, aw int64
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != -2147483648 {
		goto j
	}
	d = p
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r&4 != 0 {
		goto l
	}
	if r&8 != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = u + (ag|d)<<2
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != -1 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aj) < uint32(ak) {
		goto b
	}
	m.StepsLeft = c - 1
	al = Fn4540(m, b, 1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		g = -1
		goto c
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = x * 24
	f = y + z
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = (an | d) << 2
	ao = *(*int32)(unsafe.Add(a, uint32(y+A)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ap+A))) = z
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq <= d {
		goto p
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(f))) = av
	g = f
c:
	h = g
d:
	if h == -1 {
		goto r
	}
	K = p
s:
	m.StepsLeft = c
	return K
j:
	d = q
	goto k
f:
	h = 0
	goto d
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = d << 4
	l = D + E
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) <= uint32(F) {
		goto g
	}
	G = F << 4
	n = E - G
	o = D + G
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	H = 16
	n = n - H
	o = o + H
	goto t
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(s) {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d) < uint32(e) {
		goto e
	}
	if uint32(e) <= uint32(int32(uint32(d)>>1)) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(Q) <= uint32(int32(uint32(e)>>1)) {
		goto h
	}
	m.StepsLeft = c - 1
	R = Fn4511(m, b, 1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
		goto e
	}
	g = -1
	goto c
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+d<<4)+8)))
	if N != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	O = Fn4518(m, b, 1)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto b
	}
	g = -1
	goto c
a:
	m.StepsLeft = c
	return 0
h:
	if uint32(e) <= uint32(s) {
		goto v
	}
w:
	m.StepsLeft = c - 1
	T = Fn4518(m, b, 1)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = -1
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e << 1
	goto w
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d) < uint32(i) {
		goto x
	}
	m.StepsLeft = c - 1
	ae = Fn4517(m, b, 1)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	g = -1
	goto c
x:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&128 != 0 {
		goto y
	}
	if i == 8 {
		goto z
	}
	m.StepsLeft = c - 1
	aa = Fn4990(m, i<<4|8)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = aa
i:
	if j == 0 {
		h = -1
		goto d
	}
	ac = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = j - ad<<2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(t-8))) = -1
	goto e
y:
	m.StepsLeft = c - 1
	W = Fn4928(m, i<<4|8)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = W
	goto i
z:
	m.StepsLeft = c - 1
	Y = Fn4990(m, 136)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = Y
	goto i
o:
	k = w + u
	ah = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if d == ah {
		goto A
	}
B:
	v = k + 12
	goto n
A:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ai == 0 {
		goto f
	}
	goto B
p:
	B = d + 1
	if B < d {
		goto C
	}
	C = B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	goto q
C:
	C = 2147483647
	goto D
g:
	I = 1
	J = d + I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at + I
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l))) = aw
	h = l
	goto d
r:
	K = -1
	goto s
}
func Fn8414(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Q, b, n, t, R, o, S, T, u, U, V, p, W, X, v int32
	var Y, Z, w, x, y, z, A, B, aa, ab, ac, ad, ae, C, D, E int32
	var g, af, ag, F, ah, G, h, ai, aj, H, ak, al, k, am, an, I int32
	var ao, ap, q, r, aq, d, e, ar, as, at, i, au, av, f, aw, J int32
	var K, L, N, ax, ay, s, az, j, aA, O int32
	var P int64
	_, _ = ad, ao
	l = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto j
	}
	if n == 1 {
		goto b
	}
	o = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto k
	}
	u = 2
	m.StepsLeft = c - 1
	U = Fn696(m, o, b+4, u)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		w = o
		x = u
		goto l
	}
m:
	if n != 3 {
		goto b
	}
	p = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto n
	}
	v = 3
	m.StepsLeft = c - 1
	Y = Fn696(m, p, b, v)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	w = p
	x = v
l:
	y = 9
	z = w
	A = x
o:
	B = 0
	m.StepsLeft = c - 1
	Fn672(m, y, A, B, B, z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	ad = Fn8392(m, b+8, l0+48, ac, b+16)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&4194816 != 4194304 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto q
	}
	k = G
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	am = *(*int32)(unsafe.Add(a, _consts[182]))
	if uint32(k) <= 11 {
		goto s
	}
	I = 8465799
t:
	m.StepsLeft = c - 1
	ao = Fn506(m, am, I, k)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
j:
	t = 1
	m.StepsLeft = c - 1
	Fn671(m, t, 3)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		y = t
		z = l
		A = l
		goto o
	}
a:
	m.StepsLeft = c
	return
k:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, _consts[49]))
	j = az
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aA&64 != 0 {
		goto v
	}
	O = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto c
p:
	P = 0
	*(*int64)(unsafe.Add(a, _consts[183])) = P
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[184])) = D
	*(*int64)(unsafe.Add(a, _consts[185])) = P
	E = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = E
	if base.B2i32(D == E)|C&512 != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4930(m, g)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ai&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aj - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn4930(m, h)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = al
	goto r
s:
	an = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[187])))
	I = an
	goto t
u:
	r = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+aq)+16)) = uint8(r)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == r {
		j = r
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ar) <= uint32(e) {
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		goto h
	}
	m.StepsLeft = c - 1
	i = Fn4983(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = av & -513
	s = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = s
	goto d
x:
	j = d
	goto d
h:
	m.StepsLeft = c - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(J) {
		goto y
	}
	K = J
z:
	L = K + 1
	if L != 0 {
		goto A
	}
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		s = f
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay - 1
	s = f
	goto i
y:
	K = e
	goto z
A:
	N = 16
	base.MemoryCopy(m, f+N, d+N, L)
	goto B
v:
	O = 6
	goto w
}
func Fn8415(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, d, j, E, aj, o, ak, al, F, G, am, p, H, q, I int32
	var an, r, J, K, L, ao, N, h, i, s, ap, aq, O, ar, as, t int32
	var at, P, Q, au, av, aw, k, ax, ay, az, R, S, u, v, T, U int32
	var V, l, W, X, Y, aA, w, x, aB, e, c, y, aC, Z, aD, aE int32
	var z, aF, aG, aH, n, aI, f, aJ, aK, aL, aM, aN, aa, aO, ab, aP int32
	var A, B, C, ac, ad, ae, af, aQ int32
	var ag, ah, aR, aS, aT, aU, aV, D, aW, aX, aY int64
	_, _, _ = ay, aC, aM
	g = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-5) <= 4294967291 {
		goto j
	}
	o = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto k
	}
	F = 1
	m.StepsLeft = b - 1
	G = Fn689(m, o, F)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if G != 0 {
		p = G
		goto e
	}
	A = o
	B = 4
	C = F
f:
	ac = 9
	ad = A
	ae = B
	af = C
l:
	m.StepsLeft = b - 1
	Fn672(m, ac, af, 0, ae, ad)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	E = 1
	m.StepsLeft = b - 1
	Fn671(m, E, 4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		ac = E
		ad = g
		ae = g
		af = g
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	H = 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if j == H {
		u = H
		v = g
		goto d
	}
	I = 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	r = (an - 1) & 255
	if uint32(I) <= uint32(r) {
		goto m
	}
	h = base.B2i32(r == 2)
	i = base.B2i32(r == 0)
n:
	if uint32(j) < 3 {
		u = i
		v = h
		goto d
	}
	s = l0 + 80
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ap == 4 {
		goto o
	}
	O = 3
	m.StepsLeft = b - 1
	ar = Fn696(m, s, d+12, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		R = s
		S = O
		goto g
	}
p:
	if j != 4 {
		u = i
		v = h
		goto d
	}
	t = l0 + 96
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == 4 {
		goto q
	}
	Q = 4
	m.StepsLeft = b - 1
	au = Fn696(m, t, d+8, Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		R = t
		S = Q
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = aw
r:
	if k&4194304 == 0 {
		T = k
		U = i
		V = h
		goto h
	}
	if q != 0 {
		l = k
		W = i
		X = h
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	ay = Fn506(m, ax, 8465616, 4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
k:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	p = al
	goto e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y <= 0 {
		goto t
	}
	if W == 0 {
		goto u
	}
	x = l
v:
	aB = m.G0
	e = aB - 160
	m.G0 = e
	c = e + 32
	y = p + 16
	aC = 10884280
	Z = 0
	base.MemoryFill(m, c, Z, int32(128))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	aR = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = aU
	m.StepsLeft = b - 1
	aD = Fn8399(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto w
	}
x:
	m.G0 = e + 160
	goto c
h:
	ag = 0
	*(*int64)(unsafe.Add(a, _consts[192])) = ag
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	*(*int64)(unsafe.Add(a, _consts[193])) = ag
	if q != 0 {
		l = T
		W = U
		X = V
		goto i
	}
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[183])) = ah
	*(*int32)(unsafe.Add(a, _consts[184])) = 4
	*(*int64)(unsafe.Add(a, _consts[185])) = ah
	*(*int32)(unsafe.Add(a, _consts[186])) = 0
	goto s
d:
	T = 0
	U = u
	V = v
	goto h
m:
	J = 2
	K = l0 - -64
	m.StepsLeft = b - 1
	L = Fn693(m, K, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if L == 2 {
		A = K
		B = I
		C = J
		goto f
	}
	N = 0
	h = base.B2i32(L != N)
	i = N
	goto n
g:
	A = R
	B = 0
	C = S
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	k = P
	goto r
t:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
u:
	if X != 0 {
		goto y
	}
	w = l & -2
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = w
	goto v
y:
	w = l | 1
	goto z
w:
	z = e + 8
	aF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	aV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aV
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = aH
	D = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(aG) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = D
	if x&4194304 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	f = Fn8412(m, e+8)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[182]))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aM = Fn506(m, aK, f+16, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto x
B:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	n = n + 1
	D = D + base.I64_extend_i32_u(base.B2i32(-65 < aI))
	goto A
C:
	aW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, _consts[193])) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, _consts[192])) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[184])) = aY
	goto b
D:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn8523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, H, h, i, n, t, d, u, I, o, v, J int32
	var j, w, x, k, p, g, q, K, y, z, A, L, N, O, f, P int32
	var Q, R, S, T, U, V, B, r, W, e, s, C, X, Y, l int32
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	m.StepsLeft = b - 1
	G = Fn8421(m, l2, c+12, c+8, l1<<1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		goto g
	}
	h = l0
	i = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	h = t
	i = n
	goto h
a:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 128
	X = e | C
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(X)
	Y = int32(uint32(e)>>8) | C
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	l = s + 2
	goto b
k:
	if uint32(f) <= 127 {
		goto l
	}
	if 255 < uint32(f) {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(f)
	W = 142
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(W)
	l = r + 2
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Q
	m.StepsLeft = b - 1
	Fn8668(m, d, 4547, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	m.StepsLeft = b - 1
	U = Fn8421(m, l2, c+12, c+8, n<<1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		h = t
		i = n
		goto h
	}
	goto g
d:
	if 4294934400 < uint32(f-32896) {
		goto k
	}
	goto i
m:
	e = 8514
	goto a
n:
	e = 8541
	goto a
o:
	e = 8561
	goto a
p:
	e = 8562
	goto a
q:
	e = 8780
	goto a
r:
	e = 8512
	goto a
j:
	n = i - 1
	t = h + 4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto s
	}
	o = d << 1
	if uint32(d) <= 1119 {
		j = o + 10919376
		goto e
	}
	if uint32(d+-8192) <= 4351 {
		j = o + 10905232
		goto e
	}
	if uint32(d-19968) <= 20991 {
		j = o + 10890384
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[194]))
	if uint32(d) < uint32(v) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[195]))
	if uint32(J) <= uint32(d) {
		goto f
	}
	j = (d-v)<<1 + 10972304
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	x = 32640
	if uint32((w+x)&65535) <= uint32(x) {
		goto f
	}
	f = w
	goto d
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
	l = u + 1
	goto b
f:
	switch d - 65504 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	if d == 165 {
		goto t
	}
	if d == 8741 {
		goto m
	}
	if d == 65293 {
		goto n
	}
	if d == 65340 {
		goto r
	}
	k = 11553
	p = 10972768
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 11647 {
		goto v
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if d == L {
		f = k
		goto d
	}
	k = k + 1
	p = p + 2
	goto u
t:
	e = 8559
	goto a
v:
	g = 0
	q = 10973296
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 376 {
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if K != d {
		g = g + 1
		q = q + 2
		goto w
	}
	y = 65535
	z = 94
	A = base.I32_div_u_s(g&y, z)
	f = (g - A*z + A<<8 + 31009) & y
	goto d
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(f)
	l = B + 1
	goto b
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, d, j, q, L, N, g, O, P, Q, o, r, f, k, R int32
	var S, T, s, h, t, u, U, V, v, W, c, e, X, w, Y, p int32
	var Z, x, aa, y, ab, ac, ad, ae, z, af, ag, A, ah, B, ai, C int32
	var aj, ak, D, al, E, am, F, an, ao, G, l, ap, aq, H, ar, I int32
	var as, at, au, J, n int32
	_, _ = ap, at
	i = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	if l0 == i {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j&32 != 0 {
		goto j
	}
	if j&64 == 0 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	g = Fn4508(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = P
	r = i
	f = Q
	k = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J&64 != 0 {
		n = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J & -97
	n = g
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
g:
	n = 0
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j & -33
	q = 0
	m.StepsLeft = b - 1
	Fn10345(m, q, 2, 8447165, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		n = i
		goto f
	}
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j | 32
	goto l
b:
	o = o - 1
	r = h
	f = u
	k = t
	goto m
h:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = T
	h = S
	t = k
	u = f + 24
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 0 {
		goto b
	}
	if h == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	v = Fn8750(m, h+16, V, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	c = v
r:
	e = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch X - 1 {
	case 0, 1, 2, 3, 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	default:
	case 9:
		goto w
	}
	if c == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	F = 0
	m.StepsLeft = b - 1
	Fn10345(m, F, 2, 8579586, F)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
o:
	s = k
	h = r
	t = k + 1
	u = f + 16
	goto p
q:
	c = 0
	goto r
y:
	m.StepsLeft = b - 1
	at = Fn4548(m, g, s, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if c == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ap = Fn4536(m, g, c, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&64 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	if H&128 != 0 {
		goto h
	}
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ao&64 != 0 {
		goto A
	}
	G = 262
B:
	l = G
	goto d
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ak + 8
	goto s
v:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	z = Fn8753(m, ae, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z != 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	if ag != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 10397548
	l = 7
	goto d
t:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = ad
	goto d
u:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	p = Fn8750(m, w+16, Y, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if p != 0 {
		goto z
	}
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	if x&128 == 0 {
		goto i
	}
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	l = 775
	goto d
D:
	if c == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	if A&128 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C&64 == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn4565(m, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
E:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C & -97
	goto G
x:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	G = 6
	goto B
}
func Fn8792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, e, t, u, S, n, T, U, v, V, W, o, w, x, y int32
	var X, z, A, B, C, D, E, F, Y, Z, j, c, k, aa, p, G int32
	var H, I, J, ab, ac, ad, f, ae, af, ag, ah, d, ai, aj, K, L int32
	var ak, al, am, N, an, ao, ap, aq, g, ar, as, O, at, P, au, l int32
	var q, av, r, s, aw, ax, ay, az, i, aA, Q int32
	_ = an
	h = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto h
	}
	n = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 4 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	V = Fn696(m, n, e+8, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	z = n
	A = v
	B = 0
j:
	C = 9
	D = z
	E = B
	F = A
k:
	m.StepsLeft = b - 1
	Fn672(m, C, F, 0, E, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	k = Fn8721(m, j, 2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	G = 0
	H = 1
	I = p + H
	if base.B2i32(47 <= uint32(I))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(136339844497535))>>(uint(base.I64_extend_i32_u(I))%64)))&H == G) == G {
		goto l
	}
	J = base.B2i32(uint32(p-79) < 3)
m:
	if J != 0 {
		goto n
	}
	if 1114111 < uint32(c) {
		goto c
	}
	if uint32(p-21) <= 4 {
		goto o
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(N)
	an = 12722556
	ao = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, _consts[196])) = N
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(c)
	ap = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(ap)
	aq = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aq)
	m.StepsLeft = b - 1
	g = Fn8749(m, e+12, 4, k, 10888792)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[196]))
	if as == 0 {
		l = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O&64 != 0 {
		l = 0
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	P = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		l = 0
		goto e
	}
	if O&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
q:
	l = 0
e:
	*(*int32)(unsafe.Add(a, _consts[196])) = ao
	q = l
r:
	if q != 0 {
		i = q
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	j = Z
	goto b
h:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		C = u
		D = h
		E = h
		F = h
		goto k
	}
a:
	m.StepsLeft = b
	return
f:
	if t == 1 {
		j = h
		goto b
	}
	o = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 6 {
		goto s
	}
	if w == 1 {
		j = h
		goto b
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn689(m, o, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto b
	}
	z = o
	A = x
	B = 5
	goto j
i:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aA&64 != 0 {
		goto t
	}
	Q = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto g
v:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	r = 63
	s = 128
	aw = c&r | s
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aw)
	ax = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ax)
	ay = int32(uint32(c)>>6)&r | s
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ay)
	az = int32(uint32(c)>>12)&r | s
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(az)
	i = d
	goto d
l:
	J = 1
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	m.StepsLeft = b - 1
	Fn4474(m, 8529104, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
o:
	if c&2095104 == 55296 {
		goto c
	}
	if uint32(c) <= 127 {
		goto w
	}
	if uint32(c) <= 2047 {
		goto x
	}
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if 65535 < uint32(c) {
		goto v
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3
	K = 63
	L = 128
	ak = c&K | L
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ak)
	al = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	am = int32(uint32(c)>>6)&K | L
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(am)
	i = d
	goto d
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[81])))
	q = ad
	goto r
x:
	m.StepsLeft = b - 1
	f = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ag = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ag)
	ah = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ah)
	i = f
	goto d
p:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto q
t:
	Q = 6
	goto u
}
func Fn8854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, d, B, C, D, E, F, o, G, e, H, I, J, K, p int32
	var j, L, N, O, P, Q, k, q, R, g, l, r, S, T, U, s int32
	var t, u, v, f, V, W, X, Y, Z, w, aa, ab, ac, ad, h, ae int32
	var af, ag, ah, ai, aj, x, ak, y, i, al, am, z, n, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE int64
	_ = aC
	A = m.G0
	c = A - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	C = Fn709(m, B, 8461380, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d-28))))
	if F != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	m.StepsLeft = b - 1
	H = Fn1887(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if K != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + 2
	p = c + 32
	m.StepsLeft = b - 1
	j = Fn1893(m, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	O = Fn1894(m, j, c+36, e+N, p)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 4 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = k - 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 59 {
		goto b
	}
	g = d - 56
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	if l&16777216 != 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = s - 67
	if int32(1)<<(uint(t)%32)&1073745921 != 0 {
		goto g
	}
	u = 0
h:
	if base.B2i32(u == 0)&base.B2i32(s != 114) != 0 {
		goto b
	}
	v = c + 32
	m.StepsLeft = b - 1
	f = Fn1893(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	X = Fn1894(m, f, c+36, e+W, v)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if 1 < uint32((Z-7)&255) {
		goto b
	}
	w = d - 32
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aa&-16842752 | l&65535
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 7 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn8836(m, l0+16, g, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != 59 {
		goto b
	}
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	i = y
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if am != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + 2
	z = c + 32
	m.StepsLeft = b - 1
	n = Fn1893(m, z)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ap = Fn1894(m, n, c+36, e+ao, z)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ar != 7 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn717(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn1888(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8581254, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
b:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn1888(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = az - aA
	aB = *(*int32)(unsafe.Add(a, _consts[197]))
	m.StepsLeft = b - 1
	aC = Fn527(m, aB, 0, 8447737, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
f:
	r = d - 32
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S&-16842752 | l&16842751
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-48))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = U
	goto j
g:
	u = base.B2i32(uint32(t) <= 30)
	goto h
i:
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(d-52))) = aE
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ae) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-48))) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai - 1
	goto d
}
func Fn8914(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, av, b, K, d, aw, ax, L, ay, N, az, n, o, aA, aB, O int32
	var aC, aD, e, aE, aF, P, Q, f, p, R, q, aG, r, aH, aI, S int32
	var aJ, s, T, U, V, W, g, t, X, u, aK, v, aL, aM, Y, aN int32
	var w, Z, aa, ab, h, aO, aP, ac, i, x, ad, y, aQ, z, aR, aS int32
	var ae, aT, af, ag, A, ah, ai, j, B, aj, C, aU, D, aV, aW, ak int32
	var aX, al, am, E, an, k, aY, aZ, ao, l, F, ap, G, a0, H, a1 int32
	var a2, aq, a3, ar, as, I, at, au, a4, a5 int32
	_, _, _, _, _, _, _ = aw, aE, aH, aL, aR, aV, a1
	J = 0
	av = m.G0
	b = av - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = c - 1
	aw = Fn5011(m, b+24, d, J)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = d
	n = J
	o = 24
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aB + o
	aC = *(*int32)(unsafe.Add(a, uint32(O-16)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	e = 0
	m.StepsLeft = c - 1
	aE = Fn114(m, aC, aD, e, 8403985, 7, b+8, e, e, e)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aA <= n {
		goto g
	}
	switch P {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto j
	}
	v = g
k:
	m.StepsLeft = c - 1
	aL = Fn5011(m, b+24, v, 0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = v
	Z = Y
	aa = aN
l:
	if g == 0 {
		h = w
		goto b
	}
	ab = 16
	base.MemoryCopy(m, Z+aa+ab, W+ab, g)
	h = w
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = h
	m.StepsLeft = c - 1
	Fn4647(m, b+8)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	n = n + 1
	o = o + 40
	goto f
a:
	m.StepsLeft = c
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = 16
	base.MemoryCopy(m, L+ay+N, K+N, d)
	goto e
g:
	switch P {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 0 {
		goto o
	}
	D = j
p:
	m.StepsLeft = c - 1
	aV = Fn5011(m, b+24, D, 0)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = aX
	E = D
q:
	if j == 0 {
		k = E
		goto c
	}
	an = 16
	base.MemoryCopy(m, al+am+an, ai+an, j)
	k = E
c:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = k
	m.StepsLeft = c - 1
	Fn4647(m, b+8)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		goto r
	}
	H = l
s:
	m.StepsLeft = c - 1
	a1 = Fn5011(m, b+24, H, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = a3
	I = H
t:
	if l != 0 {
		goto u
	}
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(au+I)+16)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = I
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.G0 = b + 32
	m.StepsLeft = c
	return a5
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto w
	}
	r = f
x:
	m.StepsLeft = c - 1
	aH = Fn5011(m, b+24, r, 0)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = r
	T = S
	U = aJ
y:
	if f == 0 {
		h = s
		goto b
	}
	V = 16
	base.MemoryCopy(m, T+U+V, Q+V, f)
	h = s
	goto b
w:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = R + f
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(aG) {
		s = q
		T = p
		U = R
		goto y
	}
	r = q
	goto x
j:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = X + g
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) < uint32(aK) {
		w = u
		Z = t
		aa = X
		goto l
	}
	v = u
	goto k
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x != 0 {
		goto z
	}
	z = i
A:
	m.StepsLeft = c - 1
	aR = Fn5011(m, b+24, z, 0)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae
	ag = aT
	A = z
B:
	if i == 0 {
		k = A
		goto c
	}
	ah = 16
	base.MemoryCopy(m, af+ag+ah, ac+ah, i)
	k = A
	goto c
z:
	ad = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ad + i
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(y) < uint32(aQ) {
		af = x
		ag = ad
		A = y
		goto B
	}
	z = y
	goto A
o:
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aj + j
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(C) < uint32(aU) {
		al = B
		am = aj
		E = C
		goto q
	}
	D = C
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = ap + l
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(G) < uint32(a0) {
		ar = F
		as = ap
		I = G
		goto t
	}
	H = G
	goto s
u:
	at = 16
	base.MemoryCopy(m, ar+as+at, ao+at, l)
	goto v
}
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.StepsLeft
	b := m.M
	var f, p, G, H, I, a, c, J, q, r, s, K, t, u, L, N int32
	var v, O, w, P, j, k, l, Q, x, y, h, o, R, S, T, U int32
	var V, z, A, n, B, C, D, W, E, F, X, g, d, e int32
	_ = Q
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch p - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
e:
	a = f
c:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(c) <= 91 {
		goto k
	}
	if uint32(c) <= 236 {
		goto l
	}
	if uint32(c) <= 240 {
		goto m
	}
	if uint32(c) < 244 {
		goto n
	}
	t = 7
	u = 8470250
	if c != 244 {
		d = t
		e = u
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if -112 <= L {
		d = t
		e = u
		goto a
	}
g:
	W = int32(*(*int8)(unsafe.Add(b, uint32(a)+2)))
	if -64 <= W {
		goto b
	}
	E = 2
o:
	F = E + a
	X = int32(*(*int8)(unsafe.Add(b, uint32(F)+1)))
	if -64 <= X {
		goto b
	}
	g = F + 1
d:
	a = g + 1
	goto c
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	m.StepsLeft = i
	return d
j:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if H != 46 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	if I != 46 {
		goto e
	}
	d = 3
	e = 8566752
	goto a
i:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if G != 46 {
		goto e
	}
	d = 4
	e = 8566724
	goto a
p:
	d = 7
	e = 8470250
	goto a
b:
	goto p
f:
	E = 1
	goto o
q:
	z = 4
	A = 8566724
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if n == 0 {
		d = z
		e = A
		goto a
	}
	if uint32(n) < 46 {
		a = h
		goto c
	}
	if n != 46 {
		goto r
	}
	B = 3
	C = 8566752
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if D == 47 {
		d = B
		e = C
		goto a
	}
	if D != 0 {
		a = h
		goto c
	}
	d = B
	e = C
	goto a
n:
	V = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if -64 <= V {
		goto b
	}
	goto g
s:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if 48 <= uint32((U+112)&255) {
		goto b
	}
	goto g
t:
	T = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if -96 <= T {
		goto b
	}
	goto f
h:
	S = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if -64 <= S {
		goto b
	}
	goto f
u:
	R = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if -64 <= R {
		goto b
	}
	g = a + 1
	goto d
v:
	h = a + 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32(o) < 46 {
		a = h
		goto c
	}
	if o == 46 {
		goto q
	}
	if 48 <= uint32(o) {
		a = h
		goto c
	}
	d = 2
	e = 8519996
	goto a
w:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if N == 47 {
		goto x
	}
	j = f
	k = p
y:
	l = 1
	Q = base.B2i32(a+l+(j^-1) == k)
	if a+l+(j^-1) == k {
		goto z
	}
	x = 7
A:
	if a+l+(j^-1) == k {
		goto B
	}
	y = 8470250
C:
	d = x
	e = y
	goto a
k:
	if uint32(c) <= 41 {
		goto D
	}
	if uint32(c) <= 47 {
		goto E
	}
	if c != 63 {
		g = a
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if J == 47 {
		goto F
	}
	r = f
G:
	*(*int32)(unsafe.Add(b, uint32(l1))) = a + 1 + (r ^ -1)
	s = 0
	d = s
	e = s
	goto a
D:
	if uint32(c) <= 12 {
		goto H
	}
	if uint32(c) < 26 {
		goto b
	}
	g = a
	goto d
H:
	if c == 0 {
		goto w
	}
	goto b
E:
	if c == 47 {
		goto v
	}
	if c != 42 {
		g = a
		goto d
	}
	d = 6
	e = 8475931
	goto a
F:
	q = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	r = q
	goto G
l:
	if uint32(c) <= 193 {
		goto I
	}
	if uint32(c) < 224 {
		goto u
	}
	if c != 224 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if K&224 != 160 {
		goto b
	}
	goto f
I:
	if c == 92 {
		goto J
	}
	if base.I32_extend8_s(c) < 0 {
		goto b
	}
	g = a
	goto d
J:
	d = 5
	e = 8519985
	goto a
m:
	switch c - 237 {
	case 0:
		goto t
	default:
		goto h
	case 3:
		goto s
	}
x:
	v = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f + v
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = O - v
	*(*int32)(unsafe.Add(b, uint32(l1))) = w
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = P
	k = w
	goto y
z:
	x = l
	goto A
B:
	y = 0
	goto C
r:
	if 48 <= uint32(n) {
		a = h
		goto c
	}
	d = z
	e = A
	goto a
}
func Fn9374(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, f, aE, aF, S, T, s, t, aG, aH, U, k, u, V, W int32
	var X, v, n, w, o, x, Y, aI, aJ, y, Z, aa, ab, z, A, aK int32
	var aL, aM, ac, aN, ad, ae, h, af, B, C, D, ag, ah, ai, E, aj int32
	var F, p, aO, ak, aP, aQ, l, g, aR, aS, aT, G, al, aU, aV, aW int32
	var am, d, an, H, aX, c, aY, aZ, a0, a1, ao, a2, a3, I, a4, a5 int32
	var a6, ap, a7, a8, a9, aq, ar, ba, bb, J, K, bc, as, L, at, q int32
	var r, bd, au, be, bf, av, N, aw, O, ax, P, bg, bh, bi, ay, bj int32
	var bk, bl, az, bm, bn, aA, bo, i, aB, bp, bq, br, bs, bt, bu, aC int32
	var bv, bw, bx, by, bz, bA, bB, Q, R, bC, e int32
	_, _ = ba, br
	j = 0
	aD = m.G0
	f = aD - 32
	m.G0 = f
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if base.B2i32(aE != j) == 0 {
		e = j
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[198]))
	if aF == 0 {
		e = j
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[199]))
	if S != 0 {
		goto q
	}
	T = 12716208
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	if s == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto t
	}
u:
	T = s + 32
	goto r
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
d:
	if k == 0 {
		e = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(u) < 7 {
		e = j
		goto a
	}
	V = k + 16
	W = 8682340
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if X != 0 {
		goto v
	}
	ab = W
w:
	z = ab
	A = 0
e:
	m.StepsLeft = b - 1
	aK = Fn10497(m, A)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	aM = Fn10497(m, aL)
	a = m.M
	b = m.StepsLeft
	ac = aK - aM
	aN = *(*int32)(unsafe.Add(a, _consts[200]))
	ad = 0
	if ac|base.B2i32(aN == ad) == ad {
		goto x
	}
	if ac != 0 {
		e = j
		goto a
	}
f:
	l = 0
	m.StepsLeft = b - 1
	g = Fn9564(m, V, u, l, 1, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if g == 0 {
		e = l
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aS != 46 {
		i = g
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = 0
	m.StepsLeft = b - 1
	al = Fn9375(m, g+16, aT, G, G, G)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if al != 0 {
		d = g
		an = al
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aV&64 != 0 {
		e = l
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	am = aW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		e = l
		goto a
	}
	Q = g
	R = l
h:
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	e = R
	goto a
q:
	U = S
y:
	k = U
	goto d
z:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+104))
	U = aH
	goto y
s:
	k = 0
	goto d
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aG != 1 {
		goto z
	}
	goto u
c:
	aB = *(*int32)(unsafe.Add(a, _consts[201]))
	m.StepsLeft = b - 1
	bp = Fn10596(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	bq = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b - 1
	br = Fn4445(m, f+28, bp+4097, 8454713, f)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bt&64 != 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = bu - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
i:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	by = Fn1425(m, l0+16, bw, bx)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	Fn4930(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	e = by
	goto a
g:
	H = an + 36
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c = Fn9562(m, l0+16, aX, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aZ == 47 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto B
	}
	J = ar
C:
	K = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	as = *(*int32)(unsafe.Add(a, uint32(K+(bc|J)<<2)))
	if as == -1 {
		goto j
	}
	L = as + K
	at = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if at == c {
		O = L
		goto k
	}
	q = L
	r = at
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(bd != J) != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != be {
		goto l
	}
	m.StepsLeft = b - 1
	bf = Fn10583(m, r+16, c+16, au)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		O = q
		goto k
	}
l:
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if av == -1 {
		goto j
	}
	N = av + K
	aw = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aw != c {
		q = N
		r = aw
		goto D
	}
	O = N
k:
	ax = O
E:
	if ax == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	m.StepsLeft = b - 1
	P = Fn4447(m, 0, 8619901, f+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bh&64 != 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bi - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
n:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bk&64 != 0 {
		e = P
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	az = bl - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az == 0 {
		Q = d
		R = P
		goto h
	}
	e = P
	goto a
v:
	v = k + 17
	n = W
	w = 6
	o = X
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Y = 0
	if base.B2i32(x == Y)|base.B2i32(w == Y) != 0 {
		z = n
		A = o
		goto e
	}
	if o != x {
		goto G
	}
H:
	y = 1
	Z = n + y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aa != 0 {
		v = v + y
		n = Z
		w = w - y
		o = aa
		goto F
	}
	ab = Z
	goto w
G:
	m.StepsLeft = b - 1
	aI = Fn10497(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn10497(m, x)
	a = m.M
	b = m.StepsLeft
	if aI != aJ {
		z = n
		A = o
		goto e
	}
	goto H
x:
	ae = *(*int32)(unsafe.Add(a, _consts[202]))
	h = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(u-7) < uint32(h) {
		goto f
	}
	af = ae + 16
	B = 0
	if h == B {
		F = B
		goto o
	}
	C = k + 23
	D = af
	ag = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ah == ai {
		goto J
	}
	F = ah - ai
o:
	if F != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ak = p + 16
	if h != 0 {
		goto K
	}
L:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+h))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, _consts[200]))
	d = p
	an = aQ
	goto g
J:
	E = 1
	aj = ag - E
	if aj != 0 {
		C = C + E
		D = D + E
		ag = aj
		goto I
	}
	F = B
	goto o
b:
	m.StepsLeft = b
	return 0
K:
	base.MemoryCopy(m, ak, af, h)
	goto L
m:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bm&64 != 0 {
		i = d
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bn - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		i = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	i = d
	goto c
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	a1 = Fn4501(m, H, c+17, a0-1)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto m
	}
	ao = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	I = Fn4499(m, 8682340, 7, d+ao, a2, c+ao, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a5&64 != 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
p:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a8&64 != 0 {
		e = I
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		Q = d
		R = I
		goto h
	}
	e = I
	goto a
B:
	m.StepsLeft = b - 1
	ba = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bb
	goto C
j:
	ax = 0
	goto E
}
func Fn9510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, U, V, r, W, X, d, f, Y, s, Z, aa, j, ab, t int32
	var ac, ad, g, ae, af, ag, ah, u, ai, aj, ak, v, al, am, an, ao int32
	var w, ap, aq, ar, as, x, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, y, aE, e, z, aF, aG, k, l, aH, A, n, B, h, i, aI int32
	var C, aJ, aK, D, o, E, p, F, q, aL, G, H, I, J, aM, aN int32
	var K, aO, aP, aQ, aR, aS, aT, aU, aV, aW, L, aX, N, aY, aZ, O int32
	var a0, P, a1, Q, a2, a3, a4, a5, a6, a7, R, a8, a9, ba, bb, bc int32
	var bd, S, be, bf int32
	_, _, _, _, _, _, _, _, _, _, _, _ = Z, ac, ai, al, ap, at, aB, aF, aT, a6, a9, be
	T = m.G0
	c = T - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(r)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	d = r - X
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto j
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+106)))
	if j&8 != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&61440 == 0 {
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	if ae != 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+236)))
	if ag&128 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[204]))
	u = 0
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, u, 8434958, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	Y = *(*int32)(unsafe.Add(a, _consts[204]))
	s = 0
	m.StepsLeft = b - 1
	Z = Fn527(m, Y, s, 8425037, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
k:
	ab = *(*int32)(unsafe.Add(a, _consts[204]))
	t = 0
	m.StepsLeft = b - 1
	ac = Fn527(m, ab, t, 8493653, t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	if j&4 != 0 {
		goto m
	}
	if g&4096 == 0 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
	if an&1 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[204]))
	w = 0
	m.StepsLeft = b - 1
	ap = Fn527(m, ao, w, 8594042, w)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, _consts[204]))
	v = 0
	m.StepsLeft = b - 1
	al = Fn527(m, ak, v, 8555837, v)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
d:
	if g&8192 == 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if ar&1 != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[204]))
	x = 0
	m.StepsLeft = b - 1
	at = Fn527(m, as, x, 8594181, x)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
e:
	if j&256 != 0 {
		goto n
	}
	G = f
	H = g
o:
	I = H & 61440
	if I != 4096 {
		goto p
	}
	J = 8479315
q:
	m.StepsLeft = b - 1
	aM = Fn9382(m, G, c+44, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aX
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aY & -61441
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+236)))
	P = 2
	a1 = a0 | P
	*(*uint16)(unsafe.Add(a, uint32(O)+236)) = uint16(a1)
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+106)))
	a3 = a2 | P
	*(*uint16)(unsafe.Add(a, uint32(Q)+106)) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	m.StepsLeft = b - 1
	a6 = Fn9547(m, a5, c+44)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if R != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	av = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	m.StepsLeft = b - 1
	aw = Fn9380(m, c+44)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = aD + 36
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 0 {
		goto u
	}
	k = z
v:
	l = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l+(aH|k)<<2)))
	if A == -1 {
		goto f
	}
	n = A + l
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B == e {
		p = n
		goto g
	}
	h = n
	i = B
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(aI != k) != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C != aJ {
		goto h
	}
	m.StepsLeft = b - 1
	aK = Fn10583(m, i+16, e+16, C)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		p = h
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == -1 {
		goto f
	}
	o = D + l
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if E != e {
		h = o
		i = E
		goto w
	}
	p = o
g:
	F = p
x:
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	G = q
	H = aL
	goto o
t:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[207]))
	m.StepsLeft = b - 1
	aB = Fn527(m, aA, 0, 8539552, c+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	aF = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = aG
	goto v
f:
	F = 0
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, _consts[204]))
	S = 0
	m.StepsLeft = b - 1
	be = Fn527(m, bd, S, 8546711, S)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
p:
	if I != 8192 {
		goto y
	}
	J = 8672474
	goto q
r:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	aT = Fn527(m, aS, 0, 8460404, c+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4930(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	a8 = *(*int32)(unsafe.Add(a, _consts[207]))
	m.StepsLeft = b - 1
	a9 = Fn527(m, a8, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4930(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, d, U, y, V, l, W, X, Y, Z, aa, z, A, n, o int32
	var p, q, ab, ac, B, C, r, ad, ae, af, ag, g, D, ah, ai, s int32
	var t, aj, E, u, F, i, j, ak, G, al, am, H, v, I, w, x int32
	var J, an, ao, K, ap, h, aq, ar, as, at, L, au, av, N, aw, ax int32
	var ay, O, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var e, P, k, aN, aO, aP, aQ, aR, aS, aT, aU, Q, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, R, a3, a4, a5, a6, S, a7, f int32
	_, _, _, _ = ag, ah, aT, a1
	T = m.G0
	c = T - 96
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn9521(m, l0, l3, l1, 8608286, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if X != 0 {
		goto l
	}
c:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 61, 8713001, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
k:
	y = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 24, 8592460, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = y
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa == 4 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 44, 8712822, c+80)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = 0
	goto b
o:
	m.StepsLeft = b - 1
	Fn9559(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 12724104
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D == 0 {
		goto p
	}
	s = D
q:
	t = *(*int32)(unsafe.Add(a, _consts[208]))
	aj = *(*int32)(unsafe.Add(a, _consts[209]))
	E = *(*int32)(unsafe.Add(a, uint32(t+(aj|s)<<2)))
	if E == -1 {
		goto d
	}
	u = E + t
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F == g {
		w = u
		goto e
	}
	i = u
	j = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ak != s) != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G != al {
		goto f
	}
	m.StepsLeft = b - 1
	am = Fn10583(m, j+16, g+16, G)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		w = i
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H == -1 {
		goto d
	}
	v = H + t
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I != g {
		i = v
		j = I
		goto r
	}
	w = v
e:
	x = w
s:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	if x != 0 {
		goto t
	}
	if J&1 != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	h = Fn4988(m, K+17, ap-1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	L = 1
	m.StepsLeft = b - 1
	au = Fn9377(m, c+88, ar, h, at-L, 8477598, 0, c+92, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if 2 <= aE {
		goto v
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if 1 < aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if aO != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9546(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	m.StepsLeft = b - 1
	aT = Fn4559(m, aQ+36, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+176))
	*(*int32)(unsafe.Add(a, uint32(Q)+176)) = aV - 1
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
w:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+236)))
	if a0&16 == 0 {
		goto x
	}
y:
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if R == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 24, 8461360, c - -64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4930(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = 1
	goto b
m:
	z = l + 16
	A = 8476768
	if z == A {
		goto A
	}
	n = z
	o = A
	p = 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto C
	}
	q = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[84]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[84]))))
	if B == C {
		n = n + q
		o = o + q
		p = p - q
		goto B
	}
	r = B - C
j:
	if r == 0 {
		goto o
	}
	goto n
A:
	r = 0
	goto j
C:
	r = 0
	goto j
p:
	m.StepsLeft = b - 1
	ah = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = ai
	goto q
d:
	x = 0
	goto s
g:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 37, 8394369, S)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = S
	goto b
t:
	if J&1 == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+236)))
	if ao&128 != 0 {
		goto h
	}
	goto g
u:
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if N != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	O = 16
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, O, 8405582, c+O)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 24, 8459385, c+32)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4930(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto E
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 24, 8514398, c+48)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn9545(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = 0
	goto b
i:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(k)+106)))
	aY = aX | 4
	*(*uint16)(unsafe.Add(a, uint32(k)+106)) = uint16(aY)
	m.StepsLeft = b - 1
	Fn9545(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	a1 = Fn9547(m, P, c+92)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto y
z:
	f = 1
	goto b
}
func Fn10096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a6, h, ar, y, a7, K, a8, as, at, i, au, L, z, av, d int32
	var aw, ax, N, a9, ba, p, ay, bb, bc, bd, q, l, az, O, aA, be int32
	var P, bf, bg, aB, bh, bi, aC, Q, aD, aE, aF, A, R, S, aG, aH int32
	var aI, j, T, bj, U, V, W, aJ, bk, aK, r, X, bl, Y, Z, aa int32
	var aL, bm, aM, s, ab, bn, B, aN, bo, aO, bp, aP, bq, C, br, n int32
	var o, bs, ac, bt, ad, ae, af, aQ, bu, aR, t, ag, bv, D, aS, bw int32
	var aT, bx, aU, by, E, bz, ah, bA, aV, ai, aW, u, bB, aX, aj, ak int32
	var aY, bC, aZ, F, bD, bE, bF, al, G, a0, bG, f, g, am, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, v, bP, an, a1, bQ, bR, k, bS, bT, bU int32
	var bV, bW, bX, bY, ao, w, H, bZ, b0, x, b1, a2, ap, aq, a3, b2 int32
	var a4, I, c, b3, a5, b4, J int32
	e = 0
	a6 = m.G0
	h = a6 - 16
	m.G0 = h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch ar - 4 {
	case 0, 2:
		i = l1
		au = ar
		L = l1 + 8
		z = e
		av = e
		goto w
	default:
	}
	m.StepsLeft = b - 1
	y = Fn4668(m, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	if y == 0 {
		J = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	K = 6
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	as = int32(uint32(a8&64) >> (uint(K) % 32))
	if as != 0 {
		goto x
	}
	at = 262
y:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	i = h
	au = K
	L = h + 8
	z = y
	av = as
w:
	d = l0 - 72
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 0 {
		goto z
	}
A:
	N = 0
	m.StepsLeft = b - 1
	Fn4470(m, N, 8576524, N)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	p = N
	ay = ba
B:
	if ay&255 != 4 {
		q = l3
		l = p
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	switch bb - 2 {
	case 0:
		goto C
	case 1:
		q = l3
		l = p
		goto i
	default:
	}
	q = 0
	l = p
i:
	az = 1
	O = l0 - 56
	aA = l0 - 44
	be = *(*int32)(unsafe.Add(a, uint32(aA)))
	switch be - 2 {
	case 0:
		aC = q
		Q = l
		aD = 0
		aE = az
		goto n
	case 1:
		goto D
	default:
	}
	m.StepsLeft = b - 1
	P = Fn10029(m, d, l)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	if P == 0 {
		c = e
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)+44))
	aF = q
	A = P
	R = bg
	S = az
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == 1 {
		goto F
	}
	if aG == 4 {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	k = bQ
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bS != 1 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bV = Fn10030(m, k, bT, bU)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	bX = Fn5025(m, bW, bR+16)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto o
	}
p:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+24))
	k = bY
	goto H
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return J
c:
	m.StepsLeft = b
	return 0
x:
	at = K
	goto y
z:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		p = ax
		ay = au
		goto B
	}
	goto A
C:
	m.StepsLeft = b - 1
	bc = Fn10029(m, d, p)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	q = 0
	l = bc
	goto i
a:
	if av|base.B2i32(i != h) != 0 {
		J = c
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		J = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	J = c
	goto d
n:
	if Q == 0 {
		c = e
		goto a
	}
	aF = aC
	A = Q
	R = aD
	S = aE
	goto E
D:
	m.StepsLeft = b - 1
	aB = Fn10029(m, d, l)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	aC = 1
	Q = aB
	aD = aB
	aE = base.B2i32(bi == 0)
	goto n
b:
	c = 0
	goto a
F:
	aH = l0 - 48
	aI = l0 - 52
	if aG != 4 {
		goto I
	}
	n = 0
	o = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		c = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if bs < n {
		c = e
		goto a
	}
	if S == 0 {
		goto K
	}
L:
	ag = *(*int32)(unsafe.Add(a, uint32(aI)))
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ag == 0 {
		goto M
	}
	if D == 0 {
		goto N
	}
O:
	if bv != 0 {
		goto P
	}
	aT = 8
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(D+aT)))
	if ag != 0 {
		goto R
	}
	aU = 0
S:
	m.StepsLeft = b - 1
	by = Fn5025(m, bx, aU)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		E = 1
		goto j
	}
N:
	E = 0
j:
	if E == 0 {
		ah = n
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == bz {
		aV = o
		goto r
	}
	ah = n + 1
q:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	n = ah
	o = bA
	goto J
r:
	ai = 1
	if l2 != ai {
		c = ai
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if aW == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	if u == 0 {
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bB == 0 {
		goto b
	}
	aX = 8680755
	if u == aX {
		goto T
	}
	if u == 0 {
		goto U
	}
	aj = u
	ak = aX
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aY != bC {
		goto W
	}
	aZ = 1
	if aY != 0 {
		aj = aj + aZ
		ak = ak + aZ
		goto V
	}
	F = 1
k:
	if F != 0 {
		goto b
	}
	c = ai
	goto a
I:
	j = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		c = e
		goto a
	}
	if S == 0 {
		goto Y
	}
Z:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = bl + 16
	if X == Y {
		goto aa
	}
	if X == 0 {
		goto ab
	}
	if Y == 0 {
		goto ac
	}
	Z = X
	aa = Y
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aL != bm {
		goto ae
	}
	aM = 1
	if aL != 0 {
		Z = Z + aM
		aa = aa + aM
		goto ad
	}
	s = 1
e:
	if s == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aI)))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ab == 0 {
		goto af
	}
	if B == 0 {
		goto ag
	}
ah:
	if bn != 0 {
		goto ai
	}
	aO = 8
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(B+aO)))
	if ab != 0 {
		goto ak
	}
	aP = 0
al:
	m.StepsLeft = b - 1
	bq = Fn5025(m, bp, aP)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		C = 1
		goto l
	}
ag:
	C = 0
l:
	if C != 0 {
		aV = j
		goto r
	}
s:
	br = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = br
	goto X
Y:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	U = bj + 16
	if T == U {
		goto am
	}
	if T == 0 {
		goto an
	}
	if U == 0 {
		goto ao
	}
	V = T
	W = U
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aJ != bk {
		goto aq
	}
	aK = 1
	if aJ != 0 {
		V = V + aK
		W = W + aK
		goto ap
	}
	r = 1
f:
	if r == 0 {
		goto s
	}
	goto Z
am:
	r = 1
	goto f
an:
	r = 0
	goto f
ao:
	r = 0
	goto f
aq:
	r = 0
	goto f
aa:
	s = 1
	goto e
ab:
	s = 0
	goto e
ac:
	s = 0
	goto e
ae:
	s = 0
	goto e
af:
	aN = 1
	if B == 0 {
		C = aN
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bo != 0 {
		goto ah
	}
	C = aN
	goto l
ai:
	aO = 12
	goto aj
ak:
	aP = ab + 16
	goto al
K:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	ad = bt + 16
	if ac == ad {
		goto ar
	}
	if ac == 0 {
		goto as
	}
	if ad == 0 {
		goto at
	}
	ae = ac
	af = ad
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aQ != bu {
		goto av
	}
	aR = 1
	if aQ != 0 {
		ae = ae + aR
		af = af + aR
		goto au
	}
	t = 1
g:
	if t == 0 {
		ah = n
		goto q
	}
	goto L
ar:
	t = 1
	goto g
as:
	t = 0
	goto g
at:
	t = 0
	goto g
av:
	t = 0
	goto g
M:
	aS = 1
	if D == 0 {
		E = aS
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bw != 0 {
		goto O
	}
	E = aS
	goto j
P:
	aT = 12
	goto Q
R:
	aU = ag + 16
	goto S
T:
	F = 1
	goto k
U:
	F = 0
	goto k
W:
	F = 0
	goto k
t:
	if ao == 0 {
		c = e
		goto a
	}
	w = 1
	if l2 != w {
		c = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if H == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bZ != 3 {
		c = w
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if b0 != 0 {
		c = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if x == 0 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b1 == 0 {
		goto b
	}
	a2 = 8680755
	if x == a2 {
		goto aw
	}
	if x == 0 {
		goto ax
	}
	ap = x
	aq = a2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a3 != b2 {
		goto az
	}
	a4 = 1
	if a3 != 0 {
		ap = ap + a4
		aq = aq + a4
		goto ay
	}
	I = 1
m:
	if I == 0 {
		c = w
		goto a
	}
	goto b
G:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bD == 2 {
		goto aA
	}
	al = A
aB:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bG != 0 {
		goto aC
	}
	if G != 0 {
		a1 = a0
		goto aD
	}
	an = al
u:
	a1 = an
aD:
	ao = a1
	goto t
aA:
	m.StepsLeft = b - 1
	bE = Fn10029(m, d, A)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	al = bE
	goto aB
aC:
	f = al
	g = a0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 0
	if base.B2i32(f == am)|base.B2i32(base.B2i32(G < am)|base.B2i32(g <= G) == am) != 0 {
		an = f
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bH != 1 {
		v = g
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bK = Fn10030(m, f, bI, bJ)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		v = g
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	switch bL - 1 {
	case 0:
		goto aF
	case 1:
		goto v
	default:
		v = g
	}
h:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f = bP
	g = v
	goto aE
v:
	if G == g {
		goto aG
	}
	v = g + 1
	goto h
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	bO = Fn5025(m, bM, bN+16)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		v = g
		goto h
	}
	goto v
aG:
	an = f
	goto u
aH:
	ao = k
	goto t
o:
	goto aH
aw:
	I = 1
	goto m
ax:
	I = 0
	goto m
az:
	I = 0
	goto m
}
func Fn10472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, c, aZ, a0, d, ad, a1, a2, ae, a3, a4, af, a5, a6, ag, a7 int32
	var a8, ah, a9, ai, ba, aj, ak, bb, bc, bd, al, be, bf, bg, bh, bi int32
	var bj, bk, bl, y, l, bm, bn, g, z, bo, A, B, am, bp, an, ao int32
	var ap, C, D, bq, E, aq, F, G, ar, br, p, H, as, at, n, h int32
	var I, o, bs, bt, i, J, bu, K, L, au, bv, av, aw, ax, N, O int32
	var bw, P, ay, Q, R, az, bx, j, by, aA, aB, S, T, aC, aD, aE int32
	var q, U, V, bz, aF, e, bA, bB, aG, aH, W, aI, aJ, X, aK, aL int32
	var aM, Y, aN, f, k, r, aO, aP, aQ, Z, aR, aS, aa, s, aT, ab int32
	var t, u, ac, aU, aV, aW, aX, bC, bD, bE, bF, bG, bH, v int32
	var bI, bJ, w, x int64
	_, _, _, _, _ = be, bj, bm, bs, by
	aY = m.G0
	c = aY - 208
	m.G0 = c
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 5
	v = 0
c:
	m.G0 = c + 208
	m.StepsLeft = b
	return v
e:
	*(*int32)(unsafe.Add(a, _consts[43])) = 51
	v = 0
	goto c
l:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	m.StepsLeft = b - 1
	bG = Fn10564(m, l2, l3, 8603206, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	if uint32(bG) < uint32(l3) {
		v = l2
		goto c
	}
	goto e
m:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	d = 8
	ad = aZ | a0<<(uint(d)%32)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ae = a1 | a2<<(uint(d)%32)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	af = a3 | a4<<(uint(d)%32)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ag = a5 | a6<<(uint(d)%32)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ah = a7 | a8<<(uint(d)%32)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ai = l1 + d
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = a9 | ba<<(uint(d)%32)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	if base.B2i32(bI|(bJ^4294901760) == 0) == 0 {
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+44))) = bg
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+36))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	m.StepsLeft = b - 1
	bj = Fn10564(m, c+96, 100, 8603188, c+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
o:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if bl == 0 {
		goto d
	}
	y = 2
	l = c + 96
	bm = 8678543
	bn = m.G0
	g = bn - 32
	w = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = w
	z = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
	if z == 0 {
		goto p
	}
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	if bo != 0 {
		goto q
	}
	G = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = G + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+G))))
	if br == z {
		G = ar
		goto r
	}
	p = ar - 1
g:
	if p <= 2 {
		goto s
	}
	H = p
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	if as == 0 {
		goto u
	}
	at = as
	n = y
	h = H
	I = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at&255 == 58 {
		goto w
	}
	S = h
	T = I
x:
	aC = n + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+96+n))))
	if aD != 0 {
		at = aD
		n = aC
		h = S
		I = T
		goto v
	}
	aE = aC
	q = S
	U = T
y:
	if q < 4 {
		goto d
	}
	V = c + 96 + U
	bz = 14906
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(bz)
	aF = aE - (q + U)
	if aF == 0 {
		goto d
	}
	base.MemoryCopy(m, V+2, V+q, aF)
d:
	e = c + 96
	m.StepsLeft = b - 1
	bA = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	if uint32(l3) <= uint32(bA) {
		goto e
	}
	if (e^l2)&3 != 0 {
		goto z
	}
	if e&3 == 0 {
		f = e
		k = l2
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aG)
	if aG == 0 {
		goto a
	}
	aH = l2 + 1
	W = c + 97
	if W&3 == 0 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	if aI == 0 {
		goto a
	}
	aJ = l2 + 2
	X = c + 98
	if X&3 == 0 {
		goto B
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
	if aK == 0 {
		goto a
	}
	aL = 3
	aM = l2 + aL
	Y = c + 99
	if Y&aL == 0 {
		goto C
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aN)
	if aN == 0 {
		goto a
	}
	f = c + 100
	k = l2 + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = -2139062144
	if (16843008-r|r)&aO != aO {
		ab = f
		t = r
		u = k
		goto h
	}
	aP = f
	aQ = r
	Z = k
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
	aR = 4
	aS = Z + aR
	aa = aP + aR
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = -2139062144
	if (16843008-s|s)&aT == aT {
		aP = aa
		aQ = s
		Z = aS
		goto D
	}
	ab = aa
	t = s
	u = aS
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto a
	}
	ac = ab + 1
	aU = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aX)
	if aX != 0 {
		ac = ac + aV
		aU = aW
		goto E
	}
a:
	v = l2
	goto c
n:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aj
	al = 8
	*(*int32)(unsafe.Add(a, uint32(c+88))) = bd | ak<<(uint(al)%32)
	*(*int32)(unsafe.Add(a, uint32(c+92))) = bb | bc<<(uint(al)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	m.StepsLeft = b - 1
	be = Fn10564(m, c+96, 100, 8399519, c - -64)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		goto o
	}
f:
	m.StepsLeft = b
	return 0
p:
	p = 0
	goto g
q:
	A = 8678544
	B = z
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = g + int32(uint32(B)>>3)&28
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(bp) | int64(an<<(uint(B)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ao != 0 {
		A = A + an
		B = ao
		goto F
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap == 0 {
		F = l
		goto i
	}
	C = l
	D = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(D)>>3)&28)))
	if int32(uint32(bq)>>(uint(D)%32))&1 == 0 {
		F = C
		goto i
	}
	E = C + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aq != 0 {
		C = E
		D = aq
		goto G
	}
	F = E
i:
	p = F - l
	goto g
s:
	H = y
	goto t
u:
	aE = y
	q = H
	U = 0
	goto y
w:
	o = n + c + 95
	bs = 8678543
	bt = m.G0
	i = bt - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(i))) = x
	J = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
	if J == 0 {
		goto H
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	if bu != 0 {
		goto I
	}
	R = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = R + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o+R))))
	if bx == J {
		R = az
		goto J
	}
	j = az - 1
j:
	by = base.B2i32(h < j)
	if h < j {
		goto K
	}
	aA = h
L:
	if h < j {
		goto M
	}
	aB = I
N:
	S = aA
	T = aB
	goto x
H:
	j = 0
	goto j
I:
	K = 8678544
	L = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = i + int32(uint32(L)>>3)&28
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(int64(bv) | int64(av<<(uint(L)%32)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aw != 0 {
		K = K + av
		L = aw
		goto O
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == 0 {
		Q = o
		goto k
	}
	N = o
	O = ax
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(O)>>3)&28)))
	if int32(uint32(bw)>>(uint(O)%32))&1 == 0 {
		Q = N
		goto k
	}
	P = N + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ay != 0 {
		N = P
		O = ay
		goto P
	}
	Q = P
k:
	j = Q - o
	goto j
K:
	aA = j
	goto L
M:
	aB = n - 1
	goto N
z:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ab = e
	t = bB
	u = l2
	goto h
A:
	f = W
	k = aH
	goto b
B:
	f = X
	k = aJ
	goto b
C:
	f = Y
	k = aM
	goto b
}
func Fn10736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, S, g, T, U, x, t, u, e, d, y, n, z int32
	var A, v, B, V, h, o, i, j, p, f, W, C, w, X, Y, q int32
	var Z, D, aa, E, F, ab, ac, ad, G, H, I, ae, af, r, ag, ah int32
	var s, J, K, ai, aj, L, N, k, l, ak, O, al, am int32
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	R = Fn709(m, Q, 8508345, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = c + 24
	u = c + 16
	e = m.G0
	d = e + -64
	m.G0 = d
	y = 0
	base.MemoryFill(m, e+-56, y, int32(56))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 3104
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 3105
	if x == y {
		goto i
	}
	n = x + 1
	if uint32(g) < uint32(n) {
		goto j
	}
	z = n
k:
	if g != 0 {
		goto l
	}
	A = n
m:
	v = l2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	B = Fn2092(m, e+-56, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		s = B
		goto d
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	o = h
	i = A
	j = h
	p = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g-1) < uint32(j) {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4995(m, o, 1, i, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f + j
	C = i - j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	m.StepsLeft = b - 1
	w = Fn2093(m, e+-56, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = C - Y + j
	switch w + 5 {
	case 0:
		goto p
	default:
	case 5:
		goto q
	case 6:
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if w != -3 {
		r = w
		goto c
	}
s:
	if v == 47 {
		goto t
	}
	r = -3
c:
	m.StepsLeft = b - 1
	Fn2095(m, e+-56)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = r
d:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	if uint32(s-3) < 4294967287 {
		goto u
	}
	K = 2 - s
v:
	ai = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8461360, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = -1
w:
	m.G0 = d - -64
	if L != 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	l = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	O = l + 16
	if k != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(al)
	m.StepsLeft = b - 1
	Fn4930(m, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	s = -3
	goto d
j:
	z = g
	goto k
l:
	A = z
	goto m
t:
	m.StepsLeft = b - 1
	Fn2095(m, e+-56)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = -15
	goto n
f:
	m.StepsLeft = b - 1
	Fn4930(m, H)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = I
	goto c
e:
	G = -4
	if o == 0 {
		r = G
		goto c
	}
	H = o
	I = G
	goto f
r:
	m.StepsLeft = b - 1
	F = Fn4979(m, f, q+1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(F+q))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	m.StepsLeft = b - 1
	Fn2095(m, e+-56)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	L = 0
	goto w
g:
	E = 1
	o = f
	i = i + int32(uint32(i)>>3) + E
	j = q
	p = p + E
	goto o
p:
	if uint32(p) <= 98 {
		goto g
	}
	H = f
	I = -5
	goto f
q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) < 99 {
		goto A
	}
	D = 0
B:
	if D != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto s
A:
	D = Z
	goto B
u:
	K = 9
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	base.MemoryCopy(m, O, N, k)
	goto z
}
