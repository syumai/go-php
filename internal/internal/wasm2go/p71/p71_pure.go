package p71

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p65"
	"unsafe"
)

func Fn199(m *base.Module, l0 int32, l1 int32) {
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
	Fn4635(m, f)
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
	Fn4936(m, c)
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
	Fn3283(m, C)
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
	Fn4635(m, o)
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
	Fn4651(m, d)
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
	Fn3292(m, N)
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
	Fn4374(m, f)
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
	Fn4635(m, y)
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
	Fn4651(m, e)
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
	Fn200(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn4463(m, G)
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
	c = Fn4934(m, 44)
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
	A = Fn4541(m, q, j, e)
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
	Fn17682(m, f)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn317(m, l1, l2)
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
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = Fn17657(m, i+16, l0+16, v)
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
	Fn4936(m, e)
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
	Fn17682(m, l1)
	a = m.M
	b = m.StepsLeft
	d = K
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
h:
	m.StepsLeft = b - 1
	N = Fn4490(m, l0)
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
	A = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = A
	B = 0
	m.StepsLeft = b - 1
	Fn4509(m, A, 8, B, B)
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
	aa = Fn4541(m, Z, Y, g)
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
	Fn4936(m, l1)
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
	Fn17682(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	d = 0
	goto a
}
func Fn442(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn697(m, k, d+12, y)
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
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if A|base.B2i32(g == z) != 0 {
		j = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	av = Fn4671(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, _consts[6])) = ax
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
	Fn673(m, Q, s, 0, s, R)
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
	Fn672(m, v, u)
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
	U = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ae = Fn17657(m, i+16, e+16, G)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = J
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
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	al = Fn4541(m, O, ak, d+16)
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
	L = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = L
	N = 0
	m.StepsLeft = b - 1
	Fn4509(m, L, 8, N, N)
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
func Fn564(m *base.Module, l0 int32) int32 {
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
	o = Fn591(m, 144)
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
	L = Fn574(m, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn596(m, o, L)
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
	Q = Fn575(m, 12)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn596(m, j, Q)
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
	aj = Fn575(m, e)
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
	F = Fn564(m, d+v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn596(m, p, F)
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
	U = Fn575(m, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn596(m, k, U)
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
	Y = Fn591(m, 145)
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
	ab = Fn564(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn596(m, q, ab)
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
	ah = Fn574(m, n)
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
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ag = Fn5017(m, l0, l, 0)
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
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(J)+18)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = H
	K = 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn611(m, l0, am, l2+K)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn612(m, l0, l2)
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
	ar = Fn5017(m, l0, p, 0)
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
	P = Fn5017(m, l0, f, 0)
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(S)
	aw = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aw
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = u
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn620(m, l0, U, l2)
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
	Z = Fn5017(m, l0, i, 0)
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
	Fn607(m, l0, ad, 0, l2)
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
	D = 8939480
w:
	base.MemoryCopy(m, B+C+16, D, c)
	goto u
v:
	D = 8939648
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
func Fn693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, l, C, h, D, n, E, F, G, H, i, j, o, I int32
	var e, J, k, p, K, L, q, N, f, r, s, d, O, t, u, v int32
	var w, P, x, Q, y, R, z, S, A, T, U int32
	var V int64
	B = m.G0
	c = B - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 1 {
		goto e
	}
	j = l
f:
	o = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	e = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 1 {
		goto h
	}
	q = p
i:
	m.StepsLeft = b - 1
	N = Fn3200(m, q, l1)
	a = m.M
	b = m.StepsLeft
	f = N
j:
	r = l1 - 1
	if uint32(r) < uint32(o) {
		goto k
	}
	s = o
l:
	V = *(*int64)(unsafe.Add(a, uint32(I+s*20)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	m.StepsLeft = b - 1
	d = Fn4771(m, c+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	t = 8986334
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	if d != 0 {
		goto o
	}
	u = l0
p:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	if f != 0 {
		goto q
	}
	v = 8986334
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if f != 0 {
		goto s
	}
	w = 8986334
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8727260, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	A = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	if z&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(U == 0)
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 1 {
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E&252 != 204 {
		i = h
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	i = H
d:
	j = i
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	f = 0
	goto j
h:
	m.StepsLeft = b - 1
	L = Fn3194(m, k)
	a = m.M
	b = m.StepsLeft
	q = L
	goto i
k:
	s = r
	goto l
m:
	t = 8918408
	goto n
o:
	u = d + 16
	goto p
q:
	v = f
	goto r
s:
	w = 8925625
	goto t
u:
	m.StepsLeft = b - 1
	Fn17682(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn719(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn715(m, l1)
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
		k = 8790664
		goto d
	}
	if f&2 != 0 {
		k = 8786731
		goto d
	}
	if f&268435456 != 0 {
		goto g
	}
	p = 8786945
h:
	k = p
d:
	m.StepsLeft = b - 1
	Fn4475(m, 0, k, h)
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
	p = 8788736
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
	r = Fn4367(m, l1)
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
	N = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, k, H, I, J, K, r, l, s, n, e, f int32
	var g, t, u, v, L, o, w, N, O, x, P, Q, R, y, S, T int32
	var U, V, h, W, c, i, X, z, A, Y, d, Z, B, C, aa, ab int32
	var ac, j, ad, ae int32
	var p int64
	if l2 == 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	l = r
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	n = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if n&8388608 == s {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n & -8388609
	e = base.I32_wrap_i64(p)
	f = 1
	g = 12
	t = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 124
	m.StepsLeft = b - 1
	v = Fn17662(m, t, u)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L == u {
		goto f
	}
	o = 0
g:
	if o != 0 {
		goto h
	}
	if f == 1 {
		goto i
	}
	if l3 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = U
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W&-29622273 | 4456448
	c = e
	i = h + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	z = 124
	m.StepsLeft = b - 1
	A = Fn17662(m, c, z)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Y == z {
		goto m
	}
	d = 0
n:
	if d != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Z = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	B = Z
p:
	m.StepsLeft = b - 1
	C = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, B, l3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4482(m, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16777216
	*(*int32)(unsafe.Add(a, uint32(i-4))) = C
	if d != 0 {
		c = d + 1
		i = i + 8
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = ac
c:
	if j&2097152 != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	D = Fn17670(m, q)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, q, D, l3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		l = 0
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn17670(m, k)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, k, H, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		l = J
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	o = v
	goto g
h:
	w = 1
	f = f + w
	g = g + 8
	t = o + w
	goto e
i:
	m.StepsLeft = b - 1
	N = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	x = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, N, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4482(m, x)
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
	j = y
	goto c
j:
	m.StepsLeft = b - 1
	S = Fn4934(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto k
m:
	d = A
	goto n
o:
	B = d - c
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j | 16777344
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	goto r
}
func Fn1294(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if c != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
	o = 13430388
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if l0 != 0 {
		goto m
	}
	i = 936
n:
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if d != 0 {
		goto o
	}
p:
	if l0 != 0 {
		goto q
	}
	q = 13430380
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if l0 != 0 {
		goto s
	}
	j = 912
t:
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if e != 0 {
		goto u
	}
v:
	if l0 != 0 {
		goto w
	}
	s = 13430356
x:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if l0 != 0 {
		goto y
	}
	k = 920
z:
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if f != 0 {
		goto A
	}
B:
	if l0 != 0 {
		goto C
	}
	u = 13430364
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if l0 != 0 {
		goto E
	}
	l = 984
F:
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if g != 0 {
		goto G
	}
H:
	if l0 != 0 {
		goto I
	}
	w = 13430428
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = 0
	goto j
a:
	m.StepsLeft = b
	return
k:
	o = 13430252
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17]))) = 0
	goto p
q:
	q = 13430244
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
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = 0
	goto v
w:
	s = 13430220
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
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = 0
	goto B
C:
	u = 13430228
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
	Fn4936(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = 0
	goto H
I:
	w = 13430292
	goto J
}
func Fn1299(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4994(m, l0+16, T)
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
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if y != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn17681(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = s
	if s != 0 {
		z = s
		goto e
	}
	m.StepsLeft = b - 1
	Fn4936(m, j)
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
	Fn4509(m, z, 0, 494, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 8897258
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
	Fn4936(m, j)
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
	Fn4568(m, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	z = W
	goto e
f:
	m.StepsLeft = b - 1
	Z = Fn17677(m, t, A)
	a = m.M
	b = m.StepsLeft
	g = Z + t
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aa == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ab = Fn17665(m, g, A)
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
	E = Fn17662(m, h, D)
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
	c = Fn4934(m, e&-8+24)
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
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	L = n + 1
	m.StepsLeft = b - 1
	ag = Fn17670(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	m.StepsLeft = b - 1
	N = Fn4541(m, K, c, d+I)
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
	al = Fn4984(m, p)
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
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
c:
	P = 8897258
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
	aj = Fn4934(m, p)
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
	ap = Fn17677(m, w, P)
	a = m.M
	b = m.StepsLeft
	i = ap + w
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aq == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ar = Fn17665(m, i, P)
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
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = Fn1324(m, 9606384, 22, 503, l1, l2)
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
	ab = Fn1325(m, n)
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
	s = Fn4506(m, 13341796, q+16, r)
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
	d = Fn4992(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn772(m, l0, j, j, c+12, d, c+8)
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn17415(m, 8595212, 2, 8514042, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4936(m, U)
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
	Fn4936(m, g)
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
	B = Fn1324(m, 9606384, 22, 503, l1, l2)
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
	u = Fn1326(m, K, l1, l2&-61456|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == 13435120 {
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
	v = Fn4969(m)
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
	Fn1309(m, h+12)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = -1
	goto g
}
func Fn1626(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn690(m, i, v)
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
	Fn673(m, z, y, 0, A, x)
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
	c = Fn4987(m, 2, h, 24)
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
	g = Fn4989(m, c, 1, f, 24)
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
	Fn672(m, u, u)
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
	J = *(*int32)(unsafe.Add(a, _consts[18]))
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
	e = Fn4984(m, f&-8+24)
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
func Fn1682(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn690(m, j, q)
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
	Fn673(m, t, u, 0, v, s)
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
	c = Fn4984(m, i&-8+24)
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
	g = Fn4989(m, c, 1, e, 24)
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
	Fn672(m, p, p)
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
	z = Fn1271(m, 0, k+x, i, d+12, d+8)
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
	f = Fn4984(m, e&-8+24)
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
func Fn1774(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[19])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, _consts[20])) = b + 16
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	m.StepsLeft = c - 1
	H = Fn3208(m, 13429768, 13429816)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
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
	S = Fn3208(m, 13429768, 13429816)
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
	W = Fn4665(m, b, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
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
	aa = Fn4665(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, b)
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
	Fn17415(m, r, 8192, 8547504, r)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(L)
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
func Fn1802(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, A, x, 0, z, y)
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
	T = Fn4513(m, S)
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
	Fn672(m, w, w)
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
	D = Fn4677(m, k)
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
	ab = Fn4553(m, Z, aa, j)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	am = Fn4541(m, E, d, j)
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
	ak = Fn4553(m, E, aj, j)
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
func Fn1978(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn673(m, j, i, 0, l, k)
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
	V = Fn4984(m, d)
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
	e = Fn1380(m, h, o, d, y, X&y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	ad = Fn719(m, l1, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	Fn790(m, af, z, 8450126, 6, c)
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
	Fn797(m, ai, B, 8768584, 4, aj, ak)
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
	Fn794(m, am, C, 8583800, 7, an)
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
	Fn794(m, ap, D, 8612276, 10, aq)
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
	Fn672(m, p, p)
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
	x = Fn690(m, g, w)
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
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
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
	T = Fn4934(m, d)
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
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(c, _consts[27])) = 52
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8774287, b)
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
func Fn2184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2179(m, j, l4, c+16)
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
	e = Fn17670(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4984(m, e&-8+24)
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
	g = Fn17670(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4984(m, g&-8+24)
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
	d = Fn4959(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	C = Fn3212(m, B, d, c - -64, 2, c+32)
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4652(m, c+48)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+16)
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
	Fn4652(m, c - -64)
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
	Fn3062(m, l0, l4, 8, 2, 1, 39, 8938065, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
	goto c
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn4957(m)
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
	e = Fn4992(m, 1, 32)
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
	Fn2675(m, d)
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
	Fn2675(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2677(m, e)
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
func Fn2677(m *base.Module, l0 int32) {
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
	Fn4936(m, c)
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
	Fn4936(m, d)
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
	Fn4936(m, e)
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
	Fn4936(m, f)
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
	Fn4936(m, g)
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
	Fn4936(m, h)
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
	Fn4936(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4936(m, l0)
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
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	m.StepsLeft = b - 1
	Fn17682(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
l:
	m.StepsLeft = b - 1
	Fn17682(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
m:
	m.StepsLeft = b - 1
	Fn17682(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
n:
	m.StepsLeft = b - 1
	Fn17682(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
o:
	m.StepsLeft = b - 1
	Fn17682(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn2732(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn690(m, r, z)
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
	Fn673(m, q, o, p, l, n)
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
	Z = Fn2631(m, d, e, 32, 0)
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
	Fn672(m, y, y)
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
	f = *(*int32)(unsafe.Add(b, _consts[30]))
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
	V = *(*int32)(unsafe.Add(b, _consts[30]))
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
	av = Fn2631(m, d, e, 2, 0)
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
	at = Fn2631(m, d, e, 128, 1)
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
	ar = Fn2631(m, d, e, 8, 0)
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
	ap = Fn2631(m, d, e, 4, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto b
l:
	ah = 13428847
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	J = 16
	aj = ai | J
	*(*uint8)(unsafe.Add(b, _consts[31])) = uint8(aj)
	m.StepsLeft = a - 1
	ak = Fn2631(m, d, e, J, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 13428847
	an = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	ao = an & 239
	*(*uint8)(unsafe.Add(b, _consts[31])) = uint8(ao)
	c = ak
	goto b
k:
	m.StepsLeft = a - 1
	af = Fn2632(m, d, e)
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
	ad = Fn2631(m, d, e, 16, 0)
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
	ab = Fn2632(m, d, e)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
q:
	ax = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	ay = Fn507(m, ax, 8420074, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2768(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = 8847902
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
	y = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[33]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[33]))))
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
	V = Fn5017(m, l1, s, 0)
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
	aa = Fn5017(m, l1, v, 0)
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
func Fn2889(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn673(m, h, k, 0, j, i)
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
	Fn3055(m)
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
	B = Fn3134(m, t, 7, 0, d+8)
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
	Fn3058(m, t)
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
	Fn672(m, o, o)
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
	w = Fn694(m, v, u)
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
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == N {
		goto e
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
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
	Fn4936(m, c)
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
func Fn2953(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn700(m, j, s)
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
	Fn673(m, v, t, 0, w, u)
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
	ac = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	x = Fn17498(m, ac, 1, f+8)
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
	z = Fn17489(m, d+-48)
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
	af = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	B = Fn17498(m, ah, 1, g+8)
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
	Fn672(m, q, q)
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
	Z = Fn17498(m, 0, 1000, e+8)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = x
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 18446744073
	m.StepsLeft = b - 1
	Fn680(m, 1, 8415867, c)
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
	Fn17415(m, y, 2, 8666627, y)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = z
	A = -1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[27])) = B
	goto s
}
func Fn2962(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn708(m, l, c+32, c+12, c+80)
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
	Fn709(m, c+12)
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
	Fn673(m, o, p, q, s, r)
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
	Fn4475(m, G, 8635902, G)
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
	Fn672(m, A, -1)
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
	al = Fn3208(m, c+32, c+12)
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
	Fn4980(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2984(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn710(m, z, 8897335, b)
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
	if C == 13435120 {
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
	G = Fn4987(m, q, 16, r)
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
	o = Fn4969(m)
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
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	if v != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	d = Fn4960(m)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = d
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
	Fn70(m, 13455540, e+8)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = e + 16
	R = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn3079(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn690(m, q, w)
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
	Fn673(m, e, g, 0, f, d)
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
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(b, _consts[36]))
	if H != 0 {
		n = H
		goto f
	}
	m.StepsLeft = a - 1
	I = Fn3168(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = I
	n = I
f:
	m.StepsLeft = a - 1
	o = Fn3165(m, v+G, y+G, l|8, 0, n)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3056(m, n)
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
	Fn672(m, 2, 4)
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
	O = Fn17670(m, k+u)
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
	s = Fn690(m, j, r)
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
	B = Fn694(m, A, z)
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
	W = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	X = Fn85(m, i, 8418912, W)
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
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3493(m, e, l0+R, l1, l0)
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
	d = 13434128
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
	Fn4651(m, aj)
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
	Fn3275(m, l, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		f = 13434128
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
	Fn4936(m, c)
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
	i = Fn4674(m, h)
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
func Fn3532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3268(m, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 13434128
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
	Fn3275(m, f, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 13434128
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
	Fn4475(m, 0, 8406769, g)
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
	Fn4651(m, ab)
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
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[38])))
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
	Fn4652(m, c)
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
	Fn4652(m, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
l:
	m.StepsLeft = b - 1
	Fn4374(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3294(m, o, A, f+12, B+C)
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
	e = Fn4960(m)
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
	Fn3269(m, l0)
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
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3493(m, h, g, l1, l0)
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
	Fn3275(m, p, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = 13434128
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
	t = Fn4677(m, g)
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
	Fn4936(m, e)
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
	Fn3274(m, c, n, o, u)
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
	S = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn4980(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3493(m, h, g, l1, l0)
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
	Fn4651(m, Z)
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
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	r = Fn4677(m, g)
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
	R = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn4980(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3902(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3269(m, l0)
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
	Fn4651(m, Y)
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
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	r = Fn4677(m, j)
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
	R = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn4980(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[39]))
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
	an = Fn17657(m, k+16, e+16, N)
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
	Fn4475(m, 0, 8933868, i)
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
	Fn4656(m, h)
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
	Fn4656(m, p)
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
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ar = Fn17657(m, n+16, f+16, U)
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
	Fn3256(m, c, aA)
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
func Fn3951(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4475(m, y, 8624045, y)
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
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn3287(m, c)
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
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(V-n) < uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + l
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
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3262(m, I, J)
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
	N = *(*int32)(unsafe.Add(a, _consts[16]))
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
	W = Fn3230(m, l)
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
func Fn4035(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3493(m, f, e, l1, l0)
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
	Fn4651(m, ac)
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
	Fn4651(m, ah)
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
	Fn4034(m, h, j, c, l1, l0)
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
	Fn4936(m, d)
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
	i = Fn4674(m, e)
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
	Fn3607(m, k, v, l1, l0)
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
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4652(m, b+56)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, b+72)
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
	t = Fn4106(m, l0, l1)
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
	e = Fn4960(m)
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
	Fn3275(m, j, l0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	f = 13434128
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
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3727(m, h, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	i = z
	d = 13434128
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
	O = *(*int32)(unsafe.Add(a, _consts[43]))
	if w == O {
		goto j
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[13])) = Q
	m.StepsLeft = b - 1
	Fn199(m, c, 1)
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
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn147(m, w, c+88)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3294(m, l0+4, z, h+12, A+B)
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
	Fn4651(m, G)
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
	e = Fn4960(m)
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
	Fn4651(m, V)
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
	Fn4980(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4401(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn4957(m)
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
	R = Fn4544(m, P, l1, d)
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
	ar = Fn17657(m, j+16, l1+16, K)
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
	h = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, h, 8, 2724, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 1
	m.StepsLeft = b - 1
	ag = Fn4544(m, h, f, d)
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
	Fn4936(m, ak)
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
	Fn4936(m, aa)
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
	am = Fn4490(m, l1)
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
func Fn4433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aO = Fn17657(m, n+16, c+16, aa)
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
	af = 13434448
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
	aD = Fn4984(m, t)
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(aG)
	k = k + 1
	goto s
c:
	m.G0 = O
	m.StepsLeft = b
	return s
v:
	m.StepsLeft = b - 1
	aJ = Fn4490(m, c)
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
	aR = Fn4426(m, ae, l1)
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
	Fn4936(m, c)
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
	Fn4936(m, c)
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
	Fn4432(m, i)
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
	aA = Fn4426(m, az, l1)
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
	a1 = Fn17657(m, q+16, c+16, ap)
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
	aW = Fn4490(m, c)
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
	Fn4431(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = Fn17657(m, h+16, l1+16, G)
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
	J = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Fn4398(m, d, l0, l1)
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
	Fn4435(m, l0)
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
	Fn4475(m, ab, 8563682, c+32)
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
	Fn4475(m, V, 8786084, c)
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
	ad = Fn4490(m, l1)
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
	K = 13434448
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
	ar = Fn715(m, l0)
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
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	au = *(*int32)(unsafe.Add(a, uint32(at+l)))
	X = au
	goto y
z:
	A = l
	Z = W
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn4469(m, 8192, 8445927, c+16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = n
	goto a
}
func Fn4493(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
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
	X = Fn4491(m, l0+16, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Y
	goto k
e:
	m.StepsLeft = b - 1
	Fn17682(m, l0)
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
	aj = Fn4500(m, l0, 0)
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
	am = Fn4544(m, 13433916, d, g)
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
	Fn4936(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = S
	goto a
m:
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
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
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = Fn4984(m, T)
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
	ax = Fn4545(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn4527(m, l0)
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
	Fn4521(m, l0)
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
	aC = Fn4934(m, T)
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
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = Fn4491(m, l2+16, T)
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
	Fn4936(m, e)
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
	Fn17682(m, e)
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
func Fn4563(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	R = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn4936(m, d)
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
	Fn17682(m, d)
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
func Fn4709(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4658(m, k, N, b+20, b+8, s, b+28, s)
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
	l = Fn4658(m, l1+u, Q, b+u, b, v, b+24, v)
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
	F = Fn17657(m, k, D, E)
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
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn17888(m, l0, l3, 2)
	a = m.M
	b = m.StepsLeft
	D = 13433716
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	d = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	k = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn17888(m, l0, l3, 2)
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
	Fn17888(m, l0, l3, 2)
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
	r = 13433716
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+124))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = 4
	h = t + u<<(uint(g)%32)
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	w = *(*int32)(unsafe.Add(a, _consts[51]))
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
func Fn5106(m *base.Module, l0 int32) int32 {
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
	Fn6016(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[52]))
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
	W = *(*int32)(unsafe.Add(b, _consts[53]))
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
	H = 13436060
	I = 13436056
	h = *(*int32)(unsafe.Add(b, _consts[54]))
	J = *(*int32)(unsafe.Add(b, _consts[55]))
	l = h ^ J
	*(*int32)(unsafe.Add(b, _consts[55])) = base.I32_rotl(l, int32(13))
	q = 9
	*(*int32)(unsafe.Add(b, _consts[54])) = l<<(uint(q)%32) ^ base.I32_rotl(h, int32(26)) ^ l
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
	K = *(*int32)(unsafe.Add(b, _consts[52]))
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
	P = *(*int32)(unsafe.Add(b, _consts[53]))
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
func Fn5174(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn17670(m, l0)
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
	W = *(*int32)(unsafe.Add(b, _consts[52]))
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
	ae = *(*int32)(unsafe.Add(b, _consts[53]))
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
	U = Fn5028(m, l0)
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
	Y = *(*int32)(unsafe.Add(b, _consts[56]))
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
func Fn5312(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn5266(m, l0, 9, 8941757)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	u = Fn5297(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5266(m, l0, 1, 8945671)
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
	F = Fn5266(m, l0, 7, 8942047)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	H = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	Fn5298(m, l0, H)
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
	ag = Fn5266(m, l0, 2, 8976932)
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
	p = Fn5266(m, l0, 11, 8945442)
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
	z = Fn5266(m, l0, 7, 8942911)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	m.StepsLeft = a - 1
	Fn5298(m, l0, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn5266(m, l0, 1, 8945671)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	K = Fn5266(m, l0, 7, 8942919)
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
	O = Fn5297(m, l0, j)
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
	S = Fn5266(m, l0, 1, 8936864)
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
	Fn5298(m, l0, k)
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
	ae = Fn5266(m, l0, 1, 8936864)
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
	aa = Fn5266(m, l0, 6, 8847360)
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
	W = Fn5266(m, l0, 6, 8847156)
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
	U = Fn5266(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto y
v:
	m.StepsLeft = a - 1
	Y = Fn5266(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto w
u:
	m.StepsLeft = a - 1
	ac = Fn5266(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = 8716104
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
	W = 8671177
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
	Z = 8773562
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(I == 0)|base.B2i32(I != ac) != 0 {
		N = I
		O = ac
		goto l
	}
	J = H + 1
	K = 8595985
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
	ak = Fn5388(m, u, aj, o, 50)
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
	aH = Fn5112(m, aG, Q, g, d, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aI = Fn5113(m, h, Q, g, d, aH, w+12)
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
	aO = Fn5112(m, aN, S, g, d, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aP = Fn5113(m, k, S, g, d, aO, x+12)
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
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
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
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, _consts[52]))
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
	F = Fn5028(m, E)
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
	af = *(*int32)(unsafe.Add(a, _consts[53]))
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
	T = *(*int32)(unsafe.Add(a, _consts[56]))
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
	H = Fn5028(m, G)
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
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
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
func Fn5578(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn5536(m, l1)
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
	N = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn5490(m, S, 0, T, 12, l+136)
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
	z = Fn5539(m, i, l1)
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
	Fn5490(m, B, 0, C, 12, j+136)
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
	Fn5490(m, H, 0, I, 12, k+136)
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
	u = Fn5536(m, l1)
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
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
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
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn6081(m, l0, c+28)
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
	f = Fn6082(m, l0, o, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8745091
	h = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 114, 3, h, h, h, h, 8514042, c+16)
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
	Fn6024(m, l0, 89, 0)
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
	Fn6021(m, l0, 1, 38, 3, s, n, n, n, 8953189, c)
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
	G = Fn6080(m, l0, c+28)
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
	Fn6085(m, l0, f, l2+1)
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
func Fn6208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, Q, R, S, T, f, U, t, V, W, X, u, Y, v int32
	var w, c, i, j, k, Z, x, aa, ab, ac, ad, ae, af, ag, ah, y int32
	var g, ai, h, aj, ak, z, l, al, am, an, A, B, n, o, C, D int32
	var p, ao, ap, aq, E, ar, F, as, G, at, H, I, J, K, L, N int32
	var O, q, P, d int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	S = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = base.I32_rem_u_s(f, U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(t) < uint32(V) {
		goto g
	}
	u = t
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Y + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		d = e
		goto b
	}
	i = w
	k = v
	c = i
	j = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ae, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto d
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		i = y
		k = c + 4
		c = i
		j = k
		goto i
	}
	d = e
b:
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		f = Q
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = base.I32_rem_u_s(f, W)
	u = X
	goto h
k:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		d = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11710(m, g, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) < 17 {
		d = h
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = base.I32_div_u_s(z<<8, l)
	if uint32(al) < uint32(am) {
		d = h
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = 2
	B = an << (uint(A) % 32)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = B + (n + o<<(uint(A)%32)) - 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	if o != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	p = Fn11709(m, n, B, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	E = p
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = int32(uint32(ar) >> (uint(F) % 32))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = int32(uint32(as) >> (uint(F) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = G
	I = E
	J = at
o:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J - K
	L = H - K
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	N = I + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto p
	}
	q = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if P != 0 {
		q = P
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	d = h
	goto b
d:
	goto k
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ac = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, aa, l1, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
	goto d
l:
	H = o
	I = n
	J = l
	goto o
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aq
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(N))) = D
	m.StepsLeft = b
	return h
}
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, A, c, B, C, p, D, q, E, F, G, r, H, h, s, g int32
	var I, J, t, K, L, i, N, O, P, u, Q, R, S, e, T, f int32
	var v, j, w, k, U, V, l, x, W, X, y, Y, n, z, Z, aa int32
	var d int32
	var ab int64
	o = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if l0 == o {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8460244)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 32, 121, r, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
g:
	n = 0
	if n < f {
		goto h
	}
	z = f
i:
	m.StepsLeft = a - 1
	Z = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 132, l1, n, n, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto b
c:
	d = -1
	goto b
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8460244)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 32, 786690, p, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
j:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if s == 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
m:
	g = 0
	m.StepsLeft = a - 1
	I = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 4, l1, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = I
n:
	if i <= 0 {
		d = i
		goto b
	}
o:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if N == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R)+24))
	m.StepsLeft = a - 1
	e = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e <= 0 {
		goto q
	}
	ab = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = ab + base.I64_extend_i32_u(e)
	f = 1
	v = e
r:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w == 0 {
		goto s
	}
	if j == 0 {
		goto g
	}
t:
	k = 0
	m.StepsLeft = a - 1
	U = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 132, l1, k, k, k, f, c+12)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = U
u:
	if l <= 0 {
		d = l
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 <= x {
		d = x
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8460244)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 32, 102, y, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
e:
	E = *(*int32)(unsafe.Add(b, uint32(q)+24))
	if E != 0 {
		goto j
	}
	goto f
l:
	t = 0
	m.StepsLeft = a - 1
	K = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 4, l1, t, t, 1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	goto n
k:
	if h != 0 {
		goto m
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8460244)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 32, 120, u, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
q:
	f = e
	v = 0
	goto r
s:
	if j != 0 {
		goto t
	}
	l = f
	goto u
h:
	z = v
	goto i
}
func Fn6431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cg, U, V, ch, W, e, X, n, ci, cj, Y, aK, Z, aa, aL int32
	var aM, f, g, h, aN, o, ab, ac, ad, aO, aP, aQ, w, ae, af, ag int32
	var ah, p, aR, x, ai, aS, aT, q, y, z, A, B, aj, ak, aU, C int32
	var D, aV, aW, al, am, an, aX, aY, ck, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, ao, a7, ap, a8, i, j, aq, a9, cl, ba, bb, bc, bd, cm, be int32
	var ar, cn, bf, as, co, bg, at, bh, bi, bj, au, E, cp, av, bk, bl int32
	var cq, c, F, G, cr, cs, k, l, d, aw, ax, bm, bn, r, s, bo int32
	var bp, ay, bq, br, az, bs, bt, bu, bv, bw, aA, ct, bx, by, aB, bz int32
	var aC, bA, bB, bC, bD, bE, H, bF, cu, I, bG, bH, aD, aE, J, bI int32
	var bJ, cv, K, bK, bL, cw, L, bM, bN, bO, bP, t, bQ, cx, N, bR int32
	var aF, aG, O, bS, bT, cy, P, bU, bV, cz, Q, bW, bX, bY, u, R int32
	var cA, cB, cC, cD, cE, cF, bZ, b0 int32
	var b1, b2, cG, cH, b3, cI, cJ, S, b4, cK, cL, b5, cM, cN, b6, aH int64
	var b7, b8, cO, cP, b9, aI, ca, cQ, cR, cb, cS, cT, T, cc, cU, cV int64
	var cd, cW, cX, ce, cf, aJ int64
	_ = ch
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if v == cg {
		goto g
	}
	av = 0
	if l2 != 0 {
		goto h
	}
	bk = av
i:
	if bk == 0 {
		goto j
	}
	cq = m.G0
	c = cq - 16
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cr&4 == 0 {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k < l {
		goto m
	}
	d = l
n:
	if d <= 0 {
		H = av
		goto o
	}
	aw = G
	ax = F
	bm = d
	bn = av
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	bo = r ^ s
	bp = 31
	ay = (r - s ^ s | bo ^ r) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	bq = -1
	br = ay ^ bq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	az = (s ^ (r ^ (s - r) | bo)) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	bs = az ^ bq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = 1
	bu = bs&(ay|bn&br) | az&bt
	bv = 4
	bw = bm - bt
	if bw != 0 {
		aw = aw + bv
		ax = ax + bv
		bm = bw
		bn = bu
		goto p
	}
	H = bu
o:
	if k <= l {
		t = H
		goto c
	}
	bF = k - d
	if bF&1 != 0 {
		goto q
	}
	aD = H
	aE = d
r:
	if bF == 1 {
		t = aD
		goto c
	}
	J = G + aE<<2
	bI = k - aE
	bJ = aD
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	if cv != 0 {
		goto t
	}
	K = -1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	bK = -1
	bL = K ^ bK
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	cw = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cw != 0 {
		goto v
	}
	L = bK
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	bM = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	bN = 1
	bO = bM&bN | L&(bL&bN|bJ&K)
	bP = bI - 2
	if bP != 0 {
		J = J + 8
		bI = bP
		bJ = bO
		goto s
	}
	t = bO
c:
	if l <= k {
		u = t
		goto a
	}
	bQ = l - d
	if bQ&1 != 0 {
		goto x
	}
	aF = d
	aG = t
y:
	if bQ == 1 {
		u = aG
		goto a
	}
	O = F + aF<<2
	bS = l - aF
	bT = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	if cy != 0 {
		goto A
	}
	P = -1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	bU = -1
	bV = P ^ bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	cz = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cz != 0 {
		goto C
	}
	Q = bU
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	bW = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	bX = bW | Q&(bV|bT&P)
	bY = bS - 2
	if bY != 0 {
		O = O + 8
		bS = bY
		bT = bX
		goto z
	}
	u = bX
a:
	R = u
d:
	if 0 < R {
		goto E
	}
	if R < 0 {
		goto F
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b0
	m.StepsLeft = b
	return 1
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ch = base.B2i32(U < V)
	if U < V {
		goto H
	}
	W = l2
I:
	e = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if U < V {
		goto J
	}
	X = l1
K:
	n = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	ci = Fn6472(m, l0, n+1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ci == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if n == 0 {
		b0 = v
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = e << 2
	Z = Y + aK
	aa = *(*int32)(unsafe.Add(a, uint32(X)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	b1 = 0
	aM = 0
	if e <= aM {
		goto M
	}
	if 4 <= uint32(e) {
		goto N
	}
	ae = Y
	af = aa
	ag = aL
	ah = e
	b7 = b1
O:
	b8 = b7
	p = aM
	aR = ah
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(ag+p))))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(af+p))))
	b9 = cO + (b8 + cP)
	*(*uint32)(unsafe.Add(a, uint32(ae+p))) = uint32(b9)
	aI = int64(uint64(b9) >> 32)
	x = p + 4
	ai = aR - 1
	if ai != 0 {
		b8 = aI
		p = x
		aR = ai
		goto P
	}
	if uint32(ah) < 4 {
		aJ = aI
		goto e
	}
	aS = 0
	aT = aS
	ca = aI
	q = aS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = q + (ae + x)
	z = q + (ag + x)
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	A = q + (af + x)
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	cb = cQ + (ca + cR)
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(cb)
	B = 4
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(z+B))))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(A+B))))
	T = 32
	cc = cS + (cT + int64(uint64(cb)>>(uint(T)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y+B))) = uint32(cc)
	aj = 8
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(z+aj))))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(A+aj))))
	cd = cU + (cV + int64(uint64(cc)>>(uint(T)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y+aj))) = uint32(cd)
	ak = 12
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(z+ak))))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(A+ak))))
	ce = cW + (cX + int64(uint64(cd)>>(uint(T)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y+ak))) = uint32(ce)
	cf = int64(uint64(ce) >> (uint(T) % 64))
	aU = aT + B
	if ai != aU {
		aT = aU
		ca = cf
		q = q + 16
		goto Q
	}
	aJ = cf
e:
	C = base.I32_wrap_i64(aJ)
R:
	D = n - e
	if D == 0 {
		au = Z
		E = C
		goto f
	}
	aV = aa + aK
	aW = D & 3
	if aW != 0 {
		goto S
	}
	ao = Z
	a7 = aV
	ap = C
	a8 = D
T:
	if 4294967292 < uint32(e-n) {
		au = ao
		E = ap
		goto f
	}
	i = ao
	j = a7
	aq = ap
	a9 = a8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = cl + aq
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 4
	bc = 0
	bd = base.B2i32(ba == bc) & aq
	cm = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	be = bd + cm
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = be
	if be != 0 {
		goto V
	}
	ar = bd
W:
	cn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bf = ar + cn
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bf
	if bf != 0 {
		goto X
	}
	as = ar
Y:
	co = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bg = as + co
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bg
	if bg != 0 {
		goto Z
	}
	at = as
aa:
	bh = 16
	bi = i + bh
	bj = a9 - 4
	if bj != 0 {
		i = bi
		j = j + bh
		aq = at
		a9 = bj
		goto U
	}
	au = bi
	E = at
f:
	*(*int32)(unsafe.Add(a, uint32(au))) = E
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp + E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	m.StepsLeft = b
	return 1
H:
	W = l1
	goto I
J:
	X = l2
	goto K
b:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	m.StepsLeft = b
	return 0
M:
	C = 0
	goto R
N:
	f = Y
	g = aa
	h = aL
	aN = e
	b2 = b1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	b3 = cG + (b2 + cH)
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b3)
	o = 4
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(h+o))))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(g+o))))
	S = 32
	b4 = cI + cJ + int64(uint64(b3)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+o))) = uint32(b4)
	ab = 8
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(h+ab))))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(g+ab))))
	b5 = cK + cL + int64(uint64(b4)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ab))) = uint32(b5)
	ac = 12
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(h+ac))))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(g+ac))))
	b6 = cM + cN + int64(uint64(b5)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ac))) = uint32(b6)
	aH = int64(uint64(b6) >> (uint(S) % 64))
	ad = 16
	aO = f + ad
	aP = h + ad
	aQ = g + ad
	w = aN - o
	if uint32(o) <= uint32(w) {
		f = aO
		g = aQ
		h = aP
		aN = w
		b2 = aH
		goto ab
	}
	if w == 0 {
		aJ = aH
		goto e
	}
	ae = aO
	af = aQ
	ag = aP
	ah = w
	b7 = aH
	goto O
S:
	al = Z
	am = aV
	an = C
	aX = D
	aY = aW
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(am)))
	aZ = ck + an
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	a0 = 4
	a1 = al + a0
	a2 = am + a0
	a3 = 1
	a4 = aX - a3
	a5 = base.B2i32(aZ == 0) & an
	a6 = aY - a3
	if a6 != 0 {
		al = a1
		am = a2
		an = a5
		aX = a4
		aY = a6
		goto ac
	}
	ao = a1
	a7 = a2
	ap = a5
	a8 = a4
	goto T
V:
	ar = bc
	goto W
X:
	as = 0
	goto Y
Z:
	at = 0
	goto aa
h:
	bk = l1
	goto i
j:
	bl = 0
	R = base.B2i32(l2 == bl) - base.B2i32(l1 == bl)
	goto d
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = aA - ct
	if bx != 0 {
		u = bx
		goto a
	}
	by = aA<<2 - 4
	aB = by + F
	bz = aA + 1
	aC = G + by
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = bz - 1
	if bA <= 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	bD = 4
	if bC == bB {
		aB = aB - bD
		bz = bA
		aC = aC - bD
		goto ae
	}
	if uint32(bB) < uint32(bC) {
		goto ag
	}
	bE = -1
ah:
	u = bE
	goto a
k:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cs&4 == 0 {
		goto ad
	}
	goto l
m:
	d = k
	goto n
af:
	R = 0
	goto d
ag:
	bE = 1
	goto ah
q:
	cu = *(*int32)(unsafe.Add(a, uint32(G+d<<2)))
	if cu != 0 {
		goto ai
	}
	I = -1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	bG = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = 1
	aD = bG&bH | I&H
	aE = d + bH
	goto r
ai:
	I = 0
	goto aj
t:
	K = 0
	goto u
v:
	L = 0
	goto w
x:
	cx = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	if cx != 0 {
		goto ak
	}
	N = -1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bR = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR
	aF = d + 1
	aG = bR | N&t
	goto y
ak:
	N = 0
	goto al
A:
	P = 0
	goto B
C:
	Q = 0
	goto D
E:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	cB = Fn6432(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cA
	m.StepsLeft = b
	return cB
F:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	cE = Fn6432(m, l0, l2, l1)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cD
	m.StepsLeft = b
	return cE
}
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cg, U, V, ch, W, e, X, n, ci, cj, Y, aK, Z, aa, aL int32
	var aM, f, g, h, aN, o, ab, ac, ad, aO, aP, aQ, w, ae, af, ag int32
	var ah, p, aR, x, ai, aS, aT, q, y, z, A, B, aj, ak, aU, C int32
	var D, aV, aW, al, am, an, aX, aY, ck, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, ao, a7, ap, a8, i, j, aq, a9, cl, ba, bb, bc, bd, cm, be int32
	var ar, cn, bf, as, co, bg, at, bh, bi, bj, au, E, cp, av, bk, bl int32
	var cq, c, F, G, cr, cs, k, l, d, aw, ax, bm, bn, r, s, bo int32
	var bp, ay, bq, br, az, bs, bt, bu, bv, bw, aA, ct, bx, by, aB, bz int32
	var aC, bA, bB, bC, bD, bE, H, bF, cu, I, bG, bH, aD, aE, J, bI int32
	var bJ, cv, K, bK, bL, cw, L, bM, bN, bO, bP, t, bQ, cx, N, bR int32
	var aF, aG, O, bS, bT, cy, P, bU, bV, cz, Q, bW, bX, bY, u, R int32
	var cA, cB, cC, cD, cE, cF, bZ, b0 int32
	var b1, b2, cG, cH, b3, cI, cJ, S, b4, cK, cL, b5, cM, cN, b6, aH int64
	var b7, b8, cO, cP, b9, aI, ca, cQ, cR, cb, cS, cT, T, cc, cU, cV int64
	var cd, cW, cX, ce, cf, aJ int64
	_ = ch
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if v != cg {
		goto g
	}
	av = 0
	if l2 != 0 {
		goto h
	}
	bk = av
i:
	if bk == 0 {
		goto j
	}
	cq = m.G0
	c = cq - 16
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cr&4 == 0 {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k < l {
		goto m
	}
	d = l
n:
	if d <= 0 {
		H = av
		goto o
	}
	aw = G
	ax = F
	bm = d
	bn = av
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	bo = r ^ s
	bp = 31
	ay = (r - s ^ s | bo ^ r) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	bq = -1
	br = ay ^ bq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	az = (s ^ (r ^ (s - r) | bo)) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	bs = az ^ bq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = 1
	bu = bs&(ay|bn&br) | az&bt
	bv = 4
	bw = bm - bt
	if bw != 0 {
		aw = aw + bv
		ax = ax + bv
		bm = bw
		bn = bu
		goto p
	}
	H = bu
o:
	if k <= l {
		t = H
		goto c
	}
	bF = k - d
	if bF&1 != 0 {
		goto q
	}
	aD = H
	aE = d
r:
	if bF == 1 {
		t = aD
		goto c
	}
	J = G + aE<<2
	bI = k - aE
	bJ = aD
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	if cv != 0 {
		goto t
	}
	K = -1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	bK = -1
	bL = K ^ bK
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	cw = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cw != 0 {
		goto v
	}
	L = bK
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	bM = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	bN = 1
	bO = bM&bN | L&(bL&bN|bJ&K)
	bP = bI - 2
	if bP != 0 {
		J = J + 8
		bI = bP
		bJ = bO
		goto s
	}
	t = bO
c:
	if l <= k {
		u = t
		goto a
	}
	bQ = l - d
	if bQ&1 != 0 {
		goto x
	}
	aF = d
	aG = t
y:
	if bQ == 1 {
		u = aG
		goto a
	}
	O = F + aF<<2
	bS = l - aF
	bT = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	if cy != 0 {
		goto A
	}
	P = -1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	bU = -1
	bV = P ^ bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	cz = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cz != 0 {
		goto C
	}
	Q = bU
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	bW = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	bX = bW | Q&(bV|bT&P)
	bY = bS - 2
	if bY != 0 {
		O = O + 8
		bS = bY
		bT = bX
		goto z
	}
	u = bX
a:
	R = u
d:
	if 0 < R {
		goto E
	}
	if R < 0 {
		goto F
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b0
	m.StepsLeft = b
	return 1
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ch = base.B2i32(U < V)
	if U < V {
		goto H
	}
	W = l2
I:
	e = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if U < V {
		goto J
	}
	X = l1
K:
	n = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	ci = Fn6472(m, l0, n+1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ci == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if n == 0 {
		b0 = v
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = e << 2
	Z = Y + aK
	aa = *(*int32)(unsafe.Add(a, uint32(X)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	b1 = 0
	aM = 0
	if e <= aM {
		goto M
	}
	if 4 <= uint32(e) {
		goto N
	}
	ae = Y
	af = aa
	ag = aL
	ah = e
	b7 = b1
O:
	b8 = b7
	p = aM
	aR = ah
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(ag+p))))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(af+p))))
	b9 = cO + (b8 + cP)
	*(*uint32)(unsafe.Add(a, uint32(ae+p))) = uint32(b9)
	aI = int64(uint64(b9) >> 32)
	x = p + 4
	ai = aR - 1
	if ai != 0 {
		b8 = aI
		p = x
		aR = ai
		goto P
	}
	if uint32(ah) < 4 {
		aJ = aI
		goto e
	}
	aS = 0
	aT = aS
	ca = aI
	q = aS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = q + (ae + x)
	z = q + (ag + x)
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	A = q + (af + x)
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	cb = cQ + (ca + cR)
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(cb)
	B = 4
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(z+B))))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(A+B))))
	T = 32
	cc = cS + (cT + int64(uint64(cb)>>(uint(T)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y+B))) = uint32(cc)
	aj = 8
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(z+aj))))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(A+aj))))
	cd = cU + (cV + int64(uint64(cc)>>(uint(T)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y+aj))) = uint32(cd)
	ak = 12
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(z+ak))))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(A+ak))))
	ce = cW + (cX + int64(uint64(cd)>>(uint(T)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y+ak))) = uint32(ce)
	cf = int64(uint64(ce) >> (uint(T) % 64))
	aU = aT + B
	if ai != aU {
		aT = aU
		ca = cf
		q = q + 16
		goto Q
	}
	aJ = cf
e:
	C = base.I32_wrap_i64(aJ)
R:
	D = n - e
	if D == 0 {
		au = Z
		E = C
		goto f
	}
	aV = aa + aK
	aW = D & 3
	if aW != 0 {
		goto S
	}
	ao = Z
	a7 = aV
	ap = C
	a8 = D
T:
	if 4294967292 < uint32(e-n) {
		au = ao
		E = ap
		goto f
	}
	i = ao
	j = a7
	aq = ap
	a9 = a8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = cl + aq
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 4
	bc = 0
	bd = base.B2i32(ba == bc) & aq
	cm = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	be = bd + cm
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = be
	if be != 0 {
		goto V
	}
	ar = bd
W:
	cn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bf = ar + cn
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bf
	if bf != 0 {
		goto X
	}
	as = ar
Y:
	co = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bg = as + co
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bg
	if bg != 0 {
		goto Z
	}
	at = as
aa:
	bh = 16
	bi = i + bh
	bj = a9 - 4
	if bj != 0 {
		i = bi
		j = j + bh
		aq = at
		a9 = bj
		goto U
	}
	au = bi
	E = at
f:
	*(*int32)(unsafe.Add(a, uint32(au))) = E
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp + E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	m.StepsLeft = b
	return 1
H:
	W = l1
	goto I
J:
	X = l2
	goto K
b:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	m.StepsLeft = b
	return 0
M:
	C = 0
	goto R
N:
	f = Y
	g = aa
	h = aL
	aN = e
	b2 = b1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	b3 = cG + (b2 + cH)
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b3)
	o = 4
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(h+o))))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(g+o))))
	S = 32
	b4 = cI + cJ + int64(uint64(b3)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+o))) = uint32(b4)
	ab = 8
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(h+ab))))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(g+ab))))
	b5 = cK + cL + int64(uint64(b4)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ab))) = uint32(b5)
	ac = 12
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(h+ac))))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(g+ac))))
	b6 = cM + cN + int64(uint64(b5)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ac))) = uint32(b6)
	aH = int64(uint64(b6) >> (uint(S) % 64))
	ad = 16
	aO = f + ad
	aP = h + ad
	aQ = g + ad
	w = aN - o
	if uint32(o) <= uint32(w) {
		f = aO
		g = aQ
		h = aP
		aN = w
		b2 = aH
		goto ab
	}
	if w == 0 {
		aJ = aH
		goto e
	}
	ae = aO
	af = aQ
	ag = aP
	ah = w
	b7 = aH
	goto O
S:
	al = Z
	am = aV
	an = C
	aX = D
	aY = aW
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(am)))
	aZ = ck + an
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	a0 = 4
	a1 = al + a0
	a2 = am + a0
	a3 = 1
	a4 = aX - a3
	a5 = base.B2i32(aZ == 0) & an
	a6 = aY - a3
	if a6 != 0 {
		al = a1
		am = a2
		an = a5
		aX = a4
		aY = a6
		goto ac
	}
	ao = a1
	a7 = a2
	ap = a5
	a8 = a4
	goto T
V:
	ar = bc
	goto W
X:
	as = 0
	goto Y
Z:
	at = 0
	goto aa
h:
	bk = l1
	goto i
j:
	bl = 0
	R = base.B2i32(l2 == bl) - base.B2i32(l1 == bl)
	goto d
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = aA - ct
	if bx != 0 {
		u = bx
		goto a
	}
	by = aA<<2 - 4
	aB = by + F
	bz = aA + 1
	aC = G + by
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = bz - 1
	if bA <= 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	bD = 4
	if bC == bB {
		aB = aB - bD
		bz = bA
		aC = aC - bD
		goto ae
	}
	if uint32(bB) < uint32(bC) {
		goto ag
	}
	bE = -1
ah:
	u = bE
	goto a
k:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cs&4 == 0 {
		goto ad
	}
	goto l
m:
	d = k
	goto n
af:
	R = 0
	goto d
ag:
	bE = 1
	goto ah
q:
	cu = *(*int32)(unsafe.Add(a, uint32(G+d<<2)))
	if cu != 0 {
		goto ai
	}
	I = -1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	bG = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = 1
	aD = bG&bH | I&H
	aE = d + bH
	goto r
ai:
	I = 0
	goto aj
t:
	K = 0
	goto u
v:
	L = 0
	goto w
x:
	cx = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	if cx != 0 {
		goto ak
	}
	N = -1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bR = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR
	aF = d + 1
	aG = bR | N&t
	goto y
ak:
	N = 0
	goto al
A:
	P = 0
	goto B
C:
	Q = 0
	goto D
E:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	cB = Fn6432(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cA
	m.StepsLeft = b
	return cB
F:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	cE = Fn6432(m, l0, l2, l1)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.B2i32(cD == 0)
	m.StepsLeft = b
	return cE
}
func Fn6592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, E, j, k, F, l, n, G, o, p, H, q, r, I int64
	var s, t, J, u, v, K, d, c, w, x int64
	var L, N, y, O, z, P, Q, A, R, e, S, T, f, B, U, V int32
	var C, W, X, Y, D, Z int32
	g = 0
	if l1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if l2 != z&-257 {
		goto f
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 9 <= uint32(e) {
		goto g
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f == 0 {
		goto h
	}
	B = z & 256
	if e != 0 {
		goto i
	}
	if B != 0 {
		x = g
		goto c
	}
	w = g
j:
	*(*int64)(unsafe.Add(b, uint32(l0))) = w
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8866661)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 786690, y, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8866661)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 225, A, A)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	D = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 223, D, D)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8866624)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = a
	return 0
c:
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0 - x
	m.StepsLeft = a
	return 1
i:
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f))))
	if e == 1 {
		d = g
		c = h
		goto b
	}
	i = h << 8
	E = int64(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	j = i | E
	if e == 2 {
		d = i
		c = j
		goto b
	}
	k = j << 8
	F = int64(*(*uint8)(unsafe.Add(b, uint32(f)+2)))
	l = k | F
	if e == 3 {
		d = k
		c = l
		goto b
	}
	n = l << 8
	G = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3)))
	o = n | G
	if e == 4 {
		d = n
		c = o
		goto b
	}
	p = o << 8
	H = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	q = p | H
	if e == 5 {
		d = p
		c = q
		goto b
	}
	r = q << 8
	I = int64(*(*uint8)(unsafe.Add(b, uint32(f)+5)))
	s = r | I
	if e == 6 {
		d = r
		c = s
		goto b
	}
	t = s << 8
	J = int64(*(*uint8)(unsafe.Add(b, uint32(f)+6)))
	u = t | J
	if e == 7 {
		d = t
		c = u
		goto b
	}
	v = u << 8
	K = int64(*(*uint8)(unsafe.Add(b, uint32(f)+7)))
	d = v
	c = v | K
b:
	if B != 0 {
		goto k
	}
	if 0 <= d {
		w = c
		goto j
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8866704)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
k:
	if 0 <= d {
		x = c
		goto c
	}
	if c == int64(-9223372036854775807-1) {
		goto l
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8866704)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 224, C, C)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	*(*int64)(unsafe.Add(b, uint32(l0))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = a
	return 1
}
func Fn6635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, i, k, h, e, C, D, E, l, F, n, G, f, H, I int32
	var J, o, K, p, L, N, O, q, P, r, Q, R, S, T, U, g int32
	var s, V, W, X, t, Y, u, Z, v, aa, j, w, x, ab, y, ac int32
	var z, ad, A, d int32
	B = m.G0
	c = B - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	k = l3 & 1
	if 0 < l2 {
		goto f
	}
	x = i
g:
	if k == 0 {
		A = x
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, y, 8453181)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 137, z, z)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = y
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	d = 1
	goto b
f:
	h = l2
	e = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if C != 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if D != 0 {
		goto c
	}
	if k != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, l, 8453181)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 159, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = l
	goto b
j:
	x = j
	goto g
c:
	f = 0
	m.StepsLeft = a - 1
	H = Fn6633(m, c+8, f, f, c+6, c+7, c+12, h, -1, f, f, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if N != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	V = Fn6617(m, l0, s+g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g + v
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = h + e - j
	if 0 < w {
		h = w
		e = j
		goto h
	}
	goto j
i:
	A = e + 2
	goto d
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, o, 8453181)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 524554, p, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = o
	goto b
l:
	if base.B2i32(uint32(l4) < 5) == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	S = int32(*(*int8)(unsafe.Add(b, uint32(c)+6)))
	m.StepsLeft = a - 1
	T = Fn6635(m, l0, c+12, R, S, l4+1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
	d = 0
	goto b
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, q, 8453181)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 197, r, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = q
	goto b
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8766550)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 524295, u, u)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = t
	goto b
n:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryCopy(m, aa+s, v, g)
	goto o
}
func Fn6888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, h, e, aV, c, aW, aX, aY, aZ, a0, a1, u, a2, a3, a4, ah int32
	var ai, a5, aj, v, a6, k, w, l, x, ak, y, al, a7, a8, z, A int32
	var am, B, a9, ba, C, bb, bc, an, ao, bd, be, bf, ap, bg, bh, bi int32
	var aq, ar, bj, as, D, bk, n, E, o, F, at, G, au, bl, bm, H int32
	var I, av, J, bn, bo, K, bp, bq, aw, ax, ay, i, L, az, br, bs int32
	var bt, N, bu, bv, aA, bw, bx, by, aB, bz, p, bA, aC, bB, aD, O int32
	var bC, d, P, f, Q, R, S, aE, j, T, aF, bD, bE, bF, U, bG int32
	var bH, bI, bJ, bK, aG, bL, V, aH, bM, bN, bO, aI, bP, bQ, q, bR int32
	var bS, bT, aJ, bU, bV, aK, W, bW, r, aL, X, bX, bY, bZ, b0, Y int32
	var aM, g, aN, b1, aO, Z, b2, s, aa, t, ab, aP, ac, aQ, b3, b4 int32
	var ad, ae, aR, af, b5, b6, ag, b7, b8, aS, aT int32
	m.StepsLeft = b - 1
	Fn6402(m, l2)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = -2
	m.StepsLeft = b - 1
	e = Fn6404(m, l2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn6404(m, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	aX = Fn6471(m, e, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	aZ = Fn6471(m, c, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		g = h
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bd <= 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ap = bf & 1
s:
	if ap != 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bg <= 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aq = bi & 1
u:
	if aq != 0 {
		goto d
	}
	if l2 != 0 {
		goto v
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	if l2 != 0 {
		goto w
	}
f:
	m.StepsLeft = b
	return g
q:
	u = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2 == u {
		goto x
	}
y:
	ah = 0
z:
	if l2 != 0 {
		goto A
	}
g:
	m.StepsLeft = b
	return ah
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 == u {
		ah = u
		goto z
	}
	goto y
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if ai != 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aj = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	k = *(*int32)(unsafe.Add(a, uint32(a6+aj<<2)))
	if uint32(v) <= uint32(k) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = v - k
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w - l
	x = 1
	ak = (w - x) & 15
	if l&x == 0 {
		z = l
		A = ak
		goto i
	}
	y = 1
	al = l - y
	if w&15 != y {
		z = al
		A = ak - y
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8
	z = al
	A = 15
i:
	if v == k+x {
		goto h
	}
	am = z
	B = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto D
	}
	C = B - 1
E:
	if C != 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bc
	an = 15
G:
	ao = am - 2
	if ao != 0 {
		am = ao
		B = an
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = k
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = ai - 1
	goto g
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ba
	C = 15
	goto E
F:
	an = C - 1
	goto G
d:
	ay = -1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = ay + 1
	L = 0
	if i < L {
		N = L
		goto j
	}
	az = int32(uint32(i) >> 5)
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br <= az {
		N = L
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+az<<2)))
	N = int32(uint32(bt)>>(uint(i)%32)) & 1
j:
	if N == 0 {
		ay = i
		goto H
	}
	m.StepsLeft = b - 1
	bu = Fn6428(m, c, c, i)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		g = h
		goto b
	}
	aA = 1
	if i&aA != 0 {
		goto I
	}
	p = aA
J:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA != 0 {
		goto K
	}
	O = p
L:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bC == 0 {
		goto M
	}
	P = e
	Q = c
	S = O
	d = P
	f = Q
	R = S
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = -1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = aE + 1
	T = 0
	if j < T {
		U = T
		goto k
	}
	aF = int32(uint32(j) >> 5)
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bD <= aF {
		U = T
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+aF<<2)))
	U = int32(uint32(bF)>>(uint(j)%32)) & 1
k:
	if U == 0 {
		aE = j
		goto O
	}
	m.StepsLeft = b - 1
	bG = Fn6428(m, d, d, j)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		g = h
		goto b
	}
	if j&1 != 0 {
		goto P
	}
	V = R
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bM != 0 {
		goto R
	}
	aI = 0
	if aH == aI {
		q = aI
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	q = bQ
c:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bR != 0 {
		goto S
	}
	aJ = 0
T:
	m.StepsLeft = b - 1
	bU = Fn6435(m, f, f, d, l2)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		g = h
		goto b
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aK
	if q&aJ&2 != 0 {
		goto U
	}
	W = V
V:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(bW == 0) == 0 {
		P = f
		Q = d
		S = W
		d = P
		f = Q
		R = S
		goto N
	}
	r = d
	aL = W
W:
	X = 0
	bX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bX != 1 {
		Y = X
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 1 {
		Y = X
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Y = base.B2i32(b0 == 0)
l:
	if Y != 0 {
		goto X
	}
	aM = X
Y:
	g = aM
	goto b
r:
	ap = 0
	goto s
t:
	aq = 0
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if ar != 0 {
		goto Z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	as = bj - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = as
	D = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	n = *(*int32)(unsafe.Add(a, uint32(bk+as<<2)))
	if uint32(D) <= uint32(n) {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = D - n
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = E - o
	F = 1
	at = (E - F) & 15
	if o&F == 0 {
		H = o
		I = at
		goto n
	}
	G = 1
	au = o - G
	if E&15 != G {
		H = au
		I = at - G
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bm
	H = au
	I = 15
n:
	if D == n+F {
		goto m
	}
	av = H
	J = I
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto ab
	}
	K = J - 1
ac:
	if K != 0 {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bq
	aw = 15
ae:
	ax = av - 2
	if ax != 0 {
		av = ax
		J = aw
		goto aa
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = n
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = ar - 1
	goto e
ab:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bo
	K = 15
	goto ac
ad:
	aw = K - 1
	goto ae
I:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bw != 0 {
		goto af
	}
	aB = 0
ag:
	bz = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[58])))
	p = bz
	goto J
af:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aB = by & 7
	goto ag
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bB != 0 {
		goto ah
	}
	aD = p
ai:
	O = aD
	goto L
ah:
	aD = aC - p
	goto ai
M:
	r = c
	aL = O
	goto W
P:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bI != 0 {
		goto aj
	}
	aG = 0
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[58])))
	V = bL * R
	goto Q
aj:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aG = bK & 7
	goto ak
R:
	if aH == 0 {
		q = -1
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	q = bO ^ -1
	goto c
S:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aJ = bT
	goto T
U:
	W = aK - V
	goto V
X:
	aM = aL
	goto Y
w:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aN != 0 {
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aO = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aO
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b2+aO<<2)))
	if uint32(Z) <= uint32(s) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = Z - s
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aa - t
	ab = 1
	aP = (aa - ab) & 15
	if t&ab == 0 {
		ad = t
		ae = aP
		goto p
	}
	ac = 1
	aQ = t - ac
	if aa&15 != ac {
		ad = aQ
		ae = aP - ac
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b4
	ad = aQ
	ae = 15
p:
	if Z == s+ab {
		goto o
	}
	aR = ad
	af = ae
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto an
	}
	ag = af - 1
ao:
	if ag != 0 {
		goto ap
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b8
	aS = 15
aq:
	aT = aR - 2
	if aT != 0 {
		aR = aT
		af = aS
		goto am
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = s
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aN - 1
	goto f
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b6
	ag = 15
	goto ao
ap:
	aS = ag - 1
	goto aq
}
func Fn6893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, G, b, d, j, e, k, g, l, c, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, h, H, A, B, C, D, f, I, E int32
	var F int32
	_ = I
	i = 0
	G = m.G0
	b = G - 32
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	d = l2 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = 2
	e = l2 << (uint(j) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d ^ e
	k = 1
	g = d << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e ^ g
	l = d ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l ^ e
	c = 28
	n = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>4)&c)))
	o = int32(uint32(l3) >> (uint(k) % 32))
	p = *(*int32)(unsafe.Add(a, uint32(b+o&c)))
	q = 7
	r = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>(uint(q)%32))&c)))
	s = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>10)&c)))
	t = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>13)&c)))
	u = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>16)&c)))
	v = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>19)&c)))
	w = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>22)&c)))
	x = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>25)&c)))
	y = int32(uint32(n)>>26) ^ int32(uint32(p)>>29) ^ int32(uint32(r)>>23) ^ int32(uint32(s)>>20) ^ int32(uint32(t)>>17) ^ int32(uint32(u)>>14) ^ int32(uint32(v)>>11) ^ int32(uint32(w)>>8) ^ int32(uint32(x)>>5)
	z = 12
	h = *(*int32)(unsafe.Add(a, uint32(b|int32(uint32(l3)>>(uint(c)%32))&z)))
	H = *(*int32)(unsafe.Add(a, uint32(b+l3&q<<(uint(j)%32))))
	A = H ^ p<<3 ^ n<<6 ^ r<<9 ^ s<<(uint(z)%32) ^ t<<15 ^ u<<18 ^ v<<21 ^ w<<24 ^ x<<27
	if l2&1073741824 == i {
		C = y ^ int32(uint32(h)>>2)
		D = A ^ h<<30
	} else {
		B = l3 ^ h
		C = int32(uint32(B)>>2) ^ y
		D = B<<30 ^ A
	}
	f = 0
	I = base.B2i32(f <= l2)
	if f <= l2 {
		E = f
	} else {
		E = o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C ^ E
	if f <= l2 {
		F = 0
	} else {
		F = l3 << 31
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D ^ F
	return
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, E, e, t, u, F, v, w, x, G, H, k, l, n int32
	var I, f, g, J, y, z, o, A, h, p, B, K, L, q, C, i int32
	var D, N, O, P, Q, R, S, d, T, U, V, W, X, Y, Z, j int32
	c = 0
	if l2 < c {
		j = c
		goto c
	}
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	s = Fn11707(m, 8, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if s == 0 {
		j = c
		goto c
	}
	e = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 0 {
		goto j
	}
	v = t
k:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w == 0 {
		goto l
	}
	k = v
	l = w
m:
	n = 0
	if base.B2i32(k == n)|base.B2i32(l == n) == n {
		goto n
	}
o:
	if l0 != 0 {
		goto p
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6466(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn6466(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11710(m, e, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		e = r
		goto i
	}
	goto h
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	u = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = u
	goto k
l:
	m.StepsLeft = b - 1
	x = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	k = H
	l = x
	goto m
q:
	if l0 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
f:
	j = e
	goto c
n:
	I = m.G0
	f = I - 16
	m.G0 = f
	if base.B2i32(l2 == 1)|base.B2i32(l2 <= 0) != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 48 {
		d = c
		goto a
	}
	y = 2
	z = l2 - y
	o = g + y
	A = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	h = A & 255
	if 0 <= A {
		goto r
	}
	switch h - 129 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		d = c
	}
a:
	m.G0 = f + 16
	if d != 0 {
		goto q
	}
	goto o
d:
	D = f + 8
	m.StepsLeft = b - 1
	N = Fn6961(m, D, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn6961(m, D, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		d = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R != 0 {
		d = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = i - S
	goto a
r:
	if uint32(z) < uint32(h) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	i = h + o
	goto d
t:
	if uint32(l2) < 4 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	q = K | L<<8
	if uint32(l2-4) < uint32(q) {
		d = c
		goto a
	}
	C = g + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	i = C + q
	goto d
s:
	if z == 0 {
		d = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(l2-3) < uint32(p) {
		d = c
		goto a
	}
	B = g + 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	i = B + p
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		j = 0
		goto c
	}
	goto e
	goto e
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, k, E, l, F, G, H, n, I, J, o, p, K, L int32
	var q, N, c, O, g, P, d, r, Q, R, S, T, U, s, t, V int32
	var W, X, Y, Z, aa, ab, u, v, ac, ad, ae, af, ag, ah, h, w int32
	var ai, aj, ak, al, f, x, y, z, am, an, ao, A, ap, aq, e, ar int32
	var B, i int32
	if l3 != 0 {
		goto k
	}
	j = 0
l:
	if j == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F != 406 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == l {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8546402)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 101, q, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
d:
	m.StepsLeft = b
	return i
k:
	j = l2
	goto l
m:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8491133)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 786690, k, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8546402)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 786689, n, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	goto d
e:
	c = 0
	if l4 != 0 {
		d = l4
		r = c
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	g = Fn6397(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g != 0 {
		d = g
		r = g
		goto f
	}
	B = 0
q:
	i = B
	goto d
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(p == 0)|base.B2i32(o == p) != 0 {
		goto e
	}
	goto p
f:
	if l2 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	S = Fn6435(m, Q, l2, R, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		e = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(U)+144))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	V = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, t, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		e = c
		goto b
	}
g:
	if l3 == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Z = Fn6435(m, X, l3, Y, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		e = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+144))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ac = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, v, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		e = c
		goto b
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	ag = Fn6435(m, ae, 12935240, af, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		e = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = 0
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ai != 1 {
		f = w
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 1 {
		f = w
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = base.B2i32(al == 0)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+144))
	if y == 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(x)+152))
	if z == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, am, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto c
	}
	e = c
b:
	m.StepsLeft = b - 1
	Fn6401(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = e
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	e = 1
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ap = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, A, A, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		e = c
		goto b
	}
	goto c
	goto c
}
func Fn7120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, s, t, aL, bH, aM, aN, bI, aO, z, bJ, aP, u, l, ad, aQ int32
	var c, O, j, P, A, ae, n, aR, aS, af, Q, bK, d, o, v, aT int32
	var bL, ag, B, aU, bM, C, ah, R, ai, aV, S, aW, bN, aj, aX, bO int32
	var ak, aY, aZ, bP, al, a0, bQ, am, an, a1, bR, a2, bS, bT, a3, ao int32
	var p, D, a4, a5, a6, bU, ap, a7, bV, aq, a8, a9, bW, T, ba, bX int32
	var U, V, bb, bc, bd, ar, be, as, bY, bZ, b0, E, w, at, au, av int32
	var aw, bf, bg, F, e, x, k, W, bh, bi, b1, f, q, G, bj, b2 int32
	var ax, H, bk, b3, y, I, ay, X, az, bl, Y, bm, b4, aA, bn, b5 int32
	var aB, bo, bp, b6, aC, bq, b7, aD, aE, br, b8, bs, b9, ca, bt, aF int32
	var r, J, bu, bv, bw, cb, aG, bx, cc, aH, by, bz, cd, Z, bA, ce int32
	var aa, ab, bB, bC, bD, aI, bE, aJ, cf, cg, ch, K, L, bF, ac, aK int32
	var bG, g, h, i int32
	N = 0
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= N {
		z = N
		goto d
	}
	aL = t + s
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aL-1))))
	if bH != 61 {
		z = 0
		goto d
	}
	aM = 1
	if t == aM {
		z = aM
		goto d
	}
	aN = 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aL-aN))))
	if bI == 61 {
		goto s
	}
	aO = 1
t:
	z = aO
d:
	if l4 == 0 {
		g = t
		h = N
		i = N
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if l4 <= 0 {
		goto u
	}
	if bJ&2 != 0 {
		goto v
	}
	aP = 10737616
w:
	u = -1
	l = l1
	ad = l3
	aQ = l4
	c = t
	O = z
	j = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if P < 0 {
		g = c
		h = j
		i = u
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(P+aP))))
	if A == 255 {
		g = c
		h = j
		i = u
		goto a
	}
	if P == 61 {
		goto y
	}
	if O <= 0 {
		goto z
	}
	if A&236 != 224 {
		g = c
		h = j
		i = u
		goto a
	}
	ae = O
A:
	if 2 < ae {
		g = c
		h = j
		i = u
		goto a
	}
	n = ae
B:
	aR = 242
	aS = base.B2i32(A != aR)
	if A == aR {
		F = l
		e = c
		x = n
		k = j
		W = aS
		goto f
	}
	if A&236 != 224 {
		goto C
	}
	af = c
D:
	if af == 64 {
		goto E
	}
	au = l
	av = af
	aw = j
F:
	bf = 1
	bg = aQ - bf
	if bg != 0 {
		l = au
		ad = ad + bf
		aQ = bg
		c = av
		O = n
		j = aw
		goto x
	}
	F = au
	e = av
	x = n
	k = aw
	W = aS
f:
	if e <= 0 {
		ac = e
		aK = k
		goto g
	}
	if e&3 == 0 {
		goto G
	}
	if W == 0 {
		g = e
		h = k
		i = -1
		goto a
	}
	ac = e
	aK = k
g:
	bG = 0
	g = ac
	h = aK
	i = W & (base.B2i32(x == bG) | base.B2i32(ac != bG))
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return i
s:
	aO = aN
	goto t
u:
	F = l1
	e = t
	x = z
	k = 0
	W = 1
	goto f
v:
	aP = 10737488
	goto w
y:
	ae = O + 1
	goto A
z:
	n = 0
	goto B
C:
	if 63 < c {
		g = c
		h = j
		i = u
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(P)
	af = c + 1
	goto D
E:
	Q = 0
	if l0 == Q {
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bK&2 == 0 {
		goto h
	}
	d = 10737488
H:
	o = 64
	v = s
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aT < 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aT+d))))
	if bL != 224 {
		goto i
	}
	ag = 1
	if ag < o {
		o = o - ag
		v = v + ag
		goto I
	}
	w = 0
j:
	at = 0
	if base.B2i32(w < at)|base.B2i32(w == at)&base.B2i32(at < n) != 0 {
		g = Q
		h = j
		i = u
		goto a
	}
	au = l + w
	av = Q
	aw = j + w
	goto F
h:
	d = 10737616
	goto H
b:
	w = E
	goto j
k:
	ah = -1
	if C&3 != 0 {
		E = ah
		goto b
	}
	if C == 0 {
		goto J
	}
	if 5 <= C {
		goto K
	}
	p = l
	D = v
	a4 = 3
L:
	a5 = 255
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if 0 <= a6 {
		goto M
	}
	ap = a5
N:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if 0 <= a7 {
		goto O
	}
	aq = a5
P:
	a8 = 255
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 0 <= a9 {
		goto Q
	}
	T = a8
R:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	if 0 <= ba {
		goto S
	}
	U = a8
T:
	if base.I32_extend8_s(ap|aq|T|U) < 0 {
		E = ah
		goto b
	}
	V = 255
	bb = aq&V<<12 | ap&V<<18
	bc = T << 6 & 16320
	bd = bb | bc
	ar = int32(uint32(bb) >> 16)
	be = 61
	if n == -1 {
		goto U
	}
	as = n
V:
	switch as - 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ar)
	bZ = U | bc
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bZ)
	b0 = int32(uint32(bd) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(b0)
l:
	E = a4 - as
	goto b
i:
	if uint32(o) < 4 {
		goto Y
	}
	B = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l0+72-1+B))))
	if aU < 0 {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aU+d))))
	if bM&236 != 224 {
		goto m
	}
	if 4 < o+B {
		B = B - 1
		goto Z
	}
	E = -1
	goto b
Y:
	C = o
	goto k
aa:
	C = o + B
	goto k
m:
	goto aa
J:
	w = 0
	goto j
K:
	R = 0
	ai = Q
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 255
	S = v + ai
	aW = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 <= aW {
		goto ac
	}
	aj = aV
ad:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(S+1))))
	if 0 <= aX {
		goto ae
	}
	ak = aV
af:
	aY = 255
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(S+2))))
	if 0 <= aZ {
		goto ag
	}
	al = aY
ah:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(S+3))))
	if 0 <= a0 {
		goto ai
	}
	am = aY
aj:
	if base.I32_extend8_s(aj|ak|al|am) < 0 {
		E = ah
		goto b
	}
	an = R + l
	a1 = al << 6
	bR = am | a1
	*(*uint8)(unsafe.Add(a, uint32(an+2))) = uint8(bR)
	a2 = ak << 12
	bS = int32(uint32(a2|a1&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(bS)
	bT = int32(uint32(a2&983040|aj<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bT)
	a3 = R + 3
	ao = ai + 4
	if ao < C-4 {
		R = a3
		ai = ao
		goto ab
	}
	p = a3 + l
	D = v + ao
	a4 = R + 6
	goto L
ac:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aW+d))))
	aj = bN
	goto ad
ae:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aX+d))))
	ak = bO
	goto af
ag:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+aZ))))
	al = bP
	goto ah
ai:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+a0))))
	am = bQ
	goto aj
M:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+d))))
	ap = bU
	goto N
O:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a7+d))))
	aq = bV
	goto P
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+a9))))
	T = bW
	goto R
S:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ba+d))))
	U = bX
	goto T
W:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ar)
	bY = int32(uint32(bd) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bY)
	goto l
X:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ar)
	goto l
U:
	as = base.B2i32(U&V == be) + base.B2i32(T&V == be)
	goto V
G:
	bh = -1
	bi = 0
	if l0 == bi {
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if b1&2 == 0 {
		goto n
	}
	f = 10737488
ak:
	if e <= 0 {
		goto al
	}
	q = e
	G = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if bj < 0 {
		goto o
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+f))))
	if b2 != 224 {
		goto o
	}
	ax = 1
	if ax < q {
		q = q - ax
		G = G + ax
		goto am
	}
	L = 0
p:
	if L < 0 {
		goto an
	}
	bF = 0
	if base.B2i32(x <= bF)|L == bF {
		goto ao
	}
	ac = 0
	aK = L + k
	goto g
n:
	f = 10737616
	goto ak
c:
	L = K
	goto p
e:
	ay = -1
	if y&3 != 0 {
		K = ay
		goto c
	}
	if y == 0 {
		goto ap
	}
	if 5 <= y {
		goto aq
	}
	r = F
	J = I
	bu = 3
ar:
	bv = 255
	bw = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if 0 <= bw {
		goto as
	}
	aG = bv
at:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(J)+1)))
	if 0 <= bx {
		goto au
	}
	aH = bv
av:
	by = 255
	bz = int32(*(*int8)(unsafe.Add(a, uint32(J)+2)))
	if 0 <= bz {
		goto aw
	}
	Z = by
ax:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(J)+3)))
	if 0 <= bA {
		goto ay
	}
	aa = by
az:
	if base.I32_extend8_s(aG|aH|Z|aa) < 0 {
		K = ay
		goto c
	}
	ab = 255
	bB = aH&ab<<12 | aG&ab<<18
	bC = Z << 6 & 16320
	bD = bB | bC
	aI = int32(uint32(bB) >> 16)
	bE = 61
	if x == -1 {
		goto aA
	}
	aJ = x
aB:
	switch aJ - 1 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	cg = aa | bC
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(cg)
	ch = int32(uint32(bD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(ch)
q:
	K = bu - aJ
	goto c
al:
	y = e
	I = s
	goto e
o:
	if uint32(q) < 4 {
		goto aE
	}
	H = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(s+e-1+H))))
	if bk < 0 {
		goto r
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+f))))
	if b3&236 != 224 {
		goto r
	}
	if 4 < q+H {
		H = H - 1
		goto aF
	}
	K = -1
	goto c
aE:
	y = q
	I = G
	goto e
aG:
	y = q + H
	I = G
	goto e
r:
	goto aG
ap:
	L = 0
	goto p
aq:
	X = 0
	az = bi
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 255
	Y = I + az
	bm = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if 0 <= bm {
		goto aI
	}
	aA = bl
aJ:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(Y+1))))
	if 0 <= bn {
		goto aK
	}
	aB = bl
aL:
	bo = 255
	bp = int32(*(*int8)(unsafe.Add(a, uint32(Y+2))))
	if 0 <= bp {
		goto aM
	}
	aC = bo
aN:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(Y+3))))
	if 0 <= bq {
		goto aO
	}
	aD = bo
aP:
	if base.I32_extend8_s(aA|aB|aC|aD) < 0 {
		K = ay
		goto c
	}
	aE = X + F
	br = aC << 6
	b8 = aD | br
	*(*uint8)(unsafe.Add(a, uint32(aE+2))) = uint8(b8)
	bs = aB << 12
	b9 = int32(uint32(bs|br&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aE+1))) = uint8(b9)
	ca = int32(uint32(bs&983040|aA<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(ca)
	bt = X + 3
	aF = az + 4
	if aF < y-4 {
		X = bt
		az = aF
		goto aH
	}
	r = bt + F
	J = I + aF
	bu = X + 6
	goto ar
aI:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+f))))
	aA = b4
	goto aJ
aK:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+f))))
	aB = b5
	goto aL
aM:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bp))))
	aC = b6
	goto aN
aO:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bq))))
	aD = b7
	goto aP
as:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bw+f))))
	aG = cb
	goto at
au:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bx+f))))
	aH = cc
	goto av
aw:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+bz))))
	Z = cd
	goto ax
ay:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bA+f))))
	aa = ce
	goto az
aC:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	cf = int32(uint32(bD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(cf)
	goto q
aD:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	goto q
aA:
	aJ = base.B2i32(aa&ab == bE) + base.B2i32(Z&ab == bE)
	goto aB
an:
	g = 0
	h = k
	i = bh
	goto a
ao:
	g = 0
	h = k
	i = bh
	goto a
}
func Fn7295(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, b, an, ao, ap, x, aq, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, d, T, U, V, W int32
	var X, Y, Z, aa, ab, s, t, e, f, g, ac, ar, ad, as, h, at int32
	var u, au, ae, q, v, av, i, af, aw, w, ax, ay, j, az, aA, ag int32
	var aB, k, ah, aC, ai, aD, aE, l, aF, aG, aH, n, aI, aJ, aj, aK int32
	var o, aL, aM, aN, p, aO, ak, aP, aQ, r, aR, aS, aT, aU, aV int32
	var al, aW, aX, aY int64
	am = m.G0
	b = am - 336
	m.G0 = b
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	an = base.I32_wrap_i64(al) & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+335)))
	ap = ao&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ap)
	x = b + 304
	m.StepsLeft = c - 1
	Fn7279(m, b+144, x)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	z = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y + z
	A = *(*int32)(unsafe.Add(a, uint32(b)+188))
	B = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A + B
	C = *(*int32)(unsafe.Add(a, uint32(b)+192))
	D = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C + D
	E = *(*int32)(unsafe.Add(a, uint32(b)+196))
	F = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + F
	G = *(*int32)(unsafe.Add(a, uint32(b)+200))
	H = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G + H
	I = *(*int32)(unsafe.Add(a, uint32(b)+204))
	J = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I + J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z - y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B - A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D - C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F - E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H - G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J - I
	K = *(*int32)(unsafe.Add(a, uint32(b)+208))
	L = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K + L
	N = *(*int32)(unsafe.Add(a, uint32(b)+212))
	O = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P + Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+220))
	S = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R + S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L - K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O - N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q - P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S - R
	m.StepsLeft = c - 1
	Fn7286(m, b, b+48)
	a = m.M
	c = m.StepsLeft
	d = b + 96
	m.StepsLeft = c - 1
	Fn7284(m, d, d, b)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+36))
	t = 19
	e = 25
	f = 26
	g = ((T+(U+(V+(W+(X+(Y+(Z+(aa+(ab+(s*t+16777216)>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+s)>>(uint(e)%32)*t + ab
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	ac = 16
	ar = int32(uint32(g) >> (uint(ac) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ar)
	ad = 8
	as = int32(uint32(g) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	h = aa + g>>(uint(f)%32)
	at = int32(uint32(h) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(at)
	u = 6
	au = int32(uint32(h) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(au)
	ae = 24
	q = 3
	v = 2
	av = int32(uint32(g)>>(uint(ae)%32))&q | h<<(uint(v)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(av)
	i = Z + h>>(uint(e)%32)
	af = 13
	aw = int32(uint32(i) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aw)
	w = 5
	ax = int32(uint32(i) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ax)
	ay = i<<(uint(q)%32) | int32(uint32(h&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(ay)
	j = Y + i>>(uint(f)%32)
	az = int32(uint32(j) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(az)
	aA = int32(uint32(j) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aA)
	ag = 21
	aB = j<<(uint(w)%32) | int32(uint32(i&65011712)>>(uint(ag)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aB)
	k = X + j>>(uint(e)%32)
	ah = 18
	aC = int32(uint32(k) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aC)
	ai = 10
	aD = int32(uint32(k) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aD)
	aE = int32(uint32(k) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aE)
	l = W + k>>(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(l)
	aF = k<<(uint(u)%32) | int32(uint32(j&33030144)>>(uint(t)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aF)
	aG = int32(uint32(l) >> (uint(ac) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aG)
	aH = int32(uint32(l) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aH)
	n = V + l>>(uint(e)%32)
	aI = int32(uint32(n) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aI)
	aJ = int32(uint32(n) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aJ)
	aj = 1
	aK = int32(uint32(l)>>(uint(ae)%32))&aj | n<<(uint(aj)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aK)
	o = U + n>>(uint(f)%32)
	aL = int32(uint32(o) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aL)
	aM = int32(uint32(o) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aM)
	aN = o<<(uint(q)%32) | int32(uint32(n&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aN)
	p = T + o>>(uint(e)%32)
	aO = int32(uint32(p) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aO)
	ak = 4
	aP = int32(uint32(p) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aP)
	aQ = p<<(uint(ak)%32) | int32(uint32(o&31457280)>>(uint(ag)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aQ)
	r = s + p>>(uint(f)%32)
	aR = int32(uint32(r) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aR)
	aS = int32(uint32(r) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aS)
	aT = int32(uint32(r&33292288) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aT)
	aU = r<<(uint(u)%32) | int32(uint32(p&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aU)
	m.StepsLeft = c - 1
	Fn6378(m, x, 32)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		m.G0 = b + 336
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn7332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, S, o, T, z, U, V, W, e, p, A, B, q, r, f int32
	var s, t, i, X, C, D, j, u, k, l, v, E, F, w, Y, x int32
	var Z, aa, G, H, h, I, ab, y, J, ac, K, ad, ae, af, L, N int32
	var O, ag, ah, P, ai, n, Q, R, aj, g, ak int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		g = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		g = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if S == 0 {
		g = d
		goto a
	}
	o = l2 - 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T & -16
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z <= 0 {
		goto e
	}
	if l2 < 2 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = l1 + e
	A = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+(V+W)-A))))
	*(*uint8)(unsafe.Add(a, uint32(p-A))) = uint8(B)
	q = base.B2i32(B == 10)
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q|base.B2i32(r <= e) != 0 {
		f = e
		s = r
		t = q
		i = p
		goto b
	}
	if e < o {
		e = e + 1
		goto g
	}
	f = e
	s = r
	t = q
	i = p
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s - f
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = X + f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if t != 0 {
		goto c
	}
	D = o - f
	if D == 0 {
		goto c
	}
	j = i
	u = C
	k = f
	l = D
h:
	v = 0
	E = u + l
	if 2147479552 < uint32(E+1) {
		g = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = (E + 4096) & 2147479552
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(Y) < uint32(w) {
		goto i
	}
	G = u
	H = F
j:
	if l <= 0 {
		goto k
	}
	h = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = j + h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = h + (G + H)
	m.StepsLeft = b - 1
	J = Fn6293(m, ab, y, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	if J <= 0 {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah + P
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	n = h + P
	if base.B2i32(ai != 10)&base.B2i32(n < l) != 0 {
		h = n
		goto l
	}
	Q = j + n
	R = n + k
n:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aj)
	g = R
a:
	m.StepsLeft = b
	return g
c:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ak)
	m.StepsLeft = b
	return f
e:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = l1
	u = U
	k = d
	l = o
	goto h
f:
	f = d
	s = z
	t = d
	i = l1
	goto b
i:
	m.StepsLeft = b - 1
	x = Fn11709(m, F, w, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if x == 0 {
		g = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = aa
	H = x
	goto j
d:
	m.StepsLeft = b
	return 0
k:
	Q = j
	R = k
	goto n
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(K)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae | af&15
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(L)
	N = h + k
	if L < N {
		goto o
	}
	O = J
p:
	m.StepsLeft = b
	return O
o:
	O = N
	goto p
}
func Fn7337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, D, c, E, n, F, o, G, j, H, p, I, q, J, K, L int32
	var N, r, O, P, k, Q, R, S, s, f, d, T, U, V, W, X int32
	var g, h, Y, Z, aa, ab, ac, t, ad, u, v, w, x, y, z, A int32
	var B, ae, i, af, ag, ah, C, ai, aj, ak, al, e int32
	_, _ = ai, ak
	l = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	if l1 == l {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto c
	}
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(b, uint32(j)))
	p = H
g:
	if p != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, q, 8548373)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 60, 102, 8830360, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, n, 8548373)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 60, 786690, o, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		e = n
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	L = Fn11696(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	O = Fn6299(m, l1, 133, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto i
	}
	s = l1
	f = l
j:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l0
	d = l0 + 28
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d)+12)))
	U = T | 1
	*(*uint8)(unsafe.Add(b, uint32(d)+12)) = uint8(U)
	m.StepsLeft = a - 1
	V = Fn7338(m, 0, c+28)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+44)))
	if X&2 != 0 {
		i = V
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Y = Fn11696(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != L {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8548373)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	u = 8986334
n:
	*(*int32)(unsafe.Add(b, uint32(c+20))) = u
	if h != 0 {
		goto o
	}
	v = 8986334
p:
	*(*int32)(unsafe.Add(b, uint32(c+16))) = v
	w = 0
	x = base.B2i32(g == w) | base.B2i32(h == w)
	if x != 0 {
		goto q
	}
	y = 8945273
r:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	if g != 0 {
		goto s
	}
	z = 8986334
t:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = z
	if g != 0 {
		goto u
	}
	A = 8986334
v:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if x != 0 {
		goto w
	}
	B = 8945671
x:
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	m.StepsLeft = a - 1
	Fn11704(m, 60, 524556, 8501942, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = t
d:
	af = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Fn11712(m, af, ag, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = C
	if f == C {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn6307(m, f)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6285(m, f)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = i
	goto b
f:
	p = -1
	goto g
i:
	m.StepsLeft = a - 1
	k = Fn6284(m, 12978480)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	R = Fn6306(m, k, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = R
	f = k
	goto j
y:
	e = 0
	goto b
k:
	m.StepsLeft = a - 1
	aa = Fn11695(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		i = 0
		goto d
	}
	goto l
m:
	u = h
	goto n
o:
	v = 8944403
	goto p
q:
	y = 8986334
	goto r
s:
	z = g
	goto t
u:
	A = 8944461
	goto v
w:
	B = 8986334
	goto x
}
func Fn7377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, z, c, j, A, k, B, l, C, D, d, E, F, n, G, o int32
	var H, I, p, J, K, L, N, q, O, P, r, s, Q, R, S, T int32
	var U, V, W, g, X, Y, Z, aa, t, ab, u, ac, e, ad, ae, v int32
	var af, ag, w, ah, x, ai, aj, ak, y, al, f, am, h int32
	i = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	j = i
g:
	if j == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if D != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if P != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8448978)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 111, u, u)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = t
b:
	m.StepsLeft = a - 1
	Fn6609(m, f, 12978564)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
f:
	j = l0
	goto g
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8448978)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, l, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		h = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8448978)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 124, y, y)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = d
	goto b
d:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6609(m, ad, 12978564)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = v + 1
	if base.B2i32(0 < v) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if x != 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = l1
	h = 1
	goto c
i:
	m.StepsLeft = a - 1
	d = Fn6557(m, 12978564)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(b, uint32(I)+24))
	if p == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	J = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		e = d
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8448978)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 126, q, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = d
	goto b
o:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, n, 8448978)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = n
	goto b
j:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	m.StepsLeft = a - 1
	s = Fn7197(m, l1, 134, 8798859, 8551622)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn7174(m, s, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto p
	}
	g = i
q:
	m.StepsLeft = a - 1
	Fn7187(m, s)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11710(m, Y, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto d
	}
	goto k
p:
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = T
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	V = Fn6630(m, 0, c+4, U, 12978564)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
	goto q
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8448978)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786691, w, w)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = e
	goto b
n:
	m.StepsLeft = a - 1
	Fn8196(m, x)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7510(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, ay, J, az, K, k, e, c, L, aA, N, o, v, aB, aC int32
	var aD, l, d, w, t, aE, aF, aG, n, aH, O, P, aI, aJ, p, u int32
	var aK, Q, R, aL, aM, x, j, aN, S, y, aO, T, U, V, W, aP int32
	var X, z, aQ, Y, Z, aa, ab, aR, ac, A, aS, ad, ae, af, ag, ah int32
	var aT, i, aU, aV, aW, aX, B, aY, aZ, ai, a0, q, a1, a2, a3, aj int32
	var a4, a5, ak, C, a6, al, am, an, ao, a7, ap, D, E, F, a8, a9 int32
	var ba, r, bb, aq, ar, as, bc, at, G, bd, au, av, aw, ax, f, g int32
	var h, be, bf, H int32
	s = 0
	I = 1
	if l0 == s {
		H = I
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ay {
	case 0:
		H = I
		goto c
	case 1:
		goto l
	default:
	}
m:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return H
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	K = az
o:
	if K == 0 {
		goto m
	}
	k = s
	e = s
	c = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aA
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N-1 <= k {
		goto s
	}
	v = 0
	if base.B2i32(o == v)|base.B2i32(k < v) != 0 {
		l = v
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB <= k {
		l = 0
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+k<<2)))
	l = aD
d:
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = k + 1
	if base.B2i32(w == d)|base.B2i32(t < d) != 0 {
		n = d
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE <= t {
		n = 0
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+t<<2)))
	n = aG
e:
	if l == 0 {
		f = e
		g = d
		h = c
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aH {
	case 0:
		goto t
	case 1:
		goto u
	default:
		f = e
		g = d
		h = c
	}
b:
	m.StepsLeft = b - 1
	Fn6388(m, h)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6468(m, f)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = g
	goto c
n:
	K = -1
	goto o
s:
	if o == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = a7
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = ap - 1
	F = 0
	if base.B2i32(D == F)|base.B2i32(E < F) != 0 {
		r = F
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a8 <= E {
		r = 0
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+E<<2)))
	r = ba
f:
	if r == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if bb != 1 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = 256
	G = bc & at
	bd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if G != bd&at {
		goto x
	}
	m.StepsLeft = b - 1
	av = Fn6392(m, ar, as)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto y
	}
	aw = av
z:
	ax = aw
A:
	if 0 < ax {
		f = e
		g = 0
		h = c
		goto b
	}
g:
	f = e
	g = 1
	h = c
	goto b
q:
	N = -1
	goto r
h:
	if n == 0 {
		f = e
		g = d
		h = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aK {
	case 0:
		goto B
	case 1:
		goto C
	default:
		f = e
		g = d
		h = c
		goto b
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	p = aJ
	u = aI
	goto h
t:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = O
	u = O
	goto h
i:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = 256
	y = aN & S
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y != aO&S {
		goto D
	}
	m.StepsLeft = b - 1
	U = Fn6392(m, p, j)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto E
	}
	V = U
F:
	W = V
G:
	if 0 <= W {
		f = e
		g = d
		h = c
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = 256
	z = aP & X
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if z != aQ&X {
		goto H
	}
	m.StepsLeft = b - 1
	Z = Fn6392(m, p, u)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto I
	}
	aa = Z
J:
	ab = aa
K:
	if 0 < ab {
		f = e
		g = d
		h = c
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = 256
	A = aR & ac
	aS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != aS&ac {
		goto L
	}
	m.StepsLeft = b - 1
	ae = Fn6392(m, j, x)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto M
	}
	af = ae
N:
	ag = af
O:
	if 0 < ag {
		f = e
		g = d
		h = c
		goto b
	}
	if e != 0 {
		i = e
		goto j
	}
	m.StepsLeft = b - 1
	ah = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ah != 0 {
		i = ah
		goto j
	}
	B = 0
k:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8602614)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = b - 1
	Fn11704(m, 34, 524291, ai, ai)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = B
	g = d
	h = c
	goto b
C:
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	x = aL
	j = aM
	goto i
B:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = Q
	j = Q
	goto i
D:
	if y != 0 {
		goto P
	}
	T = 1
Q:
	W = T
	goto G
P:
	T = -1
	goto Q
E:
	V = 0 - U
	goto F
H:
	if z != 0 {
		goto R
	}
	Y = 1
S:
	ab = Y
	goto K
R:
	Y = -1
	goto S
I:
	aa = 0 - Z
	goto J
L:
	if A != 0 {
		goto T
	}
	ad = 1
U:
	ag = ad
	goto O
T:
	ad = -1
	goto U
M:
	af = 0 - ae
	goto N
V:
	m.StepsLeft = b - 1
	q = Fn6596(m, i, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if q == 0 {
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ak = 256
	C = a5 & ak
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C != a6&ak {
		goto X
	}
	m.StepsLeft = b - 1
	am = Fn6392(m, q, j)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto Y
	}
	an = am
Z:
	ao = an
aa:
	if ao < 0 {
		k = t
		e = i
		c = q
		goto p
	}
	f = i
	g = d
	h = q
	goto b
j:
	m.StepsLeft = b - 1
	aU = Fn6597(m, u, i)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		B = i
		goto k
	}
	m.StepsLeft = b - 1
	aW = Fn6447(m, i, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto V
	}
	B = i
	goto k
a:
	m.StepsLeft = b
	return 0
W:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8602614)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11704(m, 34, 524301, aj, aj)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = i
	g = d
	h = c
	goto b
X:
	if C != 0 {
		goto ab
	}
	al = 1
ac:
	ao = al
	goto aa
ab:
	al = -1
	goto ac
Y:
	an = 0 - am
	goto Z
v:
	ap = -1
	goto w
x:
	if G != 0 {
		goto ad
	}
	au = 1
ae:
	ax = au
	goto A
ad:
	au = -1
	goto ae
y:
	aw = 0 - av
	goto z
}
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, c, d, N, O, t, P, u, Q, R, S, T, k, l, U int32
	var n, V, W, X, o, h, v, w, Y, x, j, p, q, Z, aa, ab int32
	var i, ac, r, s, ad, ae, y, af, ag, ah, ai, z, A, B, aj, C int32
	var g, D, E, F, G, H, I, J, ak, K, al, f int32
	e = 0
	L = m.G0
	c = L - 384
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == e {
		f = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+76))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O == 1) == 0 {
		f = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = P
k:
	if u == 0 {
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = l1
	switch l1 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		h = e
	}
c:
	if h != 0 {
		goto p
	}
	v = 0
q:
	if v != 0 {
		g = h
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y
s:
	if 0 < x {
		goto t
	}
u:
	if h == 0 {
		f = e
		goto a
	}
	g = h
d:
	D = 1
	if l3 == 0 {
		f = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	switch E - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		K = E
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = al
	f = D
a:
	m.G0 = c + 384
	m.StepsLeft = b
	return f
j:
	u = 1
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+76))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(R == 1) == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6238(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto m
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	l = Fn6230(m, k, c+376, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l == -1 {
		h = e
		goto c
	}
	n = 0
	if base.B2i32(k == n)|base.B2i32(l < n) != 0 {
		o = n
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V <= l {
		o = 0
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+l<<2)))
	o = X
f:
	h = o
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = c + 8
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = c + 152
	goto e
p:
	v = base.B2i32(l1 != 2)
	goto q
r:
	x = -1
	goto s
t:
	j = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(j < q) != 0 {
		i = q
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z <= j {
		i = 0
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+j<<2)))
	i = ab
g:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ac != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	y = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if y == 0 {
		goto A
	}
	if s == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	af = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, c, ae, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	z = af
D:
	if z != 0 {
		g = c
		goto d
	}
h:
	A = j + 1
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj
F:
	if A < C {
		j = A
		goto y
	}
	goto u
z:
	f = -1
	goto a
B:
	m.StepsLeft = b - 1
	ah = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	z = ah
	goto D
A:
	if s != 0 {
		goto C
	}
	goto h
E:
	C = -1
	goto F
i:
	if J == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	K = ak
	goto x
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+68))
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = I + 1
	J = base.B2i32(0 < I)
	goto i
v:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+112))
	*(*int32)(unsafe.Add(a, uint32(F)+112)) = G + 1
	J = base.B2i32(0 < G)
	goto i
G:
	f = -1
	goto a
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, w, x, h, y, z, A, B, i, C, D, e, j, E, F int32
	var G, H, I, k, l, J, K, L, N, O, P, n, Q, R, S, f int32
	var o, T, U, p, V, W, X, g, Y, Z, q, aa, r, ab, ac, ad int32
	var ae, s, af, ag, ah, t, ai, u, aj, c int32
	_, _ = E, R
	v = m.G0
	d = v - 16
	m.G0 = d
	if l0 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if z != 512 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if D != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8429960)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 150, p, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8429960)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 150, h, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = -2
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
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8429960)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 151, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = -1
	goto b
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	E = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+28))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l1 != 0 {
		goto i
	}
	k = 0
j:
	m.StepsLeft = a - 1
	l = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, H, l1, l2, k, l3, l4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < l {
		goto c
	}
	m.StepsLeft = a - 1
	K = Fn6282(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8429960)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j != 0 {
		goto k
	}
	n = 8986334
l:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(d))) = P
	m.StepsLeft = a - 1
	Fn11704(m, 6, 232, 8503058, d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	R = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = l
	goto b
i:
	I = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = I
	goto j
k:
	n = j
	goto l
m:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if W&2 != 0 {
		goto n
	}
	s = o
o:
	m.StepsLeft = a - 1
	af = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto b
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+80))
	if o != 0 {
		goto m
	}
	goto h
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8429960)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 155, u, u)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = t
	goto b
n:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	g = Fn8218(m, X)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(ac) < uint32(g) {
		goto p
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+80))
	s = ae
	goto o
q:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, q, 8429960)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 163, r, r)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = q
	goto b
r:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	c = 1
	goto b
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, w, x, h, y, z, A, B, i, C, D, e, j, E, F int32
	var G, H, I, k, l, J, K, L, N, O, P, n, Q, R, S, f int32
	var o, T, U, p, V, W, X, g, Y, Z, q, aa, r, ab, ac, ad int32
	var ae, s, af, ag, ah, t, ai, u, aj, c int32
	_, _ = E, R
	v = m.G0
	d = v - 16
	m.G0 = d
	if l0 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if z != 1024 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if D != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430298)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 150, p, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430298)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 150, h, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = -2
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
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430298)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 151, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = -1
	goto b
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	E = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+36))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l1 != 0 {
		goto i
	}
	k = 0
j:
	m.StepsLeft = a - 1
	l = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, H, l1, l2, k, l3, l4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < l {
		goto c
	}
	m.StepsLeft = a - 1
	K = Fn6282(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430298)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j != 0 {
		goto k
	}
	n = 8986334
l:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(d))) = P
	m.StepsLeft = a - 1
	Fn11704(m, 6, 232, 8503072, d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	R = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = l
	goto b
i:
	I = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = I
	goto j
k:
	n = j
	goto l
m:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if W&2 != 0 {
		goto n
	}
	s = o
o:
	m.StepsLeft = a - 1
	af = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto b
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+88))
	if o != 0 {
		goto m
	}
	goto h
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8430298)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 155, u, u)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = t
	goto b
n:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	g = Fn8218(m, X)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(ac) < uint32(g) {
		goto p
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+88))
	s = ae
	goto o
q:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, q, 8430298)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 163, r, r)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = q
	goto b
r:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	c = 1
	goto b
}
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, j, B, k, C, l, D, d, E, F, n, G, o, H int32
	var f, I, J, p, K, q, L, r, N, O, P, s, Q, t, R, S int32
	var T, U, V, W, X, Y, Z, aa, e, ab, ac, ad, u, ae, v, af int32
	var w, ag, ah, x, ai, aj, y, ak, al, g, am, h, i, an int32
	var ao, ap, aq, ar, as, at, au int64
	z = m.G0
	c = z - 96
	m.G0 = c
	if l0 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = A
g:
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	d = Fn6626(m, 12997716, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	f = Fn8541(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f < 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	N = Fn6593(m, c+32, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, s, 8410613)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 123, t, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = s
c:
	if f == 0 {
		h = d
		i = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn6378(m, c+32, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = d
	i = g
b:
	m.StepsLeft = a - 1
	Fn6609(m, h, 12997716)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return i
f:
	j = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8410613)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 131, l, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		h = k
		i = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, n, 8410613)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 114, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = n
	i = 0
	goto b
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, p, 8410613)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 130, q, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = d
	i = p
	goto b
e:
	S = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	T = Fn6593(m, c+8, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	W = Fn6593(m, c+16, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Z = Fn6593(m, c+24, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	e = 0
	ap = *(*int64)(unsafe.Add(b, uint32(c)+8))
	aq = *(*int64)(unsafe.Add(b, uint32(c)+16))
	ar = *(*int64)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	ab = Fn7976(m, e, e, e, e, ap, aq, ar, e, e, l7, l8)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, u, 8410613)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 171, v, v)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = u
	goto c
k:
	ao = *(*int64)(unsafe.Add(b, uint32(c)+32))
	if ao == base.I64_extend_i32_u(f) {
		goto e
	}
	goto l
m:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	ag = *(*int32)(unsafe.Add(b, uint32(w)+8))
	ah = *(*int32)(unsafe.Add(b, uint32(w)))
	as = *(*int64)(unsafe.Add(b, uint32(c)+8))
	at = *(*int64)(unsafe.Add(b, uint32(c)+16))
	au = *(*int64)(unsafe.Add(b, uint32(c)+24))
	x = c + 32
	m.StepsLeft = a - 1
	ai = Fn7976(m, l1, l2, ag, ah, as, at, au, x, f, l7, l8)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		g = e
		goto c
	}
	y = 0
	m.StepsLeft = a - 1
	ak = Fn8507(m, l0, y, x, y, l6)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = ak
	goto c
}
func Fn8009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, an, c, D, n, E, ao, F, G, o, ap, aq, ar, H, h, I int32
	var as, at, au, av, p, aw, ax, ay, az, J, q, K, aA, L, N, r int32
	var aB, aC, aD, aE, O, P, s, Q, aF, R, S, t, aG, aH, T, U int32
	var V, u, W, aI, X, Y, g, f, aJ, v, aK, aL, aM, Z, aN, aa int32
	var aO, ab, i, j, w, aP, x, aQ, ac, ad, aR, ae, k, y, aS, z int32
	var aT, af, ag, aU, ah, l, A, aV, B, aW, ai, aj, aX, ak, C, al int32
	var am, aY, aZ, a0, a1, d int32
	e = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto d
	}
	n = l1
	E = D
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ao = Fn17663(m, 8629989, E)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto m
	}
	F = n + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		n = F
		E = G
		goto l
	}
d:
	o = 0
n:
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn6674(m, o, c+12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		d = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < uint32(H) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if h == 0 {
		d = e
		goto a
	}
	I = 0
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as != 1 {
		p = I
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 1 {
		p = I
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = base.B2i32(av == 0)
e:
	if p != 0 {
		goto c
	}
	if H == 1 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay & -4097
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = az + 1
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto f
	}
	q = l1
	K = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aA = Fn17663(m, 8758699, K)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto q
	}
	L = q + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		q = L
		K = N
		goto p
	}
f:
	r = 0
r:
	if r != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto g
	}
	s = l1
	Q = P
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn17663(m, 8456665, Q)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto v
	}
	R = s + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		s = R
		Q = S
		goto u
	}
g:
	t = 0
w:
	if t != 0 {
		goto x
	}
y:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto h
	}
	u = l1
	W = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aI = Fn17663(m, 8605758, W)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto A
	}
	X = u + 20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		u = X
		W = Y
		goto z
	}
h:
	g = 0
B:
	if g == 0 {
		d = 1
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch aJ - 4 {
	case 0:
		goto C
	default:
		d = f
	case 2:
		goto D
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
m:
	o = n
	goto n
b:
	m.StepsLeft = b
	return 0
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw | 4096
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ax + 1
	goto c
q:
	r = q
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b - 1
	aB = Fn6674(m, r, c+12)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		d = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aE != 0 {
		goto E
	}
	O = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD&-3 | O
	goto t
E:
	O = 0
	goto F
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY & -24577
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0 | am
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = a1 + 1
	d = 1
	goto a
j:
	j = i
	w = 8443218
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	x = Fn6252(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	ac = Fn6252(m, aQ)
	a = m.M
	b = m.StepsLeft
	if x != ac {
		ae = ac
		goto H
	}
	ad = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aR != 0 {
		j = j + ad
		w = w + ad
		goto G
	}
	ae = x
H:
	if x-ae == 0 {
		C = 12998816
		goto k
	}
	k = i
	y = 8736322
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	z = Fn6252(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	m.StepsLeft = b - 1
	af = Fn6252(m, aT)
	a = m.M
	b = m.StepsLeft
	if z != af {
		ah = af
		goto J
	}
	ag = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aU != 0 {
		k = k + ag
		y = y + ag
		goto I
	}
	ah = z
J:
	if z-ah == 0 {
		C = 12998824
		goto k
	}
	l = i
	A = 8422827
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	B = Fn6252(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	m.StepsLeft = b - 1
	ai = Fn6252(m, aW)
	a = m.M
	b = m.StepsLeft
	if B != ai {
		ak = ai
		goto L
	}
	aj = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aX != 0 {
		l = l + aj
		A = A + aj
		goto K
	}
	ak = B
L:
	if B-ak != 0 {
		d = f
		goto a
	}
	C = 12998832
k:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if al == -1 {
		d = f
		goto a
	}
	am = al
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 0 {
		i = ab
		goto j
	}
	am = 0
	goto i
N:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, Z, 8765883)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aa = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 104, aa, aa)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	d = Z
	goto a
v:
	t = s
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn8010(m, t, c+12)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U != 0 {
		goto O
	}
P:
	goto y
O:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = T
	goto P
A:
	g = u
	goto B
D:
	m.StepsLeft = b - 1
	aK = Fn6700(m, g, c+12)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto M
	}
	d = f
	goto a
C:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if v == 0 {
		d = f
		goto a
	}
	i = v
	goto j
}
func Fn8198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, i, z, A, d, B, j, k, l, n, o, e, g, p, C int32
	var D, c, E, F, q, r, G, H, I, J, s, t, K, L, N, O int32
	var u, v, P, Q, R, S, w, x, T, U, V, W, h int32
	y = m.G0
	f = y - 16
	m.G0 = f
	m.StepsLeft = b - 1
	i = Fn8798(m, f+12, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if i != 0 {
		goto g
	}
	d = 0
h:
	if l2 == 0 {
		e = l1
		goto b
	}
	B = base.B2i32(d == 408)
	if B|base.B2i32(d == 1172) == 0 {
		e = l1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j == 0 {
		e = l1
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if d == 408 {
		goto i
	}
j:
	if k != 1172 {
		goto k
	}
	n = l1
l:
	if d == 1172 {
		goto m
	}
	o = l1
n:
	e = o
b:
	g = 0
	if l0 == g {
		h = g
		goto d
	}
	p = 0
	m.StepsLeft = b - 1
	C = Fn8187(m, l0, e, p, -1, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C == 0 {
		h = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= 407 {
		goto o
	}
	if c == 408 {
		goto p
	}
	if c == 1172 {
		goto a
	}
	if c != 912 {
		goto e
	}
q:
	if l2 != 0 {
		goto r
	}
	r = 0
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	H = r | G&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(H)
a:
	h = base.B2i32(l2 != 0)
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	d = A
	goto h
i:
	l = 1172
	if k == l {
		e = l
		goto b
	}
	goto j
k:
	n = 408
	goto l
m:
	o = n
	goto n
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	W = V & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(W)
	goto a
t:
	if l2 != 0 {
		goto u
	}
	x = 0
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	U = x | T&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(U)
	goto a
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	Q = v | P&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(Q)
	goto a
w:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if N != 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	u = base.B2i32(O != 12978404)
y:
	v = base.B2i32(u != 0)
	goto f
p:
	if l2 != 0 {
		goto z
	}
	t = 0
A:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	L = t | K&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(L)
	goto a
o:
	if c == 6 {
		goto q
	}
	if c == 28 {
		goto t
	}
	if c != 116 {
		goto e
	}
	if l2 != 0 {
		goto w
	}
	v = 0
	goto f
r:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if E != 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = base.B2i32(F != 13009372)
C:
	r = base.B2i32(q != 0)
	goto s
B:
	q = 1
	goto C
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I != 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = base.B2i32(J != 12998872)
E:
	t = base.B2i32(s != 0)
	goto A
D:
	s = 1
	goto E
x:
	u = 1
	goto y
u:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if R != 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	w = base.B2i32(S != 12978360)
G:
	x = base.B2i32(w != 0)
	goto v
F:
	w = 1
	goto G
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bu, X, bv, bw, bx, by, Y, bz, bA, bB, Z, bC, bD, c, bE, bF int32
	var h, bG, f, bH, bI, aa, bJ, bK, ab, bL, bM, bN, ac, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, ad, ae, b9, af, ca, ag, cb, ah, cc, ai, cd, aj, ce, ak int32
	var cf, al, cg, am, ch, an, ci, ao, cj, ap, ck, aq, cl, ar, cm, as int32
	var cn, at, co, au, cp, av, cq, cr, aw, ax, G, ay, d, H, cs, az int32
	var ct, cu, aA, cv, aB, cw, aC, aD, cx, aE, I, cy, i, J, j, K int32
	var aF, L, aG, cz, cA, N, O, aH, P, cB, cC, Q, cD, cE, aI, aJ int32
	var cF int32
	var aK, R, S, k, aL, aM, l, aN, aO, n, aP, aQ, o, aR, aS, p int64
	var aT, aU, q, aV, aW, r, aX, aY, s, aZ, a0, t, a1, a2, u, a3 int64
	var a4, v, a5, a6, w, a7, a8, x, a9, ba, y, bb, bc, z, bd, be int64
	var A, bf, bg, B, bh, bi, T, bj, e, U, g, bk, bl, bm, C, V int64
	var bn, bo, bp, D, bq, E, br, bs, F, bt, W, cG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co
	_, _, _ = cp, cq, cr
	bu = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	X = *(*int32)(unsafe.Add(b, uint32(bu)+32))
	if X != 0 {
		goto i
	}
	if 10001 <= l1 {
		goto j
	}
	if l1 <= 511 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	c = Fn6397(m, bD)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6402(m, c)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6404(m, c)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn6404(m, c)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if bI == 0 {
		goto l
	}
m:
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if bK == 0 {
		goto n
	}
o:
	if l2 <= 1 {
		goto p
	}
	switch l2 - 2 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	}
	m.StepsLeft = a - 1
	bX = Fn6475(m, h, 12)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	bZ = Fn6475(m, f, 11)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto b
	}
e:
	b1 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	b2 = Fn7211(m, b1, l1, 1, h, f, l3, c)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b4 = Fn7210(m, l3, 3, 0)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	b7 = Fn6475(m, b6, l2)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto b
	}
	if l1 <= 6143 {
		goto s
	}
	if l1 <= 8191 {
		goto t
	}
	if l1 == 8192 {
		goto u
	}
	if l1 != 15360 {
		goto d
	}
	d = 256
c:
	H = 1
	cs = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = cs + H
	az = d&65535<<(uint(H)%32) + 24
	ct = base.I32_rem_u_s(az, int32(25))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = az - ct
	aC = H
v:
	if c != 0 {
		goto w
	}
f:
	m.StepsLeft = a - 1
	Fn6401(m, c)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a
	return aC
i:
	m.StepsLeft = a - 1
	bv = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw == 0 {
		m.StepsLeft = a
		return bv
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8481774)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 103, Y, Y)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8481774)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 126, Z, Z)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, aA, 8481774)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aB = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 524291, aB, aB)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aC = aA
	goto v
l:
	m.StepsLeft = a - 1
	aa = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = aa
	if aa == 0 {
		goto b
	}
	goto m
n:
	m.StepsLeft = a - 1
	ab = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = ab
	if ab == 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8481774)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 101, ac, ac)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = a - 1
	bT = Fn6475(m, h, 60)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	bV = Fn6475(m, f, 59)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto e
	}
	goto b
q:
	m.StepsLeft = a - 1
	bP = Fn6475(m, h, 24)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	bR = Fn6475(m, f, 23)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto b
	}
	goto e
d:
	if 687736 < l1 {
		goto x
	}
	if l1 < 8 {
		goto y
	}
	aK = base.I64_extend_i32_u(l1) * 181704
	R = aK
	ad = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = ad + 262144
	S = int64(uint64(R) >> 1)
	if 1048575 < uint64(R) {
		R = S
		ad = ae
		goto z
	}
	k = S * S
	b9 = base.B2i32(137438953471 < uint64(k))
	if 137438953471 < uint64(k) {
		goto A
	}
	af = 0
B:
	if 137438953471 < uint64(k) {
		goto C
	}
	aL = 18
D:
	aM = int64(uint64(k) >> (uint(aL) % 64))
	l = aM * aM
	ca = base.B2i32(137438953471 < uint64(l))
	if 137438953471 < uint64(l) {
		goto E
	}
	ag = 0
F:
	if 137438953471 < uint64(l) {
		goto G
	}
	aN = 18
H:
	aO = int64(uint64(l) >> (uint(aN) % 64))
	n = aO * aO
	cb = base.B2i32(137438953471 < uint64(n))
	if 137438953471 < uint64(n) {
		goto I
	}
	ah = 0
J:
	if 137438953471 < uint64(n) {
		goto K
	}
	aP = 18
L:
	aQ = int64(uint64(n) >> (uint(aP) % 64))
	o = aQ * aQ
	cc = base.B2i32(137438953471 < uint64(o))
	if 137438953471 < uint64(o) {
		goto M
	}
	ai = 0
N:
	if 137438953471 < uint64(o) {
		goto O
	}
	aR = 18
P:
	aS = int64(uint64(o) >> (uint(aR) % 64))
	p = aS * aS
	cd = base.B2i32(137438953471 < uint64(p))
	if 137438953471 < uint64(p) {
		goto Q
	}
	aj = 0
R:
	if 137438953471 < uint64(p) {
		goto S
	}
	aT = 18
T:
	aU = int64(uint64(p) >> (uint(aT) % 64))
	q = aU * aU
	ce = base.B2i32(137438953471 < uint64(q))
	if 137438953471 < uint64(q) {
		goto U
	}
	ak = 0
V:
	if 137438953471 < uint64(q) {
		goto W
	}
	aV = 18
X:
	aW = int64(uint64(q) >> (uint(aV) % 64))
	r = aW * aW
	cf = base.B2i32(137438953471 < uint64(r))
	if 137438953471 < uint64(r) {
		goto Y
	}
	al = 0
Z:
	if 137438953471 < uint64(r) {
		goto aa
	}
	aX = 18
ab:
	aY = int64(uint64(r) >> (uint(aX) % 64))
	s = aY * aY
	cg = base.B2i32(137438953471 < uint64(s))
	if 137438953471 < uint64(s) {
		goto ac
	}
	am = 0
ad:
	if 137438953471 < uint64(s) {
		goto ae
	}
	aZ = 18
af:
	a0 = int64(uint64(s) >> (uint(aZ) % 64))
	t = a0 * a0
	ch = base.B2i32(137438953471 < uint64(t))
	if 137438953471 < uint64(t) {
		goto ag
	}
	an = 0
ah:
	if 137438953471 < uint64(t) {
		goto ai
	}
	a1 = 18
aj:
	a2 = int64(uint64(t) >> (uint(a1) % 64))
	u = a2 * a2
	ci = base.B2i32(137438953471 < uint64(u))
	if 137438953471 < uint64(u) {
		goto ak
	}
	ao = 0
al:
	if 137438953471 < uint64(u) {
		goto am
	}
	a3 = 18
an:
	a4 = int64(uint64(u) >> (uint(a3) % 64))
	v = a4 * a4
	cj = base.B2i32(137438953471 < uint64(v))
	if 137438953471 < uint64(v) {
		goto ao
	}
	ap = 0
ap:
	if 137438953471 < uint64(v) {
		goto aq
	}
	a5 = 18
ar:
	a6 = int64(uint64(v) >> (uint(a5) % 64))
	w = a6 * a6
	ck = base.B2i32(137438953471 < uint64(w))
	if 137438953471 < uint64(w) {
		goto as
	}
	aq = 0
at:
	if 137438953471 < uint64(w) {
		goto au
	}
	a7 = 18
av:
	a8 = int64(uint64(w) >> (uint(a7) % 64))
	x = a8 * a8
	cl = base.B2i32(137438953471 < uint64(x))
	if 137438953471 < uint64(x) {
		goto aw
	}
	ar = 0
ax:
	if 137438953471 < uint64(x) {
		goto ay
	}
	a9 = 18
az:
	ba = int64(uint64(x) >> (uint(a9) % 64))
	y = ba * ba
	cm = base.B2i32(137438953471 < uint64(y))
	if 137438953471 < uint64(y) {
		goto aA
	}
	as = 0
aB:
	if 137438953471 < uint64(y) {
		goto aC
	}
	bb = 18
aD:
	bc = int64(uint64(y) >> (uint(bb) % 64))
	z = bc * bc
	cn = base.B2i32(137438953471 < uint64(z))
	if 137438953471 < uint64(z) {
		goto aE
	}
	at = 0
aF:
	if 137438953471 < uint64(z) {
		goto aG
	}
	bd = 18
aH:
	be = int64(uint64(z) >> (uint(bd) % 64))
	A = be * be
	co = base.B2i32(137438953471 < uint64(A))
	if 137438953471 < uint64(A) {
		goto aI
	}
	au = 0
aJ:
	if 137438953471 < uint64(A) {
		goto aK
	}
	bf = 18
aL:
	bg = int64(uint64(A) >> (uint(bf) % 64))
	B = bg * bg
	cp = base.B2i32(137438953471 < uint64(B))
	if 137438953471 < uint64(B) {
		goto aM
	}
	av = 0
aN:
	if 137438953471 < uint64(B) {
		goto aO
	}
	bh = 18
aP:
	bi = int64(uint64(B) >> (uint(bh) % 64))
	T = 18
	bj = base.I64_div_u_s(base.I64_extend_i32_u(ae|(af|ag|ah|ai|aj|ak)+al+am+an+ao+ap+aq+ar+as+at+au+av+base.B2i32(137438953471 < uint64(bi*bi)))<<(uint(T)%64), int64(378193))
	e = 63
	U = 0
	g = int64(uint64(int64(uint64(bj*aK)>>(uint(T)%64))*bj) >> (uint(T) % 64))
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = 1
	bl = U << (uint(bk) % 64)
	bm = bl | bk
	C = U * bm * 6
	cq = base.B2i32(uint64(C) < uint64(int64(uint64(g)>>(uint(e)%64))))
	if uint64(C) < uint64(int64(uint64(g)>>(uint(e)%64))) {
		goto aR
	}
	V = bl
aS:
	bn = 1
	bo = V << (uint(bn) % 64)
	bp = bo | bn
	D = V * bp * 6
	bq = -1
	E = e - 3
	br = 0
	if uint64(C) < uint64(int64(uint64(g)>>(uint(e)%64))) {
		goto aT
	}
	bs = br
aU:
	F = bs + g
	cr = base.B2i32(uint64(D) < uint64(int64(uint64(F)>>(uint(E)%64))))
	if uint64(D) < uint64(int64(uint64(F)>>(uint(E)%64))) {
		goto aV
	}
	bt = br
aW:
	if uint64(D) < uint64(int64(uint64(F)>>(uint(E)%64))) {
		goto aX
	}
	W = bo
aY:
	if 5 < e {
		e = e - 6
		U = W
		g = bt + F
		goto aQ
	}
	cG = base.I64_div_u_s(int64(uint64(W*2064801792)>>18)-1229455, int64(181704))
	aw = (base.I32_wrap_i64(cG) + 4) & 65528
	if uint32(l1) < 15361 {
		goto aZ
	}
	ax = 1200
a0:
	if uint32(l1) < 7681 {
		goto a1
	}
	G = ax
a2:
	if uint32(aw) < uint32(G) {
		goto a3
	}
	ay = G
a4:
	d = ay
	goto c
u:
	d = 200
	goto c
a5:
	d = 176
	goto c
a6:
	d = 128
	goto c
s:
	if l1 == 2048 {
		goto a7
	}
	if l1 == 3072 {
		goto a6
	}
	if l1 != 4096 {
		goto d
	}
	d = 152
	goto c
a7:
	d = 112
	goto c
t:
	if l1 == 6144 {
		goto a5
	}
	if l1 != 7680 {
		goto d
	}
	d = 192
	goto c
x:
	d = 1200
	goto c
y:
	d = 0
	goto c
A:
	af = 131072
	goto B
C:
	aL = 19
	goto D
E:
	ag = 65536
	goto F
G:
	aN = 19
	goto H
I:
	ah = 32768
	goto J
K:
	aP = 19
	goto L
M:
	ai = 16384
	goto N
O:
	aR = 19
	goto P
Q:
	aj = 8192
	goto R
S:
	aT = 19
	goto T
U:
	ak = 4096
	goto V
W:
	aV = 19
	goto X
Y:
	al = 2048
	goto Z
aa:
	aX = 19
	goto ab
ac:
	am = 1024
	goto ad
ae:
	aZ = 19
	goto af
ag:
	an = 512
	goto ah
ai:
	a1 = 19
	goto aj
ak:
	ao = 256
	goto al
am:
	a3 = 19
	goto an
ao:
	ap = 128
	goto ap
aq:
	a5 = 19
	goto ar
as:
	aq = 64
	goto at
au:
	a7 = 19
	goto av
aw:
	ar = 32
	goto ax
ay:
	a9 = 19
	goto az
aA:
	as = 16
	goto aB
aC:
	bb = 19
	goto aD
aE:
	at = 8
	goto aF
aG:
	bd = 19
	goto aH
aI:
	au = 4
	goto aJ
aK:
	bf = 19
	goto aL
aM:
	av = 2
	goto aN
aO:
	bh = 19
	goto aP
aR:
	V = bm
	goto aS
aT:
	bs = (C ^ bq) << (uint(e) % 64)
	goto aU
aV:
	bt = (D ^ bq) << (uint(E) % 64)
	goto aW
aX:
	W = bp
	goto aY
aZ:
	ax = 256
	goto a0
a1:
	G = 192
	goto a2
a3:
	ay = aw
	goto a4
w:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if aD != 0 {
		goto a8
	}
	cx = *(*int32)(unsafe.Add(b, uint32(c)+24))
	aE = cx - 1
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = aE
	I = *(*int32)(unsafe.Add(b, uint32(c)+32))
	cy = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(cy+aE<<2)))
	if uint32(I) <= uint32(i) {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = I - i
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J - j
	K = 1
	aF = (J - K) & 15
	if j&K == 0 {
		N = j
		O = aF
		goto h
	}
	L = 1
	aG = j - L
	if J&15 != L {
		N = aG
		O = aF - L
		goto h
	}
	cz = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(b, uint32(cz)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cA
	N = aG
	O = 15
h:
	if I == i+K {
		goto g
	}
	aH = N
	P = O
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto ba
	}
	Q = P - 1
bb:
	if Q != 0 {
		goto bc
	}
	cD = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(b, uint32(cD)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cE
	aI = 15
bd:
	aJ = aH - 2
	if aJ != 0 {
		aH = aJ
		P = aI
		goto a9
	}
g:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = i
	goto f
a8:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aD - 1
	goto f
ba:
	cB = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(b, uint32(cB)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cC
	Q = 15
	goto bb
bc:
	aI = Q - 1
	goto bd
}
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, i, r, s, t, u, h, v, w, x, y, z int32
	var j, A, k, f, B, C, D, E, F, G, H, I, l, J, n, g int32
	var K, L, d int32
	o = m.G0
	c = o - 96
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	i = Fn6531(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l3 != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8986334
	m.StepsLeft = b - 1
	F = Fn6312(m, l0, 8977030, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		goto e
	}
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8986334
	m.StepsLeft = b - 1
	H = Fn6312(m, l0, 8977921, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto h
	}
	l = 32
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	switch n - 1034 {
	case 0:
		g = l
		goto c
	case 1:
		goto i
	default:
	}
	if n == 1087 {
		g = l
		goto c
	}
	g = 57
c:
	m.StepsLeft = b - 1
	K = Fn7151(m, l0, e+9, g, l2+4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = base.B2i32(K != 0)
	goto b
f:
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8986334
	m.StepsLeft = b - 1
	t = Fn6312(m, l0, 8976430, c+48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = base.B2i32(0 < t)
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8986334
	h = 0
	m.StepsLeft = b - 1
	v = Fn6312(m, l0, 8977010, c+80)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8986334
	m.StepsLeft = b - 1
	x = Fn6312(m, l0, 8977090, c - -64)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		d = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	j = 32
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	switch k - 1034 {
	case 0:
		f = j
		goto d
	case 1:
		goto m
	default:
	}
	if k == 1087 {
		f = j
		goto d
	}
	f = 57
d:
	m.StepsLeft = b - 1
	B = Fn7151(m, l0, z, f, l2+4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = h
		goto b
	}
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if s != 0 {
		goto l
	}
	goto k
m:
	f = 56
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8986334
	m.StepsLeft = b - 1
	D = Fn6312(m, l0, 8976456, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = base.B2i32(0 < D)
	goto b
h:
	d = 0
	goto b
i:
	g = 56
	goto c
}
func Fn8473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, e, w, c, O, P, x, Q, R, y, S, T, f, U, z, V int32
	var g, W, o, X, Y, Z, h, aa, d, ab, ac, A, ad, ae, B, af int32
	var l, ag, p, ah, ai, j, q, aj, k, r, s, ak, al, am, n, an int32
	var C, D, E, F, G, ao, t, H, ap, aq, ar, u, as, at, I, J int32
	var K, L, au, i, av, v int32
	var aw int64
	N = m.G0
	e = N - 32
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn6771(m, l1, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	x = P
g:
	if x <= 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	f = T
j:
	m.StepsLeft = b - 1
	Fn8474(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn11707(m, f*12, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = z
	if z == 0 {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	if f == 0 {
		goto k
	}
	g = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	o = 0
	if base.B2i32(c == o)|base.B2i32(g < o) != 0 {
		h = o
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= g {
		h = 0
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+g<<2)))
	h = Z
c:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	d = Fn6771(m, l1, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ac
n:
	if A <= 0 {
		goto o
	}
	l = W + g*12
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	p = Fn6265(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if p == 0 {
		i = p
		goto b
	}
	if d == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	j = ai
q:
	m.StepsLeft = b - 1
	q = Fn11707(m, j<<3, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	if q == 0 {
		i = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	if j != 0 {
		goto r
	}
s:
	K = 1
	L = g + K
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(L) < uint32(au) {
		g = L
		goto l
	}
	v = K
d:
	m.G0 = e + 32
	m.StepsLeft = b
	return v
b:
	m.StepsLeft = b - 1
	Fn8474(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		v = 0
		goto d
	}
a:
	m.StepsLeft = b
	return 0
f:
	x = -1
	goto g
h:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8444778)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if c != 0 {
		goto t
	}
	y = 120
u:
	m.StepsLeft = b - 1
	Fn11704(m, 14, y, 8502774, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	goto b
t:
	y = 119
	goto u
i:
	f = -1
	goto j
k:
	v = 1
	goto d
m:
	A = -1
	goto n
o:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8444778)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aw
	if d != 0 {
		goto v
	}
	B = 118
w:
	m.StepsLeft = b - 1
	Fn11704(m, 14, B, 8502893, e+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = h
	goto b
v:
	B = 117
	goto w
p:
	j = -1
	goto q
r:
	k = 0
	r = 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	if base.B2i32(d == s)|base.B2i32(k < s) != 0 {
		n = s
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= k {
		n = 0
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+k<<2)))
	n = am
e:
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = an + r
	D = C - 4
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = 46
	m.StepsLeft = b - 1
	G = Fn17662(m, E, F)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ao == F {
		goto y
	}
	t = 0
z:
	if t != 0 {
		goto A
	}
	H = E
B:
	m.StepsLeft = b - 1
	ap = Fn6265(m, H)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	u = Fn6265(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = u
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	I = 0
	if base.B2i32(at == I)|base.B2i32(u == I) != 0 {
		i = u
		goto b
	}
	J = k + 1
	if j != J {
		k = J
		r = r + 8
		goto x
	}
	goto s
y:
	t = G
	goto z
A:
	H = t + 1
	goto B
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, w int64
	var l, n, o, d, x, O, P, Q, p, y, z, q, A, B, R, S int32
	var e, f, g, T, U, c, C, D, E, h, i, F, V, j, W, X int32
	var G, Y, Z, aa, H, ab, ac, ad, I, ae, af, ag, r, s, t, k int32
	var J, ah, ai, aj, u, K, v int32
	L = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if base.B2i32(L == 0) == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	w = N + base.I64_extend_i32_u(l2)
	if 2305843009213693952 < uint64(w) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if l == 0 {
		goto f
	}
	if l2 == 0 {
		v = l
		goto a
	}
	n = l1
	o = l2
	d = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l0 - -64 + d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Q = O ^ P
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
	p = 1
	y = o - p
	z = n + p
	q = 15
	A = (d + p) & q
	if d&q == q {
		goto h
	}
	if o != 1 {
		n = z
		o = y
		d = A
		goto g
	}
h:
	B = 15
	if d&B != B {
		v = A
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	e = z
	f = y
i:
	g = f & -16
	if g != 0 {
		goto j
	}
	c = f
	C = e
k:
	if c == 0 {
		goto c
	}
	D = c & 3
	E = 0
	if 4 <= uint32(c) {
		goto l
	}
	s = E
m:
	t = e + (s + g)
	k = l0 + s - -64
	J = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aj)
	u = 1
	K = J - u
	if K != 0 {
		t = t + u
		k = k + u
		J = K
		goto n
	}
c:
	v = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = v
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return -2
e:
	m.StepsLeft = b
	return -1
f:
	e = l1
	f = l2
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, e, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = f & 15
	C = e + g
	goto k
l:
	h = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l0 + h
	F = i - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	j = h + C
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(X)
	G = i + 65
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	H = i + 66
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
	I = i + 67
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ag)
	r = h + 4
	if c&-4 != r {
		h = r
		goto o
	}
	if D == 0 {
		goto c
	}
	s = r
	goto m
}
func Fn9115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, f, s, ac, t, u, g, ad, ae, af, v, h, w, ag, x, y int32
	var i, ah, ai, aj, z, j, A, ak, B, C, c, al, D, am, E, an int32
	var ao, ap, aq, ar, F, k, G, as, H, I, d, at, J, au, K, av int32
	var aw, ax, ay, az, L, l, N, aA, O, P, n, aB, aC, aD, Q, o int32
	var R, aE, S, T, p, aF, aG, aH, U, q, V, aI, W, X, e, aJ int32
	var Y, aK, aL, Z, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aa, aY, aZ, a0, ab, a1 int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto e
	}
	f = l1
	s = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn17663(m, 8583450, s)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto r
	}
	t = f + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		f = t
		s = u
		goto q
	}
e:
	g = 0
s:
	if g == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ae = Fn6682(m, g, 15-ad)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8482995)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 104, aa, aa)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8482995)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 109, ab, ab)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto h
	}
	h = l1
	w = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = Fn17663(m, 8583719, w)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto u
	}
	x = h + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		h = x
		w = y
		goto t
	}
h:
	i = 0
v:
	if i == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ai = Fn6682(m, i, ah)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto i
	}
	goto b
r:
	g = f
	goto s
a:
	m.StepsLeft = a
	return 0
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto j
	}
	j = l1
	A = z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ak = Fn17663(m, 8415181, A)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto x
	}
	B = j + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		j = B
		A = C
		goto w
	}
j:
	c = 0
y:
	if c == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	D = 15 - al
	am = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(am) < uint32(D) {
		goto g
	}
	E = l0 + 24
	m.StepsLeft = a - 1
	an = Fn6697(m, c, E, D)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aq = Fn6703(m, c, E, 15-ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto c
	}
	goto b
u:
	i = h
	goto v
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto k
	}
	k = l1
	G = F
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	as = Fn17663(m, 8415127, G)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto A
	}
	H = k + 20
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		k = H
		G = I
		goto z
	}
k:
	d = 0
B:
	if d == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	J = 15 - at
	au = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(au) < uint32(J) {
		goto g
	}
	K = l0 + 24
	m.StepsLeft = a - 1
	av = Fn6697(m, d, K, J)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ay = Fn6703(m, d, K, 15-ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto d
	}
	goto b
x:
	c = j
	goto y
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		goto l
	}
	l = l1
	N = L
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn17663(m, 8583443, N)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto D
	}
	O = l + 20
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != 0 {
		l = O
		N = P
		goto C
	}
l:
	n = 0
E:
	if n == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aC = Fn6682(m, n, aB)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto m
	}
	goto b
A:
	d = k
	goto B
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		goto n
	}
	o = l1
	R = Q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aE = Fn17663(m, 8745911, R)
	b = m.M
	a = m.StepsLeft
	if aE == 0 {
		goto G
	}
	S = o + 20
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	if T != 0 {
		o = S
		R = T
		goto F
	}
n:
	p = 0
H:
	if p == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aG = Fn6682(m, p, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto o
	}
	goto b
D:
	n = l
	goto E
o:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	if U == 0 {
		goto p
	}
	q = l1
	V = U
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn17663(m, 8629964, V)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto J
	}
	W = q + 20
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	if X != 0 {
		q = W
		V = X
		goto I
	}
p:
	e = 0
K:
	if e != 0 {
		goto L
	}
M:
	m.StepsLeft = a
	return 1
G:
	p = o
	goto H
J:
	e = q
	goto K
L:
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	Y = 9
	if aJ&Y != Y {
		goto N
	}
	aN = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aN != 5 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(b, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	aR = *(*int32)(unsafe.Add(b, uint32(aQ)+20))
	m.StepsLeft = a - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, aO, aP)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto O
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aV = aU & 227
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aV)
	goto M
N:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8482995)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 119, Z, Z)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
O:
	m.StepsLeft = a
	return 0
}
func Fn9751(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, q, f, r, g, h, s, i, e, d, j, t, u int32
	var k, v, w, l, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	b = Fn11707(m, 172, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto d
	}
e:
	i = 4
	e = b + i
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	l = 1
h:
	if l == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aj
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = c - 1
	A = Fn8853(m, y, z, b+152, b+160)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = c - 1
	E = Fn8853(m, C, D, b+156, b+164)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn11702(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn11703(m, 8986334, 0, 8413802)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = c - 1
	Fn11704(m, 57, 786688, f, f)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn6985(m, I)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn8846(m, b+4)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	N = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.StepsLeft = c - 1
	Fn11712(m, L, N, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m.StepsLeft = c - 1
	Fn11712(m, P, Q, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6378(m, b, 172)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	m.StepsLeft = c - 1
	Fn11710(m, b, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	h = Fn8619(m, g)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = c - 1
	t = Fn8404(m, j)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+4))
		k = u
		goto g
	}
	l = 0
	goto h
}
func Fn9803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, f, R, h, e, g, S, T, U, V, W, r, X, Y, Z, aa int32
	var ab, s, ac, ad, d, t, u, v, o, i, w, x, y, z, ae, af int32
	var A, B, ag, ah, C, D, p, j, E, k, F, G, H, ai, aj, I int32
	var J, K, l, L, N, n, ak, q, O, P, c int32
	Q = l1
	f = 0
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(Q)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	T = Fn8406(m, g, S, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn8407(m, g, h+15, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		c = f
		goto a
	}
	r = e + 20
	X = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	Y = Fn8407(m, g, r, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		c = f
		goto a
	}
	if l2 != 0 {
		goto c
	}
d:
	s = e + 242
	m.StepsLeft = b - 1
	ac = Fn8408(m, g, s, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		c = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d == 1 {
		goto f
	}
	u = d + e
	v = t + e
	o = 0
	i = o
	w = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = i + v
	y = x + 19
	z = i + u
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z+241))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = ae + (w + af)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(A)
	B = x + 18
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z+240))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = 8
	D = ag + (ah + int32(uint32(A)>>(uint(C)%32)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(D)
	p = int32(uint32(D) >> (uint(C) % 32))
	j = i - 2
	if o-d&-2 != j {
		i = j
		w = p
		goto g
	}
	E = j + v + 19
	if d&1 == 0 {
		J = p
		K = E
		goto h
	}
	k = E
	F = p
	G = j + u + 242
i:
	H = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G-H))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	I = ai + (F + aj)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I)
	J = int32(uint32(I) >> 8)
	K = k - H
h:
	l = 1
	if J == 0 {
		c = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if L == d {
		c = l
		goto a
	}
	N = d - L
	n = K
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	q = ak + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(q)
	if q&255 == q {
		c = l
		goto a
	}
	O = 1
	P = N + O
	if P != 0 {
		N = P
		n = n - O
		goto j
	}
	c = l
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	aa = Fn8407(m, g, l2, l3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = f
		goto a
	}
	goto d
e:
	c = 1
	goto a
f:
	k = t + r - 1
	F = 0
	G = d + s
	goto i
}
func Fn10338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, r, s, j, t, g, u, h, v, k, w, x, l, y, z, A int32
	var n, B, e, o, p, C, D, E, F, G, q, H, i, f, I, J int32
	var K, L, N, O, d int32
	var P, Q, R, S int64
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1+16)))
	s = *(*int32)(unsafe.Add(b, _consts[61]))
	P = *(*int64)(unsafe.Add(b, uint32(l1)))
	Q = *(*int64)(unsafe.Add(b, _consts[62]))
	R = *(*int64)(unsafe.Add(b, _consts[63]))
	S = *(*int64)(unsafe.Add(b, uint32(l1+8)))
	j = base.B2i32(base.I64_extend_i32_u(r^s)|(P^Q|(R^S)) == 0)
h:
	if j != 0 {
		d = c
		goto b
	}
	if l1 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = t
j:
	if l1 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = u
l:
	if l1 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	k = v
n:
	if h < 0 {
		goto o
	}
	if k != 1 {
		goto p
	}
	switch g - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	switch g - 1094 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if g != 64 {
		d = c
		goto b
	}
	o = 10842787
	p = 11
w:
	m.StepsLeft = a - 1
	C = Fn9681(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = c
		goto b
	}
	if h != 20 {
		goto x
	}
y:
	if l1 == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	q = G
A:
	if q != 911 {
		d = c
		goto b
	}
	if l1 == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	i = H
C:
	switch i - 672 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		f = 10842896
		goto c
	default:
	}
	switch i - 1094 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	if i == 64 {
		goto e
	}
	d = c
b:
	m.StepsLeft = a
	return d
g:
	j = 1
	goto h
i:
	g = 64
	goto j
k:
	h = 20
	goto l
m:
	k = 1
	goto n
o:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8484050)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 150, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8484050)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 139, n, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	o = e
	p = 15
	goto w
v:
	e = 10842873
	goto d
u:
	e = 10842858
	goto d
s:
	e = 10842843
	goto d
r:
	e = 10842828
	goto d
q:
	e = 10842813
	goto d
t:
	e = 10842798
	goto d
x:
	m.StepsLeft = a - 1
	E = Fn9679(m, l0, 2, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = c
		goto b
	}
	goto y
z:
	q = 911
	goto A
e:
	if g != 64 {
		goto I
	}
f:
	m.StepsLeft = a - 1
	N = Fn9682(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = base.B2i32(N != 0)
	goto b
c:
	m.StepsLeft = a - 1
	I = Fn9676(m, l0, 1, f, 28)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = c
		goto b
	}
	goto e
H:
	f = 10843056
	goto c
G:
	f = 10843024
	goto c
F:
	f = 10842992
	goto c
E:
	f = 10842960
	goto c
D:
	f = 10842928
	goto c
B:
	i = 64
	goto C
I:
	m.StepsLeft = a - 1
	K = Fn9676(m, l0, 0, o, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = c
		goto b
	}
	goto f
	goto f
}
func Fn11191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, x, e, y, n, z, A, o, B, C, D, E, p, F, q int32
	var h, G, r, H, I, J, K, L, N, s, O, P, Q, f, g, d int32
	var R, i, S, t, T, U, V, W, X, j, k, Y, Z, aa, ab, ac int32
	var ad, u int32
	var l, ae, af, ag, ah, v, ai, aj int64
	_, _, _, _ = I, K, P, Y
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	e = Fn8842(m, x, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if e != 0 {
		goto e
	}
	u = 0
f:
	m.G0 = b + 128
	m.StepsLeft = c
	return u
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2
	if l2&1 != 0 {
		goto g
	}
	n = l2
h:
	if n != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	o = b + 32
	m.StepsLeft = c - 1
	B = Fn7143(m, o, l5, l6)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
j:
	j = e
	k = 0
c:
	m.StepsLeft = c - 1
	Y = Fn6285(m, j)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, aa)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = k
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	s = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if s != 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	P = Fn6285(m, e)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	f = b + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = 8662809
	g = 0
	d = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	i = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.B2i32(i == g)|g == g {
		goto n
	}
	t = g
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8657827
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8700649
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aj
	m.StepsLeft = c - 1
	W = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, f, l4)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = g
	k = W
	goto c
b:
	m.StepsLeft = c - 1
	K = Fn6285(m, e)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	k = 1
	goto c
g:
	n = 0
	goto h
d:
	if h != 0 {
		goto k
	}
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = F
q:
	m.StepsLeft = c - 1
	h = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, 6863, o, q, l0+4)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	m.StepsLeft = c - 1
	r = Fn11696(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r&-8388608 != 75497472 {
		goto d
	}
	switch r&8388607 - 101 {
	case 0, 3:
		goto r
	default:
		goto d
	}
p:
	q = 0
	goto q
r:
	m.StepsLeft = c - 1
	I = Fn6283(m)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
l:
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, h, l0)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	S = Fn17670(m, i)
	a = m.M
	c = m.StepsLeft
	t = S
	goto o
}
func Fn11503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, z, j, A, n, B, q, C, k, r, D, E, F, d, l int32
	var G, H, I, c, J, K, L, N, O, s, P, Q, R, S, T, U int32
	var t, o, V, u, W, v, X, w, Y, x, Z, aa, ab, ac, ad, y int32
	var ae, af, ag, ah, f, g, ai, h, p int32
	e = 0
	m.StepsLeft = a - 1
	i = Fn6539(m, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6539(m, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	if l2 == n {
		k = n
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if B == 0 {
		k = n
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn6539(m, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		k = q
		goto d
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	if i == 0 {
		p = e
		goto e
	}
	r = 0
	m.StepsLeft = a - 1
	D = Fn7533(m, i, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	if j == 0 {
		p = e
		goto e
	}
	F = m.G0
	d = F - 16
	m.G0 = d
	l = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l
	if base.B2i32(i == l)|base.B2i32(j == l) != 0 {
		h = e
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn11721(m, 13436900, 3524)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		h = e
		goto b
	}
	I = *(*int32)(unsafe.Add(b, _consts[64]))
	if I == 0 {
		h = e
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11706(m, 12, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	K = *(*int32)(unsafe.Add(b, _consts[65]))
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if base.B2i32(L == 1) == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	R = Fn7534(m, i, d+12, d+8, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, _consts[66]))
	if t != 0 {
		u = t
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn6223(m, 3526)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = o
	if o != 0 {
		u = o
		goto f
	}
	f = c
	g = 0
c:
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = g
b:
	m.G0 = d + 16
	p = h
e:
	m.StepsLeft = a
	return p
g:
	m.StepsLeft = a
	return 1
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715488)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 8, 786704, s, s)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = e
	goto b
i:
	T = *(*int32)(unsafe.Add(b, uint32(d)+12))
	U = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = c
	g = base.B2i32(T == k) & base.B2i32(U == j)
	goto c
f:
	W = *(*int32)(unsafe.Add(b, _consts[67]))
	if W != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	v = Fn6223(m, 3527)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[67])) = v
	w = 0
	if v == w {
		f = c
		g = w
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, _consts[66]))
	x = Y
k:
	m.StepsLeft = a - 1
	Z = Fn6231(m, x, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = c
		g = 0
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	ac = Fn6231(m, ab, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	Fn6238(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	Fn6238(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 0
	g = 1
	goto c
j:
	x = u
	goto k
l:
	y = 0
	f = y
	g = y
	goto c
}
func Fn11750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, X, Y, y, Z, d, z, e, A, B, j, g, k, C, aa, D int32
	var f, l, n, ab, ac, ad, o, p, ae, E, F, q, h, r, s, G int32
	var H, t, I, J, K, L, N, O, af, P, u, Q, ag, R, v, S int32
	var ah, T, ai, U, aj, ak, al, V, am, c, an, ao, ap, w, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, W, aG int32
	var i, aH, aI int32
	if l1 == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if x == 0 {
		goto c
	}
	d = l1
	z = x
	e = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z & 255
	B = 0
	if base.B2i32(A == 58)|base.B2i32(A == B) == B {
		goto h
	}
	j = e + 1
	if d == e {
		i = j
		goto b
	}
	g = e - d
	k = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if C == k {
		goto i
	}
	aa = *(*int32)(unsafe.Add(b, uint32(C)))
	D = aa
j:
	if D <= 0 {
		v = k
		goto d
	}
	f = k
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = 0
	if base.B2i32(l == n)|base.B2i32(f < n) != 0 {
		o = n
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l)))
	if ab <= f {
		o = 0
		goto e
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+f<<2)))
	o = ad
e:
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	ae = Fn17670(m, p)
	b = m.M
	a = m.StepsLeft
	if ae == g {
		goto l
	}
m:
	u = f + 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if Q == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(b, uint32(Q)))
	R = ag
o:
	if u < R {
		f = u
		goto k
	}
	v = u
d:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if S == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(b, uint32(S)))
	T = ah
q:
	if v < T {
		i = j
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ai != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	U = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = U
	if U != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8525017)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524303, V, V)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8525017)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 113, y, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return 1
b:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aH != 0 {
		goto s
	}
	goto r
h:
	i = d
	goto b
i:
	D = -1
	goto j
l:
	if g == 0 {
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if E == 0 {
		goto u
	}
	F = 1
	q = p + F
	h = d
	r = g - F
	s = E
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 0
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(r == G)|(base.B2i32(s != H)|base.B2i32(H == G)) != 0 {
		K = h
		L = s
		goto w
	}
	t = 1
	I = h + t
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if J != 0 {
		q = q + t
		h = I
		r = r - t
		s = J
		goto v
	}
	K = I
	L = 0
w:
	N = K
	O = L
x:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	P = O - af
y:
	if P == 0 {
		v = f
		goto d
	}
	goto m
t:
	P = 0
	goto y
u:
	N = d
	O = 0
	goto x
n:
	R = -1
	goto o
p:
	T = -1
	goto q
f:
	m.StepsLeft = a - 1
	c = Fn11706(m, 12, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if c != 0 {
		goto z
	}
A:
	m.StepsLeft = a
	return 0
z:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	m.StepsLeft = a - 1
	ao = Fn6223(m, 7596)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ao
	m.StepsLeft = a - 1
	w = Fn6266(m, d, g)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = w
	if w != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	Fn11710(m, w, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6234(m, at, 7595)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
D:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ax = Fn6231(m, aw, c)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		i = j
		goto b
	}
	az = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11710(m, az, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6234(m, aB, 7595)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8525017)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524303, W, W)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto A
B:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ar != 0 {
		goto D
	}
	goto C
s:
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	d = i
	z = aI
	e = e + 1
	goto g
}
func Fn11877(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, g, c, x, y, z, h, A, B, C, D, E, i, F, G int32
	var H, I, J, K, j, L, N, k, O, P, Q, l, R, e, S, T int32
	var n, U, o, V, W, p, X, Y, Z, q, aa, ab, ac, ad, ae, af int32
	var ag, r, ah, ai, aj, ak, s, al, am, an, t, ao, u, ap, d, aq int32
	var ar, v int32
	f = 0
	w = m.G0
	g = w - 32
	m.G0 = g
	m.StepsLeft = a - 1
	c = Fn6557(m, 13197656)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn7884(m, l0, 13007652, g, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	H = Fn6546(m, G, g, 20)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if N != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn6557(m, 13197576)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444095)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524342, l, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = f
b:
	m.StepsLeft = a - 1
	Fn8442(m, d)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11870(m, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = 0
g:
	m.G0 = g + 32
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444095)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524342, h, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = f
	goto b
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444095)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524299, i, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = f
	goto b
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444095)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524301, j, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = f
	goto b
c:
	m.StepsLeft = a - 1
	e = Fn6557(m, 13007384)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 4
	W = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	p = Fn6829(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = p
	if p == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)))
	m.StepsLeft = a - 1
	ad = Fn6231(m, ac, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	m.StepsLeft = a - 1
	Fn6388(m, aj)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn6386(m, l0+4)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(am)+4)) = s
	if s != 0 {
		v = c
		goto g
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8444095)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524301, u, u)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = t
	goto b
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, n, 8444095)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = n
	goto b
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444095)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524299, q, q)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = e
	goto b
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444095)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 54, 524303, r, r)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn11893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, D, f, E, F, s, G, t, H, I, j, J, K, u, L, i int32
	var N, O, v, P, Q, q, R, r, S, w, l, T, x, U, V, c int32
	var h, k, W, X, Y, n, Z, aa, ab, ac, y, o, ad, ae, af, z int32
	var ag, A, ah, p, ai, aj, ak, al, B, am, C, an, d, e, ao, ap int32
	_, _, _ = H, U, ao
	g = 0
	D = m.G0
	f = D - 4096
	m.G0 = f
	if l0 == g {
		goto h
	}
	if l2&1 == 0 {
		i = l0
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn6284(m, 12976932)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	H = Fn6299(m, s, 130, t, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = s
i:
	if j == 0 {
		goto j
	}
	if l0 == j {
		i = j
		goto d
	}
	c = j
	h = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	k = Fn6293(m, l1, f, 4096)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k <= 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ab = Fn6296(m, c, f, k)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == k {
		goto c
	}
e:
	d = c
	e = 0
b:
	if l0 != d {
		goto l
	}
f:
	m.G0 = f + 4096
	m.StepsLeft = a
	return e
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, B, 8434729)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 524320, C, C)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = i
	e = B
	goto b
d:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 522 {
		c = i
		h = g
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = v
	m.StepsLeft = a - 1
	P = Fn6299(m, l1, 129, v, f)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		c = i
		h = g
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	if q == 0 {
		c = i
		h = g
		goto c
	}
	if q == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(b, uint32(q)))
	r = R
o:
	if r == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(b, uint32(r)+16))
	w = S
q:
	if w&2097152 == 0 {
		c = i
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn6284(m, 12976932)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		goto m
	}
	x = 0
	m.StepsLeft = a - 1
	U = Fn6299(m, l, 130, x, x)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = l
	h = l
	goto c
h:
	m.StepsLeft = a - 1
	E = Fn6284(m, 12995280)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		j = E
		goto i
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8434729)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 524334, u, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	e = g
	goto b
n:
	r = 0
	goto o
p:
	w = 0
	goto q
g:
	o = 1
	if l2&o != 0 {
		goto r
	}
	if h == 0 {
		d = c
		e = o
		goto b
	}
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn6293(m, h, f, 4096)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p < 0 {
		goto e
	}
	if p == 0 {
		d = c
		e = o
		goto b
	}
	m.StepsLeft = a - 1
	aj = Fn6296(m, l0, f, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == p {
		goto s
	}
	goto e
t:
	y = 0
	if k < y {
		d = c
		e = y
		goto b
	}
	goto g
k:
	X = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(X)))
	if Y != 522 {
		goto t
	}
	n = 0
	m.StepsLeft = a - 1
	Z = Fn6299(m, l1, 113, n, n)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if k != 0 {
		d = c
		e = n
		goto b
	}
	if 0 < Z {
		goto g
	}
	d = c
	e = n
	goto b
r:
	m.StepsLeft = a - 1
	ad = Fn11825(m, c, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		d = c
		e = o
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, z, 8434729)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 140, A, A)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = c
	e = z
	goto b
l:
	m.StepsLeft = a - 1
	ao = Fn6285(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12170(m *base.Module, l0 int32) {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = 0
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = b
	m.StepsLeft = c
	return
}
func Fn12171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, z, g, h, i, A, j, B, C, k, l, D, n, f, e int32
	var o, p, E, q, F, G, r, H, s, I, t, c, J, u, K, v int32
	var L, w, N, x, y, O, P, Q, R, S int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	if 14 <= d {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))))
		g = int32(int64(z) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = uint16(g)
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		i = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + i
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(g)
		j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + i
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))))
		*(*uint8)(unsafe.Add(a, uint32(j+B))) = uint8(C)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
		l = int32(uint32(l3&65535) >> (uint(16-k) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = uint16(l)
		f = l
		e = k - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))))
		n = int32(int64(D) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = uint16(n)
		f = n
		e = d + 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = e
	if 9 <= e {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		p = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + p
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(o+E))) = uint8(f)
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + p
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))))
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = uint16(s)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74]))) = (I-c)&7 + c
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
func Fn12476(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12471(m, f+8, l0, c, l1)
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
	X = Fn12475(m, l0, d)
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
	Fn4475(m, r, 8896700, r)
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
	Fn12466(m, l0, o, l2)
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
	ae = Fn12475(m, l0, e)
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
	Fn4475(m, y, 8896700, y)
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
	Fn12472(m, l0, o, l1, l2)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn12604(m, l0, c)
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
	C = Fn12604(m, l0, e)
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
	x = Fn12604(m, l0, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8182
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	A = Fn12604(m, l0, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8181
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8143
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
	Fn12590(m, H, I, 12)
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
	L = Fn12604(m, l0, c)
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
	Fn12705(m, l0)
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
	Fn12706(m, l0)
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
func Fn12835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, q, E, r, F, j, s, t, c, h, k, l, G, H, I int32
	var J, u, v, K, n, d, L, N, O, P, w, e, Q, R, S, x int32
	var y, T, z, U, A, B, f, V, W, X, o, Y, Z, p, i, aa int32
	var ab, ac, ad, g, ae, af, ag, ah int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8275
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8269
	goto d
i:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Y = Fn12822(m, l0, l1, o)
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
	R = Fn12822(m, l0, l1, e)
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
	N = Fn12822(m, l0, l1, d)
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
	I = Fn12822(m, l0, l1, c)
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
	W = Fn12822(m, l0, l1, f)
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
	aa = Fn12844(m, l0, p)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = a
	return aa
}
func Fn13756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn13655(m, l0, H)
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
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[75])))
	if Y == 0 {
		w = p
		goto g
	}
	J = 8925438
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
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	if ai == 0 {
		q = g
		goto e
	}
	aj = 195
	if uint32(aj) <= uint32(g) {
		q = g
		goto e
	}
	O = 8944866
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
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(D&15)+uint32(_consts[77]))))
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
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	if ay == 0 {
		t = i
		goto f
	}
	az = 195
	if uint32(az) <= uint32(i) {
		t = i
		goto f
	}
	U = 8944284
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
func Fn13970(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn673(m, q, l, p, o, n)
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if ab == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	ad = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if af != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+16))
	G = ag
o:
	m.StepsLeft = b - 1
	Fn722(m, l1, 8733465, 3, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if ai != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+1040))
	H = aj
q:
	m.StepsLeft = b - 1
	Fn722(m, l1, 8584566, 5, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if al != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+2064))
	I = am
s:
	m.StepsLeft = b - 1
	Fn722(m, l1, 8638722, 4, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if ao != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+c<<2)+uint32(_consts[81])))
	J = ap
u:
	m.StepsLeft = b - 1
	Fn722(m, l1, 8772751, 5, J)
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
	Fn672(m, v, v)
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
	W = Fn697(m, u, g+12, F)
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
	T = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn680(m, 2, 8681021, 0)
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
func Fn13979(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[79]))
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
	Fn673(m, o, l, n, j, k)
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
	aW = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[80])))
	if aW == 0 {
		goto u
	}
v:
	aX = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[82])))
	I = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))) = I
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
	aY = Fn13587(m, c, p, f)
	b = m.M
	a = m.StepsLeft
	if aY == h {
		goto h
	}
	m.StepsLeft = a - 1
	Fn13585(m, c, p, f, e)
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
	Fn672(m, P, P)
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
	aK = Fn697(m, D, d+8, Z)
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
	aF = Fn697(m, C, d+12, Y)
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
	aC = *(*int32)(unsafe.Add(b, _consts[79]))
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
	aO = Fn697(m, E, d+ab, ab)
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
	aR = Fn697(m, F, d, ad)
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
	a0 = Fn13587(m, c, y, f)
	b = m.M
	a = m.StepsLeft
	if a0 == h {
		goto l
	}
	m.StepsLeft = a - 1
	Fn13585(m, c, y, f, e)
	b = m.M
	a = m.StepsLeft
	x = y
	goto R
h:
	goto Q
f:
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))) = aX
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
	an = Fn13587(m, c, q, al)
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
	as = Fn13587(m, c, r, aq)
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
	Fn13601(m, c, q, al, h, e)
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
	Fn13601(m, c, r, aq, h, e)
	b = m.M
	a = m.StepsLeft
	O = 0
	goto o
}
func Fn14003(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn673(m, j, h, i, f, g)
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
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83]))) = Y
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
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))) = aa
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
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))) = ac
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
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto m
D:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aF
	goto e
i:
	E = 5
	m.StepsLeft = b - 1
	Fn672(m, E, E)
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
	av = Fn697(m, w, c+8, P)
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
	aq = Fn697(m, v, c+12, O)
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
	an = *(*int32)(unsafe.Add(a, _consts[79]))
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
	az = Fn697(m, x, c+R, R)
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
	aC = Fn697(m, y, c, T)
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
func Fn14290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = 8940299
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
func Fn14294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	F = Fn14281(m, l2, c+28, r, l1)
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
	h = 11302272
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
	J = Fn17670(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn14281(m, l2, c+28, c+24, J+d)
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
	P = Fn14281(m, l2, c+28, c+24, d+11)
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
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i-z*y)+uint32(_consts[87]))))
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
func Fn14303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	E = Fn14281(m, l2, b+12, b+8, l1)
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
	H = Fn14281(m, l2, b+12, b+8, e-2)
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
	K = Fn14281(m, l2, b+12, b+8, e)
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
	P = Fn14281(m, l2, b+12, b+8, e-1)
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
func Fn14382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = 11306288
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
	n = 11390256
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
	n = 11389728
	o = -2578
	goto c
h:
	t = -1
	goto i
}
func Fn14389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = Fn14281(m, l2, b+12, b+8, l1)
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
		e = f + 11561664
		goto a
	}
	if uint32(d-12032) <= 1245 {
		e = f + 11557280
		goto a
	}
	if uint32(d-19712) <= 21148 {
		e = f + 11544416
		goto a
	}
	if uint32(d-43776) <= 11427 {
		e = f + 11538592
		goto a
	}
	if uint32(d-63488) <= 523 {
		e = f + 11522032
		goto a
	}
	if 230 < uint32(d-65280) {
		goto d
	}
	e = f + 11519504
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
	Fn14528(m, d, 9268, l2)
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
	x = Fn14281(m, l2, b+12, b+8, g-2)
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
	z = Fn14281(m, l2, b+12, b+8, g)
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
	e = d<<1 + 11575824
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(d)
	n = j + 1
	goto e
}
func Fn14391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = Fn14281(m, l2, b+12, b+8, l1)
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
		e = f + 11561664
		goto a
	}
	if uint32(d-12032) <= 1245 {
		e = f + 11557280
		goto a
	}
	if uint32(d-19712) <= 21148 {
		e = f + 11544416
		goto a
	}
	if uint32(d-43776) <= 11427 {
		e = f + 11538592
		goto a
	}
	if uint32(d-63488) <= 523 {
		e = f + 11522032
		goto a
	}
	if 230 < uint32(d-65280) {
		goto h
	}
	e = f + 11519504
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
	Fn14528(m, d, 9269, l2)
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
	z = Fn14281(m, l2, b+12, b+8, g-2)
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
	B = Fn14281(m, l2, b+12, b+8, g)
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
	e = d<<1 + 11575824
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
func Fn14678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn4671(m, V)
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
	Fn3266(m, d)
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
	Fn4469(m, 8192, 8748350, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn4661(m, c)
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
	Fn4661(m, c)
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
	Fn4662(m, c)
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
func Fn14716(m *base.Module, l0 int32, l1 int32) {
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
	ag = Fn710(m, af, 8617408, c+32)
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
	aM = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	aN = Fn507(m, aM, 8767276, 0)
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
	Fn14696(m, l0+16, U, j, 0, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
K:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn718(m, f, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	if aY != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ != 6 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = Fn3215(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e == 0 {
		goto L
	}
	o = *(*int32)(unsafe.Add(a, _consts[89]))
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
	ba = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	bb = Fn528(m, ba, 0, 8518036, c+16)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
I:
	m.StepsLeft = b - 1
	Fn4652(m, U)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-48))) = 0
	goto K
J:
	aS = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	aT = Fn507(m, aS, 8453657, 0)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	a4 = Fn528(m, a3, 0, 8461358, c)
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
func Fn14806(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, k, 8736447, k)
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
	f = Fn4969(m)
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
	Fn3210(m, h, L, N, l1, 3, d, q, q)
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
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14916(m *base.Module, l0 int32, l1 int32) {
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
	Fn4936(m, d)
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
	f = Fn4984(m, c&-8+24)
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
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	h = o - base.B2i32(o != 0)
	m.StepsLeft = b - 1
	i = Fn4984(m, h&-8+24)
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
	Fn17682(m, d)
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
	Fn17682(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	base.MemoryCopy(m, w, l1+16, h)
	goto q
}
func Fn15178(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = Fn15149(m, f, 0)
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
	B = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	D = Fn4390(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn4538(m, D)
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
	I = Fn4556(m, H, e+-48)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	L = Fn4510(m)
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
	Fn722(m, c, 8487890, 5, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4513(m, g)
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
	ad = Fn4556(m, j, d)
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
	Fn671(m)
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
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	z = Fn507(m, y, 8896393, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn729(m, c, 8464548, 13, e+-16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aj = Fn4556(m, ai, c)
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
	T = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	m.StepsLeft = b - 1
	Fn729(m, e+-32, 8768584, 4, d)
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
	Fn729(m, e+-32, 8391265, 8, p)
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
	ab = Fn4556(m, j, e+-32)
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
func Fn15180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4506(m, l0, 8487890, 5)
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
	k = Fn4506(m, l0, 8464548, 13)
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
	Fn15150(m, R, d, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[15]))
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
	h = Fn4506(m, t, 8768584, 4)
	a = m.M
	b = m.StepsLeft
	u = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	i = Fn4506(m, G, 8391265, 8)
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
	Fn15150(m, L, c, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
func Fn15308(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, d, L, c, r, s, N, g, O, P, t, u, Q, v, h int32
	var R, S, w, T, U, x, y, z, A, B, C, D, V, W, X, Y int32
	var Z, aa, ab, ac, ad, E, e, ae, F, af, ag, ah, ai, G, aj, ak int32
	var i, al, j, H, k, l, n, f, I, o, p, am, an, J int32
	q = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(L-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto h
	}
	t = 1
	m.StepsLeft = b - 1
	u = Fn690(m, g, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u != 0 {
		v = u
		goto d
	}
	x = g
	y = t
	z = 4
i:
	A = z
	B = 9
	C = x
	D = y
j:
	m.StepsLeft = b - 1
	Fn673(m, B, D, 0, A, C)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if W == 0 {
		goto k
	}
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[92])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ad != 0 {
		goto l
	}
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if G == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	i = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, v, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an&64 != 0 {
		goto p
	}
	J = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto b
g:
	s = 1
	m.StepsLeft = b - 1
	Fn672(m, s, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		A = 0
		B = s
		C = q
		D = q
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	if r == 1 {
		goto c
	}
	h = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto r
	}
	w = 2
	m.StepsLeft = b - 1
	T = Fn697(m, h, d+12, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	x = h
	y = w
	z = 0
	goto i
h:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	v = P
	goto d
r:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = E
	e = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == E {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4635(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto m
s:
	m.StepsLeft = b - 1
	Fn4374(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
n:
	m.StepsLeft = b - 1
	Fn15285(m, c, 0, 8885351, 8620577)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if base.B2i32(j == 0)|base.B2i32(j != H) != 0 {
		o = j
		p = H
		goto f
	}
	k = c + 33
	l = 8889517
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f == 0 {
		o = f
		p = n
		goto f
	}
	I = 1
	if f == n {
		k = k + I
		l = l + I
		goto t
	}
	o = f
	p = n
f:
	if o-p != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn15286(m, c, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto v
p:
	J = 6
	goto q
}
func Fn15432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, c, E, k, i, l, F, n, o, G, H, I, d, h, p int32
	var J, K, L, q, r, N, O, P, Q, R, f, S, s, t, u, T int32
	var U, V, j, e, W, X, Y, v, w, x, y, z, Z, aa, A, B int32
	var C, ab, ac, ad, ae, af, ag, ah int32
	var ai int64
	_ = G
	D = m.G0
	g = D - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if l1 == 0 {
		goto f
	}
	n = l1
	o = l2
g:
	m.StepsLeft = b - 1
	G = Fn15433(m, l0, n, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I == 2 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn15428(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	l = Fn15429(m, k, i, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	n = l
	o = i
	goto g
a:
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if int32(1)<<(uint(h)%32)&67 != 0 {
		goto j
	}
	p = 0
k:
	if p != 0 {
		goto d
	}
	J = base.B2i32(h == 2)
	if J == 0 {
		goto l
	}
m:
	q = 0
	m.StepsLeft = b - 1
	r = Fn15424(m, d, q, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 2 {
		f = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if O != 0 {
		f = r
		goto b
	}
	P = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 4
	t = 10050
n:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+220))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, 1, g+12, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c
	Y = 100
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	w = v
p:
	x = *(*int32)(unsafe.Add(a, uint32(w)+28))
	y = 16711935
	z = base.I32_rotr(x&y, int32(8)) | base.I32_rotr(x, int32(24))&y
	if z != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	A = aa
r:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+72))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.StepsLeft = b - 1
	Fn15378(m, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)+228))
	ai = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if ai != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15434(m, C)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn15427(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto i
j:
	p = base.B2i32(uint32(h) <= 6)
	goto k
b:
	switch f&255 - 10 {
	case 0, 3:
		goto s
	default:
		goto d
	}
t:
	m.StepsLeft = b - 1
	Q = Fn15431(m, d, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)+68))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		goto t
	}
	goto m
s:
	S = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f
	if f != 0 {
		goto u
	}
	s = 10051
v:
	t = s
	goto n
u:
	s = 10050
	goto v
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)+56))
	w = X
	goto p
q:
	A = z
	goto r
}
func Fn15448(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, w, k, x, y, z, h, A, B, C, D, E int32
	var i, F, G, H, j, I, J, l, K, c, e, n, L, N, O, P int32
	var Q, f int32
	var o, p, q, r, g, R, S int64
	_ = G
	d = 0
	if l0 == d {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	if s == 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	if v != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	l = m.T0[J].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		f = d
		goto b
	}
	c = l
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	n = e & 61439
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(n)
	if e&18 != 0 {
		goto j
	}
	if n&1 == 0 {
		goto d
	}
	Q = e & 58861
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(Q)
d:
	f = c
b:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	t = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = d
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	w = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	k = m.T0[w].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(y) <= 39 {
		goto k
	}
l:
	o = *(*int64)(unsafe.Add(a, _consts[99]))
	if o <= 0 {
		goto e
	}
	p = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	q = base.I64_extend_i32_s(k)
	if o-q <= p {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
e:
	z = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	h = m.T0[z].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		f = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[100]))
	i = C + E
	*(*int32)(unsafe.Add(a, _consts[100])) = i
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(F) < uint32(i) {
		goto n
	}
o:
	G = 13453072
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	j = H + 1
	*(*int32)(unsafe.Add(a, _consts[104])) = j
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(j) <= uint32(I) {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = j
	c = h
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[98])) = 40
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[106]))
	if base.B2i32(r == 0)|base.B2i32(p < r-q) != 0 {
		goto e
	}
	f = d
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = i
	goto o
j:
	L = e&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(L)
	m.StepsLeft = b - 1
	N = Fn15449(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15440(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn15572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, e, u, h, f, i, v, w, x, y, z, A, d, B, C int32
	var D, E, F, G, H, I, J, j, k, K, g, l, n, o, p, L int32
	var N, O, P, q, r, Q, R, S, T, s int32
	_, _ = E, S
	t = m.G0
	c = t - 640
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0
	m.StepsLeft = b - 1
	e = Fn15353(m, 512, c+112, 8514042, c+96)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	if h <= 0 {
		goto c
	}
	f = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = c + 112 + f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != 47 {
		goto e
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(w)
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	d = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, e, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d < 0 {
		goto f
	}
	if 2 < uint32(d) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	m.StepsLeft = b - 1
	Fn15322(m, 28, 8754561, c+80)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 8596551, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto b
	}
	j = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 45811
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8674361
	k = 14
	m.StepsLeft = b - 1
	Fn15322(m, k, 8774127, c+32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if l == 0 {
		goto i
	}
	o = l
j:
	if uint32(g) <= 76 {
		goto k
	}
	p = 0
l:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[110]))))
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	O = Fn17571(m, L+12189400, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8394261
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 45811
	m.StepsLeft = b - 1
	Fn15322(m, 14, 8513139, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = k
m:
	m.G0 = c + 640
	m.StepsLeft = b
	return s
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x != 47 {
		goto n
	}
o:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(z)
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	if base.B2i32(f < 2) == 0 {
		f = f - 1
		goto d
	}
	goto c
n:
	y = 46
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	goto o
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	Q = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q | 1
	m.StepsLeft = b - 1
	S = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, d, 2, c+48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = q
	goto m
f:
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	if C == 27 {
		goto b
	}
	j = d
	goto h
i:
	n = 30233424
	*(*int32)(unsafe.Add(a, _consts[109])) = n
	o = n
	goto j
k:
	p = g
	goto l
}
func Fn15687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, f, u, v, j, S, w, d, c, T, U, V, x, W, y int32
	var z, A, X, Y, B, C, Z, D, e, E, F, k, l, n, o, aa int32
	var G, H, I, ab, J, ac, ad, g, h, K, p, ae, q, af, L, ag int32
	var ah, ai, aj, ak, al, am, N, r, an, O, P, Q, ao, ap, i int32
	var aq, ar, s int64
	t = 0
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= t {
		goto c
	}
	v = u
	j = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = S + j
	d = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if d != 0 {
		goto f
	}
g:
	D = v - 1
	if D != 0 {
		v = D
		j = j + 56
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 2 {
		goto c
	}
	E = 2
	F = 4
	k = e
	l = e<<1 - E
	n = e<<(uint(E)%32) - F
	o = e<<3 - F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = base.I32_div_s(aa, int32(2))
	if G < k {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = ab + o
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = *(*int32)(unsafe.Add(a, uint32(J-4)))
	g = ac
	h = ad
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = K + h*56
	ae = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ae == 0 {
		r = g
		goto d
	}
	q = K + g*56
	af = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if af == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+40))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, L, f+12, ag, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al <= 0 {
		goto l
	}
	N = g
m:
	r = N
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(an+n))) = r
	O = 2
	P = 1
	Q = k - P
	if uint32(O) < uint32(Q+P) {
		k = Q
		l = l - O
		n = n - 4
		o = o - 8
		goto h
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+23)))
	i = ap
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
f:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	x = Fn15687(m, c, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto b
	}
	aq = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if y != 0 {
		goto n
	}
	z = c - -64
	m.StepsLeft = b - 1
	A = Fn15756(m, U, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	if A != 0 {
		i = A
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	B = Y
	s = 0
o:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aq + s
	m.StepsLeft = b - 1
	C = Fn15757(m, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C != 0 {
		i = C
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return 0
n:
	ar = *(*int64)(unsafe.Add(a, uint32(c)+72))
	B = y
	s = ar
	goto o
i:
	H = 1
	I = l - G<<(uint(H)%32)
	g = I + H
	h = I
	goto j
k:
	r = h
	goto d
l:
	N = h
	goto m
}
func Fn15830(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, j, g, k, h, l, i, n, d, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_, _, _, _ = z, B, R, T
	c = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto o
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d != 0 {
		goto q
	}
r:
	if l0 == 0 {
		goto d
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(F) <= uint32(c) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(G) <= uint32(c) {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(I) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
c:
	if e != 0 {
		c = e
		goto h
	}
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15505(m, l0, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn15328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn15505(m, l0, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn15328(m, l0, i)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto p
d:
	N = *(*int32)(unsafe.Add(a, _consts[95]))
	if N != 0 {
		goto t
	}
u:
	V = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
q:
	if l0 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(o) <= uint32(d) {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(p) <= uint32(d) {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(r) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	if v != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto b
w:
	w = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 13453036
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = A - x
	B = 13453072
	C = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = C - 1
	goto x
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if K == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto c
t:
	O = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 13453036
	S = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = S - P
	T = 13453072
	U = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = U - 1
	goto u
}
func Fn15973(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, F, b, G, o, H, g, I, d, e, p, h, q, r, s, t int32
	var J, K, L, i, u, v, f, w, j, x, y, z, A, N, O, P int32
	var k, B, Q, R, C, l, S, T, D, U, V, E int32
	_, _, _ = J, N, S
	n = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = G | 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n < H {
		goto e
	}
	E = o
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E & -131073
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	g = n
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(I+g*24)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p <= 0 {
		goto b
	}
	h = e + 8
	q = p
	r = 0
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10092
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10093
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if s != 0 {
		goto i
	}
	i = q
j:
	u = r + 1
	if u < i {
		h = h + 16
		q = i
		r = u
		goto h
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w <= 0 {
		goto a
	}
	j = f + 8
	x = w
	y = 0
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10092
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10093
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if z != 0 {
		goto l
	}
	k = x
m:
	B = y + 1
	if B < k {
		j = j + 16
		x = k
		y = B
		goto k
	}
a:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if Q&1 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = *(*int32)(unsafe.Add(a, uint32(R)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10092
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10093
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if C == l {
		goto c
	}
	m.StepsLeft = c - 1
	S = Fn15485(m, b+4, C)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
c:
	D = g + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if D < U {
		g = D
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = V
	goto f
i:
	m.StepsLeft = c - 1
	J = Fn15485(m, b+4, s)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(e)))
		i = L
		goto j
	}
d:
	m.StepsLeft = c
	return
l:
	m.StepsLeft = c - 1
	N = Fn15485(m, b+4, z)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	k = P
	goto m
}
func Fn16004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, d, t, F, j, u, v, G, w, x, H, I, J, y, z int32
	var c, K, A, B, g, k, L, l, N, O, P, Q, i, n, R, o int32
	var S, p, q, T, r, h, s, U, V, W, X, Y int32
	var f, C, D int64
	_ = W
	E = m.G0
	e = E - 32
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if t == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = F + 12
	u = -1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + 1
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != t {
		j = j + 16
		u = v
		goto f
	}
	w = v
g:
	if l2 == 0 {
		goto h
	}
	x = 0
	m.StepsLeft = b - 1
	H = Fn15918(m, d, l2, x, x)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = H
	z = J
i:
	m.StepsLeft = b - 1
	c = Fn15347(m, z, 56)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
k:
	h = 0
	m.StepsLeft = b - 1
	s = Fn15851(m, l0, h, c, y, h, h, h, 131072, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	V = 10
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = D
	m.StepsLeft = b - 1
	W = Fn15847(m, l0, s, e+4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
e:
	w = -32768
	goto g
h:
	y = 0
	z = d
	goto i
a:
	m.StepsLeft = b
	return
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	A = c + 24
	*(*int64)(unsafe.Add(a, uint32(A))) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c+40))) = f
	*(*int64)(unsafe.Add(a, uint32(c+32))) = f
	*(*int64)(unsafe.Add(a, uint32(c+16))) = f
	B = c + 8
	*(*int64)(unsafe.Add(a, uint32(B))) = f
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = g
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == g {
		n = g
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn17670(m, k)
	a = m.M
	b = m.StepsLeft
	l = L + 1
	C = base.I64_extend_i32_u(l)
	if d != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	P = Fn15333(m, C)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = P
n:
	if i == 0 {
		n = 0
		goto c
	}
	if l != 0 {
		goto o
	}
p:
	n = i
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(R+w<<4)))
	if o == 0 {
		r = g
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn17670(m, o)
	a = m.M
	b = m.StepsLeft
	p = S + 1
	m.StepsLeft = b - 1
	q = Fn15347(m, d, base.I64_extend_i32_u(p))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q == 0 {
		r = g
		goto d
	}
	if p != 0 {
		goto q
	}
r:
	r = q
d:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = r
	goto k
m:
	m.StepsLeft = b - 1
	N = Fn15347(m, d, C)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto n
o:
	base.MemoryCopy(m, i, k, l)
	goto p
q:
	base.MemoryCopy(m, q, o, p)
	goto r
l:
	m.StepsLeft = b - 1
	Fn15730(m, d, s, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16009(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, e, F, i, r, G, s, t, u, j, k, v, l, H, n int32
	var w, I, J, x, o, g, K, L, N, O, P, Q, R, S, T, U int32
	var V, y, W, h, X, p, Y, z, c, Z, aa, ab, ac, A, ad, B int32
	var ae, C, D, f, af, E int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q != 0 {
		goto e
	}
	d = l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if 0 < e {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if j == 0 {
		goto i
	}
	k = u + 12
	v = -1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = v + 1
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != j {
		k = k + 16
		v = l
		goto j
	}
	if l == 1 {
		h = e
		goto c
	}
	n = l
k:
	w = n << 4
	I = *(*int32)(unsafe.Add(a, uint32(u+w)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if J == 0 {
		h = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if x == 0 {
		h = e
		goto c
	}
	o = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	N = Fn16053(m, t, l1, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q+w)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn16065(m, l0, n, T, 1, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != 0 {
		o = y
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+244))
	h = W
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)+292))
	m.StepsLeft = b - 1
	p = Fn15335(m, X, base.I64_extend_i32_s(h<<2+4))
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if p != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if aa != 0 {
		goto a
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < ac {
		goto n
	}
o:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(A)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ad + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if B == A {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15384(m, B, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 7
	D = *(*int32)(unsafe.Add(a, uint32(C)+164))
	if D == 0 {
		goto a
	}
	f = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	af = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = af + 1
	E = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if E != 0 {
		f = E
		goto p
	}
a:
	m.StepsLeft = b
	return
e:
	d = q
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+292))
	i = F
	r = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == G {
		goto a
	}
	s = r - 1
	if s != 0 {
		i = i + 4
		r = s
		goto q
	}
	goto h
i:
	n = -32768
	goto k
b:
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = p
	z = *(*int32)(unsafe.Add(a, uint32(d)+244))
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(p+z<<2))) = l1
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto o
}
func Fn16354(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, g, r, s, t, u, c, v, w, x, y, h, z, A, B int32
	var C, d, D, E, F, G, H, I, J, K, L, N, O, i, j, P int32
	var k, Q, R, S, T, l, U, V, e, W, X, Y int32
	var Z, n, aa, ab, o, p, ac, ad int64
	_, _ = H, J
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	if 0 <= r {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = u
e:
	if c != 0 {
		goto f
	}
	if f&16 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15451(m, l0, 8774552, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 74
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	Y = X | 2048
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Y)
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	s = Fn15468(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	n = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(Z) <= uint64(n+2) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = 93
	*(*uint16)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(n)))) = uint16(x)
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa + 2
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if y != 0 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	o = ab - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	if f&16 != 0 {
		goto k
	}
	i = base.I32_wrap_i64(o)
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn15451(m, l0, j, i, 1, -1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if T != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad - 1
	goto b
h:
	m.StepsLeft = b - 1
	Fn15794(m, c, 8774616, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	h = 0
	m.StepsLeft = b - 1
	Fn15823(m, c, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn15826(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l1 != 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if O != 0 {
		goto c
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac - 1
	m.StepsLeft = b
	return
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = C - 8
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	if 2 <= uint64(p) {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	if D != 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = p - 1
	m.StepsLeft = b
	return
o:
	E = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 13453036
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = I - F
	J = 13453072
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = K - 1
	goto p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if P != 0 {
		goto q
	}
	k = 10043
r:
	m.StepsLeft = b - 1
	Fn15451(m, l0, j, i, 1, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(R)
	goto b
q:
	k = -1
	goto r
g:
	l = 0
	m.StepsLeft = b - 1
	Fn15451(m, l0, 12139519, 1, l, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16654(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn690(m, c, p)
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
	O = *(*int32)(unsafe.Add(a, _consts[113]))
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
	Fn673(m, r, t, q, u, s)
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
	Q = Fn3285(m, j)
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
	ak = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	al = Fn528(m, ak, 0, 8422313, f)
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
	Fn672(m, z, z)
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
	d = *(*int32)(unsafe.Add(a, _consts[113]))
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
	Fn4652(m, S)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4652(m, ap+32)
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
func Fn16838(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if t != 0 {
		goto o
	}
p:
	u = 0
	m.StepsLeft = b - 1
	Fn4475(m, u, 8454132, u)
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
	S = *(*int32)(unsafe.Add(a, _consts[114]))
	if R == S {
		goto b
	}
	goto p
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn673(m, N, P, L, 0, O)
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
	Fn672(m, w, w)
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
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn4379(m, c)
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
	ap = Fn4377(m, c)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto n
}
func Fn16844(m *base.Module, l0 int32, l1 int32) {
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
	am = Fn4510(m)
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
	Fn671(m)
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
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	if C != 0 {
		goto p
	}
q:
	D = 0
	m.StepsLeft = b - 1
	Fn4475(m, D, 8454132, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[114]))
	if ai == aj {
		goto b
	}
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F != 0 {
		h = F
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	c = Fn4735(m, aq, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[115]))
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
	az = Fn17657(m, k+16, d+16, N)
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
	aF = Fn17657(m, n+16, c+16, W)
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
	Fn4936(m, c)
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
	i = Fn4984(m, ac&-8+24)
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
	aP = Fn885(m, i+B, ab+3, 8504156, g)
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
	Fn726(m, l1, ad+16, aT, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto o
t:
	m.StepsLeft = b - 1
	au = Fn4490(m, d)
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
	aA = Fn4490(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aB
	goto y
g:
	Z = 0
	goto A
}
func Fn16881(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, C, A, y, z, B)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		goto n
	}
o:
	F = 0
	m.StepsLeft = b - 1
	Fn4475(m, F, 8454132, F)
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
	Z = *(*int32)(unsafe.Add(a, _consts[114]))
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
	Fn672(m, G, G)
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
	S = Fn4508(m, R+88, u)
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
	ap = Fn16880(m, n, u, f, c, 8563757)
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
	Fn16878(m, n, u, g+8, f, c, l0 - -64)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[15]))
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
	V = Fn4377(m, c)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(V)+44))
	W = az - 1
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = W
	if base.B2i32(W == 0) == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4385(m, c)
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
	al = Fn4377(m, c)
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
func Fn16884(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, u, x, 0, w, v)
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
	A = Fn800(m, Z, aa, 1)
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
	Fn672(m, 0, q)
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
	at = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	au = Fn507(m, at, 8576471, 0)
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
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	if y != 0 {
		goto m
	}
n:
	z = 0
	m.StepsLeft = b - 1
	Fn4475(m, z, 8454132, z)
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
	W = *(*int32)(unsafe.Add(a, _consts[114]))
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
	Fn679(m, 1, 8496009, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	al = 13434452
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[44])) = an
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
	*(*int32)(unsafe.Add(a, _consts[44])) = am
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
func Fn17037(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	Fn722(m, l1, 8666387, 8, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if y&64 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
	Fn726(m, l1, 8613036, 4, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[118]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if C&64 != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	f = Fn4984(m, e&-8+24)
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
	Fn726(m, l1, 8576155, 6, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8655681, 6, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8734885, 11, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8397720, 8, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if N&64 != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	h = Fn4984(m, g&-8+24)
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
	Fn726(m, l1, 8643886, 8, r)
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
func Fn17259(m *base.Module, l0 int32, l1 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d + -12
	m.StepsLeft = b - 1
	w = Fn710(m, u, 8389155, d+-32)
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
	Fn680(m, 2, 8442180, 0)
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
	C = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	h = C
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8579277, d+-48)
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
	h = 8596925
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
	ad = Fn4691(m, ac)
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
	t = Fn17845(m, Y+16, 12177152)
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
	R = Fn4665(m, i, 0)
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
	Fn17415(m, 0, 2, 8781009, c)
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
	N = Fn4691(m, L)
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
	H = Fn4691(m, G)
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
	Fn4475(m, r, 8621856, r)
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
	V = Fn4673(m, k)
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
	Fn680(m, 3, 8627264, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17316(m *base.Module, l0 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[52]))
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
	l = Fn5320(m, 11135, 11136)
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
	n = Fn5320(m, 11137, 11138)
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
	o = Fn5028(m, 8945671)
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
	Q = Fn5407(m, 0)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8984373
	f = 0
	m.StepsLeft = b - 1
	r = Fn5500(m, f, f, f, f, f, 25, 2, 3, f, f, f, f, f, 8514042, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8984373
	d = 0
	m.StepsLeft = b - 1
	u = Fn5500(m, d, d, d, d, d, 25, 2, 3, d, d, d, d, d, 8514042, k+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8984373
	e = 0
	m.StepsLeft = b - 1
	z = Fn5500(m, e, e, e, e, e, 25, 2, 3, e, e, e, e, e, 8514042, k+-32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5324(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn5324(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5324(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 8984373
	g = 0
	m.StepsLeft = b - 1
	O = Fn5500(m, g, g, g, g, g, 25, 2, 3, g, g, g, g, g, 8514042, k+-16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	goto b
}
func Fn17345(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = 8595984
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[124]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))))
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8985324
	e = 0
	m.StepsLeft = b - 1
	K = Fn5500(m, e, e, e, J, e, 25, 1, 3, e, e, e, e, e, 8514042, h)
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
	Fn17321(m, l0, 1, 8985673)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = d
	goto a
c:
	V = *(*int32)(unsafe.Add(a, _consts[52]))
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
	B = Fn5028(m, l1)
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
	ah = Fn5329(m, ag, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	C = Fn5297(m, aj, 8830722)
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
	D = Fn5297(m, al, am)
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
	z = Fn17329(m, l0)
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
	A = Fn5297(m, T, 8846778)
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
	x = Fn17340(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8984545
	f = 0
	m.StepsLeft = b - 1
	Y = Fn5500(m, f, f, f, X, f, 25, 2, 3, f, f, f, f, f, 8514042, h+16)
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
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8984545
	g = 0
	m.StepsLeft = b - 1
	ac = Fn5500(m, g, g, g, ab, g, 25, 2, 3, g, g, g, g, g, 8514042, h+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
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
func Fn17364(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[125]))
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
	z = Fn711(m, w, j, 8514051, b+16)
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
	F = Fn17891(m, E, l, l)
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
	p = Fn17344(m, f, J, i, K)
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
	q = Fn17336(m, f, L)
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
	t = Fn5266(m, U, s, f+28)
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
	Fn4475(m, k, 8453912, k)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8670695
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if G == 8 {
		goto n
	}
	n = 3
o:
	m.StepsLeft = c - 1
	Fn680(m, n, 8581858, b)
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
func Fn17548(m *base.Module, l0 int64, l1 int32) int32 {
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
				D = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[126]))))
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
func Fn17578(m *base.Module, l0 float64) float64 {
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
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[127])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[128])))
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
func Fn17590(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn17595(m *base.Module, l0 float64) float64 {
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
func Fn17786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ah = Fn12604(m, l0, c)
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
	F = Fn12604(m, l0, c)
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
	ad = Fn12603(m, l0, 10548880, 3)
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
	Fn12590(m, af, c, 45)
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
	B = Fn12604(m, l0, e)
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
	w = Fn12604(m, l0, o)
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
	z = Fn12604(m, l0, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8143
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
	Fn12705(m, l0)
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
	Fn12706(m, l0)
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
func Fn17878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn4674(m, g)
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
	Fn4651(m, Z)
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
	Fn4936(m, d)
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
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
