package p45

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p39"
	"math"
	"unsafe"
)

func Fn198(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, C, D, E, F, g, i, G, d, H, k, I, l, J, n int32
	var K, o, p, L, q, N, O, P, r, f, Q, s, R, S, T, U int32
	var V, j, W, t, X, Y, Z, h, u, aa, e, ab, v, ac, w, ad int32
	var x, ae, y, z, af, A, ag, ah int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if B&16 != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	g = c + 48
	i = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&134217728 != 0 {
		goto l
	}
	r = q
m:
	if r&2097152 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	s = Q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if U == 1 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if V&8 != 0 {
		goto p
	}
q:
	if l1 == 0 {
		goto r
	}
e:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn3278(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if G == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 26 {
		goto t
	}
	o = d
	p = l
u:
	if p&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	g = g + 16
	i = i - 1
	goto j
s:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
t:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if J&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = K
	goto u
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = P
	goto m
n:
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b
	return
p:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+60))
	t = 4
	X = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = c + W<<(uint(t)%32) + X<<(uint(t)%32) + 48
	u = Y - Z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aa == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w == 26 {
		goto x
	}
	y = e
	z = w
y:
	if z&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	A = u + 1
	if A != 0 {
		h = h + 16
		u = A
		goto v
	}
	goto q
w:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
x:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if ad&2 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = x
	z = ae
	goto y
r:
	m.StepsLeft = b - 1
	Fn199(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, d, r, c, s, t, u, v, j, w, x, y, z, A int32
	var B, f, C, D, k, E, F, G, h, H, l, I, J, K, L, N int32
	var O, P, Q, g, R, S, T, U, n, V, W, X, Y, i, o, Z int32
	var aa, ab, ac, ad int32
	var ae, af int64
	_ = ac
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto f
	}
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	h = Fn4458(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P != F {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if R&64 == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	T = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
b:
	d = d + 36
	goto e
f:
	m.StepsLeft = b - 1
	c = Fn4928(m, 44)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+32))))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	j = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, u, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	ae = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = af
	y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	A = Fn4536(m, q, j, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn316(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if n != 0 {
		goto m
	}
	i = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ac = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, i, Z, aa, ab, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	N = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, I, J, K, L, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d+28)))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, n, V, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
	goto n
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, f, r, s, N, O, k, l, P, t, n, u, h, i, Q int32
	var v, R, S, w, o, x, p, q, c, y, z, T, A, U, B, V int32
	var W, X, Y, Z, aa, ab, e, ac, ad, C, ae, af, ag, ah, ai, aj int32
	var D, ak, E, al, am, j, F, an, G, H, ao, I, J, ap, K, d int32
	_, _ = N, aa
	L = m.G0
	g = L - 16
	m.G0 = g
	f = -1
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto h
	}
	k = s
i:
	l = *(*int32)(unsafe.Add(a, uint32(r)+16))
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l+(P|k)<<2)))
	if t == -1 {
		goto d
	}
	n = t + l
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if u == l0 {
		p = n
		goto e
	}
	h = n
	i = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(Q != k) != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != R {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn10583(m, i+16, l0+16, v)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		p = h
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == -1 {
		goto d
	}
	o = w + l
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x != l0 {
		h = o
		i = x
		goto j
	}
	p = o
e:
	q = p
k:
	if q == 0 {
		d = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if y&1 == 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T == 0 {
		goto l
	}
m:
	if z&1 == 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 == 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto r
	}
s:
	if z&1 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj == e {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ak - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	if D&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == am {
		goto u
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F&64 != 0 {
		d = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if G != 0 {
		d = j
		goto a
	}
	if F&128 == 0 {
		J = j
		goto g
	}
	K = j
v:
	m.StepsLeft = b - 1
	Fn10608(m, l1)
	a = m.M
	b = m.StepsLeft
	d = K
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
h:
	m.StepsLeft = b - 1
	N = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = O
	goto i
d:
	q = 0
	goto k
l:
	m.StepsLeft = b - 1
	A = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = A
	B = 0
	m.StepsLeft = b - 1
	Fn4504(m, A, 8, B, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return 0
n:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(y)
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	m.StepsLeft = b - 1
	aa = Fn4536(m, Z, Y, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	goto q
g:
	m.StepsLeft = b - 1
	Fn4930(m, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	d = J
	goto a
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H&64 != 0 {
		d = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if I != 0 {
		d = f
		goto a
	}
	if H&128 != 0 {
		K = f
		goto v
	}
	J = f
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ah = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, ae, af, ag, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto w
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	d = 0
	goto a
}
func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, H, I, k, l, d, al, am, an, e, J, ao, K, n, o int32
	var p, q, ap, aq, L, N, r, s, t, O, P, ar, as, at, g, au int32
	var av, aw, ax, ay, Q, az, R, S, aA, aB, u, v, aC, T, w, U int32
	var i, j, aD, V, aE, aF, W, x, X, y, Y, aG, z, Z, aa, A int32
	var B, h, aH, aI, aJ, aK, f, ab, aL, ac, C, D, E, F, aM, aN int32
	var ad, ae, G, af, ag, ah, ai, aO, aj, aP, aQ, aR int32
	_ = aA
	ak = m.G0
	c = ak - 160
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if H == 0 {
		goto d
	}
	I = l0 + 16
	k = l4
	l = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if am != an {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e != ao {
		goto a
	}
	K = J + 16
	if K == I {
		goto m
	}
	n = K
	o = I
	p = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	q = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[6]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[6]))))
	if L == N {
		n = n + q
		o = o + q
		p = p - q
		goto n
	}
	r = L - N
e:
	if r != 0 {
		goto a
	}
	s = c + 4
	base.MemoryCopy(m, s, l1, int32(156))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O&7 != 0 {
		goto p
	}
	P = t
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P | O
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn396(m, t, s, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	g = Fn4729(m, at, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn397(m, l2, av, g, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ax&64 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
a:
	R = 4
	k = k + R
	l = l + R
	goto l
d:
	if l3 != 0 {
		goto r
	}
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aG == 2 {
		goto t
	}
	z = 92
u:
	if z != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if Z == 0 {
		goto f
	}
	aa = l0 + 16
	A = l4
	B = Z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aH != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aI == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ != aK {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if f != aL {
		goto c
	}
	ac = ab + 16
	if ac == aa {
		goto y
	}
	C = ac
	D = aa
	E = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto A
	}
	F = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[6]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[6]))))
	if ad == ae {
		C = C + F
		D = D + F
		E = E - F
		goto z
	}
	G = ad - ae
g:
	if G != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag&7 != 0 {
		goto B
	}
	ah = af
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah | ag
c:
	ai = 4
	A = A + ai
	B = B + ai
	goto x
m:
	r = 0
	goto e
o:
	r = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto e
p:
	P = t & -8
	goto q
b:
	m.StepsLeft = b
	return
h:
	m.G0 = c + 160
	m.StepsLeft = b
	return
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto D
	}
	u = S
E:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	T = *(*int32)(unsafe.Add(a, uint32(v+(aC|u)<<2)))
	if T == -1 {
		goto i
	}
	w = T + v
	U = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if U == l0 {
		y = w
		goto j
	}
	i = w
	j = U
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aD != u) != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V != aE {
		goto k
	}
	m.StepsLeft = b - 1
	aF = Fn10583(m, j+16, l0+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		y = i
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W == -1 {
		goto i
	}
	x = W + v
	X = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if X != l0 {
		i = x
		j = X
		goto F
	}
	y = x
j:
	Y = y
G:
	if Y != 0 {
		goto h
	}
	goto s
D:
	m.StepsLeft = b - 1
	aA = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = aB
	goto E
i:
	Y = 0
	goto G
t:
	z = 156
	goto u
v:
	base.MemoryCopy(m, c+4, l1, z)
	goto w
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = c + 4
	m.StepsLeft = b - 1
	Fn396(m, aO, aj, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn397(m, l2, aQ, l0, aj)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto h
y:
	G = 0
	goto g
A:
	G = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto g
B:
	ah = af & -8
	goto C
}
func Fn441(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, t, u, v, T, U, k, w, V, W, l, x, y, X, Y int32
	var Z, z, A, g, B, C, aa, e, n, D, ab, E, o, F, h, i int32
	var ac, G, ad, ae, H, p, I, q, r, J, c, af, K, L, ag, N int32
	var ah, ai, O, aj, ak, al, am, an, ao, ap, f, aq, ar, as, P, at int32
	var au, av, aw, ax, j, s, Q, R, ay int32
	S = m.G0
	d = S - 32
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(t) {
		goto i
	}
	if t == 0 {
		goto j
	}
	k = l0 + 48
	w = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch V - w {
	case 0:
		l = 0
		x = w
		goto d
	default:
	case 3:
		goto k
	}
	y = 1
	m.StepsLeft = b - 1
	X = Fn696(m, k, d+12, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		s = y
		Q = 9
		R = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = Z
	A = 0
l:
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if A|base.B2i32(g == z) != 0 {
		j = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if B == 0 {
		goto m
	}
	c = B
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if af == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == aq {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	P = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	av = Fn4665(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, _consts[7])) = ax
	j = g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn672(m, Q, s, 0, s, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto p
i:
	u = 1
	v = 0
	m.StepsLeft = b - 1
	Fn671(m, v, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		s = v
		Q = u
		R = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
j:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	j = U
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	z = l
	A = x
	goto l
k:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = W
	x = 0
	goto d
m:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	n = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n+(D|ab)<<2)))
	if E == -1 {
		goto f
	}
	o = E + n
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F == e {
		q = o
		goto g
	}
	h = o
	i = F
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != D) != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != ad {
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn10583(m, i+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		q = h
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == -1 {
		goto f
	}
	p = H + n
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I != e {
		h = p
		i = I
		goto q
	}
	q = p
g:
	r = q
r:
	if r == 0 {
		j = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[8])) = J
	c = J
	goto n
f:
	r = 0
	goto r
o:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	if K == 0 {
		goto s
	}
	O = K
t:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	al = Fn4536(m, O, ak, d+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(ap)
	goto b
s:
	m.StepsLeft = b - 1
	L = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = L
	N = 0
	m.StepsLeft = b - 1
	Fn4504(m, L, 8, N, N)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	O = ai
	goto t
}
func Fn472(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, y, b, p, q, z, r, A, e, s, B, C, f, t, u, D int32
	var g, E, F, v, G, H, I, h, i, j, k, l, J, K, n, L int32
	var w, N, O, P, Q, R, S, x, T, o, U, V int32
	_, _ = O, Q
	d = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 30719
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if uint32(p-3) <= 4294967293 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 1 {
		goto h
	}
	s = l0 + 48
	m.StepsLeft = c - 1
	B = Fn707(m, s, b+32, b+12, b+4)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto i
	}
	t = 13
j:
	if f != 0 {
		goto k
	}
	u = 9
l:
	h = 1
	i = t
	j = u
	k = s
	l = f
d:
	m.StepsLeft = c - 1
	Fn672(m, j, h, l, i, k)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return
b:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if K == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if w&65280 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
f:
	m.StepsLeft = c - 1
	O = Fn415(m, 12716432, 12716392)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Q = Fn415(m, 12716448, 12716400)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[10])) = x
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[12])) = T
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[11])) = o
	if x&65280 != 0 {
		goto n
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[13])) = V
	goto e
g:
	q = 1
	m.StepsLeft = c - 1
	Fn671(m, q, 2)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		r = 0
		h = r
		i = r
		j = q
		k = d
		l = d
		goto d
	}
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn708(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 1 {
		goto b
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto p
	}
	v = 2
	m.StepsLeft = c - 1
	G = Fn696(m, g, b+8, v)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = v
	i = 0
	j = 9
	k = g
	l = I
	goto d
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto c
i:
	t = 0
	goto j
k:
	u = 11
	goto l
p:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	goto e
n:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	goto o
}
func Fn563(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, C, d, c, e, s, o, D, t, u, E, h, p, v, F, G int32
	var H, I, i, J, K, L, N, O, P, j, w, Q, R, S, T, x int32
	var y, f, k, U, V, W, X, z, Y, Z, A, B, aa, l, q, ab int32
	var ac, ad, ae, n, af, ag, ah, ai, aj, ak, g int32
	var al, am int64
	r = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c&33554431 == r {
		g = r
		goto b
	}
	if c&262144 != 0 {
		goto c
	}
	e = c & 262143
	if e != 0 {
		goto e
	}
	s = 0
f:
	if s != 0 {
		goto c
	}
	if base.B2i32(e&(e-1) == 0)|base.B2i32(e == 12)|base.B2i32(e == 1022) != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	o = Fn590(m, 144)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c&4194304 != 0 {
		goto h
	}
	if c&16777216 == 0 {
		j = o
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	if J&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	L = Fn573(m, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn595(m, o, L)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
d:
	w = 12
	if c&w != w {
		goto k
	}
	m.StepsLeft = a - 1
	Q = Fn574(m, 12)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn595(m, j, Q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = S
	y = c & 262131
l:
	f = 1
	k = x
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 262142 < uint32(f) {
		g = k
		goto b
	}
	if f&y != 0 {
		goto n
	}
	z = k
o:
	f = f << 1
	k = z
	goto m
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
g:
	if c&524288 != 0 {
		goto p
	}
	if c&16777216 != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	aj = Fn574(m, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto b
e:
	s = c & 29360128
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = t + 4
	E = *(*int32)(unsafe.Add(b, uint32(t)))
	h = u
	p = o
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u+E<<3) <= uint32(h) {
		j = p
		goto d
	}
	al = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = al
	v = 8
	m.StepsLeft = a - 1
	F = Fn563(m, d+v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn595(m, p, F)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = h + v
	p = H
	goto r
i:
	K = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = K + 1
	goto j
k:
	x = j
	y = c & 262143
	goto l
n:
	m.StepsLeft = a - 1
	U = Fn574(m, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn595(m, k, U)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = W
	goto o
p:
	m.StepsLeft = a - 1
	Y = Fn590(m, 145)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = A + 4
	aa = *(*int32)(unsafe.Add(b, uint32(A)))
	l = B
	q = Y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(B+aa<<3) <= uint32(l) {
		g = q
		goto b
	}
	am = *(*int64)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(d))) = am
	m.StepsLeft = a - 1
	ab = Fn563(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn595(m, q, ab)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = l + 8
	q = ad
	goto s
q:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n)+4)))
	if af&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	ah = Fn573(m, n)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto b
t:
	ag = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = ag + 1
	goto u
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, r, e, O, f, P, Q, s, R, t, u, v, w, S, T int32
	var U, V, W, X, x, c, g, y, h, Y, i, Z, aa, z, ab, A int32
	var B, C, D, ac, ad, ae, j, E, k, af, l, ag, ah, F, ai, G int32
	var H, I, J, aj, ak, al, K, am, an, ao, n, ap, o, aq, p, ar int32
	var as, at, L, q, au, av int32
	var aw int64
	_, _, _, _ = P, Z, ag, ar
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if N != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if W != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = E + 3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(af) {
		G = j
		H = k
		I = E
		goto g
	}
	l = k
h:
	m.StepsLeft = b - 1
	ag = Fn5011(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = F
	H = l
	I = ai
g:
	J = G + I
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(J)+18)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = H
	K = 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn610(m, l0, am, l2+K)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn611(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto i
	}
	p = K
j:
	m.StepsLeft = b - 1
	ar = Fn5011(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = at
	q = p
k:
	au = 125
	*(*uint8)(unsafe.Add(a, uint32(L+q+15))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = q
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = r + 9
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(O) {
		t = d
		u = e
		v = r
		goto m
	}
	f = e
n:
	m.StepsLeft = b - 1
	P = Fn5011(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = s
	u = f
	v = R
m:
	w = t + v
	S = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(S)
	aw = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aw
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = u
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn619(m, l0, U, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	f = 9
	goto n
a:
	m.StepsLeft = b
	return
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	x = X & 1
	if x != 0 {
		goto o
	}
	c = 12
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto q
	}
	i = c
r:
	m.StepsLeft = b - 1
	Z = Fn5011(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = i
	B = z
	C = ab
s:
	if c != 0 {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	Fn606(m, l0, ad, 0, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
o:
	c = 9
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = y + c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(Y) {
		A = h
		B = g
		C = y
		goto s
	}
	i = h
	goto r
t:
	if x != 0 {
		goto v
	}
	D = 8720220
w:
	base.MemoryCopy(m, B+C+16, D, c)
	goto u
v:
	D = 8720388
	goto w
f:
	l = 3
	goto h
i:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(aq) {
		L = n
		q = o
		goto k
	}
	p = o
	goto j
}
func Fn638(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var d, w, x, y, z, A, B, C, D, E, F, G, H, I, c, J int32
	var K, e, L int32
	var N, O, P, Q, R, S int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[20])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[22])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, _consts[23])) = k
	m.StepsLeft = b - 1
	Fn419(m, 12622576)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, _consts[24])) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, _consts[25])) = O
	m.StepsLeft = b - 1
	Fn419(m, 12622612)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, _consts[26])) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, _consts[27])) = Q
	m.StepsLeft = b - 1
	Fn533(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn532(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[28])) = q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, _consts[29])) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, _consts[30])) = S
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, _consts[31])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[32])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, _consts[33])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn4749(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[34]))
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if d == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, _consts[35])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, _consts[36])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, _consts[34])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, _consts[37])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, _consts[38])) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[39])) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[40])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, _consts[41])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, _consts[42])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, _consts[43])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, _consts[44])) = I
	c = *(*int32)(unsafe.Add(a, _consts[45]))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	e = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	goto e
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, w, c, u, o, x, d, e, y, S, z, A, T, B, h, p int32
	var U, C, v, D, E, g, k, q, f, F, V, G, H, W, I, i int32
	var r, J, l, j, n, s, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, K, ai, L, aj, ak, N, al, O, t, am, P, Q int32
	_, _, _, _ = X, aa, ac, af
	R = m.G0
	w = 16
	c = R - w
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + w
	x = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = o + x
	if l3 != 0 {
		goto j
	}
	e = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(e) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch S - 10 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	e = e + 1
	goto k
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return Q
e:
	Q = 1
	goto d
f:
	E = C
	g = v
	k = v
	q = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(d) < uint32(g)) != 0 {
		goto g
	}
	f = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(f) {
		goto q
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch V - 10 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
	f = f + 1
	goto p
j:
	C = o
	v = o
	D = 0
	goto f
t:
	if h == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = h
	v = h + U
	D = 1
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	goto t
m:
	h = e
	p = 1
	goto a
l:
	y = 0
	h = y
	p = y
	goto a
n:
	z = 1
	A = e + z
	if uint32(d) <= uint32(A) {
		h = e
		p = z
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T == 10 {
		goto u
	}
	B = 1
v:
	h = e
	p = B
	goto a
u:
	B = 2
	goto v
w:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k - P - 16
	goto e
g:
	goto w
x:
	if i != 0 {
		goto y
	}
	J = d
z:
	if l4 != 0 {
		goto A
	}
	l = i
B:
	j = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = g + j
	if base.B2i32(n == l)|base.B2i32(uint32(l1) <= uint32(j)) == 0 {
		goto D
	}
	if n == d {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto E
	}
	O = u + x + 16 - g
F:
	t = O - j
	if t != 0 {
		goto G
	}
H:
	E = l
	g = g + t + j
	k = k + t
	q = q + 1
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	goto x
r:
	i = f
	r = 1
	goto b
q:
	F = 0
	i = F
	r = F
	goto b
s:
	G = 1
	H = f + G
	if uint32(d) <= uint32(H) {
		i = f
		r = G
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if W == 10 {
		goto I
	}
	I = 1
J:
	i = f
	r = I
	goto b
I:
	I = 2
	goto J
y:
	J = i
	goto z
A:
	l = J
	goto B
h:
	j = j + 1
	goto C
D:
	if n != d {
		goto K
	}
L:
	X = 12715472
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = Y + q
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	aa = Fn527(m, Z, 0, 8693663, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ah == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ai - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	Q = N
	goto d
N:
	if l2 == 0 {
		goto O
	}
	if s != 9 {
		goto h
	}
P:
	ac = 12715472
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ad + q
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	af = Fn506(m, ae, 8577158, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto M
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(s == 9)|base.B2i32(s == 32) != 0 {
		goto N
	}
	goto L
c:
	m.StepsLeft = b
	return 0
O:
	if s == 32 {
		goto P
	}
	goto h
E:
	O = al + (l - g)
	goto F
G:
	base.MemoryCopy(m, k, n, t)
	goto H
}
func Fn718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, h, f, G, p, k, H, I, J, q, r, K, s, t, u int32
	var L, v, N, O, w, l, P, c, d, x, Q, n, y, z, R, A int32
	var S, B, C, i, j, D, o, E, T, U, e int32
	var V, W int64
	g = 0
	F = m.G0
	h = F - 16
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&268435539 != 0 {
		goto f
	}
	if f&4096 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn714(m, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if f&1 != 0 {
		k = 8625580
		goto d
	}
	if f&2 != 0 {
		k = 8621687
		goto d
	}
	if f&268435456 != 0 {
		goto g
	}
	p = 8621901
h:
	k = p
d:
	m.StepsLeft = b - 1
	Fn4470(m, 0, k, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
	goto a
g:
	p = 8623692
	goto h
b:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if q == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	T = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	e = g
	goto a
i:
	m.StepsLeft = b - 1
	r = Fn4362(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 0 {
		e = g
		goto a
	}
	t = r + 32
	u = s << 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if L&2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if v == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[47]))
	O = *(*int32)(unsafe.Add(a, uint32(N+v)))
	w = O
j:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 1 {
		goto k
	}
	i = l
	j = t
	D = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = W
	o = 16
	E = D - o
	if E != 0 {
		i = i + o
		j = j + o
		D = E
		goto l
	}
	e = g
	goto a
e:
	w = l1 + 32
	goto j
k:
	c = l
	d = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	Q = *(*int32)(unsafe.Add(a, uint32(c+x)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(d+y))) = z
	*(*int32)(unsafe.Add(a, uint32(d+x))) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if z&65280 != 0 {
		goto n
	}
o:
	A = 12
	S = *(*int32)(unsafe.Add(a, uint32(c+A)))
	*(*int32)(unsafe.Add(a, uint32(d+A))) = S
	B = 16
	C = c + B
	if C != l+u {
		c = C
		d = d + B
		goto m
	}
	e = g
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	goto o
}
func Fn1289(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, x, y, n, z, o, i, d, A, B, p, C, q, j, e int32
	var D, E, r, F, s, k, f, G, H, t, I, u, l, g, J, K int32
	var v, L, w int32
	if l0 != 0 {
		goto g
	}
	h = 944
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	if c != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
	o = 12712148
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if l0 != 0 {
		goto m
	}
	i = 936
n:
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	if d != 0 {
		goto o
	}
p:
	if l0 != 0 {
		goto q
	}
	q = 12712140
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if l0 != 0 {
		goto s
	}
	j = 912
t:
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	if e != 0 {
		goto u
	}
v:
	if l0 != 0 {
		goto w
	}
	s = 12712116
x:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if l0 != 0 {
		goto y
	}
	k = 920
z:
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	if f != 0 {
		goto A
	}
B:
	if l0 != 0 {
		goto C
	}
	u = 12712124
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if l0 != 0 {
		goto E
	}
	l = 984
F:
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	if g != 0 {
		goto G
	}
H:
	if l0 != 0 {
		goto I
	}
	w = 12712188
J:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b
	return
g:
	h = 808
	goto h
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = 0
	goto j
a:
	m.StepsLeft = b
	return
k:
	o = 12712012
	goto l
m:
	i = 800
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))) = 0
	goto p
q:
	q = 12712004
	goto r
s:
	j = 776
	goto t
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	r = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = 0
	goto v
w:
	s = 12711980
	goto x
y:
	k = 784
	goto z
A:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	t = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))) = 0
	goto B
C:
	u = 12711988
	goto D
E:
	l = 848
	goto F
G:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	v = K - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))) = 0
	goto H
I:
	w = 12712052
	goto J
}
func Fn1294(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, j, U, f, y, V, W, s, X, z, Y, A, k, B int32
	var t, Z, g, aa, C, ab, u, ac, ad, l, h, D, E, ae, n, F int32
	var e, G, o, H, c, af, I, J, K, L, ag, N, ah, p, ai, aj int32
	var ak, al, am, v, an, ao, O, P, q, w, ap, i, aq, Q, ar, x int32
	var as, at, r, au, R int32
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	j = Fn4988(m, l0+16, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	f = 1000
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if y != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn10607(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = s
	if s != 0 {
		z = s
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	R = -1
k:
	m.G0 = d + 32
	m.StepsLeft = b
	return R
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn4504(m, z, 0, 494, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 8686470
	k = d + 12
	if j != 0 {
		t = j
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		t = B
		goto f
	}
	l = 0
b:
	h = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = 0
	goto k
h:
	f = 864
	goto i
j:
	m.StepsLeft = b - 1
	Fn4563(m, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	z = W
	goto e
f:
	m.StepsLeft = b - 1
	Z = Fn10603(m, t, A)
	a = m.M
	b = m.StepsLeft
	g = Z + t
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aa == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ab = Fn10591(m, g, A)
	a = m.M
	b = m.StepsLeft
	u = ab + g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = g
	goto b
n:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	l = C
	goto b
o:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	l = g
	goto b
m:
	D = 61
	m.StepsLeft = b - 1
	E = Fn10588(m, h, D)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ae == D {
		goto p
	}
	n = 0
q:
	if n == 0 {
		goto c
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	e = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = e + h
	o = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if o != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	c = Fn4928(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	if e != 0 {
		goto t
	}
u:
	I = 16
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+I))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	L = n + 1
	m.StepsLeft = b - 1
	ag = Fn10596(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	m.StepsLeft = b - 1
	N = Fn4536(m, K, c, d+I)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if N == 0 {
		goto g
	}
	p = ag + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ai&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	al = Fn4978(m, p)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = al
w:
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	if p == 0 {
		goto g
	}
	base.MemoryCopy(m, v, L, p)
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
c:
	P = 8686470
	q = d + 12
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if w != 0 {
		goto x
	}
	r = 0
d:
	h = r
	goto l
p:
	n = E
	goto q
s:
	if uint32(o-65) < 26 {
		goto y
	}
	H = o
z:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	e = e + 1
	goto r
y:
	H = o | 32
	goto z
t:
	base.MemoryCopy(m, c+16, h, e)
	goto u
v:
	m.StepsLeft = b - 1
	aj = Fn4928(m, p)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = aj
	goto w
x:
	m.StepsLeft = b - 1
	ap = Fn10603(m, w, P)
	a = m.M
	b = m.StepsLeft
	i = ap + w
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aq == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ar = Fn10591(m, i, P)
	a = m.M
	b = m.StepsLeft
	x = ar + i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if as != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = i
	goto d
A:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	r = Q
	goto d
B:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	r = i
	goto d
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, A, c, o, p, B, C, q, r, s, D, i, t, E, F int32
	var G, j, d, H, I, J, K, u, L, N, v, O, w, k, P, l int32
	var Q, R, S, T, U, V, f, g, W, X, x, Y, e, Z, aa, n int32
	var ab, ac, ad, y int32
	z = m.G0
	h = z - 16
	m.G0 = h
	if l0 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Z = Fn1319(m, 9382048, 22, 503, l1, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = Z
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	m.StepsLeft = b - 1
	ab = Fn1320(m, n)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto f
	}
	y = 0
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return y
d:
	A = m.G0
	c = A - 16
	m.G0 = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p != 6 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn4501(m, 12623556, q+16, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto i
	}
	i = 0
j:
	if i == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	F = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, t+16, E, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
b:
	m.G0 = c + 16
	n = e
	goto e
c:
	j = 0
	m.StepsLeft = b - 1
	d = Fn4986(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn769(m, l0, j, j, c+12, d, c+8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn10345(m, 8508911, 2, 8461360, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4930(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = j
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		e = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		e = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = f
	goto b
h:
	if p != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn1319(m, 9382048, 22, 503, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = B
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	i = D
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	u = Fn1321(m, K, l1, l2&-61456|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == 12716880 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = d
	f = u
	goto l
m:
	m.StepsLeft = b - 1
	v = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, v, w, int32(156))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	goto p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	goto r
f:
	m.StepsLeft = b - 1
	Fn1304(m, h+12)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = -1
	goto g
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, t, R, u, f, v, S, T, U, V, W, w, c, x, y, X int32
	var Y, k, Z, g, z, aa, ab, ac, ad, ae, A, d, B, af, ag, ah int32
	var h, l, C, o, ai, p, D, q, r, aj, E, ak, F, i, n, G int32
	var al, H, I, am, s, j, J, an, ao, ap, aq, ar, K, e, L, N int32
	var O, P, as int32
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	t = Fn4458(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	k = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, y+16, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = ah + 16
	l = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn10588(m, h, 61)
	a = m.M
	b = m.StepsLeft
	if h == C {
		goto g
	}
	o = C - h
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+o))))
	if ai != 0 {
		i = l
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	if p == 0 {
		i = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D == 0 {
		i = l
		goto b
	}
	q = D
	r = p + 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aj = Fn10598(m, h, q, o)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F != 0 {
		q = F
		r = r + 4
		goto h
	}
	i = l
b:
	n = i
k:
	if n != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1439(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(as)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = f&-8 + 24
	S = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if S == 1 {
		goto n
	}
	m.StepsLeft = b - 1
	V = Fn4978(m, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 22
	c = V
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	x = c + 16
	if f != 0 {
		goto p
	}
q:
	N = c
	O = x
	P = f
	goto c
n:
	m.StepsLeft = b - 1
	T = Fn4928(m, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 150
	c = T
	goto o
p:
	base.MemoryCopy(m, x, u+16, f)
	goto q
f:
	m.StepsLeft = b - 1
	g = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	z = g&-8 + 24
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aa == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	ad = Fn4978(m, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = 22
	d = ad
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	B = d + 16
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(af)
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	ab = Fn4928(m, z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 150
	d = ab
	goto s
t:
	base.MemoryCopy(m, B, k, g)
	goto u
d:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if an == 1 {
		goto v
	}
	m.StepsLeft = b - 1
	aq = Fn4978(m, s)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = 22
	e = aq
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	L = e + 16
	if j != 0 {
		goto x
	}
y:
	N = e
	O = L
	P = j
	goto c
g:
	n = 0
	goto k
z:
	i = E + 1
	goto b
i:
	E = q + o
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ak == 61 {
		goto z
	}
	goto j
l:
	m.StepsLeft = b - 1
	G = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	s = G&-8 + 24
	j = G
	J = n
	goto d
m:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = al + 16
	m.StepsLeft = b - 1
	I = Fn10596(m, H)
	a = m.M
	b = m.StepsLeft
	s = I&-8 + 24
	j = I
	J = H
	goto d
v:
	m.StepsLeft = b - 1
	ao = Fn4928(m, s)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = 150
	e = ao
	goto w
x:
	base.MemoryCopy(m, L, J, j)
	goto y
}
func Fn1598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, ap, u, aq, ar, I, J, as, v, w, at, au, K, L, av int32
	var x, aw, N, O, P, ax, r, Q, d, y, f, g, R, S, T, U int32
	var V, W, e, X, Y, ay, h, Z, aa, z, A, ab, ac, ad, az, aA int32
	var l, n, c, ae, af, s, ag, aB, aC, aD, aE, aF, i, aG, j, ah int32
	var ai, aj, ak, B, t, k, o, aH, al, aI, p, q, aJ, am, aK, an int32
	var ao, C, D, E, F, aL int32
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H&-2 != 2 {
		goto h
	}
	u = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto i
	}
	I = 1
	m.StepsLeft = b - 1
	J = Fn689(m, u, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if J == 0 {
		an = u
		ao = I
		goto d
	}
	v = J
j:
	w = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 6 {
		goto k
	}
	K = 2
	m.StepsLeft = b - 1
	L = Fn689(m, w, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if L == 0 {
		an = w
		ao = K
		goto d
	}
	x = L
l:
	if H == 2 {
		r = 0
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aw - 2 {
	case 0:
		goto m
	case 1:
		r = 1
		goto b
	default:
	}
	N = 3
	O = l0 + 80
	m.StepsLeft = b - 1
	P = Fn693(m, O, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if P != 2 {
		goto n
	}
	C = O
	D = 2
	E = N
	F = 9
e:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, D, C)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		C = G
		D = 0
		E = G
		F = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	C = an
	D = 4
	E = ao
	F = 9
	goto e
i:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ar
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	x = au
	goto l
b:
	Q = 16
	d = v + Q
	y = x + Q
	f = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = 0
	if g == R {
		B = d
		goto c
	}
	if uint32(f) < uint32(g) {
		goto o
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[52]))))
	U = base.I32_extend8_s(T)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))))
	W = base.I32_extend8_s(V)
	m.StepsLeft = b - 1
	e = Fn10582(m, d, W, f)
	a = m.M
	b = m.StepsLeft
	if T != V {
		goto p
	}
	h = R
q:
	if uint32(e) < uint32(h) {
		goto r
	}
	Z = h
s:
	if e != 0 {
		goto t
	}
	aa = h
u:
	if h != 0 {
		goto v
	}
	z = e
w:
	if g == 1 {
		ak = z
		goto f
	}
	A = d + f - g
	ab = g - 1
	ac = y + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[6]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[52]))))
	l = e
	n = h
	c = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 0
	if base.B2i32(c == ae)|base.B2i32(uint32(A) < uint32(c)) != 0 {
		B = ae
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab))))
	if base.B2i32(af != az)&base.B2i32(af != aA) == 0 {
		goto y
	}
z:
	if l == c {
		goto A
	}
	i = l
B:
	if n == c {
		goto C
	}
	j = n
D:
	if uint32(i) < uint32(j) {
		goto E
	}
	ah = j
F:
	if i != 0 {
		goto G
	}
	ai = j
H:
	if j != 0 {
		goto I
	}
	aj = i
J:
	l = i
	n = j
	c = aj
	goto x
n:
	r = base.B2i32(P != 0)
	goto b
m:
	r = 0
	goto b
g:
	if t == 0 {
		goto K
	}
	k = t - d
	if r != 0 {
		goto L
	}
	p = f - k
	m.StepsLeft = b - 1
	q = Fn4978(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	am = q + 16
	if p != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(p+am))) = uint8(aK)
	m.StepsLeft = b
	return
c:
	t = B
	goto g
o:
	B = 0
	goto c
p:
	if e != 0 {
		goto O
	}
	X = f
P:
	if g == 1 {
		goto Q
	}
	Y = f
R:
	m.StepsLeft = b - 1
	ay = Fn10582(m, d, U, Y)
	a = m.M
	b = m.StepsLeft
	h = ay
	goto q
O:
	X = e - d
	goto P
Q:
	Y = X
	goto R
r:
	Z = e
	goto s
t:
	aa = Z
	goto u
v:
	z = aa
	goto w
f:
	t = ak
	goto g
y:
	s = 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = y + s
	if uint32(ac) <= uint32(ag) {
		ak = c
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[6]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+c))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[6]))))
	if aC == aE {
		s = s + 1
		goto S
	}
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn10582(m, l+1, W, A-l)
	a = m.M
	b = m.StepsLeft
	i = aF
	goto B
C:
	m.StepsLeft = b - 1
	aG = Fn10582(m, n+1, U, A-n)
	a = m.M
	b = m.StepsLeft
	j = aG
	goto D
E:
	ah = i
	goto F
G:
	ai = ah
	goto H
I:
	aj = ai
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	o = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	al = o + 16
	if k != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(k+al))) = uint8(aI)
	m.StepsLeft = b
	return
T:
	base.MemoryCopy(m, al, d, k)
	goto U
M:
	base.MemoryCopy(m, am, t, p)
	goto N
}
func Fn1621(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, D, u, E, i, F, G, v, w, H, x, y, z, A, I int32
	var j, h, J, c, K, k, d, l, n, o, B, L, f, N, O, g int32
	var P, Q, e, R, C, S, T, p, U, q, r int32
	s = 0
	t = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != t {
		goto g
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, i, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w != 0 {
		j = w
		goto b
	}
	x = i
	y = v
	z = 9
	A = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, z, y, 0, A, x)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	c = Fn4981(m, 2, h, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	d = k
	l = h
	n = j + 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto l
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	f = d - k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q & -513
	p = g
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return
g:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		x = s
		y = s
		z = t
		A = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	j = G
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	m.StepsLeft = b
	return
e:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(o)
	r = 1
	d = q + r
	l = l - r
	n = n + r
	goto k
f:
	U = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(U)
	q = d + 1
	goto e
m:
	if 4 <= uint32(o-91) {
		q = d
		goto e
	}
	goto f
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = o - 36
	if base.B2i32(27 < uint32(B))|base.B2i32(int32(1)<<(uint(B)%32)&134218993 == 0) != 0 {
		goto m
	}
	goto f
c:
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
	C = f + 1
	if C != 0 {
		goto n
	}
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		p = e
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T - 1
	p = e
	goto d
n:
	base.MemoryCopy(m, e+16, k, C)
	goto o
}
func Fn1677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, H, d, o, I, p, J, j, K, L, q, r, N, s, t, u int32
	var v, O, k, i, w, c, P, x, l, y, e, z, A, B, C, D int32
	var Q, E, R, S, T, U, g, V, W, f, X, F, Y, Z, h, aa int32
	var G int32
	n = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	o = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != o {
		goto e
	}
	j = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn689(m, j, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		k = r
		goto c
	}
	s = j
	t = 9
	u = q
	v = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	m.StepsLeft = b - 1
	c = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 16
	l = c + x
	y = 0
	e = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(i) {
		goto j
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(S)
	if uint32(i) <= uint32(e) {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W & -513
	h = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto l
	}
	G = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto h
e:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		s = n
		t = o
		u = n
		v = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	k = L
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	m.StepsLeft = b - 1
	z = Fn1266(m, 0, k+x, i, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	C = 63
	if 255 < uint32(z) {
		goto n
	}
	D = z
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == -1 {
		goto p
	}
	E = D
q:
	*(*uint8)(unsafe.Add(a, uint32(l+A))) = uint8(E)
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = R
	e = B
	goto i
n:
	D = C
	goto o
p:
	E = C
	goto q
k:
	h = c
	goto b
d:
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
	F = e + 1
	if F != 0 {
		goto r
	}
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		h = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z - 1
	h = f
	goto b
r:
	base.MemoryCopy(m, f+16, l, F)
	goto s
l:
	G = 6
	goto m
}
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, d, D, E, l, n, o, e, F, G, p, q, H, I, f int32
	var J, r, K, L, N, g, h, O, P, s, t, u, i, Q, R, v int32
	var w, S, T, U, V, W, X, Y, j, x, y, z, Z, aa, ab, ac int32
	var k, A, B int32
	_, _ = H, S
	C = m.G0
	b = C - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto d
	}
	l = 262
e:
	n = d
	o = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		goto h
	}
	p = 262
i:
	q = p
j:
	*(*int32)(unsafe.Add(a, _consts[54])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, _consts[55])) = b + 16
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	m.StepsLeft = c - 1
	H = Fn3203(m, 12711528, 12711576)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f&254 != 2 {
		z = f
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if J == 0 {
		goto k
	}
	g = f
l:
	if g&255 != 2 {
		z = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P&64 != 0 {
		goto n
	}
	s = 262
o:
	t = h
	u = s
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if R&64 != 0 {
		goto r
	}
	v = 262
s:
	w = v
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	m.StepsLeft = c - 1
	S = Fn3203(m, 12711528, 12711576)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = c - 1
	W = Fn4660(m, b, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = W
v:
	if 0 <= j {
		goto w
	}
	x = 1
x:
	if j != 0 {
		goto y
	}
	y = 0
z:
	B = y
A:
	m.G0 = b + 48
	m.StepsLeft = c
	return B
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = D
	o = 4
	goto f
d:
	l = 6
	goto e
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	q = 4
	goto j
h:
	p = 6
	goto i
a:
	m.StepsLeft = c
	return 0
b:
	if z&255 == 4 {
		goto B
	}
	m.StepsLeft = c - 1
	aa = Fn4660(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = aa
C:
	A = 0
	B = base.B2i32(A < k) - base.B2i32(k < A)
	goto A
k:
	r = 0
	m.StepsLeft = c - 1
	Fn10345(m, r, 8192, 8481627, r)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = N
	goto l
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = O
	u = 4
	goto p
n:
	s = 6
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	w = 4
	goto t
r:
	v = 6
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	j = V
	goto v
w:
	x = -1
	goto x
y:
	y = x
	goto z
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Z
	goto C
}
func Fn1797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, L, i, N, w, O, P, x, y, z, A, Q, R, S, T, U int32
	var j, p, V, W, X, g, q, r, B, Y, k, C, Z, aa, ab, ac int32
	var ad, D, ae, c, d, E, s, t, af, l, F, h, ag, u, v, G int32
	var H, e, n, ah, ai, I, f, aj, ak, al, am, an, ao, ap, J, aq int32
	var ar, K, as, at, au int32
	_, _, _ = ab, ak, am
	o = 0
	L = m.G0
	i = L - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 2 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto h
	}
	x = 1
	y = l0 + 48
	z = 6
	A = 9
i:
	m.StepsLeft = b - 1
	Fn672(m, A, x, 0, z, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	m.StepsLeft = b - 1
	T = Fn4508(m, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	j = l0 - -64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = *(*int32)(unsafe.Add(a, uint32(p)+20))
	g = W
	q = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ar == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + au
	goto e
g:
	w = 2
	m.StepsLeft = b - 1
	Fn671(m, w, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		x = o
		y = o
		z = o
		A = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if r == 0 {
		goto b
	}
	if r == 10 {
		goto l
	}
	k = g
	C = r
m:
	switch C&255 - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn4671(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = D
	d = D
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s <= 47 {
		goto q
	}
r:
	l = d + 16
	F = i + 12
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = base.B2i32(ag == 45)
	v = int32(*(*int8)(unsafe.Add(a, uint32(l+u))))
	if base.B2i32(v == 48)&base.B2i32(2 <= uint32(t)) != 0 {
		f = h
		goto c
	}
	G = t - u
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= v) != 0 {
		f = h
		goto c
	}
	e = v - 48
	n = u + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	if t == n {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	I = (ai - 48) & 255
	if 9 < uint32(I) {
		f = h
		goto c
	}
	e = e*10 + I
	n = n + 1
	goto s
b:
	g = g + (V<<1&8 ^ 24)
	q = q - 1
	goto j
o:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	c = 0
	d = ad
	goto p
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ab = Fn4548(m, Z, aa, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	k = B + 8
	C = Y
	goto m
f:
	if c == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	am = Fn4536(m, E, d, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto f
q:
	if s != 45 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((af-58)&255) < 246 {
		goto d
	}
	goto r
u:
	if f == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	ak = Fn4548(m, E, aj, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
c:
	goto u
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 45 {
		goto v
	}
	if e < 0 {
		f = h
		goto c
	}
w:
	f = 1
	goto c
v:
	if e-1 < 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0 - e
	goto w
}
func Fn1973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, p, G, q, r, H, I, f, J, K, L, N, s, t int32
	var u, v, g, h, O, P, w, x, Q, i, j, k, l, R, n, d int32
	var S, T, U, V, W, o, y, X, e, Y, Z, aa, ab, ac, ad, ae int32
	var z, af, ag, A, ah, B, ai, aj, ak, al, C, am, an, ao, D, ap int32
	var aq, ar int32
	_ = ad
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto e
	}
	r = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 9 {
		goto f
	}
g:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t != 0 {
		goto h
	}
	u = 9
i:
	if t != 0 {
		goto j
	}
	v = 14
k:
	i = s
	j = u
	k = r
	l = v
b:
	m.StepsLeft = b - 1
	Fn672(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	if S&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	V = Fn4978(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = V
n:
	if d != 0 {
		goto o
	}
p:
	y = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	m.StepsLeft = b - 1
	e = Fn1375(m, h, o, d, y, X&y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	aa = Fn82(m, e, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	ad = Fn718(m, l1, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	Fn785(m, af, z, 8423076, 6, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ah - 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn792(m, ai, B, aj, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(C)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn789(m, am, C, 8502193, 7, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn789(m, ap, D, 8518801, 10, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
e:
	p = 2
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		q = 0
		i = q
		j = 1
		k = 0
		l = q
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = l0 - -64
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto q
	}
	w = 2
	m.StepsLeft = b - 1
	x = Fn689(m, g, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto c
	}
	i = w
	j = 9
	k = g
	l = 4
	goto b
f:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[62]))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
h:
	u = s
	goto i
j:
	v = 0
	goto k
q:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	n = P
	goto c
m:
	m.StepsLeft = b - 1
	T = Fn4928(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = T
	goto n
o:
	base.MemoryCopy(m, o, n+16, d)
	goto p
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, o, p, F, f, G, q, r, H, s, I, g, t, u, J, d int32
	var v, w, x, y, h, i, j, k, K, L, N, O, z, A, P, n int32
	var B, c, Q, R, S, T, U, V, W, C, e, X, D, Y, Z, E int32
	var aa, ab, ac, ad, ae int32
	_ = V
	l = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		g = s
		goto d
	}
	I = *(*int32)(unsafe.Add(a, 12))
	d = I
	v = 0
h:
	if o == 1 {
		goto e
	}
	w = l0 - -64
	x = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == x {
		goto i
	}
	if y == 1 {
		goto e
	}
	h = 2
	i = x
	j = w
	k = 15
b:
	m.StepsLeft = b - 1
	Fn672(m, i, h, 0, k, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	B = v + 16
	m.StepsLeft = b - 1
	c = Fn3158(m, B, 8, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = R | 128
	S = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn2129(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	ae = ad | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(ae)
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	if z != 0 {
		n = z
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = A
	n = A
	goto c
i:
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	N = Fn85(m, w, 8403716, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = N
	goto c
f:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		h = l
		i = p
		j = l
		k = l
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	t = 16
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	J = Fn10596(m, g+t)
	a = m.M
	b = m.StepsLeft
	if u == J {
		d = u
		v = g
		goto h
	}
	h = 1
	i = 9
	j = f
	k = t
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	r = Fn689(m, f, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto d
	}
	h = q
	i = 9
	j = f
	k = 16
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
k:
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	V = Fn718(m, l1, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	D = e + 16
	if d != 0 {
		goto l
	}
m:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(c)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = 265
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	ab = aa | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(ab)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, D, B, d)
	goto m
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(c, _consts[66])) = 52
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8614072, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(l3)+8)) = 2
	m.G0 = b + 16
	m.StepsLeft = a
	return -1
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, j, r, s, e, f, t, k, u, g, h, v, l, w, d int32
	var x, y, z, A, B, C, D, E, F, n, G, H, I, J, K, L int32
	var N, o, i, O, p int32
	q = m.G0
	c = q - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2174(m, j, l4, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if s == 0 {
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	g = Fn10596(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	l = h + 16
	if g != 0 {
		goto g
	}
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	C = Fn3207(m, B, d, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, c+48)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if C == -1 {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if o&254 != 2 {
		i = 0
		goto c
	}
	i = base.B2i32(o == 3)
c:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = i
j:
	m.G0 = c + 80
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
d:
	p = 0
	goto j
e:
	base.MemoryCopy(m, k, l1, e)
	goto f
g:
	base.MemoryCopy(m, l, l2, g)
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 16
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, 8, 2, 1, 39, 8719105, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
	goto c
}
func Fn2671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, h, o, g, p, d, e, q, i, j, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, k int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	h = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, f, f, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = f
d:
	if d != 0 {
		goto e
	}
f:
	k = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	g = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	d = g
	goto d
e:
	m.StepsLeft = b - 1
	e = Fn4986(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 6 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 6 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 0, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 6 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 0, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 6 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 0, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V == 4 {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 6 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, 0, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aj == 6 {
		goto t
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+76))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 0, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aq == 6 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn2670(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = e
	goto g
b:
	m.StepsLeft = b - 1
	Fn2670(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2672(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	goto m
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ar
	goto w
}
func Fn2672(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, y, k, z, d, l, A, n, B, e, o, C, p, D, f int32
	var q, E, r, F, g, s, G, t, H, h, u, I, v, J, i, w int32
	var K, x, L, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	p = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	if o&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	r = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	t = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto f
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	v = I - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto g
	}
	if u&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w&64 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	x = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto h
	}
	if w&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4930(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
m:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
n:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
o:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn2727(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, K, y, L, r, N, O, z, A, P, s, h, f, Q, t, i int32
	var R, B, C, u, v, D, E, S, T, F, j, G, k, H, U, V int32
	var w, I, W, l, n, o, p, q, X, x, d, e, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, J, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, c, ax, ay, az int32
	_, _, _ = ah, am, ay
	g = 0
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	r = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	z = 1
	m.StepsLeft = a - 1
	A = Fn689(m, r, z)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if A != 0 {
		s = A
		goto f
	}
	l = 4
	n = r
	o = z
	p = g
	q = 9
c:
	m.StepsLeft = a - 1
	Fn672(m, q, o, p, l, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	d = s + 16
	e = *(*int32)(unsafe.Add(b, uint32(s)+12))
	Y = *(*int32)(unsafe.Add(b, uint32(x-8)))
	switch Y - 3 {
	case 0:
		goto i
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
	m.StepsLeft = a - 1
	Z = Fn2626(m, d, e, 32, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
b:
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
g:
	y = 2
	m.StepsLeft = a - 1
	Fn671(m, y, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		l = g
		n = g
		o = g
		p = g
		q = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	h = l0 - -64
	f = *(*int32)(unsafe.Add(b, _consts[69]))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Q == 8 {
		goto r
	}
	w = f
s:
	I = 2
	if w == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(b, uint32(w)+4))
	l = 0
	n = h
	o = I
	p = W + 16
	q = 3
	goto c
h:
	O = *(*int32)(unsafe.Add(b, uint32(r)))
	s = O
	goto f
r:
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if f == 0 {
		x = t
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(t)+16))
	if i == f {
		x = t
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if R&1 != 0 {
		goto u
	}
	F = i
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(j == f)
	if j == f {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto v
	}
	k = G
e:
	H = k
w:
	if H != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(b, _consts[69]))
	w = V
	goto s
u:
	B = *(*int32)(unsafe.Add(b, uint32(i)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	u = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = C - 1
	D = 0
	E = base.B2i32(v != D)
	if v == D {
		k = E
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(i)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+u)))
	if T != f {
		C = v
		u = u + 4
		goto z
	}
	k = E
	goto e
y:
	H = 0
	goto w
x:
	U = *(*int32)(unsafe.Add(b, uint32(h)))
	x = U
	goto d
t:
	l = 18
	n = h
	o = I
	p = g
	q = 9
	goto c
p:
	m.StepsLeft = a - 1
	av = Fn2626(m, d, e, 2, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	goto b
o:
	m.StepsLeft = a - 1
	at = Fn2626(m, d, e, 128, 1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
	goto b
n:
	m.StepsLeft = a - 1
	ar = Fn2626(m, d, e, 8, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	goto b
m:
	m.StepsLeft = a - 1
	ap = Fn2626(m, d, e, 4, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto b
l:
	ah = 12710607
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	J = 16
	aj = ai | J
	*(*uint8)(unsafe.Add(b, _consts[70])) = uint8(aj)
	m.StepsLeft = a - 1
	ak = Fn2626(m, d, e, J, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 12710607
	an = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	ao = an & 239
	*(*uint8)(unsafe.Add(b, _consts[70])) = uint8(ao)
	c = ak
	goto b
k:
	m.StepsLeft = a - 1
	af = Fn2627(m, d, e)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto b
j:
	m.StepsLeft = a - 1
	ad = Fn2626(m, d, e, 16, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto b
i:
	m.StepsLeft = a - 1
	ab = Fn2627(m, d, e)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
q:
	ax = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	ay = Fn506(m, ax, 8404293, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, R, x, k, l, n, o, S, T, y, z, p int32
	var e, A, q, B, r, U, s, V, W, C, X, D, E, F, Y, t int32
	var G, u, Z, v, aa, ab, H, ac, I, J, K, ad, ae, f, w, L int32
	var N, g, O, P, Q, af int32
	_, _ = V, aa
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(h == 9)|base.B2i32(h == 32) != 0 {
		goto i
	}
	d = 1
	i = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i & 255
	switch j - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		goto k
	default:
	}
	if j == 0 {
		goto b
	}
	if j == 58 {
		goto l
	}
k:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c+d))))
	d = d + 1
	i = R
	goto j
m:
	m.StepsLeft = a
	return -1
i:
	c = c + 1
	goto a
c:
	g = L
	O = N
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = O & 255
	switch P - 10 {
	case 0, 3:
		goto o
	case 1, 2:
		c = g
		goto a
	default:
	}
	if P != 0 {
		c = g
		goto a
	}
	goto m
d:
	f = c + d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch w - 10 {
	case 0, 3:
		goto q
	case 1, 2:
		goto e
	default:
	}
	if w != 0 {
		goto e
	}
q:
	L = f
	N = w
	goto c
b:
	L = c + d - 1
	N = i
	goto c
l:
	if d != 20 {
		goto d
	}
	x = 8664874
	if c == x {
		goto r
	}
	k = c
	l = x
	n = 20
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto t
	}
	o = 1
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[6]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[6]))))
	if y == z {
		k = k + o
		l = l + o
		n = n - o
		goto s
	}
	p = y - z
f:
	if p != 0 {
		goto d
	}
	e = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+e))))
	switch A - 10 {
	case 0, 3:
		goto g
	case 1, 2:
		goto v
	default:
	}
	if A == 0 {
		goto g
	}
v:
	e = e + 1
	goto u
r:
	p = 0
	goto f
t:
	p = 0
	goto f
w:
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q != 0 {
		goto x
	}
	s = e
y:
	m.StepsLeft = a - 1
	V = Fn5011(m, l1, s, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	X = *(*int32)(unsafe.Add(b, uint32(C)+12))
	D = s
	E = C
	F = X
z:
	if e != 0 {
		goto A
	}
B:
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(Y)+12)) = D
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(b, uint32(t)+12))
	u = G + 2
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(u) < uint32(Z) {
		I = u
		J = G
		K = t
		goto D
	}
	v = u
E:
	m.StepsLeft = a - 1
	aa = Fn5011(m, l1, v, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	ac = *(*int32)(unsafe.Add(b, uint32(H)+12))
	I = v
	J = ac
	K = H
D:
	ad = 2573
	*(*uint16)(unsafe.Add(b, uint32(J+K)+16)) = uint16(ad)
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(ae)+12)) = I
	m.StepsLeft = a
	return 0
g:
	goto w
x:
	B = *(*int32)(unsafe.Add(b, uint32(q)+12))
	r = B + e
	U = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(r) < uint32(U) {
		D = r
		E = q
		F = B
		goto z
	}
	s = r
	goto y
h:
	m.StepsLeft = a
	return 0
A:
	base.MemoryCopy(m, E+F+16, c, e)
	goto B
C:
	v = 2
	goto E
e:
	f = f + 1
	goto p
o:
	Q = g + 1
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	g = Q
	O = af
	goto n
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, c, l, n, D, i, E, o, p, F, G, q, r, s, t int32
	var H, I, u, v, w, x, d, J, y, e, K, L, j, N, O, P int32
	var Q, R, S, T, U, V, W int32
	var f, g, X, Y, z, A, B, h int64
	_ = K
	k = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(l) {
		goto f
	}
	if l == 0 {
		x = 1
		goto b
	}
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 4 {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	F = Fn696(m, i, c+12, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	q = p
	r = 9
	s = i
i:
	t = 0
	m.StepsLeft = b - 1
	Fn672(m, r, q, t, t, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	d = c + 16
	switch x - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	j = -1
d:
	if j == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	N = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606455, 16, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606494, 15, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606472, 16, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606510, 15, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
e:
	v = 1
	if u == v {
		goto m
	}
	w = v
n:
	x = w
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = I
	goto e
f:
	n = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		q = 0
		r = n
		s = k
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	u = o
	goto e
m:
	w = 2
	goto n
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	j = 0
	goto d
j:
	J = m.G0
	y = 16
	e = J - y
	m.G0 = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	K = Fn10427(m, 1, g, e+8)
	a = m.M
	b = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, _consts[72]))
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	z = Y - X
	A = 1000000000
	B = base.I64_div_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	L = base.I32_div_u_s(base.I32_wrap_i64(z-B*A), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(L)
	j = 0
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2877(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, u, K, v, k, L, N, w, x, O, y, z, A, B, P int32
	var i, l, Q, g, R, n, C, D, j, c, d, E, o, F, e, f int32
	var G, p, H, q, S, T, h, I, r, U, V, s int32
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != t {
		goto k
	}
	k = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn689(m, k, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if x != 0 {
		i = x
		goto d
	}
	y = w
	z = 9
	A = k
	B = 4
m:
	m.StepsLeft = b - 1
	Fn672(m, z, y, 0, B, A)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	g = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = 16
	D = i + C
	j = g + C
	c = n
	d = n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = c + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if o != 61 {
		goto o
	}
	F = c + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	if e == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	if f == 0 {
		goto b
	}
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto b
	}
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 6) == 0 {
		goto b
	}
	G = e - 48
	if uint32(G) <= 9 {
		p = G
		goto e
	}
	if uint32(e-65) <= 5 {
		goto p
	}
	p = e - 87
e:
	H = f - 48
	if uint32(H) <= 9 {
		q = H
		goto f
	}
	if uint32(f-65) <= 5 {
		goto q
	}
	q = f - 87
f:
	S = base.I32_extend8_s(p)<<4 | base.I32_extend8_s(q)
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(S)
	s = c + 3
g:
	c = s
	d = d + 1
	goto a
k:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		v = 0
		y = v
		z = t
		A = 0
		B = v
		goto m
	}
c:
	m.StepsLeft = b
	return
l:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	i = N
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	m.StepsLeft = b
	return
b:
	h = c + 17
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = h + i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch r - 9 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3:
		goto j
	case 4:
		goto s
	default:
	}
	if r == 32 {
		goto h
	}
	if r != 0 {
		goto j
	}
	c = h - 16
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(T)
	m.StepsLeft = b
	return
o:
	if o == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(o)
	s = c + 1
	goto g
p:
	p = e - 55
	goto e
q:
	q = f - 55
	goto f
j:
	V = 61
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(V)
	s = F
	goto g
i:
	c = h - 15
	goto a
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	if U != 10 {
		goto i
	}
	c = h - 14
	goto a
h:
	h = h + 1
	goto r
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, e, G, o, H, p, I, J, g, K, L, N, O, q, r int32
	var s, t, P, u, v, w, Q, h, i, j, k, R, l, S, T, d int32
	var x, y, n, z, A, B, U, V, W, C, X, c, Y, Z, aa, ab int32
	var D, ac, ad, E int32
	f = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto g
	}
	p = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 9 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	if q != 0 {
		goto j
	}
	r = 9
k:
	if q != 0 {
		goto l
	}
	s = 14
m:
	h = r
	i = p
	j = s
	k = 1
d:
	m.StepsLeft = b - 1
	Fn672(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = m.G0
	d = T - 80
	m.G0 = d
	x = 12
	y = 0
	base.MemoryFill(m, d+x, y, int32(68))
	n = e + x
	if n != 0 {
		goto n
	}
	z = y
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(z)
	if l != 0 {
		goto p
	}
	A = 5
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	m.StepsLeft = b - 1
	B = Fn3129(m, t, 7, 0, d+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	C = B
s:
	m.G0 = d + 80
	m.StepsLeft = b - 1
	Fn3053(m, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	l = base.B2i32(w != 0)
	goto c
w:
	l = 0
	goto c
g:
	o = 2
	m.StepsLeft = b - 1
	Fn671(m, o, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = 1
		i = f
		j = f
		k = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch P - 2 {
	case 0:
		goto w
	case 1:
		l = 1
		goto c
	default:
	}
	u = 2
	v = l0 - -64
	m.StepsLeft = b - 1
	w = Fn693(m, v, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 2 {
		goto v
	}
	h = 9
	i = v
	j = u
	k = 2
	goto d
h:
	J = *(*int32)(unsafe.Add(a, _consts[61]))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == N {
		goto e
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	r = 1
	goto k
l:
	s = 0
	goto m
n:
	z = 2
	goto o
p:
	A = 6
	goto q
r:
	if n != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(d)+72))
	C = W
	goto s
x:
	V = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	goto y
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != 0 {
		goto A
	}
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != 0 {
		goto z
	}
	goto u
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad&64 != 0 {
		goto D
	}
	E = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
A:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Z != 0 {
		goto C
	}
	goto B
D:
	E = 6
	goto E
}
func Fn2899(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, r, F, G, H, c, I, s, d, J, e, K, L, t, u, N int32
	var v, O, w, n, x, o, y, z, A, B, P, C, D, p, E, f int32
	var g, q, Q, R, h, i, j, k, S, T, U, V, W, X, Y, Z int32
	l = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == 2 {
		goto e
	}
	c = r
f:
	if uint32(c-5) <= 4294967292 {
		goto g
	}
	s = l0 + 48
	d = 9
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != d {
		goto h
	}
	e = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch K - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	t = 2
	m.StepsLeft = a - 1
	u = Fn689(m, e, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	v = u
l:
	w = v
	n = 0
m:
	if c == 2 {
		goto n
	}
	o = l0 + 80
	y = 0
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if z != 6 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(o)))
	if C == 0 {
		p = y
		goto d
	}
	D = C
p:
	p = D + 16
d:
	if c == 4 {
		goto q
	}
	E = 0
r:
	f = p
	g = E
s:
	m.StepsLeft = a - 1
	q = Fn2898(m, s)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8402572, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
t:
	if n != 0 {
		goto u
	}
	if f == 0 {
		goto v
	}
	if g == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn3165(m, q, w+16, f, g)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
b:
	m.StepsLeft = a - 1
	Fn672(m, j, h, 0, k, i)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4464(m, 8192, 8601432, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[58]))
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	c = H
	goto f
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn671(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = l
	i = l
	j = 1
	k = 0
	goto b
h:
	h = 1
	i = s
	j = d
	k = 14
	goto b
k:
	h = t
	i = e
	j = d
	k = 26
	goto b
j:
	O = *(*int32)(unsafe.Add(b, uint32(e)))
	w = l
	n = O
	goto m
i:
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	v = L
	goto l
n:
	x = 0
	f = x
	g = x
	goto s
o:
	if z == 1 {
		p = y
		goto d
	}
	A = 3
	m.StepsLeft = a - 1
	B = Fn689(m, o, A)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if B != 0 {
		D = B
		goto p
	}
	h = A
	i = o
	j = d
	k = 5
	goto b
q:
	E = l0 + 96
	goto r
u:
	if f != 0 {
		goto x
	}
	if g != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	V = Fn2900(m, q, n)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
x:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8397620, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	Fn679(m, 4, 8397684, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
v:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8526025, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return
w:
	m.StepsLeft = a - 1
	Fn679(m, 4, 8526091, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2948(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, p, T, q, U, r, j, V, s, W, t, u, v, w, X int32
	var k, Y, e, Z, aa, l, ab, f, ac, x, ad, y, ae, z, A, af int32
	var n, ag, g, ah, B int32
	var ai, o, h float64
	var C, D, E, F, G, H, I, aj, J, ak, al, K, am, an, i, ao int64
	var L, ap, N, O, P, Q, aq, ar, as, R, S, at int64
	_ = Z
	d = m.G0
	c = d + -64
	m.G0 = c
	p = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != p {
		goto e
	}
	j = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 5 {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	o = Fn699(m, j, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		h = o
		goto c
	}
	t = s
	u = j
	v = 9
	w = 20
g:
	m.StepsLeft = b - 1
	Fn672(m, v, t, 0, w, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	k = d + -32
	Y = m.G0
	e = Y - 16
	m.G0 = e
	if k != 0 {
		goto h
	}
i:
	m.G0 = e + 16
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	l = d + -16
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	x = Fn10427(m, ac, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(l))) = I
	aj = G - I*H
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(aj)
k:
	m.G0 = f + 16
	if base.F64_le(h, float64(1.8446744073e+10))&base.F64_ge(h, float64(0)) == 0 {
		goto l
	}
	J = base.I64_trunc_sat_f64_u(base.F64_mul(h, float64(1e+09)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	K = ak*1000 + al*1000000000
	if uint64(J) < uint64(K) {
		goto m
	}
	am = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	an = *(*int64)(unsafe.Add(a, uint32(c)+48))
	i = J - K
	ao = base.I64_div_u_s(i, int64(1000000000))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	L = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.I64_rem_u_s(L, int64(1000000000))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(ap)
	m.StepsLeft = b - 1
	z = Fn10419(m, d+-48)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto o
	}
	A = 0
p:
	if A == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	if af != 27 {
		goto q
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = N
	n = d + -16
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	B = Fn10427(m, ah, 1, g+8)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	P = 1000000000
	Q = base.I64_div_u_s(O, P)
	*(*int64)(unsafe.Add(a, uint32(n))) = Q
	aq = O - Q*P
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(aq)
s:
	m.G0 = g + 16
	ar = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	as = *(*int64)(unsafe.Add(a, uint32(c)+48))
	R = ar - am + (as-an)*1000000000
	if uint64(i) <= uint64(R) {
		goto d
	}
	S = i - R
	at = base.I64_div_u_s(S, int64(1000000000))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	L = S
	goto n
e:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		r = 0
		t = r
		u = 0
		v = p
		w = r
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	ai = *(*float64)(unsafe.Add(a, uint32(j)))
	h = ai
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	Z = Fn10427(m, 0, 1000, e+8)
	a = m.M
	b = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(k))) = E
	aa = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aa)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[66])) = x
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 18446744073
	m.StepsLeft = b - 1
	Fn679(m, 1, 8401900, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	y = 0
	m.StepsLeft = b - 1
	Fn10345(m, y, 2, 8551476, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	goto t
o:
	*(*int32)(unsafe.Add(a, _consts[66])) = z
	A = -1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[66])) = B
	goto s
}
func Fn2957(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, c, k, A, T, l, U, V, n, B, C, W, D, E, X int32
	var Y, o, p, q, r, s, Z, F, aa, ab, G, ac, f, t, ad, ae int32
	var u, af, ag, ah, v, d, g, ai, H, I, w, x, J, K, aj, ak int32
	var L, i, N, j, O, al, am, P, h, Q, an, ao, y, z, R, ap int32
	var aq, ar int32
	var as, at int64
	e = 0
	S = m.G0
	c = S - 96
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	if k == e {
		goto j
	}
	l = l0 + 48
	m.StepsLeft = b - 1
	U = Fn707(m, l, c+32, c+12, c+80)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn708(m, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = k - 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	if D != 0 {
		goto l
	}
	E = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if X&8 == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	o = 10
	p = k
	q = Y
	r = l
	s = e
g:
	m.StepsLeft = b - 1
	Fn672(m, o, p, q, s, r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F != 0 {
		goto o
	}
p:
	G = 0
	m.StepsLeft = b - 1
	Fn4470(m, G, 8533325, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	A = 1
	m.StepsLeft = b - 1
	Fn671(m, A, -1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		o = A
		p = 0
		q = e
		r = e
		s = e
		goto g
	}
a:
	m.StepsLeft = b
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if n != 0 {
		goto q
	}
	B = 12
r:
	if n != 0 {
		goto s
	}
	C = 9
t:
	o = C
	p = 1
	q = n
	r = l
	s = B
	goto g
q:
	B = 0
	goto r
s:
	C = 2
	goto t
l:
	E = l0 - -64
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 80
	f = l0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if ad == 8 {
		goto w
	}
	if t != 0 {
		v = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != 0 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = ah
	goto v
o:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto u
	}
	goto p
c:
	m.StepsLeft = b - 1
	al = Fn3203(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if P == 0 {
		goto b
	}
	if P != 10 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q - 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = z
	if R&65280 == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aq + 1
d:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	at = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = at
	goto b
i:
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == 0 {
		goto c
	}
	if d != g {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	goto c
h:
	d = 0
	goto i
C:
	d = v
	goto i
e:
	goto C
w:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = ae
	goto e
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != 1 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ag != 0 {
		v = 0
		goto e
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ai&1 != 0 {
		goto D
	}
	L = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(i == g)
	if i == g {
		j = N
		goto f
	}
	if i != 0 {
		L = i
		goto E
	}
	j = N
f:
	O = j
F:
	if O == 0 {
		goto c
	}
	goto B
D:
	H = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if H == 0 {
		goto G
	}
	I = H + 1
	w = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = I - 1
	J = 0
	K = base.B2i32(x != J)
	if x == J {
		j = K
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+w)))
	if ak != g {
		I = x
		w = w + 4
		goto H
	}
	j = K
	goto f
G:
	O = 0
	goto F
z:
	as = *(*int64)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = as
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2979(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, b, z, A, B, C, o, D, p, h, E, i, F, q, r, G int32
	var H, f, j, I, J, k, s, l, t, K, L, n, u, N, v, d int32
	var O, w, P, e, Q, R, x, S int32
	var g int64
	y = m.G0
	b = y - 112
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	m.StepsLeft = c - 1
	A = Fn709(m, z, 8686514, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto c
	}
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 12716880 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto b
	}
	r = 0
	m.StepsLeft = c - 1
	G = Fn4981(m, q, 16, r)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	f = 8
	j = r
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(I) <= uint32(j) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = J + f
	s = 8
	l = *(*int32)(unsafe.Add(a, uint32(k-s)))
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(k-t)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = L + f
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n-t))) = K
	*(*int32)(unsafe.Add(a, uint32(n-s))) = l
	if u&65280 != 0 {
		goto l
	}
m:
	f = f + 16
	j = j + 1
	goto k
e:
	m.StepsLeft = c - 1
	o = Fn4963(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, o, p, int32(156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	goto j
b:
	v = *(*int32)(unsafe.Add(a, _consts[74]))
	if v != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	d = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1145
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	P = m.G0
	e = P - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1146
	m.StepsLeft = c - 1
	Fn70(m, 12725924, e+8)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = e + 16
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	x = R
o:
	m.StepsLeft = c - 1
	Fn70(m, x, b+80)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
l:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	goto m
n:
	x = v
	goto o
}
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, T, c, A, B, k, f, l, g, n, C, U, V, o, D, E int32
	var F, p, q, W, X, Y, G, H, r, h, s, i, t, I, Z, aa int32
	var u, J, K, L, v, w, ab, ac, ad, N, j, ae, af, O, x, ag int32
	var ah, ai, P, Q, aj, ak, al, y, am, an, ao, ap, z, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, R, S, aG int32
	var e int32
	_ = au
	d = 0
	T = m.G0
	c = T - 480
	m.G0 = c
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	A = 8682370
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 0 {
		goto e
	}
	F = A
f:
	p = F
	q = 0
c:
	m.StepsLeft = a - 1
	W = Fn10497(m, q)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	Y = Fn10497(m, X)
	b = m.M
	a = m.StepsLeft
	G = 8682370
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if H != 0 {
		goto g
	}
	L = G
h:
	v = L
	w = 0
d:
	m.StepsLeft = a - 1
	ab = Fn10497(m, w)
	b = m.M
	a = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	m.StepsLeft = a - 1
	ad = Fn10497(m, ac)
	b = m.M
	a = m.StepsLeft
	if W-Y != 0 {
		goto i
	}
	N = 7
j:
	j = l1 + N
	m.StepsLeft = a - 1
	ae = Fn1424(m, j)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		e = d
		goto b
	}
	if ab-ad != 0 {
		goto k
	}
	O = 7
l:
	x = l2 + O
	m.StepsLeft = a - 1
	ag = Fn1424(m, x)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn10455(m, j, x)
	b = m.M
	a = m.StepsLeft
	if ai == -1 {
		goto m
	}
	R = 1
	S = 0
	m.StepsLeft = a - 1
	Fn2994(m, R, S, S)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = R
b:
	m.G0 = c + 480
	m.StepsLeft = a
	return e
e:
	k = l1 + 1
	f = A
	l = 6
	g = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = 0
	if base.B2i32(n == C)|base.B2i32(l == C) != 0 {
		p = f
		q = g
		goto c
	}
	if g != n {
		goto o
	}
p:
	o = 1
	D = f + o
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E != 0 {
		k = k + o
		f = D
		l = l - o
		g = E
		goto n
	}
	F = D
	goto f
o:
	m.StepsLeft = a - 1
	U = Fn10497(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn10497(m, n)
	b = m.M
	a = m.StepsLeft
	if U != V {
		p = f
		q = g
		goto c
	}
	goto p
g:
	r = l2 + 1
	h = G
	s = 6
	i = H
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	I = 0
	if base.B2i32(t == I)|base.B2i32(s == I) != 0 {
		v = h
		w = i
		goto d
	}
	if i != t {
		goto r
	}
s:
	u = 1
	J = h + u
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if K != 0 {
		r = r + u
		h = J
		s = s - u
		i = K
		goto q
	}
	L = J
	goto h
r:
	m.StepsLeft = a - 1
	Z = Fn10497(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn10497(m, t)
	b = m.M
	a = m.StepsLeft
	if Z != aa {
		v = h
		w = i
		goto d
	}
	goto s
i:
	N = 0
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	O = 0
	goto l
m:
	P = *(*int32)(unsafe.Add(b, _consts[66]))
	if P == 75 {
		goto t
	}
	m.StepsLeft = a - 1
	aD = Fn824(m, P, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = aD
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8461360, c - -64)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = d
	goto b
t:
	Q = 0
	m.StepsLeft = a - 1
	aj = Fn3100(m, j, x, Q, Q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	aA = Fn824(m, az, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aA
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 0, 32, 8461360, c+48)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = d
	goto b
u:
	m.StepsLeft = a - 1
	al = Fn10672(m, j, c+80, 0)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	aw = Fn824(m, av, c+224, 256)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = aw
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 0, 28, 8461360, c+32)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = d
	goto b
v:
	*(*int32)(unsafe.Add(b, _consts[66])) = 52
	y = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	am = Fn824(m, y, c+224, 256)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = am
	ao = base.B2i32(y != 63)
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, ao, 31, 8461360, c+16)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if y != 63 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = 52
	z = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	aq = Fn824(m, z, c+224, 256)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = aq
	as = base.B2i32(z != 63)
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, as, 31, 8461360, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if z != 63 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	au = Fn10452(m, j)
	b = m.M
	a = m.StepsLeft
	e = 1
	goto b
}
func Fn3074(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, J, j, K, r, s, L, t, k, u, N, O, v, q, P int32
	var Q, w, x, R, y, S, z, A, B, T, h, C, D, E, F, d int32
	var e, f, g, U, l, i, G, V, W, X, Y, H, I, Z, n, o int32
	var aa, ab, ac, ad, ae int32
	c = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(p-5) <= 4294967292 {
		goto h
	}
	j = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K != 6 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)))
	if t != 0 {
		k = t
		goto d
	}
	v = 0
j:
	q = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if P == 6 {
		goto k
	}
	w = 2
	m.StepsLeft = a - 1
	x = Fn689(m, q, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		y = x
		goto e
	}
	d = q
	e = 9
	f = 4
	g = w
b:
	m.StepsLeft = a - 1
	Fn672(m, e, g, 0, f, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	G = 16
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(b, _consts[63]))
	if H != 0 {
		n = H
		goto f
	}
	m.StepsLeft = a - 1
	I = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[63])) = I
	n = I
f:
	m.StepsLeft = a - 1
	o = Fn3160(m, v+G, y+G, l|8, 0, n)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3051(m, n)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(b, uint32(o)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = ac
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(o)+64)))
	ae = ad | 16
	*(*uint16)(unsafe.Add(b, uint32(o)+64)) = uint16(ae)
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn671(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		d = c
		e = 1
		f = c
		g = c
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	u = 16
	N = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	O = Fn10596(m, k+u)
	b = m.M
	a = m.StepsLeft
	if N == O {
		v = k
		goto j
	}
	d = j
	e = 9
	f = u
	g = 1
	goto b
i:
	r = 1
	m.StepsLeft = a - 1
	s = Fn689(m, j, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s != 0 {
		k = s
		goto d
	}
	d = j
	e = 9
	f = 16
	g = r
	goto b
e:
	if p == 2 {
		goto n
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch S - 2 {
	case 0:
		goto o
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
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if B == 2 {
		goto p
	}
	h = base.B2i32(B != 0)
g:
	C = 4
	if p != C {
		l = h
		i = c
		goto c
	}
	D = l0 + 96
	E = 9
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if F == E {
		goto q
	}
	if F == 1 {
		l = h
		i = c
		goto c
	}
	d = D
	e = E
	f = 15
	g = C
	goto b
k:
	Q = *(*int32)(unsafe.Add(b, uint32(q)))
	y = Q
	goto e
n:
	l = 0
	i = c
	goto c
o:
	h = 0
	goto g
p:
	d = A
	e = 9
	f = 2
	g = z
	goto b
q:
	l = h
	i = D
	goto c
l:
	W = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	X = Fn85(m, i, 8403716, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = X
	goto f
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn3512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, l, n, G, H, f, I, o, J, p, q, K, h, L, N int32
	var i, O, P, Q, R, S, T, r, c, U, V, s, W, X, t, Y int32
	var Z, aa, u, ab, ac, v, d, w, x, y, ad, j, z, ae, g, af int32
	var A, B, C, ag, k, ah, D, ai, E, aj, ak, al int32
	var am int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + F
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + l
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if G == 0 {
		goto h
	}
	f = n
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch I - 8 {
	case 0:
		p = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, e, l0+R, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	d = 12715888
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		g = d
		goto e
	}
	if w&255 == 10 {
		goto m
	}
	j = d
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
	g = j
e:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+A))) = am
	B = af
	C = A
o:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = B
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ah == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ai - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 56
h:
	m.StepsLeft = b - 1
	Fn3270(m, l, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		f = 12715888
		goto i
	}
a:
	m.StepsLeft = b
	return 0
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 10 {
		goto p
	}
	s = f
q:
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, r, s, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	v = 0
	if base.B2i32(ac == v)|base.B2i32(t == v) != 0 {
		goto b
	}
	d = t
	goto l
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		r = i
		c = i
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = 0
	C = Q
	goto o
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto k
	}
	p = o + 8
	goto d
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = N
	c = 0
	goto g
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	s = V + 8
	goto q
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if ad == 0 {
		g = y
		goto e
	}
	j = y
	goto n
}
func Fn3515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, k, l, K, L, f, N, n, O, o, p, q, r, s, P int32
	var Q, h, t, R, u, v, S, T, w, U, V, i, W, X, Y, x int32
	var c, Z, aa, y, ab, ac, z, ad, ae, af, A, ag, ah, B, d, C int32
	var D, E, ai, j, F, aj, g, ak, G, H, I, al int32
	var am int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if K == 0 {
		goto g
	}
	f = l
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch N - 8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3270(m, u, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 12715888
l:
	m.StepsLeft = b - 1
	Fn3488(m, e, w, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	d = 12715888
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		g = d
		goto e
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
	g = j
e:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+G))) = am
	H = G
	I = ak
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = I
b:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 56
g:
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		f = 12715888
		goto h
	}
a:
	m.StepsLeft = b
	return 0
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z == 10 {
		goto q
	}
	y = f
r:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	z = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, x, y, 0)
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
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(ah == B)|base.B2i32(z == B) != 0 {
		goto b
	}
	d = z
	goto m
s:
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i != 0 {
		x = i
		c = i
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = Y
	I = 0
	goto p
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3270(m, q, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	h = 12715888
	t = Q
u:
	if t&255 != 6 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	x = R
	c = 0
	goto f
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if O != 8 {
		goto j
	}
	o = n + 8
	goto d
t:
	h = r
	t = s
	goto u
k:
	w = v
	goto l
q:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aa + 8
	goto r
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ai == 0 {
		g = E
		goto e
	}
	j = E
	goto o
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, c, v, w, x, e, f, h, o, y, z, d, A, B, i int32
	var C, D, E, F, G, H, I, J, p, K, L, N, j, q, O, k int32
	var P, Q, R, g, S, T, U, V, W, X, Y, l, Z, r, aa, s int32
	var ab, ac, ad, t, ae int32
	n = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	if l1 == n {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w != 0 {
		e = l1
		goto d
	}
	m.StepsLeft = b - 1
	Fn3263(m, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 12715888
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if h&6 != 0 {
		goto i
	}
	if h != 8 {
		goto j
	}
	o = l3 + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y != 0 {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn3270(m, f, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 12715888
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.StepsLeft = b - 1
	i = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, 0, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
	R = m.G0
	g = R - 16
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8397467, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = g + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+W)+8)) = 1
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if X&6 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	l = l3 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Z == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = ad - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if t == 0 {
		goto l
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	e = 0
	goto d
a:
	m.StepsLeft = b
	return
i:
	d = l3 + f
	goto b
j:
	if h != 1 {
		d = n
		goto b
	}
	d = f
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[76])))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, i, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto m
	}
n:
	p = c + 16
	if p == i {
		goto o
	}
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if L == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = l3 + N
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if q&65280 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
g:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, l0, e, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4647(m, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
l:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, o, z, A, B, C, d, D, E, F, g, k, G, p, q int32
	var H, r, I, J, K, c, s, e, L, N, t, O, P, u, Q, h int32
	var l, R, S, v, w, T, n, x, U, i, V, j int32
	var W, X int64
	y = m.G0
	f = y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = l0 + 4
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3289(m, o, A, f+12, B+C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(k) <= 12 {
		goto f
	}
	p = k - 1
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(q) <= uint32(p) {
		goto g
	}
	r = p
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+r*20)+11)))
	if J&6 == 0 {
		goto b
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + K
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	u = P
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	j = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = E
	goto c
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + Q
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		goto l
	}
	if l&65280 == 0 {
		i = h
		goto d
	}
	if l&255 == 10 {
		goto m
	}
	n = h
n:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	i = n
d:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	j = l1 + 28
	goto c
f:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if int32(uint32(G)>>(uint(k<<1)%32))&192 != 0 {
		goto i
	}
	goto b
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if H&64 == 0 {
		goto b
	}
	r = q
	goto h
j:
	if s == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	u = e
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = S + 28
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = v + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if T == 0 {
		i = w
		goto d
	}
	n = w
	goto n
}
func Fn3798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, h, p, q, y, z, g, A, B, c, C, r, D, s int32
	var i, E, F, t, G, e, k, H, I, l, J, K, L, f, N, O int32
	var j, P, Q, R, S, T, n, u, o, U, V, W, X, v, Y, Z int32
	var aa int32
	var ab int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y == 0 {
		goto f
	}
	g = q
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch C - 8 {
	case 0:
		s = h
		goto d
	default:
	case 2:
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn3488(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aa + 28
f:
	m.StepsLeft = b - 1
	Fn3270(m, p, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = 12715888
		goto g
	}
b:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	t = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = t
	k = t
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 1, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 15 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if D != 8 {
		goto i
	}
	s = r + 8
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	u = A & 3
	if u == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if U&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3269(m, c, n, o, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = F
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	f = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if c == f {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	if S == 0 {
		n = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P != 1 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn4974(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, z, c, g, h, o, p, A, q, i, B, C, D int32
	var E, r, F, e, k, G, H, l, I, J, K, f, L, N, j, O int32
	var P, Q, R, S, s, T, U, t, V, W, n, X, u, Y, v, Z int32
	var aa, ab int32
	var ac int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	g = l0 + y
	h = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch o - 8 {
	case 0:
		q = h
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if o != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if X == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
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
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ab + 28
g:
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
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 15 {
		s = l
		goto h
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
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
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
k:
	m.StepsLeft = b - 1
	r = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = r
	k = r
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = C
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
j:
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
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	if R == 0 {
		s = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O != 1 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = ac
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
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, A, c, i, o, p, B, q, g, j, C, D, E int32
	var r, F, e, k, G, H, l, I, J, K, f, L, N, h, O, P int32
	var Q, R, s, t, S, T, u, U, V, n, W, v, X, w, Y, Z int32
	var aa int32
	var ab int64
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + A
	i = l0 + y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o - 8 {
	case 0:
		q = i
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if W == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aa + 28
g:
	G = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, 5, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if s == 15 {
		goto k
	}
	if s != 0 {
		t = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	r = Fn4671(m, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = r
	k = r
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	j = l0 + z
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	k = D
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 8 {
		goto d
	}
	q = p + 8
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, k, 5, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == f {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	if R == 0 {
		t = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O != 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ab, ac, d, g, ad, ae, h, D, E, F, af, ag, ah, G, H int32
	var ai, aj, i, I, e, r, J, ak, K, s, L, j, k, al, N, am int32
	var an, O, t, P, u, v, Q, f, w, R, ao, S, x, T, l, n int32
	var ap, U, aq, ar, V, y, W, z, A, X, c, as, at, au, av, o int32
	var aw, ax, p, Y, Z, aa, ay, az, B, aA, aB, aC, aD, aE, aF, q int32
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	if base.B2i32(d == C)|d&1 == C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 16
	H = ah + G
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G0
	i = aj - G
	m.G0 = i
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	r = *(*int32)(unsafe.Add(a, uint32(I)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r+(J|ak)<<2)))
	if K == -1 {
		goto d
	}
	s = K + r
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L == e {
		u = s
		goto e
	}
	j = s
	k = L
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(al != J) != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != am {
		goto f
	}
	m.StepsLeft = b - 1
	an = Fn10583(m, k+16, e+16, N)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		u = j
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto d
	}
	t = O + r
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if P != e {
		j = t
		k = P
		goto m
	}
	u = t
e:
	v = u
n:
	if v == 0 {
		goto o
	}
	X = v
p:
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	if c != 0 {
		goto q
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8715357, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
b:
	m.G0 = i + 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = aF
c:
	m.StepsLeft = b
	return q + 28
l:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + ae
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if D&65280 == 0 {
		q = l1
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&15 != 8 {
		goto r
	}
	F = 0
s:
	if F == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4651(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = l1
	goto c
r:
	F = E & 128
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
	q = l1
	goto c
a:
	m.StepsLeft = b
	return 0
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ax
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if Y&65280 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Z&15 != 8 {
		goto u
	}
	aa = 0
v:
	if aa == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4651(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B&4 != 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+aE))) = c
	goto b
d:
	v = 0
	goto n
o:
	if ai&2048 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	f = *(*int32)(unsafe.Add(a, uint32(H)+16))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(w+(R|ao)<<2)))
	if S == -1 {
		goto i
	}
	x = S + w
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if T == f {
		z = x
		goto j
	}
	l = x
	n = T
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(ap != R) != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U != aq {
		goto k
	}
	m.StepsLeft = b - 1
	ar = Fn10583(m, n+16, f+16, U)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		z = l
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V == -1 {
		goto i
	}
	y = V + w
	W = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if W != f {
		l = y
		n = W
		goto y
	}
	z = y
j:
	A = z
z:
	if A == 0 {
		goto g
	}
	X = A
	goto p
i:
	A = 0
	goto z
u:
	aa = Z & 128
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
	goto h
x:
	if B&16 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B | 16
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3251(m, c, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC & -17
	goto b
}
func Fn3946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, B, h, o, p, C, i, f, q, D, E, F, c, G, H int32
	var I, J, K, L, j, N, O, r, P, Q, R, s, k, g, S, t int32
	var T, U, u, v, w, l, V, n, W, X, d, x, Y, Z, aa, y int32
	var ab, ac, z int32
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + B
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch o - 6 {
	case 0:
		i = h
		goto d
	case 1, 2, 3:
		goto b
	case 4:
		goto f
	default:
	}
	if o == 0 {
		goto g
	}
b:
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8526454, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ac
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
g:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[58]))
	if aa != 0 {
		goto c
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j&1 != 0 {
		goto j
	}
	r = j
k:
	if r != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	s = q
	k = 0
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = g + S + 3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 1 {
		goto n
	}
	w = t
o:
	l = w << 4
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(V-n) < uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = n + l
	d = n
	x = k
q:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	z = l1 + 28
	goto h
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	c = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, e+12, D, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3257(m, I, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if C != 6 {
		goto b
	}
	i = p + 8
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	N = *(*int32)(unsafe.Add(a, _consts[47]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	r = O
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = R
	k = 776
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(u) < uint32(g) {
		goto r
	}
	v = g
s:
	w = U + t - v
	goto o
r:
	v = u
	goto s
p:
	m.StepsLeft = b - 1
	W = Fn3225(m, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	x = k | 262144
	goto q
}
func Fn3952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, O, f, P, Q, u, v, R, S, l, T, U, V, d, c, w int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag, x, ah, ai, aj int32
	var y, z, g, ak, A, B, o, p, C, D, al, am, E, h, F, i int32
	var G, an, q, j, k, ao, H, ap, aq, I, J, K, r, ar, s, as int32
	var at, e, L, au, av, aw, N int32
	t = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	if u == t {
		goto h
	}
	d = u
i:
	c = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if c == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 8 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == aa {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&4 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8698120, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = aw
k:
	m.G0 = f + 16
	m.StepsLeft = b
	return N
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	l = Fn3219(m, R, S, 512)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(U+V))) = l
	d = l
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	w = 0
	m.StepsLeft = b - 1
	Fn4470(m, w, 8463101, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto l
	}
	x = n
m:
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&16 != 0 {
		q = d
		j = t
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 8 {
		goto g
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if d == g {
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ak&1 != 0 {
		goto o
	}
	E = g
p:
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
		goto p
	}
	i = F
d:
	G = i
q:
	if G == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = an
	j = y
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = k + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 1 {
		goto r
	}
	K = H
s:
	r = K << 4
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(ar-s) < uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = s + r
	e = s
	L = j
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	N = l1 + 28
	goto k
l:
	af = *(*int32)(unsafe.Add(a, _consts[47]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+n)))
	x = ag
	goto m
g:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
n:
	q = z
	j = y
	goto f
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto v
	}
	B = A + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		i = D
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+288))
	am = *(*int32)(unsafe.Add(a, uint32(al+o)))
	if am != d {
		B = p
		o = o + 4
		goto w
	}
	i = D
	goto d
v:
	G = 0
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(I) < uint32(k) {
		goto x
	}
	J = k
y:
	K = aq + H - J
	goto s
x:
	J = I
	goto y
t:
	m.StepsLeft = b - 1
	as = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = as
	L = j | 262144
	goto u
}
func Fn3960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, i, O, d, P, c, t, Q, R, S, T, U, V, W, X int32
	var Y, o, Z, aa, u, ab, ac, ad, v, w, j, ae, x, y, p, q int32
	var z, A, af, ag, B, k, C, l, D, ah, ai, aj, E, F, ak, al int32
	var g, f, n, am, G, an, ao, H, I, J, r, ap, s, aq, ar, e int32
	var K, as, at, L int32
	h = 0
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3216(m, h, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if c == 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if R != 8 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == U {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&4 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8698120, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = at
h:
	m.G0 = i + 16
	m.StepsLeft = b
	return L
a:
	m.StepsLeft = b
	return 0
g:
	t = 0
	m.StepsLeft = b - 1
	Fn4470(m, t, 8463101, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto i
	}
	u = o
j:
	if u != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&16 == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 1
	if uint32(E) < uint32(aj&15-E) {
		g = d
		f = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 8 {
		g = F
		f = h
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)+16))
	g = al
	f = h
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	G = n + am + 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an != 1 {
		goto l
	}
	J = G
m:
	r = J << 4
	ap = *(*int32)(unsafe.Add(a, _consts[78]))
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(ap-s) < uint32(r) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = s + r
	e = s
	K = f
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	L = l1 + 28
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	u = aa
	goto j
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ad != 8 {
		goto p
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == j {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto r
	}
	B = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(k == d)
	if k == d {
		l = C
		goto e
	}
	if k != 0 {
		B = k
		goto s
	}
	l = C
e:
	D = l
t:
	if D != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = ah
		f = v
		goto b
	}
p:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
q:
	g = w
	f = v
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if x == 0 {
		goto u
	}
	y = x + 1
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = y - 1
	z = 0
	A = base.B2i32(q != z)
	if q == z {
		l = A
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+p)))
	if ag != d {
		y = q
		p = p + 4
		goto v
	}
	l = A
	goto e
u:
	D = 0
	goto t
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(H) < uint32(n) {
		goto w
	}
	I = n
x:
	J = ao + G - I
	goto m
w:
	I = H
	goto x
n:
	m.StepsLeft = b - 1
	aq = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
	K = f | 262144
	goto o
}
func Fn3988(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, b, E, F, G, H, q, d, r, s, I, i, t, u, j int32
	var J, K, g, k, v, l, L, N, w, O, P, n, h, Q, x, R int32
	var y, z, A, o, S, p, T, U, e, B, V, W, X, Y, Z, aa int32
	var ab, ac, C int32
	f = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	F = Fn769(m, E, f, f, f, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	m.StepsLeft = c - 1
	Fn4472(m, 8460750, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4930(m, aa)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = ac
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return C
a:
	m.StepsLeft = c
	return 0
d:
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	if H != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&4194304 != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 35652360
	k = K
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v != 2 {
		n = v
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto i
	}
	w = l
j:
	if w != 0 {
		n = 2
		goto c
	}
	m.StepsLeft = c - 1
	Fn3282(m, d)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = P
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = h + Q + 3
	if n != 1 {
		goto k
	}
	A = x
l:
	o = A << 4
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(S-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = p + o
	e = p
	B = g
n:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	C = l1 + 28
	goto f
g:
	s = d - 48
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto o
	}
	t = 37748736
p:
	if i != 0 {
		goto q
	}
	u = q
r:
	g = r&8388608 | t
	k = u
	goto b
o:
	t = 37749512
	goto p
q:
	u = i
	goto r
h:
	g = 33554432
	k = q
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[47]))
	N = *(*int32)(unsafe.Add(a, uint32(L+l)))
	w = N
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)+60))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(y) < uint32(h) {
		goto s
	}
	z = h
t:
	A = R + x - z
	goto l
s:
	z = y
	goto t
m:
	m.StepsLeft = c - 1
	T = Fn3225(m, o)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	B = g | 262144
	goto n
}
func Fn4030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, e, D, g, p, q, E, f, r, s, F, t, h, G int32
	var H, i, I, J, K, L, j, d, N, O, k, P, Q, R, S, l int32
	var T, u, v, U, V, W, X, w, Y, Z, n, aa, x, ab, y, ac int32
	var ad, ae, o, af, z, ag, A, ah, ai, aj int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto h
	}
	f = g
	r = p
i:
	switch r&255 - 8 {
	case 0:
		t = f
		goto d
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3488(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aa == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if af == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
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
	m.G0 = c + 16
	m.StepsLeft = b
	return aj + 28
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	m.StepsLeft = b - 1
	k = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4029(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J&6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 0
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if F != 8 {
		goto k
	}
	t = s + 8
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	f = q
	r = E
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	j = H
	d = 0
	goto g
a:
	m.StepsLeft = b
	return 0
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Q == 15 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto o
	}
	v = 0
p:
	m.StepsLeft = b - 1
	Fn3602(m, k, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 1
	goto c
o:
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if T&33554431 != 0 {
		goto q
	}
	u = 0
r:
	v = u
	goto p
q:
	u = l
	goto r
}
func Fn4040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, e, D, g, p, q, E, f, r, s, F, t, h, G int32
	var H, i, I, J, K, j, d, L, N, k, O, P, Q, l, R, u int32
	var v, S, T, U, V, w, W, X, n, Y, x, Z, y, aa, ab, ac int32
	var o, ad, z, ae, A, af, ag, ah int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto h
	}
	f = g
	r = p
i:
	switch r&255 - 8 {
	case 0:
		t = f
		goto c
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3488(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ad == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ah + 28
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
		goto l
	}
	m.StepsLeft = b - 1
	Fn4039(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	if d == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if F != 8 {
		goto k
	}
	t = s + 8
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	f = q
	r = E
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	j = H
	d = 0
	goto f
a:
	m.StepsLeft = b
	return 0
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 15 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto o
	}
	v = 0
p:
	m.StepsLeft = b - 1
	Fn3604(m, k, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 1
	goto g
o:
	R = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if R&33554431 != 0 {
		goto q
	}
	u = 0
r:
	v = u
	goto p
q:
	u = l
	goto r
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, s, t, u, v, w, j, d, g, x, y, e, z, A, B, C int32
	var f, k, h, i, D, l, E, F, G, n, H, o, I, J, p, K int32
	var q, L, N, r int32
	var O, P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if s&2 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if y&16 != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	f = d
	k = g
g:
	if k&255 == 10 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if G == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
	m.StepsLeft = c - 1
	t = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = c
		return t
	}
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J
	goto c
e:
	if g == 10 {
		goto k
	}
	if g == 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	p = e
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto m
f:
	m.StepsLeft = c - 1
	Fn3270(m, j, l0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	f = 12715888
	k = C
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if l&65280 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	goto j
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, f, o, x, y, z, i, d, j, l, A, p, B, C, g int32
	var q, r, s, D, n, t, E, k, F, G, e, H, I, u, J, K int32
	var v, L, N, w, O, P, Q, R int32
	var S, T, U int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if f&6 != 0 {
		i = f
		d = h + l0
		goto c
	}
	if f != 8 {
		goto g
	}
	o = l0 + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x != 0 {
		g = o
		goto d
	}
	m.StepsLeft = b - 1
	Fn3722(m, h, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	i = z
	d = 12715888
c:
	if i&3 == 0 {
		goto h
	}
	j = d
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if base.B2i32(p&65280 == 0)|base.B2i32(B != 1) != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	if w == O {
		goto j
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[81])) = Q
	m.StepsLeft = b - 1
	Fn198(m, c, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G == 10 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = U
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q&65280 == 0 {
		k = g
		goto f
	}
	if q&255 == 10 {
		goto m
	}
	n = g
n:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	k = n
f:
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = S
	goto a
h:
	if i != 8 {
		goto k
	}
	g = d
	goto d
g:
	if f != 1 {
		i = f
		d = 0
		goto c
	}
	j = h
	goto i
b:
	m.StepsLeft = b
	return 0
m:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = r + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if D == 0 {
		k = s
		goto f
	}
	n = s
	goto n
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = T
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	u = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if K == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto a
o:
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn146(m, w, c+88)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, h, y, z, A, B, c, C, D, i, E, n, F, o, G, H int32
	var I, J, g, j, K, L, p, N, d, q, r, O, P, e, Q, R int32
	var s, S, k, T, t, U, u, V, W, f, X, Y, v, Z, aa, w int32
	var ab, l int32
	var ac, ad, ae int64
	x = m.G0
	h = x - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3289(m, l0+4, z, h+12, A+B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L < 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 10 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = f
b:
	l = l1 + 28
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = I
	goto c
g:
	if j == 12 {
		goto i
	}
	d = g
	q = j
j:
	if q&255 == 10 {
		goto k
	}
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	ac = *(*int64)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	s = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	l = l1 + 28
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	d = p
	q = N
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	s = P
	goto l
h:
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v == 0 {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	goto b
m:
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, U, g, c, V, f, k, W, z, l, n, o, A, B int32
	var C, p, D, q, r, X, Y, Z, E, aa, ab, ac, ad, h, ae, af int32
	var ag, ah, ai, F, aj, G, ak, al, s, H, am, an, t, u, ao, I int32
	var v, J, i, j, ap, K, aq, ar, L, w, N, x, y, as, at, au int32
	var O, av, P, Q, aw, R, ax, ay, e int32
	_, _ = ag, am
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	g = l0 + U<<4
	c = g + 32
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+40))))
	switch V - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if at&64 != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 1
	O = 262
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av & -32
	e = g + 44
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	Q = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	m.StepsLeft = b - 1
	R = Fn4539(m, P, l1, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if R == 0 {
		e = 0
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	e = ay
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto o
	}
	t = H
p:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u+(ao|t)<<2)))
	if I == -1 {
		goto d
	}
	v = I + u
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == l1 {
		x = v
		goto e
	}
	i = v
	j = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ap != t) != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if K != aq {
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn10583(m, j+16, l1+16, K)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = i
		goto e
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto d
	}
	w = L + u
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N != l1 {
		i = w
		j = N
		goto q
	}
	x = w
e:
	y = x
r:
	if y == 0 {
		P = s
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	e = as & -2
	goto b
k:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != f {
		goto s
	}
t:
	e = g + 44
	goto b
g:
	r = g + 44
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	h = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, h, 8, 2724, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 1
	m.StepsLeft = b - 1
	ag = Fn4539(m, h, f, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ai == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	P = h
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != W {
		goto g
	}
	z = 16
	l = 0
	if k == l {
		q = l
		goto i
	}
	n = f + z
	o = l1 + z
	A = k
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto w
	}
	q = B - C
i:
	if q != 0 {
		goto g
	}
	goto t
w:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto v
	}
	q = l
	goto i
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if Y == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	E = Z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	e = r
	goto b
a:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	e = r
	goto b
o:
	m.StepsLeft = b - 1
	am = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = an
	goto p
d:
	y = 0
	goto r
m:
	O = 6
	goto n
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, j, aB, aC, P, t, aD, aE, Q, f, R, u, S, T, U, k int32
	var V, aF, aG, aH, c, v, aI, W, X, aJ, aK, w, x, aL, Y, y int32
	var Z, l, n, aM, aa, aN, aO, ab, z, ac, A, B, ad, aP, aQ, ae int32
	var aR, aS, e, aT, af, C, D, ag, aU, d, aV, ah, E, ai, aj, o int32
	var ak, al, am, aW, aX, F, G, aY, an, H, ao, p, q, aZ, ap, a0 int32
	var a1, aq, I, ar, J, K, L, a2, a3, g, as, at, au, av, aw, r int32
	var h, ax, a4, ay, a5, a6, az, a7, aA, a8, i, a9, ba, N, bb, s int32
	_, _ = aJ, aW
	O = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = aC & -8
	t = P + 24
	if 32769 <= uint32(t) {
		goto q
	}
	Q = O - (P+39)&-16
	m.G0 = Q
	f = Q
r:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	S = 16
	T = f + S
	U = l1 + S
	k = R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + k
	if uint32(V) < uint32(U+u) {
		goto t
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(T+u))) = uint8(aH)
	c = f
	v = base.B2i32(32768 < uint32(t))
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	W = aI + 44
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto v
	}
	w = X
w:
	x = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(x+(aL|w)<<2)))
	if Y == -1 {
		goto g
	}
	y = Y + x
	Z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Z == c {
		A = y
		goto h
	}
	l = y
	n = Z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aM != w) != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != aN {
		goto i
	}
	m.StepsLeft = b - 1
	aO = Fn10583(m, n+16, c+16, aa)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		A = l
		goto h
	}
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == -1 {
		goto g
	}
	z = ab + x
	ac = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ac != c {
		l = z
		n = ac
		goto x
	}
	A = z
h:
	B = A
y:
	if B == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&14 == 0 {
		goto b
	}
	af = 12716208
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if C == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D != 0 {
		goto C
	}
D:
	af = C + 32
	goto A
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = aB
	v = 0
	goto u
q:
	m.StepsLeft = b - 1
	aD = Fn4978(m, t)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		f = aD
		goto r
	}
a:
	m.StepsLeft = b
	return 0
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(aG)
	k = k + 1
	goto s
c:
	m.G0 = O
	m.StepsLeft = b
	return s
v:
	m.StepsLeft = b - 1
	aJ = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aK
	goto w
g:
	B = 0
	goto y
z:
	ad = 0
	if l2|base.B2i32(v == ad) == ad {
		goto E
	}
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(aQ)+216))
	if ae == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aR = Fn4421(m, ae, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = aR
	goto c
E:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto F
G:
	s = 0
	goto c
j:
	if l2|base.B2i32(v == 0) != 0 {
		s = N
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = N
	goto c
d:
	N = 0
	goto j
e:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a9&64 == 0 {
		N = i
		goto j
	}
	m.StepsLeft = b - 1
	Fn4427(m, i)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
b:
	i = e
	goto e
H:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == aV {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah&8 != 0 {
		goto I
	}
	at = ah
J:
	if at&4 == 0 {
		goto K
	}
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(a6)+216))
	if az == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aA = Fn4421(m, az, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aA == 0 {
		goto d
	}
	i = aA
	goto e
k:
	goto H
B:
	d = 0
	goto k
C:
	ag = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ag|base.B2i32(aU != 1) != 0 {
		d = ag
		goto k
	}
	goto D
I:
	E = 0
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(d == E)|base.B2i32(ai == d) != 0 {
		g = E
		goto f
	}
	aj = ai
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if d != o {
		goto O
	}
	ak = 0
P:
	if ak != 0 {
		aj = o
		goto N
	}
	if o == 0 {
		g = E
		goto f
	}
	al = d + 44
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto Q
	}
	F = am
R:
	G = *(*int32)(unsafe.Add(a, uint32(al)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = *(*int32)(unsafe.Add(a, uint32(G+(aY|F)<<2)))
	if an == -1 {
		goto l
	}
	H = an + G
	ao = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ao == c {
		J = H
		goto m
	}
	p = H
	q = ao
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aZ != F) != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != a0 {
		goto n
	}
	m.StepsLeft = b - 1
	a1 = Fn10583(m, q+16, c+16, ap)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		J = p
		goto m
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aq == -1 {
		goto l
	}
	I = aq + G
	ar = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ar != c {
		p = I
		q = ar
		goto S
	}
	J = I
m:
	K = J
T:
	if K == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if a2&4 == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if a3 == d {
		g = L
		goto f
	}
o:
	g = 0
f:
	if g != 0 {
		i = g
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as&1 != 0 {
		goto b
	}
	at = as
	goto J
O:
	ak = o
	goto P
Q:
	m.StepsLeft = b - 1
	aW = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = aX
	goto R
l:
	K = 0
	goto T
K:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if au != 0 {
		goto U
	}
	av = e
V:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	r = aw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto X
	}
	if d != r {
		goto Y
	}
	ay = 1
Z:
	if ay != 0 {
		goto b
	}
	goto L
U:
	av = au
	goto V
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = a5
	goto W
X:
	h = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 0
	if base.B2i32(h == ax)|base.B2i32(aw == h) != 0 {
		ay = base.B2i32(h != ax)
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = a4
	goto aa
M:
	m.StepsLeft = b - 1
	Fn4426(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, C, D, ad, ae, o, p, af, E, q, F, g, h, ag, G int32
	var ah, ai, H, r, I, s, t, d, u, J, K, v, w, L, aj, N int32
	var ak, i, f, al, am, x, O, P, j, Q, R, k, S, y, T, U int32
	var an, z, ao, V, ap, aq, ar, as, l, W, at, au, X, av, Y, A int32
	var Z, aw, ax, aa, ay, B, az, aA, n, aB, aC, aD, aE, ab, aF, aG int32
	var aH, aI, aJ, e int32
	_ = ad
	ac = m.G0
	c = ac - 48
	m.G0 = c
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto l
	}
	o = D
m:
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(af|o)<<2)))
	if E == -1 {
		goto e
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == l1 {
		s = q
		goto f
	}
	g = q
	h = F
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ag != o) != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != ah {
		goto g
	}
	m.StepsLeft = b - 1
	ai = Fn10583(m, h+16, l1+16, G)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		s = g
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto e
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != l1 {
		g = r
		h = I
		goto n
	}
	s = r
f:
	t = s
o:
	if t == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&1 != 0 {
		z = u
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[82]))
	if J == 0 {
		goto q
	}
	i = u
	f = J
r:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if al == f {
		z = i
		goto c
	}
	if i&4 == 0 {
		goto s
	}
t:
	U = 0
	if l2 == 3 {
		e = U
		goto a
	}
	m.StepsLeft = b - 1
	Fn4393(m, d, l0, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = U
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
h:
	e = 0
	goto a
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aq&16 == 0 {
		goto v
	}
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = l & 1
	if W != 0 {
		goto x
	}
	X = l
y:
	if X != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4430(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = Y
	Z = Y & 1
A:
	if Z != 0 {
		goto B
	}
	aa = A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aa + ay<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if az == 12 {
		goto D
	}
	n = B
E:
	if l2&-3 != 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aB != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aC&33554431 == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	ab = 0
	m.StepsLeft = b - 1
	Fn4470(m, ab, 8490230, c+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	e = ab
	goto a
i:
	if l2 == 3 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	V = 0
	m.StepsLeft = b - 1
	Fn4470(m, V, 8621040, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	e = V
	goto a
l:
	m.StepsLeft = b - 1
	ad = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = ae
	goto m
e:
	t = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto i
c:
	if z&16 != 0 {
		goto u
	}
	goto i
q:
	K = 12716208
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	if v == 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto H
	}
I:
	K = v + 32
	goto F
J:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ak
	f = N
	goto r
j:
	goto J
G:
	N = 0
	goto j
H:
	L = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L|base.B2i32(aj != 1) != 0 {
		N = L
		goto j
	}
	goto I
s:
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	x = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if f == 0 {
		goto K
	}
	O = 1
	if x == f {
		y = O
		goto k
	}
	P = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if f != j {
		goto M
	}
	Q = 0
N:
	if Q != 0 {
		P = j
		goto L
	}
	if j != 0 {
		y = O
		goto k
	}
	R = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if k != 0 {
		goto P
	}
	S = 0
Q:
	if S != 0 {
		R = k
		goto O
	}
	y = base.B2i32(k != 0)
k:
	T = y
R:
	if T != 0 {
		z = i
		goto c
	}
	goto t
K:
	T = 0
	goto R
M:
	Q = j
	goto N
P:
	S = base.B2i32(x != k)
	goto Q
b:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	ar = Fn714(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto h
	}
	goto w
x:
	at = *(*int32)(unsafe.Add(a, _consts[47]))
	au = *(*int32)(unsafe.Add(a, uint32(at+l)))
	X = au
	goto y
z:
	A = l
	Z = W
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, _consts[47]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+A)))
	aa = ax
	goto C
D:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	n = aA
	goto E
d:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aG&2 == 0 {
		e = n
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8420663, c+16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = n
	goto a
}
func Fn4488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, x, W, X, Y, h, y, z, Z, A, B, i, aa, e int32
	var j, ab, k, l, n, C, D, E, o, F, p, G, ac, H, I, ad int32
	var J, K, q, ae, f, r, af, s, t, u, L, N, O, v, P, w int32
	var Q, ag, R, S, ah, ai, aj, ak, d, al, am, an, T, c int32
	_ = am
	U = m.G0
	g = U - 16
	m.G0 = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto j
	}
	h = x
k:
	y = l0 + 16
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	Z = *(*int32)(unsafe.Add(a, _consts[84]))
	A = z + (Z|h)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto m
	}
	i = B + z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != h {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != ab {
		goto c
	}
	k = 0
	if j == k {
		p = k
		goto d
	}
	l = e + 16
	n = y
	C = j
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D == E {
		goto o
	}
	p = D - E
d:
	if p == 0 {
		goto p
	}
c:
	A = i + 12
	goto l
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
i:
	c = l0
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	X = Fn4486(m, l0+16, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Y
	goto k
e:
	m.StepsLeft = b - 1
	Fn10608(m, l0)
	a = m.M
	b = m.StepsLeft
	c = T
	goto a
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ai) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	aj = Fn4495(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	d = aj
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al | 64
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	m.StepsLeft = b - 1
	am = Fn4539(m, 12715676, d, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = b - 1
	Fn4930(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = S
	goto a
m:
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	ad = *(*int32)(unsafe.Add(a, _consts[86]))
	J = I + (ad|h)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto q
	}
	q = K + I
	ae = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ae != h {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != af {
		goto g
	}
	s = 0
	if r == s {
		w = s
		goto h
	}
	t = f + 16
	u = y
	L = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto v
	}
	w = N - O
h:
	if w == 0 {
		goto w
	}
g:
	J = q + 12
	goto t
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G&64 != 0 {
		c = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ac - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	if H != 0 {
		c = e
		goto a
	}
	if G&128 == 0 {
		S = e
		goto f
	}
	T = e
	goto e
o:
	o = 1
	F = C - o
	if F != 0 {
		l = l + o
		n = n + o
		C = F
		goto n
	}
	p = k
	goto d
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&64 != 0 {
		c = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	if R != 0 {
		c = f
		goto a
	}
	if Q&128 != 0 {
		T = f
		goto e
	}
	S = f
	goto f
v:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto u
	}
	w = s
	goto h
b:
	m.StepsLeft = b
	return 0
r:
	d = l0
	goto s
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, d, X, Y, Z, aa, ab, ac, ad, ae, e, y, af, l, z int32
	var ag, A, n, ah, o, B, ai, C, p, aj, q, D, ak, E, F, al int32
	var G, i, H, am, I, an, J, K, g, ao, r, ap, s, t, u, L int32
	var N, O, v, P, w, aq, ar, j, Q, as, at, au, av, aw, ax, ay int32
	var x, R, az, S, T, aA, aB, U, aC, aD, aE, aF, f, V, aG, h int32
	var aH, aI, aJ, W, aK, aL, aM int32
	var aN, aO int64
	_ = ax
	c = l1
	k = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(k) {
		goto m
	}
	switch k - 1 {
	case 0:
		goto n
	case 1:
		q = c
		D = d
		goto d
	case 2:
		goto o
	case 3:
		o = c
		B = d
		goto e
	case 4:
		goto p
	case 5:
		l = c
		z = d
		goto f
	case 6:
		goto q
	default:
		G = d
	}
r:
	i = G | -2147483648
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H&12 != 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = I + (an|i)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto g
	}
	g = K + I
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ao != i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ap != l2 {
		goto b
	}
	s = 0
	if l2 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l1
	L = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto v
	}
	w = N - O
h:
	if w == 0 {
		goto w
	}
b:
	J = g + 12
	goto t
m:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	y = 8
	c = c + y
	k = k - y
	d = X + (Y+(Z+(aa+(ab+(ac+(ad+(ae+d*e)*e)*e)*e)*e)*e)*e)*e
	goto l
i:
	al = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	G = al + E*33
	goto r
d:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = ak + D*33
	F = q + 1
	goto i
j:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	D = aj + C*33
	goto d
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = ai + B*33
	p = o + 1
	goto j
k:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	B = ah + A*33
	goto e
f:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	A = ag + z*33
	n = l + 1
	goto k
q:
	af = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	l = c + 1
	z = af + d*33
	goto f
n:
	E = d
	F = c
	goto i
o:
	C = d
	p = c
	goto j
p:
	A = d
	n = c
	goto k
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + R
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az + R
	S = 24
	T = l2&-8 + S
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = aB & 128
	if U != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn4978(m, T)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U | 22
	V = f + 16
	if l2 != 0 {
		goto z
	}
A:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+V))) = uint8(aG)
	h = x*S + aA
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH & -17
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(h))) = aO
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = (aJ | i) << 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(W+aK)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aM+W))) = x * 24
	m.StepsLeft = b
	return h
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(av) < uint32(aw) {
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn4522(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
s:
	if H&8 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4516(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 12 {
		goto C
	}
	j = g
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q != 0 {
		goto E
	}
F:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(j))) = aN
	m.StepsLeft = b
	return j
v:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto u
	}
	w = s
	goto h
C:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	j = ar
	goto D
E:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto F
x:
	m.StepsLeft = b - 1
	aC = Fn4928(m, T)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
	goto y
z:
	base.MemoryCopy(m, V, l1, l2)
	goto A
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, T, U, V, l, f, w, x, n, y, g, h, W, o, X, p int32
	var q, r, z, A, B, s, C, t, D, u, E, i, F, Y, Z, aa int32
	var ab, ac, c, G, ad, H, I, d, ae, J, K, L, af, e, N, ag int32
	var O, ah, P, ai, Q, j, R, S, k int32
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto f
	}
	l = v
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(f+(w|l)<<2)))
	if x == -1 {
		goto b
	}
	n = x + f
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y == l2 {
		i = n
		goto c
	}
	g = n
	h = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(W != l) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != X {
		goto d
	}
	p = 0
	if o == p {
		t = p
		goto e
	}
	q = h + 16
	r = l2 + 16
	z = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A == B {
		goto j
	}
	t = A - B
e:
	if t == 0 {
		i = g
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto b
	}
	u = D + f
	E = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if E != l2 {
		g = u
		h = E
		goto h
	}
	i = u
c:
	if l1 == i {
		goto k
	}
	F = 0
l:
	m.StepsLeft = b
	return F
f:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	U = Fn4486(m, l2+16, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = V
	goto g
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if Y&64 == 0 {
		goto m
	}
	c = f
	G = w
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = c + (G|ad)<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = l1 - c
	if I == d {
		goto o
	}
	J = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + c
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != d {
		J = L
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
q:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N&64 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ag - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	if N&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto s
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = c + (P|ai)<<2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(j == -1)|base.B2i32(uint32(j) < uint32(d)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	m.StepsLeft = b
	return l1
j:
	s = 1
	C = z - s
	if C != 0 {
		q = q + s
		r = r + s
		z = C
		goto i
	}
	t = p
	goto e
k:
	F = i
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa & -17
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = ac
	G = ab
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	goto q
r:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	m.StepsLeft = b
	return 0
t:
	R = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + c
	k = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if base.B2i32(k != -1)&base.B2i32(uint32(d) < uint32(k)) != 0 {
		R = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = d
	m.StepsLeft = b
	return l1
}
func Fn4558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, g, D, E, l, h, n, o, p, i, d, q, F, r, G int32
	var s, H, I, J, K, t, u, v, L, c, j, N, O, w, x, P int32
	var Q, R, k, f, S, y, z, A, B, T, U, V, W int32
	var X int64
	C = m.G0
	e = C - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(g+(D|E)<<2)))
	h = l1 - g
	if l != h {
		goto e
	}
	i = 0
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(H+(I|J)<<2))) = s
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K - t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = u - t
	L = base.I32_div_u_s(h, int32(24))
	if v != L {
		goto a
	}
	c = v
	j = u*24 - 40
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+j))))
	if O == 0 {
		c = c - 1
		j = j - 24
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(w) < uint32(c) {
		goto m
	}
	x = c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	k = Q * 12
	f = R
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == S {
		goto p
	}
q:
	B = 12
	k = k - B
	f = f + B
	goto o
e:
	n = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = g + n
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != h {
		n = p
		goto r
	}
	i = o
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto h
s:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	goto j
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if T != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
m:
	x = w
	goto n
p:
	y = f + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) < uint32(c) {
		goto u
	}
	A = c
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	goto q
u:
	A = z
	goto v
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, i, l, n, o, d, p, E, F, q, G, H, I, J, K int32
	var L, r, j, N, f, s, k, t, u, v, g, w, O, P, x, Q int32
	var R, S, T, U, V, y, z, W, h, X, Y, Z, A, aa, ab, B int32
	var ac, C, ad, c, ae int32
	_ = aa
	D = m.G0
	e = D - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		j = l1
		goto c
	}
	if i == 10 {
		goto j
	}
	d = l1
	p = i
k:
	if p != 8 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	q = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = 0
		goto b
	}
d:
	m.StepsLeft = b - 1
	I = Fn4655(m, d, e+15)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if K != 1 {
		f = d
		s = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4675(m, 8708021, d, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = -1
	if l0 == d {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = r
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8481595, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 4 {
		z = l2
		goto g
	}
	if k == 10 {
		goto l
	}
	g = l2
	w = k
m:
	if w != 8 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Q = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, f, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = 0
		goto b
	}
h:
	m.StepsLeft = b - 1
	S = Fn4655(m, g, e+14)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if U != 1 {
		h = S
		goto i
	}
	m.StepsLeft = b - 1
	Fn4675(m, 8708021, f, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = -1
	if l0 == f {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = y
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	f = j
	s = N
	goto e
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		j = n
		goto c
	}
	d = n
	p = o
	goto k
a:
	m.StepsLeft = b
	return 0
i:
	if h == 0 {
		goto n
	}
	if l0 == f {
		goto o
	}
p:
	if h == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ad = base.I32_rem_s(s, h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	c = 0
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	h = W
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 4 {
		z = u
		goto g
	}
	g = u
	w = v
	goto m
n:
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if Y&1 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	A = 0
	m.StepsLeft = b - 1
	aa = Fn527(m, Z, A, 8481595, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if l0 == f {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = B
	goto b
o:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	c = C
	goto b
}
func Fn4703(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, K, b, k, L, N, s, t, O, P, u, Q, v, l, R, d int32
	var n, w, x, y, S, T, z, A, B, C, f, D, g, U, E, F int32
	var G, o, H, e int32
	var I int64
	var p, V, W, X, h, q, i, j, J float64
	r = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	k = l0 + 16
	L = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 0
	m.StepsLeft = c - 1
	t = Fn4653(m, k, N, b+20, b+8, s, b+28, s)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if t == 0 {
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < P {
		goto a
	}
	u = 16
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = 0
	m.StepsLeft = c - 1
	l = Fn4653(m, l1+u, Q, b+u, b, v, b+24, v)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if l == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(d == 0)|base.B2i32(d != n) != 0 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+8))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(p, V), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(d == 1)&base.F64_gt(p, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if d != -1 {
		goto c
	}
	if base.F64_lt(p, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	w = 5
	x = base.B2i32(t == w)
	y = 0
	if base.B2i32(x == y)&base.B2i32(l != w) == y {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = base.B2i32(C < B) - base.B2i32(B < C)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = l1 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == D {
		goto g
	}
	U = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto h
	}
	E = g
i:
	m.StepsLeft = c - 1
	F = Fn10583(m, k, D, E)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto j
	}
	G = base.B2i32(uint32(g) < uint32(f)) - U
k:
	o = G
l:
	H = 0
	e = base.B2i32(H < o) - base.B2i32(o < H)
	goto b
e:
	m.StepsLeft = c
	return 0
f:
	if x == 0 {
		goto m
	}
	if l != 5 {
		goto n
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	q = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, q) != 0 {
		i = h
		j = q
		goto d
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		goto a
	}
	i = h
	j = q
d:
	J = base.F64_sub(i, j)
	if base.F64_lt(J, float64(0)) != 0 {
		goto o
	}
	z = 1
p:
	if base.F64_ne(J, float64(0)) != 0 {
		goto q
	}
	A = 0
r:
	e = A
	goto b
m:
	if n == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+20))
		W = *(*float64)(unsafe.Add(a, uint32(b)))
		i = base.F64_convert_i32_s(S)
		j = W
		goto d
	}
	e = 0 - n
	goto b
n:
	if d != 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*float64)(unsafe.Add(a, uint32(b)+8))
	i = X
	j = base.F64_convert_i32_s(T)
	goto d
o:
	z = -1
	goto p
q:
	A = z
	goto r
g:
	o = 0
	goto l
h:
	E = f
	goto i
j:
	G = F
	goto k
}
func Fn4875(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, g, d, e, p, h, q, f int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4767(m, l0, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn10596(m, g)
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
	h = e + 16
	if d != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(q)
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k&64 != 0 {
		f = l0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	f = l0
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, h, g, d)
	goto e
}
func Fn4922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, h, v, w, x, y, i, z, A, B int32
	var C, D, j, d, k, e, c, l, E, n, F, o, G, H, p, I int32
	var J, K int32
	var L int64
	_, _ = r, D
	switch l1 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	C = 56
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(C)
	m.StepsLeft = b - 1
	Fn10726(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	D = 12715476
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	d = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	e = int32(uint32(l1<<2+15) >> 4)
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= 1 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+44))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = H + p
	e = e - p
	goto e
b:
	m.StepsLeft = b
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 6
	I = 51
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(I)
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+26)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = K
	m.StepsLeft = b - 1
	Fn10726(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	z = 53
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = B
	m.StepsLeft = b - 1
	Fn10726(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = -1
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	if f != 1 {
		goto g
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	r = 12715476
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+124))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = 4
	h = t + u<<(uint(g)%32)
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	w = *(*int32)(unsafe.Add(a, _consts[91]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(x+y<<(uint(g)%32))+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = -1
	m.StepsLeft = b
	return
f:
	c = l3 - 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + 24
	if l == l2 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	switch E - 54 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	c = c - 28
	goto h
i:
	o = c + 8
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto a
j:
	n = c + 8
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	goto a
}
func Fn5100(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, F, c, G, H, I, h, J, l, q, d, n, K, e, L, o int32
	var r, g, s, N, t, u, i, O, P, Q, v, f, w, x, p, R int32
	var y, z, j, S, k, T, A, U, B, C, V, W, X int32
	var D, Y, Z int64
	_, _ = H, I
	m.StepsLeft = a - 1
	Fn6010(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	c = m.T0[F].(func(*base.Module, int32) int32)(m, 20)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a
	return c
c:
	f = v
	w = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if x != 0 {
		goto h
	}
i:
	A = f + 20
	if uint32(s) <= uint32(A) {
		goto j
	}
	B = A
k:
	C = w + 1
	if C != o {
		f = B
		w = C
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	W = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(c))) = D
	H = 12717820
	I = 12717816
	h = *(*int32)(unsafe.Add(b, _consts[94]))
	J = *(*int32)(unsafe.Add(b, _consts[95]))
	l = h ^ J
	*(*int32)(unsafe.Add(b, _consts[95])) = base.I32_rotl(l, int32(13))
	q = 9
	*(*int32)(unsafe.Add(b, _consts[94])) = l<<(uint(q)%32) ^ base.I32_rotl(h, int32(26)) ^ l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = (h*-957401248 | int32(uint32(h*-1640531525)>>27)) * 5
	if l0 < q {
		goto l
	}
	d = 16
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l0) {
		goto n
	}
o:
	if 214748364 < uint32(d) {
		goto d
	}
	n = d * 20
	K = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	e = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o == 0 {
		goto b
	}
	r = 20
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	s = g + o*r
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	if N == 0 {
		goto r
	}
	t = g
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = t + 20
	if uint32(u) < uint32(s) {
		goto t
	}
	i = g
u:
	O = *(*int32)(unsafe.Add(b, uint32(i)))
	if O != 0 {
		t = i
		goto s
	}
	v = i
	goto c
l:
	m.StepsLeft = a
	return c
n:
	if 0 <= d {
		d = d << 1
		goto m
	}
	goto o
d:
	P = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
p:
	base.MemoryFill(m, e, int32(0), n)
	goto q
r:
	v = g
	goto c
t:
	i = u
	goto u
h:
	p = e + x&(d-1)*20
	R = *(*int32)(unsafe.Add(b, uint32(p)))
	if R != 0 {
		goto v
	}
	k = p
w:
	T = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = T
	Y = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(k))) = Z
	goto i
v:
	y = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = y + 20
	if uint32(z) < uint32(e+d*r) {
		goto y
	}
	j = e
z:
	S = *(*int32)(unsafe.Add(b, uint32(j)))
	if S != 0 {
		y = j
		goto x
	}
	k = j
	goto w
y:
	j = z
	goto z
j:
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	B = U
	goto k
}
func Fn5168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, T, U, V, v, w, x, l, y, W, n, X, z, h, A, i int32
	var d, f, B, C, D, E, o, Y, F, Z, aa, c, g, G, p, H int32
	var q, I, J, K, L, ab, j, r, ac, s, N, O, P, t, Q, R int32
	var u, S, ad, k, ae, af int32
	e = 0
	if l0 == e {
		k = e
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if T == 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	v = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	w = 0
	if w < v {
		goto h
	}
	x = w
i:
	l = x
j:
	if l == 0 {
		k = e
		goto a
	}
	y = l + 20
	W = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	n = m.T0[W].(func(*base.Module, int32) int32)(m, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if n == 0 {
		k = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z == 0 {
		goto k
	}
	h = l0
	A = z
	i = n
	d = y
	f = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d-f <= 3 {
		goto m
	}
	c = A
	g = i
	G = d
n:
	p = 255
	if base.B2i32(uint32((c-48)&p) < 10)|base.B2i32(uint32((c+-64)&p) < 27)|base.B2i32(uint32((c-97)&p) < 26) != 0 {
		j = c
		goto c
	}
	switch c - 33 {
	case 0, 6, 7, 8, 9, 12, 13, 62:
		j = c
		goto c
	case 1, 2, 3, 4, 5, 10, 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto o
	default:
	}
	if c == 126 {
		j = c
		goto c
	}
o:
	if l1 == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if H == 0 {
		goto d
	}
	q = l1
	I = H
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == I {
		goto q
	}
	J = q + 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if K != 0 {
		q = J
		I = K
		goto p
	}
d:
	L = 0
r:
	if L == 0 {
		goto s
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	j = ab
c:
	*(*uint8)(unsafe.Add(b, uint32(g+f))) = uint8(j)
	t = f + 1
t:
	Q = h + 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if R != 0 {
		h = Q
		A = R
		i = g
		d = G
		f = t
		goto l
	}
	u = g
	S = t
u:
	ad = 0
	*(*uint8)(unsafe.Add(b, uint32(u+S))) = uint8(ad)
	k = u
a:
	m.StepsLeft = a
	return k
e:
	ae = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	m.T0[ae].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	U = Fn5022(m, l0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return U
	}
b:
	m.StepsLeft = a
	return 0
g:
	l = 0
	goto j
h:
	x = v
	goto i
k:
	u = n
	S = e
	goto u
m:
	if 0 < d {
		goto v
	}
	o = 1
w:
	Y = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	F = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, i, o)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if F == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = aa
	g = F
	G = o
	goto n
v:
	if 999999999 < uint32(d) {
		goto e
	}
	B = 1000000000
	C = 1
	D = int32(uint32(d+C) >> (uint(C) % 32))
	if uint32(B-D) < uint32(d) {
		goto x
	}
	E = D + d
y:
	o = E
	goto w
x:
	E = B
	goto y
s:
	r = g + f
	ac = 37
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(ac)
	s = c & 15
	if uint32(s) < 10 {
		goto z
	}
	N = s + 55
A:
	*(*uint8)(unsafe.Add(b, uint32(r+2))) = uint8(N)
	O = int32(uint32(c) >> 4)
	if uint32(c) < 160 {
		goto B
	}
	P = O + 55
C:
	*(*uint8)(unsafe.Add(b, uint32(r+1))) = uint8(P)
	t = f + 3
	goto t
q:
	L = q
	goto r
z:
	N = s | 48
	goto A
B:
	P = O | 48
	goto C
}
func Fn5189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, y, z, A, B, j, k, C, c, D, E, F, G, H, I int32
	var J, K, L, N, O, P, l, Q, R, S, T, U, V, W, X, n int32
	var Y, Z, e, d, o, p, q, aa, r, s, ab, f, ac, ad, g, t int32
	var ae, af, u, h, v, ag, ah, ai, aj, w, ak, al int32
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(l3 == i) != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if x&128 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y == 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, C, l2, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	F = Fn5393(m, E, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	l = m.T0[P].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	m.StepsLeft = b - 1
	S = Fn6055(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S < 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U == 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	m.StepsLeft = b - 1
	Fn6094(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= Z {
		goto d
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = t + (ae - af)
	if uint32(u) < uint32(t) {
		goto n
	}
	h = u
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if uint32(v^-1) < uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = h + v
c:
	m.StepsLeft = b - 1
	Fn6032(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
b:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if z&-9 == 0 {
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6032(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	V = Fn5172(m, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	goto l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	if l0 == e {
		f = e
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		f = e
		goto f
	}
	o = 1
	p = d - o
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != o {
		goto r
	}
	r = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	s = q + p<<2
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	f = ab
f:
	m.StepsLeft = b - 1
	Fn6032(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 1 < ad {
		goto d
	}
	goto m
r:
	aa = *(*int32)(unsafe.Add(a, uint32(q+d<<2-8)))
	r = aa
	goto s
n:
	h = -1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = -1
	goto c
q:
	ak = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5306(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, t, u, v, w, x, e, y, z, A, B, C int32
	var D, E, F, G, H, I, h, J, K, L, i, N, j, O, P, Q int32
	var f, k, R, l, S, T, d, c, g, n, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p, r, u, w, z, D, F, K, O, S, U, W, Y, aa, ac, ae
	_ = ag
	o = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if o&-2 == 4 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn5260(m, l0, 9, 8722370)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	u = Fn5291(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if base.B2i32(5 < uint32(e))|base.B2i32(int32(1)<<(uint(e)%32)&44 == 0) != 0 {
		f = e
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if y != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	F = Fn5260(m, l0, 7, 8722596)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	H = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	Fn5292(m, l0, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if h != 3 {
		f = h
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if J != 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	f = Q
c:
	switch f - 1 {
	case 0, 3:
		goto l
	default:
	}
b:
	m.StepsLeft = a - 1
	ag = Fn5260(m, l0, 2, 8753962)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	p = Fn5260(m, l0, 11, 8724056)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	z = Fn5260(m, l0, 7, 8723009)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	m.StepsLeft = a - 1
	Fn5292(m, l0, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	K = Fn5260(m, l0, 7, 8723017)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if i != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	j = N
n:
	m.StepsLeft = a - 1
	O = Fn5291(m, l0, j)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
m:
	j = i
	goto n
l:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if k != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	S = Fn5260(m, l0, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + d
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch n - 34 {
	case 0:
		goto q
	case 1, 2:
		goto r
	case 3:
		goto s
	default:
	}
	if n == 0 {
		goto t
	}
r:
	c = c + 1
	goto p
o:
	m.StepsLeft = a - 1
	Fn5292(m, l0, k)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
t:
	if c != 0 {
		goto u
	}
e:
	m.StepsLeft = a - 1
	ae = Fn5260(m, l0, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	if c != 0 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	aa = Fn5260(m, l0, 6, 8664684)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = g + 1
	goto d
q:
	if c != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	W = Fn5260(m, l0, 6, 8664610)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = g + 1
	goto d
x:
	m.StepsLeft = a - 1
	U = Fn5260(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto y
v:
	m.StepsLeft = a - 1
	Y = Fn5260(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto w
u:
	m.StepsLeft = a - 1
	ac = Fn5260(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ap, o, e, aq, T, z, A, U, ar, V, p, as, W, B, C int32
	var D, X, at, Y, q, E, Z, F, G, aa, au, ab, r, s, H, av int32
	var aw, ax, I, ac, J, K, L, t, ad, N, O, ae, af, ag, ay, P int32
	var az, ah, aA, u, ai, aj, ak, aB, aC, d, v, aD, g, al, h, Q int32
	var i, aE, w, aF, aG, am, aH, aI, aJ, aK, j, R, an, k, S, l int32
	var aL, x, aM, aN, ao, aO, aP, aQ, aR, y, n, aS, aT, aU, aV, c int32
	f = 0
	ap = m.G0
	o = ap + -64
	m.G0 = o
	if l2 == f {
		c = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		c = f
		goto a
	}
	if l0 == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq != 13 {
		goto j
	}
	T = 8576377
	if T == e {
		goto r
	}
	if e == 0 {
		goto s
	}
	z = T
	A = e
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if U != ar {
		goto u
	}
	V = 1
	if U != 0 {
		z = z + V
		A = A + V
		goto t
	}
	p = 1
d:
	if p != 0 {
		goto k
	}
	if l1 == 0 {
		c = f
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if as != 1 {
		c = f
		goto a
	}
	W = 8553823
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == B {
		goto v
	}
	if B == 0 {
		goto w
	}
	C = W
	D = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if X != at {
		goto y
	}
	Y = 1
	if X != 0 {
		C = C + Y
		D = D + Y
		goto x
	}
	q = 1
e:
	if q == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = 8613439
	if E == Z {
		goto z
	}
	if E == 0 {
		goto A
	}
	F = E
	G = Z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aa != au {
		goto C
	}
	ab = 1
	if aa != 0 {
		F = F + ab
		G = G + ab
		goto B
	}
	r = 1
f:
	if r == 0 {
		goto b
	}
k:
	c = 1
a:
	m.G0 = o - -64
	m.StepsLeft = b
	return c
b:
	c = 0
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if H == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av != 105 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aw != 100 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ax != 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if base.B2i32(I == 0)|base.B2i32(I != ac) != 0 {
		N = I
		O = ac
		goto l
	}
	J = H + 1
	K = 8509290
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if t == 0 {
		N = t
		O = L
		goto l
	}
	ad = 1
	if t == L {
		J = J + ad
		K = K + ad
		goto D
	}
	N = t
	O = L
l:
	ae = N - O
	af = 0
	ag = base.B2i32(ae == af)
	if l0 == af {
		c = ag
		goto a
	}
	if ae != 0 {
		goto m
	}
	c = ag
	goto a
r:
	p = 1
	goto d
s:
	p = 0
	goto d
u:
	p = 0
	goto d
v:
	q = 1
	goto e
w:
	q = 0
	goto e
y:
	q = 0
	goto e
z:
	r = 1
	goto f
A:
	r = 0
	goto f
C:
	r = 0
	goto f
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ay == 0 {
		goto E
	}
	if l1 == 0 {
		goto b
	}
F:
	ah = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aA != 1 {
		c = ah
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		c = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ai == 0 {
		d = u
		v = s
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj == 0 {
		d = u
		v = s
		goto n
	}
	m.StepsLeft = b - 1
	ak = Fn5382(m, u, aj, o, 50)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	if ak == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	d = ak
	v = aC
n:
	if v != 0 {
		goto H
	}
	g = 0
I:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if al == 0 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(al)+44))
	if h == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 0
	aE = m.G0
	w = aE - 16
	m.G0 = w
	if base.B2i32(h == i)|base.B2i32(Q == i) != 0 {
		j = i
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF == 0 {
		j = i
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = 0
	m.StepsLeft = b - 1
	aH = Fn5106(m, aG, Q, g, d, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aI = Fn5107(m, h, Q, g, d, aH, w+12)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aJ == am {
		j = i
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	j = aK
g:
	m.G0 = w + 16
	if j != 0 {
		n = j
		goto h
	}
p:
	R = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if an == R {
		n = R
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(an)+44))
	if k == 0 {
		n = R
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = 0
	aL = m.G0
	x = aL - 16
	m.G0 = x
	if base.B2i32(k == l)|base.B2i32(S == l) != 0 {
		y = l
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aM == 0 {
		y = l
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = 0
	m.StepsLeft = b - 1
	aO = Fn5106(m, aN, S, g, d, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aP = Fn5107(m, k, S, g, d, aO, x+12)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aQ == ao {
		y = l
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	y = aR
i:
	m.G0 = x + 16
	n = y
h:
	if d == o {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == aS {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto o
	}
q:
	if n == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if aV != 2 {
		goto b
	}
	goto k
c:
	if l0 == 0 {
		goto b
	}
	goto m
E:
	P = 0
	if l1 == P {
		c = P
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if az == 0 {
		c = P
		goto a
	}
	goto F
o:
	m.StepsLeft = b
	return 0
G:
	c = -1
	goto a
H:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g = aD
	goto I
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, f, t, k, l, n, u, b, v, o, w, p, x, q, y, g int32
	var z, e, A, r, s, i, B, h, C, D, E, F int32
	var d int64
	if l0 != 0 {
		goto e
	}
f:
	n = 0
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = c - 1
	b = m.T0[u].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		h = n
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	if l1 != 0 {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
j:
	if l3 != 0 {
		goto k
	}
l:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 13 {
		goto n
	}
	e = g
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A == 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r != 0 {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
c:
	C = *(*int32)(unsafe.Add(a, _consts[98]))
	if C == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	if D == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = c - 1
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c
	return b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto c
b:
	m.StepsLeft = c
	return h
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		h = l
		goto b
	}
	goto f
s:
	f = j
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t == 14 {
		h = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k != 0 {
		f = k
		goto u
	}
	goto t
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn5394(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = n
	goto b
g:
	m.StepsLeft = c - 1
	o = Fn5022(m, l1)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if o == 0 {
		goto d
	}
	goto h
i:
	m.StepsLeft = c - 1
	p = Fn5022(m, l2)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p == 0 {
		goto d
	}
	goto j
k:
	m.StepsLeft = c - 1
	q = Fn5022(m, l3)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		goto d
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
w:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto w
q:
	m.StepsLeft = c
	return b
r:
	m.StepsLeft = c
	return b
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, K, L, l, n, j, u, N, k, O, P, o, p, q, r int32
	var v, Q, w, i, R, f, x, y, g, z, A, B, C, s, S, T int32
	var D, U, V, W, X, c, Y, E, F, Z, G, H, aa, ab, ac, ad int32
	var I, J, ae, d, af, ag int32
	var t int64
	h = 0
	e = -1
	if base.B2i32(l2 == h)|(base.B2i32(l1 == h)|base.B2i32(l0 == h)) != 0 {
		d = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K != 18 {
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L != 1 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		goto i
	}
	y = l
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= y {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V != 18 {
		d = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W == 18 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	c = m.T0[X].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn5022(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	if F != 0 {
		goto e
	}
n:
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return d
f:
	d = 0
	goto a
i:
	n = h
	j = l
	u = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(N+n)))
	if k == 0 {
		f = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if O != 18 {
		f = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P != l1 {
		f = j
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if o == p {
		goto p
	}
	if o == 0 {
		goto q
	}
	if p == 0 {
		goto r
	}
	q = o
	r = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if v != Q {
		goto t
	}
	w = 1
	if v != 0 {
		q = q + w
		r = r + w
		goto s
	}
	i = 1
c:
	if i != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = R
d:
	x = u + 1
	if x < f {
		n = n + 4
		j = f
		u = x
		goto o
	}
	y = f
	goto j
p:
	i = 1
	goto c
q:
	i = 0
	goto c
r:
	i = 0
	goto c
t:
	i = 0
	goto c
k:
	if g <= 0 {
		goto u
	}
	if 9999999 < uint32(g) {
		d = e
		goto a
	}
	z = 10000000
	A = 1
	B = int32(uint32(g+A) >> (uint(A) % 32))
	if uint32(z-B) < uint32(g) {
		goto v
	}
	C = B + g
w:
	s = C
x:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	D = m.T0[T].(func(*base.Module, int32, int32) int32)(m, S, s<<2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if D == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto l
u:
	s = 10
	goto x
v:
	C = z
	goto w
b:
	m.StepsLeft = b
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ae+J<<2))) = I
	goto f
m:
	I = l2
	goto g
e:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if G == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	H = Fn5022(m, G)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if H != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	I = c
	goto g
}
func Fn5572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, c, n, p, v, w, i, x, y, z, A, j, B, C, D int32
	var E, F, q, G, k, H, I, J, f, r, s, K, L, t, N, d int32
	var O, u, P, Q, R, l, S, T, U, h int32
	var g int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)+200))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn5530(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	s = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	K = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L - s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return h
c:
	t = 0
	N = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	d = m.T0[N].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		h = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+132))
	T = *(*int32)(unsafe.Add(a, uint32(l)+128))
	m.StepsLeft = b - 1
	Fn5484(m, S, 0, T, 12, l+136)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = t
	goto b
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w - p
	if l1 == n {
		h = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	z = Fn5533(m, i, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		h = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+132))
	C = *(*int32)(unsafe.Add(a, uint32(j)+128))
	m.StepsLeft = b - 1
	Fn5484(m, B, 0, C, 12, j+136)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = l1
	m.StepsLeft = b
	return c
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 18 {
		goto j
	}
	goto i
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+132))
	I = *(*int32)(unsafe.Add(a, uint32(k)+128))
	m.StepsLeft = b - 1
	Fn5484(m, H, 0, I, 12, k+136)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	u = Fn5530(m, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	if u != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
l:
	m.StepsLeft = b
	return d
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, c, R, k, A, l, n, B, S, C, g, D, E, T int32
	var U, V, o, W, d, X, Y, Z, aa, ab, ac, ad, ae, F, p, q int32
	var G, af, H, h, I, e, i, J, r, s, K, L, t, u, v, N int32
	var j, O, w, P, ag, Q, ah, f int32
	x = 0
	y = 1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if z == x {
		f = y
		goto b
	}
	c = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if R == 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if D != 0 {
		c = D
		goto g
	}
	f = y
b:
	m.StepsLeft = a
	return f
j:
	m.StepsLeft = a - 1
	E = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
	o = E
l:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	d = Fn5506(m, W, o, -1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	F = 8596019
	if d == F {
		goto n
	}
	if d == 0 {
		goto o
	}
	p = d
	q = F
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if G != af {
		goto q
	}
	H = 1
	if G != 0 {
		p = p + H
		q = q + H
		goto p
	}
	h = 1
c:
	if h == 0 {
		goto r
	}
	I = 1073741824
	if l3 == I {
		f = I
		goto b
	}
e:
	Q = 0
	m.StepsLeft = a - 1
	Fn5843(m, l0, 3037, c, Q, l4, d, Q)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 1
	goto b
h:
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	A = 8437602
	if k == A {
		goto s
	}
	if k == 0 {
		goto t
	}
	l = k
	n = A
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if B != S {
		goto v
	}
	C = 1
	if B != 0 {
		l = l + C
		n = n + C
		goto u
	}
	g = 1
d:
	if g != 0 {
		goto j
	}
	goto i
s:
	g = 1
	goto d
t:
	g = 0
	goto d
v:
	g = 0
	goto d
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	U = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto l
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aa + 1
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, ab, ac, ad, 16, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
r:
	e = d
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch i {
	case 0:
		goto e
	default:
	case 9, 10, 13, 32:
		goto x
	}
	if uint32((i-48)&255) <= 9 {
		goto y
	}
	N = e
	j = 0
	O = i
z:
	w = N + 1
	P = O
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch P {
	case 0:
		goto B
	default:
	case 9, 10, 13, 32:
		goto C
	}
f:
	goto e
n:
	h = 1
	goto c
o:
	h = 0
	goto c
q:
	h = 0
	goto c
x:
	e = e + 1
	goto w
y:
	J = e
	r = i
	s = x
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s <= 214748364 {
		goto E
	}
	t = 2147483647
F:
	u = J + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if uint32((v-48)&255) < 10 {
		J = u
		r = v
		s = t
		goto D
	}
	N = u
	j = t
	O = v
	goto z
E:
	K = s * 10
	if -2147483601-r < K {
		goto G
	}
	L = r + K - 48
H:
	t = L
	goto F
G:
	L = 2147483647
	goto H
B:
	if j < l2 {
		goto f
	}
	if j <= l3 {
		f = j
		goto b
	}
	goto f
C:
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	w = w + 1
	P = ag
	goto A
}
func Fn5990(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, d, q, r, s, c, k, t, F, u, v, w, x, l, y int32
	var g, G, z, n, o, H, A, h, f, B, C, i, I, D, E, J int32
	var j, K, L int32
	p = 0
	if l0 == p {
		goto g
	}
	e = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = l0 + e
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = q - 9
	if int32(1)<<(uint(r)%32)&8388627 != 0 {
		goto i
	}
	s = 0
j:
	if s != 0 {
		goto k
	}
	c = 0
	k = q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch k & 255 {
	case 0:
		goto c
	default:
	case 9, 10, 13:
		goto d
	case 32:
		goto l
	}
	t = 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c+d+t))))
	c = c + t
	k = F
	goto b
g:
	m.StepsLeft = a
	return 0
a:
	if e|base.B2i32(j != l) == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	K = Fn5021(m, d, j-l0-e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	m.StepsLeft = a
	return K
n:
	j = g + 1
	goto a
i:
	s = base.B2i32(uint32(r) <= 23)
	goto j
k:
	e = e + 1
	goto h
o:
	m.StepsLeft = a - 1
	o = Fn5022(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if o == 0 {
		goto p
	}
	A = c + o
	h = A
	f = A
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch B {
	case 0:
		goto q
	default:
	case 9, 10, 13, 32:
		goto r
	}
	D = B
	E = f + 1
s:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(D)
	h = h + 1
	f = E
	goto f
c:
	l = c + d
	y = l - 1
	if uint32(y) <= uint32(d) {
		j = l
		goto a
	}
	g = y
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	z = G - 9
	if base.B2i32(23 < uint32(z))|base.B2i32(int32(1)<<(uint(z)%32)&8388627 == 0) != 0 {
		goto n
	}
	n = g - 1
	if uint32(d) < uint32(n) {
		g = n
		goto t
	}
	j = n + 1
	goto a
u:
	if c != 0 {
		goto o
	}
	goto c
d:
	goto u
l:
	u = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+d+u))))
	w = v - 9
	if u<<(uint(w)%32)&8388627 != 0 {
		goto v
	}
	x = 0
w:
	if x != 0 {
		goto d
	}
	c = c + 1
	k = v
	goto b
v:
	x = base.B2i32(uint32(w) <= 23)
	goto w
e:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a
	return 0
q:
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(J)
	m.StepsLeft = a
	return o
x:
	D = 32
	E = i
	goto s
r:
	C = f
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = C + 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	switch I {
	case 0:
		f = i
		goto f
	default:
		goto x
	case 9, 10, 13, 32:
		C = i
		goto y
	}
m:
	m.StepsLeft = a
	return 0
}
func Fn6068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ai, aj, e, f, aC, g, ak, aD, h, i, j, al, aE, aF, k, l int32
	var n, am, aG, o, p, q, an, aH, aI, r, s, t, aJ, u, ao, aK int32
	var v, w, x, ap, aL, aM, y, z, A, aq, aN, B, C, D, ar, aO int32
	var aP, E, F, G, d, as, at, aQ, H, au, aR, I, J, K, av, aS int32
	var aT, L, N, O, aw, aU, P, Q, R, ax, aV, aW, S, T, U, aX int32
	var V, ay, aY, W, X, Y, az, aZ, a0, Z, aa, ab, aA, a1, ac, ad int32
	var ae, aB, a2, a3, af, ag, ah, c int32
	_, _, _, _ = aC, aJ, aQ, aX
	if l1 == 0 {
		goto k
	}
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto l
	default:
	}
	if l0 == 32 {
		goto b
	}
l:
	if l0 <= 255 {
		goto m
	}
	f = 1
	aC = 10401492
	if uint32(l0) <= 65535 {
		goto n
	}
	n = *(*int32)(unsafe.Add(b, _consts[100]))
	am = 0
	if base.B2i32(n == am)|base.B2i32(n <= am) != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(b, _consts[101]))
	o = n - 1
	p = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(uint32(o+p) >> 1)
	an = aG + q<<3
	aH = *(*int32)(unsafe.Add(b, uint32(an)))
	if uint32(l0) < uint32(aH) {
		goto p
	}
	aI = *(*int32)(unsafe.Add(b, uint32(an)+4))
	if uint32(l0) <= uint32(aI) {
		goto q
	}
	r = o
	s = q + 1
r:
	if s <= r {
		o = r
		p = s
		goto o
	}
c:
	t = 0
g:
	if t|base.B2i32(l0 == 12295)|(base.B2i32(uint32(l0-19968) < 20902)|base.B2i32(uint32(l0-12321) < 9)) != 0 {
		c = f
		goto a
	}
	aJ = 10401976
	if uint32(l0) <= 65535 {
		goto s
	}
	A = *(*int32)(unsafe.Add(b, _consts[102]))
	aq = 0
	if base.B2i32(A == aq)|base.B2i32(A <= aq) != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(b, _consts[103]))
	B = A - 1
	C = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(uint32(B+C) >> 1)
	ar = aN + D<<3
	aO = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(l0) < uint32(aO) {
		goto u
	}
	aP = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	if uint32(l0) <= uint32(aP) {
		goto v
	}
	E = B
	F = D + 1
w:
	if F <= E {
		B = E
		C = F
		goto t
	}
d:
	G = 0
h:
	if G != 0 {
		c = f
		goto a
	}
	d = f
x:
	as = l0 - 45
	if int32(1)<<(uint(as)%32)&8195 != 0 {
		goto y
	}
	at = 0
z:
	if base.B2i32(l0 == 95)|at != 0 {
		c = d
		goto a
	}
	if 256 <= l0 {
		goto A
	}
	if l0 == 183 {
		c = d
		goto a
	}
b:
	c = 0
a:
	m.StepsLeft = a
	return c
k:
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto B
	default:
	}
	if l0 == 32 {
		goto b
	}
B:
	ai = 1
	aj = 2
	if base.B2i32(uint32(l0-48) < 11)|base.B2i32(uint32(l0&-33-65) < 26)|(base.B2i32(l0 == 95)|base.B2i32(uint32(l0-45) < uint32(aj)))|(base.B2i32(l0 == 183)|base.B2i32(uint32(l0-65536) < 917504)|(base.B2i32(uint32(l0-65008) < 526)|base.B2i32(uint32(l0-63744) < 1232)))|(base.B2i32(uint32(l0-12289) < 43007)|base.B2i32(uint32(l0-11264) < 1008)|(base.B2i32(uint32(l0-8304) < 288)|base.B2i32(uint32(l0-8255) < uint32(aj)))|(base.B2i32(l0&-2 == 8204)|base.B2i32(uint32(l0-895) < 7297)|(base.B2i32(uint32(l0-248) < 646)|base.B2i32(uint32(l0-192) < 23)))) != 0 {
		c = ai
		goto a
	}
	if 31 <= uint32(l0-216) {
		goto b
	}
	c = ai
	goto a
m:
	e = 1
	if base.B2i32(uint32(l0-192) < 23)|base.B2i32(uint32(l0&-33-65) < 26)|(base.B2i32(uint32(l0-48) < 10)|base.B2i32(247 < l0)) != 0 {
		c = e
		goto a
	}
	if 31 <= uint32(l0-216) {
		d = e
		goto x
	}
	c = e
	goto a
n:
	g = *(*int32)(unsafe.Add(b, _consts[104]))
	ak = 0
	if base.B2i32(g == ak)|base.B2i32(g <= ak) != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(b, _consts[105]))
	h = g - 1
	i = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(uint32(h+i) >> 1)
	al = aD + j<<2
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(al))))
	if l0 < aE {
		goto D
	}
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(al)+2)))
	if uint32(l0&65535) <= uint32(aF) {
		goto E
	}
	k = h
	l = j + 1
F:
	if l <= k {
		h = k
		i = l
		goto C
	}
	goto c
D:
	k = j - 1
	l = i
	goto F
E:
	t = 1
	goto g
p:
	r = q - 1
	s = p
	goto r
q:
	t = 1
	goto g
s:
	u = *(*int32)(unsafe.Add(b, _consts[106]))
	ao = 0
	if base.B2i32(u == ao)|base.B2i32(u <= ao) != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(b, _consts[107]))
	v = u - 1
	w = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(uint32(v+w) >> 1)
	ap = aK + x<<2
	aL = int32(*(*uint16)(unsafe.Add(b, uint32(ap))))
	if l0 < aL {
		goto H
	}
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(ap)+2)))
	if uint32(l0&65535) <= uint32(aM) {
		goto I
	}
	y = v
	z = x + 1
J:
	if z <= y {
		v = y
		w = z
		goto G
	}
	goto d
H:
	y = x - 1
	z = w
	goto J
I:
	G = 1
	goto h
u:
	E = D - 1
	F = C
	goto w
v:
	G = 1
	goto h
y:
	at = base.B2i32(uint32(as) <= 13)
	goto z
A:
	aQ = 10401900
	if uint32(l0) <= 65535 {
		goto K
	}
	O = *(*int32)(unsafe.Add(b, _consts[108]))
	aw = 0
	if base.B2i32(O == aw)|base.B2i32(O <= aw) != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(b, _consts[109]))
	P = O - 1
	Q = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(uint32(P+Q) >> 1)
	ax = aU + R<<3
	aV = *(*int32)(unsafe.Add(b, uint32(ax)))
	if uint32(l0) < uint32(aV) {
		goto M
	}
	aW = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	if uint32(l0) <= uint32(aW) {
		goto N
	}
	S = P
	T = R + 1
O:
	if T <= S {
		P = S
		Q = T
		goto L
	}
e:
	U = 0
i:
	if U != 0 {
		c = d
		goto a
	}
	aX = 10402040
	if uint32(l0) <= 65535 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(b, _consts[110]))
	aA = 0
	if base.B2i32(ab == aA)|base.B2i32(ab <= aA) != 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[111]))
	ac = ab - 1
	ad = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(uint32(ac+ad) >> 1)
	aB = a1 + ae<<3
	a2 = *(*int32)(unsafe.Add(b, uint32(aB)))
	if uint32(l0) < uint32(a2) {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	if uint32(l0) <= uint32(a3) {
		goto S
	}
	af = ac
	ag = ae + 1
T:
	if ag <= af {
		ac = af
		ad = ag
		goto Q
	}
f:
	ah = 0
j:
	if ah != 0 {
		c = d
		goto a
	}
	goto b
K:
	H = *(*int32)(unsafe.Add(b, _consts[112]))
	au = 0
	if base.B2i32(H == au)|base.B2i32(H <= au) != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(b, _consts[113]))
	I = H - 1
	J = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(uint32(I+J) >> 1)
	av = aR + K<<2
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(av))))
	if l0 < aS {
		goto V
	}
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(av)+2)))
	if uint32(l0&65535) <= uint32(aT) {
		goto W
	}
	L = I
	N = K + 1
X:
	if N <= L {
		I = L
		J = N
		goto U
	}
	goto e
V:
	L = K - 1
	N = J
	goto X
W:
	U = 1
	goto i
M:
	S = R - 1
	T = Q
	goto O
N:
	U = 1
	goto i
P:
	V = *(*int32)(unsafe.Add(b, _consts[114]))
	ay = 0
	if base.B2i32(V == ay)|base.B2i32(V <= ay) != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(b, _consts[115]))
	W = V - 1
	X = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(uint32(W+X) >> 1)
	az = aY + Y<<2
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(az))))
	if l0 < aZ {
		goto Z
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(az)+2)))
	if uint32(l0&65535) <= uint32(a0) {
		goto aa
	}
	Z = W
	aa = Y + 1
ab:
	if aa <= Z {
		W = Z
		X = aa
		goto Y
	}
	goto f
Z:
	Z = Y - 1
	aa = X
	goto ab
aa:
	ah = 1
	goto j
R:
	af = ae - 1
	ag = ad
	goto T
S:
	ah = 1
	goto j
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, q, h, z, A, B, j, r, C, i, D, d, k, l int32
	var s, n, E, F, G, H, o, I, f, J, K, L, N, O, P, Q int32
	var R, t, S, u, p, v, w, e, T, U, V, g, W, X int32
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if y&524288 != 0 {
		goto f
	}
	q = 20
g:
	if q <= l2 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if A&8 != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	C = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if C != 0 {
		goto j
	}
	i = 6
k:
	if r == 0 {
		g = j
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < D {
		g = j
		goto b
	}
	d = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != 38 {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if F == 35 {
		goto n
	}
	m.StepsLeft = b - 1
	o = Fn6075(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn6076(m, l0, o, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if N == 6 {
		e = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if i != O&i {
		goto o
	}
p:
	t = -1
	S = *(*int32)(unsafe.Add(a, uint32(f)+76))
	u = d + S
	if uint32(u) < uint32(d) {
		goto q
	}
	p = u
r:
	v = p + 20
	if uint32(v) < uint32(p) {
		goto s
	}
	w = v
t:
	e = w
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if T < 2 {
		d = e
		goto l
	}
	g = e
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if W == 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = X | i
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	q = 40
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8596652
	h = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, h, h, h, h, 8461360, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 89, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
j:
	i = 4
	goto k
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	g = d
	goto b
d:
	goto w
m:
	if l != 60 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	n = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 38, 3, s, n, n, n, 8731342, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k + 1
	e = d
	goto c
x:
	if l != 0 {
		goto y
	}
	g = d
	goto b
n:
	m.StepsLeft = b - 1
	G = Fn6074(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = d
		goto c
	}
	goto d
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = P | 8
	m.StepsLeft = b - 1
	Fn6079(m, l0, f, l2+1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = R & -9
	goto p
q:
	p = t
	goto r
s:
	w = t
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = g
	goto v
}
func Fn6309(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, f, g, b, h int32
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		e = l0 + d
		f = 0
		*(*uint16)(unsafe.Add(a, uint32(e+152))) = uint16(f)
		*(*uint16)(unsafe.Add(a, uint32(e+148))) = uint16(f)
		g = d + 8
		if g != 1144 {
			d = g
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))) = 0
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = b
	m.StepsLeft = c
	return
}
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, z, g, h, i, A, j, B, C, k, l, D, n, f, e int32
	var o, p, E, q, F, G, r, H, s, I, t, c, J, u, K, v int32
	var L, w, N, x, y, O, P, Q, R, S int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if 14 <= d {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))))
		g = int32(int64(z) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = uint16(g)
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		i = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + i
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(g)
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + i
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[121]))))
		*(*uint8)(unsafe.Add(a, uint32(j+B))) = uint8(C)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
		l = int32(uint32(l3&65535) >> (uint(16-k) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = uint16(l)
		f = l
		e = k - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))))
		n = int32(int64(D) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = uint16(n)
		f = n
		e = d + 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))) = e
	if 9 <= e {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		p = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + p
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(o+E))) = uint8(f)
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + p
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[121]))))
		*(*uint8)(unsafe.Add(a, uint32(q+F))) = uint8(G)
	} else {
		if e <= 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(r+H))) = uint8(f)
		}
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = uint16(s)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = (I-c)&7 + c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+J))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	L = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+K))) = uint8(L)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+N))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+O))) = uint8(P)
	if b != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		base.MemoryCopy(m, Q+R, l1, b)
	} else {
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + b
	return
}
func Fn6333(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, u, g, j, k, v, l, n, w, aa, o, x, y, z, A int32
	var B, C, c, d, D, ab, E, ac, F, ad, G, ae, H, af, I, ag int32
	var J, ah, K, ai, p, L, aj, h, N, ak, O, al, e, am, P, Q int32
	var R, an, f, q, S, ao, i, r, s, T, U, V, W, ap, aq, ar int32
	var as, t, at, au, X int32
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch Y + 5 {
	case 0, 5:
		goto c
	default:
		X = -1
	}
d:
	m.StepsLeft = b
	return X
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if Z == 0 {
		goto e
	}
f:
	X = 0
	goto d
e:
	u = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == u {
		h = u
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == k {
		h = g
		goto a
	}
	v = g & 7
	if v == 0 {
		goto g
	}
	l = j
	n = k
	w = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aa)
	o = 1
	x = n + o
	y = l + o
	z = w - o
	if z != 0 {
		l = y
		n = x
		w = z
		goto h
	}
	A = y
	B = x
	C = g & -8
i:
	if 8 <= uint32(g) {
		goto j
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h = aj
a:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = N
	*(*int32)(unsafe.Add(a, _consts[66])) = N
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = ak - h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 1073741824
	Q = O - e
	if uint32(P) <= uint32(Q) {
		goto m
	}
	R = Q
n:
	an = m.G0
	f = an - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al + h + e
	m.StepsLeft = b - 1
	q = Fn10429(m, am, f+8, 1, f+4)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = ao
p:
	m.G0 = f + 16
	if 0 < i {
		goto q
	}
	if i < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	t = e
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = au + t
	goto f
g:
	A = j
	B = k
	C = g
	goto i
j:
	c = A
	d = B
	D = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	E = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(ac)
	F = 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(ad)
	G = 3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(ae)
	H = 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	*(*uint8)(unsafe.Add(a, uint32(d+H))) = uint8(af)
	I = 5
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(ag)
	J = 6
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	*(*uint8)(unsafe.Add(a, uint32(d+J))) = uint8(ah)
	K = 7
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(ai)
	p = 8
	L = D - p
	if L != 0 {
		c = c + p
		d = d + p
		D = L
		goto s
	}
	goto k
m:
	R = P
	goto n
o:
	if q == 76 {
		goto t
	}
	S = q
u:
	*(*int32)(unsafe.Add(a, _consts[66])) = S
	i = -1
	goto p
t:
	S = 8
	goto u
q:
	r = i + e
	if uint32(r) < uint32(O) {
		e = r
		goto l
	}
	t = r
	goto b
r:
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	if s == 6 {
		goto v
	}
w:
	T = *(*int32)(unsafe.Add(a, _consts[123]))
	if T == 0 {
		goto x
	}
	V = T
y:
	if uint32(s) <= 76 {
		goto z
	}
	W = 0
A:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[124]))))
	aq = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	ar = Fn10499(m, ap+11740984, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6326(m, l0, -1, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto B
	}
	m.StepsLeft = b
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	if e != 0 {
		t = e
		goto b
	}
	goto w
x:
	U = 29503808
	*(*int32)(unsafe.Add(a, _consts[123])) = U
	V = U
	goto y
z:
	W = s
	goto A
B:
	m.StepsLeft = b
	return 0
}
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, R, f, B, C, S, c, D, T, E, U, F, i, V, G, H int32
	var W, I, d, X, Y, Z, J, p, K, q, r, aa, s, ab, g, t int32
	var L, ac, N, u, j, v, O, w, x, k, e, y, ad, ae, af, ag int32
	var P, z, l, A, Q, n, o, ah, ai int32
	h = 0
	R = m.G0
	f = R - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B == h {
		c = h
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C == 0 {
		c = h
		goto f
	}
	S = *(*int32)(unsafe.Add(b, uint32(C)))
	c = S
f:
	D = 0
	if base.B2i32(c == D)|base.B2i32(l1 < D) != 0 {
		o = h
		goto g
	}
	m.StepsLeft = a - 1
	Fn6611(m, f+8, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if E != 0 {
		s = E
		goto d
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch U - 9 {
	case 0, 4:
		goto m
	default:
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	I = W
n:
	d = I
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	X = Fn6615(m, l0, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		s = d
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if Z == 1 {
		goto p
	}
q:
	p = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(p)+24))
	if K != 0 {
		d = K
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(p)+20))
	if c == q {
		goto s
	}
	if q != 0 {
		p = q
		goto r
	}
	r = 0
	m.StepsLeft = a - 1
	Fn4470(m, r, 8686027, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = r
	goto b
g:
	m.StepsLeft = a - 1
	Fn6606(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
h:
	m.G0 = f + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	ab = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = s
	t = ab
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 0
	if base.B2i32(g == L)|base.B2i32(t <= L) != 0 {
		o = g
		goto g
	}
	ac = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if ac == 1 {
		goto v
	}
w:
	u = g
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if j != 0 {
		O = j
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if c == v {
		w = j
		x = 0
		goto j
	}
	if v != 0 {
		u = v
		goto x
	}
	w = j
	x = 1
j:
	k = x
	e = w
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch k {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if e == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ae = Fn6615(m, l0, e)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ag == 1 {
		goto A
	}
B:
	z = e
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(z)+24))
	if l != 0 {
		n = l
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(z)+20))
	if A == c {
		goto D
	}
	if A != 0 {
		z = A
		goto C
	}
	k = 1
	e = l
	goto e
m:
	if c == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if F == 0 {
		goto l
	}
	i = F
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if V == 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if G != 0 {
		i = G
		goto E
	}
l:
	H = 0
G:
	I = H
	goto n
F:
	H = i
	goto G
o:
	s = 0
	goto d
p:
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if J != 0 {
		d = J
		goto b
	}
	goto q
s:
	d = 0
	goto b
i:
	w = O
	x = 2
	goto j
v:
	N = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if N != 0 {
		O = N
		goto i
	}
	goto w
c:
	k = 2
	e = n
	goto e
z:
	y = 0
	m.StepsLeft = a - 1
	Fn4470(m, y, 8686027, y)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = y
	goto c
y:
	n = 0
	goto c
D:
	k = 0
	e = l
	goto e
k:
	Q = t - 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = Q
	g = e
	t = Q
	goto u
A:
	P = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if P != 0 {
		n = P
		goto c
	}
	goto B
t:
	m.StepsLeft = a - 1
	Fn6612(m, l0, o, l1, l2)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, f, o, p, q, r, s, t, g, u, v, w, h, x, y int32
	var d, z, A, B, i, C, D, E, F, G, j, H, I, J, k, K int32
	var L, e, N, O, P, Q, R, S, T, l, U, V, W int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto f
	}
	if c != 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = o | 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, p, q, 14)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if s&16 == 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if u&1 != 0 {
		goto i
	}
	h = g
j:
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
		goto k
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b
	return l1 + 1
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = U | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, V, l1, 26)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return l1
l:
	base.MemoryFill(m, e, int32(0), int32(48))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, R, l1, 29)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3440
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, P, l1, 29)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3439
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3438
	goto c
e:
	switch c - 32 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto n
	default:
	}
	if c == 39 {
		goto m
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
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if H&1 != 0 {
		goto q
	}
	k = j
r:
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
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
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
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
o:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto p
q:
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
	goto r
}
func Fn6760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, f, r, s, t, g, u, v, w, h, x, y int32
	var d, z, A, B, i, C, D, E, F, G, j, H, I, J, k, K int32
	var L, e, N, O, P, Q, R, S, T, l, U, V, W int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto f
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
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if u&1 != 0 {
		goto i
	}
	h = g
j:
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
		goto k
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b
	return l1 + 1
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = U | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, V, l1, 27)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return l1
l:
	base.MemoryFill(m, e, int32(0), int32(48))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, R, l1, 30)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3443
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, P, l1, 30)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3442
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3441
	goto c
e:
	switch c - 32 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto n
	default:
	}
	if c == 39 {
		goto m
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
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if H&1 != 0 {
		goto q
	}
	k = j
r:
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
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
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
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
o:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto p
q:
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
	goto r
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, x, y, z, e, A, B, C, D, E, f, n, i, F, o int32
	var p, G, H, I, J, q, K, L, N, O, P, Q, r, R, S, T int32
	var g, U, V, W, X, Y, j, Z, aa, ab, s, ac, ad, k, ae, af int32
	var t, ag, u, v, l, ah, ai, w, d int32
	_ = F
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto g
	}
	w = c
h:
	d = w
b:
	m.StepsLeft = b
	return d
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if G == 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if v == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = v + 1
	l = c
c:
	c = l + 1
	goto e
i:
	if h != 13 {
		goto l
	}
	e = c + 1
	if uint32(l2) <= uint32(e) {
		goto m
	}
	m.StepsLeft = b - 1
	C = Fn6744(m, l0, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = l2
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = 10
	*(*uint8)(unsafe.Add(a, uint32(E-1))) = uint8(f)
	n = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	F = base.B2i32(i == f)
	if i == f {
		goto n
	}
	o = e
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = o
	if i == f {
		goto p
	}
	p = c
q:
	l = p
	goto c
l:
	if h != 93 {
		l = c
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = l2
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3464
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	A = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3463
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3425
	m.StepsLeft = b
	return e
n:
	o = n
	goto o
p:
	p = e
	goto q
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, H, I, 12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K != 0 {
		goto r
	}
	r = q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = T
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if U == V {
		t = g
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if W&16 == 0 {
		goto t
	}
	j = g
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if Z&1 != 0 {
		goto v
	}
	s = j
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, s, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if k != 0 {
		t = k
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if af != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
r:
	m.StepsLeft = b - 1
	L = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = l2
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = Q
	goto s
d:
	base.MemoryFill(m, t, int32(0), int32(48))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	m.StepsLeft = b
	return l2
t:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = Y
	goto u
v:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = ab
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13
	m.StepsLeft = b
	return l2
g:
	w = l2
	goto h
}
func Fn6975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, q, E, r, F, j, s, t, c, h, k, l, G, H, I int32
	var J, u, v, K, n, d, L, N, O, P, w, e, Q, R, S, x int32
	var y, T, z, U, A, B, f, V, W, X, o, Y, Z, p, i, aa int32
	var ab, ac, ad, g, ae, af, ag, ah int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3557
	C = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	switch C {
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
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 1
	m.StepsLeft = a
	return 0
d:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)))
	m.StepsLeft = a
	return ah
c:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(b, uint32(ae)))
	*(*int32)(unsafe.Add(b, uint32(af)+16)) = g
	goto d
a:
	p = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(p)+24))
	if i == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(b, uint32(i)+8))
	switch ac - 1 {
	case 0, 2:
		p = i
		goto m
	default:
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(ad))) = i
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3551
	goto d
i:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Y = Fn6962(m, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	if Y != 0 {
		g = o
		goto c
	}
	goto a
j:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if y != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = T
p:
	U = *(*int32)(unsafe.Add(b, uint32(z)+16))
	if x == U {
		goto q
	}
	A = 24
r:
	B = A + x
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(B)))
	if f == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if V == 1 {
		goto t
	}
u:
	B = f + 24
	goto s
k:
	P = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	w = P
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(w)+24))
	if e == 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if Q != 1 {
		w = e
		goto v
	}
	m.StepsLeft = a - 1
	R = Fn6962(m, l0, l1, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		g = e
		goto c
	}
	goto a
l:
	K = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	n = K
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if d == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if L != 1 {
		n = d
		goto e
	}
	m.StepsLeft = a - 1
	N = Fn6962(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		n = d
		goto e
	}
	g = d
	goto c
h:
	D = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if q != 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = E
x:
	F = *(*int32)(unsafe.Add(b, uint32(r)+16))
	j = D
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(j)+12))
	t = 0
	c = s
	h = j
	k = base.B2i32(base.B2i32(s == t) == t)
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto z
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if H != 1 {
		goto A
	}
	m.StepsLeft = a - 1
	I = Fn6962(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		j = c
		goto y
	}
	g = c
	goto c
w:
	r = q
	goto x
B:
	c = l
	k = 1
	goto f
g:
	c = u
	h = v
	k = 0
	goto f
z:
	if h == F {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if l != 0 {
		goto B
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)+20))
	u = l
	v = G
	goto g
A:
	u = c
	v = c
	goto g
b:
	m.StepsLeft = a
	return 0
o:
	z = y
	goto p
q:
	A = 12
	goto r
t:
	m.StepsLeft = a - 1
	W = Fn6962(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		g = f
		goto c
	}
	goto u
n:
	m.StepsLeft = a - 1
	aa = Fn6984(m, l0, p)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = a
	return aa
}
func Fn7303(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ai, p, A, aj, B, ak, s, C, D, E, al, F, G, H, I int32
	var am, an, d, t, J, ao, ap, aq, i, K, ar, as, L, c, q, h int32
	var N, O, P, at, au, Q, R, av, S, T, j, U, aw, ax, ay, az int32
	var V, e, W, aA, aB, aC, X, aD, aE, aF, aG, aH, Y, Z, aI, u int32
	var v, aJ, w, aK, aa, f, g, k, l, aL, ab, aM, aN, ac, r, aO int32
	var ad, x, ae, af, ag, aP, y, n, o, aQ, ah, aR int32
	z = 0
	ai = m.G0
	p = ai - 16
	m.G0 = p
	A = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != A {
		goto m
	}
	s = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto n
	}
	D = 1
	if C == D {
		d = 0
		goto f
	}
	m.StepsLeft = b - 1
	E = Fn689(m, s, 1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if E != 0 {
		d = E
		goto f
	}
	F = 9
	G = s
	H = D
	I = 5
o:
	m.StepsLeft = b - 1
	Fn672(m, F, H, 0, I, G)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if J == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(t-12)))
	if K == 0 {
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if ar != 2 {
		goto h
	}
	if d != 0 {
		goto q
	}
	c = 0
r:
	q = 0
	h = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch N - 9 {
	case 0, 4:
		goto s
	case 1, 3:
		goto j
	case 2, 5:
		f = q
		goto b
	default:
	}
	if N != 1 {
		goto j
	}
	if c == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 3 {
		goto t
	}
	Q = O
u:
	if Q != 5 {
		goto g
	}
	R = 5
	m.StepsLeft = b - 1
	av = Fn4695(m, c+16, R, 8443007, R)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto g
	}
	g = 8680781
e:
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ab = l + 16
	if k != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ab))) = uint8(aM)
	goto a
n:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	d = an
	goto f
m:
	B = 1
	m.StepsLeft = b - 1
	Fn671(m, B, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		F = A
		G = z
		H = z
		I = 0
		goto o
	}
c:
	m.StepsLeft = b
	return
p:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, p)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto a
h:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch aN - 9 {
	case 0, 4:
		goto x
	default:
		ae = i
	}
y:
	if d != 0 {
		goto z
	}
	af = 0
A:
	m.StepsLeft = b - 1
	ag = Fn5465(m, ae, af)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if ag == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn10596(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4978(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ah = o + 16
	if n != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(n+ah))) = uint8(aR)
	goto a
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto D
	}
	L = 0
E:
	c = L
	goto r
D:
	L = d
	goto E
F:
	g = f
	goto e
b:
	goto F
s:
	m.StepsLeft = b - 1
	aa = Fn5451(m, h)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		h = aa
		goto i
	}
	f = q
	goto b
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if w == 0 {
		f = q
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aK == 1 {
		h = w
		goto i
	}
	f = q
	goto b
g:
	S = c + 16
	if c != 0 {
		goto G
	}
	T = 0
H:
	j = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if U == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	ax = Fn5025(m, aw, T)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+36))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	g = az
	goto e
t:
	P = 3
	m.StepsLeft = b - 1
	at = Fn4695(m, c+16, P, 8509289, P)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(c)+12))
		Q = au
		goto u
	}
	g = 8568525
	goto e
G:
	T = S
	goto H
k:
	V = j + 44
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	if e != 0 {
		goto K
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == u {
		f = u
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aJ == 1 {
		j = v
		goto I
	}
	f = u
	goto b
d:
	V = e + 24
	goto J
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if W == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	aB = Fn6525(m, W, aA)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if c != 0 {
		goto L
	}
	if X != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aH = Fn5025(m, aG, 8443007)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto d
	}
M:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y != 0 {
		goto N
	}
O:
	g = 0
	goto e
L:
	m.StepsLeft = b - 1
	aD = Fn5025(m, X, 8443007)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aF = Fn5025(m, aE, S)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto M
	}
	goto d
N:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aI != 0 {
		f = Z
		goto b
	}
	goto O
v:
	base.MemoryCopy(m, ab, g, k)
	goto w
x:
	if i == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac == 0 {
		goto l
	}
	r = ac
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aO == 1 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ad != 0 {
		r = ad
		goto P
	}
l:
	x = 0
R:
	if x == 0 {
		goto a
	}
	ae = x
	goto y
Q:
	x = r
	goto R
z:
	af = d + 16
	goto A
B:
	base.MemoryCopy(m, ah, y, n)
	goto C
}
func Fn7419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, r, F, G, H, I, d, J, K, e, L, s, t, i, j int32
	var u, v, N, O, w, g, x, h, y, z, k, P, Q, R, S, l int32
	var T, U, V, W, A, B, n, X, f, o, Y, p, C, Z, q, aa int32
	var ab, D, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	_, _ = ad, ag
	E = m.G0
	c = E - 48
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	r = 12720360
g:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 40
	m.StepsLeft = b - 1
	H = Fn709(m, G, 8719341, c+32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if J&64 != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e == 0 {
		goto e
	}
	if e != d {
		goto i
	}
	k = e
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if P&64 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn714(m, k)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if T == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l-12)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = m.G0
	f = X - 16
	m.G0 = f
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn7576(m, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto m
	}
	if n == 0 {
		goto n
	}
	D = p
o:
	ac = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	m.StepsLeft = b - 1
	ad = Fn4537(m, D, ac, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	if l2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	r = 12720408
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8436789, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	m.StepsLeft = b - 1
	Fn682(m, 0, 2, 8500473, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 != 0 {
		goto q
	}
	w = e
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(g == d)
	if g == d {
		h = x
		goto d
	}
	if g != 0 {
		w = g
		goto r
	}
	h = x
d:
	y = h
s:
	if y == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if z == 0 {
		goto e
	}
	k = z
	goto j
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if s == 0 {
		goto t
	}
	t = s + 1
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = t - 1
	u = 0
	v = base.B2i32(j != u)
	if j == u {
		h = v
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+i)))
	if O != d {
		t = j
		i = i + 4
		goto u
	}
	h = v
	goto d
t:
	y = 0
	goto s
k:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8436789, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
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
n:
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	ag = Fn4559(m, p, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
m:
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	q = 0
	m.StepsLeft = b - 1
	Fn4504(m, C, q, q, q)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	D = ab
	goto o
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, p, aI, f, c, Y, J, K, Z, v, aa, w, aJ, e, ab, ac int32
	var ad, ae, L, N, af, x, ag, l, aK, g, ah, ai, aj, O, P, ak int32
	var y, al, q, aL, d, r, am, z, an, A, B, h, aM, aN, aO, n int32
	var ao, ap, C, Q, D, R, aq, ar, E, aP, s, as, at, au, S, T int32
	var av, F, aw, o, aQ, i, ax, ay, az, U, V, aA, G, aB, t, aR int32
	var aC, j, H, aD, aE, aF, W, X, aG, I, aH, u, aS, aT int32
	k = l2
	p = 0
	aI = m.G0
	f = aI - 240
	m.G0 = f
	c = f + 32
	if base.B2i32(c == p)|0 == p {
		goto i
	}
	e = p
j:
	ab = e + 79
	ac = 0
	if base.B2i32(c == ac)|base.B2i32(uint32(ab) <= uint32(e)) == ac {
		goto k
	}
	g = e
l:
	ah = 0
	if base.B2i32(c == ah)|base.B2i32(196 <= uint32(g)) == ah {
		goto m
	}
	d = g
n:
	r = int32(uint32(k) >> 24)
	if base.B2i32(base.B2i32(r == 32)|base.B2i32(4294967285 < uint32(r-58))|base.B2i32(4294967269 < uint32(r-91)) == 0)&base.B2i32(uint32(r-123) < 4294967270) != 0 {
		goto a
	}
	am = int32(uint32(k) >> 16)
	z = am & 255
	if base.B2i32(base.B2i32(z == 32)|base.B2i32(4294967285 < uint32(z-58))|base.B2i32(4294967269 < uint32(z-91)) == 0)&base.B2i32(uint32(z-123) < 4294967270) != 0 {
		goto a
	}
	an = int32(uint32(k) >> 8)
	A = an & 255
	if base.B2i32(base.B2i32(A == 32)|base.B2i32(4294967285 < uint32(A-58))|base.B2i32(4294967269 < uint32(A-91)) == 0)&base.B2i32(uint32(A-123) < 4294967270) != 0 {
		goto a
	}
	B = k & 255
	if base.B2i32(base.B2i32(B == 32)|base.B2i32(4294967285 < uint32(B-58))|base.B2i32(4294967269 < uint32(B-91)) == 0)&base.B2i32(uint32(B-123) < 4294967270) != 0 {
		goto a
	}
	h = d + c
	aM = 14887
	*(*uint16)(unsafe.Add(b, uint32(h)+5)) = uint16(aM)
	*(*uint8)(unsafe.Add(b, uint32(h)+4)) = uint8(k)
	*(*uint8)(unsafe.Add(b, uint32(h)+3)) = uint8(an)
	*(*uint8)(unsafe.Add(b, uint32(h)+2)) = uint8(am)
	*(*uint8)(unsafe.Add(b, uint32(h)+1)) = uint8(r)
	aN = 39
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(aN)
	aO = 32
	*(*uint8)(unsafe.Add(b, uint32(h+7))) = uint8(aO)
	j = d + 8
o:
	H = f + 32
	aD = 0
	if base.B2i32(H == aD)|base.B2i32(196 <= uint32(j)) == aD {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn7795(m, l0, H)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto r
	}
	m.G0 = f + 240
	m.StepsLeft = a
	return
i:
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	if Y == 0 {
		w = p
		goto g
	}
	J = 8707871
	K = p
	Z = Y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c+K))) = uint8(Z)
	v = K + 1
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aa == 0 {
		w = v
		goto g
	}
	if uint32(v) < 195 {
		J = J + 1
		K = v
		Z = aa
		goto s
	}
	w = v
g:
	aJ = 0
	*(*uint8)(unsafe.Add(b, uint32(c+w))) = uint8(aJ)
	e = w
	goto j
k:
	if l1 == 0 {
		l = e
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ad == 0 {
		l = e
		goto b
	}
	ae = ab - 1
	if uint32(ae) <= uint32(e) {
		l = e
		goto b
	}
	L = l1 + 1
	N = e
	af = ad
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c+N))) = uint8(af)
	x = N + 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if ag == 0 {
		l = x
		goto b
	}
	if uint32(x) < uint32(ae) {
		L = L + 1
		N = x
		af = ag
		goto t
	}
	l = x
b:
	aK = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l))) = uint8(aK)
	g = l
	goto l
m:
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	if ai == 0 {
		q = g
		goto e
	}
	aj = 195
	if uint32(aj) <= uint32(g) {
		q = g
		goto e
	}
	O = 8723668
	P = g
	ak = ai
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c+P))) = uint8(ak)
	y = P + 1
	al = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if al == 0 {
		q = y
		goto e
	}
	if uint32(y) < uint32(aj) {
		O = O + 1
		P = y
		ak = al
		goto u
	}
	q = y
e:
	aL = 0
	*(*uint8)(unsafe.Add(b, uint32(c+q))) = uint8(aL)
	d = q
	goto n
a:
	n = f + 32
	ao = 196
	ap = 0
	C = f + 23
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(ap)
	if uint32(C) <= uint32(f) {
		s = C
		goto h
	}
	Q = C
	D = k
	R = ap
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 0
	if base.B2i32(D == aq)&base.B2i32(aq < R) != 0 {
		s = Q
		goto h
	}
	ar = 1
	E = Q - ar
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(D&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(aP)
	if uint32(f) < uint32(E) {
		Q = E
		D = int32(uint32(D) >> 4)
		R = R + ar
		goto v
	}
	s = E
h:
	as = 0
	if base.B2i32(n == as)|base.B2i32(uint32(ao) <= uint32(d)) == as {
		goto w
	}
	i = d
x:
	ax = 0
	if base.B2i32(n == ax)|base.B2i32(uint32(ao) <= uint32(i)) == ax {
		goto y
	}
	aC = i
z:
	j = aC
	goto o
w:
	if s == 0 {
		o = d
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if at == 0 {
		o = d
		goto c
	}
	au = 195
	if uint32(au) <= uint32(d) {
		o = d
		goto c
	}
	S = s + 1
	T = d
	av = at
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(n+T))) = uint8(av)
	F = T + 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aw == 0 {
		o = F
		goto c
	}
	if uint32(F) < uint32(au) {
		S = S + 1
		T = F
		av = aw
		goto A
	}
	o = F
c:
	aQ = 0
	*(*uint8)(unsafe.Add(b, uint32(n+o))) = uint8(aQ)
	i = o
	goto x
y:
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	if ay == 0 {
		t = i
		goto f
	}
	az = 195
	if uint32(az) <= uint32(i) {
		t = i
		goto f
	}
	U = 8723444
	V = i
	aA = ay
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(n+V))) = uint8(aA)
	G = V + 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aB == 0 {
		t = G
		goto f
	}
	if uint32(G) < uint32(az) {
		U = U + 1
		V = G
		aA = aB
		goto B
	}
	t = G
f:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(n+t))) = uint8(aR)
	aC = t
	goto z
p:
	if l3 == 0 {
		u = j
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if aE == 0 {
		u = j
		goto d
	}
	aF = 195
	if uint32(aF) <= uint32(j) {
		u = j
		goto d
	}
	W = l3 + 1
	X = j
	aG = aE
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(H+X))) = uint8(aG)
	I = X + 1
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aH == 0 {
		u = I
		goto d
	}
	if uint32(I) < uint32(aF) {
		W = W + 1
		X = I
		aG = aH
		goto C
	}
	u = I
d:
	aS = 0
	*(*uint8)(unsafe.Add(b, uint32(H+u))) = uint8(aS)
	goto q
r:
	m.StepsLeft = a
	return
}
func Fn8033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, g, N, r, O, c, P, d, Q, R, S, T, U, h, V int32
	var W, i, X, Y, s, Z, aa, ab, ac, ad, ae, B, af, ag, ah, ai int32
	var aj, l, C, t, ak, al, am, an, ao, ap, D, aq, ar, as, at, au int32
	var n, E, e, av, f, aw, ax, ay, az, aA, j, aB, aC, k, aD, aE int32
	var o, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, p, x, u int32
	var aQ, aR, aS, aT, aU, aV, G, aW, aX, aY, aZ, a0, q, H, y, z int32
	var a1, a2, a3, A int32
	var a4, I, a5, J, a6, K, a7, L int64
	_, _, _, _ = R, T, ax, az
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w|g == v {
		goto h
	}
	if w <= g {
		A = v
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, _consts[130])) = base.I64_extend_i32_u(N - 1)
	r = w - g
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto i
	}
	e = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av <= e {
		A = 1
		goto g
	}
	f = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < aw {
		goto l
	}
	e = e + 1
	goto j
h:
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b
	return A
i:
	c = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P <= c {
		A = 1
		goto g
	}
	d = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(d < Q) {
		c = c + 1
		goto m
	}
	R = 29504096
	a4 = *(*int64)(unsafe.Add(a, _consts[130]))
	I = a4*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[130])) = I
	S = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(I)>>33)), r)
	T = 29504096
	a5 = *(*int64)(unsafe.Add(a, _consts[130]))
	J = a5*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[130])) = J
	U = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(J)>>33)), r)
	h = c + g + U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if h < V {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if W < h {
		goto b
	}
	i = d + g + S
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if i < X {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if Y < i {
		goto b
	}
	s = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if c < Z {
		l = s
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if aa < c {
		l = s
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if d < ab {
		l = s
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if ac < d {
		l = s
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if ad != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+c<<2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+d))))
	l = aj
c:
	C = l
p:
	t = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if h < ak {
		n = t
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if al < h {
		n = t
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if i < am {
		n = t
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if an < i {
		n = t
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if ao != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as+h<<2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+i))))
	n = au
d:
	E = n
r:
	m.StepsLeft = b - 1
	Fn7725(m, l0, i, h, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, l0, d, c, E)
	a = m.M
	b = m.StepsLeft
b:
	d = d + 1
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	B = 2
	af = *(*int32)(unsafe.Add(a, uint32(ae+c<<(uint(B)%32))))
	ag = *(*int32)(unsafe.Add(a, uint32(af+d<<(uint(B)%32))))
	C = ag
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	D = 2
	aq = *(*int32)(unsafe.Add(a, uint32(ap+h<<(uint(D)%32))))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+i<<(uint(D)%32))))
	E = ar
	goto r
l:
	ax = 29504096
	a6 = *(*int64)(unsafe.Add(a, _consts[130]))
	K = a6*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[130])) = K
	ay = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(K)>>33)), r)
	az = 29504096
	a7 = *(*int64)(unsafe.Add(a, _consts[130]))
	L = a7*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[130])) = L
	aA = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(L)>>33)), r)
	j = e + g + aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if j < aB {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if aC < j {
		goto a
	}
	k = f + g + ay
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if k < aD {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if aE < k {
		goto a
	}
	o = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if e < aF {
		p = o
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if aG < e {
		p = o
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if f < aH {
		p = o
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if aI < f {
		p = o
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if aJ != 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+e<<2)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+f))))
	p = aP
e:
	x = p
t:
	u = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if j < aQ {
		q = u
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if aR < j {
		q = u
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if k < aS {
		q = u
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if aT < k {
		q = u
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if aU != 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+j<<2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+k))))
	q = a0
f:
	H = q
v:
	y = 0
	z = o
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(a1) <= uint32(y) {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+z)))
	if a3 == x {
		goto x
	}
y:
	y = y + 1
	z = z + 4
	goto w
a:
	f = f + 1
	goto k
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	F = 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK+e<<(uint(F)%32))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+f<<(uint(F)%32))))
	x = aM
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	G = 2
	aW = *(*int32)(unsafe.Add(a, uint32(aV+j<<(uint(G)%32))))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+k<<(uint(G)%32))))
	H = aX
	goto v
x:
	m.StepsLeft = b - 1
	Fn7725(m, l0, k, j, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7725(m, l0, f, e, H)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn8072(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, W, t, X, f, Y, Z, u, v, aa, w, x, y, z, ab int32
	var c, A, ac, d, g, h, B, C, D, i, E, F, j, k, G, H int32
	var I, l, J, K, n, o, L, N, O, p, P, Q, ad, ae, af, ag int32
	var ah, ai, q, aj, ak, al, am, an, ao, ap, aq, R, ar, as, at, au int32
	var av, aw, ax, S, ay, T, az, U, aA, aB, aC, e, V, aD, aE int32
	var aF, aG int64
	_ = am
	r = 0
	s = 1
	W = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if W != s {
		goto f
	}
	f = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Y == 6 {
		goto g
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn689(m, f, u)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto d
	}
	w = f
	x = 9
	y = u
	z = 4
h:
	m.StepsLeft = a - 1
	Fn672(m, x, y, 0, z, w)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A < 0 {
		goto i
	}
	if uint32(A) < 12 {
		goto e
	}
	d = c + 16
	g = d
	h = 10822200
	B = 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == D {
		goto k
	}
	F = C - D
l:
	if F != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	au = Fn8073(m, c, 8673075, 4140)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
c:
	if e == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn8038(m, l1, e)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	t = 1
	m.StepsLeft = a - 1
	Fn671(m, t, t)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		w = r
		x = s
		y = r
		z = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
g:
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	c = Z
	goto d
i:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8523107, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	aB = Fn8073(m, c, 8639312, 4142)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = aB
	goto c
e:
	U = 0
	m.StepsLeft = a - 1
	Fn10345(m, U, 2, 8427927, U)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
p:
	T = 0
	m.StepsLeft = a - 1
	Fn10345(m, T, 2, 8574894, T)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
q:
	S = 0
	m.StepsLeft = a - 1
	Fn10345(m, S, 2, 8574826, S)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = a - 1
	aw = Fn8073(m, c, 8631594, 4141)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto c
k:
	i = 1
	E = B - i
	if E != 0 {
		g = g + i
		h = h + i
		B = E
		goto j
	}
	F = 0
	goto l
m:
	j = d
	k = 9405541
	G = 3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if H == I {
		goto t
	}
	K = H - I
u:
	if K != 0 {
		goto v
	}
	R = 0
	m.StepsLeft = a - 1
	Fn10345(m, R, 2, 8574860, R)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = a - 1
	as = Fn8073(m, c, 8640310, 4139)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = as
	goto c
t:
	l = 1
	J = G - l
	if J != 0 {
		j = j + l
		k = k + l
		G = J
		goto s
	}
	K = 0
	goto u
v:
	aF = *(*int64)(unsafe.Add(b, uint32(d)))
	aG = *(*int64)(unsafe.Add(b, _consts[137]))
	if aF == aG {
		goto o
	}
	n = d
	o = 9405526
	L = 3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if N == O {
		goto y
	}
	Q = N - O
z:
	if Q == 0 {
		goto w
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	ae = int32(*(*uint16)(unsafe.Add(b, _consts[138])))
	if ad == ae {
		goto r
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)))
	ag = *(*int32)(unsafe.Add(b, _consts[139]))
	if af == ag {
		goto A
	}
B:
	m.StepsLeft = a - 1
	q = Fn921(m, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q != 0 {
		goto C
	}
D:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ao != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	ap = Fn8073(m, c, 8631593, 4138)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = ap
	goto c
y:
	p = 1
	P = L - p
	if P != 0 {
		n = n + p
		o = o + p
		L = P
		goto x
	}
	Q = 0
	goto z
A:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+24))
	ai = *(*int32)(unsafe.Add(b, _consts[140]))
	if ah == ai {
		goto q
	}
	goto B
C:
	m.StepsLeft = a - 1
	ak = Fn2098(m, q)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn3120(m, q, 3)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if ak != 0 {
		goto p
	}
	goto D
n:
	V = 0
	m.StepsLeft = a - 1
	Fn10345(m, V, 2, 8610636, V)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8110(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, g, L, v, N, h, e, O, P, i, Q, w, x, r, s int32
	var y, z, R, S, A, j, B, k, C, T, t, D, U, u, V, E int32
	var F, W, X, l, n, o, p, q, Y, Z, c, aa, d, ab, ac, ad int32
	var ae, af, ag, G, ah, ai, aj, H, ak, al, am, I, an, ao, ap, J int32
	var aq, ar int32
	f = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 2 {
		goto h
	}
	h = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 8 {
		goto i
	}
	t = e
j:
	D = 1
	if t == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l = D
	n = h
	o = 0
	p = U + 16
	q = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, q, l, p, o, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	if c < 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(aa-40)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if ab == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	ad = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if af != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+16))
	G = ag
o:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8589727, 3, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if ai != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+1040))
	H = aj
q:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8502517, 5, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if al != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+2064))
	I = am
s:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8535618, 4, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if ao != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+uint32(_consts[142])))
	J = ap
u:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8612758, 5, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
v:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = Z
	goto f
h:
	v = 2
	m.StepsLeft = b - 1
	Fn671(m, v, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		l = 0
		n = f
		o = f
		p = f
		q = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	u = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 4 {
		goto w
	}
	F = 2
	m.StepsLeft = b - 1
	W = Fn696(m, u, g+12, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto v
	}
	l = F
	n = u
	o = 0
	p = f
	q = 9
	goto b
i:
	if e == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if i == e {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if Q&1 != 0 {
		goto x
	}
	A = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(j == e)
	if j == e {
		k = B
		goto d
	}
	if j != 0 {
		A = j
		goto y
	}
	k = B
d:
	C = k
z:
	if C != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[141]))
	t = T
	goto j
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if w == 0 {
		goto A
	}
	x = w + 1
	r = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = x - 1
	y = 0
	z = base.B2i32(s != y)
	if s == y {
		k = z
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+r)))
	if S != e {
		x = s
		r = r + 4
		goto B
	}
	k = z
	goto d
A:
	C = 0
	goto z
k:
	l = D
	n = h
	o = 18
	p = f
	q = 9
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	c = E
	goto f
g:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8560551, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac <= c {
		goto g
	}
	goto m
n:
	G = int32(uint32(c)>>16) & 255
	goto o
p:
	H = int32(uint32(c)>>8) & 255
	goto q
r:
	I = c & 255
	goto s
t:
	J = int32(uint32(c) >> 24)
	goto u
}
func Fn8119(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, au, d, av, P, aw, s, i, ax, ay, t, az, Q, R, z, A int32
	var S, T, aA, aB, U, u, V, v, W, aC, B, X, C, aD, aE, Y int32
	var aF, aG, aH, D, aI, aJ, Z, aK, aL, E, aa, aM, aN, ab, aO, aP int32
	var F, aQ, ac, ad, aR, aS, j, k, l, n, o, aT, aU, e, aV, c int32
	var G, H, h, aW, ae, aX, I, af, ag, f, ah, ai, aj, J, p, K int32
	var w, L, aY, x, y, aZ, a0, ak, al, q, am, an, ao, N, a1, ap int32
	var aq, ar, r, as, at, O int32
	g = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	av = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if av != 5 {
		goto p
	}
	s = l0 + 48
	i = *(*int32)(unsafe.Add(b, _consts[141]))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ax == 8 {
		goto q
	}
	B = i
r:
	X = 1
	if B != 0 {
		goto s
	}
	j = 18
	k = s
	l = X
	n = g
	o = 9
a:
	m.StepsLeft = a - 1
	Fn672(m, o, l, n, j, k)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
t:
	m.G0 = d + 16
	m.StepsLeft = a
	return
g:
	aV = *(*int32)(unsafe.Add(b, uint32(s)))
	c = *(*int32)(unsafe.Add(b, uint32(aV-40)))
	G = *(*int32)(unsafe.Add(b, uint32(d)+12))
	H = *(*int32)(unsafe.Add(b, uint32(d)+8))
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h|e < 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[135])))
	if aW == 0 {
		goto u
	}
v:
	aX = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[143])))
	I = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[143]))) = I
	if I < H {
		goto w
	}
	af = I
x:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if H < ag {
		goto y
	}
	f = ag - 1
z:
	ah = 0
	if ah < G {
		goto A
	}
	ai = ah
B:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if G < aj {
		goto C
	}
	J = aj - 1
D:
	K = J
	L = -1
	p = K
	w = L
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p < 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aY = Fn7727(m, c, p, f)
	b = m.M
	a = m.StepsLeft
	if aY == h {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7725(m, c, p, f, e)
	b = m.M
	a = m.StepsLeft
	K = p - 1
	L = p
	p = K
	w = L
	goto E
F:
	aU = *(*int32)(unsafe.Add(b, uint32(d)))
	e = aU
	goto g
p:
	P = 5
	m.StepsLeft = a - 1
	Fn671(m, P, P)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		j = 0
		k = g
		l = g
		n = g
		o = 1
		goto a
	}
b:
	m.StepsLeft = a
	return
i:
	D = l0 + 80
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aI == 4 {
		goto G
	}
	Z = 3
	m.StepsLeft = a - 1
	aK = Fn696(m, D, d+8, Z)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto j
	}
	j = 0
	k = D
	l = Z
	n = g
	o = 9
	goto a
s:
	aH = *(*int32)(unsafe.Add(b, uint32(B)+4))
	j = 0
	k = s
	l = X
	n = aH + 16
	o = 3
	goto a
d:
	C = l0 - -64
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aD == 4 {
		goto H
	}
	Y = 2
	m.StepsLeft = a - 1
	aF = Fn696(m, C, d+12, Y)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto i
	}
	j = 0
	k = C
	l = Y
	n = g
	o = 9
	goto a
q:
	if i == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(b, uint32(s)))
	t = *(*int32)(unsafe.Add(b, uint32(ay)+16))
	if t == i {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	if az&1 != 0 {
		goto I
	}
	U = t
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(U)+8))
	V = base.B2i32(u == i)
	if u == i {
		v = V
		goto e
	}
	if u != 0 {
		U = u
		goto J
	}
	v = V
e:
	W = v
K:
	if W != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(b, _consts[141]))
	B = aC
	goto r
I:
	Q = *(*int32)(unsafe.Add(b, uint32(t)+272))
	if Q == 0 {
		goto L
	}
	R = Q + 1
	z = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = R - 1
	S = 0
	T = base.B2i32(A != S)
	if A == S {
		v = T
		goto e
	}
	aA = *(*int32)(unsafe.Add(b, uint32(t)+288))
	aB = *(*int32)(unsafe.Add(b, uint32(aA+z)))
	if aB != i {
		R = A
		z = z + 4
		goto M
	}
	v = T
	goto e
L:
	W = 0
	goto K
H:
	aE = *(*int32)(unsafe.Add(b, uint32(C)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aE
	goto i
j:
	E = l0 + 96
	aa = 4
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if aM == aa {
		goto N
	}
	ab = 4
	m.StepsLeft = a - 1
	aO = Fn696(m, E, d+ab, ab)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		goto k
	}
	j = 0
	k = E
	l = aa
	n = g
	o = 9
	goto a
G:
	aJ = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aJ
	goto j
k:
	F = l0 + 112
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if aQ == 4 {
		goto O
	}
	ad = 5
	m.StepsLeft = a - 1
	aR = Fn696(m, F, d, ad)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto F
	}
	j = 0
	k = F
	l = ad
	n = g
	o = 9
	goto a
N:
	aN = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aN
	goto k
O:
	ac = *(*int32)(unsafe.Add(b, uint32(F)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ac
	e = ac
	goto g
P:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto t
c:
	goto P
u:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if base.B2i32(ae <= e)|base.B2i32(ae <= h) != 0 {
		goto c
	}
	goto v
w:
	af = H
	goto x
y:
	f = af
	goto z
A:
	ai = G
	goto B
C:
	J = ai
	goto D
Q:
	if w == -1 {
		goto f
	}
	x = J
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = x + 1
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aZ <= y {
		goto l
	}
	m.StepsLeft = a - 1
	a0 = Fn7727(m, c, y, f)
	b = m.M
	a = m.StepsLeft
	if a0 == h {
		goto l
	}
	m.StepsLeft = a - 1
	Fn7725(m, c, y, f, e)
	b = m.M
	a = m.StepsLeft
	x = y
	goto R
h:
	goto Q
f:
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[143]))) = aX
	goto c
S:
	if f <= 0 {
		goto m
	}
	ak = 1
	al = f - ak
	q = w
	am = ak
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x < q {
		goto m
	}
	m.StepsLeft = a - 1
	an = Fn7727(m, c, q, al)
	b = m.M
	a = m.StepsLeft
	ao = base.B2i32(an == h) | base.B2i32(e == an)
	if am != 0 {
		goto U
	}
	N = ao
n:
	q = q + 1
	am = N
	goto T
l:
	goto S
m:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if a1-1 <= f {
		goto f
	}
	ap = 1
	aq = f + ap
	ar = ap
	r = w
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x < r {
		goto f
	}
	m.StepsLeft = a - 1
	as = Fn7727(m, c, r, aq)
	b = m.M
	a = m.StepsLeft
	at = base.B2i32(as == h) | base.B2i32(e == as)
	if ar != 0 {
		goto W
	}
	O = at
o:
	ar = O
	r = r + 1
	goto V
U:
	if ao != 0 {
		N = 1
		goto n
	}
	m.StepsLeft = a - 1
	Fn7741(m, c, q, al, h, e)
	b = m.M
	a = m.StepsLeft
	N = 0
	goto n
W:
	if at != 0 {
		O = 1
		goto o
	}
	m.StepsLeft = a - 1
	Fn7741(m, c, r, aq, h, e)
	b = m.M
	a = m.StepsLeft
	O = 0
	goto o
}
func Fn8143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, c, ag, E, ah, l, e, ai, aj, n, ak, F, G, s, t int32
	var H, I, al, am, J, o, K, p, L, an, u, N, v, ao, ap, O int32
	var aq, ar, as, w, at, au, P, av, aw, x, Q, ax, ay, R, az, aA int32
	var y, aB, S, T, aC, aD, f, g, h, i, j, aE, aF, z, aG, k int32
	var U, V, W, X, A, aH, q, Y, Z, B, aI, r, aa, ab, C, ac int32
	var ad, D, ae int32
	d = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != 5 {
		goto i
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 8 {
		goto j
	}
	u = e
k:
	N = 1
	if u != 0 {
		goto l
	}
	f = 18
	g = l
	h = N
	i = d
	j = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, j, h, i, f, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	k = *(*int32)(unsafe.Add(a, uint32(aG-40)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = 0
	if X < z {
		goto n
	}
	A = X
o:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = aH - 1
	if A < q {
		goto p
	}
	Y = q
q:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = Y
	Z = 0
	if Z < W {
		goto r
	}
	B = Z
s:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = aI - 1
	if B < r {
		goto t
	}
	aa = r
u:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134]))) = aa
	ab = 0
	if ab < V {
		goto v
	}
	C = ab
w:
	if C < q {
		goto x
	}
	ac = q
y:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))) = ac
	ad = 0
	if ad < U {
		goto z
	}
	D = ad
A:
	if D < r {
		goto B
	}
	ae = r
C:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto m
D:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aF
	goto e
i:
	E = 5
	m.StepsLeft = b - 1
	Fn671(m, E, E)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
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
	w = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto E
	}
	P = 3
	m.StepsLeft = b - 1
	av = Fn696(m, w, c+8, P)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto g
	}
	f = 0
	g = w
	h = P
	i = d
	j = 9
	goto a
l:
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = 0
	g = l
	h = N
	i = as + 16
	j = 3
	goto a
c:
	v = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto F
	}
	O = 2
	m.StepsLeft = b - 1
	aq = Fn696(m, v, c+12, O)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto f
	}
	f = 0
	g = v
	h = O
	i = d
	j = 9
	goto a
j:
	if e == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if n == e {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ak&1 != 0 {
		goto G
	}
	J = n
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(o == e)
	if o == e {
		p = K
		goto d
	}
	if o != 0 {
		J = o
		goto H
	}
	p = K
d:
	L = p
I:
	if L != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[141]))
	u = an
	goto k
G:
	F = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if F == 0 {
		goto J
	}
	G = F + 1
	s = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = G - 1
	H = 0
	I = base.B2i32(t != H)
	if t == H {
		p = I
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+288))
	am = *(*int32)(unsafe.Add(a, uint32(al+s)))
	if am != e {
		G = t
		s = s + 4
		goto K
	}
	p = I
	goto d
J:
	L = 0
	goto I
F:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	goto f
g:
	x = l0 + 96
	Q = 4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ax == Q {
		goto L
	}
	R = 4
	m.StepsLeft = b - 1
	az = Fn696(m, x, c+R, R)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		goto h
	}
	f = 0
	g = x
	h = Q
	i = d
	j = 9
	goto a
E:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	goto g
h:
	y = l0 + 112
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aB == 4 {
		goto M
	}
	T = 5
	m.StepsLeft = b - 1
	aC = Fn696(m, y, c, T)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		goto D
	}
	f = 0
	g = y
	h = T
	i = d
	j = 9
	goto a
L:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	goto h
M:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	z = S
	goto e
n:
	A = z
	goto o
p:
	Y = A
	goto q
r:
	B = W
	goto s
t:
	aa = B
	goto u
v:
	C = V
	goto w
x:
	ac = C
	goto y
z:
	D = U
	goto A
B:
	ae = D
	goto C
}
func Fn8368(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn709(m, u, 8522050, c)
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
	d = Fn8350(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if A&1 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if B&1 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8579145, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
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
	Fn679(m, 1, 8506232, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	F = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	G = Fn718(m, l1, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	e = Fn8360(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(h-12))) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = h - 4
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(h-8))) = p
	if p&1 == r {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn4978(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(g) < uint32(i) {
		goto k
	}
	if i == 0 {
		j = g
		goto d
	}
	base.MemoryCopy(m, f, n+16, i)
	j = g
d:
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != j {
		goto m
	}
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
f:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8579186, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if D != 0 {
		goto c
	}
	goto h
i:
	base.MemoryFill(m, f, int32(0), g)
	goto j
k:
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
	goto d
m:
	s = k + f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Y = X ^ 54
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	k = k + 1
	goto l
}
func Fn8381(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, o, ai, aj, ak, A, al, B, am, an, e, w, ao, ap, aq int32
	var C, ar, D, as, E, F, p, at, au, f, g, x, av, aw, ax, G int32
	var ay, H, az, I, J, q, aA, aB, h, i, y, aC, aD, aE, K, aF int32
	var L, aG, N, O, r, aH, aI, s, j, z, aJ, aK, aL, P, aM, Q int32
	var aN, R, S, t, aO, aP, k, l, u, aQ, aR, aS, T, aT, U, aU int32
	var V, W, v, aV, aW, n, aX, aY, X, aZ, a0, Y, a1, a2, Z, aa int32
	var a3, a4, a5, a6, d, a7, ab, a8, a9, ba, bb, ac, bc, bd, ad, ae int32
	var be, bf, bg, bh, af, bi, bj, ag, bk, bl, bm, bn, bo, bp int32
	_, _, _, _, _, _ = am, a1, a3, a8, bc, bk
	ah = m.G0
	c = ah - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	aj = Fn709(m, ai, 8522058, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	A = o - 12
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if al != 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ao&4 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = D + (as|w)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	p = F + D
	at = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if w == at {
		goto q
	}
r:
	E = p + 12
	goto p
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	B = 0
	m.StepsLeft = b - 1
	am = Fn506(m, B, 8425836, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av&4 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = H + (az|x)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto e
	}
	q = J + H
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if x == aA {
		goto v
	}
w:
	I = q + 12
	goto u
f:
	goto s
d:
	f = 0
	goto f
o:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ap) <= uint32(w) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = aq + 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		f = C
		goto f
	}
	goto d
q:
	au = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if au == 0 {
		f = p
		goto f
	}
	goto r
x:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC&4 != 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = L + (aG|y)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto g
	}
	r = O + L
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if y == aH {
		goto A
	}
B:
	N = r + 12
	goto z
h:
	goto x
e:
	h = 0
	goto h
t:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aw) <= uint32(x) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = ax + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ay != 0 {
		h = G
		goto h
	}
	goto e
v:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aB == 0 {
		h = q
		goto h
	}
	goto w
C:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	z = 3
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aJ&4 != 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = Q + (aN|z)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto i
	}
	t = S + Q
	aO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if z == aO {
		goto F
	}
G:
	R = t + 12
	goto E
j:
	goto C
g:
	s = 0
	goto j
y:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aD) <= uint32(y) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	K = aE + 32
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aF != 0 {
		s = K
		goto j
	}
	goto g
A:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aI == 0 {
		s = r
		goto j
	}
	goto B
H:
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aQ&u != 0 {
		goto I
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = U + (aU|u)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto k
	}
	v = W + U
	aV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == aV {
		goto K
	}
L:
	V = v + 12
	goto J
l:
	goto H
i:
	k = 0
	goto l
D:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aK) <= uint32(z) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	P = aL + 48
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aM != 0 {
		k = P
		goto l
	}
	goto i
F:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP == 0 {
		k = t
		goto l
	}
	goto G
M:
	if f == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if base.B2i32(k == 0)|base.B2i32(aX != 6) != 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if base.B2i32(h == 0)|base.B2i32(aY != 4) != 0 {
		goto c
	}
	X = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if base.B2i32(n == X)|(base.B2i32(s == X)|base.B2i32(aZ != 4)) != 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a0 == 7 {
		goto N
	}
c:
	Y = 0
	m.StepsLeft = b - 1
	a1 = Fn506(m, Y, 8609729, Y)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
m:
	goto M
k:
	n = 0
	goto m
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aR) <= uint32(u) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = aS + 64
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aT != 0 {
		n = T
		goto m
	}
	goto k
K:
	aW = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aW == 0 {
		n = v
		goto m
	}
	goto L
N:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z&1 != 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	d = Fn8350(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ba == 0 {
		goto Q
	}
	ad = o - 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	m.StepsLeft = b - 1
	ae = Fn8360(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o-8))) = Z
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32, int32))(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	af = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ad, a5, s)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if af != 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn717(m, o, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
O:
	aa = 0
	m.StepsLeft = b - 1
	a3 = Fn506(m, aa, 8576945, aa)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
P:
	ab = 0
	m.StepsLeft = b - 1
	a8 = Fn506(m, ab, 8506166, ab)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ac = 0
	m.StepsLeft = b - 1
	bc = Fn527(m, ac, ac, 8576902, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
R:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	ag = 0
	m.StepsLeft = b - 1
	bk = Fn527(m, ag, ag, 8693785, c+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn8382(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var r, s, N, h, a, e, d, f, g, l, t, n, o, u, v, w int32
	var p, x, y, i, z, O, A, B, j, P, C, Q, D, E, q, k int32
	var F, G, H, I, J, K, L int32
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = s + N
	a = s
	e = l2
	d = r & 255
	f = int32(uint32(r) >> 8)
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(l2+l3<<2-e < 9)|base.B2i32(uint32(h) <= uint32(a)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = f<<8 | d
	*(*int32)(unsafe.Add(b, uint32(l1))) = h - a
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	m.StepsLeft = c
	return (e - l2) >> 2
b:
	a = K
	d = L
	goto a
c:
	g = a + 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d {
	case 0:
		goto d
	default:
		a = g
		goto a
	case 3:
		goto e
	case 4:
		goto f
	case 8:
	}
	K = g
	L = 3
	goto b
f:
	B = 4
	if h-g < B {
		a = h
		d = B
		goto a
	}
	j = a + 4
	P = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	C = 63
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	D = Q&C ^ 32
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	q = 8
	k = 0
	if f == k {
		a = j
		d = q
		f = k
		goto a
	}
	F = 4
	*(*int32)(unsafe.Add(b, uint32(e))) = (l<<2^128)&252 | int32(uint32(D)>>(uint(F)%32))
	if f == 1 {
		a = j
		e = e + F
		d = q
		f = k
		goto a
	}
	G = 2
	H = 8
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = D<<4&240 | (int32(uint32(E)>>(uint(G)%32))&15 ^ H)
	if f == G {
		a = j
		e = e + H
		d = q
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = (P&C | E<<6 ^ 32) & 255
	I = f - 3
	if I != 0 {
		goto g
	}
	J = 8
h:
	a = j
	e = e + 12
	d = J
	f = I
	goto a
e:
	a = g
	d = 4
	f = l&63 ^ 32
	goto a
d:
	t = 0
	if base.B2i32(l != 98)|base.B2i32(h-g < 5) != 0 {
		a = g
		d = t
		goto a
	}
	n = g
	o = 8721006
	u = 5
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if v == w {
		goto j
	}
	y = v - w
k:
	if y != 0 {
		a = g
		d = t
		goto a
	}
	i = a + 6
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = 3
	if uint32(h) <= uint32(i) {
		K = i
		L = z
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = i + 1
	if O != 10 {
		i = A
		goto l
	}
	a = A
	d = z
	goto a
j:
	p = 1
	x = u - p
	if x != 0 {
		n = n + p
		o = o + p
		u = x
		goto i
	}
	y = 0
	goto k
g:
	J = 4
	goto h
}
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, D, E, r, F, G, l, d, f, g, H, h, n, I, J int32
	var K, L, N, e, o, s, t, O, P, Q, u, R, i, p, v, w int32
	var x, y, z, S, j, k, A, T, B, U, V, W, q int32
	C = m.G0
	c = C - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = D
	E = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = E
	r = c + 24
	m.StepsLeft = a - 1
	F = Fn8421(m, l2, c+28, r, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = l0
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(l2))) = V
	W = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = W
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = q
	l = l + 4
	d = d - 1
	goto d
e:
	f = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(g) <= 127 {
		goto f
	}
	H = 38
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(H)
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f + 1
	h = 10885312
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	if n == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(h+4)))
	if g != I {
		h = h + 8
		goto g
	}
	m.StepsLeft = a - 1
	J = Fn10596(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn8421(m, l2, c+28, c+24, J+d)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+28))
	e = N
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if s != 0 {
		goto j
	}
	O = 59
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(O)
	q = e + 1
	goto c
f:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(g)
	q = f + 1
	goto c
h:
	m.StepsLeft = a - 1
	P = Fn8421(m, l2, c+28, c+24, d+11)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+28))
	R = 35
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(R)
	i = g
	p = 0
	v = 12
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto l
	}
	j = u + 2
	k = p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = j - 1
	if k != 0 {
		goto n
	}
	U = 59
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(U)
	q = j
	goto c
j:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(s)
	t = 1
	e = e + t
	o = o + t
	goto i
l:
	w = 1
	x = v - w
	y = 10
	z = base.I32_div_u_s(i, y)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i-z*y)+uint32(_consts[145]))))
	*(*uint8)(unsafe.Add(b, uint32(x+(c+12)))) = uint8(S)
	i = z
	p = p - w
	v = x
	goto k
n:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k+r))))
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(T)
	B = 1
	j = j + B
	k = k + B
	goto m
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, C, D, E, F, G, o, p, f, i, j, e, q, d, r int32
	var s, H, I, t, J, K, L, k, N, O, l, P, Q, g, R, n int32
	var u, v, w, x, y, z, A, S, T, h int32
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	m.StepsLeft = c - 1
	E = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = l0
	p = l1
	f = G
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = o
	j = p + 4
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 4 {
		goto g
	}
	e = j - 1
	q = i + 4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	switch d - 10 {
	case 0:
		goto h
	case 1, 2:
		goto d
	case 3:
		i = q
		j = e
		goto f
	default:
	}
	if d != 0 {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 1
	h = r
c:
	o = q
	p = e - 4
	f = h
	goto e
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	goto a
d:
	if 72 <= uint32(f) {
		goto i
	}
	l = f
j:
	if base.B2i32(d != 61)&base.B2i32(uint32(d) <= 127) == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(d)
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + A
	h = l + A
	goto c
h:
	m.StepsLeft = c - 1
	H = Fn8421(m, l2, b+12, b+8, e-2)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = 2573
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 2
	h = 0
	goto c
i:
	m.StepsLeft = c - 1
	K = Fn8421(m, l2, b+12, b+8, e)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = 10
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(N)
	O = 3389
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 3
	l = 0
	goto j
k:
	m.StepsLeft = c - 1
	P = Fn8421(m, l2, b+12, b+8, e-1)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = 61
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
	n = d & 15
	if uint32(n) < 10 {
		goto l
	}
	u = n + 55
m:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(u)
	v = d & 255
	w = int32(uint32(v) >> 4)
	if uint32(v) < 160 {
		goto n
	}
	x = w + 55
o:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(x)
	y = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + y
	h = l + y
	goto c
l:
	u = n | 48
	goto m
n:
	x = w | 48
	goto o
}
func Fn8490(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, n, v, d, o, g, w, h, p, q, r, e, f, i, b, j int32
	var x, y, s, t, u, k int32
	if uint32(l0) <= 1119 {
		d = l0<<1 + 10919376
		goto b
	}
	if l0 == 8254 {
		goto f
	}
	l = l0 << 1
	if uint32(l0+-8192) <= 4351 {
		d = l + 10905232
		goto b
	}
	if uint32(l0-19968) <= 20991 {
		d = l + 10890384
		goto b
	}
	n = *(*int32)(unsafe.Add(c, _consts[146]))
	if uint32(l0) < uint32(n) {
		goto d
	}
	v = *(*int32)(unsafe.Add(c, _consts[147]))
	if uint32(v) <= uint32(l0) {
		goto d
	}
	d = (l0-n)<<1 + 10972304
b:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(d))))
	if o != 0 {
		h = o
		goto e
	}
g:
	switch l0 - 65504 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if l0 == 0 {
		goto k
	}
	if l0 == 165 {
		goto l
	}
	if l0 == 65340 {
		goto m
	}
	if l0 != 65293 {
		goto n
	}
	m.StepsLeft = a
	return 8541
c:
	m.StepsLeft = a
	return k
a:
	f = 11553
	i = 10972768
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 11647 {
		goto p
	}
	y = int32(*(*uint16)(unsafe.Add(c, uint32(i))))
	if y != l0 {
		goto q
	}
	m.StepsLeft = a
	return f
e:
	p = 65535
	q = h & p
	r = 32640
	if uint32(r) < uint32((h+r)&p) {
		k = q
		goto c
	}
	e = q
	goto a
d:
	g = l0 - 57344
	if 1879 < uint32(g) {
		goto g
	}
	w = base.I32_div_u_s(g&65535, int32(94))
	h = w*162 + g + 32545
	goto e
f:
	e = 65662
	goto a
m:
	m.StepsLeft = a
	return 8512
j:
	m.StepsLeft = a
	return 8780
i:
	m.StepsLeft = a
	return 8562
h:
	m.StepsLeft = a
	return 8561
k:
	m.StepsLeft = a
	return l0
l:
	e = 65628
	goto a
n:
	if l0 != 8741 {
		e = 0
		goto a
	}
	m.StepsLeft = a
	return 8514
r:
	s = 65535
	t = 94
	u = base.I32_div_u_s(b&s, t)
	k = (b - u*t + u<<8 + 31009) & s
	goto c
p:
	b = 0
	j = 10973296
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 376 {
		k = e
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(c, uint32(j))))
	if l0 == x {
		goto r
	}
	b = b + 1
	j = j + 2
	goto s
q:
	f = f + 1
	i = i + 2
	goto o
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, K, g, c, d, h, e, u, v, k, L, l, w, N, O, f int32
	var n, x, i, y, o, z, p, A, P, Q, B, q, C, j, D, r int32
	var E, s, R, F, G, H, I, J int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = t + K
	c = l2
	d = t
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(g) <= uint32(d))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(c)) == 0 {
		goto i
	}
	v = c
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - k
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = b
	return (v - l2) >> 2
b:
	c = c + 4
	d = h
	goto a
c:
	c = c + 4
	d = J
	goto a
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	l = d + 2
	w = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(w)%32))+uint32(_consts[148]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(w)%32))+uint32(_consts[149]))))
	f = N + O
	if uint32(f-368) <= 641 {
		goto l
	}
	if 11279 < uint32(f) {
		goto d
	}
m:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[150]))))
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	c = c + 4
	d = l
	goto a
i:
	h = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	u = base.I32_extend8_s(e)
	if 0 <= u {
		goto n
	}
	if uint32((u+95)&255) <= 62 {
		goto o
	}
	if h != g {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	v = c + 4
	k = g
	goto j
n:
	if e != 126 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8254
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto b
p:
	if e != 92 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 165
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 65216
	J = h
	goto c
d:
	q = 303
	C = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q <= j {
		goto t
	}
	D = j + (q - 1)
	r = int32(uint32(D) >> 1)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D&-2)+uint32(_consts[151]))))
	if f < E {
		goto u
	}
	if uint32(f) <= uint32(E) {
		s = r
		goto e
	}
	j = r + 1
	goto s
l:
	n = 25
	x = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= i {
		goto x
	}
	y = i + (n - 1)
	o = int32(uint32(y) >> 1)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y&-2)+uint32(_consts[152]))))
	if f < z {
		goto y
	}
	if uint32(f) <= uint32(z) {
		p = o
		goto f
	}
	i = o + 1
	goto w
z:
	if p < 0 {
		goto m
	}
	A = p << 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(A)+uint32(_consts[153]))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	c = c + 8
	d = l
	goto a
f:
	goto z
x:
	p = -1
	goto f
y:
	n = o
	x = i
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	J = I
	goto c
h:
	H = G
	I = l
	goto g
A:
	if 0 <= s {
		goto B
	}
	F = -1
	if base.B2i32(e == 160)|base.B2i32(uint32(e-253) < 3)|base.B2i32(e == 128) != 0 {
		H = F
		I = h
		goto g
	}
	G = F
	goto h
e:
	goto A
t:
	s = -1
	goto e
u:
	q = r
	C = j
	goto r
B:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[155]))))
	G = R | 131072
	goto h
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	f := m.M
	var p, v, h, c, i, q, j, k, l, d, r, e, s, t, n, o int32
	var u, a, b int32
	p = *(*int32)(unsafe.Add(f, uint32(l0)))
	v = *(*int32)(unsafe.Add(f, uint32(l1)))
	h = p + v
	c = p
	i = 0
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(h) <= uint32(c) {
		goto d
	}
	q = l2 + i
	if uint32(l2+l3<<2) <= uint32(q) {
		goto d
	}
	j = c + 1
	k = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	l = base.I32_extend8_s(k)
	if 0 <= l {
		a = j
		b = k
		goto a
	}
	if base.B2i32(93 < uint32((l+95)&255))|base.B2i32(uint32(h) <= uint32(j)) == 0 {
		goto g
	}
	if base.B2i32(l != -114)|base.B2i32(uint32(h) <= uint32(j)) != 0 {
		a = j
		b = -1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(f, uint32(c)+1)))
	if 63 <= uint32((s+95)&255) {
		goto h
	}
	t = s + 65216
i:
	a = c + 2
	b = t
a:
	*(*int32)(unsafe.Add(f, uint32(q))) = b
	c = a
	i = i + 4
	goto f
b:
	a = d
	b = -1
	goto a
c:
	u = int32(*(*uint16)(unsafe.Add(f, uint32(o+(n+e<<1)))))
	if u != 0 {
		a = d
		b = u
		goto a
	}
	goto b
e:
	n = 10889328
	o = -322
	goto c
d:
	*(*int32)(unsafe.Add(f, uint32(l1))) = h - c
	*(*int32)(unsafe.Add(f, uint32(l0))) = c
	m.StepsLeft = g
	return i >> 2
g:
	d = c + 2
	r = int32(*(*uint8)(unsafe.Add(f, uint32(c)+1)))
	if 93 < uint32((r+95)&255) {
		goto b
	}
	e = k*94 + r - 15134
	if uint32(e) <= 298 {
		goto j
	}
	if uint32(e-1289) < 94 {
		goto k
	}
	if uint32(e) < 7969 {
		goto e
	}
	if 375 < uint32(e-8433) {
		goto b
	}
	n = 10973296
	o = -16866
	goto c
j:
	switch e - 192 {
	case 0:
		a = d
		b = 65340
		goto a
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	switch e - 241 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if e == 221 {
		goto p
	}
	if e != 298 {
		goto e
	}
	a = d
	b = 65506
	goto a
o:
	a = d
	b = 65505
	goto a
n:
	a = d
	b = 65504
	goto a
p:
	a = d
	b = 65293
	goto a
m:
	a = d
	b = 8741
	goto a
l:
	a = d
	b = 65374
	goto a
k:
	n = 10972768
	o = -2578
	goto c
h:
	t = -1
	goto i
}
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, i, g, d, f, e, h, j, t, u, v int32
	var w, x, y, z, A, k, l, B, n, C, D int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	m.StepsLeft = c - 1
	r = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	i = l0
	g = l1 + 1
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(d) <= 1105 {
		goto h
	}
	f = d << 1
	if uint32(d+-8192) <= 1645 {
		e = f + 11144704
		goto a
	}
	if uint32(d-12032) <= 1245 {
		e = f + 11140320
		goto a
	}
	if uint32(d-19712) <= 21148 {
		e = f + 11127456
		goto a
	}
	if uint32(d-43776) <= 11427 {
		e = f + 11121632
		goto a
	}
	if uint32(d-63488) <= 523 {
		e = f + 11105072
		goto a
	}
	if 230 < uint32(d-65280) {
		goto d
	}
	e = f + 11102544
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(h) < 41216 {
		goto d
	}
	if 160 < uint32(h&255) {
		goto i
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) <= 127 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	m.StepsLeft = c - 1
	Fn8668(m, d, 4550, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	x = Fn8421(m, l2, b+12, b+8, g-2)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto c
	}
k:
	i = i + 4
	g = g - 1
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	goto k
i:
	m.StepsLeft = c - 1
	z = Fn8421(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = 8
	B = h<<(uint(l)%32) | int32(uint32(h)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(B)
	n = k + 2
	goto e
h:
	e = d<<1 + 11158864
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(d)
	n = j + 1
	goto e
}
func Fn8531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, s, t, i, g, d, f, e, h, j, u, v, w int32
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
	g = l1 + 1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 1 {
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
	f = d << 1
	if uint32(d+-8192) <= 1645 {
		e = f + 11144704
		goto a
	}
	if uint32(d-12032) <= 1245 {
		e = f + 11140320
		goto a
	}
	if uint32(d-19712) <= 21148 {
		e = f + 11127456
		goto a
	}
	if uint32(d-43776) <= 11427 {
		e = f + 11121632
		goto a
	}
	if uint32(d-63488) <= 523 {
		e = f + 11105072
		goto a
	}
	if 230 < uint32(d-65280) {
		goto h
	}
	e = f + 11102544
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
	Fn8668(m, d, 4551, l2)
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
	z = Fn8421(m, l2, b+12, b+8, g-2)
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
	g = g - 1
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto k
i:
	if uint32(h) <= 127 {
		goto l
	}
	m.StepsLeft = c - 1
	B = Fn8421(m, l2, b+12, b+8, g)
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
	e = d<<1 + 11158864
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
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var n, w, l, c, i, o, p, e, f, q, b, r, j, s, t, g int32
	var k, x, y, z, A, d, u, v int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = n + w
	c = n
	i = 0
f:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if uint32(l) <= uint32(c) {
		goto e
	}
	o = l2 + i
	if uint32(l2+l3<<2) <= uint32(o) {
		goto e
	}
	p = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = e & 255
	if 0 <= e {
		j = f
		goto b
	}
	if f == 128 {
		j = 8364
		goto b
	}
	if f != 255 {
		goto g
	}
	j = 63733
b:
	u = j
	v = p
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	c = v
	i = i + 4
	goto f
a:
	u = d
	v = c + 2
	goto h
c:
	if base.B2i32(6 < uint32((e+95)&255))|base.B2i32(160 < uint32(b)) == 0 {
		goto i
	}
	t = f*192 + b
	g = t - 24832
	if uint32(g) < 6443 {
		goto d
	}
	k = t - 24768
	if uint32(g) <= 7870 {
		goto j
	}
	if uint32(g) < 16698 {
		goto d
	}
	if uint32(g) <= 16702 {
		goto k
	}
	if 80 < uint32(k-24080) {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[156]))))
	d = z
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l - c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = h
	return i >> 2
g:
	q = -1
	if uint32(l) <= uint32(p) {
		j = q
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(b == 127)|base.B2i32(uint32((b+1)&255) < 65) != 0 {
		d = q
		goto a
	}
	if 6 <= uint32((e+86)&255) {
		goto l
	}
	if uint32(b) < 161 {
		goto c
	}
m:
	if 4294967287 < uint32(e) {
		goto n
	}
	r = -170
o:
	d = (r+f)*94 + b + 57183
	goto a
l:
	if uint32(e) < 4294967288 {
		goto c
	}
	if 160 < uint32(b) {
		goto m
	}
	goto c
n:
	r = -242
	goto o
i:
	if base.I32_extend8_s(b) < 0 {
		goto p
	}
	s = -64
q:
	d = f*96 + b + s + 43110
	goto a
p:
	s = -65
	goto q
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[157]))))
	d = A
	goto a
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[158]))))
	d = x
	goto a
k:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[159]))))
	d = y
	goto a
}
func Fn8599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, d, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, f, g, au, av, aw, c int32
	_ = av
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	d = -1
	switch h - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
c:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == f {
		c = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	av = m.T0[g].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = f
a:
	m.StepsLeft = b
	return c
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12)&63)+uint32(_consts[160]))))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae < 0 {
		c = d
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&63)+uint32(_consts[160]))))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj < 0 {
		c = d
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e&63)+uint32(_consts[160]))))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, al, am)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao < 0 {
		c = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 45, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as < 0 {
		c = d
		goto a
	}
	goto c
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>14)&63)+uint32(_consts[160]))))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, C, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 0 {
		c = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>8)&63)+uint32(_consts[160]))))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, H, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K < 0 {
		c = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>2)&63)+uint32(_consts[160]))))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q < 0 {
		c = d
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e<<4&48)+uint32(_consts[160]))))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, S, T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 0 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 45, X)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto c
	}
	c = d
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&63)+uint32(_consts[160]))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l < 0 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&63)+uint32(_consts[160]))))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, o, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r < 0 {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e<<2&60)+uint32(_consts[160]))))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w < 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 45, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if 0 <= A {
		goto c
	}
	c = d
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn8687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, A, g, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, h, R, d, S, i, T, U, j int32
	var V, W, k, X, Y, l, Z, n, o, aa, p, e, ab, q, ac, ad int32
	var r, f, ae, af, ag, c, s int32
	_, _, _, _, _, _, _, _, _ = z, B, D, F, H, J, L, O, af
	m.StepsLeft = b - 1
	Fn315(m, 11662032, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = 4700
	m.StepsLeft = b - 1
	Fn8688(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if v == 1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[163])) = 4701
e:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if x == 1 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	z = Fn400(m, 8630416, 13, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 1
	m.StepsLeft = b - 1
	B = Fn400(m, 8629911, 13, g, g, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn400(m, 8643371, 13, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn400(m, 8645320, 12, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn400(m, 8643415, 20, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn400(m, 8643394, 20, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn400(m, 8643436, 20, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn400(m, 8643457, 19, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	h = m.T0[Q].(func(*base.Module, int32) int32)(m, 8644862)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = h
	d = -1
	if h == 0 {
		c = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	i = m.T0[S].(func(*base.Module, int32) int32)(m, 8643808)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = i
	if i == 0 {
		c = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	j = m.T0[U].(func(*base.Module, int32) int32)(m, 8644845)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = j
	if j == 0 {
		c = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	k = m.T0[W].(func(*base.Module, int32) int32)(m, 8643791)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = k
	if k == 0 {
		c = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	l = m.T0[Y].(func(*base.Module, int32) int32)(m, 8666661)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = l
	if l == 0 {
		c = d
		goto b
	}
	n = 11760240
	o = 36
	base.MemoryCopy(m, int32(12622500), n, o)
	base.MemoryCopy(m, n, int32(12618164), o)
	aa = m.G0
	p = 16
	e = aa - p
	m.G0 = e
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ab)
	m.StepsLeft = b - 1
	q = Fn323(m, 8528327, 20, e+15)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	m.G0 = e + p
	if q != 0 {
		goto h
	}
	r = ac
i:
	if ad != 0 {
		goto j
	}
	f = 0
k:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	af = Fn534(m, f+16, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 0
b:
	if c != -1 {
		goto l
	}
	s = -1
m:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	if w != 0 {
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	Fn1365(m, 11660000)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	r = q
	goto i
j:
	f = r
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[171])) = 4703
	*(*int32)(unsafe.Add(a, _consts[172])) = 4702
	*(*int32)(unsafe.Add(a, _consts[173])) = 4705
	*(*int32)(unsafe.Add(a, _consts[174])) = 4706
	*(*int32)(unsafe.Add(a, _consts[175])) = 4707
	s = 0
	goto m
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, D, E, F, h, j, p, q, G, k, v, i, H, r, s int32
	var w, x, e, l, I, J, y, f, K, L, n, N, O, P, Q, R int32
	var S, o, z, T, U, A, V, W, X, Y, g int32
	var c, B, t, C float64
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	d = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 1 {
	case 0:
		goto g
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
	default:
	case 8:
		goto m
	case 9:
		goto n
	}
	g = -1
c:
	m.StepsLeft = b
	return g
a:
	o = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if z&33554432 != 0 {
		goto p
	}
	if z&16777216 != 0 {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	A = base.B2i32(U == 8)
r:
	if A == 0 {
		g = 0
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	W = Fn4665(m, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3261(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	d = P + 8
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto s
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto t
	}
	n = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
l:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 0
	p = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < p {
		g = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p <= 47 {
		goto w
	}
x:
	k = h + 16
	v = l0 + 4
	i = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	r = base.B2i32(H == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(k+r))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		f = i
		goto b
	}
	w = q - r
	x = 10
	if base.B2i32(x < w)|base.B2i32(w == x)&base.B2i32(51 <= s) != 0 {
		f = i
		goto b
	}
	e = s - 48
	l = r + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	if q == l {
		goto z
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	y = (J - 48) & 255
	if 9 < uint32(y) {
		f = i
		goto b
	}
	e = e*10 + y
	l = l + 1
	goto y
g:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = F
		m.StepsLeft = b
		return 0
	}
d:
	m.StepsLeft = b
	return 0
w:
	if p != 45 {
		g = j
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((G-58)&255) < 246 {
		g = j
		goto c
	}
	goto x
A:
	if f == 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	goto A
z:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == 45 {
		goto B
	}
	if e < 0 {
		f = i
		goto b
	}
C:
	f = 1
	goto b
B:
	if e-1 < 0 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - e
	goto C
s:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	n = u
	goto e
t:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	B = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(t, float64(0)) != 0 {
		goto D
	}
	C = t
E:
	n = base.I32_trunc_sat_f64_u(C)
	goto e
D:
	C = base.F64_add(base.F64_ceil(t), B)
	goto E
u:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	goto v
p:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	o = T - 56
	goto o
q:
	A = 1
	goto r
}
func Fn8856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, f, af, ag, ah, g, v, ai, aj, ak, C, al, D, am, E int32
	var F, p, an, ao, h, i, w, ap, aq, ar, G, as, H, at, I, J int32
	var q, au, av, j, k, x, aw, ax, ay, K, az, L, aA, N, O, r int32
	var aB, aC, l, n, y, aD, aE, aF, P, aG, Q, aH, R, S, s, aI int32
	var aJ, d, z, aK, aL, T, aM, aN, aO, U, V, aP, W, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, o, a6 int32
	var X, Y, A, B, Z, aa, a7, a8, ab, t, ac, u, ad, a9, ba, bb int32
	var bc int32
	_, _, _, _ = aN, aT, a4, bb
	ae = m.G0
	c = ae - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	ag = Fn709(m, af, 8522058, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai&4 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = D + (am|v)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto c
	}
	p = F + D
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if v == an {
		goto q
	}
r:
	E = p + 12
	goto p
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
s:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ap&4 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = H + (at|w)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto d
	}
	q = J + H
	au = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if w == au {
		goto v
	}
w:
	I = q + 12
	goto u
e:
	goto s
c:
	h = 0
	goto e
o:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aj) <= uint32(v) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = ak + 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if al != 0 {
		h = C
		goto e
	}
	goto c
q:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ao == 0 {
		h = p
		goto e
	}
	goto r
x:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aw&4 != 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = L + (aA|x)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto f
	}
	r = O + L
	aB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if x == aB {
		goto A
	}
B:
	N = r + 12
	goto z
g:
	goto x
d:
	j = 0
	goto g
t:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aq) <= uint32(w) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = ar + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if as != 0 {
		j = G
		goto g
	}
	goto d
v:
	av = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if av == 0 {
		j = q
		goto g
	}
	goto w
C:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = 3
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aD&4 != 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (aH|y)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto h
	}
	s = S + Q
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if y == aI {
		goto F
	}
G:
	R = s + 12
	goto E
i:
	goto C
f:
	l = 0
	goto i
y:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(ax) <= uint32(x) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	K = ay + 32
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if az != 0 {
		l = K
		goto i
	}
	goto f
A:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aC == 0 {
		l = r
		goto i
	}
	goto B
H:
	z = 0
	if base.B2i32(l == z)|(base.B2i32(h == z)|base.B2i32(j == z)) != 0 {
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aK != 4 {
		goto j
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aL != 7 {
		goto j
	}
	if d == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if base.B2i32(T == 1)|base.B2i32(T == 6) != 0 {
		goto m
	}
j:
	aM = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	aN = Fn506(m, aM, 8609686, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
k:
	goto H
h:
	d = 0
	goto k
D:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aE) <= uint32(y) {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = aF + 48
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aG != 0 {
		d = P
		goto k
	}
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aJ == 0 {
		d = s
		goto k
	}
	goto G
m:
	U = f - 56
	V = f - 32
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aP&-16842752 | W&16842751
	if W&16777216 != 0 {
		goto I
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if 2 <= uint32((aR-7)&255) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn8836(m, l0+16, U, j, 0, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
K:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn717(m, f, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[58]))
	if aY != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ != 6 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = Fn3210(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e == 0 {
		goto L
	}
	o = *(*int32)(unsafe.Add(a, _consts[177]))
	if e == o {
		goto n
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if a6&1 != 0 {
		goto M
	}
	ab = e
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(t == o)
	if t == o {
		u = ac
		goto l
	}
	if t != 0 {
		ab = t
		goto N
	}
	u = ac
l:
	ad = u
O:
	if ad != 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	bb = Fn527(m, ba, 0, 8464016, c+16)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
I:
	m.StepsLeft = b - 1
	Fn4647(m, U)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-48))) = 0
	goto K
J:
	aS = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aT = Fn506(m, aS, 8424689, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	a4 = Fn527(m, a3, 0, 8430790, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f-4))) = e
	goto b
M:
	X = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if X == 0 {
		goto P
	}
	Y = X + 1
	A = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = Y - 1
	Z = 0
	aa = base.B2i32(B != Z)
	if B == Z {
		u = aa
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+288))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+A)))
	if a8 != o {
		Y = B
		A = A + 4
		goto Q
	}
	u = aa
	goto l
P:
	ad = 0
	goto O
}
func Fn8946(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, c, x, k, y, l, z, n, A, B, C, D, E int32
	var F, o, p, G, f, H, I, g, J, K, h, L, N, q, O, r int32
	var e, s, P, Q, i, j, R, t, S int32
	var T, U, V int64
	u = m.G0
	d = u - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if x == -1 {
		goto e
	}
	l = c - 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8591515, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(c-84)))
	C = *(*int32)(unsafe.Add(a, uint32(c-88)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	T = *(*int64)(unsafe.Add(a, uint32(c-72)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	F = *(*int32)(unsafe.Add(a, uint32(c-120)))
	U = *(*int64)(unsafe.Add(a, uint32(c-116)))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	o = c - 40
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if G&4 == 0 {
		h = p
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, f, I, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if J&64 != 0 {
		h = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	h = f
c:
	L = *(*int32)(unsafe.Add(a, uint32(c-28)))
	N = *(*int32)(unsafe.Add(a, uint32(c-32)))
	q = 0
	m.StepsLeft = b - 1
	Fn3205(m, h, L, N, l1, 3, d, q, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 10 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s - 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if t&65280 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	goto a
f:
	n = c + -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		goto h
	}
	goto g
i:
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
j:
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8967(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, i, q, z, A, B, r, C, D, E, F, G, g int32
	var s, H, I, J, K, L, j, N, O, P, Q, k, t, R, S, T int32
	var U, V, h, W, X, Y, Z, aa, l, ab, ac, ad, ae, n, af, ag int32
	var ah, ai, aj, ak, o, al, am, an, ao, p, ap, u, aq, e, ar, as int32
	var at, au, v, av, f, aw, ax, ay, az, d, aA int32
	_, _, _ = C, H, W
	w = m.G0
	c = w - 48
	m.G0 = c
	m.StepsLeft = b - 1
	x = Fn8929(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i & -65537
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i | 65536
	if i&256 != 0 {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if E != 3 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	s = c + 32
	m.StepsLeft = b - 1
	H = Fn114(m, F, G, g, 8501453, 11, s, g, g, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	if J != 0 {
		goto l
	}
	t = c + 32
	m.StepsLeft = b - 1
	R = Fn4685(m, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	m.StepsLeft = b - 1
	W = Fn114(m, U, V, h, 8501437, 11, c, h, h, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[58]))
	if Y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[179]))
	m.StepsLeft = b - 1
	ah = Fn719(m, l0+88, ag, 2, c, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ah != -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = 0
	if ak&16 == o {
		p = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	am = Fn498(m, al)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		p = o
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ao = Fn499(m, an)
	a = m.M
	b = m.StepsLeft
	p = ao ^ 1
e:
	if p == 0 {
		goto c
	}
f:
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u&9 != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn8935(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
j:
	q = l0 + 32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if A == 10 {
		goto p
	}
	r = q
q:
	m.StepsLeft = b - 1
	C = Fn737(m, z, l0+48, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
p:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	r = B + 8
	goto q
l:
	m.StepsLeft = b - 1
	Fn4647(m, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = 0
	if L&16 == j {
		k = j
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	O = Fn498(m, N)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		k = j
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Q = Fn499(m, P)
	a = m.M
	b = m.StepsLeft
	k = Q ^ 1
g:
	if k != 0 {
		goto f
	}
	goto c
m:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = 0
	if aa&16 == l {
		n = l
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ac = Fn498(m, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		n = l
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ae = Fn499(m, ad)
	a = m.M
	b = m.StepsLeft
	n = ae ^ 1
h:
	if n != 0 {
		goto f
	}
	goto c
n:
	if u&8 != 0 {
		goto r
	}
	v = l0 + 32
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if av == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	ay = Fn4671(m, v)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	goto o
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq == 6 {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn4671(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	goto b
t:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ar&64 != 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	d = e
	goto b
s:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		d = f
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	d = f
	goto b
}
func Fn9056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, x, q, y, j, r, z, k, l, A, c, f, B, s, C int32
	var D, E, n, t, g, F, o, e, u, G, v, H, h, i, I, w int32
	var J int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	q = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	if p&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(j) < 2 {
		goto d
	}
	r = l1 + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r+j-1))))
	if z != 47 {
		goto d
	}
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k - 1
	if uint32(l) < 2 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14+k))))
	if A == 47 {
		k = l
		goto f
	}
	c = l
h:
	m.StepsLeft = b - 1
	f = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = f + 16
	if c != 0 {
		goto i
	}
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(C)
	n = c
	t = f
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	g = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(g) {
		goto m
	}
	o = base.B2i32(n != 0)
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	v = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	if u&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	h = o - base.B2i32(o != 0)
	m.StepsLeft = b - 1
	i = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	w = i + 16
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(J)
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	m.StepsLeft = b
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if D&64 == 0 {
		goto r
	}
s:
	n = j
	t = l1
	goto k
g:
	c = 1
	goto h
i:
	base.MemoryCopy(m, s, r, c)
	goto j
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	goto s
t:
	g = g - 1
	goto l
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+(l1+15)))))
	if F != 47 {
		goto t
	}
	o = g
	goto n
o:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	base.MemoryCopy(m, w, l1+16, h)
	goto q
}
func Fn9255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, f, A, B, C, e, D, E, F, i, G, H, I, J, j int32
	var k, K, L, d, l, p, N, O, g, q, P, r, s, t, Q, n int32
	var u, R, h, S, T, v, U, V, W, w, X, Y, Z, aa, o, x int32
	var ab, ac, ad, y, ae, af, ag int32
	var ah int64
	_ = Z
	z = m.G0
	c = z - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	B = Fn709(m, A, 8522058, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	e = f - 16
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if 0 <= E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	G = Fn9251(m, e, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.B2i32(G == -1)|base.B2i32(i == 0) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	j = f - 12
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = L
	l = K
	p = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != o {
		goto g
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn717(m, f, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N&4 != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = O
	q = d + 24
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 0 {
		goto c
	}
	if g == 0 {
		goto k
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if W != 0 {
		goto l
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Z = Fn4536(m, Y, g, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	d = q
	l = l - 1
	p = g
	goto e
i:
	g = p
	q = d + 16
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		h = d
		goto d
	}
	if r&255 == 10 {
		goto n
	}
	n = d
o:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
	h = n
d:
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = S + T<<4
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(v))) = ah
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	goto c
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if Q == 0 {
		h = t
		goto d
	}
	n = t
	goto o
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	goto m
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
q:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	goto h
p:
	m.StepsLeft = b - 1
	ab = Fn4979(m, x, o<<4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = ab
	goto q
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, s, t, i, f, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, g, L, N, O, P, j, Q, k, l int32
	var h, n, R, S, d, T, U, V, W, o, X, p, Y, Z, q, aa int32
	var ab, ac, ad, ae, af, r, ag, ah, ai, aj, ak int32
	_, _, _, _, _ = z, I, ab, ad, aj
	e = m.G0
	c = e + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 16
	m.StepsLeft = b - 1
	u = Fn9289(m, f, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if x&2 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	D = Fn4385(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn4533(m, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	I = Fn4551(m, H, e+-48)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	L = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	O = *(*int32)(unsafe.Add(a, uint32(i-12)))
	m.StepsLeft = b - 1
	Fn721(m, c, 8446207, 5, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4508(m, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	if g == 0 {
		goto c
	}
	k = 0
	if k < g {
		goto g
	}
	l = k
h:
	h = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	d = R + S*h
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ad = Fn4551(m, j, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if af == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
d:
	h = h + 1
	goto i
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	z = Fn506(m, y, 8685752, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn728(m, c, 8432714, 13, e+-16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aj = Fn4551(m, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
g:
	l = g
	goto h
j:
	m.StepsLeft = b - 1
	T = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	m.StepsLeft = b - 1
	Fn728(m, e+-32, 8610482, 4, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if W != 0 {
		goto k
	}
l:
	p = d + 16
	m.StepsLeft = b - 1
	Fn728(m, e+-32, 8390805, 8, p)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if Z != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ab = Fn4551(m, j, e+-32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	goto l
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
	goto n
}
func Fn9320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, f, j, A, p, q, r, k, B, l, C, D, E, d, g int32
	var s, t, F, h, u, G, i, n, H, v, I, o, J, w, K, L int32
	var N, O, P, x, Q, R, S, T, y, e int32
	z = m.G0
	c = z - 32
	m.G0 = c
	f = -1
	m.StepsLeft = b - 1
	j = Fn4501(m, l0, 8446207, 5)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		e = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 4 {
		e = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto e
	}
	if p != 0 {
		e = f
		goto a
	}
	r = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	m.StepsLeft = b - 1
	k = Fn4501(m, l0, 8432714, 13)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		e = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B != 7 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = D
	g = E
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s == 0 {
		goto c
	}
	if l3 != 0 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if P != 0 {
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn9290(m, R, d, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[58]))
	if T != 0 {
		goto b
	}
c:
	d = d + (C<<1&8 ^ 24)
	g = g - 1
	goto g
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
e:
	q = p & 3
	if q != 0 {
		r = q
		goto f
	}
	e = f
	goto a
k:
	if g != 0 {
		goto l
	}
	y = 0
m:
	e = y
	goto a
b:
	goto k
h:
	if s != 7 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if F != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn4501(m, t, 8610482, 4)
	a = m.M
	b = m.StepsLeft
	u = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	i = Fn4501(m, G, 8390805, 8)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(h == u)|base.B2i32(i == u) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if v&65280 != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if w&65280 != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn9290(m, L, c, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	if O == 0 {
		goto c
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	goto q
d:
	m.StepsLeft = b
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	goto j
l:
	y = -1
	goto m
}
func Fn9364(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, ai, g, h, aj, G, ak, al, l, am, H, f, i, an, t int32
	var ao, I, ap, aq, ar, j, J, as, K, at, au, av, c, aw, L, e int32
	var N, ax, ay, u, v, az, O, w, P, n, o, aA, Q, aB, aC, R int32
	var x, S, y, z, aD, T, U, aE, aF, A, B, aG, V, C, W, p int32
	var q, aH, X, aI, aJ, Y, D, Z, E, F, aa, r, ab, aK, ac, s int32
	var ad, aL, ae, af, aM, k, ag int32
	_, _ = ax, aE
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ah == 47 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = al + 16
	m.StepsLeft = b - 1
	am = Fn10596(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	H = Fn10584(m, l, 47, am+1)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto m
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto n
	}
o:
	c = d
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = aw + 36
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N == 0 {
		goto p
	}
	u = N
q:
	v = *(*int32)(unsafe.Add(a, uint32(L)+16))
	az = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v+(az|u)<<2)))
	if O == -1 {
		goto e
	}
	w = O + v
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if P == e {
		y = w
		goto f
	}
	n = w
	o = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aA != u) != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != aB {
		goto g
	}
	m.StepsLeft = b - 1
	aC = Fn10583(m, o+16, e+16, Q)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		y = n
		goto f
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == -1 {
		goto e
	}
	x = R + v
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S != e {
		n = x
		o = S
		goto r
	}
	y = x
f:
	z = y
s:
	if z == 0 {
		goto t
	}
	aa = z
u:
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		k = r
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		k = r
		goto a
	}
	if ab&128 == 0 {
		af = r
		goto h
	}
	ag = r
v:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ag
l:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = ai - 1
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	G = h + 16
	if g != 0 {
		goto w
	}
x:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(G+g))) = uint8(ak)
	c = h
	goto d
b:
	m.StepsLeft = b
	return 0
w:
	base.MemoryCopy(m, G, d+17, g)
	goto x
m:
	f = H - l
	m.StepsLeft = b - 1
	i = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	t = i + 16
	if f != 0 {
		goto y
	}
z:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(f+t))) = uint8(ao)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	aq = Fn4499(m, t, f, 8683458, 1, I+16, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if J&64 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	K = as - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	if J&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	c = aq
	goto d
y:
	base.MemoryCopy(m, t, l, f)
	goto z
A:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto o
a:
	m.StepsLeft = b
	return k
h:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	k = af
	goto a
B:
	s = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad&64 != 0 {
		k = s
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		k = s
		goto a
	}
	if ad&128 != 0 {
		ag = s
		goto v
	}
	af = s
	goto h
p:
	m.StepsLeft = b - 1
	ax = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = ay
	goto q
e:
	z = 0
	goto s
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = aD + 36
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == 0 {
		goto C
	}
	A = U
D:
	B = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(B+(aG|A)<<2)))
	if V == -1 {
		goto i
	}
	C = V + B
	W = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if W == c {
		E = C
		goto j
	}
	p = C
	q = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aH != A) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X != aI {
		goto k
	}
	m.StepsLeft = b - 1
	aJ = Fn10583(m, q+16, c+16, X)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		E = p
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Y == -1 {
		goto i
	}
	D = Y + B
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z != c {
		p = D
		q = Z
		goto E
	}
	E = D
j:
	F = E
F:
	if F == 0 {
		goto B
	}
	aa = F
	goto u
C:
	m.StepsLeft = b - 1
	aE = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = aF
	goto D
i:
	F = 0
	goto F
}
func Fn9399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, e, i, f, j, k, D, p, q, E, F, G, r, H, I, s int32
	var t, J, K, L, u, N, O, aa, ab, ac, ad, ae, af, P, c, ag int32
	var l, ah, ai, Q, aj, v, ak, al, am, R, an, ao, w, x, ap, S int32
	var y, T, n, o, aq, U, ar, as, V, z, W, A, B, at, au, av int32
	var aw, C, X, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, d, h, Y int32
	var aH, aI, aJ, g int32
	_, _, _ = ak, an, aD
	Z = m.G0
	e = Z - 48
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(k) < 15 {
		goto d
	}
	D = j + 16
	p = D
	q = 8609243
	E = 15
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == G {
		goto j
	}
	I = F - G
k:
	if I != 0 {
		goto d
	}
	if k == 19 {
		goto l
	}
	if uint32(k) < 31 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+88))
	m.StepsLeft = b - 1
	ae = Fn4501(m, ad+36, j+32, k-30)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto c
	}
	g = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	P = 0
	m.StepsLeft = b - 1
	c = Fn4447(m, P, 8496377, e+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = f + 24
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ah != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Q = base.B2i32(ai != 0)
o:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+88))
	v = aj + 36
	if Q == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto q
	}
	w = R
r:
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x+(ap|w)<<2)))
	if S == -1 {
		goto e
	}
	y = S + x
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == c {
		A = y
		goto f
	}
	n = y
	o = T
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aq != w) != 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != ar {
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn10583(m, o+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		A = n
		goto f
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V == -1 {
		goto e
	}
	z = V + x
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W != c {
		n = z
		o = W
		goto s
	}
	A = z
f:
	B = A
t:
	if B != 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	m.StepsLeft = b - 1
	X = Fn4536(m, C+36, c, e+32)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if X != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 16
	m.StepsLeft = b - 1
	aD = Fn4445(m, i, 0, 8713786, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = 2
	goto b
c:
	g = 0
	goto b
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	if af&2 != 0 {
		goto m
	}
	goto c
j:
	r = 1
	H = E - r
	if H != 0 {
		p = p + r
		q = q + r
		E = H
		goto i
	}
	I = 0
	goto k
l:
	s = D
	t = 8496357
	J = 19
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K == L {
		goto x
	}
	O = K - L
y:
	if O != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+88))
	m.StepsLeft = b - 1
	ab = Fn9398(m, aa+208, f, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
	goto b
x:
	u = 1
	N = J - u
	if N != 0 {
		s = s + u
		t = t + u
		J = N
		goto w
	}
	O = 0
	goto y
a:
	m.StepsLeft = b
	return 0
n:
	Q = 1
	goto o
p:
	m.StepsLeft = b - 1
	ak = Fn4559(m, v, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = P
	goto b
q:
	m.StepsLeft = b - 1
	an = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = ao
	goto r
e:
	B = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	au = Fn9398(m, l, at, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = au
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	h = 0
	Y = 48
	base.MemoryFill(m, d, h, Y)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	base.MemoryFill(m, d+52, h, int32(36))
	*(*int64)(unsafe.Add(a, uint32(d)+97)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+105)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = h
	aH = 64
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(aH)
	m.StepsLeft = b - 1
	aI = Fn9398(m, l, d, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
	goto b
z:
	m.StepsLeft = b - 1
	aF = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto h
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if ay&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	az = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto h
}
func Fn9403(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, L, N, O, P, Q, R, S, s, T, U, t, u, j, k int32
	var V, W, v, f, w, x, y, z, l, g, n, h, o, A, X, Y int32
	var p, B, C, D, q, r, Z, aa, ab, E, d, ac, ad, ae, e, af int32
	var ag, F, ah, ai, aj, ak, G, al, am, an, H, ao, I, ap, aq, ar int32
	var J, as, i, at, au, av, aw, ax, ay, az, aA int32
	_ = ah
	K = m.G0
	c = K - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if L != 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[182]))
	O = *(*int32)(unsafe.Add(a, _consts[183]))
	if N|O&8 == 0 {
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	R = Fn709(m, Q, 8718408, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if T == 47 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn10604(m, s, 8682406)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[184]))
	if t != 0 {
		goto j
	}
	u = 12716208
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto m
	}
n:
	u = j + 32
	goto k
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	az = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
h:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if P&8 != 0 {
		goto b
	}
	goto i
a:
	m.StepsLeft = b
	return
d:
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(w) < 7 {
		goto b
	}
	x = f + 16
	y = 8682340
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if z != 0 {
		goto o
	}
	D = y
p:
	q = D
	r = 0
e:
	m.StepsLeft = b - 1
	Z = Fn10497(m, r)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	m.StepsLeft = b - 1
	ab = Fn10497(m, aa)
	a = m.M
	b = m.StepsLeft
	if Z-ab != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = b - 1
	d = Fn9564(m, x, w, E, 2, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	e = Fn9562(m, ad, ae, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if ag == 47 {
		goto q
	}
	F = 8619901
r:
	m.StepsLeft = b - 1
	ah = Fn4445(m, c+32, 4096, F, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aj&64 != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	G = ak - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&64 != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if I != 0 {
		goto s
	}
	J = 0
t:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	i = Fn3158(m, as, 8, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if i == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(i)+64)))
	ay = ax | 16
	*(*uint16)(unsafe.Add(a, uint32(i)+64)) = uint16(ay)
	goto c
j:
	v = t
v:
	f = v
	goto d
w:
	W = *(*int32)(unsafe.Add(a, uint32(k)+104))
	v = W
	goto v
l:
	f = 0
	goto d
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V != 1 {
		goto w
	}
	goto n
o:
	l = f + 17
	g = y
	n = 6
	h = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = 0
	if base.B2i32(o == A)|base.B2i32(n == A) != 0 {
		q = g
		r = h
		goto e
	}
	if h != o {
		goto y
	}
z:
	p = 1
	B = g + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 0 {
		l = l + p
		g = B
		n = n - p
		h = C
		goto x
	}
	D = B
	goto p
y:
	m.StepsLeft = b - 1
	X = Fn10497(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn10497(m, o)
	a = m.M
	b = m.StepsLeft
	if X != Y {
		q = g
		r = h
		goto e
	}
	goto z
q:
	F = 8619511
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	aq = Fn85(m, I, 8403716, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = aq
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn9584(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Y, f, y, Z, z, aa, A, e, c, B, d, C, g, ab, D int32
	var E, n, o, F, G, ac, ad, H, h, I, i, J, ae, K, af, p int32
	var L, ag, N, O, ah, q, r, s, t, u, ai, P, j, Q, aj, ak int32
	var al, am, v, k, w, R, S, T, an, ao, ap, aq, U, l, ar, as int32
	var V, W, at, X int32
	_ = al
	x = 0
	Y = m.G0
	f = Y - 16
	m.G0 = f
	y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != y {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto j
	}
	K = B
k:
	if K&255 == 6 {
		goto l
	}
	p = 1
	m.StepsLeft = b - 1
	L = Fn689(m, c, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if L != 0 {
		j = L
		goto b
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[187]))
	if O == N {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = ah + 16
	r = 5
	s = c
	t = p
	u = 0
d:
	m.StepsLeft = b - 1
	Fn672(m, r, t, q, u, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	S = e - 32
	T = e - 16
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if an != 0 {
		goto n
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = l
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	V = 262
q:
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	W = 0
	if R == W {
		goto r
	}
	X = W
s:
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e-24))) = X
	goto e
g:
	k = v
	w = v + 48
	R = 0
	goto f
b:
	m.StepsLeft = b - 1
	Q = Fn3280(m, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if Q != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	ak = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	al = Fn527(m, ak, 0, 8406153, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		v = P
		goto g
	}
	j = 0
	goto b
i:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		A = 0
		q = A
		r = y
		s = x
		t = x
		u = A
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	d = *(*int32)(unsafe.Add(a, _consts[187]))
	if d == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if g == d {
		v = C
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 != 0 {
		goto u
	}
	H = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(h == d)
	if h == d {
		i = I
		goto c
	}
	if h != 0 {
		H = h
		goto v
	}
	i = I
c:
	J = i
w:
	if J != 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	K = ae
	goto k
u:
	D = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if D == 0 {
		goto x
	}
	E = D + 1
	n = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = E - 1
	F = 0
	G = base.B2i32(o != F)
	if o == F {
		i = G
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	if ad != d {
		E = o
		n = n + 4
		goto y
	}
	i = G
	goto c
x:
	J = 0
	goto w
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	j = af
	goto b
m:
	q = N
	r = 9
	s = c
	t = p
	u = 34
	goto d
t:
	k = 0
	w = Q
	R = 1
	goto f
n:
	m.StepsLeft = b - 1
	Fn4647(m, S)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4647(m, ap+32)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	V = 6
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	X = 776
	goto s
}
func Fn9741(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, D, h, d, o, E, F, p, G, H, I int32
	var J, K, e, i, L, N, O, q, j, k, P, r, Q, R, S, s int32
	var T, U, t, V, W, l, X, Y, Z, u, f, n, aa, ab, g, v int32
	var w, x, ac, ad, ae, af int32
	_, _ = R, ae
	y = m.G0
	c = y - 32
	m.G0 = c
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	B = Fn709(m, A, 8718570, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if D == 1 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	H = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(d)+108))
	K = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = K
	i = J * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h-24))))
	if T == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if U&1 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h-32)))
	V = *(*int32)(unsafe.Add(a, uint32(t)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	l = m.T0[W].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = 0
	f = Z
	n = Y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aa&4 != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = ab
	v = f + 24
l:
	if g == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if base.B2i32(w == 0)|base.B2i32(w == 12) != 0 {
		goto d
	}
	x = c + 16
	m.StepsLeft = b - 1
	Fn9740(m, d, g, 0, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ae = Fn4551(m, ad, x)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	u = g
	f = v
	n = n - 1
	goto j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	if o != 0 {
		goto m
	}
n:
	p = 0
	m.StepsLeft = b - 1
	Fn4470(m, p, 8425164, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = *(*int32)(unsafe.Add(a, _consts[188]))
	if E == F {
		goto b
	}
	goto n
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+20)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&4 != 0 {
		goto o
	}
	if q&k == 0 {
		goto c
	}
p:
	r = c + 16
	m.StepsLeft = b - 1
	Fn9740(m, d, N, j, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn4552(m, O, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	s = 24
	e = e + s
	i = i - s
	goto h
o:
	if q&k == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if P == d {
		goto p
	}
	goto c
k:
	g = u
	v = f + 16
	goto l
}
func Fn9768(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Q, d, t, R, S, u, T, v, U, w, V, x, n, W, y int32
	var e, X, z, A, o, p, B, C, Y, Z, D, f, E, g, F, aa int32
	var c, ab, G, h, ac, H, ad, ae, I, af, ag, i, q, ah, j, J int32
	var ai, k, r, aj, K, ak, al, am, an, ao, ap, aq, l, ar, as, L int32
	var N, O, P, at int32
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if d == s {
		goto g
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != v {
		goto h
	}
	n = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W != 8 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if d != e {
		goto i
	}
	c = y
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab < 0 {
		goto k
	}
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ao&64 != 0 {
		goto m
	}
	l = c
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t != 0 {
		goto o
	}
p:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8425164, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	R = *(*int32)(unsafe.Add(a, uint32(t)+16))
	S = *(*int32)(unsafe.Add(a, _consts[188]))
	if R == S {
		goto b
	}
	goto p
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn672(m, N, P, L, 0, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	w = 1
	m.StepsLeft = b - 1
	Fn671(m, w, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	L = x
	N = v
	O = s
	P = x
	goto e
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = as + 16
	N = 3
	O = n
	P = 1
	goto e
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X&1 != 0 {
		goto q
	}
	D = e
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(f == d)
	if f == d {
		g = E
		goto c
	}
	if f != 0 {
		D = f
		goto r
	}
	g = E
c:
	F = g
s:
	if F == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	c = aa
	goto j
q:
	z = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if z == 0 {
		goto t
	}
	A = z + 1
	o = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = A - 1
	B = 0
	C = base.B2i32(p != B)
	if p == B {
		g = C
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+288))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if Z != d {
		A = p
		o = o + 4
		goto u
	}
	g = C
	goto c
t:
	F = 0
	goto s
k:
	G = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if ac&2 == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if H == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[47]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+H)))
	I = ae
v:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag & 1073741823
	i = 0
	q = G
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if q < ah {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4374(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an < 0 {
		goto b
	}
	goto l
f:
	I = h + 32
	goto v
x:
	j = c + i
	J = j + 44
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai&4 != 0 {
		goto y
	}
z:
	i = i + 16
	q = q + 1
	goto w
y:
	k = i + af
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k+4)))
	K = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(j+40))) = K
	*(*int32)(unsafe.Add(a, uint32(j+36))) = aj
	*(*int32)(unsafe.Add(a, uint32(j+32))) = r
	if K&65280 != 0 {
		goto A
	}
B:
	al = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	goto B
m:
	m.StepsLeft = b - 1
	ap = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto n
}
func Fn9774(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, af, ag, ah, e, C, ai, aj, D, ak, al, am, an, p, E int32
	var ao, f, ap, F, aq, c, ar, q, G, H, as, at, I, d, J, au int32
	var av, r, s, aw, K, t, L, j, k, ax, N, ay, az, O, u, P int32
	var v, Q, R, S, T, aA, aB, w, x, aC, U, y, V, l, n, aD int32
	var W, aE, aF, X, z, Y, A, Z, aG, o, aH, aI, aa, aJ, h, aK int32
	var aL, aM, ab, ac, i, aN, aO, B, aP, aQ, aR, aS, ad, aT, aU int32
	_, _, _ = au, aA, aP
	ae = m.G0
	g = ae - 16
	m.G0 = g
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ah-16)))
	if e == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+296))
	if al == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	am = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	p = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = p << 2
	ao = *(*int32)(unsafe.Add(a, uint32(e)+296))
	f = *(*int32)(unsafe.Add(a, uint32(E+ao)))
	if f == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap != 0 {
		goto n
	}
o:
	p = p + 1
	goto m
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	if C != 0 {
		goto p
	}
q:
	D = 0
	m.StepsLeft = b - 1
	Fn4470(m, D, 8425164, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[188]))
	if ai == aj {
		goto b
	}
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F != 0 {
		h = F
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	c = Fn4729(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 4
	G = -1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if uint32(as) <= uint32(H) {
		o = 0
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+292))
	I = *(*int32)(unsafe.Add(a, _consts[189]))
	d = *(*int32)(unsafe.Add(a, uint32(at+q)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto t
	}
	r = J
u:
	s = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(s+(aw|r)<<2)))
	if K == -1 {
		goto d
	}
	t = K + s
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L == d {
		v = t
		goto e
	}
	j = t
	k = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ax != r) != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != ay {
		goto f
	}
	m.StepsLeft = b - 1
	az = Fn10583(m, k+16, d+16, N)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		v = j
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto d
	}
	u = O + s
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if P != d {
		j = u
		k = P
		goto v
	}
	v = u
e:
	Q = v
w:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R + 44
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto x
	}
	w = T
y:
	x = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(aC|w)<<2)))
	if U == -1 {
		goto g
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == c {
		A = y
		goto h
	}
	l = y
	n = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aD != w) != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aE {
		goto i
	}
	m.StepsLeft = b - 1
	aF = Fn10583(m, n+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		A = l
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == -1 {
		goto g
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != c {
		l = z
		n = Y
		goto z
	}
	A = z
h:
	Z = A
A:
	if Z == 0 {
		q = q + 8
		G = H
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o = aG
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aH&64 != 0 {
		h = o
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aI - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = o
c:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = aL + aM
	ac = ab + 2
	m.StepsLeft = b - 1
	i = Fn4978(m, ac&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = h + B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aO + B
	m.StepsLeft = b - 1
	aP = Fn880(m, i+B, ab+3, 8454868, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+296))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E)))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.StepsLeft = b - 1
	Fn725(m, l1, ad+16, aT, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto o
t:
	m.StepsLeft = b - 1
	au = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = av
	goto u
d:
	Q = 0
	goto w
x:
	m.StepsLeft = b - 1
	aA = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aB
	goto y
g:
	Z = 0
	goto A
}
func Fn9811(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, g, E, Y, Z, F, aa, ab, G, ac, H, h, p, d, ad int32
	var q, i, ae, I, J, r, s, K, L, af, ag, N, j, O, k, P int32
	var ah, ai, f, t, l, u, c, aj, ak, al, am, Q, R, an, S, ao int32
	var v, n, ap, aq, ar, e, T, as, at, w, U, au, av, aw, ax, ay int32
	var V, az, W, aA, aB, x, X, aC, y, z, A, B, C, aD int32
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if g == o {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 2 {
		goto i
	}
	h = l0 + 48
	p = D - 12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto j
	}
	x = d
k:
	X = 1
	if x == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aC + 16
	z = 0
	A = X
	B = h
	C = 3
e:
	m.StepsLeft = b - 1
	Fn672(m, C, A, y, z, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[58]))
	if E != 0 {
		goto n
	}
o:
	F = 0
	m.StepsLeft = b - 1
	Fn4470(m, F, 8425164, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	Y = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[188]))
	if Y == Z {
		goto m
	}
	goto o
a:
	m.StepsLeft = b
	return
i:
	G = 2
	m.StepsLeft = b - 1
	Fn671(m, G, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	y = H
	z = H
	A = o
	B = o
	C = 1
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i == d {
		f = d
		t = q
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto q
	}
	N = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(j == d)
	if j == d {
		k = O
		goto c
	}
	if j != 0 {
		N = j
		goto r
	}
	k = O
c:
	P = k
s:
	if P == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	f = ah
	t = ai
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj&-1073741824 == 1073741824 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == R {
		v = l
		goto g
	}
	if l != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	S = Fn4503(m, R+88, u)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	v = ao
g:
	n = v
z:
	m.StepsLeft = b - 1
	ap = Fn9810(m, n, u, f, c, 8490305)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	e = c + ar
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T & -5
	m.StepsLeft = b - 1
	Fn9808(m, n, u, g+8, f, c, l0 - -64)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[58]))
	w = 0
	U = T & 4
	if base.B2i32(at == w)|base.B2i32(U == w) == w {
		goto A
	}
	if U == 0 {
		goto b
	}
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ax&4 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= ay {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(V)+44))
	W = az - 1
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = W
	if base.B2i32(W == 0) == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4380(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	x = aB
	goto k
p:
	f = 0
	t = q
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if I == 0 {
		goto B
	}
	J = I + 1
	r = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = J - 1
	K = 0
	L = base.B2i32(s != K)
	if s == K {
		k = L
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+r)))
	if ag != d {
		J = s
		r = r + 4
		goto C
	}
	k = L
	goto c
B:
	P = 0
	goto s
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ak&64 != 0 {
		goto D
	}
	Q = c
E:
	c = Q
	goto u
D:
	m.StepsLeft = b - 1
	al = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	Q = am
	goto E
w:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if an&4 != 0 {
		v = l
		goto g
	}
	goto x
y:
	n = 0
	goto z
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= av {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw | 4
	goto d
l:
	y = 0
	z = 18
	A = X
	B = h
	C = 9
	goto e
}
func Fn9814(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, T, r, s, t, u, v, w, x, U, d, k, c, y int32
	var V, W, z, X, g, Y, Z, aa, A, ab, ac, B, ad, C, e, D int32
	var E, f, ae, F, G, l, n, H, I, af, ag, J, h, K, i, L int32
	var N, ah, o, O, ai, P, aj, ak, Q, al, am, an, R, ao, ap, aq int32
	var ar, as, S, at, au, av int32
	_, _ = al, au
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(p) {
		goto g
	}
	if p == 0 {
		d = j
		goto b
	}
	s = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 8 {
		goto h
	}
	if t == 1 {
		d = j
		goto b
	}
	u = 9
	v = s
	w = 19
	x = 1
i:
	m.StepsLeft = b - 1
	Fn672(m, u, x, 0, w, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&16 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn795(m, Z, aa, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		r = 0
		u = q
		v = r
		w = j
		x = r
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	d = s
	goto b
l:
	at = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	au = Fn506(m, at, 8496625, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
j:
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	if y != 0 {
		goto m
	}
n:
	z = 0
	m.StepsLeft = b - 1
	Fn4470(m, z, 8425164, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(y)+16))
	W = *(*int32)(unsafe.Add(a, _consts[188]))
	if V == W {
		goto f
	}
	goto n
e:
	if d == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = k - 12
	if g != 0 {
		goto p
	}
	E = D
q:
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if e != f {
		goto r
	}
	o = C
	O = e
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != ai {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P < 16 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P+o)+8)))
	if aj != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 1073741823 < uint32(ak) {
		goto c
	}
	Q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	m.StepsLeft = b
	return
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ac != 0 {
		goto v
	}
	B = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	m.StepsLeft = b
	return
v:
	B = 3
	goto w
o:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8450807, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	al = 12716212
	am = *(*int32)(unsafe.Add(a, _consts[82]))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[82])) = an
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, ao, 2, c+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = am
	if ar != 0 {
		goto x
	}
	S = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto f
p:
	E = g + 20
	goto q
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ae&1 != 0 {
		goto z
	}
	J = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(h == f)
	if h == f {
		i = K
		goto d
	}
	if h != 0 {
		J = h
		goto A
	}
	i = K
d:
	L = i
B:
	if L == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)+16))
	o = N
	O = ah
	goto s
z:
	F = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if F == 0 {
		goto C
	}
	G = F + 1
	l = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = G - 1
	H = 0
	I = base.B2i32(n != H)
	if n == H {
		i = I
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+l)))
	if ag != f {
		G = n
		l = l + 4
		goto D
	}
	i = I
	goto d
C:
	L = 0
	goto B
t:
	Q = 3
	goto u
x:
	S = 3
	goto y
}
func Fn9967(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, i, y, c, d, z, l, A, n, B, j int32
	var C, e, f, D, o, E, p, F, G, H, I, J, K, L, k, N int32
	var g, h, O, q, P, r, Q int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto b
	}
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
	w = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8551344, 8, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[191]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if y&64 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto d
	}
e:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(A)
	n = d
f:
	m.StepsLeft = b - 1
	Fn725(m, l1, 8519440, 4, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[192]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if C&64 != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto h
	}
i:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(E)
	p = f
j:
	m.StepsLeft = b - 1
	Fn725(m, l1, 8496520, 6, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	m.StepsLeft = b - 1
	Fn723(m, l1, 8544157, 6, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	m.StepsLeft = b - 1
	Fn723(m, l1, 8590513, 11, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	m.StepsLeft = b - 1
	Fn723(m, l1, 8394360, 8, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[196]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if N&64 != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	q = h + 16
	if g != 0 {
		goto l
	}
m:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(P)
	r = h
n:
	m.StepsLeft = b - 1
	Fn725(m, l1, 8539467, 8, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	n = i
	goto f
d:
	base.MemoryCopy(m, l, i+16, c)
	goto e
g:
	p = j
	goto j
h:
	base.MemoryCopy(m, o, j+16, e)
	goto i
k:
	r = k
	goto n
l:
	base.MemoryCopy(m, q, k+16, g)
	goto m
}
func Fn10069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, i, H, I, J, K, L, N, O, k, l, n, P, Q, R int32
	var S, T, U, V, W, d, X, Y, Z, j, aa, e, ab, ac, ad, o int32
	var ae, af, p, f, ag, q, r, ah int32
	_, _, _, _, _, _ = F, H, J, L, O, Y
	g = 0
	s = m.G0
	c = s - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(g)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 34
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 35
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 40
	m.StepsLeft = b - 1
	v = Fn709(m, u, 8608555, c)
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y < 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C < 0 {
		goto e
	}
	F = 12717888
	G = *(*int32)(unsafe.Add(a, _consts[197]))
	i = 0
	*(*int32)(unsafe.Add(a, _consts[197])) = i
	H = 12717876
	I = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[198])) = i
	J = 12717892
	K = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = i
	L = 12717896
	N = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, _consts[200])) = 0
	O = 12717884
	k = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[201])) = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = l + 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if P == 1 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	V = Fn6128(m, n, T, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
g:
	*(*int32)(unsafe.Add(a, _consts[197])) = G
	*(*int32)(unsafe.Add(a, _consts[198])) = I
	*(*int32)(unsafe.Add(a, _consts[199])) = K
	*(*int32)(unsafe.Add(a, _consts[200])) = N
	*(*int32)(unsafe.Add(a, _consts[201])) = k
	if k == 0 {
		goto h
	}
i:
	if d == 0 {
		goto j
	}
	j = h - 72
	m.StepsLeft = b - 1
	Fn10070(m, j)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != 0 {
		goto k
	}
	o = 0
l:
	*(*int32)(unsafe.Add(a, uint32(h-52))) = o
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	*(*int32)(unsafe.Add(a, uint32(h-48))) = ae
	m.StepsLeft = b - 1
	Fn6185(m, j, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto c
	}
	f = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag == 1 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q != 0 {
		f = q
		goto m
	}
c:
	r = 0
o:
	m.StepsLeft = b - 1
	Fn6183(m, j, r, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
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
	z = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	Fn682(m, z, 1, 8523107, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	D = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	Fn682(m, D, 4, 8523107, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	R = Fn6127(m, n, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[203])) = 1
	goto i
j:
	X = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	Y = Fn506(m, X, 8635355, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 == 0 {
		goto p
	}
q:
	o = e
	goto l
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
	goto q
n:
	r = f
	goto o
}
func Fn10189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, u, v, w, x, f, l, n, o, p, y, q, g, z, A int32
	var B, C, h, D, E, e, F, G, H, I, J, r, K, L, N, O int32
	var i, P, Q, R, S, j, T, k, U, V, W, X, s, Y, t, Z int32
	var aa, ab, ac, ad, ae int32
	d = m.G0
	c = d + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d + -12
	m.StepsLeft = b - 1
	w = Fn709(m, u, 8389128, d+-32)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(1)<<(uint(l)%32)&92 != 0 {
		goto e
	}
	n = 0
f:
	if n == 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch F - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8418924, 0)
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
e:
	n = base.B2i32(uint32(l) <= 6)
	goto f
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 10 {
		goto n
	}
	q = f
	g = o
o:
	if g == 0 {
		goto p
	}
	if g == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	C = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	h = C
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8498697, d+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
n:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	g = y
	goto o
p:
	h = 8510066
	goto d
q:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = B + 16
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	ad = Fn4685(m, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(ad)
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if U != 6 {
		goto r
	}
	s = k
s:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	t = Fn10665(m, Y+16, 11728736)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(e-276))) = aa
	goto c
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	R = Fn4660(m, i, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
v:
	if 0 <= j {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8617003, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e-10))))
	if J == 1 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	N = Fn4685(m, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-9))) = uint8(N)
	goto c
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	H = Fn4685(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-11))) = uint8(H)
	goto c
x:
	r = 0
	m.StepsLeft = b - 1
	Fn4470(m, r, 8524705, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
u:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Q
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(e-28))) = j
	goto c
r:
	m.StepsLeft = b - 1
	V = Fn4667(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+52))
	s = X
	goto s
t:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8528636, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e, H, I, J, K, d, o, f, h, L, N, j, r, s, k int32
	var O, t, u, v, P, w, Q, l, R, n, p, x, y, q, z, A int32
	var B, S, C, T, U, c, i, g, V, W, D, X, E, F, Y, Z int32
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.StepsLeft = b - 1
	I = Fn709(m, H, 8513353, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == -1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = 0
	if d == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if h == 0 {
		c = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if L != 0 {
		c = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N != 1 {
		c = f
		goto a
	}
	j = f
	r = h + 48
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	O = base.B2i32(o <= j)
	if o <= j {
		goto e
	}
	if k != 0 {
		j = s
		r = k
		goto d
	}
e:
	if k != 0 {
		goto f
	}
	n = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if p == n {
		c = n
		goto a
	}
	if O == 0 {
		goto g
	}
	A = p
h:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B == 0 {
		c = n
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	C = Fn5407(m, S, B, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if C != 0 {
		c = C
		goto a
	}
	m.StepsLeft = b - 1
	Fn5757(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
i:
	c = 0
a:
	if c == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4992(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = g + 16
	if i != 0 {
		goto k
	}
l:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(i+D))) = uint8(X)
	E = g
	F = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	Y = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if u == t {
		c = t
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5022(m, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if v != 0 {
		c = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w != 0 {
		goto n
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5484(m, l, l, l, 1, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto i
n:
	m.StepsLeft = b - 1
	Fn6013(m, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto o
g:
	x = p
	y = o - s + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if q == 0 {
		c = n
		goto a
	}
	z = y - 1
	if z != 0 {
		x = q
		y = z
		goto p
	}
	A = q
	goto h
j:
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	E = W
	F = 6
	goto m
k:
	base.MemoryCopy(m, D, c, i)
	goto l
}
func Fn10246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, h, p, c, q, f, r, s, l, t, d, u, v, w, x, n int32
	var y, e, z, A, B, C, D, E, o, F, G, H, I, J, K, L int32
	var N, g, O, P, Q, R, i int32
	var j int64
	_, _, _, _ = r, u, z, O
	k = m.G0
	h = k + -64
	m.G0 = h
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	l = Fn5314(m, 5944, 5945)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn5314(m, 5946, 5947)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	o = Fn5022(m, 8724185)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	if o == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn5401(m, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	i = c
b:
	m.G0 = h - -64
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8760074
	f = 0
	m.StepsLeft = b - 1
	r = Fn5494(m, f, f, f, f, f, 25, 2, 3, f, f, f, f, f, 8461360, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8760074
	d = 0
	m.StepsLeft = b - 1
	u = Fn5494(m, d, d, d, d, d, 25, 2, 3, d, d, d, d, d, 8461360, k+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8760074
	e = 0
	m.StepsLeft = b - 1
	z = Fn5494(m, e, e, e, e, e, 25, 2, 3, e, e, e, e, e, 8461360, k+-32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5318(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = e
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5318(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5318(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 8760074
	g = 0
	m.StepsLeft = b - 1
	O = Fn5494(m, g, g, g, g, g, 25, 2, 3, g, g, g, g, g, 8461360, k+-16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	goto b
}
func Fn10275(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, E, h, d, F, q, o, p, G, H, r, I, s, t, u, v int32
	var J, e, K, L, w, N, O, k, P, l, Q, x, R, y, z, S int32
	var T, A, U, n, V, j, W, X, f, Y, Z, B, aa, ab, g, ac int32
	var ad, ae, af, ag, ah, ai, aj, C, ak, al, am, D, an, ao, c int32
	_, _, _, _ = K, Y, ac, ah
	i = 0
	E = m.G0
	h = E - 48
	m.G0 = h
	d = -1
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F == 0 {
		c = d
		goto a
	}
	q = 8509289
	if l1 != q {
		goto e
	}
f:
	u = 0
g:
	v = u
h:
	if v == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	k = O
k:
	if k == 0 {
		n = i
		goto c
	}
	if k == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = P
m:
	if l == 0 {
		n = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch Q {
	case 0, 3, 7:
		n = i
		goto c
	case 1:
		y = i
		goto d
	case 2:
		goto n
	case 4, 5:
		goto o
	default:
		c = d
	}
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return c
e:
	if l1 == 0 {
		goto p
	}
	o = l1
	p = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[205]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[205]))))
	s = H - I
	if s != 0 {
		u = s
		goto g
	}
	t = 1
	if r != 0 {
		o = o + t
		p = p + t
		goto q
	}
	goto f
p:
	v = -1
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h))) = 8761025
	e = 0
	m.StepsLeft = b - 1
	K = Fn5494(m, e, e, e, J, e, 25, 1, 3, e, e, e, e, e, 8461360, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		c = d
		goto a
	}
b:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn10251(m, l0, 1, 8761374)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = d
	goto a
c:
	V = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	j = m.T0[V].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if j == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	B = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ah = Fn5323(m, ag, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	C = Fn5291(m, aj, 8648525)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if C < 0 {
		c = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	D = Fn5291(m, al, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if D < 0 {
		c = d
		goto a
	}
	c = C + n + D
	goto a
j:
	k = 0
	goto k
l:
	l = 0
	goto m
d:
	m.StepsLeft = b - 1
	z = Fn10259(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if z < 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	A = Fn5291(m, T, 8664280)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if A < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3
	n = y + z + A
	goto c
n:
	m.StepsLeft = b - 1
	x = Fn10270(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if x < 0 {
		c = d
		goto a
	}
	y = x
	goto d
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8760246
	f = 0
	m.StepsLeft = b - 1
	Y = Fn5494(m, f, f, f, X, f, 25, 2, 3, f, f, f, f, f, 8461360, h+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
	goto a
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8760246
	g = 0
	m.StepsLeft = b - 1
	ac = Fn5494(m, g, g, g, ab, g, 25, 2, 3, g, g, g, g, g, 8461360, h+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn10294(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, y, j, z, A, B, C, f, k, D, E, l, F int32
	var G, H, n, I, J, K, L, e, o, i, N, p, O, q, P, r int32
	var Q, R, g, S, h, T, s, U, t, V, d, u int32
	v = m.G0
	b = v - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 72
	if x == 8 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = c - 1
	z = Fn710(m, w, j, 8461369, b+16)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == -1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(C-8)))
	if f == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l = 0
	m.StepsLeft = c - 1
	F = Fn10729(m, E, l, l)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = -1
	o = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if base.B2i32(f == o)|base.B2i32(i == o) != 0 {
		d = e
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	p = Fn10274(m, f, J, i, K)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if p < 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	q = Fn10266(m, f, L)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if q < 0 {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = R
i:
	if g == 0 {
		d = e
		goto a
	}
	if g == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = S
k:
	if h == 0 {
		d = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if T != 2 {
		d = e
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	t = Fn5260(m, U, s, f+28)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if t < 0 {
		d = e
		goto a
	}
	d = p + q + t
a:
	if d == -1 {
		goto l
	}
	u = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
d:
	j = l0 + 16
	goto e
b:
	m.StepsLeft = c
	return
f:
	k = 0
	m.StepsLeft = c - 1
	Fn4470(m, k, 8424944, k)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8553626
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if G == 8 {
		goto n
	}
	n = 3
o:
	m.StepsLeft = c - 1
	Fn679(m, n, 8500683, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
n:
	n = 2
	goto o
h:
	g = 0
	goto i
j:
	h = 0
	goto k
l:
	u = 2
	goto m
}
func Fn10474(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, v, d, w, W, e, j, x, X, f, k, y, Y, g, z int32
	var b, A, B, l, C, n, D, E, h, Z, o, F, G, H, I, J int32
	var i, aa, K, L, ab, N, p int32
	var O, P, Q, q, R, r, S, T, s, U, V int64
	t = 0
	u = -1
	if uint64(l0-67908586878892801) < 18310926899920143615 {
		p = u
	} else {
		O = l0 - 951868800
		P = 86400
		Q = base.I64_div_s(O, P)
		q = O - Q*P
		R = 63
		r = q>>(uint(R)%64) + Q
		S = 146097
		T = base.I64_div_s(r, S)
		s = r - T*S
		v = base.I32_wrap_i64(s)
		if s < 0 {
			d = v + 146097
		} else {
			d = v
		}
		w = 36524
		W = base.I32_div_u_s(d, w)
		if uint32(d-146096) < uint32(w) {
			e = 3
		} else {
			e = W
		}
		j = e*-36524 + d
		x = 1461
		X = base.I32_div_s(j, x)
		if uint32(j-36525) < uint32(x) {
			f = 24
		} else {
			f = X
		}
		k = f*-1461 + j
		y = 365
		Y = base.I32_div_s(k, y)
		if uint32(k-1460) < uint32(y) {
			g = 3
		} else {
			g = Y
		}
		z = 31
		b = g*-365 + k
		if z <= b {
			A = b
			B = z
			l = t
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				C = l + 1
				n = A - B
				D = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))))
				if D <= n {
					A = n
					B = D
					l = C
					continue
				}
				break
				break
			}
			E = n
			h = C
		} else {
			E = b
			h = t
		}
		Z = base.B2i32(9 < uint32(h))
		U = (s>>(uint(R)%64)+T)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(Z)
		if uint64(U-2147483548) < 18446744069414584320 {
			p = u
		} else {
			o = 0
			F = 306
			if b < F {
				G = b + base.B2i32(g == o)&(base.B2i32(e == o)|base.B2i32(f != o)) + 59
			} else {
				G = b - F
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = G
			V = base.I64_rem_s(r+3, int64(7))
			H = base.I32_wrap_i64(V)
			if V < 0 {
				I = H + 7
			} else {
				I = H
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E + 1
			J = base.I32_wrap_i64(q)
			if q < 0 {
				i = J + 86400
			} else {
				i = J
			}
			aa = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(U) + 100
			K = 60
			L = base.I32_div_u_s(i, K)
			ab = base.I32_rem_u_s(L, K)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
			if 9 < uint32(h) {
				N = -10
			} else {
				N = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - L*60
			p = 0
		}
	}
	m.StepsLeft = c
	return p
}
func Fn10506(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1141899264 <= uint32(d) {
		goto c
	}
	if uint32(d) <= 1071382527 {
		goto d
	}
	c = base.F64_abs(l0)
	if uint32(d) <= 1072889855 {
		goto e
	}
	if uint32(d) <= 1073971199 {
		goto f
	}
	a = base.F64_div(float64(-1), c)
	e = 3
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(d) <= 1071382527 {
		goto g
	}
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[208])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[209])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto h
	}
	n = l
i:
	g = n
b:
	return g
c:
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
d:
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
e:
	if !(uint32(d) <= 1072037887) {
		a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
h:
	n = base.F64_neg(l)
	goto i
}
func Fn10518(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	var c, h, b, v, w, x, y, i, z, A, B, j, k, l, C, D int64
	var n, o, d, p, E, q, F int64
	var G, r, H, I, J, K, s, e, L, M, N, t, f, O, P, u int32
	var Q, R, g int32
	var S, T float64
	c = base.I64_reinterpret_f64(l1)
	h = c << 1
	if base.B2i32(h == 0)|base.F64_ne(l1, l1) == 0 {
		goto c
	}
d:
	S = base.F64_mul(l0, l1)
	m.StepsLeft = a
	return base.F64_div(S, S)
e:
	v = b << 1
	if uint64(v) <= uint64(h) {
		goto f
	}
	H = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if r == 0 {
		goto g
	}
	e = r
	i = b&4503599627370495 | 4503599627370496
h:
	if H == 0 {
		goto i
	}
	f = H
	j = c&4503599627370495 | 4503599627370496
j:
	if f < e {
		goto k
	}
	n = i
	u = e
l:
	o = n - j
	if o < 0 {
		d = n
		goto a
	}
	if o != 0 {
		d = o
		goto a
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
c:
	b = base.I64_reinterpret_f64(l0)
	G = 2047
	r = base.I32_wrap_i64(int64(uint64(b)>>52)) & G
	if r != G {
		goto e
	}
	goto d
f:
	if v == h {
		goto m
	}
	T = l0
n:
	m.StepsLeft = a
	return T
m:
	T = base.F64_mul(l0, float64(0))
	goto n
g:
	I = 0
	w = b << 12
	if 0 <= w {
		goto o
	}
	s = I
p:
	e = s
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	goto h
o:
	x = w
	J = I
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = J - 1
	y = x << 1
	if 0 <= y {
		x = y
		J = K
		goto q
	}
	s = K
	goto p
i:
	L = 0
	z = c << 12
	if 0 <= z {
		goto r
	}
	t = L
s:
	f = t
	j = c << (uint(base.I64_extend_i32_u(1-t)) % 64)
	goto j
r:
	A = z
	M = L
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = M - 1
	B = A << 1
	if 0 <= B {
		A = B
		M = N
		goto t
	}
	t = N
	goto s
k:
	k = i
	O = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k - j
	if l < 0 {
		C = k
		goto b
	}
	if l != 0 {
		C = l
		goto b
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
v:
	n = D
	u = f
	goto l
b:
	D = C << 1
	P = O - 1
	if f < P {
		k = D
		O = P
		goto u
	}
	goto v
a:
	if uint64(d) <= 4503599627370495 {
		goto w
	}
	q = d
	g = u
x:
	if 0 < g {
		goto y
	}
	F = int64(uint64(q) >> (uint(base.I64_extend_i32_u(1-g)) % 64))
z:
	m.StepsLeft = a
	return base.F64_reinterpret_i64(b&int64(-9223372036854775807-1) | F)
w:
	p = d
	Q = u
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = Q - 1
	E = p << 1
	if uint64(p) < 2251799813685248 {
		p = E
		Q = R
		goto A
	}
	q = E
	g = R
	goto x
y:
	F = q - 4503599627370496 | base.I64_extend_i32_u(g)<<52
	goto z
}
func Fn10523(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if a <= 4503599627370495 {
		goto c
	}
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k != 1072693248 {
		goto d
	}
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(int32(uint32(o)>>20) + e)
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(d&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	if 0 <= a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	return base.F64_div(float64(-1), base.F64_mul(l0, l0))
d:
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
}
func Fn10524(m *base.Module, l0 float64) float64 {
	var h, i, d, j, k, l, a, n, o, f, p, g, b, q float64
	var c, r int64
	var e int32
	h = float64(0)
	c = base.I64_reinterpret_f64(l0)
	if c <= 4601133429810003967 {
		goto d
	}
	if uint64(c) <= 9218868437227405311 {
		goto a
	}
	return l0
b:
	return q
c:
	f = base.F64_div(a, base.F64_add(a, float64(2)))
	p = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	g = base.F64_mul(f, f)
	b = base.F64_mul(g, g)
	q = base.F64_add(base.F64_mul(n, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(f, base.F64_add(p, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), o), p)))
	goto b
a:
	i = float64(1)
	d = base.F64_add(l0, i)
	r = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(r)>>32)) + 614242
	if 1074790399 < uint32(e) {
		goto e
	}
	j = base.F64_sub(l0, base.F64_add(d, float64(-1)))
f:
	if uint32(e) <= 1129316351 {
		goto g
	}
	k = float64(0)
h:
	l = base.F64_convert_i32_s(int32(uint32(e)>>20) - 1023)
	a = base.F64_add(base.F64_reinterpret_i64(r&4294967295|base.I64_extend_i32_u(e&1048575+1072079006)<<32), float64(-1))
	n = l
	o = base.F64_add(base.F64_mul(l, float64(1.9082149292705877e-10)), k)
	goto c
d:
	if 13830554455654793216 <= uint64(c) {
		goto i
	}
	if uint32(base.I32_wrap_i64(int64(uint64(c)>>31))) < 2034237440 {
		goto j
	}
	if 13822319959671308288 <= uint64(c) {
		goto a
	}
	a = l0
	n = h
	o = h
	goto c
i:
	if base.F64_eq(l0, float64(-1)) != 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
j:
	return l0
e:
	j = base.F64_add(base.F64_sub(l0, d), i)
	goto f
g:
	k = base.F64_div(j, d)
	goto h
}
func Fn10599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var O, P, Q, v, w, i, j, x, R, y, z, k, l, A, S, n int32
	var B, o, p, C, T, D, U, b, e, c, h, ae, E, q, r, F int32
	var V, G, W, X, H, s, I, t, Y, Z, aa, J, K, u, ab, L int32
	var ac, ad, N, f, g int32
	if (l0^l1)&3 != 0 {
		goto e
	}
	O = 0
	P = base.B2i32(l2 != O)
	if l1&3 == O {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	if Q == 0 {
		goto h
	}
	v = 1
	w = l0 + v
	i = l2 - v
	j = 0
	x = l1 + v
	if base.B2i32(x&3 == j)|base.B2i32(i == j) == j {
		goto i
	}
	b = i
	e = x
	c = w
	h = base.B2i32(i != j)
b:
	if h == 0 {
		N = c
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae == 0 {
		goto j
	}
	if uint32(b) < 4 {
		s = b
		I = e
		t = c
		goto d
	}
	E = b
	q = e
	r = c
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	V = -2139062144
	if (16843008-F|F)&V != V {
		Y = E
		Z = q
		aa = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	G = 4
	W = r + G
	X = q + G
	H = E - G
	if 3 < uint32(H) {
		E = H
		q = X
		r = W
		goto k
	}
	s = H
	I = X
	t = W
d:
	if s == 0 {
		N = t
		goto c
	}
	Y = s
	Z = I
	aa = t
l:
	J = Y
	K = Z
	u = aa
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ab)
	if ab == 0 {
		goto n
	}
	L = 1
	ac = u + L
	ad = J - L
	if ad != 0 {
		J = ad
		K = K + L
		u = ac
		goto m
	}
	N = ac
c:
	f = 0
	g = N
a:
	if f != 0 {
		goto o
	}
p:
	m.StepsLeft = d
	return l0
e:
	s = l2
	I = l1
	t = l0
	goto d
f:
	b = l2
	e = l1
	c = l0
	h = P
	goto b
g:
	b = l2
	e = l1
	c = l0
	h = P
	goto b
h:
	f = l2
	g = l0
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(R)
	if R == 0 {
		f = i
		g = w
		goto a
	}
	y = 2
	z = l0 + y
	k = l2 - y
	l = 0
	A = l1 + y
	if base.B2i32(A&3 == l)|base.B2i32(k == l) != l {
		b = k
		e = A
		c = z
		h = base.B2i32(k != l)
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(S)
	if S == 0 {
		f = k
		g = z
		goto a
	}
	n = 3
	B = l0 + n
	o = l2 - n
	p = 0
	C = l1 + n
	if base.B2i32(C&n == p)|base.B2i32(o == p) != p {
		b = o
		e = C
		c = B
		h = base.B2i32(o != p)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(T)
	if T == 0 {
		f = o
		g = B
		goto a
	}
	D = 4
	U = l2 - D
	b = U
	e = l1 + D
	c = l0 + D
	h = base.B2i32(U != 0)
	goto b
j:
	f = b
	g = c
	goto a
n:
	f = J
	g = u
	goto a
o:
	base.MemoryFill(m, g, int32(0), f)
	goto p
}
func Fn10716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, g, A, B, h, C, D, o, d, E, F, G, c, H, I int32
	var J, p, K, L, q, r, s, N, i, t, O, f, P, u, Q, R int32
	var e, v, S, T, j, k, U, w, V, W, l, X, x, Y, y, Z int32
	var aa, ab int32
	var ac, ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if h != 0 {
		o = h
		d = h
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, l2, 0, l0+E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+L != c {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if w&65280 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	o = B
	d = 0
	goto d
b:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		f = c
		goto f
	}
	if q&255 == 10 {
		goto j
	}
	i = c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	f = i
f:
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(u))) = ac
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if N == 0 {
		f = s
		goto f
	}
	i = s
	goto k
i:
	ad = *(*int64)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, o, w, x, y, e, z, A, B, C, D, f, p, i, E int32
	var q, r, F, G, H, j, I, J, K, s, L, N, O, P, g, Q int32
	var R, S, T, U, k, V, W, X, t, Y, Z, l, aa, ab, u, ac int32
	var ad, ae, af, ag, n, ah, ai, v, d int32
	_ = E
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto g
	}
	v = c
h:
	d = v
b:
	m.StepsLeft = b
	return d
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = l2
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if H == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	ad = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		d = l2
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, af, c, 45)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = c
c:
	c = n + 1
	goto e
i:
	if h != 13 {
		goto k
	}
	e = c + 1
	if uint32(l2) <= uint32(e) {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn6744(m, l0, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = l2
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = 10
	*(*uint8)(unsafe.Add(a, uint32(D-1))) = uint8(f)
	p = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = base.B2i32(i == f)
	if i == f {
		goto m
	}
	q = e
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	if i == f {
		goto o
	}
	r = c
p:
	n = r
	goto c
k:
	if h != 60 {
		n = c
		goto c
	}
	o = c + 1
	m.StepsLeft = b - 1
	w = Fn6744(m, l0, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = l2
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l4
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	z = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3425
	m.StepsLeft = b
	return e
m:
	q = p
	goto n
o:
	r = e
	goto p
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		goto q
	}
	s = j
r:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = P
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if Q == R {
		u = g
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if S&16 == 0 {
		goto s
	}
	k = g
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if V&1 != 0 {
		goto u
	}
	t = k
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	if l != 0 {
		u = l
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ab != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = K
	goto r
d:
	base.MemoryFill(m, u, int32(0), int32(48))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ac
	m.StepsLeft = b
	return l2
s:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = U
	goto t
u:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = X
	goto v
g:
	v = l2
	goto h
}
