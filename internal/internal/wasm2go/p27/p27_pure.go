package p27

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p26"
	"unsafe"
)

func Fn173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, I, c, p, q, r, s, t, i, J, u, K, L, N, v, w int32
	var x, f, j, g, O, P, Q, R, S, T, U, y, z, A, k, B int32
	var d, V, C, W, D, X, Y, E, F, l, G, H, Z, n, aa, ab int32
	var ac, ad, ae, af, h, o int32
	var ag int64
	_ = L
	e = 0
	I = m.G0
	c = I - 192
	m.G0 = c
	p = l0 + 38
	q = -1
	r = e
	s = e
	t = e
	i = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 1 {
		x = r
		f = s
		j = t
		g = i
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if J != 0 {
		goto i
	}
	o = 0
c:
	m.G0 = c + 192
	m.StepsLeft = b
	return o
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(af)
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	o = h
	goto c
a:
	goto j
d:
	Y = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Y == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = b
	return 0
e:
	if l1 != 16 {
		goto f
	}
	if z == 0 {
		goto f
	}
	o = -1
	goto c
b:
	if x != 0 {
		y = 1
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = j
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	T = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, P, Q, R, S, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	y = base.B2i32(T == -1)
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	z = y
	A = f
	k = j
	B = g
	goto e
i:
	u = l0 + 4
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		z = 1
		A = u
		k = p
		B = i
		goto e
	}
	L = 256
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 16
	v = c + 16
	w = c + 12
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		x = 0
		f = u
		j = p
		g = N
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == V {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	D = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	if C&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, d)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = k
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	goto a
k:
	E = int32(ag)
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	G = c + 12
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H == 0 {
		goto g
	}
	if G == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == G {
		goto n
	}
	n = 0
o:
	if n != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(c)+188))
		ab = *(*int32)(unsafe.Add(a, uint32(c)+184))
		ac = *(*int32)(unsafe.Add(a, uint32(c)+180))
		q = n
		r = F
		s = ab
		t = aa
		i = ac
		goto h
	}
	m.StepsLeft = b - 1
	Fn6904(m, l, F)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	n = H
	goto o
}
func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, e, s, d, t, c, u, v, w, x, j, y, z, A, B int32
	var C, D, f, E, F, k, G, l, H, I, h, J, n, K, L, N int32
	var O, P, Q, R, S, g, T, U, V, W, o, X, Y, Z, aa, i int32
	var p, ab, ac, ad, ae, af int32
	var ag, ah int64
	_ = ae
	q = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	d = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		l = q
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn5420(m, 44)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+32))))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, w, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	ag = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ah
	A = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	C = Fn5225(m, s, j, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	k = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, f)
		a = m.M
		b = m.StepsLeft
	}
c:
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn177(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = -1
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	h = Fn5336(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	P = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, K, L, N, O, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != H {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if T&64 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
i:
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
b:
	d = d + 36
	goto e
a:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if o != 0 {
		goto j
	}
	i = 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ae = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, i, ab, ac, ad, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, o, X, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = Z
	goto k
}
func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, f, k, u, v, Q, R, l, n, S, w, o, x, g, h, T int32
	var y, U, V, z, p, A, q, r, c, s, B, t, C, W, D, X int32
	var E, Y, Z, aa, ab, ac, ad, ae, e, af, ag, F, ah, ai, aj, ak int32
	var al, am, G, an, H, ao, ap, i, I, aq, J, K, j, ar, L, N int32
	var as, O, d int32
	_, _ = Q, ad
	P = m.G0
	f = P - 16
	m.G0 = f
	k = -1
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 0 {
		l = v
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = R
j:
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n+(S|l)<<2)))
	if w == -1 {
		goto e
	}
	o = n + w
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == l0 {
		q = o
		goto f
	}
	g = o
	h = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if T != l {
		goto d
	}
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != U {
		goto d
	}
	m.StepsLeft = b - 1
	V = Fn7207(m, h+16, l0+16, y)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		q = g
		goto f
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto e
	}
	p = n + z
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l0 {
		g = p
		h = A
		goto k
	}
	q = p
f:
	r = q
l:
	if r == 0 {
		d = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if l2 != 4 {
		t = s
		goto g
	}
	if l3 != 4 {
		t = s
		goto g
	}
	B = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(B)
	t = B
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if l4 != 0 {
		goto m
	}
	if t&l2&255 == 0 {
		d = k
		goto a
	}
m:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if W != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	D = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = D
	E = 0
	m.StepsLeft = b - 1
	Fn5199(m, D, 8, E, E)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
n:
	if C&255 != 0 {
		goto o
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(s)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	ad = Fn5225(m, ac, ab, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af&64 != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + 1
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ak = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, ah, ai, aj, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto r
	}
q:
	if C&255 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if am == e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	H = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto c
	}
	if G&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
c:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ap != e {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	d = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
e:
	r = 0
	goto l
b:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn7239(m, l1)
	a = m.M
	b = m.StepsLeft
	d = O
	goto a
i:
	m.StepsLeft = b - 1
	Fn5416(m, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = N
	goto a
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K&64 != 0 {
		d = k
		goto a
	}
	j = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = ar + j
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if L != 0 {
		d = j
		goto a
	}
	if K&128 != 0 {
		O = j
		goto h
	}
	N = j
	goto i
s:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
t:
	i = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&64 != 0 {
		d = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		d = i
		goto a
	}
	if I&128 == 0 {
		N = i
		goto i
	}
	O = i
	goto h
}
func Fn220(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, c, p, t, f, u, ae, d, af, g, ag, ah, k, ai, aj int32
	var h, ak, D, E, F, G, al, am, an, i, v, w, ao, ap, H, aq int32
	var I, J, ar, K, l, e, as, q, at, r, au, L, s, av, x, j int32
	var N, O, P, Q, y, R, S, T, z, U, V, aw, n, o, W, A int32
	var ax, B, ay, X, az, Y, Z, aa, ab, ac int32
	C = 0
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	p = C
	t = 8581712
	f = C
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 7 {
		goto h
	}
	if f == 0 {
		goto i
	}
	u = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+ae)+16)) = uint8(u)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == u {
		i = u
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(af) {
		goto j
	}
	i = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
h:
	if int32(uint32(l0)>>(uint(p)%32))&1 == 0 {
		ac = f
		goto k
	}
	if f != 0 {
		goto l
	}
	l = 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e&3 == 0 {
		j = e
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if as != 0 {
		goto m
	}
	o = e - e
n:
	if l == 0 {
		B = o
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = W + o
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) < uint32(ax) {
		Y = l
		Z = A
		aa = W
		goto p
	}
	B = A
o:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, B)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = B
	aa = az
p:
	if o == 0 {
		goto q
	}
	base.MemoryCopy(m, Y+aa+16, e, o)
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	ac = ab
k:
	p = p + 1
	t = t + 4
	f = ac
	goto g
i:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	i = an
	goto a
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn5417(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj & -513
	i = k
	goto a
f:
	m.StepsLeft = b - 1
	h = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(D) {
		goto r
	}
	E = D
s:
	F = E + 1
	if F == 0 {
		goto t
	}
	G = 16
	base.MemoryCopy(m, h+G, d+G, F)
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		i = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am + -1
	i = h
	goto a
d:
	m.StepsLeft = b
	return 0
r:
	E = g
	goto s
l:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == 0 {
		l = f
		goto e
	}
	w = v + 2
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) < uint32(ao) {
		I = f
		J = v
		goto u
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+8, w)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = H
	J = aq
u:
	ar = 8236
	*(*uint16)(unsafe.Add(a, uint32(I+J)+16)) = uint16(ar)
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = w
	l = K
	goto e
c:
	o = n - e
	goto n
b:
	N = j + -5
	O = j + -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	y = O + P
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = y
		goto v
	}
	T = Q
	z = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aw != 0 {
		T = V
		z = z + U
		goto w
	}
	n = V
	goto c
m:
	q = e + 1
	if q&3 == 0 {
		j = q
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if at == 0 {
		n = q
		goto c
	}
	r = e + 2
	if r&3 == 0 {
		j = r
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if au == 0 {
		n = r
		goto c
	}
	L = 3
	s = e + L
	if s&L == 0 {
		j = s
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if av == 0 {
		n = s
		goto c
	}
	x = e + 4
	if x&3 != 0 {
		n = x
		goto c
	}
	j = x
	goto b
}
func Fn401(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, i, j, r, k, s, t, e, u, v, w, l, n, d int32
	var x, o, y, z, A, f, B, C, D, p, c, E, F, G, H int32
	var I int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if q == 0 {
		j = h
		goto b
	}
	i = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = i
	j = i
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	m.StepsLeft = b - 1
	k = Fn5417(m, r, j<<3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = k
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		l = k
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	l = w
c:
	n = g << 3
	*(*int32)(unsafe.Add(a, uint32(l+n))) = e
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7887331704433110645
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	*(*int32)(unsafe.Add(a, uint32(y+n)+4)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if z == o {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if B&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	p = h << 3
	*(*int32)(unsafe.Add(a, uint32(D+p))) = f
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(F)
	I = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	G = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	*(*int32)(unsafe.Add(a, uint32(H+p)+4)) = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 11164436
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, D, h, d, v, g, c, e, f, i, j, w, k, E, l, F int32
	var x, G, y, z, A, H, I, J, n, K, o, L, N, p, B, O int32
	var P, Q, q, R, r, S, s, T, U, C, t, V, W int32
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if u == 256 {
		goto e
	}
	if u != 64 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if D != 6 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == 0 {
		goto c
	}
	v = h + 16
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if g == 95 {
		goto d
	}
	if 126 < uint32(g) {
		goto d
	}
	if 229 < uint32((g+-91)&255) {
		goto d
	}
	if uint32((g+-123)&255) < 230 {
		goto c
	}
d:
	c = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d+-1 == c {
		goto f
	}
	e = c + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h+17+c))))
	if f == 95 {
		c = e
		goto a
	}
	if 126 < uint32(f) {
		c = e
		goto a
	}
	if 245 < uint32((f+-58)&255) {
		c = e
		goto a
	}
	if 229 < uint32((f+-91)&255) {
		c = e
		goto a
	}
	if 230 <= uint32((f+-123)&255) {
		c = e
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto g
	}
	o = 1
h:
	m.StepsLeft = b - 1
	Fn5447(m, l0, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o
	B = N
i:
	O = 123
	*(*uint8)(unsafe.Add(a, uint32(B+p+15))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	m.StepsLeft = b - 1
	Fn460(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto j
	}
	s = 1
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, s)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = U
	t = s
l:
	V = 125
	*(*uint8)(unsafe.Add(a, uint32(C+t+15))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = t
	m.StepsLeft = b
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(K) {
		p = n
		B = i
		goto i
	}
	o = n
	goto h
e:
	m.StepsLeft = b - 1
	Fn451(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		l = d
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = w + d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(E) {
		y = j
		z = k
		A = w
		goto n
	}
	l = k
m:
	m.StepsLeft = b - 1
	Fn5447(m, l0, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = l
	A = G
n:
	if d == 0 {
		goto o
	}
	base.MemoryCopy(m, y+A+16, v, d)
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = z
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(S) {
		C = q
		t = r
		goto l
	}
	s = r
	goto k
}
func Fn477(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, l, e, h, v, n, w, o, d, i int32
	var x, y, z, A, B, C, D, E, F, f, G, H, I, J, K, p int32
	var L, q, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, g int32
	_, _, _, _, _ = t, A, E, S, W
	r = m.G0
	c = r - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 8549868, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = l0 + 8
	l = l0 + 12
	e = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn501(m, c+32, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = h + -392
	switch n {
	case 0, 1:
		goto e
	case 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if uint32(h+-346) < 9 {
		d = k
		goto b
	}
	switch h + -267 {
	case 0:
		goto h
	case 1, 2:
		goto i
	default:
	}
	if h == 0 {
		goto j
	}
	if h == 34 {
		d = l
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if w != 0 {
		goto k
	}
	o = 16
l:
	d = l0 + o
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == i {
		f = e
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == x {
		goto n
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8534757, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == C {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 8549843, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
o:
	f = i
m:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn476(m, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if uint32(n) < 6 {
		g = f
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if J&255 != 6 {
		g = f
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if K&255 == 0 {
		g = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		g = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5416(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	e = g
	goto d
a:
	m.StepsLeft = b
	return
g:
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn476(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = e
	goto c
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == P {
		goto p
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 8534757, Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
p:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 8535098, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	d = l0 + 4
	goto b
h:
	d = l0
	goto b
i:
	d = l
	goto b
f:
	d = k
	goto b
k:
	o = 8
	goto l
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, S, x, c, u, o, y, d, e, z, T, A, B, U, C, h int32
	var p, V, v, D, E, g, k, q, F, f, G, W, H, I, X, J int32
	var i, r, K, l, j, n, s, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, L, al, N, am, an, O, ao, P, t, ap, Q, R int32
	_, _, _, _ = Y, ac, ae, ai
	w = 0
	S = m.G0
	x = 16
	c = S - x
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + x
	y = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = o + y
	if l3 == w {
		goto k
	}
	v = o
	D = w
	E = o
l:
	g = v
	k = v
	q = D
	F = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(g) {
		goto a
	}
	if F == 0 {
		goto a
	}
	f = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(d) {
		goto o
	}
	G = 0
	i = G
	r = G
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	if i != 0 {
		goto p
	}
	K = d
q:
	if l4 != 0 {
		goto r
	}
	l = i
s:
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = g + j
	if uint32(l1) <= uint32(j) {
		goto e
	}
	if n == l {
		goto e
	}
	if n == d {
		goto u
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if s == 9 {
		goto f
	}
	if s == 32 {
		goto f
	}
u:
	Y = 24
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = Z + q
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	ac = Fn3405(m, ab, aa, 8561721, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ak == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	N = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
g:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	R = O
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return R
h:
	R = 1
	goto w
k:
	e = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(d) {
		goto y
	}
	z = 0
	h = z
	p = z
d:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	if h == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = h + V
	D = 1
	E = h
	goto l
z:
	h = e
	p = 1
	goto d
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch T + -10 {
	case 0:
		goto z
	default:
	case 3:
		goto A
	}
	e = e + 1
	goto x
A:
	A = 1
	B = e + A
	if uint32(d) <= uint32(B) {
		h = e
		p = A
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U == 10 {
		goto B
	}
	C = 1
C:
	h = e
	p = C
	goto d
B:
	C = 2
	goto C
a:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ap)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = k - Q + -16
	goto h
D:
	i = f
	r = 1
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch W + -10 {
	case 0:
		goto D
	default:
	case 3:
		goto E
	}
	f = f + 1
	goto n
E:
	H = 1
	I = f + H
	if uint32(d) <= uint32(I) {
		i = f
		r = H
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if X == 10 {
		goto F
	}
	J = 1
G:
	i = f
	r = J
	goto b
F:
	J = 2
	goto G
p:
	K = i
	goto q
r:
	l = K
	goto s
i:
	j = j + 1
	goto t
e:
	if n == d {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto H
	}
	P = y + u + 16 - g
I:
	t = P - j
	if t == 0 {
		goto J
	}
	base.MemoryCopy(m, k, n, t)
J:
	g = g + t + j
	k = k + t
	q = q + 1
	F = l
	goto m
f:
	if l2 != 0 {
		goto K
	}
	if s == 32 {
		goto j
	}
	goto i
c:
	m.StepsLeft = b
	return 0
j:
	ae = 24
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = af + q
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	ai = Fn3385(m, ah, 8499854, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto v
K:
	if s != 9 {
		goto i
	}
	goto j
H:
	P = ao + (l - g)
	goto I
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, l, b, f, B, n, o, p, e, C, h, D, E, g, F, q int32
	var r, s, t, G, H, k, u, v, w, i, j, I, x, y, J, z int32
	var K, L, A, N, O, P int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l&1 != 0 {
		m.StepsLeft = c
		return -1
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l&4 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = B
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = o & 64
	e = n + l2
	if uint32(e) <= uint32(f) {
		goto g
	}
	if p != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn5417(m, b, e&-8+24)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E & -513
	k = h
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(u) <= uint32(f) {
		goto b
	}
	v = u - f
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, k+f+16, int32(0), v)
b:
	if l2 != 0 {
		goto h
	}
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	n = f
	goto f
g:
	if p != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(w) < 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + -1
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	j = Fn5415(m, i&-8+24)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	y = j + 16
	if i == x {
		goto k
	}
	base.MemoryCopy(m, y, b+16, i)
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(J)
	z = j
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	goto b
c:
	m.StepsLeft = c - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(q) {
		goto m
	}
	r = q
n:
	s = r + 1
	if s == 0 {
		goto o
	}
	t = 16
	base.MemoryCopy(m, g+t, b+t, s)
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		k = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + -1
	k = g
	goto d
a:
	m.StepsLeft = c
	return 0
m:
	r = e
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o & -577
	z = b
	goto l
h:
	if l2 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, K+L+16, l1, l2)
p:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(A)+12))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(A+N)+16)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P + l2
	m.StepsLeft = c
	return l2
}
func Fn726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, h, p, l, c, z, i, q, g, r, A, s, t, u, B, j int32
	var v, X, Y, Z, aa, ab, ac, k, w, ad, C, D, ae, E, af, F int32
	var G, ag, ah, ai, aj, ak, H, d, I, al, am, an, ao, ap, J, K int32
	var x, L, n, N, O, aq, ar, e, as, at, au, av, P, aw, ax, Q int32
	var R, y, S, o, T, U, ay, az, f int32
	var V int64
	W = m.G0
	h = W - 16
	m.G0 = h
	V = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	p = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		f = p
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c == 0 {
		f = p
		goto a
	}
	if l1 != 0 {
		goto f
	}
	z = 1
g:
	q = l0
	r = h + 8
	s = z
	u = h
	i = q
	g = r
	A = s
	t = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto i
	}
	B = g
	j = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(B)))
	if v == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+16))
	B = v
	j = X + j
	goto j
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return f
f:
	z = 2
	goto g
l:
	f = 0
	goto a
k:
	k = 0
	if j == k {
		f = k
		goto a
	}
	if l != c+8 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if w < 1 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+112))
	C = ad - w
	if C == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+100))
	base.MemoryCopy(m, D, D+w, C)
o:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(j) <= uint32(ae-E) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+116))
	F = E + j + af
	G = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ag&1 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ah = Fn5423(m, G, F)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	H = ah
q:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		f = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+100))
	am = *(*int32)(unsafe.Add(a, uint32(c)+112))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, al+am, an, I)
r:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ao + ap
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	n = K
d:
	if n != 0 {
		O = n
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto u
	}
	O = N
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aq
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn717(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
i:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, i, g, t, 0, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	switch aa {
	case 0:
		f = p
		goto a
	case 1:
		goto l
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	q = ac
	r = t
	s = 0
	u = g
	i = q
	g = r
	A = s
	t = u
	goto h
b:
	m.StepsLeft = b
	return 0
m:
	if l != c+20 {
		f = k
		goto a
	}
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		f = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	P = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, as, at)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if P < 1 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ax + P
w:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	o = R
e:
	if o != 0 {
		U = o
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if T == 0 {
		goto z
	}
	U = T
y:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ay
z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn717(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto v
p:
	m.StepsLeft = b - 1
	aj = Fn5417(m, G, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	H = aj
	goto q
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		n = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = x
	n = x
	goto d
x:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S == 0 {
		o = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	o = y
	goto e
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, c, n, h, o, G, p, i, H, I, q, J, K, j, L int32
	var N, r, O, P, k, s, t, Q, R, S, u, T, v, w, x, U int32
	var V, d, e, f, g, W, y, z, X, A, Y, B, C, Z, D, aa int32
	var ab, E int32
	l = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(n)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = -5
	if uint32(o) < uint32(h+o) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	d = p
	e = l
	f = n
	g = p
c:
	m.StepsLeft = b - 1
	Fn3421(m, f, e, 0, d, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto d
h:
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
k:
	if h == 1 {
		goto b
	}
	j = l0 + 64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L != 4 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
m:
	if uint32(h) < 3 {
		goto b
	}
	k = l0 + 80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s == 6 {
		goto n
	}
	if s == 1 {
		u = 0
		goto e
	}
	t = 3
	m.StepsLeft = b - 1
	Q = Fn3453(m, k, c+8, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto f
	}
	d = 5
	e = t
	f = 9
	g = k
	goto c
a:
	m.StepsLeft = b
	return
j:
	q = 1
	m.StepsLeft = b - 1
	J = Fn3453(m, i, c+12, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto k
	}
	d = 4
	e = q
	f = 9
	g = i
	goto c
l:
	r = 2
	m.StepsLeft = b - 1
	O = Fn3446(m, j, c+4, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	d = 0
	e = r
	f = 9
	g = j
	goto c
f:
	if h != 4 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch T + -2 {
	case 0:
		goto o
	case 1:
		v = 1
		goto g
	default:
	}
	w = 4
	x = l0 + 96
	m.StepsLeft = b - 1
	U = Fn3443(m, x, c+3, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	d = 2
	e = w
	f = 9
	g = x
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	u = S
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(v)
	goto b
o:
	v = 0
	goto g
i:
	A = 16
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != 0 {
		goto p
	}
	C = 0
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	m.StepsLeft = b - 1
	D = Fn740(m, y+A, z, l2, Y, C, Z, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	ab = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ab&64 != 0 {
		goto r
	}
	E = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto d
p:
	C = B + A
	goto q
r:
	E = 6
	goto s
}
func Fn896(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, j, k, l, y, f, z, A, n, B, C, g, o, p, D int32
	var q, E, e, F, r, s, G, c, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, t, h, Z, aa, u, ab, ac int32
	var ad, ae, af, ag, ah int32
	var ai, aj, v, ak, al, am, an, ao, i, ap, aq, ar, as, at, au, av int64
	var aw, w int64
	x = m.G0
	d = x - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) < 2 {
		goto g
	}
	k = 1
	l = 0
	m.StepsLeft = b - 1
	Fn3420(m, l, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = l
	o = 0
	p = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, p, g, 0, g, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	s = Fn873(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn643(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s
	ak = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn608(m, c, ak)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn5201(m, 11)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8425467, 7, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8422626, 7, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8416212, 5, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8394427, 4, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ao = Fn596(m, al, am, an, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8394319, 4, base.I32_wrap_i64(ao))
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8450928, 3, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8445640, 4, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(c)))
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if i&3 != 0 {
		goto i
	}
	ar = base.I64_rem_s(i, int64(400))
	t = 8643424
	as = base.I64_rem_s(i, int64(100))
	if as != 0 {
		h = t
		goto d
	}
	if ar == 0 {
		h = t
		goto d
	}
i:
	h = 8643488
d:
	at = int64(*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(ap)<<2))))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8394311, 4, base.I32_wrap_i64(aq+at+-1))
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(c)))
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	w = Fn595(m, au, av, aw)
	a = m.M
	b = m.StepsLeft
	if 0 <= w {
		goto j
	}
	u = 8449684
k:
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8394432, 7, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8469075, 5, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn3485(m, l1, 0, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn644(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	goto c
f:
	q = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	m.StepsLeft = b - 1
	F = Fn6931(m, e, q)
	a = m.M
	b = m.StepsLeft
	if F == q {
		goto l
	}
	m.StepsLeft = b - 1
	ai = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	v = ai
m:
	m.G0 = e + 16
	r = base.I32_wrap_i64(v)
	goto e
g:
	if j == 0 {
		goto f
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z + -1 {
	case 0:
		goto f
	default:
	case 3:
		goto n
	}
	n = 1
	m.StepsLeft = b - 1
	B = Fn3446(m, f, d+12, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	g = n
	o = f
	p = 9
	goto h
a:
	m.StepsLeft = b
	return
n:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	r = A
	goto e
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	v = aj
	goto m
j:
	aa = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)<<2)+uint32(_consts[17])))
	u = aa
	goto k
}
func Fn903(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, E, al, o, w, am, F, G, an, ao, H, x, ap, aq, I int32
	var ar, as, at, c, au, J, e, av, p, aw, q, ax, r, ay, y, f int32
	var K, L, N, O, z, P, Q, R, A, S, T, az, h, U, V, s int32
	var W, aA, g, aB, t, aC, X, Y, B, C, Z, aa, aD, aE, ab, u int32
	var ac, v, ad, aF, ae, aG, af, ag, aH, i, j, k, l, n, aI, D int32
	var ah, aJ, ai, aK, aL, aM, aj, aN, aO, aP int32
	_ = aK
	ak = m.G0
	d = ak - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 == 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	i = o
	j = o
	k = 1
	l = o
	n = o
d:
	m.StepsLeft = b - 1
	Fn3421(m, k, n, i, j, l)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if ah != 0 {
		goto k
	}
	ai = aJ
l:
	m.StepsLeft = b - 1
	aK = Fn3473(m, l1, ai)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = 16
	m.StepsLeft = b - 1
	aN = Fn897(m, aM+-8, c+aj, V, ap+aj, D, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
g:
	D = s
	goto f
j:
	w = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am != 6 {
		goto m
	}
	H = w
n:
	x = l0 + 64
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq != 6 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = I
p:
	if c != 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, 12))
	V = au
r:
	if E == 2 {
		D = 0
		goto f
	}
	s = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W != 8 {
		ae = W
		goto s
	}
	aA = 0
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if g == aA {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if t == g {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aC&1 == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if X != 0 {
		goto u
	}
	ad = 0
v:
	if ad != 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	ae = aF
s:
	if ae&255 == 1 {
		D = 0
		goto f
	}
	aG = 0
	af = 3
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	if ag != 0 {
		goto w
	}
	i = aG
	j = 19
	k = 9
	l = s
	n = af
	goto d
a:
	m.StepsLeft = b
	return
m:
	F = d + 8
	G = 1
	m.StepsLeft = b - 1
	an = Fn3453(m, w, F, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		H = F
		goto n
	}
	i = 0
	j = 4
	k = 9
	l = w
	n = G
	goto d
i:
	i = 0
	j = 16
	k = 9
	l = x
	n = 2
	goto d
o:
	m.StepsLeft = b - 1
	ar = Fn3453(m, x, d+12, 2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = at
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av != 0 {
		goto x
	}
	U = e - e
y:
	if J == U {
		V = J
		goto r
	}
	goto i
c:
	U = h - e
	goto y
b:
	K = f + -5
	L = f + -4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	z = L + N
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = z
		goto z
	}
	R = O
	A = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	az = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if az != 0 {
		R = T
		A = A + S
		goto A
	}
	h = T
	goto c
x:
	p = c + 17
	if p&3 == 0 {
		f = p
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		h = p
		goto c
	}
	q = c + 18
	if q&3 == 0 {
		f = q
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax == 0 {
		h = q
		goto c
	}
	r = c + 19
	if r&3 == 0 {
		f = r
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ay == 0 {
		h = r
		goto c
	}
	y = c + 20
	if y&3 != 0 {
		h = y
		goto c
	}
	f = y
	goto b
e:
	ad = v
	goto v
t:
	ab = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(u == g)
	if u == g {
		v = ac
		goto e
	}
	if u != 0 {
		ab = u
		goto B
	}
	v = ac
	goto e
u:
	Y = X + 1
	B = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = Y + -1
	Z = 0
	aa = base.B2i32(C != Z)
	if C == Z {
		v = aa
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+284))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+B)))
	if aE != g {
		Y = C
		B = B + 4
		goto C
	}
	v = aa
	goto e
w:
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = aH + 16
	j = 0
	k = 4
	l = s
	n = af
	goto d
k:
	ai = ah
	goto l
}
func Fn904(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, E, al, o, w, am, F, G, an, ao, H, x, ap, aq, I int32
	var ar, as, at, c, au, J, e, av, p, aw, q, ax, r, ay, y, f int32
	var K, L, N, O, z, P, Q, R, A, S, T, az, h, U, V, s int32
	var W, aA, g, aB, t, aC, X, Y, B, C, Z, aa, aD, aE, ab, u int32
	var ac, v, ad, aF, ae, aG, af, ag, aH, i, j, k, l, n, aI, D int32
	var ah, aJ, ai, aK, aL, aM, aj, aN, aO, aP int32
	_ = aK
	ak = m.G0
	d = ak - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 == 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	i = o
	j = o
	k = 1
	l = o
	n = o
d:
	m.StepsLeft = b - 1
	Fn3421(m, k, n, i, j, l)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if ah != 0 {
		goto k
	}
	ai = aJ
l:
	m.StepsLeft = b - 1
	aK = Fn3473(m, l1, ai)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = 16
	m.StepsLeft = b - 1
	aN = Fn897(m, aM+-8, c+aj, V, ap+aj, D, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
g:
	D = s
	goto f
j:
	w = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am != 6 {
		goto m
	}
	H = w
n:
	x = l0 + 64
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq != 6 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = I
p:
	if c != 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, 12))
	V = au
r:
	if E == 2 {
		D = 0
		goto f
	}
	s = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W != 8 {
		ae = W
		goto s
	}
	aA = 0
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if g == aA {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if t == g {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aC&1 == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if X != 0 {
		goto u
	}
	ad = 0
v:
	if ad != 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	ae = aF
s:
	if ae&255 == 1 {
		D = 0
		goto f
	}
	aG = 0
	af = 3
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	if ag != 0 {
		goto w
	}
	i = aG
	j = 19
	k = 9
	l = s
	n = af
	goto d
a:
	m.StepsLeft = b
	return
m:
	F = d + 8
	G = 1
	m.StepsLeft = b - 1
	an = Fn3453(m, w, F, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		H = F
		goto n
	}
	i = 0
	j = 4
	k = 9
	l = w
	n = G
	goto d
i:
	i = 0
	j = 16
	k = 9
	l = x
	n = 2
	goto d
o:
	m.StepsLeft = b - 1
	ar = Fn3453(m, x, d+12, 2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = at
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av != 0 {
		goto x
	}
	U = e - e
y:
	if J == U {
		V = J
		goto r
	}
	goto i
c:
	U = h - e
	goto y
b:
	K = f + -5
	L = f + -4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	z = L + N
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = z
		goto z
	}
	R = O
	A = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	az = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if az != 0 {
		R = T
		A = A + S
		goto A
	}
	h = T
	goto c
x:
	p = c + 17
	if p&3 == 0 {
		f = p
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		h = p
		goto c
	}
	q = c + 18
	if q&3 == 0 {
		f = q
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax == 0 {
		h = q
		goto c
	}
	r = c + 19
	if r&3 == 0 {
		f = r
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ay == 0 {
		h = r
		goto c
	}
	y = c + 20
	if y&3 != 0 {
		h = y
		goto c
	}
	f = y
	goto b
e:
	ad = v
	goto v
t:
	ab = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(u == g)
	if u == g {
		v = ac
		goto e
	}
	if u != 0 {
		ab = u
		goto B
	}
	v = ac
	goto e
u:
	Y = X + 1
	B = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = Y + -1
	Z = 0
	aa = base.B2i32(C != Z)
	if C == Z {
		v = aa
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+284))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+B)))
	if aE != g {
		Y = C
		B = B + 4
		goto C
	}
	v = aa
	goto e
w:
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = aH + 16
	j = 0
	k = 4
	l = s
	n = af
	goto d
k:
	ai = ah
	goto l
}
func Fn918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, ao, F, ap, aq, G, ar, as, H, at, au, av, aw, v, ax int32
	var ay, d, az, p, aA, q, aB, I, r, aC, w, f, J, K, L, N int32
	var x, O, P, Q, y, R, S, aD, j, g, k, aE, T, U, aF, l int32
	var aG, aH, z, V, W, A, X, Y, aI, Z, aa, aJ, aK, e, aL, s int32
	var aM, t, aN, ab, u, aO, B, h, ac, ad, ae, af, C, ag, ah, ai int32
	var D, aj, ak, aP, n, i, o, aQ, al, am, aR, E, aS, aT int32
	_, _, _ = ar, av, aS
	an = m.G0
	c = an - 32
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn876(m, 8397332, 13, ao, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aq&64 != 0 {
		goto g
	}
	G = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	m.StepsLeft = b - 1
	ar = Fn5232(m, l1, 8481361, 4, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(H)+212))
	if at == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	au = *(*int32)(unsafe.Add(a, uint32(H)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	m.StepsLeft = b - 1
	av = Fn5232(m, l1, 8483235, 13, c+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+216))
	switch ax + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
m:
	m.StepsLeft = b - 1
	aS = Fn5232(m, l1, 8485030, 8, c+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	G = 6
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	goto m
k:
	e = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if e&3 == 0 {
		h = e
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aL != 0 {
		goto n
	}
	i = e - e
o:
	m.StepsLeft = b - 1
	o = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	al = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	am = o + 16
	if i == al {
		goto p
	}
	base.MemoryCopy(m, am, e, i)
p:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(am+i))) = uint8(aR)
	E = o
	goto f
j:
	m.StepsLeft = b - 1
	l = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	if z < 0 {
		goto q
	}
	V = 43
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	W = 3600
	A = base.I32_div_s(z, W)
	X = 31
	Y = A >> (uint(X) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A ^ Y - Y
	aI = base.I32_div_s(base.I32_extend16_s(z-A*W), int32(60))
	Z = base.I32_extend16_s(aI)
	aa = Z >> (uint(X) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z ^ aa - aa
	m.StepsLeft = b - 1
	aJ = Fn536(m, l+16, 7, 8512553, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aJ
	E = l
	goto f
l:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+64))
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if d&3 == 0 {
		f = d
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if az != 0 {
		goto s
	}
	g = d - d
t:
	m.StepsLeft = b - 1
	k = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	T = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	U = k + 16
	if g == T {
		goto u
	}
	base.MemoryCopy(m, U, d, g)
u:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(U+g))) = uint8(aF)
	E = k
	goto f
d:
	g = j - d
	goto t
c:
	J = f + -5
	K = f + -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	N = J + L
	x = K + L
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = x
		goto v
	}
	Q = N
	y = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = Q + R
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aD != 0 {
		Q = S
		y = y + R
		goto w
	}
	j = S
	goto d
s:
	p = d + 1
	if p&3 == 0 {
		f = p
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		j = p
		goto d
	}
	q = d + 2
	if q&3 == 0 {
		f = q
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aB == 0 {
		j = q
		goto d
	}
	I = 3
	r = d + I
	if r&I == 0 {
		f = r
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC == 0 {
		j = r
		goto d
	}
	w = d + 4
	if w&3 != 0 {
		j = w
		goto d
	}
	f = w
	goto c
q:
	V = 45
	goto r
e:
	i = n - e
	goto o
b:
	ac = h + -5
	ad = h + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	C = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = C
		goto x
	}
	ai = af
	D = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aP != 0 {
		ai = ak
		D = D + aj
		goto y
	}
	n = ak
	goto e
n:
	s = e + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aM == 0 {
		n = s
		goto e
	}
	t = e + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aN == 0 {
		n = t
		goto e
	}
	ab = 3
	u = e + ab
	if u&ab == 0 {
		h = u
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aO == 0 {
		n = u
		goto e
	}
	B = e + 4
	if B&3 != 0 {
		n = B
		goto e
	}
	h = B
	goto b
}
func Fn987(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, d, o, p, e, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, f, R, S, T, g, h, U, V int32
	var W, X, Y, Z, aa, ab, ac, i int64
	_, _, _, _, _, _, _, _, _, _, _ = l, r, u, x, A, D, G, J, O, R, U
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	m.StepsLeft = c - 1
	l = Fn5232(m, l1, 8471597, 11, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		e = 6
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	e = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	h = 8471665
d:
	m.StepsLeft = c - 1
	U = Fn5232(m, l1, h, 11, b)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(W)
	m.StepsLeft = c - 1
	r = Fn5232(m, l1, 8394563, 1, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(X)
	m.StepsLeft = c - 1
	u = Fn5232(m, l1, 8462866, 1, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Y)
	m.StepsLeft = c - 1
	x = Fn5232(m, l1, 8513759, 1, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Z)
	m.StepsLeft = c - 1
	A = Fn5232(m, l1, 8470412, 1, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aa)
	m.StepsLeft = c - 1
	D = Fn5232(m, l1, 8468903, 1, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ab)
	m.StepsLeft = c - 1
	G = Fn5232(m, l1, 8435482, 1, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int64)(unsafe.Add(a, uint32(I)+48))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_div(base.F64_convert_i64_s(ac), float64(1e+06))
	m.StepsLeft = c - 1
	J = Fn5232(m, l1, 8476363, 1, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	m.StepsLeft = c - 1
	O = Fn5232(m, l1, 8401557, 6, b)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(Q)+72))
	if i == -9999999 {
		f = 2
		goto e
	}
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(i)
	f = 4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	m.StepsLeft = c - 1
	R = Fn5232(m, l1, 8411500, 4, b)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto f
	}
	g = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = 8471597
	goto d
a:
	m.StepsLeft = c
	return
f:
	g = 3
	goto g
}
func Fn1126(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var E, e, f, c, i, o, F, p, q, r, s, t, j, u, v, G int32
	var w, H, g, h, x, y, z, I, J, d, k, A, l, B, C, D int32
	var K, n, L int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 0 {
		e = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = l0 + e
			if e != 908 {
				u = f + 8
				v = *(*int32)(unsafe.Add(a, uint32(f+12)))
				G = *(*int32)(unsafe.Add(a, uint32(u)))
				w = 1
				H = *(*int32)(unsafe.Add(a, uint32(f+1596)))
				*(*int32)(unsafe.Add(a, uint32(u))) = int32(uint32(v&2147483646|G&-2147483648)>>(uint(w)%32)) ^ H ^ (0-v&w)&-1727483681
				e = e + 4
				continue
			}
			break
			break
		}
		c = f + 12
		i = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = c + -4
			F = *(*int32)(unsafe.Add(a, uint32(o)))
			p = F & -2147483648
			q = *(*int32)(unsafe.Add(a, uint32(c+-912)))
			if i != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				j = 1
				*(*int32)(unsafe.Add(a, uint32(o))) = int32(uint32(t&2147483646|p)>>(uint(j)%32)) ^ (0-t&j)&-1727483681 ^ q
				c = c + 4
				i = i + j
				continue
			}
			break
			break
		}
		r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		s = 1
		*(*int32)(unsafe.Add(a, uint32(c+-4))) = int32(uint32(r&2147483646|p)>>(uint(s)%32)) ^ (0-r&s)&-1727483681 ^ q
	} else {
		g = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = l0 + g
			if g == 908 {
				break
			}
			x = h + 8
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = 1
			I = *(*int32)(unsafe.Add(a, uint32(h+1596)))
			J = *(*int32)(unsafe.Add(a, uint32(h+12)))
			*(*int32)(unsafe.Add(a, uint32(x))) = (0-y&z)&-1727483681 ^ I ^ int32(uint32(J&2147483646|y&-2147483648)>>(uint(z)%32))
			g = g + 4
			continue
			break
		}
		d = h + 12
		k = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			A = d + -4
			l = *(*int32)(unsafe.Add(a, uint32(A)))
			B = l & -2147483648
			C = *(*int32)(unsafe.Add(a, uint32(d+-912)))
			if k != 0 {
				n = 1
				L = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(A))) = (0-l&n)&-1727483681 ^ int32(uint32(L&2147483646|B)>>(uint(n)%32)) ^ C
				d = d + 4
				k = k + n
				continue
			}
			break
			break
		}
		D = 1
		K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(d+-4))) = (0-l&D)&-1727483681 ^ int32(uint32(K&2147483646|B)>>(uint(D)%32)) ^ C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, am, l, an, ao, ap, aq, ar, d, I, as, at, au, av, J, K int32
	var aw, ax, ay, az, L, N, aA, aB, n, aC, aD, aE, g, aF, O, aG int32
	var e, P, aH, Q, aI, c, w, x, aJ, o, R, p, aK, y, z, S int32
	var q, i, aL, T, U, aM, V, h, r, aN, aO, aP, W, aQ, X, aR int32
	var Y, Z, s, aS, aT, A, aa, aU, aV, B, C, aW, ab, D, ac, t int32
	var u, aX, ad, aY, aZ, ae, E, af, F, ag, a0, a1, a2, ah, a3, ai int32
	var a4, aj, ak, v, a5, a6, G, j, a7, a8, k, a9, al, ba, f int32
	_ = aU
	H = 0
	am = m.G0
	l = am - 16
	m.G0 = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch an + -7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		f = H
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return f
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 47 < w {
		goto r
	}
	if w != 45 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32((aJ+-58)&255) < 246 {
		goto d
	}
r:
	o = l1 + 16
	R = l + 12
	p = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = base.B2i32(aK == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(o+y))))
	if uint32(x) < 2 {
		goto s
	}
	if z == 48 {
		h = p
		goto b
	}
s:
	S = x - y
	if 10 < S {
		h = p
		goto b
	}
	if z < 51 {
		goto t
	}
	if S == 10 {
		h = p
		goto b
	}
t:
	q = y + 1
	i = z + -48
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	if x != q {
		goto v
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aL != 45 {
		goto w
	}
	T = 0
	if i+-1 < T {
		h = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - i
x:
	h = 1
b:
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aN&4 == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aO) <= uint32(r) {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = aP + r<<4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aQ != 0 {
		A = W
		goto h
	}
g:
	A = 0
h:
	j = A
i:
	if j == 0 {
		f = H
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a7 == 10 {
		goto z
	}
	k = j
A:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if a9 == 0 {
		f = k
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
	f = k
	goto a
p:
	if l1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ao = Fn5115(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	d = ao
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(I)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+40))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, d, 2, l3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au != 0 {
		goto C
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, d, J, l3)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		e = J
		goto e
	}
C:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	m.StepsLeft = b - 1
	n = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, N, d, L, l3, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if n == 0 {
		e = L
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aD == 10 {
		goto D
	}
	g = n
E:
	if g == l4 {
		e = g
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aF == 0 {
		e = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aG + 1
	e = g
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		f = e
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		f = e
		goto a
	}
	if P&128 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	f = e
	goto a
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aq&64 != 0 {
		d = l1
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar + 1
	d = l1
	goto j
c:
	m.StepsLeft = b
	return 0
D:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	g = aE + 8
	goto E
F:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	f = e
	goto a
q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0&4 == 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a1) <= uint32(l2) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = a2 + l2<<4
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if a3 != 0 {
		G = ah
		goto l
	}
k:
	G = 0
l:
	j = G
	goto i
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa != 0 {
		B = aa
		goto H
	}
	m.StepsLeft = b - 1
	aU = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = aV
H:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C+(aW|B)<<2)))
	if ab == -1 {
		goto m
	}
	D = C + ab
	ac = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ac == l1 {
		F = D
		goto n
	}
	t = D
	u = ac
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aX != B {
		goto f
	}
	if u == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad != aY {
		goto f
	}
	m.StepsLeft = b - 1
	aZ = Fn7207(m, u+16, l1+16, ad)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		F = t
		goto n
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ae == -1 {
		goto m
	}
	E = C + ae
	af = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if af != l1 {
		t = E
		u = af
		goto I
	}
	F = E
n:
	ag = F
J:
	j = ag
	goto i
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
	V = (aM + -48) & 255
	if 9 < uint32(V) {
		h = p
		goto b
	}
	q = q + 1
	i = i*10 + V
	goto u
w:
	U = 0
	if i < U {
		h = U
		goto b
	}
	goto x
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = X + (aR|r)<<2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto g
	}
	s = X + Z
	aS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aS != r {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aT == 0 {
		A = s
		goto h
	}
L:
	Y = s + 12
	goto K
m:
	ag = 0
	goto J
G:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = ai + (a4|l2)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto k
	}
	v = ai + ak
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a5 != l2 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if a6 == 0 {
		G = v
		goto l
	}
N:
	aj = v + 12
	goto M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	k = a8 + 8
	goto A
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, l, G, n, H, f, o, I, p, q, r, s, J, e, K int32
	var L, N, O, d, g, t, u, v, P, Q, R, S, w, T, U, V int32
	var W, X, x, y, Y, z, h, A, Z, aa, ab, ac, i, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, B, C, am, D, j, E, an, ao, ap, aq int32
	var k, ar int32
	_, _, _ = ae, ai, ak
	F = m.G0
	c = F - 48
	m.G0 = c
	l = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == l {
		goto g
	}
	n = 1
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	p = f
	q = f
	r = l
	s = f
h:
	m.StepsLeft = b - 1
	Fn3421(m, r, p, 0, q, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = N
	g = O
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto c
	}
	t = 8
	u = d + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == t {
		goto k
	}
	if v == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch S + -6 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B != 10 {
		D = d
		j = B
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	j = am
n:
	E = j & 255
	if E != 0 {
		goto o
	}
	k = 8464064
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8432032, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	d = d + (L<<1&8 ^ 24)
	g = g + -1
	goto j
g:
	o = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 7 {
		goto i
	}
	p = 1
	q = 6
	r = 9
	s = o
	goto h
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	ak = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
m:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	m.StepsLeft = b - 1
	ai = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, w, c+32, 19)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if X&254 == 4 {
		goto q
	}
p:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 10 {
		z = d
		h = x
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	h = Y
r:
	A = h & 255
	if A != 0 {
		goto s
	}
	i = 8464064
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8432032, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	ae = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	if A == 8 {
		Z = *(*int32)(unsafe.Add(a, uint32(z)))
		aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		i = ab + 16
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn3416(m, h&255)
	a = m.M
	b = m.StepsLeft
	i = ac
	goto f
o:
	if E == 8 {
		an = *(*int32)(unsafe.Add(a, uint32(D)))
		ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		k = ap + 16
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn3416(m, j&255)
	a = m.M
	b = m.StepsLeft
	k = aq
	goto e
}
func Fn1363(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, c, s, T, t, U, u, v, w, x, k, V, y, z, W, X int32
	var A, B, C, D, Y, Z, d, E, aa, e, ab, F, f, G, H, ac int32
	var ad, ae, l, I, J, g, n, h, af, ag, ah, ai, o, i, K, p int32
	var L, N, aj, ak int32
	var O, q, P, r, al, j, Q, R int64
	S = m.G0
	c = S - 32
	m.G0 = c
	s = 1
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T == s {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	Fn3420(m, t, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	A = u
	B = s
	C = u
h:
	D = 0
	m.StepsLeft = a - 1
	Fn3421(m, B, A, D, D, C)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	E = 0
	if E < d {
		goto i
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555974, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
j:
	Z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	d = Z
	goto c
g:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v+-12)))
	x = *(*int32)(unsafe.Add(b, uint32(v+-16)))
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V != 4 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = y
	d = y
	goto c
a:
	m.StepsLeft = a
	return
k:
	z = 1
	m.StepsLeft = a - 1
	W = Fn3446(m, k, c+28, z)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto j
	}
	A = z
	B = 9
	C = k
	goto h
i:
	m.StepsLeft = a - 1
	e = Fn5415(m, d&2147483640+24)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	F = e + 16
	f = E
	O = 0
	G = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = f + 8
	if uint32(d) < uint32(H) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[21]))
	if ae != 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(b, uint32(c)+8))
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l != 8 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(e+f+16))) = q
	f = H
	O = q
	G = l
	goto l
d:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	g = f
	n = I
	r = P
	h = J
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch n {
	case 0:
		goto o
	default:
	}
	o = g
	j = r
	i = h
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(b, uint32(F+o))) = uint8(j)
	K = i + -1
	Q = int64(uint64(j) >> 8)
	p = o + 1
	if uint32(p) < uint32(d) {
		o = p
		j = Q
		i = K
		goto p
	}
	L = p
	R = Q
	N = K
r:
	g = L
	n = 0
	r = R
	h = N
	goto f
n:
	I = 1
	P = q
	J = l
	goto e
m:
	I = 0
	P = O
	J = G
	goto e
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	aj = 0
	*(*uint8)(unsafe.Add(b, uint32(F+d))) = uint8(aj)
	goto b
o:
	if uint32(d) <= uint32(g) {
		goto s
	}
	af = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+16))
	al = *(*int64)(unsafe.Add(b, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(b, _consts[21]))
	if ai != 0 {
		goto d
	}
	n = 1
	r = al
	h = ah
	goto f
q:
	L = g + h
	R = j
	N = i
	goto r
}
func Fn1424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, j, B, k, f, C, D, l, E, F, g, G, H, n, I int32
	var J, h, K, L, o, N, O, p, q, r, P, Q, R, i, S, e int32
	var d, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, s, t, af int32
	var ag, u, v, w, x, y, z, ah int32
	_, _ = W, af
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2147483647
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
	k = 0
	p = 1
	q = k
	r = k
f:
	w = p
	x = 0
	y = q
	z = r
g:
	m.StepsLeft = b - 1
	Fn3421(m, w, y, 0, x, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	w = 9
	x = 4
	y = u
	z = v
	goto g
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	f = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 6 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
j:
	g = l0 + 64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G != 6 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
l:
	if j == 2 {
		goto c
	}
	h = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K != 4 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	goto c
a:
	m.StepsLeft = b
	return
i:
	l = 1
	m.StepsLeft = b - 1
	E = Fn3453(m, f, c+24, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		u = l
		v = f
		goto d
	}
	goto j
k:
	n = 2
	m.StepsLeft = b - 1
	I = Fn3453(m, g, c+28, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		u = n
		v = g
		goto d
	}
	goto l
m:
	o = 3
	m.StepsLeft = b - 1
	N = Fn3446(m, h, c+20, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	p = 9
	q = o
	r = h
	goto f
h:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != 0 {
		goto n
	}
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b - 1
	W = Fn5239(m, i, U, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	if e < 2 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1422(m, Y, d, l1, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	if -1 < e {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1423(m, aa, d, l1, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		s = 6
		t = i
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 262
	t = ae
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	af = Fn5239(m, t, 0, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1432(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, r, N, s, O, k, l, P, t, u, Q, R, v, w, x int32
	var y, S, T, i, U, V, j, n, f, W, z, A, X, B, g, c int32
	var Y, C, o, Z, aa, ab, p, D, E, h, F, G, ac, H, e, ad int32
	var I, q, ae, J, K, af, ag int32
	_ = W
	L = m.G0
	d = L - 16
	m.G0 = d
	r = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N == r {
		goto e
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	v = k
	w = k
	x = r
	y = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, x, v, 0, w, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = T
	goto d
e:
	l = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	i = t
	goto d
a:
	m.StepsLeft = b
	return
i:
	u = 1
	m.StepsLeft = b - 1
	Q = Fn3453(m, l, d+12, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto h
	}
	v = u
	w = 4
	x = 9
	y = l
	goto f
g:
	j = i + 16
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = base.B2i32(uint32(j+n) <= uint32(f))
	if uint32(j+n) <= uint32(f) {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((z+-123)&255) < 181 {
		goto c
	}
	A = z & 255
	if uint32(A+-58) < 7 {
		goto c
	}
	if 5 < uint32(A+-91) {
		f = f + 1
		goto j
	}
c:
	if uint32(j+n) <= uint32(f) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8417170, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	c = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if g == C {
		goto l
	}
	base.MemoryCopy(m, o, B+16, g)
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(o+g))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	p = ab
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = c + p
	E = D + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if h != 57 {
		goto n
	}
	F = 48
o:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	G = p + -1
	if G != 0 {
		p = G
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = ac + 1
	m.StepsLeft = b - 1
	e = Fn5415(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == I {
		goto p
	}
	base.MemoryCopy(m, e+17, o, q)
p:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(e+16+q+1))) = uint8(ae)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J == 48 {
		goto q
	}
	K = J
r:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(K)
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ag = h + 1
	*(*uint8)(unsafe.Add(a, uint32(D+15))) = uint8(ag)
	goto b
n:
	if h == 122 {
		goto t
	}
	if h != 90 {
		goto s
	}
t:
	F = h + -25
	goto o
q:
	K = 49
	goto r
}
func Fn1488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, n, o, s, d, p, k, z, A, c, B, t, l, h, e, i int32
	var C, D, E, u, q, v, F, G, f, H, I, j, J, K, g, L int32
	var w, x, N, O, r int32
	if l0 == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[6]))
		m.StepsLeft = b
		return y
	}
	n = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = n + o
	d = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = n + d
	if uint32(s) <= uint32(p) {
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if k == 0 {
		goto a
	}
	if k == 34 {
		goto a
	}
	if k == 39 {
		goto a
	}
	if k == 92 {
		goto a
	}
	d = d + 1
	goto g
b:
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b - 1
	c = Fn5419(m, 2, o-d, d&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o<<1 - d
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if d == t {
		goto i
	}
	base.MemoryCopy(m, l, n, d)
i:
	h = p
	e = l + d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(h) {
		goto k
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == 92 {
		goto d
	}
	if i == 34 {
		goto d
	}
	if i == 39 {
		goto d
	}
	if i != 0 {
		u = i
		q = e
		goto e
	}
	C = 12380
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	v = e + 2
l:
	h = h + 1
	e = v
	goto j
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z&64 != 0 {
		r = l0
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 1
	m.StepsLeft = b
	return l0
c:
	m.StepsLeft = b
	return 0
k:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = e - l
	if uint32(G-f) < 17 {
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn5417(m, c, f&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K & -513
	m.StepsLeft = b
	return j
e:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(u)
	v = q + 1
	goto l
d:
	D = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = E
	q = e + 1
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	r = c
	goto b
f:
	m.StepsLeft = b - 1
	g = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = f + 1
	if x == w {
		goto n
	}
	base.MemoryCopy(m, g+16, l, x)
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		r = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + -1
	m.StepsLeft = b
	return g
}
func Fn1505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aB, O, P, aC, d, Q, u, R, c, aD, o, aE, p, aF, S int32
	var q, aG, v, f, T, U, V, W, w, X, Y, Z, x, aa, ab, aH int32
	var j, e, aI, aJ, y, aK, aL, z, A, aM, aN, aO, aP, k, aQ, aR int32
	var ac, aS, aT, aU, aV, B, C, D, ad, ae, af, ag, ah, E, aW, aX int32
	var aY, aZ, g, a0, ai, a1, a2, F, G, H, aj, ak, al, am, an, I int32
	var a3, a4, a5, r, a6, s, a7, ao, t, a8, J, h, ap, aq, ar, as int32
	var K, at, au, av, L, aw, ax, a9, l, i, n, ba, ay, az, bb, aA int32
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if N != 1 {
		goto o
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aB == 48 {
		goto p
	}
	O = l1
q:
	d = O
r:
	Q = 0
	u = d + 16
	if d != 0 {
		goto s
	}
	R = Q
t:
	m.StepsLeft = b - 1
	c = Fn7096(m, l0, R)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		aA = Q
		goto i
	}
	if d == 0 {
		goto g
	}
	if c&3 == 0 {
		f = c
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 0 {
		goto u
	}
	e = c - c
v:
	aI = 1
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(aI)
	if l0 == 6 {
		goto w
	}
	if l0 != 0 {
		goto x
	}
w:
	m.StepsLeft = b - 1
	aJ = Fn7073(m)
	a = m.M
	b = m.StepsLeft
	if uint32(aJ) < 2 {
		goto y
	}
	m.StepsLeft = b - 1
	y = Fn7091(m, 14)
	a = m.M
	b = m.StepsLeft
	aK = 1
	*(*uint16)(unsafe.Add(a, _consts[23])) = uint16(aK)
	if y == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aL = Fn7221(m, y)
	a = m.M
	b = m.StepsLeft
	z = 10170656
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn7221(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn5150(m, y, aL, A, aM)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		z = z + 4
		goto z
	}
A:
	aP = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(aP)
j:
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	if k == 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aQ&64 != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
h:
	if e != 1 {
		goto k
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aT != 67 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b
	return aU
o:
	if uint32(N) < 255 {
		d = l1
		goto r
	}
	P = 0
	m.StepsLeft = b - 1
	Fn6840(m, P, 2, 8470805, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	m.StepsLeft = b
	return 0
p:
	O = 0
	goto q
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return d
i:
	m.StepsLeft = b
	return aA
s:
	R = u
	goto t
g:
	if c&3 == 0 {
		h = c
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 != 0 {
		goto B
	}
	i = c - c
C:
	m.StepsLeft = b - 1
	n = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	az = n + 16
	if i == ay {
		goto D
	}
	base.MemoryCopy(m, az, c, i)
D:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(az+i))) = uint8(bb)
	aA = n
	goto i
c:
	e = j - c
	goto v
a:
	T = f + -5
	U = f + -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	w = U + V
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = w
		goto E
	}
	Z = W
	x = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aH != 0 {
		Z = ab
		x = x + aa
		goto F
	}
	j = ab
	goto c
u:
	o = c + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aE == 0 {
		j = o
		goto c
	}
	p = c + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aF == 0 {
		j = p
		goto c
	}
	S = 3
	q = c + S
	if q&S == 0 {
		f = q
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aG == 0 {
		j = q
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		j = v
		goto c
	}
	f = v
	goto a
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != e {
		goto g
	}
	F = 0
	if e == F {
		I = F
		goto l
	}
	G = u
	H = c
	aj = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ak != al {
		goto H
	}
	am = 1
	an = aj + -1
	if an != 0 {
		G = G + am
		H = H + am
		aj = an
		goto G
	}
	I = F
l:
	if I != 0 {
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a3&64 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	goto f
y:
	aO = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(aO)
	goto A
k:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != e {
		goto m
	}
	B = 0
	if e == B {
		E = B
		goto n
	}
	C = u
	D = c
	ad = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae != af {
		goto J
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		C = C + ag
		D = D + ag
		ad = ah
		goto I
	}
	E = B
n:
	if E != 0 {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&64 != 0 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
K:
	*(*int32)(unsafe.Add(a, _consts[25])) = d
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
	goto f
m:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 22
	ai = g + 16
	if e == 0 {
		goto L
	}
	base.MemoryCopy(m, ai, c, e)
L:
	*(*int32)(unsafe.Add(a, _consts[25])) = g
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+e))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	m.StepsLeft = b
	return g
J:
	E = ae - af
	goto n
H:
	I = ak - al
	goto l
d:
	i = l - c
	goto C
b:
	ap = h + -5
	aq = h + -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 4
	as = ap + ar
	K = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = K
		goto M
	}
	av = as
	L = K
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a9 != 0 {
		av = ax
		L = L + aw
		goto N
	}
	l = ax
	goto d
B:
	r = c + 1
	if r&3 == 0 {
		h = r
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a6 == 0 {
		l = r
		goto d
	}
	s = c + 2
	if s&3 == 0 {
		h = s
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a7 == 0 {
		l = s
		goto d
	}
	ao = 3
	t = c + ao
	if t&ao == 0 {
		h = t
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a8 == 0 {
		l = t
		goto d
	}
	J = c + 4
	if J&3 != 0 {
		l = J
		goto d
	}
	h = J
	goto b
}
func Fn1525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, n, K, o, L, j, k, N, p, q, O, P, r, s, t int32
	var u, Q, v, w, i, x, c, R, y, l, z, e, A, B, C, D int32
	var E, S, F, T, U, V, W, g, X, Y, f, Z, G, H, aa, ab int32
	var h, ac, I int32
	J = m.G0
	d = J - 16
	m.G0 = d
	n = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == n {
		goto e
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	r = j
	s = n
	t = j
	u = j
f:
	m.StepsLeft = b - 1
	Fn3421(m, s, t, 0, r, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	i = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	m.StepsLeft = b - 1
	c = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = 16
	l = c + y
	z = 0
	e = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(z) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	m.StepsLeft = b - 1
	A = Fn730(m, 0, w+y, i, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = 63
	if 255 < uint32(A) {
		goto j
	}
	E = A
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == -1 {
		goto l
	}
	F = E
m:
	*(*uint8)(unsafe.Add(a, uint32(l+B))) = uint8(F)
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = T
	e = C
	goto h
e:
	k = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 6 {
		goto n
	}
	v = k
	goto c
a:
	m.StepsLeft = b
	return
n:
	p = d + 4
	q = 1
	m.StepsLeft = b - 1
	O = Fn3453(m, k, p, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		v = p
		goto c
	}
	r = 4
	s = 9
	t = q
	u = k
	goto f
i:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(U)
	if uint32(e) < uint32(i) {
		goto o
	}
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac&64 != 0 {
		goto p
	}
	I = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto g
j:
	E = D
	goto k
l:
	F = D
	goto m
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y & -513
	h = g
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = e + 1
	if H == G {
		goto r
	}
	base.MemoryCopy(m, f+16, l, H)
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		h = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + -1
	h = f
	goto b
p:
	I = 6
	goto q
}
func Fn1558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, f, y, o, z, j, A, p, U, h, V, W, g, d, X, Y int32
	var i, Z, aa, c, B, e, C, k, q, D, E, ab, r, ac, ad, l int32
	var F, s, G, H, ae, t, n, I, u, J, v, af, w, ag, K, ah int32
	var x, L, N, O, ai, P, Q, aj, R, ak, al, am, S, an int32
	var ao, ap, aq int64
	T = m.G0
	f = T - 32
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(y)+16))
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	if o != z {
		goto e
	}
	j = 0
	A = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if A == j {
		g = j
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn5196(m, A, 8487764, 27)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		g = j
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if U != 6 {
		g = j
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if V&64 != 0 {
		g = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	g = h
a:
	if g != 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(Y)
	ao = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(d)+30)) = aq
	c = d
b:
	B = f + 31
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < e {
		goto f
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(C)
	k = C - e
	q = f + 30
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 10
	E = base.I32_div_u_s(k, D)
	ab = k - E*D | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	r = q + -1
	if 9 < uint32(k) {
		k = E
		q = r
		goto g
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ac)
	t = r
h:
	n = B - t
	I = e + n + 6
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		w = I
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = J + I
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(af) {
		x = u
		L = J
		N = v
		goto j
	}
	w = v
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, w)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = K
	L = ah
	N = w
j:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = N
	O = x + L
	ai = 14927
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(ai)
	P = O + 18
	if n == 0 {
		goto k
	}
	base.MemoryCopy(m, P, t, n)
k:
	Q = P + n
	aj = 8762
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(aj)
	R = Q + 2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, R, c+16, e)
l:
	ak = 14882
	*(*uint16)(unsafe.Add(a, uint32(R+e))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	S = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
d:
	m.G0 = f + 32
	m.StepsLeft = b
	return base.B2i32(o == z)
e:
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		c = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(ad)
	l = e
	F = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = F + -1
	G = 10
	H = base.I32_div_u_s(l, G)
	ae = l - H*G | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ae)
	if 9 < uint32(l) {
		l = H
		F = s
		goto m
	}
	t = s
	goto h
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var aj, ak, K, al, am, an, ao, ap, aq, ar, L, N, O, f, P, C int32
	var Q, D, E, c, F, l, H, G, I, b, e, J, R, S, T, U int32
	var n, o, as, p, i, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var j, q, r, s, t, u, v, w, x, g, y, z, A, k, h, B int32
	var ag, ah, ai int32
	if l1 == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj != 0 {
		ai = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak != 0 {
		goto h
	}
	K = 0
i:
	m.StepsLeft = d
	return K
b:
	m.StepsLeft = d
	return ai
g:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = al
	N = am
	O = an
	f = ao
	P = ap
	C = aq
	Q = ar
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	D = L
	E = N
	c = O
	F = P
	l = Q
	H = 0
	G = 8
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(E) <= uint32(G) {
		goto l
	}
	I = E - G
	R = I
	S = int32(base.Ui32(int32(65535))>>(uint(16-I)%32)) & c
	T = int32(uint32(c)>>(uint(I)%32)) | H
m:
	j = D
	q = R
	r = S
	s = F
	t = l
	u = T
	v = 0
c:
	if j|v != 0 {
		D = j
		E = q
		c = r
		F = s
		l = t
		H = u
		G = v
		goto k
	}
	if f != 0 {
		goto n
	}
	w = 2
	x = j
	g = q
	y = r
	z = 0
	A = s
	k = u
	h = v
	B = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	ag = g - h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + 8
	if uint32(g) < uint32(h) {
		goto o
	}
	ah = k << (uint(ag) % 32)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah | y
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l4))) = z
	ai = w
	goto b
h:
	K = 4
	goto i
n:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(u)
	L = j
	N = q
	O = r
	f = f + -1
	P = s
	C = C + 1
	Q = t
	goto j
q:
	if F != 0 {
		goto r
	}
	U = 0
	w = U
	x = D
	g = J
	y = c
	z = f
	A = U
	k = e
	h = b
	B = l
	goto a
l:
	b = G - E
	e = int32(int64(c<<(uint(b)%32)) | int64(H))
	J = 0
	if b != 0 {
		goto q
	}
	R = J
	S = c
	T = e
	goto m
r:
	n = F + -1
	o = l + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	p = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[31])))
	i = p&128 | D
	if p&192 != 0 {
		goto s
	}
	if i == 0 {
		goto t
	}
	w = 3
	x = i
	g = J
	y = c
	z = f
	A = n
	k = e
	h = b
	B = o
	goto a
u:
	ae = 0
	af = 3
	if b == 2 {
		w = af
		x = i
		g = ae
		y = c
		z = f
		A = n
		k = e
		h = b
		B = o
		goto a
	}
	if b == 8 {
		w = af
		x = i
		g = ae
		y = c
		z = f
		A = n
		k = e
		h = b
		B = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	j = i
	q = 0
	r = c
	s = n
	t = o
	u = e
	v = b
	goto c
d:
	j = 0
	q = aa
	r = ab
	s = n
	t = o
	u = ac
	v = ad
	goto c
e:
	aa = 0
	ab = X
	ac = Y
	ad = Z
	goto d
s:
	if i != 0 {
		goto u
	}
	X = c
	Y = e
	Z = b
	goto e
t:
	if !(uint32(b) < 6) {
		V = b + -6
		X = 0
		Y = int32(int64(p<<(uint(V)%32)) | int64(e))
		Z = V
		goto e
	}
	W = 6 - b
	aa = W
	ab = p & int32(base.Ui32(int32(63))>>(uint(b)%32))
	ac = int32(uint32(p)>>(uint(W)%32)) | e
	ad = 0
	goto d
o:
	ah = int32(uint32(k) >> (uint(h-g) % 32))
	goto p
}
func Fn1623(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, p, G, f, q, H, g, I, J, K, L, N, r, s int32
	var t, u, h, i, O, v, P, Q, j, k, l, n, R, w, x, d int32
	var S, T, U, V, W, o, y, X, e, Y, Z, aa, ab, ac, ad, ae int32
	var z, af, ag, A, ah, B, ai, aj, ak, al, C, am, an, ao, D, ap int32
	var aq, ar int32
	_ = ad
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F == 2 {
		goto e
	}
	p = 2
	m.StepsLeft = b - 1
	Fn3420(m, p, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	j = 1
	k = f
	l = f
	n = f
b:
	m.StepsLeft = b - 1
	Fn3421(m, j, l, 0, k, n)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if S&1 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	T = Fn5420(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = T
h:
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, o, x+16, d)
i:
	y = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i)+56)))
	m.StepsLeft = b - 1
	e = Fn714(m, i, o, d, y, X&y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	aa = Fn4845(m, e, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ac = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ad = Fn3473(m, l1, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	Fn3556(m, af, z, 8407604, 6, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + -1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn3561(m, ai, B, 8516785, 4, aj, ak)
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
	Fn3558(m, am, C, 8460325, 7, an)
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
	Fn3558(m, ap, D, 8469272, 10, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
e:
	q = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 9 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	if I == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, _consts[35]))
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	r = 1
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	if s != 0 {
		goto k
	}
	t = 9
l:
	if s != 0 {
		goto m
	}
	u = 14
n:
	j = t
	k = u
	l = r
	n = q
	goto b
a:
	m.StepsLeft = b
	return
d:
	h = l0 + 64
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 6 {
		goto o
	}
	w = h
	goto c
k:
	t = r
	goto l
m:
	u = 0
	goto n
o:
	v = 2
	m.StepsLeft = b - 1
	P = Fn3453(m, h, c, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		w = c
		goto c
	}
	j = 9
	k = 4
	l = v
	n = h
	goto b
g:
	m.StepsLeft = b - 1
	V = Fn5415(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = V
	goto h
}
func Fn1625(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, j, x, f, g, y, z, k, A, B, h, C, D, l int32
	var E, F, n, o, p, q, r, s, G, H, I, J, K, L, N, O int32
	var t, P, Q, i, R, d, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, e, af, ag, u, ah, ai int32
	_ = ad
	v = m.G0
	c = v - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 2 {
		goto g
	}
	j = 2
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	p = 1
	q = f
	r = f
	s = f
h:
	m.StepsLeft = b - 1
	Fn3421(m, p, r, 0, q, s)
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
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8471865, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
k:
	h = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	goto d
a:
	m.StepsLeft = b
	return
e:
	p = 9
	q = 4
	r = n
	s = o
	goto h
j:
	k = 1
	m.StepsLeft = b - 1
	A = Fn3453(m, g, c+12, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		n = k
		o = g
		goto e
	}
	goto k
l:
	l = 2
	m.StepsLeft = b - 1
	E = Fn3453(m, h, c+8, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	n = l
	o = h
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8471865, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	O = *(*int32)(unsafe.Add(a, _consts[36]))
	if O != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	t = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = t
	m.StepsLeft = b - 1
	Fn5199(m, t, 8, 450, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	i = Fn5424(m, 1, 8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	W = Fn5225(m, U, V, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Z = Fn713(m, Y, 9198020)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af&64 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	u = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
q:
	ab = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ad = Fn5247(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1670(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, c, j, y, k, z, g, h, A, B, l, C, D, n, o, p int32
	var q, E, F, G, H, I, J, d, K, f, i, L, N, e, r, O int32
	var P, Q, s, R, t, S, T, U, V, W, X, Y, Z, u, aa, v int32
	var ab, ac, ad, w, ae, af, ag, ah int32
	_ = af
	x = m.G0
	c = x - 32
	m.G0 = c
	j = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y == j {
		goto h
	}
	k = 1
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	n = g
	o = g
	p = j
	q = g
i:
	m.StepsLeft = a - 1
	Fn3421(m, p, n, 0, o, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	F = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a - 1
	H = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	d = Fn1668(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 0
	if d == f {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5198(m, 11246732, d)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		e = f
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if L != 13 {
		e = f
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(i)))
	e = N
d:
	if e == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if r == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	P = m.T0[r].(func(*base.Module, int32) int32)(m, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
j:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if s&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	t = R + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = t
	if t != 0 {
		goto b
	}
	if s&128 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn3477(m, l1, 8448854, 4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8487630, 8, 8449676)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3484(m, l1, 8418981, 7, c+8)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
h:
	h = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = B
	goto f
a:
	m.StepsLeft = a
	return
l:
	l = 1
	m.StepsLeft = a - 1
	C = Fn3453(m, h, c+28, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	n = l
	o = 4
	p = 9
	q = h
	goto i
g:
	W = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	X = Fn1668(m, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3480(m, l1, 8448854, 4, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if u&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)))
	v = aa + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = v
	if v != 0 {
		goto c
	}
	if u&128 == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
c:
	ac = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8487630, 8, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if w == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	af = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c+8, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	m.StepsLeft = a - 1
	Fn3484(m, l1, 8418981, 7, c+8)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
k:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, f int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(c, _consts[37])) = 52
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8519003, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(l3)+8)) = 2
	m.G0 = b + 16
	m.StepsLeft = a
	return -1
}
func Fn1749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, p, e, f, q, r, s, t, u, v, g, w, x, h, y int32
	var z, A, B, i, C, D, j, E, F, k, G, H, I, J, K, L int32
	var N, O, P, Q, l, R, S, T, U, V, W, X, Y, n, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, o int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = q, s, u, w, y, A, C, E, G, I, K, N, P, R, T, V
	_, _, _, _, _, _, _ = X, Z, ab, ad, af, ah, aj
	c = 0
	m.StepsLeft = a - 1
	d = Fn4859(m, 485, c, 8390963, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[38])) = d
	e = -1
	if d == e {
		o = e
		goto b
	}
	f = 1
	m.StepsLeft = a - 1
	q = Fn238(m, 8529365, 15, f, f, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn238(m, 8527735, 17, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn238(m, 8522472, 20, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 16
	m.StepsLeft = a - 1
	w = Fn238(m, 8528812, g, g, 1, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	y = Fn238(m, 8528791, 20, h, h, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn238(m, 8521724, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	C = Fn238(m, 8530904, 22, i, i, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
	m.StepsLeft = a - 1
	E = Fn238(m, 8527721, 13, j, j, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 1
	m.StepsLeft = a - 1
	G = Fn238(m, 8530103, 22, k, k, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn238(m, 8520238, 26, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn238(m, 8525376, 25, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn238(m, 8525349, 26, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn238(m, 8531574, 18, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 1
	m.StepsLeft = a - 1
	R = Fn238(m, 8531622, 18, l, l, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn238(m, 8528029, 18, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn238(m, 8527607, 21, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn238(m, 8521880, 22, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 1
	m.StepsLeft = a - 1
	Z = Fn238(m, 8529493, 17, n, n, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn238(m, 8525137, 17, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn238(m, 8531764, 22, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn238(m, 8525619, 17, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn238(m, 8531787, 22, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn238(m, 8522395, 18, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 0
b:
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, h, j, k, d, p, q, r, s, t, u, v, w, l, x int32
	var g, y, z, A, B, C, e, D, i, E, F, G, H, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T int32
	var U, V int64
	o = m.G0
	c = o - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j | 128
	k = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(q)
	U = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = r
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	t = Fn4820(m, s, d, c+48, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	l = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = -1
	switch t + 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		f = g
	}
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = T&-129 | j&128
		m.G0 = c + 64
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if z == 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn5140(m, c+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(i)
	V = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V
	E = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = E
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	G = Fn4820(m, F, e, c+48, i, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	switch G + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = g
		goto b
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = y | 1
	f = g
	goto b
g:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568526, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = g
	goto b
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if L != 4 {
		f = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	f = 0
	goto b
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, A, ag, ah, ai, n, aj, o, ak, B, p, al, t, e, C int32
	var D, E, F, u, G, H, I, v, J, K, am, i, f, j, an, L int32
	var N, O, ao, q, ap, r, aq, P, s, ar, w, g, Q, R, S, T int32
	var x, U, V, W, y, X, Y, as, k, h, l, at, Z, aa, au, d int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, ab, aE, aF, aG, aH, aI, aJ int32
	var ac, aK, ad, z, aL, ae int32
	af = m.G0
	c = af - 80
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1767(m, A, l4, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ah != 0 {
		goto h
	}
	ae = 0
i:
	m.G0 = c + 80
	m.StepsLeft = b
	return ae
a:
	m.StepsLeft = b
	return 0
h:
	if l1&3 == 0 {
		e = l1
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ai != 0 {
		goto j
	}
	f = l1 - l1
k:
	m.StepsLeft = b - 1
	j = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	L = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	N = j + 16
	if f == L {
		goto l
	}
	base.MemoryCopy(m, N, l1, f)
l:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N+f))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if l2&3 == O {
		g = l2
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ao != 0 {
		goto m
	}
	h = l2 - l2
n:
	m.StepsLeft = b - 1
	l = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aa = l + 16
	if h == Z {
		goto o
	}
	base.MemoryCopy(m, aa, l2, h)
o:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+h))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	ay = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aA = Fn4820(m, az, d, c+64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aC&64 != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aA != -1 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 16
	ac = 0
	m.StepsLeft = b - 1
	Fn6840(m, ac, 2, 8568706, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = ac
g:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ae = z
	goto i
d:
	f = i - l1
	goto k
b:
	C = e + -5
	D = e + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	u = D + E
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = u
		goto q
	}
	I = F
	v = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if am != 0 {
		I = K
		v = v + J
		goto r
	}
	i = K
	goto d
j:
	n = l1 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj == 0 {
		i = n
		goto d
	}
	o = l1 + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ak == 0 {
		i = o
		goto d
	}
	B = 3
	p = l1 + B
	if p&B == 0 {
		e = p
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		i = p
		goto d
	}
	t = l1 + 4
	if t&3 != 0 {
		i = t
		goto d
	}
	e = t
	goto b
e:
	h = k - l2
	goto n
c:
	Q = g + -5
	R = g + -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	T = Q + S
	x = R + S
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = x
		goto s
	}
	W = T
	y = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = W + X
	as = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if as != 0 {
		W = Y
		y = y + X
		goto t
	}
	k = Y
	goto e
m:
	q = l2 + 1
	if q&3 == 0 {
		g = q
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ap == 0 {
		k = q
		goto e
	}
	r = l2 + 2
	if r&3 == 0 {
		g = r
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq == 0 {
		k = r
		goto e
	}
	P = 3
	s = l2 + P
	if s&P == 0 {
		g = s
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ar == 0 {
		k = s
		goto e
	}
	w = l2 + 4
	if w&3 != 0 {
		k = w
		goto e
	}
	g = w
	goto c
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ad&254 != 2 {
		z = 0
		goto g
	}
	z = base.B2i32(ad == 3)
	goto g
}
func Fn1891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, c, w, f, x, y, z, g, A, B int32
	var C, h, D, E, F, i, G, H, I, p, J, K, q, L, N, O int32
	var j, P, Q, R, S, T, k, U, l, V, W, X, n, Y, Z, aa int32
	var o int32
	_ = S
	if l0 == 0 {
		m.StepsLeft = b
		return 2
	}
	if l1 != 0 {
		goto f
	}
	c = 10433448
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == x {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == A {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == D {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == G {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, c, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if O == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == P {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
e:
	m.StepsLeft = b - 1
	S = Fn1838(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if U == k {
		o = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == V {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		o = k
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n == Y {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return o
f:
	d = 0
	if l1 == d {
		e = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		e = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = base.B2i32(v != 0)
b:
	if e == 1 {
		c = l1
		goto g
	}
	o = 10
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ac, n, b, o, ad, ae, y, p, z, af, ag, ah, ai, A, e, q int32
	var r, aj, g, s, B, ak, C, D, E, al, F, am, G, t, an, ao int32
	var ap, H, h, f, i, aq, d, j, k, ar, I, J, K, l, L, u int32
	var v, as, w, N, O, P, at, Q, x, au, R, S, T, U, V, av int32
	var W, aw, X, Y, Z, ax, aa, ay, az, aA, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = ac
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(n) < uint32(l2) {
		goto h
	}
	m.StepsLeft = c
	return 0
i:
	m.StepsLeft = c
	return 15
h:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if 127 < uint32(b) {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == ad {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae+o))) = uint8(b)
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aA + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	n = ab
	goto g
a:
	goto i
j:
	if b != 58853 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto l
	}
	m.StepsLeft = c
	return 1
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 65510 < uint32(b) {
		g = 65535
		goto c
	}
	if 40891 < uint32(b) {
		goto m
	}
	if 942 <= uint32(b+-164) {
		goto n
	}
	q = -328
	r = 11015600
e:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(r+b<<1+q))))
	g = aj
c:
	s = g & 65535
	if s == 65535 {
		goto o
	}
	if uint32(A) < uint32(e+2) {
		goto a
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 65535
	D = 190
	E = base.I32_div_u_s(s&C, D)
	al = E + -127
	*(*uint8)(unsafe.Add(a, uint32(ak+e))) = uint8(al)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + B
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = F + am
	t = s - E*D
	if 62 < uint32(t&C) {
		goto p
	}
	an = t | 64
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(an)
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(af) < uint32(p+z) {
		goto a
	}
	if p == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+z, y, p)
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + ai
	goto b
o:
	if uint32(A) < uint32(e+4) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 59335 {
		w = 7457
		goto r
	}
	H = 0
	h = 207
	f = H
	i = H
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(i) < uint32(h) {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[45])))
	I = f
	J = aq
t:
	u = J
	v = I
f:
	as = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[46])))
	w = as + b - u
r:
	N = 12600
	O = base.I32_div_u_s(w, N)
	P = -127
	at = O + P
	*(*uint8)(unsafe.Add(a, uint32(ap+e))) = uint8(at)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + x
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = w - O*N
	S = 65535
	T = 1260
	U = base.I32_div_u_s(R&S, T)
	V = 48
	av = U | V
	*(*uint8)(unsafe.Add(a, uint32(Q+au))) = uint8(av)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + x
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = R - U*T
	Y = 10
	Z = base.I32_div_u_s(X&S, Y)
	ax = Z + P
	*(*uint8)(unsafe.Add(a, uint32(W+aw))) = uint8(ax)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = X - Z*Y | V
	*(*uint8)(unsafe.Add(a, uint32(aa+ay))) = uint8(az)
	goto b
m:
	if uint32(b) < 57344 {
		g = 65535
		goto c
	}
	if b == 65510 {
		g = 65535
		goto c
	}
	q = -114688
	r = 11083792
	goto e
n:
	if uint32(b) <= 7742 {
		g = 65535
		goto c
	}
	q = -15486
	r = 11017488
	goto e
p:
	ao = t + 65
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
	goto b
u:
	u = L
	v = l
	goto f
v:
	K = 0
	l = d + -1
	if l == K {
		h = K
		f = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[45])))
	if uint32(b) < uint32(L) {
		h = l
		f = d
		goto d
	}
	goto u
s:
	d = int32(uint32(h-i)>>1) + i
	j = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[45])))
	if uint32(b) <= uint32(j) {
		goto w
	}
	k = d + 1
	if uint32(h) <= uint32(k) {
		f = d
		i = k
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[45])))
	if uint32(ar) <= uint32(b) {
		f = d
		i = k
		goto d
	}
	u = j
	v = d
	goto f
w:
	if uint32(b) < uint32(j) {
		goto v
	}
	I = d
	J = j
	goto t
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, e, k, f, g, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn2345(m, l0, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn5424(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, l3, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 6 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, f, l3, c)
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
	if u != 6 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 6 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, l3, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, l3, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q != 4 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+60))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, l3, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X != 6 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Y
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, l3, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ae != 6 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
j:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, l3, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al != 6 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = am
k:
	m.StepsLeft = b - 1
	Fn2346(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = e
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	h = 0
	goto l
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn2346(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2348(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2348(m *base.Module, l0 int32) {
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
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	k = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	if l&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	p = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto e
	}
	if o&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	r = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	if q&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto g
	}
	if s&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	v = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto h
	}
	if u&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	x = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto b
	}
	if w&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn5416(m, l0)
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
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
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
	goto g
n:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
o:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, U, d, o, V, A, p, B, W, X, Y, Z, g, C, aa, j int32
	var D, ab, q, E, ac, ad, r, s, t, u, ae, F, af, ag, ah, ai int32
	var aj, c, ak, al, k, am, l, an, G, n, ao, v, e, H, I, J int32
	var K, w, L, N, O, x, P, Q, ap, h, f, i, aq, R, S, ar int32
	var as, y, at, au, T int32
	z = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(z)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) < 3 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = 0
	r = z
	s = 1
	t = A
	u = A
f:
	m.StepsLeft = b - 1
	Fn3421(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if aj != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	c = Fn2806(m, j, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		goto m
	}
	f = c - c
n:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	R = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = i + 16
	if f == R {
		goto o
	}
	base.MemoryCopy(m, S, c, f)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(S+f))) = uint8(ar)
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	af = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	ah = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
e:
	if j != 0 {
		goto l
	}
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(F)
	goto e
p:
	F = 0
	goto i
k:
	if o == 0 {
		goto h
	}
	p = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto q
	}
	if B == 1 {
		g = 0
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn3453(m, p, d+12, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = Y
j:
	if g != 0 {
		goto s
	}
	C = 0
	j = C
	D = C
t:
	if o != 2 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ab + -2 {
	case 0:
		goto p
	case 1:
		F = 1
		goto i
	default:
	}
	q = 2
	E = l0 + 64
	m.StepsLeft = b - 1
	ac = Fn3443(m, E, d+11, q)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	r = q
	s = 9
	t = E
	u = q
	goto f
a:
	m.StepsLeft = b
	return
q:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	g = Z
	goto j
r:
	r = 1
	s = 9
	t = p
	u = 5
	goto f
s:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = g + 16
	D = aa
	goto t
g:
	m.StepsLeft = b - 1
	y = Fn2639(m, j, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if y == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if au&64 != 0 {
		goto v
	}
	T = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto d
c:
	f = h - c
	goto n
b:
	H = e + -5
	I = e + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	w = I + J
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = w
		goto x
	}
	O = K
	x = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ap != 0 {
		O = Q
		x = x + P
		goto y
	}
	h = Q
	goto c
m:
	k = c + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if am == 0 {
		h = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if an == 0 {
		h = l
		goto c
	}
	G = 3
	n = c + G
	if n&G == 0 {
		e = n
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ao == 0 {
		h = n
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto c
	}
	e = v
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
v:
	T = 6
	goto w
}
func Fn2651(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, af, c, h, C, D, ag, E, s, ah, F, G, ai, aj, H, I int32
	var ak, J, t, al, am, K, an, ao, u, L, ap, aq, ar, as, v, d int32
	var at, e, au, i, av, j, aw, k, ax, w, f, N, O, P, Q, x int32
	var R, S, T, y, U, V, ay, g, W, X, z, A, Y, Z, az, aA int32
	var aB, aC, l, n, o, aa, ab, ac, ad, aD, p, ae, q, r, aE, aF int32
	var aG int32
	B = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = -5
	if uint32(C) < uint32(h+C) {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, 4)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	aa = D
	ab = B
	ac = E
	ad = E
k:
	m.StepsLeft = b - 1
	Fn3421(m, aa, ab, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aF = Fn2652(m, aE, I+16, ak, q, r)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
f:
	if p != 0 {
		goto m
	}
	ae = 0
n:
	q = z
	r = ae
	goto d
j:
	s = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 6 {
		goto o
	}
	H = s
p:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = 0
	if h != 1 {
		goto q
	}
	q = J
	r = 0
	goto d
a:
	m.StepsLeft = b
	return
e:
	aa = 9
	ab = l
	ac = n
	ad = o
	goto k
o:
	F = c + 12
	G = 1
	m.StepsLeft = b - 1
	ai = Fn3453(m, s, F, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		H = F
		goto p
	}
	l = G
	n = 4
	o = s
	goto e
q:
	t = l0 + 64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al != 4 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
s:
	if uint32(h) < 3 {
		q = J
		r = 0
		goto d
	}
	u = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 6 {
		goto t
	}
	if L == 1 {
		v = 0
		goto h
	}
	m.StepsLeft = b - 1
	ap = Fn3453(m, u, c+12, 3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ar
u:
	if d == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if au != 0 {
		goto w
	}
	W = e - e
x:
	if at != W {
		goto i
	}
v:
	X = 0
	if d != 0 {
		goto y
	}
	z = X
z:
	if h != 4 {
		q = z
		r = X
		goto d
	}
	A = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Y == 6 {
		goto A
	}
	if Y == 1 {
		p = 0
		goto f
	}
	Z = 4
	m.StepsLeft = b - 1
	az = Fn3453(m, A, c+12, Z)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = aB
	goto f
r:
	K = 2
	m.StepsLeft = b - 1
	an = Fn3446(m, t, c+8, K)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto s
	}
	l = K
	n = 0
	o = t
	goto e
A:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	p = aC
	goto f
i:
	l = 3
	n = 17
	o = u
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	d = v
	goto u
t:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	v = as
	goto h
c:
	W = g - e
	goto x
b:
	N = f + -5
	O = f + -4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	x = O + P
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = x
		goto C
	}
	T = Q
	y = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ay != 0 {
		T = V
		y = y + U
		goto D
	}
	g = V
	goto c
w:
	i = d + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if av == 0 {
		g = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw == 0 {
		g = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ax == 0 {
		g = k
		goto c
	}
	w = d + 20
	if w&3 != 0 {
		g = w
		goto c
	}
	f = w
	goto b
y:
	z = d + 16
	goto z
B:
	l = Z
	n = 5
	o = A
	goto e
m:
	ae = p + 16
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
}
func Fn2657(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, V, c, j, B, W, k, l, C, X, Y, n, D, E, Z, F int32
	var G, H, aa, ab, o, p, q, r, s, ac, I, ad, ae, J, af, e int32
	var t, ag, ah, u, ai, aj, ak, v, d, f, al, K, L, w, x, N int32
	var O, am, an, P, h, Q, i, R, ao, ap, S, g, T, aq, ar, y int32
	var z, U, as, at, au int32
	var av, aw int64
	A = 0
	V = m.G0
	c = V - 96
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	if j != 0 {
		goto i
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, -1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = 0
	o = B
	p = k
	q = A
	r = k
	s = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, o, p, q, r, s)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ae != 0 {
		goto l
	}
k:
	J = 0
	m.StepsLeft = b - 1
	Fn5351(m, J, 8476912, J)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
i:
	l = l0 + 48
	C = 0
	m.StepsLeft = b - 1
	X = Fn3457(m, l, C, c+32, c+12, C, c+80)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if n != 0 {
		goto n
	}
	D = 12
o:
	if n != 0 {
		goto p
	}
	E = 9
q:
	o = E
	p = 1
	q = n
	r = D
	s = l
	goto f
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	F = j + -1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	G = 0
	if F != 0 {
		goto r
	}
	H = G
s:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aa&8 == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+80))
	o = 11
	p = j
	q = ab
	r = G
	s = l
	goto f
n:
	D = 0
	goto o
p:
	E = 2
	goto q
r:
	H = l0 + 64
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 80
	e = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if ag != 8 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = ah
h:
	d = v
v:
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto d
	}
	if d == f {
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if al&1 == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if K != 0 {
		goto y
	}
	R = 0
z:
	if R == 0 {
		goto d
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
d:
	m.StepsLeft = b - 1
	ao = Fn4816(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if S == 0 {
		goto b
	}
	if S != 10 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != 1 {
		goto A
	}
	av = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = av
	m.StepsLeft = b - 1
	Fn5410(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aw
	goto b
g:
	d = 0
	goto v
u:
	if t != 0 {
		v = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		goto B
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ai != 1 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aj != 0 {
		v = 0
		goto h
	}
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = ak
	goto t
c:
	R = i
	goto z
x:
	P = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(h == f)
	if h == f {
		i = Q
		goto c
	}
	if h != 0 {
		P = h
		goto C
	}
	i = Q
	goto c
y:
	L = K + 1
	w = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = L + -1
	N = 0
	O = base.B2i32(x != N)
	if x == N {
		i = O
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+284))
	an = *(*int32)(unsafe.Add(a, uint32(am+w)))
	if an != f {
		L = x
		w = w + 4
		goto D
	}
	i = O
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = T + -1
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	U = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = U
	as = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = z
	if U&65280 == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = at + 1
	goto e
}
func Fn2674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, G, ar, H, as, v, o, at, I, J, au, av, aw, e, K int32
	var ax, g, ay, p, az, q, aA, r, aB, w, h, L, N, O, P, x int32
	var Q, R, S, y, T, U, aC, k, V, z, A, B, C, aD, W, c int32
	var aE, s, aF, t, aG, X, u, aH, D, i, Y, Z, aa, ab, E, ac int32
	var ad, ae, F, af, ag, aI, l, j, n, aJ, ah, ai, aK, aj, d, aL int32
	var ak, aM, aN, aO, aP, aQ, al, aR, am, aS, aT, an, aU, ao, aV, aW int32
	var aX, ap, aY int32
	var aZ int64
	aq = m.G0
	f = aq - 16
	m.G0 = f
	G = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar == G {
		goto k
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, H)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	v = 0
	z = v
	A = G
	B = v
	C = v
g:
	m.StepsLeft = b - 1
	Fn3421(m, A, z, 0, B, C)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	W = Fn187(m, 8469451, 12, 0)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto l
	}
	c = 0
m:
	if c != 0 {
		goto n
	}
	aj = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ak)
	aZ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	aM = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	aO = Fn179(m, d, aN, 1, 16, ak)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = aQ & 64
	if aO != -1 {
		goto p
	}
	if al != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	am = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
i:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aT == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	o = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at != 6 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	e = I
r:
	if e == 0 {
		goto h
	}
	K = 16
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = e + K
	if g&3 == 0 {
		h = g
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay != 0 {
		goto s
	}
	V = g - g
t:
	if ax == V {
		goto h
	}
	z = 1
	A = 9
	B = K
	C = o
	goto g
a:
	m.StepsLeft = b
	return
q:
	J = 1
	m.StepsLeft = b - 1
	au = Fn3453(m, o, f+12, J)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		z = J
		A = 9
		B = 16
		C = o
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = aw
	goto r
d:
	V = k - g
	goto t
c:
	L = h + -5
	N = h + -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	x = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = x
		goto u
	}
	S = P
	y = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aC != 0 {
		S = U
		y = y + T
		goto v
	}
	k = U
	goto d
s:
	p = e + 17
	if p&3 == 0 {
		h = p
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if az == 0 {
		k = p
		goto d
	}
	q = e + 18
	if q&3 == 0 {
		h = q
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		k = q
		goto d
	}
	r = e + 19
	if r&3 == 0 {
		h = r
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		k = r
		goto d
	}
	w = e + 20
	if w&3 != 0 {
		k = w
		goto d
	}
	h = w
	goto c
n:
	if c&3 == 0 {
		i = c
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aE != 0 {
		goto w
	}
	j = c - c
x:
	m.StepsLeft = b - 1
	n = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ai = n + 16
	if j == ah {
		goto y
	}
	base.MemoryCopy(m, ai, c, j)
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+j))) = uint8(aK)
	aj = 262
	goto o
l:
	c = W + 16
	goto m
f:
	j = l - c
	goto x
e:
	Y = i + -5
	Z = i + -4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	E = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = E
		goto z
	}
	ae = ab
	F = E
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aI != 0 {
		ae = ag
		F = F + af
		goto A
	}
	l = ag
	goto f
w:
	s = c + 1
	if s&3 == 0 {
		i = s
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF == 0 {
		l = s
		goto f
	}
	t = c + 2
	if t&3 == 0 {
		i = t
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aG == 0 {
		l = t
		goto f
	}
	X = 3
	u = c + X
	if u&X == 0 {
		i = u
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aH == 0 {
		l = u
		goto f
	}
	D = c + 4
	if D&3 != 0 {
		l = D
		goto f
	}
	i = D
	goto e
p:
	if al != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2688(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Y, c, s, x, y, Z, z, j, aa, A, B, ab, ac, ad, d int32
	var C, ae, e, af, k, ag, l, ah, n, ai, t, f, D, E, F, G int32
	var u, H, I, J, v, K, L, aj, g, N, O, ak, P, Q, al, am int32
	var R, w, an, ao, S, ap, aq, T, U, V, o, p, q, r, ar, h int32
	var as, at, au, W, X, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	i = 0
	Y = m.G0
	c = Y - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = -4
	if uint32(x) < uint32(s+x) {
		goto k
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 0
	o = y
	p = i
	q = z
	r = z
e:
	m.StepsLeft = b - 1
	Fn3421(m, o, p, 0, q, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	m.G0 = c + 64
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto f
k:
	j = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	d = A
n:
	if d == 0 {
		goto g
	}
	C = 16
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + C
	if e&3 == 0 {
		f = e
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		goto o
	}
	N = e - e
p:
	if ae == N {
		goto g
	}
	o = 9
	p = 1
	q = C
	r = j
	goto e
a:
	m.StepsLeft = b
	return
h:
	o = 9
	p = T
	q = U
	r = V
	goto e
m:
	B = 1
	m.StepsLeft = b - 1
	ab = Fn3453(m, j, c+60, B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		T = B
		U = 16
		V = j
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = ad
	goto n
g:
	O = 1
	if s == O {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ak + -2 {
	case 0:
		goto q
	case 1:
		R = O
		goto i
	default:
	}
	P = 2
	Q = l0 + 64
	m.StepsLeft = b - 1
	al = Fn3443(m, Q, c+59, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto j
	}
	o = 9
	p = P
	q = 2
	r = Q
	goto e
c:
	N = g - e
	goto p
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
	u = E + F
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = u
		goto r
	}
	J = G
	v = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aj != 0 {
		J = L
		v = v + K
		goto s
	}
	g = L
	goto c
o:
	k = d + 17
	if k&3 == 0 {
		f = k
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag == 0 {
		g = k
		goto c
	}
	l = d + 18
	if l&3 == 0 {
		f = l
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 0 {
		g = l
		goto c
	}
	n = d + 19
	if n&3 == 0 {
		f = n
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai == 0 {
		g = n
		goto c
	}
	t = d + 20
	if t&3 != 0 {
		g = t
		goto c
	}
	f = t
	goto b
j:
	if s != 3 {
		goto d
	}
	w = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an != 4 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(R)
	goto j
q:
	R = 0
	goto i
t:
	S = 3
	m.StepsLeft = b - 1
	ap = Fn3446(m, w, c+52, S)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto d
	}
	T = S
	U = 0
	V = w
	goto h
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	if au != 1 {
		W = 854
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	W = 855
u:
	X = c + 12
	base.MemoryFill(m, X, int32(0), int32(40))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if av&64 != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aw + 1
v:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = h
	m.StepsLeft = b - 1
	ax = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	aA = Fn669(m, c+12, 0, az, W, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5253(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
w:
	m.StepsLeft = b - 1
	Fn326(m, c+12)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2691(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, c, i, q, r, H, s, j, I, t, u, J, K, v, w int32
	var x, d, L, y, z, N, O, A, k, P, Q, B, R, S, C, D int32
	var E, l, n, o, p, T, U, F, e, V, f, W, X, Y, Z, aa int32
	var ab, ac, ad int32
	var g int64
	h = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = -4
	if uint32(q) < uint32(i+q) {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	l = r
	n = h
	o = s
	p = s
c:
	m.StepsLeft = b - 1
	Fn3421(m, l, n, 0, o, p)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if d&-32 != 2147483616 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if U != 1 {
		F = 854
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	F = 855
j:
	m.StepsLeft = b - 1
	e = Fn5415(m, d+32)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, e, x+16, d)
k:
	f = e + d
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	m.StepsLeft = b - 1
	W = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Z = Fn679(m, e, 0, Y, F, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5253(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
l:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto h
g:
	j = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto m
	}
	v = j
n:
	w = 1
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if i == w {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch L + -2 {
	case 0:
		goto o
	case 1:
		A = w
		goto d
	default:
	}
	y = 2
	z = l0 + 64
	m.StepsLeft = b - 1
	N = Fn3443(m, z, c+11, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	l = 9
	n = y
	o = 2
	p = z
	goto c
a:
	m.StepsLeft = b
	return
f:
	l = 9
	n = C
	o = D
	p = E
	goto c
m:
	t = c + 12
	u = 1
	m.StepsLeft = b - 1
	J = Fn3453(m, j, t, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		v = t
		goto n
	}
	C = u
	D = 4
	E = j
	goto f
e:
	if i != 3 {
		goto b
	}
	k = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P != 4 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(A)
	goto e
o:
	A = 0
	goto d
p:
	B = 3
	m.StepsLeft = b - 1
	R = Fn3446(m, k, c+4, B)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	C = B
	D = 0
	E = k
	goto f
}
func Fn2703(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, y, z, n, A, i, o, j, d, B, C, p, D, q, r int32
	var e, E, F, s, G, t, k, f, H, I, u, J, v, l, g, K int32
	var L, w, N, x int32
	if l0 != 0 {
		goto g
	}
	h = 944
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	if c == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	n = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = 0
i:
	if l0 != 0 {
		goto j
	}
	i = 912
k:
	if l0 != 0 {
		goto l
	}
	o = 948
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = 0
	if l0 != 0 {
		goto n
	}
	j = 936
o:
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	if d == 0 {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	p = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))) = 0
p:
	if l0 != 0 {
		goto q
	}
	q = 940
r:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))) = r
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	if e == r {
		goto s
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	s = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = 0
s:
	if l0 != 0 {
		goto t
	}
	t = 916
u:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = 0
	if l0 != 0 {
		goto v
	}
	k = 920
w:
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	if f == 0 {
		goto x
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	u = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = 0
x:
	if l0 != 0 {
		goto y
	}
	v = 924
z:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51]))) = 0
	if l0 != 0 {
		goto A
	}
	l = 984
B:
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	if g == 0 {
		goto C
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if K&64 != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	w = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = 0
C:
	if l0 != 0 {
		goto D
	}
	x = 988
E:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51]))) = 0
	m.StepsLeft = b
	return
g:
	h = 808
	goto h
a:
	m.StepsLeft = b
	return
j:
	i = 776
	goto k
l:
	o = 812
	goto m
n:
	j = 800
	goto o
q:
	q = 804
	goto r
t:
	t = 780
	goto u
v:
	k = 784
	goto w
y:
	v = 788
	goto z
A:
	l = 848
	goto B
D:
	x = 852
	goto E
}
func Fn2708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, d, am, o, an, i, H, ao, ap, y, aq, I, ar, J, p, K int32
	var z, as, j, at, L, au, A, av, aw, q, k, N, O, ax, e, P int32
	var f, Q, r, R, c, ay, S, T, U, g, az, s, aA, t, aB, u int32
	var aC, B, h, V, W, X, Y, C, Z, aa, ab, D, ac, ad, aD, l int32
	var ae, af, aE, v, aF, aG, aH, aI, aJ, E, aK, aL, ag, ah, w, F int32
	var aM, n, aN, ai, aO, G, aP, aQ, x, aR, aj, ak int32
	al = m.G0
	d = al - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn5426(m, l0+16, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l1 != 0 {
		goto j
	}
	i = 1000
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	if H == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5251(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	I = ap
m:
	m.StepsLeft = b - 1
	Fn5199(m, I, 0, 1382, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = 8558091
	p = d + 12
	if o != 0 {
		z = o
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K != 0 {
		z = K
		goto g
	}
	q = 0
e:
	k = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto o
	}
	N = 61
	m.StepsLeft = b - 1
	O = Fn7212(m, k, N)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ax == N {
		goto p
	}
	e = 0
q:
	if e == 0 {
		goto d
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	f = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = k + f
	r = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if r == 0 {
		goto s
	}
	if uint32(r+-65) < 26 {
		goto t
	}
	R = r
u:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	f = f + 1
	goto r
a:
	m.StepsLeft = b
	return 0
h:
	m.G0 = d + 32
	m.StepsLeft = b
	return aj
l:
	m.StepsLeft = b - 1
	y = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = y
	if y != 0 {
		I = y
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aj = -1
	goto h
j:
	i = 864
	goto k
g:
	m.StepsLeft = b - 1
	as = Fn7229(m, z, J)
	a = m.M
	b = m.StepsLeft
	j = z + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at == 0 {
		L = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = L
		q = L
		goto e
	}
	m.StepsLeft = b - 1
	au = Fn7216(m, j, J)
	a = m.M
	b = m.StepsLeft
	A = j + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if av != 0 {
		aw = 0
		*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aw)
		*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
		q = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = j
	goto e
o:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = 0
	goto h
d:
	ah = 8558091
	w = d + 12
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F != 0 {
		goto v
	}
	x = 0
f:
	k = x
	goto n
p:
	e = O
	goto q
s:
	m.StepsLeft = b - 1
	c = Fn5420(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	if f == S {
		goto w
	}
	base.MemoryCopy(m, c+16, k, f)
w:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f+16))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	g = e + 1
	if g&3 == T {
		h = g
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if az != 0 {
		goto x
	}
	ae = g - g
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	af = Fn5225(m, U, c, d+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
	v = ae + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if aF&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aG = Fn5420(m, v)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = aG
A:
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	if v == 0 {
		goto i
	}
	base.MemoryCopy(m, E, g, v)
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
t:
	R = r | 32
	goto u
c:
	ae = l - g
	goto y
b:
	V = h + -5
	W = h + -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 4
	Y = V + X
	C = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = C
		goto B
	}
	ab = Y
	D = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = ab + ac
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 0 {
		ab = ad
		D = D + ac
		goto C
	}
	l = ad
	goto c
x:
	s = e + 2
	if s&3 == 0 {
		h = s
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 0 {
		l = s
		goto c
	}
	ak = 3
	t = e + ak
	if t&ak == 0 {
		h = t
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aB == 0 {
		l = t
		goto c
	}
	u = e + 4
	if u&3 == 0 {
		h = u
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aC == 0 {
		l = u
		goto c
	}
	B = e + 5
	if B&3 != 0 {
		l = B
		goto c
	}
	h = B
	goto b
z:
	m.StepsLeft = b - 1
	aI = Fn5415(m, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	E = aI
	goto A
v:
	m.StepsLeft = b - 1
	aM = Fn7229(m, F, ah)
	a = m.M
	b = m.StepsLeft
	n = F + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aN == 0 {
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(w))) = ai
		x = ai
		goto f
	}
	m.StepsLeft = b - 1
	aO = Fn7216(m, n, ah)
	a = m.M
	b = m.StepsLeft
	G = n + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aP != 0 {
		aQ = 0
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aQ)
		*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
		x = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = n
	goto f
}
func Fn2736(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, d, g, E, h, F, G, o, p, H, q, r, s, I, J int32
	var t, K, L, e, u, v, N, w, i, j, x, y, O, k, P, Q int32
	var R, z, S, T, l, U, A, B, C, V, W, X, Y, n int32
	var f int64
	_, _, _, _ = I, P, R, V
	D = m.G0
	c = D - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	if d != 0 {
		goto e
	}
	if uint32(l0) < 16 {
		goto f
	}
	g = 8496190
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 8, 8430609, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return n
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l0&1|h&64 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F + o
	if uint32(l0) < uint32(o) {
		goto i
	}
	p = 8496190
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 8, 8561543, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	goto c
f:
	g = 8498172
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8
	if h&8192 != 0 {
		goto k
	}
	q = h & 4096
	if q == 0 {
		goto l
	}
	if uint32(l0) < 16 {
		goto m
	}
l:
	if q != 0 {
		goto n
	}
	r = 11
o:
	if 15 < uint32(l0) {
		goto p
	}
	s = 9
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
m:
	m.StepsLeft = b - 1
	I = Fn2729(m, d, c+44)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	t = 0
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	if K != 0 {
		goto r
	}
	e = 0
s:
	if e == 0 {
		k = t
		goto d
	}
	u = 0
	if u < e {
		goto t
	}
	v = u
u:
	N = *(*int32)(unsafe.Add(a, _consts[53]))
	w = v + 1
	i = N
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = w + -1
	x = 0
	y = base.B2i32(j != x)
	if j == x {
		k = y
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != d {
		w = j
		i = i + 4
		goto v
	}
	k = y
d:
	P = 11248408
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = Q + -1
	R = 11248408
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1 <= z {
		goto w
	}
	l = 0
x:
	if l == 0 {
		A = t
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	A = U
y:
	*(*int32)(unsafe.Add(a, _consts[52])) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if C == 0 {
		goto b
	}
	if 15 < uint32(l0) {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn2725(m, B, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	if k == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn2722(m, c+40)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn2730(m, c+44)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 1
	goto c
i:
	p = 8498172
	goto j
n:
	r = 10
	goto o
p:
	s = r
	goto q
r:
	m.StepsLeft = b - 1
	L = Fn99(m, 11248408)
	a = m.M
	b = m.StepsLeft
	e = L
	goto s
t:
	v = e
	goto u
w:
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	l = S + T*(z+-1)
	goto x
}
func Fn2851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, S, c, w, x, n, g, o, p, h, q, T, U, y, z, A int32
	var B, i, j, V, W, X, C, d, Y, Z, aa, r, D, E, ab, ac int32
	var ad, F, G, ae, af, ag, H, ah, s, I, ai, t, u, aj, ak, al int32
	var am, an, ao, ap, aq, e, J, K, L, ar, N, as, O, P, at, au int32
	var Q, av, aw, ax, k, ay, az, aA, aB, aC, v, aD, f int32
	var R, aE, aF int64
	_, _ = ai, ao
	l = 0
	S = m.G0
	c = S - 352
	m.G0 = c
	w = 8556296
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if x == 0 {
		B = w
		goto g
	}
	n = l1 + 1
	g = w
	o = 6
	p = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = p & 255
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q == 0 {
		i = g
		j = h
		goto d
	}
	if o == 0 {
		i = g
		j = h
		goto d
	}
	if p&255 == q {
		goto i
	}
	m.StepsLeft = a - 1
	T = Fn7086(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	U = Fn7086(m, q)
	b = m.M
	a = m.StepsLeft
	if T != U {
		i = g
		j = h
		goto d
	}
i:
	y = 1
	z = g + y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if A != 0 {
		n = n + y
		g = z
		o = o + -1
		p = A
		goto h
	}
	B = z
g:
	i = B
	j = 0
d:
	m.StepsLeft = a - 1
	V = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	X = Fn7086(m, W)
	b = m.M
	a = m.StepsLeft
	if V-X != 0 {
		goto j
	}
	C = 7
k:
	d = l1 + C
	m.StepsLeft = a - 1
	Y = Fn2813(m, d)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = l
		goto b
	}
	switch l2 + -1 {
	case 0:
		goto l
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
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	Fn5355(m, 8516287, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = l
b:
	m.G0 = c + 352
	m.StepsLeft = a
	return f
j:
	C = l
	goto k
a:
	m.StepsLeft = a
	return 0
c:
	if k != -1 {
		goto r
	}
	ay = 0
	az = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	aA = Fn1803(m, az, c+80, 256)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aA
	m.StepsLeft = a - 1
	Fn6842(m, 0, d, 2, 8434475, c+16)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = ay
	goto b
q:
	*(*int32)(unsafe.Add(b, _consts[37])) = 52
	k = -1
	goto c
s:
	*(*int32)(unsafe.Add(b, _consts[37])) = 52
	k = -1
	goto c
p:
	aw = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = aw
	goto s
o:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	Q = 0
	m.StepsLeft = a - 1
	Fn6842(m, Q, d, 2, 8430283, c+64)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = Q
	goto b
t:
	*(*int32)(unsafe.Add(b, _consts[37])) = 52
	k = -1
	goto c
n:
	au = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = au
	goto t
m:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l3
	P = 0
	m.StepsLeft = a - 1
	Fn6842(m, P, d, 2, 8430257, c+48)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = P
	goto b
l:
	aa = m.G0
	r = aa - 16
	m.G0 = r
	m.StepsLeft = a - 1
	D = Fn7001(m, d, r+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	E = -1
	if D != E {
		goto u
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = 44
	F = E
v:
	m.G0 = r + 16
	if F == 0 {
		goto e
	}
	G = 8396230
	ae = int32(*(*int8)(unsafe.Add(b, _consts[56])))
	m.StepsLeft = a - 1
	af = Fn7206(m, 8515888, ae, 4)
	b = m.M
	a = m.StepsLeft
	if af != 0 {
		goto w
	}
	ag = 0
	*(*int32)(unsafe.Add(b, _consts[37])) = 28
	u = ag
x:
	if u != 0 {
		goto y
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	al = Fn1803(m, ak, c+80, 256)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = al
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	m.StepsLeft = a - 1
	Fn6842(m, 0, d, 2, 8431915, c+32)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = aj
	goto b
e:
	aq = m.G0
	e = aq - 48
	m.G0 = e
	m.StepsLeft = a - 1
	J = Fn7001(m, d, e+44, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	K = -1
	if J != K {
		goto z
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = 44
	O = K
A:
	m.G0 = e + 48
	k = O
	goto c
u:
	ab = 0
	ac = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	ad = Fn6991(m, D, ac, 0, ab)
	b = m.M
	a = m.StepsLeft
	F = ad
	goto v
y:
	m.StepsLeft = a - 1
	ao = Fn7156(m, u)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
w:
	H = 0
	m.StepsLeft = a - 1
	ah = Fn7161(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn7009(m, d, ah)
	b = m.M
	a = m.StepsLeft
	if s < H {
		t = H
		goto f
	}
	m.StepsLeft = a - 1
	I = Fn7144(m, s, G)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		t = I
		goto f
	}
	m.StepsLeft = a - 1
	ai = Fn6946(m, s)
	b = m.M
	a = m.StepsLeft
	t = 0
f:
	u = t
	goto x
z:
	L = 0
	ar = *(*int32)(unsafe.Add(b, _consts[57]))
	if l3 == L {
		N = L
		goto B
	}
	R = 0
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = R
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = R
	aE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = aF
	N = e + 8
B:
	m.StepsLeft = a - 1
	as = Fn6993(m, J, ar, N, 0)
	b = m.M
	a = m.StepsLeft
	O = as
	goto A
r:
	v = 0
	m.StepsLeft = a - 1
	Fn2447(m, v, v, v)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = 1
	goto b
}
func Fn2868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Y, c, q, Z, y, r, aa, z, ab, ac, ad, d, ae, e, af int32
	var l, ag, n, ah, o, ai, s, f, A, B, C, D, t, E, F, G int32
	var u, H, I, aj, g, J, v, ak, K, L, al, am, N, an, ao, O int32
	var P, Q, ap, aq, R, S, T, U, h, i, j, k, ar, as, at, au int32
	var V, W, av, w, X, aw, p, ax, ay, az, aA int32
	x = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(q+-5) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	h = y
	i = x
	j = 1
	k = y
d:
	m.StepsLeft = b - 1
	Fn3421(m, j, k, 0, h, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	X = 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	m.StepsLeft = b - 1
	p = Fn2969(m, d+X, an+X, aw|8, 0, w)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
f:
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	if V != 0 {
		w = V
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = W
	w = W
	goto e
m:
	as = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	at = Fn4848(m, S, 8398149, as)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = at
	goto e
k:
	r = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	d = z
o:
	if d == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		goto p
	}
	J = e - e
q:
	if ae == J {
		goto h
	}
r:
	h = 16
	i = r
	j = 9
	k = 1
	goto d
a:
	m.StepsLeft = b
	return
h:
	v = l0 + 64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak != 6 {
		goto s
	}
	N = v
t:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 2 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ao + -2 {
	case 0:
		goto u
	case 1:
		O = 1
		goto i
	default:
	}
	P = 3
	Q = l0 + 80
	m.StepsLeft = b - 1
	ap = Fn3443(m, Q, c+7, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto j
	}
	h = 2
	i = Q
	j = 9
	k = P
	goto d
n:
	m.StepsLeft = b - 1
	ab = Fn3453(m, r, c+8, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = ad
	goto o
c:
	J = g - e
	goto q
b:
	A = f + -5
	B = f + -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto v
	}
	G = D
	u = t
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aj != 0 {
		G = I
		u = u + H
		goto w
	}
	g = I
	goto c
p:
	l = d + 17
	if l&3 == 0 {
		f = l
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		g = l
		goto c
	}
	n = d + 18
	if n&3 == 0 {
		f = n
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		g = n
		goto c
	}
	o = d + 19
	if o&3 == 0 {
		f = o
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		g = o
		goto c
	}
	s = d + 20
	if s&3 != 0 {
		g = s
		goto c
	}
	f = s
	goto b
s:
	K = c + 12
	L = 2
	m.StepsLeft = b - 1
	al = Fn3453(m, v, K, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		N = K
		goto t
	}
	h = 4
	i = v
	j = 9
	k = L
	goto d
j:
	R = 4
	if q != R {
		goto f
	}
	S = l0 + 96
	T = 9
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if U == T {
		goto m
	}
	if U == 1 {
		goto f
	}
	h = 15
	i = S
	j = T
	k = R
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(O)
	goto j
u:
	O = 0
	goto i
l:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	az = int32(*(*uint16)(unsafe.Add(a, uint32(p)+56)))
	aA = az | 16
	*(*uint16)(unsafe.Add(a, uint32(p)+56)) = uint16(aA)
	goto g
}
func Fn2881(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, X, c, l, x, y, Y, z, q, Z, A, aa, ab, ac, d, ad int32
	var e, ae, n, af, o, ag, p, ah, r, f, B, C, D, E, s, F int32
	var G, H, t, I, J, ai, g, K, u, aj, ak, L, al, am, an, N int32
	var O, P, ao, ap, Q, R, S, T, h, i, j, k, aq, ar, as, at int32
	var U, V, au, v, av, aw, ax, ay, W int32
	w = 0
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 511
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(w)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = -5
	if uint32(x) < uint32(l+x) {
		goto j
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, 4)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	h = z
	i = w
	j = y
	k = z
d:
	m.StepsLeft = b - 1
	Fn3421(m, j, k, 0, h, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	m.StepsLeft = b - 1
	ax = Fn2962(m, d+16, av, aw|8, v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto l
	}
	W = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto k
e:
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	if U != 0 {
		v = U
		goto f
	}
	m.StepsLeft = b - 1
	V = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = V
	v = V
	goto f
n:
	ar = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	as = Fn4848(m, R, 8398149, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = as
	goto f
j:
	q = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	d = A
p:
	if d == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae != 0 {
		goto q
	}
	K = e - e
r:
	if ad == K {
		goto g
	}
s:
	h = 16
	i = q
	j = 9
	k = 1
	goto d
a:
	m.StepsLeft = b
	return
g:
	if l == 1 {
		goto e
	}
	u = l0 + 64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj != 4 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
u:
	if uint32(l) < 3 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch an + -2 {
	case 0:
		goto v
	case 1:
		N = 1
		goto h
	default:
	}
	O = 3
	P = l0 + 80
	m.StepsLeft = b - 1
	ao = Fn3443(m, P, c+7, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto i
	}
	h = 2
	i = P
	j = 9
	k = O
	goto d
o:
	m.StepsLeft = b - 1
	aa = Fn3453(m, q, c+12, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ac
	goto p
c:
	K = g - e
	goto r
b:
	B = f + -5
	C = f + -4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	s = C + D
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = s
		goto w
	}
	H = E
	t = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ai != 0 {
		H = J
		t = t + I
		goto x
	}
	g = J
	goto c
q:
	n = d + 17
	if n&3 == 0 {
		f = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		g = n
		goto c
	}
	o = d + 18
	if o&3 == 0 {
		f = o
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag == 0 {
		g = o
		goto c
	}
	p = d + 19
	if p&3 == 0 {
		f = p
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah == 0 {
		g = p
		goto c
	}
	r = d + 20
	if r&3 != 0 {
		g = r
		goto c
	}
	f = r
	goto b
t:
	L = 2
	m.StepsLeft = b - 1
	al = Fn3446(m, u, c+8, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto u
	}
	h = 0
	i = u
	j = 9
	k = L
	goto d
i:
	Q = 4
	if l != Q {
		goto e
	}
	R = l0 + 96
	S = 9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if T == S {
		goto n
	}
	if T == 1 {
		goto e
	}
	h = 15
	i = R
	j = S
	k = Q
	goto d
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(N)
	goto i
v:
	N = 0
	goto h
l:
	W = 3
	goto m
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, f, z, A, B, C, D, l, g, n, E, o, F, G, h int32
	var H, p, I, J, K, L, N, O, q, r, s, t, i, j, P, Q int32
	var k, R, S, T, U, c, u, v, w, V, W, X, x, Y, d int32
	_, _ = B, N
	y = m.G0
	e = y - 1024
	m.G0 = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	if f&352 != 64 {
		g = f
		goto h
	}
	z = f | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	B = Fn7158(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	l = D & -257
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(l)
	g = l
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n&2 != 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	if n&1 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	N = Fn2925(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		i = l1
		j = l2
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	k = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, j, l0+96)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if S&1 == 0 {
		goto n
	}
	if k != 0 {
		goto d
	}
n:
	if k != 0 {
		goto o
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	U = T & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(U)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 0
	d = k
c:
	m.G0 = e + 1024
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l1 <= h {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if H+h-p < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
	I = g & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1 - h + p
	d = 0
	goto c
j:
	if l1 < 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if E-o < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = o + l1
	F = g & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = G + l1
	d = 0
	goto c
e:
	d = -1
	goto c
d:
	x = 0
	m.StepsLeft = b - 1
	Fn6840(m, x, 2, 8473494, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
f:
	if l1 < 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	c = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c < 1 {
		goto q
	}
	u = 1024
	if uint32(c) < uint32(u) {
		goto r
	}
	v = u
s:
	m.StepsLeft = b - 1
	w = Fn2930(m, l0, e, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 1 <= w {
		c = c - w
		goto p
	}
	goto e
m:
	r = 2147483647
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if s^r < l1 {
		goto t
	}
	t = s + l1
u:
	i = t
	j = 0
	goto g
l:
	q = 0
	if q <= l1 {
		i = l1
		j = q
		goto g
	}
	goto e
t:
	t = r
	goto u
q:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	X = W & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(X)
	d = 0
	goto c
r:
	v = c
	goto s
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, d, l, I, j, J, K, n, L, N, O, e, P, o, u, v int32
	var p, w, Q, R, S, T, U, g, V, W, X, Y, Z, x, y, z int32
	var A, aa, ab, h, f, B, C, D, E, k, ac, F, q, r, i, s int32
	var ad, G, t, c int32
	_, _, _, _ = I, W, Y, aa
	H = m.G0
	d = H - 8192
	m.G0 = d
	if l2 != 0 {
		goto e
	}
	l = 0
	if l3 == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	c = l
a:
	m.G0 = d + 8192
	m.StepsLeft = a
	return c
e:
	I = base.B2i32(l2 != -1)
	if l2 != -1 {
		goto f
	}
	j = 0
g:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if J != 0 {
		h = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if K != 0 {
		h = 0
		goto c
	}
	n = 0
	m.StepsLeft = a - 1
	L = Fn2933(m, l0, 9, n, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		h = n
		goto c
	}
	O = base.B2i32(l2 != -1)
	e = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	o = j - e
	u = 536870912
	if uint32(o) < uint32(u) {
		goto i
	}
	v = u
j:
	if l2 != -1 {
		goto k
	}
	p = 536870912
l:
	m.StepsLeft = a - 1
	w = Fn2908(m, l0, P, p, 2, d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if w == 0 {
		h = e
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	S = Fn2944(m, l0, R, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	g = Fn2934(m, l1, w, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < g {
		goto n
	}
	if l3 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
o:
	m.StepsLeft = a - 1
	W = Fn2909(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = -1
	goto a
f:
	j = l2
	goto g
c:
	f = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = j - f
	C = 8192
	if uint32(B) < uint32(C) {
		goto p
	}
	D = C
q:
	if l2 != -1 {
		goto r
	}
	E = 8192
s:
	m.StepsLeft = a - 1
	k = Fn2930(m, l0, d, E)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 0 < k {
		goto t
	}
	if l3 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
u:
	if k != 0 {
		goto v
	}
	F = 0
w:
	c = F
	goto a
b:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	aa = Fn2909(m, l0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	h = e
	goto c
i:
	v = o
	goto j
k:
	p = v
	goto l
n:
	m.StepsLeft = a - 1
	Y = Fn2909(m, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	x = g + e
	if l3 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = x
x:
	y = -1
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	if z == 0 {
		c = y
		goto a
	}
	if z != g {
		c = y
		goto a
	}
	A = 0
	if uint32(g) < uint32(p) {
		c = A
		goto a
	}
	if O&base.B2i32(o == g) == 0 {
		e = x
		goto h
	}
	c = A
	goto a
y:
	t = 0
	if l3 == t {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l2
	c = t
	goto a
t:
	q = k + f
	r = d
	i = k
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	s = Fn2934(m, l1, r, i)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if 0 < s {
		goto B
	}
	G = -1
	if l3 == 0 {
		c = G
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = i + f
	c = G
	goto a
p:
	D = B
	goto q
r:
	E = D
	goto s
v:
	F = -1
	goto w
A:
	if l2 == -1 {
		f = q
		goto d
	}
	if j != q {
		f = q
		goto d
	}
	goto y
B:
	r = r + s
	i = i - s
	goto z
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, e, i, j, v, w, x, k, y, z, A, B, l, C, D int32
	var d, f, g, E, n, F, o, p, G, H, q, r, I, J, s, K int32
	var h, L, N, t, O int32
	u = m.G0
	c = u - 64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&512 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == -1 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+(j+-32)&-16)+8)))
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	d = e
b:
	f = 0
	g = int32(uint32(i&64) >> 6)
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 8 {
		goto h
	}
	if g&1 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + n
	*(*int32)(unsafe.Add(a, uint32(c))) = E + n
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8466890, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2 + t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + t
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8493991, c+32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if z&33554431 != 0 {
		d = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = A + (B+-32)&-16
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if C != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	d = D
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2 + k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x + k
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8428419, c+48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r&512 == 0 {
		goto a
	}
	if r&7168 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I != 0 {
		goto k
	}
	s = 8391739
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2 + h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + h
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8390486, c+h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(d+f)))
	if o == 0 {
		q = g
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f != 0 {
		goto d
	}
	if p&4096 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if G&2 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 0 {
		goto j
	}
d:
	q = base.B2i32(p&64 == 0) & g
m:
	f = f + 4
	g = q
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J != 0 {
		goto a
	}
	s = 8391780
	goto l
}
func Fn3101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, c, E, F, k, l, d, aj, ak, al, G, e, am, H, n, o int32
	var p, an, ao, I, J, K, q, r, L, N, ap, aq, ar, g, as, at int32
	var au, av, aw, O, ax, P, Q, ay, az, s, t, aA, R, u, S, i int32
	var j, aB, T, aC, aD, U, v, V, w, W, aE, x, X, Y, y, z int32
	var h, aF, aG, aH, aI, Z, f, aJ, aa, A, B, C, aK, aL, ab, ac int32
	var ad, D, ae, af, ag, ah, aM, aN, aO, aP int32
	_ = ay
	ai = m.G0
	c = ai - 160
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)+292))
	if E == 0 {
		goto e
	}
	F = l0 + 16
	k = E
	l = l4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if ak != al {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != am {
		goto a
	}
	H = G + 16
	if H != F {
		goto m
	}
	q = 0
f:
	if q != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, l1, int32(152))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L&7 != 0 {
		goto n
	}
	N = r
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N | L
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3110(m, r, c+8, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	g = Fn5184(m, ar, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3111(m, l2, at, g, c+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
a:
	P = 4
	k = k + P
	l = l + P
	goto l
e:
	if l3 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q != 0 {
		s = Q
		goto q
	}
	m.StepsLeft = b - 1
	ay = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = az
q:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t+(aA|s)<<2)))
	if R == -1 {
		goto g
	}
	u = t + R
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if S == l0 {
		w = u
		goto h
	}
	i = u
	j = S
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aB != s {
		goto d
	}
	if j == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != aC {
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn7207(m, j+16, l0+16, T)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		w = i
		goto h
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == -1 {
		goto g
	}
	v = t + U
	V = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if V != l0 {
		i = v
		j = V
		goto r
	}
	w = v
h:
	W = w
s:
	if W != 0 {
		goto i
	}
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aE == 2 {
		goto t
	}
	x = 88
u:
	if x == 0 {
		goto v
	}
	base.MemoryCopy(m, c+8, l1, x)
v:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+292))
	if X == 0 {
		goto j
	}
	Y = l0 + 16
	y = l4
	z = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	if h == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aF != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aG == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH != aI {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	f = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != aJ {
		goto c
	}
	aa = Z + 16
	if aa != Y {
		goto x
	}
	D = 0
k:
	if D != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if af&7 != 0 {
		goto y
	}
	ag = ae
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag | af
c:
	ah = 4
	y = y + ah
	z = z + ah
	goto w
m:
	n = H
	o = F
	p = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[60]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[60]))))
	if J == K {
		n = n + I
		o = o + I
		p = p + -1
		goto A
	}
	q = J - K
	goto f
B:
	q = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto f
n:
	N = r & -8
	goto o
b:
	m.StepsLeft = b
	return
i:
	m.G0 = c + 160
	m.StepsLeft = b
	return
g:
	W = 0
	goto s
t:
	x = 152
	goto u
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn3110(m, aM, c+8, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3111(m, l2, aO, l0, c+8)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto i
x:
	A = aa
	B = Y
	C = f
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto D
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[60]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[60]))))
	if ac == ad {
		A = A + ab
		B = B + ab
		C = C + -1
		goto C
	}
	D = ac - ad
	goto k
D:
	D = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto k
y:
	ag = ae & -8
	goto z
}
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, U, g, c, V, f, k, W, y, l, n, o, z, A int32
	var B, C, D, p, q, X, Y, Z, E, aa, ab, ac, ad, h, ae, af int32
	var ag, ah, ai, F, aj, G, ak, al, r, H, am, an, s, t, ao, I int32
	var u, J, i, j, ap, K, aq, ar, L, v, N, w, x, as, at, au int32
	var O, av, P, Q, aw, R, ax, ay, e int32
	_, _ = ag, am
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	g = l0 + U<<4
	c = g + 32
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+40))))
	switch V + -6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if at&64 != 0 {
		O = 6
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 1
	O = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av & -32
	e = g + 44
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Q = Fn5388(m)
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
	R = Fn5228(m, P, l1, d)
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
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 0 {
		s = H
		goto n
	}
	m.StepsLeft = b - 1
	am = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = an
n:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = *(*int32)(unsafe.Add(a, uint32(t+(ao|s)<<2)))
	if I == -1 {
		goto e
	}
	u = t + I
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if J == l1 {
		w = u
		goto f
	}
	i = u
	j = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ap != s {
		goto c
	}
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if K != aq {
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, j+16, l1+16, K)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		w = i
		goto f
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto e
	}
	v = t + L
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N != l1 {
		i = v
		j = N
		goto o
	}
	w = v
f:
	x = w
p:
	if x == 0 {
		P = r
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	e = as & -2
	goto b
k:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == l1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != W {
		goto g
	}
	y = 16
	l = 0
	if k == l {
		p = l
		goto h
	}
	n = f + y
	o = l1 + y
	z = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != B {
		goto s
	}
	C = 1
	D = z + -1
	if D != 0 {
		n = n + C
		o = o + C
		z = D
		goto r
	}
	p = l
h:
	if p != 0 {
		goto g
	}
q:
	e = g + 44
	goto b
g:
	q = g + 44
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X != 0 {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	E = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	e = q
	goto b
s:
	p = A - B
	goto h
t:
	m.StepsLeft = b - 1
	h = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, h, 8, 1474, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = q | 1
	m.StepsLeft = b - 1
	ag = Fn5228(m, h, f, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ai == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	P = h
	goto d
a:
	m.StepsLeft = b
	return 0
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	e = q
	goto b
e:
	x = 0
	goto p
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, F, G, ae, af, o, p, ag, H, q, I, g, h, ah, J int32
	var ai, aj, K, r, L, s, t, d, u, N, O, v, w, x, ak, y int32
	var al, i, f, am, an, z, P, Q, j, R, k, A, S, T, ao, B int32
	var ap, U, V, aq, ar, as, at, l, W, au, av, X, aw, Y, C, Z int32
	var ax, ay, aa, az, D, aA, aB, n, aC, aD, aE, aF, ab, ac, aG, aH int32
	var aI, aJ, E, aK, e int32
	_ = ae
	ad = m.G0
	c = ad - 48
	m.G0 = c
	F = l0 + 84
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 0 {
		o = G
		goto k
	}
	m.StepsLeft = b - 1
	ae = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = af
k:
	p = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(p+(ag|o)<<2)))
	if H == -1 {
		goto f
	}
	q = p + H
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if I == l1 {
		s = q
		goto g
	}
	g = q
	h = I
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ah != o {
		goto c
	}
	if h == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J != ai {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn7207(m, h+16, l1+16, J)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		s = g
		goto g
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == -1 {
		goto f
	}
	r = p + K
	L = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if L != l1 {
		g = r
		h = L
		goto l
	}
	s = r
g:
	t = s
m:
	if t != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
o:
	if l2 == 3 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + U
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + U
	V = 0
	m.StepsLeft = b - 1
	Fn5351(m, V, 8428567, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = V
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
h:
	e = 0
	goto b
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ar&16 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	as = Fn3467(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto h
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = l & 1
	if W == 0 {
		X = l
		goto r
	}
	au = *(*int32)(unsafe.Add(a, _consts[61]))
	av = *(*int32)(unsafe.Add(a, uint32(au+l)))
	X = av
r:
	if X != 0 {
		C = l
		Z = W
		goto s
	}
	m.StepsLeft = b - 1
	Fn3161(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = Y
	Z = Y & 1
s:
	if Z == 0 {
		aa = C
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, _consts[61]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+C)))
	aa = ay
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aa + az<<4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aA != 12 {
		n = D
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	n = aB
u:
	if l2&-3 != 0 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aC != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aD&33554431 == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF + ab
	ac = 0
	m.StepsLeft = b - 1
	Fn5351(m, ac, 8453426, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = ac
	goto b
n:
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&1 != 0 {
		B = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[62]))
	if N != 0 {
		i = u
		f = N
		goto v
	}
	O = 11252760
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	if v != 0 {
		goto x
	}
	y = 0
i:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = al
	f = y
v:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if am == f {
		B = i
		goto e
	}
	if i&4 != 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if f != 0 {
		goto z
	}
	S = 0
A:
	if S != 0 {
		B = i
		goto e
	}
y:
	T = 0
	if l2 == 3 {
		e = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn3123(m, d, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = T
	goto b
f:
	t = 0
	goto m
e:
	if B&16 != 0 {
		goto p
	}
	goto o
x:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ak != 1 {
		y = x
		goto i
	}
	if x != 0 {
		y = x
		goto i
	}
B:
	O = v + 32
	goto w
z:
	P = 1
	if z == f {
		A = P
		goto j
	}
	Q = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if j == 0 {
		goto D
	}
	if j != f {
		Q = j
		goto C
	}
D:
	if j != 0 {
		A = P
		goto j
	}
	R = f
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if k == z {
		goto F
	}
	if k != 0 {
		R = k
		goto E
	}
F:
	A = base.B2i32(k != 0)
j:
	S = A
	goto A
a:
	m.StepsLeft = b
	return 0
d:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aH&2 == 0 {
		e = n
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	E = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ + E
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8406260, c+E)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = n
	goto b
}
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, B, r, C, D, E, h, F, G, H, s, I, J, K, i int32
	var L, N, t, O, P, u, c, d, Q, v, R, S, T, j, w, U int32
	var V, k, W, X, l, Y, Z, aa, f, n, x, ab, g, ac, y, ad int32
	var ae, af, o, ag, ah, p, q, z, ai int32
	var aj, ak, al int64
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[64])) = A
	e = 11253624
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+129)))
	if B == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	if r != C {
		h = r
		goto i
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	h = E
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(h))) = aj
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = G + 16
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if H == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	I = *(*int32)(unsafe.Add(a, _consts[65]))
	if s != I {
		i = s
		goto k
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	i = K
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = ak
	N = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = N + 16
j:
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if O != 2 {
		q = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if P != 0 {
		q = t
		goto b
	}
	u = l0 + 180
	c = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
		q = c
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	if Q&1 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+196)))
	if R&1 == 0 {
		p = c
		goto c
	}
	m.StepsLeft = b - 1
	S = Fn3238(m, e, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = S
n:
	if l == 0 {
		p = c
		goto c
	}
	if c == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = Z
	n = aa
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if x == 12 {
		goto p
	}
	if x != 0 {
		g = f
		goto e
	}
f:
	f = f + (Y<<1&8 ^ 24)
	n = n + -1
	goto o
a:
	m.StepsLeft = b
	return 0
b:
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ai - z) >> 4
	m.StepsLeft = b
	return q
c:
	u = d + 32
	c = p
	goto l
m:
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == j {
		k = j
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if U == 1 {
		k = j
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = V
g:
	m.StepsLeft = b - 1
	W = Fn3654(m, d, k, e, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = W
	goto n
d:
	p = l
	goto c
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ac == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	if y != ad {
		o = y
		goto q
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[64]))
	o = af
q:
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(o))) = al
	ah = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ah + 16
	goto f
p:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ab
	goto e
}
func Fn3318(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, t, u, v, T, U, k, V, W, l, w, x, X, Y, Z int32
	var y, z, e, A, B, aa, f, n, ab, C, D, o, E, h, i, ac int32
	var F, ad, ae, G, p, H, q, r, I, c, af, J, K, ag, L, ah int32
	var ai, N, aj, ak, al, am, an, ao, ap, aq, g, ar, as, O, at, au int32
	var av, aw, ax, j, P, s, Q, R, ay int32
	S = m.G0
	d = S - 32
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) < 2 {
		goto i
	}
	u = 1
	v = 0
	m.StepsLeft = b - 1
	Fn3420(m, v, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = v
	Q = u
	R = 0
j:
	m.StepsLeft = b - 1
	Fn3421(m, Q, s, 0, s, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	if t != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	j = U
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	P = j
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto k
a:
	m.StepsLeft = b
	return
l:
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch V + -1 {
	case 0:
		l = 0
		w = 1
		goto e
	default:
	case 3:
		goto n
	}
	x = 1
	m.StepsLeft = b - 1
	X = Fn3446(m, k, d+12, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		s = x
		Q = 9
		R = k
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = Z
	z = 0
o:
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	if z != 0 {
		j = e
		goto c
	}
	if y == e {
		j = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[67]))
	if A != 0 {
		c = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	f = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	n = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(n+(ab|C)<<2)))
	if D == -1 {
		goto g
	}
	o = n + D
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if E == f {
		q = o
		goto h
	}
	h = o
	i = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ac != C {
		goto d
	}
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F != ad {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn7207(m, i+16, f+16, F)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		q = h
		goto h
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == -1 {
		goto g
	}
	p = n + G
	H = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if H != f {
		h = p
		i = H
		goto p
	}
	q = p
h:
	r = q
q:
	if r != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	P = e
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	y = l
	z = w
	goto o
n:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = W
	w = 0
	goto e
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if af != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if J != 0 {
		N = J
		goto t
	}
	m.StepsLeft = b - 1
	K = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = K
	L = 0
	m.StepsLeft = b - 1
	Fn5199(m, K, 8, L, L)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	N = ai
t:
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	al = Fn5225(m, N, ak, d+16)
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
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	av = Fn5115(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, _consts[66])) = ax
	j = e
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[67])) = I
	c = I
	goto f
g:
	r = 0
	goto q
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aq == g {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	O = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3374(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, o, H, p, I, e, q, f, J, r, K, s, L, N, t int32
	var O, P, u, d, g, Q, R, v, S, T, w, U, x, h, V, y int32
	var W, z, X, Y, Z, i, aa, ab, A, ac, B, j, ad, C, ae, k int32
	var af, ag, ah, l, ai, D, E, aj, n, F, ak, al, am, an, ao, ap int32
	var aq, ar int32
	G = m.G0
	c = G - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if l0 == l1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 11250240 {
		goto c
	}
	if o != 11250568 {
		goto g
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = H + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if p == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&-1008 != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5072(m, l1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3232(m, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	e = c + 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	if q == f {
		s = f
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn5173(m, q, f)
	a = m.M
	b = m.StepsLeft
	if J&1 != 0 {
		goto k
	}
	r = 11250216
l:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = K
j:
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+100))
	m.StepsLeft = b - 1
	t = Fn3563(m, s, l1, N, 1, c+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if P != 10 {
		goto m
	}
	u = 0
n:
	d = t
	g = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch g {
	case 0:
		goto o
	default:
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 8 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != S {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = T + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if w == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U&-1008 == 0 {
		goto h
	}
	goto a
m:
	u = 1
	goto n
k:
	r = 11250092
	goto l
b:
	m.StepsLeft = b
	return
r:
	d = i
	g = 0
	goto e
p:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	if B == j {
		k = j
		goto s
	}
	m.StepsLeft = b - 1
	ad = Fn5173(m, B, j)
	a = m.M
	b = m.StepsLeft
	if ad&1 != 0 {
		goto t
	}
	C = 11250216
u:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	k = ae
s:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, _consts[68]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+100))
	m.StepsLeft = b - 1
	l = Fn3563(m, k, af, ah, 1, c+8)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if D != 10 {
		n = l
		F = D
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	n = E + 8
	F = aj
v:
	if F&255 != 1 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+100))
	m.StepsLeft = b - 1
	Fn3555(m, k, ak, am, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + -1
	goto a
f:
	d = A
	g = 1
	goto e
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Q + 8
	goto f
q:
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	if x == h {
		z = h
		goto x
	}
	m.StepsLeft = b - 1
	V = Fn5173(m, x, h)
	a = m.M
	b = m.StepsLeft
	if V&1 != 0 {
		goto y
	}
	y = 11250216
z:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	z = W
x:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+100))
	m.StepsLeft = b - 1
	i = Fn3563(m, z, X, Z, 1, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ab == 10 {
		goto r
	}
	A = i
	goto f
y:
	y = 11250092
	goto z
t:
	C = 11250092
	goto u
w:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if ap != l1 {
		e = n
		goto i
	}
	goto a
	goto a
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, f, o, k, G, H, I, J, p, q, K, h, r, L, s int32
	var N, O, t, u, v, l, P, c, d, w, Q, n, x, y, R, z int32
	var S, A, B, i, j, C, D, E, T, U, e int32
	var V, W int64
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
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
a:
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
		goto b
	}
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = -1
	goto a
g:
	if f&2 != 0 {
		k = 8429149
		goto c
	}
	if f&268435456 != 0 {
		goto h
	}
	o = 8429411
i:
	k = o
	goto c
h:
	o = 8431507
	goto i
b:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	if p != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	q = Fn3221(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == h {
		e = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if L&2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if s == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	O = *(*int32)(unsafe.Add(a, uint32(N+s)))
	t = O
k:
	u = q + 32
	v = r << 4
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P == 1 {
		goto l
	}
	c = l
	d = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(c+w)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 8
	y = *(*int32)(unsafe.Add(a, uint32(c+x)))
	*(*int32)(unsafe.Add(a, uint32(d+x))) = y
	*(*int32)(unsafe.Add(a, uint32(d+w))) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if y&65280 == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
n:
	z = 12
	S = *(*int32)(unsafe.Add(a, uint32(c+z)))
	*(*int32)(unsafe.Add(a, uint32(d+z))) = S
	A = 16
	B = c + A
	if B != l+v {
		c = B
		d = d + A
		goto m
	}
	e = h
	goto a
j:
	m.StepsLeft = b - 1
	T = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	e = 0
	goto a
e:
	t = l1 + 28
	goto k
l:
	i = l
	j = u
	C = v
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = W
	D = 16
	E = C + -16
	if E != 0 {
		i = i + D
		j = j + D
		C = E
		goto o
	}
	e = h
	goto a
}
func Fn3510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var a5, a6, c, a7, d, e, E, F, G, H, I, J, f, g, K, L int32
	var N, O, P, Q, a8, h, i, R, S, T, U, V, W, j, k, X int32
	var Y, Z, aa, ab, ac, a9, l, n, ad, ae, af, ag, ah, ai, ba, o int32
	var p, aj, ak, al, am, an, ao, q, r, ap, aq, ar, as, at, au, bb int32
	var s, t, av, aw, ax, ay, az, aA, bc, u, v, aB, aC, aD, aE, aF int32
	var aG, w, x, aH, aI, aJ, aK, aL, aM, y, z, aN, aO, aP, aQ, aR int32
	var aS, bd, A, B, aT, aU, aV, aW, aX, aY, C, D, aZ, a0, a1, a2 int32
	var a3, a4 int32
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if a5 != 95 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if a6 != 95 {
		goto a
	}
	c = l2 + 16
	a7 = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch a7 + -5 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
a:
	m.StepsLeft = a
	return
h:
	C = c
	D = 8476573
	aZ = 13
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if a0 != a1 {
		goto j
	}
	a2 = 1
	a3 = aZ + -1
	if a3 != 0 {
		C = C + a2
		D = D + a2
		aZ = a3
		goto i
	}
	a4 = 0
k:
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+232)) = l1
	goto a
l:
	y = c
	z = 8449049
	aN = 11
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aO != aP {
		goto n
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		y = y + aQ
		z = z + aQ
		aN = aR
		goto m
	}
	aS = 0
o:
	if aS != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+224)) = l1
	bd = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = bd | 1073741824
	m.StepsLeft = a
	return
q:
	w = c
	x = 8471418
	aH = 10
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aI != aJ {
		goto s
	}
	aK = 1
	aL = aH + -1
	if aL != 0 {
		w = w + aK
		x = x + aK
		aH = aL
		goto r
	}
	aM = 0
t:
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = l1
	m.StepsLeft = a
	return
g:
	u = c
	v = 8514326
	aB = 12
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aC != aD {
		goto v
	}
	aE = 1
	aF = aB + -1
	if aF != 0 {
		u = u + aE
		v = v + aE
		aB = aF
		goto u
	}
	aG = 0
w:
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = l1
	m.StepsLeft = a
	return
x:
	q = c
	r = 8407109
	ap = 7
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aq != ar {
		goto z
	}
	as = 1
	at = ap + -1
	if at != 0 {
		q = q + as
		r = r + as
		ap = at
		goto y
	}
	au = 0
A:
	if au != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l1
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = bb | 1073741824
	m.StepsLeft = a
	return
c:
	o = c
	p = 8464400
	aj = 6
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ak != al {
		goto D
	}
	am = 1
	an = aj + -1
	if an != 0 {
		o = o + am
		p = p + am
		aj = an
		goto C
	}
	ao = 0
E:
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = l1
	m.StepsLeft = a
	return
b:
	j = c
	k = 8408094
	X = 5
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Y != Z {
		goto G
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		j = j + aa
		k = k + aa
		X = ab
		goto F
	}
	ac = 0
H:
	if ac != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = l1
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = a9 | 1073741824
	m.StepsLeft = a
	return
e:
	h = c
	i = 8408299
	R = 10
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S != T {
		goto K
	}
	U = 1
	V = R + -1
	if V != 0 {
		h = h + U
		i = i + U
		R = V
		goto J
	}
	W = 0
L:
	if W != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = l1
	m.StepsLeft = a
	return
f:
	f = c
	g = 8408287
	K = 11
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if L != N {
		goto N
	}
	O = 1
	P = K + -1
	if P != 0 {
		f = f + O
		g = g + O
		K = P
		goto M
	}
	Q = 0
O:
	if Q != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+184)) = l1
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = a8 | 2097152
	m.StepsLeft = a
	return
d:
	d = c
	e = 8485098
	E = 7
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if F != G {
		goto Q
	}
	H = 1
	I = E + -1
	if I != 0 {
		d = d + H
		e = e + H
		E = I
		goto P
	}
	J = 0
R:
	if J != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = l1
	m.StepsLeft = a
	return
Q:
	J = F - G
	goto R
N:
	Q = L - N
	goto O
K:
	W = S - T
	goto L
I:
	l = c
	n = 8407474
	ad = 5
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ae != af {
		goto T
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		l = l + ag
		n = n + ag
		ad = ah
		goto S
	}
	ai = 0
U:
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+200)) = l1
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = ba | 1073741824
	m.StepsLeft = a
	return
G:
	ac = Y - Z
	goto H
T:
	ai = ae - af
	goto U
D:
	ao = ak - al
	goto E
B:
	s = c
	t = 8406988
	av = 7
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aw != ax {
		goto W
	}
	ay = 1
	az = av + -1
	if az != 0 {
		s = s + ay
		t = t + ay
		av = az
		goto V
	}
	aA = 0
X:
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = l1
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = bc | 1073741824
	m.StepsLeft = a
	return
z:
	au = aq - ar
	goto A
W:
	aA = aw - ax
	goto X
v:
	aG = aC - aD
	goto w
s:
	aM = aI - aJ
	goto t
p:
	A = c
	B = 8476601
	aT = 11
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aU != aV {
		goto Z
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		A = A + aW
		B = B + aW
		aT = aX
		goto Y
	}
	aY = 0
aa:
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+228)) = l1
	m.StepsLeft = a
	return
n:
	aS = aO - aP
	goto o
Z:
	aY = aU - aV
	goto aa
j:
	a4 = a0 - a1
	goto k
}
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, r, e, d, y, n, h, i, z, A, B, C, D, s, E int32
	var o, j, k, l, F, G, H, I, J, K, p, L, N, q, t, O int32
	var P, Q, R, S, u, v, w, T, U, V, W, f, X, Y, g int32
	var Z, aa int64
	x = m.G0
	c = x - 32
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 10 {
		goto j
	}
	o = r
	j = l1
k:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if int32(uint32(l)>>(uint(o&255)%32))&k != 0 {
		g = k
		goto b
	}
	if l&29360128 == 0 {
		p = l
		goto f
	}
	if o&255 != 8 {
		p = l
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	m.StepsLeft = b - 1
	I = Fn3591(m, F, c, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		g = k
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = K
f:
	m.StepsLeft = b - 1
	L = Fn3578(m, p, j, l2, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		g = k
		goto b
	}
	f = j
c:
	if l3 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3581(m, l0, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	g = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if t&65280 == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	R = Fn3579(m, Q, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if v&1 != 0 {
		goto o
	}
	w = u + 24
p:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn3631(m, T, l0, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
g:
	if h&32 == 0 {
		f = d
		goto c
	}
	if i != 4 {
		f = d
		goto c
	}
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = e + 8
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y == 0 {
		goto q
	}
	n = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if int32(uint32(h)>>(uint(i)%32))&n != 0 {
		g = n
		goto b
	}
	if h&29360128 == 0 {
		goto h
	}
	if i != 8 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Z = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	C = Fn3591(m, z, c+8, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		g = n
		goto b
	}
	if l2 == 0 {
		goto i
	}
	goto g
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	o = E
	j = d
	goto k
i:
	if h&112 != 0 {
		goto e
	}
	s = 12
	if h&s != s {
		f = d
		goto c
	}
	goto e
h:
	if l2 != 0 {
		goto g
	}
	if i == 1 {
		f = d
		goto c
	}
	goto i
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = d
	goto c
o:
	w = v&-2 + 8
	goto p
l:
	m.StepsLeft = b - 1
	Fn3582(m, l0, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, d, h, F, G, j, H, I, J, f, K, e, k, L, N int32
	var l, O, P, Q, n, s, t, o, R, u, S, T, v, p, U, q int32
	var V, W, w, c, X, Y, Z, x, aa, ab, y, ac, ad, z, ae, i int32
	var af, A, g, ag, ah, B, ai, aj, ak, al, am, an, C, r, ao, ap int32
	var aq int32
	_ = an
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	d = E
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	if d == h {
		f = h
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 8 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = G
b:
	if f == 0 {
		goto i
	}
	t = f
	o = 1245960
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = R + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == 1 {
		v = u
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = T + u
k:
	p = v << 4
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(p) <= uint32(U-q) {
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3574(m, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = o | 262144
	c = V
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	if X != 0 {
		goto n
	}
	x = 11252608
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ac == y {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4837(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != 0 {
		g = z
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	i = Fn5415(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if A == 0 {
		g = i
		goto d
	}
	base.MemoryFill(m, i, int32(0), A)
	g = i
d:
	if g&1 == 0 {
		B = g
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+g)))
	B = ah
q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, _consts[70])) = c
	ai = *(*int32)(unsafe.Add(a, _consts[73]))
	if ai == -1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn388(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
r:
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if am&4 == 0 {
		goto s
	}
	an = 312
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	r = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[72])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, _consts[71])) = ap
	*(*int32)(unsafe.Add(a, _consts[75])) = r
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
i:
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	e = K
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if L != 8 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = N
f:
	s = n
v:
	t = s
	o = 1245184
	goto j
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto w
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H != 1 {
		f = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 0 {
		f = h
		goto b
	}
w:
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = J
	goto g
e:
	s = 0
	goto v
u:
	if k != 0 {
		n = k
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto x
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if O != 1 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P != 0 {
		n = 0
		goto f
	}
x:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = Q
	goto t
l:
	*(*int32)(unsafe.Add(a, _consts[72])) = q + p
	w = o
	c = q
	goto m
a:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Y = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = Y
	goto o
s:
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	goto c
}
func Fn3709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h, C, g, D, E, c, d, k, F, l, G, n, o, H, p int32
	var I, J, q, K, L, r, N, O, s, f, P, t, u, i, Q, v int32
	var R, w, S, T, x, U, V, y, W, X, Y, Z, j, aa, z, ab int32
	var A, ac, ad, ae, af, e int32
	_ = X
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D != 6 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if E != 6 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + F
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		goto g
	}
	n = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	e = l1
a:
	m.StepsLeft = b
	return e + 28
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	e = l1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U != 0 {
		y = g
		goto i
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	y = 11252440
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	X = Fn5149(m, l0+W, y, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aa == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ae
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + H
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		q = 6
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	q = 262
k:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		e = l1
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	r = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		e = l1
		goto a
	}
	goto d
g:
	n = 6
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = o + k
	m.StepsLeft = b - 1
	f = Fn5415(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	u = f + 16
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == t {
		goto l
	}
	base.MemoryCopy(m, u, d+16, i)
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Q + 1
	if v == 0 {
		goto m
	}
	base.MemoryCopy(m, u+i, c+16, v)
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N&O&512 | 22
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + R
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		e = l1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	x = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		goto d
	}
	e = l1
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn3880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, g, n, o, I, e, p, J, q, K, r, s, L, h, N, O int32
	var i, P, Q, R, S, T, U, c, t, V, W, u, X, Y, Z, v int32
	var aa, ab, d, w, x, y, ac, j, z, ad, f, ae, A, B, C, af int32
	var k, ag, D, ah, E, ai, aj, ak, l, al, F, am, G, an, ao, ap int32
	var aq int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + H
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if n != 12 {
		e = g
		p = n
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	e = o
	p = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch p&255 + -8 {
	case 0:
		r = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+S, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	d = 11252440
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		f = d
		goto e
	}
	if w&255 != 10 {
		j = d
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if ac == 0 {
		f = y
		goto e
	}
	j = y
m:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
	f = j
e:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+A))) = aq
	B = A
	C = ae
n:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = C
b:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ah + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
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
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if al == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	G = am + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 56
h:
	V = *(*int32)(unsafe.Add(a, uint32(s)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	u = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, J, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	if u == 0 {
		goto b
	}
	d = u
	goto l
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if N != 6 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	t = O
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if K != 8 {
		goto k
	}
	r = q + 8
	goto d
o:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		c = i
		t = i
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = R
	C = 0
	goto n
a:
	m.StepsLeft = b
	return 0
}
func Fn3884(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, l, n, N, e, o, O, p, P, q, r, s, t, u, Q int32
	var R, h, v, S, w, x, T, U, y, V, W, i, X, Y, Z, c int32
	var z, aa, ab, A, ac, ad, ae, B, af, ag, d, C, D, E, ah, j int32
	var F, ai, f, aj, G, H, I, ak, k, al, J, am, K, an, ao, ap int32
	var aq int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + L
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 12 {
		e = g
		o = l
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	e = n
	o = N
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch o&255 + -8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if T != 0 {
		y = x
		goto k
	}
	m.StepsLeft = b - 1
	Fn3627(m, w, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 11252440
k:
	m.StepsLeft = b - 1
	Fn3875(m, e, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto b
	}
	d = 11252440
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto e
	}
	if C&255 != 10 {
		j = d
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ah == 0 {
		f = E
		goto e
	}
	j = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
	f = j
e:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+G))) = aq
	H = aj
	I = G
n:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = H
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if al == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	K = am + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 56
g:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	m.StepsLeft = b - 1
	A = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, O, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto b
	}
	if A == 0 {
		goto b
	}
	d = A
	goto l
o:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if i != 0 {
		c = i
		z = i
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = 0
	I = Z
	goto n
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		h = t
		v = u
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, s, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	h = 11252440
	v = R
p:
	if v&255 != 6 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	z = S
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if P != 8 {
		goto j
	}
	q = p + 8
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, e, G, n, H, o, p, I, g, J, K, h, L, N, i int32
	var O, q, P, r, Q, R, S, T, U, V, W, c, s, X, Y, t int32
	var Z, aa, ab, u, ac, ad, d, v, w, x, ae, j, y, af, f, ag int32
	var z, ah, ai, k, aj, A, ak, B, al, am, an, l, ao, C, ap, D int32
	var aq, ar, as int32
	var at int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch G + -8 {
	case 0:
		o = e
		goto e
	default:
	case 2:
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+U, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto c
	}
	d = 11252440
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&65280 == 0 {
		f = d
		goto f
	}
	if v&255 != 10 {
		j = d
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if ae == 0 {
		f = x
		goto f
	}
	j = x
m:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
	f = j
f:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(z))) = at
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aj == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ak + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ao == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return as + 56
h:
	X = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = b - 1
	t = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, s, l0+E, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	d = t
	goto l
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J != 6 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	s = K
	goto h
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if H != 8 {
		goto k
	}
	o = n + 8
	goto e
n:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		c = h
		s = h
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	r = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, e, k, l, J, K, f, L, n, N, o, p, q, r, s, O int32
	var P, h, t, Q, u, v, R, S, w, T, U, i, V, W, X, c int32
	var x, Y, Z, y, aa, ab, z, ac, ad, ae, A, af, ag, d, B, C int32
	var D, ah, j, E, ai, g, aj, F, G, H, ak int32
	var al int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + I
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if J != 0 {
		f = l
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 11252440
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L + -8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R != 0 {
		w = v
		goto j
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 11252440
j:
	m.StepsLeft = b - 1
	Fn3875(m, e, w, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	d = 11252440
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B&65280 == 0 {
		g = d
		goto e
	}
	if B&255 != 10 {
		j = d
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if ah == 0 {
		g = D
		goto e
	}
	j = D
l:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
	g = j
e:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+F))) = al
	G = F
	H = aj
m:
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = H
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ak + 56
a:
	m.StepsLeft = b
	return 0
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 10 {
		y = f
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	y = Z + 8
n:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	m.StepsLeft = b - 1
	z = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, x, y, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto b
	}
	if z == 0 {
		goto b
	}
	d = z
	goto k
o:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		c = i
		x = i
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W&6 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = X
	H = 0
	goto m
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		h = r
		t = s
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, q, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	h = 11252440
	t = P
p:
	if t&255 != 6 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	x = Q
	goto f
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if N != 8 {
		goto i
	}
	o = n + 8
	goto d
}
func Fn3912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, o, B, C, D, E, p, q, r, s, F, G, H, I, t int32
	var d, h, u, J, K, L, N, O, i, P, Q, R, S, T, v, U int32
	var j, V, e, k, W, w, X, f, Y, l, Z, aa, n, x, ab, g int32
	var ac, y, ad, ae, af, ag, z int32
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto j
	case 1:
		goto f
	default:
	}
c:
	r = c + 12
	m.StepsLeft = b - 1
	s = Fn3625(m, r, o, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		t = r
		d = s
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = I
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return z
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if J&33554431 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	K = Fn3876(m, u, d, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aa
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if x&65280 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ag + 56
	goto l
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = E + o
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto c
	}
	t = p + 8
	d = q
	goto g
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(D&15+-1) {
		goto c
	}
	goto f
a:
	m.StepsLeft = b
	return 0
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		e = d
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 10 {
		j = d
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	S = Fn3635(m, d, h, 1, int32(uint32(R)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if w&65280 == 0 {
		f = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	f = e
	goto d
i:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	e = j
	goto e
o:
	v = i + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if U == 0 {
		e = v
		goto e
	}
	j = v
	goto i
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, G, d, H, I, J, K, L, N, O, P, e, f, Q, R int32
	var j, S, t, k, l, n, u, v, w, x, y, o, T, U, V, h int32
	var i, p, W, z, X, A, Y, Z, aa, ab, B, C, ac, ad, D, E int32
	var ae, F, af, ag, ah, q int32
	var ai, aj, ak, al, r, s float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch H + -4 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
b:
	m.StepsLeft = b - 1
	aa = Fn4020(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
g:
	m.StepsLeft = b
	return q
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
h:
	m.StepsLeft = b - 1
	af = Fn3659(m, l0, F)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 34 {
		goto o
	}
	if D != 18 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 34 {
		goto p
	}
	if B != 18 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if ac == 1 {
		F = C
		goto h
	}
	q = C
	goto g
e:
	if base.F64_eq(s, r) != 0 {
		goto c
	}
	goto d
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto r
	}
	h = g
	i = 1
f:
	p = l0 + h
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if W == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	A = X + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	if i != 0 {
		goto c
	}
	goto d
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch N + -4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		goto b
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -4 {
	case 0:
		goto u
	case 1:
	default:
		goto b
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	r = ai
	s = base.F64_convert_i32_s(L)
	goto e
u:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != K {
		goto d
	}
	goto c
s:
	al = *(*float64)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = base.F64_convert_i32_s(O)
	s = al
	goto e
t:
	aj = *(*float64)(unsafe.Add(a, uint32(c)))
	ak = *(*float64)(unsafe.Add(a, uint32(d)))
	r = aj
	s = ak
	goto e
r:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < Q {
		goto v
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if R < 58 {
		goto w
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == S {
		goto x
	}
	h = g
	i = 0
	goto f
w:
	m.StepsLeft = b - 1
	T = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = V
	i = T
	goto f
x:
	t = 16
	k = 0
	if j == k {
		o = k
		goto j
	}
	l = e + t
	n = f + t
	u = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if v != w {
		goto z
	}
	x = 1
	y = u + -1
	if y != 0 {
		l = l + x
		n = n + x
		u = y
		goto y
	}
	o = k
j:
	h = g
	i = base.B2i32(o == 0)
	goto f
z:
	o = v - w
	goto j
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return l1 + 56
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if ae != 1 {
		q = E
		goto g
	}
	F = E
	goto h
}
func Fn4050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, B, i, C, D, E, F, G, H, I, j, J, s, K, t int32
	var L, N, O, k, l, P, f, Q, R, u, S, T, U, V, n, o int32
	var g, p, v, W, X, Y, d, Z, w, x, q, r, h, aa, c, y int32
	var ab, ac, ad, z, ae, af int32
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C != 6 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e+D<<2))) = E
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = V + 1
	o = e
	g = 0
	p = 512
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = n + -1
	o = o + 4
	g = W + g
	p = p & X & 512
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	F = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+H<<2))) = F
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if J == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	t = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	if O == 0 {
		goto f
	}
	k = e
	l = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(P) < uint32(l) {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	k = k + 4
	l = l + 1
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	x = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 22
	q = e
	r = w
	h = d + 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aa) < uint32(r) {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto m
	}
	base.MemoryCopy(m, h, c+16, y)
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	q = q + 4
	r = r + 1
	h = h + ab
	goto k
l:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	m.StepsLeft = b
	return l1 + 28
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, z, f, A, g, B, C, D, E, F, G, H, I, J, k int32
	var l, K, h, L, N, s, O, P, Q, R, n, o, i, p, t, S int32
	var T, U, d, V, u, v, q, r, j, W, c, w, X, Y, Z, x int32
	var aa, ab int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 6 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+D<<2))) = g
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = R + 1
	o = e
	i = 0
	p = 512
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = n + -1
	o = o + 4
	i = S + i
	p = p & T & 512
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	G = Fn5123(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+I<<2))) = G
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if J == 0 {
		goto f
	}
	k = e
	l = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(K) < uint32(l) {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if L&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	k = k + 4
	l = l + 1
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 22
	q = e
	r = u
	j = d + 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(W) < uint32(r) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto n
	}
	base.MemoryCopy(m, j, c+16, w)
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	q = q + 4
	r = r + 1
	j = j + X
	goto l
m:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	m.StepsLeft = b
	return l1 + 28
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, C, D, E, q, F, G, c, H, h, I, J, K, L int32
	var k, N, d, g, O, r, s, l, P, Q, t, R, S, n, i, T int32
	var u, U, v, w, x, V, o, W, p, X, Y, e, y, z, Z, j int32
	var aa int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	m.StepsLeft = b - 1
	D = Fn3473(m, f, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s != 2 {
		n = s
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 == 0 {
		t = l
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	t = Q
h:
	if t != 0 {
		n = 2
		goto c
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = S
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = i + T + 3
	if n&255 == 1 {
		x = u
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(v) < uint32(i) {
		goto j
	}
	w = i
k:
	x = U + u - w
i:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	o = x << 4
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(o) <= uint32(W-p) {
		goto l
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
	y = 2360072
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	j = e
	goto b
n:
	k = h<<4 + 48
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(k) <= uint32(N-d) {
		goto o
	}
	m.StepsLeft = b - 1
	g = Fn3574(m, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10154368
	j = g
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+64))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if I != 60 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
a:
	m.StepsLeft = b
	return 0
d:
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	if K == 0 {
		goto n
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, _consts[72])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10154368
	j = d
	goto b
j:
	w = v
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[72])) = p + o
	e = p
	y = 2097928
	goto m
}
func Fn4168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, h, o, V, i, W, x, y, X, z, Y, A, Z, B, c, f int32
	var aa, ab, ac, ad, ae, af, ag, ah, d, p, ai, C, D, q, E, j int32
	var k, aj, F, ak, al, G, r, H, s, t, am, g, an, ao, ap, I int32
	var aq, J, ar, K, L, l, as, at, u, au, e, N, O, P, av, v int32
	var Q, aw, n, ax, R, ay, az, w, aA, S, aB, T, aC, aD, aE int32
	var aF int64
	U = m.G0
	h = U - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch W + -7 {
	case 0:
		B = i
		goto e
	default:
		z = i
	case 3:
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Y == 1 {
		goto o
	}
	A = 0
p:
	m.StepsLeft = b - 1
	Fn4169(m, z, o+A, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aA == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aE + 28
e:
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	f = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aa + -4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	ae = Fn3621(m, c, f, h+8, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae + -4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
g:
	e = 11252440
b:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N&65280 == 0 {
		n = e
		goto h
	}
	if N&255 != 10 {
		v = e
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if av == 0 {
		n = P
		goto h
	}
	v = P
x:
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
	n = v
h:
	aF = *(*int64)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(R))) = aF
	goto q
m:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = x + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if X == 7 {
		B = y
		goto e
	}
	z = y
	goto n
o:
	A = 16
	goto p
a:
	m.StepsLeft = b
	return 0
i:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if an&4 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ao) <= uint32(g) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = ap + g<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if aq == 0 {
		goto c
	}
	e = I
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(p+(ai|C)<<2)))
	if D == -1 {
		goto k
	}
	q = p + D
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == d {
		s = q
		goto l
	}
	j = q
	k = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aj != C {
		goto d
	}
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != ak {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn7207(m, k+16, d+16, F)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		s = j
		goto l
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G == -1 {
		goto k
	}
	r = p + G
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != d {
		j = r
		k = H
		goto z
	}
	s = r
l:
	t = s
A:
	if t != 0 {
		e = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn3611(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
u:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ad + 8
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	d = ac
	goto j
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ab
	goto i
v:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = ah
	goto i
w:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ag
	goto j
k:
	t = 0
	goto A
c:
	m.StepsLeft = b - 1
	Fn3609(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
y:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = J + (ar|g)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != -1 {
		goto C
	}
	u = 0
D:
	if u != 0 {
		e = u
		goto b
	}
	goto c
C:
	l = J + L
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as != g {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if at == 0 {
		u = l
		goto D
	}
E:
	K = l + 12
	goto B
}
func Fn4174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, d, ai, H, aj, l, ak, I, J, al, K, am, L, e, i, an int32
	var ao, f, u, v, ap, n, N, o, aq, w, x, O, p, j, ar, P int32
	var Q, as, R, g, at, au, av, aw, ax, c, S, ay, az, y, z, aA int32
	var T, A, U, q, r, aB, V, aC, aD, W, B, X, C, D, aE, k int32
	var aF, aG, aH, Y, aI, Z, aJ, aa, ab, s, aK, aL, E, aM, F, aN int32
	var h, ac, ad, ae, aO, G, af, aP, t, aQ, ag, aR, aS int32
	var aT int64
	_ = ay
	ah = m.G0
	d = ah - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch ak + -7 {
	case 0:
		L = l
		goto h
	default:
		K = l
	case 3:
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4169(m, K, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aS + 28
h:
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	i = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch an + -4 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	case 6:
		goto s
	}
	m.StepsLeft = b - 1
	au = Fn3621(m, e, i, d, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	switch au + -4 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
i:
	h = 11252440
d:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ac&65280 == 0 {
		t = h
		goto j
	}
	if ac&255 != 10 {
		G = h
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = ad + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+17)))
	if aO == 0 {
		t = ae
		goto j
	}
	G = ae
v:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
	t = G
j:
	aT = *(*int64)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(ag))) = aT
	goto o
m:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = I + 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if al == 7 {
		L = J
		goto h
	}
	K = J
	goto n
c:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aF&4 == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aG) <= uint32(k) {
		F = k
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = aH + k<<4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aI == 0 {
		F = k
		goto f
	}
	h = Y
	goto d
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != 0 {
		y = S
		goto x
	}
	m.StepsLeft = b - 1
	ay = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = az
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z+(aA|y)<<2)))
	if T == -1 {
		goto k
	}
	A = z + T
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U == c {
		C = A
		goto l
	}
	q = A
	r = U
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != y {
		goto g
	}
	if r == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != aC {
		goto g
	}
	m.StepsLeft = b - 1
	aD = Fn7207(m, r+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		C = q
		goto l
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == -1 {
		goto k
	}
	B = z + W
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X != c {
		q = B
		r = X
		goto y
	}
	C = B
l:
	D = C
z:
	if D != 0 {
		h = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3611(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	goto i
s:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	i = at + 8
	goto p
r:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < u {
		goto A
	}
	if u != 45 {
		c = f
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ap+-58)&255) < 246 {
		c = f
		goto b
	}
A:
	n = f + 16
	N = d + 12
	o = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(aq == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if uint32(v) < 2 {
		goto B
	}
	if x == 48 {
		g = o
		goto a
	}
B:
	O = v - w
	if 10 < O {
		g = o
		goto a
	}
	if x < 51 {
		goto C
	}
	if O == 10 {
		g = o
		goto a
	}
C:
	p = w + 1
	j = x + -48
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	if v != p {
		goto E
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar != 45 {
		goto F
	}
	P = 0
	if j+-1 < P {
		g = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - j
G:
	g = 1
a:
	if g != 0 {
		goto e
	}
	c = f
	goto b
q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	goto e
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	R = (as + -48) & 255
	if 9 < uint32(R) {
		g = o
		goto a
	}
	p = p + 1
	j = j*10 + R
	goto D
F:
	Q = 0
	if j < Q {
		g = Q
		goto a
	}
	goto G
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	goto e
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	c = aw
	goto b
k:
	D = 0
	goto z
f:
	m.StepsLeft = b - 1
	Fn3609(m, F)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	goto i
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = Z + (aJ|k)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto I
	}
	E = 0
J:
	if E != 0 {
		h = E
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aM
	goto f
I:
	s = Z + ab
	aK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aK != k {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aL == 0 {
		E = s
		goto J
	}
K:
	aa = s + 12
	goto H
}
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, A, B, c, g, h, C, q, D, r, i, E, F int32
	var s, G, k, e, H, I, l, J, K, L, f, N, O, j, P, Q int32
	var R, S, T, n, t, o, U, V, W, X, u, Y, Z, aa, p, ab int32
	var v, ac, w, ad, ae, af int32
	var ag int64
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + A
	g = l0 + z
	h = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch C + -8 {
	case 0:
		r = h
		goto d
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3875(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ab == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return af + 28
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E != 6 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	k = F
	e = 0
j:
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
	if l != 0 {
		goto k
	}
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
	if f != c {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P != 1 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = ag
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	u = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if D != 8 {
		goto h
	}
	r = q + 8
	goto d
i:
	m.StepsLeft = b - 1
	s = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		k = s
		e = s
		goto j
	}
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	t = y & 3
	if t == 0 {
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
	Fn3626(m, c, n, o, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 15 {
		n = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
l:
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if S == 0 {
		n = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, h, p, q, y, z, g, A, B, c, C, r, D, s int32
	var i, E, F, t, G, k, e, H, I, l, J, K, L, f, N, O int32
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
	if y != 0 {
		g = q
		goto f
	}
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 11252440
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch C + -8 {
	case 0:
		s = h
		goto d
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3875(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aa + 28
a:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E != 6 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	k = F
	e = 0
j:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 1, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	f = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f != c {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P != 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if D != 8 {
		goto h
	}
	s = r + 8
	goto d
i:
	m.StepsLeft = b - 1
	t = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = t
	e = t
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	u = A & 3
	if u == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if U&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, n, o, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 15 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
l:
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if S == 0 {
		n = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, z, c, g, h, o, p, A, q, i, B, C, D int32
	var E, r, F, k, e, G, H, l, I, J, K, f, L, N, j, O int32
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
	switch o + -8 {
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
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3875(m, h, g, l1, l0)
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
	v = Y + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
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
	if l != 0 {
		goto j
	}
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
	if f != c {
		goto k
	}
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
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	t = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	r = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = r
	e = r
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	k = C
	e = 0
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 15 {
		s = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
k:
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	if R == 0 {
		s = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, o, E, p, q, F, h, G, H, i, I, J, K, d int32
	var r, L, N, O, c, P, Q, R, s, S, T, t, u, v, U, j int32
	var w, V, f, W, x, X, Y, e, y, Z, aa, k, l, ab, z, ac int32
	var ad, n, ae, A, af, B, ag, ah, ai int32
	var aj, ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D + -8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ae == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 28
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	c = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, r, 3, 0, l0+L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	s = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+T {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 != 10 {
		j = c
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if U == 0 {
		f = v
		goto g
	}
	j = v
k:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	f = j
g:
	aj = *(*int64)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(x))) = aj
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G != 6 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	r = H
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if E != 8 {
		goto i
	}
	p = o + 8
	goto d
l:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i != 0 {
		d = i
		r = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 1 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = y + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto a
}
func Fn4357(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch o + -6 {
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
	Fn5351(m, y, 8472805, y)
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
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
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
	if j&1 == 0 {
		r = j
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	r = O
j:
	if r != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&16 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = R
	k = 776
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = g + S + 3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T == 1 {
		w = t
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(u) < uint32(g) {
		goto n
	}
	v = g
o:
	w = U + t - v
m:
	l = w << 4
	V = *(*int32)(unsafe.Add(a, _consts[71]))
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(l) <= uint32(V-n) {
		goto p
	}
	m.StepsLeft = b - 1
	W = Fn3574(m, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	x = k | 262144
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
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3612(m, I, J)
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
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	s = q
	k = 0
	goto l
n:
	v = u
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[72])) = n + l
	d = n
	x = k
	goto q
}
func Fn4363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, O, P, t, u, Q, R, l, S, T, U, d, c, v, V int32
	var W, X, Y, Z, aa, ab, ac, ad, n, ae, af, w, ag, ah, ai, x int32
	var y, g, aj, z, A, o, p, B, C, ak, al, D, h, E, i, F int32
	var am, q, j, k, an, G, ao, ap, H, I, J, r, aq, s, ar, as int32
	var e, K, at, au, av, L int32
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(O+P)))
	if t != 0 {
		d = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	l = Fn4835(m, Q, R, 512)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(T+U))) = l
	d = l
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c != 0 {
		goto i
	}
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8436915, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = av
j:
	m.G0 = f + 16
	m.StepsLeft = b
	return L
a:
	m.StepsLeft = b
	return 0
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if W != 8 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == Z {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&4 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8562545, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 == 0 {
		w = n
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[61]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+n)))
	w = af
k:
	if w != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&16 != 0 {
		q = d
		j = 0
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ai != 8 {
		goto g
	}
	x = 776
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if g != d {
		goto l
	}
	q = y
	j = x
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	G = k + an + 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao == 1 {
		J = G
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(H) < uint32(k) {
		goto n
	}
	I = k
o:
	J = ap + G - I
m:
	r = J << 4
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(r) <= uint32(aq-s) {
		goto p
	}
	m.StepsLeft = b - 1
	ar = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = ar
	K = j | 262144
q:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	L = l1 + 28
	goto j
g:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aj&1 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if z != 0 {
		goto s
	}
	F = 0
t:
	if F == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = am
	j = x
	goto f
b:
	F = i
	goto t
r:
	D = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(h == d)
	if h == d {
		i = E
		goto b
	}
	if h != 0 {
		D = h
		goto u
	}
	i = E
	goto b
s:
	A = z + 1
	o = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = A + -1
	B = 0
	C = base.B2i32(p != B)
	if p == B {
		i = C
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+284))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if al != d {
		A = p
		o = o + 4
		goto v
	}
	i = C
	goto b
n:
	I = H
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[72])) = s + r
	e = s
	K = j
	goto q
}
func Fn4365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, t, P, Q, c, R, l, u, v, S, T, U, V, d, W int32
	var X, Y, Z, aa, ab, ac, ad, w, ae, n, af, ag, x, ah, e, ai int32
	var aj, y, z, g, ak, A, B, o, p, C, D, al, am, E, h, F int32
	var i, G, an, q, j, k, ao, H, ap, aq, I, J, K, r, ar, s int32
	var as, at, f, L, au, av, aw int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = N + O
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if P != c {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(t+4)))
	e = R
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&16 != 0 {
		q = c
		j = 0
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 8 {
		goto f
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if g != c {
		goto i
	}
	q = z
	j = y
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+44))
	H = k + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap == 1 {
		K = H
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+56))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) < uint32(k) {
		goto k
	}
	J = k
l:
	K = aq + H - J
j:
	r = K << 4
	ar = *(*int32)(unsafe.Add(a, _consts[71]))
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(r) <= uint32(ar-s) {
		goto m
	}
	m.StepsLeft = b - 1
	as = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	L = j | 262144
n:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if v == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
p:
	if d != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3612(m, c, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	U = Fn3160(m, c, u, l+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		d = U
		goto p
	}
a:
	m.StepsLeft = b
	return 0
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if Z&12 != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if ab&2 != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = ac + ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = c
g:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 2 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 == 0 {
		x = n
		goto r
	}
	af = *(*int32)(unsafe.Add(a, _consts[61]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+n)))
	x = ag
r:
	if x != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	goto c
f:
	m.StepsLeft = b - 1
	Fn3613(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak&1 == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if A != 0 {
		goto t
	}
	G = 0
u:
	if G == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = an
	j = y
	goto e
b:
	G = i
	goto u
s:
	E = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(h == c)
	if h == c {
		i = F
		goto b
	}
	if h != 0 {
		E = h
		goto v
	}
	i = F
	goto b
t:
	B = A + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B + -1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		i = D
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+284))
	am = *(*int32)(unsafe.Add(a, uint32(al+o)))
	if am != c {
		B = p
		o = o + 4
		goto w
	}
	i = D
	goto b
k:
	J = I
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[72])) = s + r
	f = s
	L = j
	goto n
}
func Fn4368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d, P, k, t, u, Q, l, v, w, R, S, T, U, c, V int32
	var W, X, Y, n, Z, aa, x, ab, ac, ad, y, z, f, ae, A, B int32
	var o, p, C, D, af, ag, E, g, F, h, G, ah, q, i, j, ai int32
	var H, aj, ak, I, J, K, r, al, s, am, an, e, L, ao, ap, aq int32
	var ar, N, as, at int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + P
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch t + -6 {
	case 0:
		l = k
		goto e
	case 1, 2, 3:
		goto d
	case 4:
		goto j
	default:
	}
	if t == 0 {
		goto k
	}
d:
	N = 0
	m.StepsLeft = b - 1
	Fn5351(m, N, 8472805, N)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at
k:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[21]))
	if ar != 0 {
		goto b
	}
	goto d
f:
	if c != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, _consts[21]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3612(m, d, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	T = Fn3160(m, d, v, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = T
	goto f
e:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if w == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if Q != 6 {
		goto d
	}
	l = u + 8
	goto e
a:
	m.StepsLeft = b
	return 0
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 == 0 {
		x = n
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	x = aa
n:
	if x != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&16 != 0 {
		q = d
		i = 0
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ad != 8 {
		goto i
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if f != d {
		goto o
	}
	q = z
	i = y
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = j + ai + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 1 {
		K = H
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(I) < uint32(j) {
		goto q
	}
	J = j
r:
	K = ak + H - J
p:
	r = K << 4
	al = *(*int32)(unsafe.Add(a, _consts[71]))
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(r) <= uint32(al-s) {
		goto s
	}
	m.StepsLeft = b - 1
	am = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	L = i | 262144
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if A != 0 {
		goto v
	}
	G = 0
w:
	if G == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = ah
	i = y
	goto h
c:
	G = h
	goto w
u:
	E = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == d)
	if g == d {
		h = F
		goto c
	}
	if g != 0 {
		E = g
		goto x
	}
	h = F
	goto c
v:
	B = A + 1
	o = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B + -1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		h = D
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o)))
	if ag != d {
		B = p
		o = o + 4
		goto y
	}
	h = D
	goto c
q:
	J = I
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[72])) = s + r
	e = s
	L = i
	goto t
}
func Fn4371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, N, d, O, c, t, P, Q, R, S, T, U, V, W, X int32
	var n, Y, Z, u, aa, ab, ac, v, w, i, ad, x, y, o, p, z int32
	var A, ae, af, B, j, C, k, D, ag, ah, q, ai, E, aj, ak, g int32
	var f, l, al, F, am, an, G, H, I, r, ao, s, ap, aq, e, J int32
	var ar, as, K int32
	L = m.G0
	h = L - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4831(m, 0, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c != 0 {
		goto h
	}
	t = 0
	m.StepsLeft = b - 1
	Fn5351(m, t, 8436915, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = as
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return K
a:
	m.StepsLeft = b
	return 0
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Q != 8 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&4 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8562545, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 2 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 == 0 {
		u = n
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[61]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	u = Z
j:
	if u != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&16 != 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ac != 8 {
		goto g
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if i != d {
		goto l
	}
	g = w
	f = v
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = l + al + 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am == 1 {
		I = F
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+56))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(G) < uint32(l) {
		goto n
	}
	H = l
o:
	I = an + F - H
m:
	r = I << 4
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(r) <= uint32(ao-s) {
		goto p
	}
	m.StepsLeft = b - 1
	ap = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = ap
	J = f | 262144
q:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	K = l1 + 28
	goto i
k:
	q = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1 < uint32(ai&15+-1) {
		g = d
		f = q
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 8 {
		g = E
		f = q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)+16))
	g = ak
	f = q
	goto b
g:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad&1 == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if x != 0 {
		goto s
	}
	D = 0
t:
	if D == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ag
	f = v
	goto b
c:
	D = k
	goto t
r:
	B = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(j == d)
	if j == d {
		k = C
		goto c
	}
	if j != 0 {
		B = j
		goto u
	}
	k = C
	goto c
s:
	y = x + 1
	o = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = y + -1
	z = 0
	A = base.B2i32(p != z)
	if p == z {
		k = A
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+284))
	af = *(*int32)(unsafe.Add(a, uint32(ae+o)))
	if af != d {
		y = p
		o = o + 4
		goto v
	}
	k = A
	goto c
n:
	H = G
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[72])) = s + r
	e = s
	J = f
	goto q
}
func Fn4399(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, b, E, F, G, H, q, d, r, s, I, i, t, u, j int32
	var J, K, k, g, v, l, L, N, w, O, P, n, h, Q, x, R int32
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
	F = Fn3537(m, E, f, f, f, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	if H != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&4194304 == 0 {
		goto f
	}
	s = d + -48
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto g
	}
	t = 37748736
h:
	if i != 0 {
		goto i
	}
	u = q
j:
	k = u
	g = t | r&8388608
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v != 2 {
		n = v
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 == 0 {
		w = l
		goto k
	}
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	N = *(*int32)(unsafe.Add(a, uint32(L+l)))
	w = N
k:
	if w != 0 {
		n = 2
		goto d
	}
	m.StepsLeft = c - 1
	Fn3646(m, d)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = P
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = h + Q + 3
	if n&255 == 1 {
		A = x
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(y) < uint32(h) {
		goto m
	}
	z = h
n:
	A = R + x - z
l:
	o = A << 4
	S = *(*int32)(unsafe.Add(a, _consts[71]))
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(o) <= uint32(S-p) {
		goto o
	}
	m.StepsLeft = c - 1
	T = Fn3574(m, o)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	B = g | 262144
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	C = l1 + 28
q:
	m.G0 = b + 32
	m.StepsLeft = c
	return C
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = ac
	goto q
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16
	m.StepsLeft = c - 1
	Fn5353(m, 8435159, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn5416(m, aa)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto r
	}
	k = q
	g = 33554432
	goto c
g:
	t = 37749512
	goto h
i:
	u = i
	goto j
r:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = K
	g = 35652360
	goto c
m:
	z = y
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[72])) = p + o
	e = p
	B = g
	goto p
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, c, y, z, A, B, C, D, k, f, l, E, n, F, o int32
	var G, H, p, g, I, J, K, q, h, L, N, O, P, d, Q, r int32
	var R, s, S, t, T, u, v, U, V, i, W, w, j int32
	_ = K
	x = m.G0
	e = x - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[70])) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(y)+52))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if C != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[70])) = l0
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k == 0 {
		goto g
	}
	f = c + 48
	l = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if E == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	p = l + -1
	if p != 0 {
		f = f + 16
		l = p
		goto h
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g&134479872 == 0 {
		goto i
	}
	if g&134217728 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	if g&262144 == 0 {
		goto k
	}
	K = 312
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	h = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[72])) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, _consts[71])) = N
	*(*int32)(unsafe.Add(a, _consts[75])) = h
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if P == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, _consts[21]))
	if V == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if W == 149 {
		j = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = i
	w = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	j = w
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	goto d
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s != 26 {
		u = d
		v = s
		goto n
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if S&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	v = T
n:
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	j = l1 + 28
	goto e
}
func Fn4470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, v, w, f, n, o, p, x, y, z, A, B, C, q, D int32
	var E, h, d, F, G, c, g, e, H, r, I, i, j, s, J, K int32
	var L, t, k, N, O, P, Q, R, S int32
	_, _ = v, L
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	v = Fn3473(m, l, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)+44))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(p) < uint32(o) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+56))
	m.StepsLeft = b - 1
	y = Fn5415(m, (x+n)<<4+48)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	h = B<<4 + 48
	d = y
e:
	if h == 0 {
		goto f
	}
	base.MemoryCopy(m, d, l0, h)
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e&255 != 8 {
		i = e
		goto b
	}
	if e&6291456 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[74]))
	if H == 1426 {
		i = e
		goto b
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	i = e | 2097152
b:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i | 17170432
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[70])) = s
	if j&393216 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = l0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b
	return K + 28 | 1
c:
	m.StepsLeft = b - 1
	R = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		m.StepsLeft = b
		return R
	}
a:
	m.StepsLeft = b
	return 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(f)+56))
	q = (o-p+C+n)<<4 + 48
	m.StepsLeft = b - 1
	D = Fn5415(m, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = q
	d = D
	goto e
h:
	if j&131072 != 0 {
		m.StepsLeft = b
		return 1
	}
	if j&262144 == 0 {
		goto i
	}
	L = 312
	t = *(*int32)(unsafe.Add(a, _consts[75]))
	k = *(*int32)(unsafe.Add(a, uint32(t)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[72])) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[71])) = O
	*(*int32)(unsafe.Add(a, _consts[75])) = k
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b
	return Q + 28 | 1
i:
	*(*int32)(unsafe.Add(a, _consts[72])) = l0
	goto j
}
func Fn4583(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3655(m, l0+4, z, h+12, A+B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = I
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if -1 < L {
		goto g
	}
	if j&255 != 12 {
		d = g
		q = j
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	d = p
	q = N
h:
	if q&255 != 10 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	s = P
j:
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
	u = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	l = l1 + 28
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if j&255 != 10 {
		goto k
	}
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	l = l1 + 28
	goto d
i:
	m.StepsLeft = b - 1
	e = Fn5391(m)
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
	goto j
k:
	ae = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto b
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	goto b
}
func Fn4764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, g, P, s, t, Q, u, R, v, S, T, k, U, w, V int32
	var x, l, W, d, e, X, Y, Z, y, aa, ab, ac, n, ad, z, ae int32
	var A, B, af, C, D, h, ag, ah, o, f, E, F, G, ai, p, H int32
	var aj, i, ak, I, al, am, q, an, J, ao, K, ap, aq, ar, r, as int32
	var L, at, N, j, au, av, aw int32
	var ax int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch P + -7 {
	case 0:
		l = g
		goto d
	default:
		u = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 1 {
		goto j
	}
	v = 0
k:
	m.StepsLeft = b - 1
	Fn4169(m, u, c+v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	j = k
c:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W != 4 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if X&4 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Y) <= uint32(d) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = Z + d<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aa != 0 {
		f = y
		goto f
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3609(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if as == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto a
	}
	j = r
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q == 7 {
		l = t
		goto d
	}
	u = t
	goto i
j:
	v = 16
	goto k
b:
	m.StepsLeft = b
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E&65280 == 0 {
		i = f
		goto g
	}
	if E&255 != 10 {
		p = f
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = F + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ai == 0 {
		i = G
		goto g
	}
	p = G
n:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	i = p
g:
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(I))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if an == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		j = q
		goto c
	}
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = B + (af|d)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != -1 {
		goto p
	}
	o = 0
q:
	if o == 0 {
		goto e
	}
	f = o
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4165(m, l, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		j = n
		goto c
	}
	goto a
p:
	h = B + D
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ag != d {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ah == 0 {
		o = h
		goto q
	}
r:
	C = h + 12
	goto o
}
func Fn4765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, O, g, P, s, t, Q, u, R, S, k, T, v, U, w int32
	var l, V, c, d, W, X, Y, x, Z, aa, ab, n, ac, y, ad, z int32
	var A, ae, B, C, h, af, ag, o, e, D, E, F, ah, p, G, ai int32
	var i, aj, H, ak, al, q, am, I, an, J, ao, ap, aq, r, ar, K int32
	var as, L, j, at, au, av int32
	var aw int64
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch P + -7 {
	case 0:
		l = g
		goto d
	default:
		u = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4169(m, u, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	w = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto a
	}
	j = k
c:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av + 28
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 4 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(X) <= uint32(c) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = Y + c<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Z != 0 {
		e = x
		goto f
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3609(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ar == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	L = as + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto a
	}
	j = r
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q == 7 {
		l = t
		goto d
	}
	u = t
	goto i
b:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D&65280 == 0 {
		i = e
		goto g
	}
	if D&255 != 10 {
		p = e
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = E + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ah == 0 {
		i = F
		goto g
	}
	p = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
	i = p
g:
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(H))) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J == 0 {
		j = q
		goto c
	}
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = A + (ae|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != -1 {
		goto n
	}
	o = 0
o:
	if o == 0 {
		goto e
	}
	e = o
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4165(m, l, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ac == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z == 0 {
		j = n
		goto c
	}
	goto a
n:
	h = A + C
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if af != c {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ag == 0 {
		o = h
		goto o
	}
p:
	B = h + 12
	goto m
}
func Fn5119(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, u, k, v, w, x, y, z, e, A, l, B, C int32
	var D, g, c, E, n, F, G, H, I, h, J, K, L, N, O, o int32
	var P, Q, R, S, T, U, f, p, V, W, i, j, X, q, Y, Z int32
	var aa int64
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch r + -1 {
	case 0:
		goto g
	default:
	case 6:
		goto d
	case 7:
		goto h
	case 9:
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn5120(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 1 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	T = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, _consts[80]))
	if s == t {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if u != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if w != 86 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x&-1073741824 == 1073741824 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn3114(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	l = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.StepsLeft = b
	return
b:
	g = 1
	m.StepsLeft = b - 1
	c = Fn3173(m, l0, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != 0 {
		h = g
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if H != 10147600 {
		h = g
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = int32(uint32(I&32) >> 5)
f:
	m.StepsLeft = b - 1
	J = Fn5284(m, c, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
m:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = p + -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if q&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	goto c
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, i, l, n, o, d, p, E, F, q, G, H, I, J, K int32
	var L, r, j, N, f, s, k, t, u, v, g, w, O, P, x, Q int32
	var R, S, T, U, V, y, z, W, h, X, Y, A, Z, aa, ab, B int32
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
	if i != 10 {
		d = l1
		p = i
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		j = n
		goto c
	}
	d = n
	p = o
j:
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
	I = Fn5103(m, d, e+15)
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
	Fn5128(m, 8564930, d, l2)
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
	Fn5345(m, 1, 8448408, 0)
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
	if k != 10 {
		g = l2
		w = k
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
	S = Fn5103(m, g, e+14)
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
	Fn5128(m, 8564930, f, g)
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
a:
	m.StepsLeft = b
	return 0
i:
	if h != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if Y&1 != 0 {
		goto f
	}
	A = 0
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	aa = Fn3405(m, Z, A, 8448408, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if f == l0 {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = B
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	h = W
	goto i
l:
	if f != l0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	if h == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		C = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = C
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ad = base.I32_rem_s(s, h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	c = 0
	goto b
}
func Fn5147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f, i, l, n, o, d, p, E, F, q, G, H, I, J, K int32
	var L, r, j, N, e, s, k, t, u, v, g, w, O, P, x, Q int32
	var R, S, T, U, V, y, z, W, h, X, A, Y, Z, B, aa, ab int32
	var ac, C, ad, c, ae int32
	_ = ab
	D = m.G0
	f = D - 16
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		j = l1
		goto c
	}
	if i != 10 {
		d = l1
		p = i
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		j = n
		goto c
	}
	d = n
	p = o
j:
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
	G = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, d, l2)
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
	I = Fn5103(m, d, f+15)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if K != 1 {
		e = d
		s = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8550157, d, l2)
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
	m.G0 = f + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8444259, 0)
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
	if k != 10 {
		g = l2
		w = k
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
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Q = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, e, g)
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
	S = Fn5103(m, g, f+14)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if U != 1 {
		h = S
		goto i
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8550157, e, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	e = j
	s = N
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
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	c = A
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	h = W
	goto i
l:
	if e != l0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = s << (uint(h) % 32)
	c = 0
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, _consts[70]))
	if Y == 0 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if Z&1 != 0 {
		goto f
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	ab = Fn3405(m, aa, B, 8444259, B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = -1
	if e == l0 {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = C
	goto b
}
func Fn5233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, d, e, W, X, Y, Z, aa, ab, ac, ad, ae, l, x, af int32
	var n, y, ag, o, z, ah, p, A, ai, q, B, aj, C, D, ak, E int32
	var i, F, al, G, am, H, I, g, an, r, ao, s, t, u, J, K int32
	var L, N, O, v, ap, aq, j, P, ar, as, at, au, av, aw, w, Q int32
	var ax, R, S, ay, az, aA, aB, aC, aD, f, T, h, U, aE, aF, aG int32
	var aH, aI, V, aJ, aK int32
	var aL, aM int64
	c = l1
	k = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < 8 {
		goto m
	}
	e = 33
	W = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	c = c + 8
	k = k + -8
	d = (((((((d*e+W)*e+X)*e+Y)*e+Z)*e+aa)*e+ab)*e+ac)*e + ad
	goto l
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F&12 == 0 {
		goto o
	}
	if F&8 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + Q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax + Q
	R = 24
	S = l2&-8 + R
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if az&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aA = Fn5420(m, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	T = 150
r:
	h = ay + w*R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	U = f + 16
	if l2 == 0 {
		goto s
	}
	base.MemoryCopy(m, U, l1, l2)
s:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(U+l2))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF & -17
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(h))) = aM
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = (aI | i) << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+V)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aK+V))) = w * 24
	m.StepsLeft = b
	return h
m:
	switch k {
	default:
		E = d
	case 1:
		goto t
	case 2:
		q = c
		B = d
		goto d
	case 3:
		goto u
	case 4:
		o = c
		z = d
		goto e
	case 5:
		goto v
	case 6:
		l = c
		x = d
		goto f
	case 7:
		goto w
	}
x:
	i = E | -2147483648
	goto n
g:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	E = D*33 + ak
	goto x
d:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = q + 1
	D = B*33 + aj
	goto g
h:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	B = A*33 + ai
	goto d
e:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	A = z*33 + ah
	goto h
i:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	z = y*33 + ag
	goto e
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	y = x*33 + af
	goto i
w:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	l = c + 1
	x = d*33 + ae
	goto f
t:
	C = c
	D = d
	goto g
u:
	p = c
	A = d
	goto h
v:
	n = c
	y = d
	goto i
j:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(au) < uint32(av) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (am|i)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto j
	}
	g = G + I
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if an != i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ao != l2 {
		goto b
	}
	s = 0
	if l2 == s {
		v = s
		goto k
	}
	t = r + 16
	u = l1
	J = l2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K != L {
		goto A
	}
	N = 1
	O = J + -1
	if O != 0 {
		t = t + N
		u = u + N
		J = O
		goto z
	}
	v = s
k:
	if v == 0 {
		goto B
	}
b:
	H = g + 12
	goto y
a:
	m.StepsLeft = b
	return 0
B:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap != 12 {
		j = g
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	j = aq
C:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if P == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
D:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(j))) = aL
	m.StepsLeft = b
	return j
A:
	v = K - L
	goto k
q:
	m.StepsLeft = b - 1
	aC = Fn5415(m, S)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
	T = 22
	goto r
}
func Fn5241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, x, y, z, A, f, B, C, D, E, F, G, H int32
	var h, I, J, k, K, L, N, O, l, n, o, e, P, p, Q, R int32
	var S, q, r, T, U, V, W, s, t, X, Y, Z, aa, u, ab, g int32
	var v, w int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == -2147483648 {
		goto f
	}
	c = i
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(x) <= uint32(int32(uint32(d)>>1)) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5203(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	s = 1
	t = c + s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + s
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = aa + c<<4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	g = u
	v = Y
	w = Z
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	m.StepsLeft = b
	return g
f:
	c = 0
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l * 24
	e = n + o
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = (P | c) << 2
	Q = *(*int32)(unsafe.Add(a, uint32(n+p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(R+p))) = o
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c < S {
		goto j
	}
	q = c + 1
	if q < c {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	g = e
	v = V
	w = U
	goto i
h:
	if j&8 == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) <= uint32(c) {
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	C = Fn5420(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
e:
	I = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = h - J<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(k+-8))) = -1
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(z) < uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
p:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L) < uint32(N) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
o:
	if f != 8 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto e
q:
	m.StepsLeft = b - 1
	G = Fn5415(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
k:
	r = 2147483647
	goto l
}
func Fn5294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, i, g, d, x, e, R, S, T, U, V, W, X, Y, f int32
	var Z, y, j, aa, z, k, ab, A, l, ac, B, n, ad, C, o, ae int32
	var D, E, af, p, F, ag, G, ah, H, I, q, ai, r, aj, s, t int32
	var u, J, K, L, N, O, v, h, ak, P, al, Q int32
	_ = ag
	w = 0
	c = 5381
	i = w
	g = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	x = l1 + g
	if !(uint32(x) < 8) {
		e = 33
		R = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		S = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
		T = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
		U = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
		V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
		W = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
		X = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
		Y = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
		c = (((((((c*e+R)*e+S)*e+T)*e+U)*e+V)*e+W)*e+X)*e + Y
		i = i + 8
		g = g + -8
		goto j
	}
	f = l0 - g
	switch x {
	default:
		p = c
	case 1:
		goto k
	case 2:
		C = c
		o = f
		goto a
	case 3:
		goto l
	case 4:
		A = c
		l = f
		goto b
	case 5:
		goto m
	case 6:
		y = c
		j = f
		goto c
	case 7:
		goto n
	}
o:
	F = p | -2147483648
	ag = 0
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	ah = *(*int32)(unsafe.Add(a, _consts[85]))
	H = G + (p|ah)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto q
	}
	q = G + I
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai != F {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != l1 {
		goto d
	}
	s = 0
	if l1 == s {
		v = s
		goto e
	}
	t = r + 16
	u = l0
	J = l1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K != L {
		goto s
	}
	N = 1
	O = J + -1
	if O != 0 {
		t = t + N
		u = u + N
		J = O
		goto r
	}
	v = s
e:
	if v == 0 {
		Q = r
		goto f
	}
d:
	H = q + 12
	goto p
g:
	af = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	p = D*33 + af
	goto o
a:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	D = C*33 + ae
	E = o + 1
	goto g
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = B*33 + ad
	o = n + 1
	goto a
b:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	B = A*33 + ac
	n = l + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	A = z*33 + ab
	l = k + 1
	goto b
c:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	z = y*33 + aa
	k = j + 1
	goto i
n:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	y = c*33 + Z
	j = l0 - g + 1
	goto c
k:
	D = c
	E = f
	goto g
l:
	B = c
	n = f
	goto h
m:
	z = c
	k = f
	goto i
f:
	m.StepsLeft = b
	return Q
q:
	m.StepsLeft = b - 1
	h = Fn5420(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	P = h + 16
	if l1 == 0 {
		goto u
	}
	base.MemoryCopy(m, P, l0, l1)
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(P+l1))) = uint8(al)
	Q = h
	goto f
s:
	v = K - L
	goto e
t:
	m.StepsLeft = b
	return 0
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, g, i, l, s, n, D, t, E, u, v, o, w, x, p int32
	var q, c, f, e, F, G, h, H, I, J, K, L, N, O, P, y int32
	var z, A, r, Q, R, d, B, C int32
	j = l2
	k = l1
	g = l2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 27 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&134233600 == 0 {
		goto b
	}
e:
	C = g + 1
f:
	j = j + -1
	k = k + 1
	g = C
	goto c
b:
	if i == 92 {
		goto e
	}
	if uint32((i+-127)&255) < 161 {
		goto g
	}
	B = g
h:
	C = B
	goto f
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		t = g
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = s + g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(D) {
		o = l
		w = n
		x = s
		goto j
	}
	t = n
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, t)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	o = u
	w = v + g
	x = v
j:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	p = l1
	q = l2
	c = o + x + 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto m
	}
	f = c + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = base.B2i32(e == 92)
	if e == 92 {
		goto n
	}
	if 160 < uint32((e+-127)&255) {
		goto o
	}
n:
	G = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	h = c + 2
	switch e + -9 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
	if e == 27 {
		goto u
	}
	if F == 0 {
		goto v
	}
	H = 92
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	d = h
a:
	p = p + 1
	q = q + -1
	c = d
	goto l
k:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b
	return
o:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	d = f
	goto a
v:
	P = 120
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(P)
	y = int32(uint32(e) >> 4)
	if uint32(e) < 160 {
		goto w
	}
	z = y + 55
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(z)
	A = c + 4
	r = e & 15
	if 9 < uint32(r) {
		goto y
	}
	Q = r | 48
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Q)
	d = A
	goto a
u:
	O = 101
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
	d = h
	goto a
r:
	N = 118
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(N)
	d = h
	goto a
s:
	L = 102
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(L)
	d = h
	goto a
p:
	K = 116
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(K)
	d = h
	goto a
t:
	J = 114
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	d = h
	goto a
q:
	I = 110
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	d = h
	goto a
w:
	z = y | 48
	goto x
y:
	R = r + 55
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(R)
	d = A
	goto a
g:
	B = g + 3
	goto h
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, r, H, c, i, I, J, K, L, N, O, P, s, Q, R int32
	var S, T, t, l, u, U, V, W, n, X, o, v, w, x, Y, j int32
	var Z, aa, p, ab, d, k, ac, ad, ae, af, ag, ah, ai, y, aj, ak int32
	var al, am, an, q, e, z, A, ao, h, ap, aq, ar, as, B, at, au int32
	var C, D, av, aw, ax, E, ay, az, F, aA, f int32
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = l0
	r = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[86]))))
	c = g + H
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch i + -118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto k
	case 1:
		goto l
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto e
	case 10, 11, 12, 14:
		goto e
	case 21, 26:
		goto m
	case 36, 38, 40, 42, 44:
		goto n
	case 49:
		goto o
	case 51, 52:
		goto e
	default:
	}
	if !(2 <= uint32(i+-4)) {
	}
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 139 {
		q = t
		e = c
		goto p
	}
	l = c + 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch u + -118 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		o = l
		v = u
	}
s:
	w = 0
	x = v&255 + -145
	if 18 < uint32(x) {
		goto t
	}
	if int32(1)<<(uint(x)%32)&262207 != 0 {
		f = w
		goto a
	}
t:
	m.StepsLeft = b - 1
	Y = Fn5511(m, o, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		f = w
		goto a
	}
	j = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	p = j + Z<<8 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 120 {
		j = p
		goto u
	}
	d = p + 3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch k + -118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto v
	case 1:
		goto w
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto g
	case 10, 11, 12, 14:
		goto g
	case 21, 26:
		goto x
	case 36, 38, 40, 42, 44:
		goto y
	case 49:
		goto z
	case 51, 52:
		goto g
	default:
	}
	if !(2 <= uint32(k+-4)) {
	}
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = an
	e = d
p:
	z = q & 255
	switch z + -127 {
	case 0, 4:
		goto A
	case 1, 2, 3, 5, 7, 12:
		goto h
	case 6:
		goto B
	case 8, 9, 13, 14:
		goto C
	case 10, 11, 15, 16:
		goto D
	default:
	}
	A = z + -85
	if 9 < uint32(A) {
		goto h
	}
	if int32(1)<<(uint(A)%32)&515 == 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ao != 12 {
		goto b
	}
	h = 0
	if h < l3 {
		f = h
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if ap&l1 != 0 {
		f = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if aq|l4 != 0 {
		f = h
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if ar&128 == 0 {
		goto c
	}
	f = h
a:
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
E:
	f = 1
	goto a
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))))
	c = c + T
	goto d
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))))
	c = c + R + S
	goto d
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N != 149 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = c + O<<8 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q != 121 {
		goto e
	}
	c = s + 3
	goto d
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	c = c + K<<8 + L + 4
	goto d
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	c = c + I<<8 + J
	goto d
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n
	v = X
	goto s
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	n = l + V<<8 + W
	goto i
q:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	n = l + U
	goto i
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))))
	d = d + am
	goto f
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))))
	d = d + ak + al
	goto f
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ag != 149 {
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	y = d + ah<<8 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aj != 121 {
		goto g
	}
	d = y + 3
	goto f
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	d = d + ae<<8 + af + 4
	goto f
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	d = d + ac<<8 + ad
	goto f
c:
	E = 120
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	F = g + ay<<8 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aA == E {
		g = F
		r = E
		goto j
	}
	goto E
h:
	if uint32((q+-29)&255) < 254 {
		goto b
	}
	goto c
B:
	m.StepsLeft = b - 1
	ax = Fn5511(m, e, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto b
	}
	goto c
A:
	m.StepsLeft = b - 1
	aw = Fn5511(m, e, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto b
	}
	goto c
D:
	B = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	C = at<<8 | au
	if uint32(C) < 32 {
		goto F
	}
	D = B
G:
	m.StepsLeft = b - 1
	av = Fn5511(m, e, D|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto b
	}
	goto c
C:
	m.StepsLeft = b - 1
	as = Fn5511(m, e, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto c
	}
	goto b
F:
	D = B << (uint(C) % 32)
	goto G
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, c, f, F, n, i, G, H, o, I, J, j, K, L, p int32
	var N, O, g, k, P, Q, q, R, S, l, T, U, r, V, W, s int32
	var t, e, X, d, Y, u, Z, aa, ab, ac, ad, ae, v, w, x, y int32
	var z, A, B, C, D, af int32
	h = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967291 < uint32(f+-6) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	A = 1
	B = h
	C = n
	D = n
h:
	m.StepsLeft = b - 1
	Fn3421(m, A, B, 0, C, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
j:
	j = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K != 6 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
l:
	if f != 2 {
		goto m
	}
	e = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5539(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	m.StepsLeft = b
	return
d:
	A = 9
	B = x
	C = y
	D = z
	goto h
e:
	x = v
	y = 4
	z = w
	goto d
i:
	o = 1
	m.StepsLeft = b - 1
	I = Fn3453(m, i, c+28, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		v = o
		w = i
		goto e
	}
	goto j
k:
	p = 2
	m.StepsLeft = b - 1
	N = Fn3453(m, j, c+24, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		v = p
		w = j
		goto e
	}
	goto l
m:
	g = l0 + 80
	if uint32(f) < 4 {
		e = g
		goto b
	}
	k = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P != 4 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
p:
	if f != 5 {
		e = g
		goto b
	}
	l = l0 + 112
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if T != 4 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	e = g
	goto b
f:
	x = s
	y = 0
	z = t
	goto d
o:
	q = 4
	m.StepsLeft = b - 1
	R = Fn3446(m, k, c+20, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		s = q
		t = k
		goto f
	}
	goto p
q:
	r = 5
	m.StepsLeft = b - 1
	V = Fn3446(m, l, c+16, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		e = g
		goto b
	}
	s = r
	t = l
	goto f
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != -2147483648 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
	m.StepsLeft = b - 1
	Fn3433(m, 5, 8513341, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn5542(m, d, ab, l1, e, l2, ac, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae + -1
	goto c
}
func Fn5557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, g, J, h, d, K, L, N, q, r, s, O, P, t, e int32
	var Q, R, S, u, v, w, T, U, x, f, V, W, X, y, z, A int32
	var Y, Z, B, i, C, aa, D, ab, ac, ad, E, F, G, H, ae, af int32
	var ag, ah, j, k, l, n, o, p, ai int32
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(g+-6) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	l = 1
	n = h
	o = h
	p = h
c:
	m.StepsLeft = b - 1
	Fn3421(m, l, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch K + -6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = 1
	m.StepsLeft = b - 1
	O = Fn3453(m, d, c+12, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = d
		k = s
		goto b
	}
	t = 0
k:
	e = l0 + 64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch Q + -6 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	w = 2
	m.StepsLeft = b - 1
	T = Fn3453(m, e, c+8, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = e
		k = w
		goto b
	}
	x = 0
n:
	f = l0 + 80
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch V + -6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	A = 3
	m.StepsLeft = b - 1
	Y = Fn3453(m, f, c+4, A)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		j = f
		k = A
		goto b
	}
	B = 0
q:
	if g != 3 {
		goto r
	}
	G = 0
	H = -1
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5558(m, l1, t, ae, x, af, B, ag, H, G, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	l = 9
	n = 26
	o = j
	p = k
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	t = r
	goto k
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = N
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	q = L
	r = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	x = v
	goto n
m:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 0
	v = S
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	u = R
	v = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	B = z
	goto q
p:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	y = 0
	z = X
	goto f
o:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	y = W
	z = 0
	goto f
r:
	i = l0 + 96
	C = 4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa != C {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = D
u:
	if g == 5 {
		goto v
	}
	F = 0
w:
	G = F
	H = E
	goto s
t:
	m.StepsLeft = b - 1
	ab = Fn3446(m, i, c, 4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		l = 9
		n = 0
		o = i
		p = C
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ad
	goto u
v:
	F = l0 + 112
	goto w
}
func Fn5740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, p, q, d, U, V, W, r, X, s, l, Y, t, u int32
	var n, Z, o, v, w, x, y, z, A, B, C, D, E, e, F, b int32
	var g, G, h, i, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = q & 15
	switch d {
	default:
		y = p
		z = c
		A = f
		B = k
	case 1, 2, 3, 4:
		goto d
	case 5, 6, 7, 8:
		goto e
	case 9, 10, 11, 12:
		goto f
	case 13, 14, 15:
		goto g
	}
h:
	C = A ^ l2
	D = B ^ l2
	E = z ^ l2
	e = C + D + E + (y ^ l2)
	F = e + D
	b = 16
	g = -2048144789
	G = (int32(uint32(F)>>(uint(b)%32)) ^ F) * g
	h = 13
	i = -1028477387
	H = (int32(uint32(G)>>(uint(h)%32)) ^ G) * i
	I = int32(uint32(H)>>(uint(b)%32)) ^ H
	J = (int32(uint32(e)>>(uint(b)%32)) ^ e) * g
	K = (int32(uint32(J)>>(uint(h)%32)) ^ J) * i
	L = e + C
	N = (int32(uint32(L)>>(uint(b)%32)) ^ L) * g
	O = (int32(uint32(N)>>(uint(h)%32)) ^ N) * i
	P = int32(uint32(O)>>(uint(b)%32)) ^ O
	Q = e + E
	R = (int32(uint32(Q)>>(uint(b)%32)) ^ Q) * g
	S = (int32(uint32(R)>>(uint(h)%32)) ^ R) * i
	T = int32(uint32(S)>>(uint(b)%32)) ^ S
	j = I + (int32(uint32(K)>>(uint(b)%32)) ^ K) + P + T
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = j + T
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j + P
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = j + I
	return
a:
	y = (int32(uint32(o*597399067)>>17)|o*-888307712)*-1425107063 ^ p
	z = v
	A = w
	B = x
	goto h
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Z
	v = t
	w = u
	x = (int32(uint32(n*-1425107063)>>16)|n*-1752629248)*951274213 ^ k
	goto a
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = s
	u = (int32(uint32(l*951274213)>>15)|l*-1781923840)*-1578923117 ^ f
	n = Y
	goto b
g:
	r = int32(uint32(q) >> (uint(128-d<<3) % 32))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = (int32(uint32(r*-1578923117)>>14)|r*776732672)*597399067 ^ c
	l = X
	goto c
f:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = c
	l = int32(uint32(W) >> (uint(96-d<<3) % 32))
	goto c
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = c
	u = f
	n = int32(uint32(V) >> (uint(64-d<<3) % 32))
	goto b
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(uint32(U) >> (uint(32-d<<3) % 32))
	v = c
	w = f
	x = k
	goto a
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var D, r, E, s, c, F, o, t, G, H, e, I, f, g, J, K int32
	var L, N, O, P, h, u, Q, R, S, T, b, v, w, x, y, U int32
	var i, j, k, z, V, A, W, B, X, C, p, l, n, q int32
	if l1 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = D + l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E | base.B2i32(uint32(s) < uint32(r|l2))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(s) < uint32(c+l2) {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+c+24, l1, l2)
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = F + l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
a:
	m.StepsLeft = d
	return
c:
	o = l1 + l2
	if c == 0 {
		h = l1
		goto e
	}
	t = 16 - c
	if t == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+24+c, l1, t)
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = -2048144777
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 13
	g = -1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotl(H*e+I, f) * g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotl(J*e+K, f) * g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_rotl(L*e+N, f) * g
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotl(O*e+P, f) * g
	h = l1 - G + 16
e:
	u = o + -16
	if uint32(u) < uint32(h) {
		l = h
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = h
	v = Q
	w = R
	x = S
	y = T
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -2048144777
	j = 13
	k = -1640531535
	z = base.I32_rotl(U*i+y, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = base.I32_rotl(V*i+x, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = base.I32_rotl(W*i+w, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	X = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = base.I32_rotl(X*i+v, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	p = b + 16
	if uint32(p) <= uint32(u) {
		b = p
		v = C
		w = B
		x = A
		y = z
		goto h
	}
	l = p
g:
	if uint32(o) <= uint32(l) {
		goto a
	}
	n = o - l
	if n == 0 {
		q = n
		goto b
	}
	base.MemoryCopy(m, l0+24, l, n)
	q = n
	goto b
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, ad, K, ae, L int64
	var g, af, k, N, c, O, l, v, P, ag, n, ah, o, p, Q, R int32
	var d, S, T, U, w, x, y, z, ai, h, V, W, aj, A, e, i int32
	var B, C, D, ak, j, X, E, F, G, H, Y, Z, f, al, q, am int32
	var r, s, aa, ab, I, t, u, J int32
	if l1 == 0 {
	} else {
		ac = *(*int64)(unsafe.Add(b, uint32(l0)+528))
		*(*int64)(unsafe.Add(b, uint32(l0)+528)) = ac + base.I64_extend_i32_u(l2)
		g = *(*int32)(unsafe.Add(b, uint32(l0)+512))
		if 256 < uint32(g+l2) {
			k = l1 + l2
			N = *(*int32)(unsafe.Add(b, uint32(l0)+560))
			if N != 0 {
				c = N
			} else {
				c = l0 + 64
			}
			if g == 0 {
				d = l1
			} else {
				O = 256
				l = l0 + O
				v = O - g
				if v == 0 {
				} else {
					base.MemoryCopy(m, l+g, l1, v)
				}
				P = l0 + 520
				ag = *(*int32)(unsafe.Add(b, uint32(l0)+536))
				n = 4
				ah = *(*int32)(unsafe.Add(b, uint32(l0)+540))
				o = *(*int32)(unsafe.Add(b, uint32(P)))
				p = ag - o
				if uint32(n) < uint32(p) {
					m.StepsLeft = a - 1
					Fn5790(m, l0, l, c+o<<3, n)
					b = m.M
					a = m.StepsLeft
					R = o + n
				} else {
					m.StepsLeft = a - 1
					Fn5790(m, l0, l, c+o<<3, p)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn5791(m, l0, c+ah)
					b = m.M
					a = m.StepsLeft
					Q = n - p
					m.StepsLeft = a - 1
					Fn5790(m, l0, l+p<<6, c, Q)
					b = m.M
					a = m.StepsLeft
					R = Q
				}
				*(*int32)(unsafe.Add(b, uint32(P))) = R
				*(*int32)(unsafe.Add(b, uint32(l0)+512)) = 0
				d = l1 + v
			}
			S = k - d
			T = *(*int32)(unsafe.Add(b, uint32(l0)+536))
			if uint32(S) <= uint32(T<<6) {
				if S < 257 {
					t = d
				} else {
					Z = l0 + 520
					f = d
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						al = *(*int32)(unsafe.Add(b, uint32(l0)+536))
						q = 4
						am = *(*int32)(unsafe.Add(b, uint32(l0)+540))
						r = *(*int32)(unsafe.Add(b, uint32(Z)))
						s = al - r
						if uint32(q) < uint32(s) {
							m.StepsLeft = a - 1
							Fn5790(m, l0, f, c+r<<3, q)
							b = m.M
							a = m.StepsLeft
							ab = r + q
						} else {
							m.StepsLeft = a - 1
							Fn5790(m, l0, f, c+r<<3, s)
							b = m.M
							a = m.StepsLeft
							m.StepsLeft = a - 1
							Fn5791(m, l0, c+am)
							b = m.M
							a = m.StepsLeft
							aa = q - s
							m.StepsLeft = a - 1
							Fn5790(m, l0, f+s<<6, c, aa)
							b = m.M
							a = m.StepsLeft
							ab = aa
						}
						*(*int32)(unsafe.Add(b, uint32(Z))) = ab
						I = f + 256
						if uint32(I) < uint32(k+-256) {
							f = I
							continue
						}
						break
						break
					}
					base.MemoryCopy(m, l0+448, f+192, int32(64))
					t = I
				}
			} else {
				U = *(*int32)(unsafe.Add(b, uint32(l0)+520))
				w = T - U
				x = d
				y = c + U<<3
				z = w
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if z == 0 {
						break
					}
					m.StepsLeft = a - 1
					Fn5792(m, l0, x, y)
					b = m.M
					a = m.StepsLeft
					x = x + 64
					y = y + 8
					z = z + -1
					continue
					break
				}
				ai = *(*int32)(unsafe.Add(b, uint32(l0)+540))
				h = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if h == 64 {
						break
					}
					V = l0 + h
					ad = *(*int64)(unsafe.Add(b, uint32(c+ai+h)))
					K = *(*int64)(unsafe.Add(b, uint32(V)))
					*(*int64)(unsafe.Add(b, uint32(V))) = (ad ^ int64(uint64(K)>>47) ^ K) * 2654435761
					h = h + 8
					continue
					break
				}
				*(*int32)(unsafe.Add(b, uint32(l0)+520)) = 0
				W = 6
				aj = *(*int32)(unsafe.Add(b, uint32(l0)+536))
				A = aj
				e = int32(uint32(d^-1+k)>>(uint(W)%32)) - w
				i = d + w<<(uint(W)%32)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(e) < uint32(A) {
						break
					}
					B = i
					C = c
					D = A
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if D == 0 {
							break
						}
						m.StepsLeft = a - 1
						Fn5792(m, l0, B, C)
						b = m.M
						a = m.StepsLeft
						B = B + 64
						C = C + 8
						D = D + -1
						continue
						break
					}
					ak = *(*int32)(unsafe.Add(b, uint32(l0)+540))
					j = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if j == 64 {
							break
						}
						X = l0 + j
						ae = *(*int64)(unsafe.Add(b, uint32(c+ak+j)))
						L = *(*int64)(unsafe.Add(b, uint32(X)))
						*(*int64)(unsafe.Add(b, uint32(X))) = (ae ^ int64(uint64(L)>>47) ^ L) * 2654435761
						j = j + 8
						continue
						break
					}
					E = *(*int32)(unsafe.Add(b, uint32(l0)+536))
					A = E
					e = e - E
					i = i + E<<6
					continue
					break
				}
				F = i
				G = c
				H = e
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if H == 0 {
						break
					}
					m.StepsLeft = a - 1
					Fn5792(m, l0, F, G)
					b = m.M
					a = m.StepsLeft
					F = F + 64
					G = G + 8
					H = H + -1
					continue
					break
				}
				*(*int32)(unsafe.Add(b, uint32(l0)+520)) = e
				Y = i + e<<6
				base.MemoryCopy(m, l0+448, Y+-64, int32(64))
				t = Y
			}
			u = k - t
			if u == 0 {
				J = u
			} else {
				base.MemoryCopy(m, l0+256, t, u)
				J = u
			}
		} else {
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, l0+g+256, l1, l2)
			}
			af = *(*int32)(unsafe.Add(b, uint32(l0)+512))
			J = af + l2
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+512)) = J
	}
	m.StepsLeft = a
	return
}
func Fn5853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, o, ah, ai, aj, A, ak, B, al, am, e, p, an, ao, ap int32
	var C, aq, D, ar, E, F, q, as, at, f, g, x, au, av, aw, G int32
	var ax, H, ay, I, J, r, az, aA, h, i, y, aB, aC, aD, K, aE int32
	var L, aF, N, O, s, aG, aH, t, j, z, aI, aJ, aK, P, aL, Q int32
	var aM, R, S, u, aN, aO, k, l, v, aP, aQ, aR, T, aS, U, aT int32
	var V, W, w, aU, aV, n, aW, aX, aY, aZ, X, a0, a1, Y, Z, a2 int32
	var a3, a4, a5, d, a6, aa, a7, a8, a9, ba, ab, bb, bc, ac, ad, bd int32
	var be, bf, bg, ae, bh, bi, af, bj, bk, bl, bm, bn, bo int32
	_, _, _, _, _, _ = al, a0, a2, a7, bb, bj
	ag = m.G0
	c = ag - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	ai = Fn3462(m, ah, 8470412, c+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	A = o + -12
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	if ak == 0 {
		goto n
	}
	B = 0
	m.StepsLeft = b - 1
	al = Fn3385(m, B, 8409612, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an&4 == p {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ao) <= uint32(p) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = ap + 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aq != 0 {
		f = C
		goto e
	}
d:
	f = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au&4 == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(av) <= uint32(x) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = aw + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ax != 0 {
		h = G
		goto g
	}
f:
	h = 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aB&4 == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aC) <= uint32(y) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	K = aD + 32
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aE != 0 {
		t = K
		goto i
	}
h:
	t = 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	z = 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aI&4 == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aJ) <= uint32(z) {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	P = aK + 48
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aL != 0 {
		k = P
		goto k
	}
j:
	k = 0
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aP&v == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aQ) <= uint32(v) {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = aR + 64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aS != 0 {
		n = T
		goto m
	}
l:
	n = 0
m:
	if f == 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aW != 6 {
		goto c
	}
	if k == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aX != 4 {
		goto c
	}
	if h == 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aY != 4 {
		goto c
	}
	if t == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ == 7 {
		goto t
	}
c:
	X = 0
	m.StepsLeft = b - 1
	a0 = Fn3385(m, X, 8516460, X)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = D + (ar|p)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	q = D + F
	as = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if as != p {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if at == 0 {
		f = q
		goto e
	}
v:
	E = q + 12
	goto u
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = H + (ay|x)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto f
	}
	r = H + J
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if az != x {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aA == 0 {
		h = r
		goto g
	}
x:
	I = r + 12
	goto w
q:
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = L + (aF|y)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto h
	}
	s = L + O
	aG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aG != y {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aH == 0 {
		t = s
		goto i
	}
z:
	N = s + 12
	goto y
r:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = Q + (aM|z)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto j
	}
	u = Q + S
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aN != z {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aO == 0 {
		k = u
		goto k
	}
B:
	R = u + 12
	goto A
s:
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = U + (aT|v)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto l
	}
	w = U + W
	aU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aU != v {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aV == 0 {
		n = w
		goto m
	}
D:
	V = w + 12
	goto C
t:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y&1 == 0 {
		goto E
	}
	Z = 0
	m.StepsLeft = b - 1
	a2 = Fn3385(m, Z, 8499735, Z)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	d = Fn5821(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
	aa = 0
	m.StepsLeft = b - 1
	a7 = Fn3385(m, aa, 8461677, aa)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a9 != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	ab = 0
	m.StepsLeft = b - 1
	bb = Fn3405(m, ab, ab, 8499692, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
G:
	ac = o + -16
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	m.StepsLeft = b - 1
	ad = Fn5831(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+-8))) = Y
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32, int32))(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	ae = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, ac, a4, t)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ae == 0 {
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	af = 0
	m.StepsLeft = b - 1
	bj = Fn3405(m, af, af, 8561814, c+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5854(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
H:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3471(m, o, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5932(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, x, b, y, z, o, g, e, p, A, B, q, C, r, D, s int32
	var E, F, G, H, I, h, t, J, f, K, L, i, N, O, j, P int32
	var Q, R, u, S, T, U, V, W, X, d, v, Y, Z, k, l, w int32
	var aa, ab, ac int32
	var ad, ae int64
	_, _ = G, W
	n = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if y&8 == n {
		o = n
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = z
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	if e != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	if p == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+16))
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	if A == B {
		goto b
	}
h:
	q = 0
	m.StepsLeft = c - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g+-24))))
	if D == 0 {
		h = e
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	m.StepsLeft = c - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, b+20, b+12, b+24, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = I
i:
	if r != 0 {
		goto j
	}
	t = 0
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if J&4 == 0 {
		j = h
		goto d
	}
	m.StepsLeft = c - 1
	f = Fn5399(m)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, f, L, int32(152))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if N&64 != 0 {
		j = f
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	j = f
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn4818(m, j, P, Q, b+32, r, t, o)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if u != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if S != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 16
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	W = Fn3405(m, V, U, 8507383, b)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
j:
	t = l0 + 48
	goto k
e:
	if u != 10 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v != 1 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	m.StepsLeft = c - 1
	Fn5410(m, d)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = v + -1
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if w&65280 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	goto c
}
func Fn5933(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, v, w, x, g, e, n, y, z, o, A, B, p, C, D int32
	var E, F, G, h, H, I, f, J, K, i, L, N, j, O, P, q int32
	var Q, r, R, S, T, U, V, W, d, s, X, Y, k, l, t, Z int32
	var aa, ab int32
	var ac, ad int64
	_, _ = E, V
	u = m.G0
	b = u - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	m.StepsLeft = c - 1
	w = Fn3462(m, v, 8470412, b+16)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	if e != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if n == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = *(*int32)(unsafe.Add(a, _consts[88]))
	if y == z {
		goto b
	}
g:
	o = 0
	m.StepsLeft = c - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g+-24))))
	if B == 0 {
		h = e
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	m.StepsLeft = c - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, b+36, b+28, b+40, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = G
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if I&4 == 0 {
		j = h
		goto d
	}
	m.StepsLeft = c - 1
	f = Fn5399(m)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, f, K, int32(152))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if L&64 != 0 {
		j = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	j = f
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = 0
	m.StepsLeft = c - 1
	Fn4818(m, j, O, P, b+48, q, q, H)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if r != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 16
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	V = Fn3405(m, U, T, 8507383, b)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
e:
	if r != 10 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 1 {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	m.StepsLeft = c - 1
	Fn5410(m, d)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = s + -1
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if t&65280 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	goto c
}
func Fn6044(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, y, z, d, k, A, B, l, C, D, E, F, G int32
	var H, e, I, J, n, o, p, K, h, q, L, f, N, r, O, P int32
	var i, Q, s, R, S, t, T, U, V, W, g, j, X, u, Y int32
	var Z int64
	_, _ = F, V
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	m.StepsLeft = c - 1
	x = Fn3462(m, w, 8388918, b+32)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(z+-16)))
	if d != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	if A == B {
		goto a
	}
f:
	l = 0
	m.StepsLeft = c - 1
	Fn5351(m, l, 8408976, l)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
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
	m.StepsLeft = c - 1
	D = Fn3467(m, d)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto a
	}
	F = 324
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	e = Fn3163(m, d, H, 3)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = G
	if e == 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n&65280 == 0 {
		f = e
		goto c
	}
	if n&255 != 10 {
		h = e
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = o + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if K == 0 {
		f = p
		goto c
	}
	h = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	f = h
c:
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if u&65280 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s != 0 {
		g = s
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + t
	*(*int32)(unsafe.Add(a, uint32(b))) = R + t
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	V = Fn3405(m, U, T, 8399179, b)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r != 0 {
		g = r
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + i
	m.StepsLeft = c - 1
	Fn5351(m, 0, 8453360, b+i)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, A, h, d, o, B, C, p, D, E, F int32
	var G, H, e, i, I, J, K, q, j, k, L, N, O, P, Q, R int32
	var r, S, T, l, U, V, W, f, n, s, X, Y, g, t, u, Z int32
	var aa, ab, ac int32
	_, _ = O, ab
	v = m.G0
	c = v - 32
	m.G0 = c
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	y = Fn3462(m, x, 8568273, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if A != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if d != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	C = *(*int32)(unsafe.Add(a, _consts[88]))
	if B == C {
		goto b
	}
h:
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	E = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	G = *(*int32)(unsafe.Add(a, uint32(d)+104))
	H = *(*int32)(unsafe.Add(a, uint32(d)+100))
	e = H
	i = G * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+20)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&4 == 0 {
		goto k
	}
	if k&q == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if L == d {
		goto e
	}
c:
	e = e + 24
	i = i + -24
	goto i
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+-24))))
	if Q == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if R&1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	m.StepsLeft = b - 1
	l = m.T0[T].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = W
	n = V
	s = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if X&4 == 0 {
		goto m
	}
	g = s
	t = f + 16
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	if u == 12 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6068(m, d, g, 0, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ab = Fn5240(m, aa, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	f = t
	n = n + -1
	s = g
	goto l
e:
	m.StepsLeft = b - 1
	Fn6068(m, d, J, j, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn5241(m, K, c+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
k:
	if k&q == 0 {
		goto c
	}
	goto e
m:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = Y
	t = f + 24
	goto n
}
func Fn6103(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, af, ag, ah, e, C, ai, aj, D, ak, al, am, an, p, ao int32
	var E, f, ap, F, aq, c, ar, q, G, H, as, at, I, d, J, au int32
	var av, r, s, aw, K, t, L, j, k, ax, N, ay, az, O, u, P int32
	var v, Q, R, S, T, aA, aB, w, x, aC, U, y, V, l, n, aD int32
	var W, aE, aF, X, z, Y, A, Z, aG, o, aH, aI, aa, aJ, h, aK int32
	var aL, aM, ab, ac, i, aN, aO, B, aP, aQ, aR, aS, ad, aT, aU int32
	_, _, _ = au, aA, aP
	ae = m.G0
	g = ae - 16
	m.G0 = g
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ah+-16)))
	if e != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	if C == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	if ai == aj {
		goto b
	}
l:
	D = 0
	m.StepsLeft = b - 1
	Fn5351(m, D, 8408976, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	al = *(*int32)(unsafe.Add(a, uint32(e)+292))
	if al == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	am = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	p = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+292))
	E = p << 2
	f = *(*int32)(unsafe.Add(a, uint32(ao+E)))
	if f == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F != 0 {
		h = F
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	c = Fn5184(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 4
	G = -1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if uint32(H) < uint32(as) {
		goto q
	}
	o = 0
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aH&64 != 0 {
		h = o
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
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
	i = Fn5415(m, ac&-8+24)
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
	aP = Fn536(m, i+B, ab+3, 8427399, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+292))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E)))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.StepsLeft = b - 1
	Fn3480(m, l1, ad+16, aT, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
o:
	p = p + 1
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
s:
	aG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o = aG
	goto r
q:
	at = *(*int32)(unsafe.Add(a, uint32(e)+288))
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	d = *(*int32)(unsafe.Add(a, uint32(at+q)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != 0 {
		r = J
		goto t
	}
	m.StepsLeft = b - 1
	au = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = av
t:
	s = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(s+(aw|r)<<2)))
	if K == -1 {
		goto f
	}
	t = s + K
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L == d {
		v = t
		goto g
	}
	j = t
	k = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ax != r {
		goto d
	}
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != ay {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn7207(m, k+16, d+16, N)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		v = j
		goto g
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto f
	}
	u = s + O
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if P != d {
		j = u
		k = P
		goto u
	}
	v = u
g:
	Q = v
v:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R + 40
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		w = T
		goto w
	}
	m.StepsLeft = b - 1
	aA = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aB
w:
	x = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(aC|w)<<2)))
	if U == -1 {
		goto h
	}
	y = x + U
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == c {
		A = y
		goto i
	}
	l = y
	n = V
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aD != w {
		goto e
	}
	if n == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aE {
		goto e
	}
	m.StepsLeft = b - 1
	aF = Fn7207(m, n+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		A = l
		goto i
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == -1 {
		goto h
	}
	z = x + X
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != c {
		l = z
		n = Y
		goto x
	}
	A = z
i:
	Z = A
y:
	if Z == 0 {
		q = q + 8
		G = H
		goto p
	}
	goto s
f:
	Q = 0
	goto v
h:
	Z = 0
	goto y
}
func Fn6275(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, f, af, ag, ah, g, p, ai, aj, ak, B, al, C, am, D int32
	var E, q, an, ao, h, i, w, ap, aq, ar, F, as, G, at, H, I int32
	var r, au, av, j, k, x, aw, ax, ay, J, az, K, aA, L, N, s int32
	var aB, aC, l, n, y, aD, aE, aF, O, aG, P, aH, Q, R, t, aI int32
	var aJ, d, aK, aL, S, aM, aN, aO, aP, T, U, aQ, V, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8 int32
	var o, a9, W, X, z, A, Y, Z, ba, bb, aa, u, ab, v, ac, bc int32
	var ad, bd, be, bf, bg int32
	_, _, _, _ = aO, aV, a7, bf
	ae = m.G0
	c = ae - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	ag = Fn3462(m, af, 8470412, c+32)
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
	p = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai&4 == p {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aj) <= uint32(p) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = ak + 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if al != 0 {
		h = B
		goto g
	}
f:
	h = 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ap&4 == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(aq) <= uint32(w) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = ar + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if as != 0 {
		j = F
		goto i
	}
h:
	j = 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aw&4 == 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(ax) <= uint32(x) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = ay + 32
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if az != 0 {
		l = J
		goto k
	}
j:
	l = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = 3
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aD&4 == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aE) <= uint32(y) {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	O = aF + 48
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aG != 0 {
		d = O
		goto m
	}
l:
	d = 0
m:
	if h == 0 {
		goto c
	}
	if j == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aK != 4 {
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aL != 7 {
		goto c
	}
	if d == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if S == 1 {
		goto e
	}
	if S == 6 {
		goto e
	}
c:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	aO = Fn3385(m, aN, 8516417, aM)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = C + (am|p)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto f
	}
	q = C + E
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != p {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ao == 0 {
		h = q
		goto g
	}
t:
	D = q + 12
	goto s
p:
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = G + (at|w)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto h
	}
	r = G + I
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if au != w {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if av == 0 {
		j = r
		goto i
	}
v:
	H = r + 12
	goto u
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = K + (aA|x)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto j
	}
	s = K + N
	aB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aB != x {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aC == 0 {
		l = s
		goto k
	}
x:
	L = s + 12
	goto w
r:
	P = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Q = P + (aH|y)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto l
	}
	t = P + R
	aI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aI != y {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aJ == 0 {
		d = t
		goto m
	}
z:
	Q = t + 12
	goto y
e:
	T = f + -64
	U = f + -40
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ&-16842752 | V&16842751
	if V&16777216 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5095(m, T)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+-56))) = 0
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3471(m, f, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[21]))
	if a0 != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a1 != 6 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = Fn4823(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if e != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 16
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	a7 = Fn3405(m, a6, a5, 8412683, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
A:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if uint32((aS+-7)&255) < 2 {
		goto D
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	aV = Fn3385(m, aU, 8408653, aT)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn6255(m, l0+16, T, j, 0, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto B
C:
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if e == o {
		goto n
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if a9&1 == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if W != 0 {
		goto F
	}
	ac = 0
G:
	if ac != 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc + ad
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	bf = Fn3405(m, be, bd, 8495441, c+ad)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f+-8))) = e
	goto b
d:
	ac = v
	goto G
E:
	aa = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(u == o)
	if u == o {
		v = ab
		goto d
	}
	if u != 0 {
		aa = u
		goto H
	}
	v = ab
	goto d
F:
	X = W + 1
	z = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = X + -1
	Y = 0
	Z = base.B2i32(A != Y)
	if A == Y {
		v = Z
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+284))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+z)))
	if bb != o {
		X = A
		z = z + 4
		goto I
	}
	v = Z
	goto d
}
func Fn6346(m *base.Module, l0 int32, l1 int32) {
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
	if w == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = h + -88
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != 0 {
		goto h
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5351(m, l, 8507004, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(h+-84)))
	n = *(*int32)(unsafe.Add(a, uint32(k+z*40)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+64))
	o = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, n, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+-76))))
	if C&8 == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto j
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if F&64 != 0 {
		e = g
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	e = g
f:
	m.StepsLeft = b - 1
	f = Fn6339(m, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+80))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
m:
	j = 16
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Q = Fn5301(m, f+j, N, e+j, O, d+j, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	q = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	if p&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	s = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto e
	}
	if r&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto c
l:
	m.StepsLeft = b - 1
	H = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
	goto f
n:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
p:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, w, S, T, U, g, V, h, W, x, y, q, r, z, A int32
	var X, Y, B, j, C, k, D, Z, aa, ab, ac, E, ad, l, ae, f int32
	var d, af, F, e, ag, s, t, u, G, H, ah, n, I, ai, o, J int32
	var aj, ak, al, K, L, am, an, i, p, v, ao, ap, aq, ar, as, at int32
	var N, O, au, av, aw, ax, P, ay, Q, az int32
	_ = au
	R = m.G0
	c = R - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	T = Fn3462(m, S, 8568861, c+16)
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
	if g != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
e:
	m.StepsLeft = b - 1
	l = Fn6478(m, w+-4168)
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
	d = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if f == F {
		goto g
	}
	base.MemoryCopy(m, e, l+16, f)
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f))) = uint8(ag)
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if s != 0 {
		goto h
	}
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	v = Fn6483(m, p)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ap = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[94]))
	if aq == ar {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		N = 6
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
	N = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	O = 0
	m.StepsLeft = b - 1
	au = Fn349(m, v, p, p+184, 8408287, 11, O, 1, c+32, O)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	if P&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[94]))
	if g == h {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if W&1 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if x != 0 {
		goto n
	}
	D = 0
o:
	if D != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[94]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	E = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac + E
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + E
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458524, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
d:
	D = k
	goto o
m:
	B = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(j == h)
	if j == h {
		k = C
		goto d
	}
	if j != 0 {
		B = j
		goto p
	}
	k = C
	goto d
n:
	y = x + 1
	q = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = y + -1
	z = 0
	A = base.B2i32(r != z)
	if r == z {
		k = A
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+284))
	Y = *(*int32)(unsafe.Add(a, uint32(X+q)))
	if Y != h {
		y = r
		q = q + 4
		goto q
	}
	k = A
	goto d
h:
	t = e + s
	u = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = t + -1 + u
	if uint32(G) < uint32(e) {
		goto s
	}
	H = u + -1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ah == 47 {
		u = H
		goto r
	}
	n = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = t + n
	if uint32(I) < uint32(e) {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ai != 47 {
		goto v
	}
	o = n
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = t + o
	if uint32(J) < uint32(e) {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aj != 47 {
		goto y
	}
	o = o + -1
	goto w
s:
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(an)
	i = 1
	goto c
y:
	K = s + o
	L = 1
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(K+e+L))) = uint8(am)
	i = K + L
	goto c
x:
	al = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(al)
	i = 1
	goto c
u:
	ak = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ak)
	i = 1
	goto c
v:
	n = n + -1
	goto t
i:
	m.StepsLeft = b - 1
	Fn6487(m, v+-4168, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, c, T, U, k, V, W, v, X, Y, Z, aa, ab int32
	var ac, w, ad, x, ae, af, l, f, ag, n, ah, o, ai, p, aj, q int32
	var g, y, z, A, B, r, C, D, E, s, F, G, ak, h, e, H int32
	var I, J, i, al, K, L, N, t, O, am, j, an, P, u, ao, ap int32
	var aq, ar int32
	Q = m.G0
	d = Q - 32
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		goto g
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
	m.G0 = d + 32
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	T = Fn6479(m, c+-4168)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if V&64 != 0 {
		v = 6
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	v = 262
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	m.StepsLeft = b - 1
	aa = Fn3474(m, l1, Z, 2, d, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ac == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	if aa == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = c + -4104
	if f&3 == 0 {
		g = f
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	if ag != 0 {
		goto i
	}
	e = f - f
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto f
	}
	J = e + I + 1
	m.StepsLeft = b - 1
	i = Fn5415(m, J&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	K = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	L = i + 16
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	t = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if t == K {
		goto k
	}
	base.MemoryCopy(m, L, N+16, t)
k:
	O = L + t
	am = 47
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(am)
	P = i
	u = O + 1
l:
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, u, f, e)
m:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = P
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100]))) = ar
	goto d
a:
	m.StepsLeft = b
	return
c:
	e = h - f
	goto j
b:
	y = g + -5
	z = g + -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto n
	}
	E = B
	s = r
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak != 0 {
		E = G
		s = s + F
		goto o
	}
	h = G
	goto c
i:
	n = c + -4103
	if n&3 == 0 {
		g = n
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	if ah == 0 {
		h = n
		goto c
	}
	o = c + -4102
	if o&3 == 0 {
		g = o
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))))
	if ai == 0 {
		h = o
		goto c
	}
	p = c + -4101
	if p&3 == 0 {
		g = p
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))))
	if aj == 0 {
		h = p
		goto c
	}
	q = c + -4100
	if q&3 != 0 {
		h = q
		goto c
	}
	g = q
	goto b
f:
	m.StepsLeft = b - 1
	j = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j
	u = j + 16
	goto l
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, B, C, D, E, p, q, r, F, s, t, G, d int32
	var H, l, I, u, J, K, L, v, N, w, g, n, O, h, i, j int32
	var x, P, Q, R, S, T, e, U, V, W, X, Y, Z, aa, ab, ac int32
	var f, ad, ae, af, y, ag, k int32
	var ah int64
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if A&2 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn6586(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = B
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
f:
	m.StepsLeft = b - 1
	D = Fn6587(m, c+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto g
	}
	k = 0
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	p = c + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	r = Fn5198(m, l0, q)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		t = r
		goto c
	}
i:
	d = 0
j:
	if d == 0 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	if l2 == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if u&65280 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
d:
	m.StepsLeft = b - 1
	Fn6589(m, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = d
	goto b
k:
	v = 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + v
	if l2 != 0 {
		goto m
	}
	h = v
	i = o
	j = o
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == 0 {
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if P&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	U = Fn5226(m, l0, x, c+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	y = W
q:
	m.StepsLeft = b - 1
	Fn6589(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = y
	goto b
c:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	d = G
	goto j
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	s = Fn5264(m, l0, F)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto i
	}
	t = s
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	goto d
m:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n&65280 == 0 {
		h = n
		i = w
		j = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	h = n
	i = w
	j = g
	goto e
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Y&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Z = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	ad = Fn5242(m, l0, X, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	y = af
	goto q
o:
	m.StepsLeft = b - 1
	S = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto p
r:
	m.StepsLeft = b - 1
	ab = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = ab
	goto s
}
func Fn6766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, h, e, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, f, N, O, P, Q, i, R, j int32
	var k, g, l, S, T, d, U, V, W, X, n, Y, o, Z, aa, p int32
	var ab, ac, ad, ae, af, ag, q, ah, ai, aj, ak, al int32
	_, _, _, _, _ = A, J, ac, ae, ak
	r = m.G0
	c = r - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = h + -16
	m.StepsLeft = b - 1
	u = Fn6733(m, e, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if x&2 == 0 {
		goto f
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	A = Fn3385(m, z, 8557871, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	C = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	m.StepsLeft = b - 1
	E = Fn3115(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn5221(m, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn5240(m, I, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	N = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	P = *(*int32)(unsafe.Add(a, uint32(h+-12)))
	m.StepsLeft = b - 1
	Fn3476(m, c, 8421456, 5, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn5201(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	if f == 0 {
		goto c
	}
	j = 0
	if j < f {
		goto g
	}
	k = j
h:
	g = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == g {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	d = S + T*g
	if l2 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	m.StepsLeft = b - 1
	Fn3484(m, c+32, 8516785, 4, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if X == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
k:
	o = d + 16
	m.StepsLeft = b - 1
	Fn3484(m, c+32, 8389803, 8, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if aa == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
l:
	m.StepsLeft = b - 1
	ac = Fn5240(m, i, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	g = g + 1
	goto i
c:
	m.StepsLeft = b - 1
	Fn3484(m, c, 8413993, 13, c+48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ak = Fn5240(m, aj, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
g:
	k = f
	goto h
j:
	m.StepsLeft = b - 1
	ae = Fn5240(m, i, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ag == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	goto d
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, bu, k, s, K, L, g, c, x, aA, l, bv, bw, bx, by, bz int32
	var bA, bB, bC, t, bD, aB, N, bE, aC, O, bF, aD, P, bG, aE, Q int32
	var bH, aF, R, bI, aG, aH, bJ, S, aI, bK, aJ, aK, D, bL, T, bM int32
	var bN, E, bO, aL, aM, aN, U, V, aO, h, d, y, aP, n, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, u, bX, aQ, W, bY, aR, X, bZ, aS, Y int32
	var b0, aT, Z, b1, aU, aa, b2, aV, aW, b3, ab, aX, b4, aY, aZ, F int32
	var b5, ac, b6, b7, G, b8, ad, b9, ca, cb, o, H, a0, ae, cc, af int32
	var ag, a1, i, e, z, a2, p, cd, ce, cf, cg, ch, ci, cj, ck, v int32
	var cl, a3, ah, cm, a4, ai, cn, a5, aj, co, a6, ak, cp, a7, al, cq int32
	var a8, a9, cr, am, ba, cs, bb, bc, I, ct, an, cu, cv, A, bd, ao int32
	var ap, be, j, f, B, bf, q, cw, cx, cy, cz, cA, cB, cC, cD, w int32
	var cE, bg, aq, cF, bh, ar, cG, bi, as, cH, bj, at, cI, bk, au, cJ int32
	var bl, bm, cK, av, bn, cL, bo, bp, J, cM, aw, cN, cO, C, ax, cP int32
	var bq, cQ, ay, cR, br, cS, cT, cU, cV, cW, bs, cX, cY, cZ, c0, bt int32
	var r int32
	az = 0
	bu = m.G0
	k = bu - 32
	m.G0 = k
	s = -1
	K = 8421456
	L = 5
	g = 5381
	c = az
	x = az
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = L + x
	if uint32(aA) < 8 {
		goto I
	}
	l = 33
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	g = (((((((g*l+bv)*l+bw)*l+bx)*l+by)*l+bz)*l+bA)*l+bB)*l + bC
	c = c + 8
	x = x + -8
	goto H
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return r
J:
	if E == 0 {
		r = s
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bO != 4 {
		r = s
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if l3 == 0 {
		goto K
	}
	aM = aL & 3
	if aM != 0 {
		aN = aM
		goto h
	}
	r = s
	goto a
I:
	t = K - x
	switch aA {
	default:
		S = g
	case 1:
		goto L
	case 2:
		aF = g
		R = t
		goto i
	case 3:
		goto M
	case 4:
		aD = g
		P = t
		goto j
	case 5:
		goto N
	case 6:
		aB = g
		N = t
		goto k
	case 7:
		goto O
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = aI + (bK|S)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != -1 {
		goto R
	}
	E = 0
S:
	goto J
l:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	S = aG*33 + bJ
	goto P
i:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aG = aF*33 + bI
	aH = R + 1
	goto l
m:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aF = aE*33 + bH
	R = Q + 1
	goto i
j:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aE = aD*33 + bG
	Q = P + 1
	goto m
n:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aD = aC*33 + bF
	P = O + 1
	goto j
k:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aC = aB*33 + bE
	O = N + 1
	goto n
O:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	aB = g*33 + bD
	N = K - x + 1
	goto k
L:
	aG = g
	aH = t
	goto l
M:
	aE = g
	Q = t
	goto m
N:
	aC = g
	O = t
	goto n
R:
	D = aI + aK
	bL = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bL != S|-2147483648 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if T == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bM != L {
		goto c
	}
	m.StepsLeft = b - 1
	bN = Fn7207(m, T+16, K, L)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		E = D
		goto S
	}
c:
	aJ = D + 12
	goto Q
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aN
	U = 8413993
	V = 13
	aO = 0
	h = 5381
	d = aO
	y = aO
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = V + y
	if uint32(aP) < 8 {
		goto U
	}
	n = 33
	bP = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[117]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[120]))))
	h = (((((((h*n+bP)*n+bQ)*n+bR)*n+bS)*n+bT)*n+bU)*n+bV)*n + bW
	d = d + 8
	y = y + -8
	goto T
K:
	if aL != 0 {
		r = s
		goto a
	}
	aN = 0
	goto h
V:
	if G == 0 {
		r = s
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if b8 != 7 {
		r = s
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	o = ca
	H = cb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if a0 == 0 {
		goto d
	}
	if l3 == 0 {
		goto X
	}
	if a0 != 7 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if cc != 2 {
		goto b
	}
	af = 8516785
	ag = 4
	a1 = 0
	i = 5381
	e = a1
	z = a1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = ag + z
	if uint32(a2) < 8 {
		goto Z
	}
	p = 33
	cd = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))))
	ch = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))))
	i = (((((((i*p+cd)*p+ce)*p+cf)*p+cg)*p+ch)*p+ci)*p+cj)*p + ck
	e = e + 8
	z = z + -8
	goto Y
U:
	u = U - y
	switch aP {
	default:
		ab = h
	case 1:
		goto aa
	case 2:
		aU = h
		aa = u
		goto o
	case 3:
		goto ab
	case 4:
		aS = h
		Y = u
		goto p
	case 5:
		goto ac
	case 6:
		aQ = h
		W = u
		goto q
	case 7:
		goto ad
	}
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = aX + (b4|ab)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ != -1 {
		goto ag
	}
	G = 0
ah:
	goto V
r:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	ab = aV*33 + b3
	goto ae
o:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aV = aU*33 + b2
	aW = aa + 1
	goto r
s:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aU = aT*33 + b1
	aa = Z + 1
	goto o
p:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aT = aS*33 + b0
	Z = Y + 1
	goto s
t:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aS = aR*33 + bZ
	Y = X + 1
	goto p
q:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aR = aQ*33 + bY
	X = W + 1
	goto t
ad:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))))
	aQ = h*33 + bX
	W = U - y + 1
	goto q
aa:
	aV = h
	aW = u
	goto r
ab:
	aT = h
	Z = u
	goto s
ac:
	aR = h
	X = u
	goto t
ag:
	F = aX + aZ
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if b5 != ab|-2147483648 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ac == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if b6 != V {
		goto e
	}
	m.StepsLeft = b - 1
	b7 = Fn7207(m, ac+16, U, V)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		G = F
		goto ah
	}
e:
	aY = F + 12
	goto af
b:
	if H != 0 {
		goto ai
	}
	bt = 0
aj:
	r = bt
	goto a
d:
	o = o + (b9<<1&8 ^ 24)
	H = H + -1
	goto W
X:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if cW == 0 {
		goto ak
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
ak:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6734(m, cY, o, l2)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[21]))
	if c0 != 0 {
		goto b
	}
	goto d
al:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = 8389803
	ap = 8
	be = 0
	j = 5381
	f = be
	B = be
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = ap + B
	if uint32(bf) < 8 {
		goto an
	}
	q = 33
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))))
	j = (((((((j*q+cw)*q+cx)*q+cy)*q+cz)*q+cA)*q+cB)*q+cC)*q + cD
	f = f + 8
	B = B + -8
	goto am
Z:
	v = af - z
	switch a2 {
	default:
		am = i
	case 1:
		goto ao
	case 2:
		a7 = i
		al = v
		goto v
	case 3:
		goto ap
	case 4:
		a5 = i
		aj = v
		goto w
	case 5:
		goto aq
	case 6:
		a3 = i
		ah = v
		goto x
	case 7:
		goto ar
	}
as:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bb = ba + (cs|am)<<2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != -1 {
		goto au
	}
	A = 0
av:
	goto al
y:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	am = a8*33 + cr
	goto as
v:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	a8 = a7*33 + cq
	a9 = al + 1
	goto y
z:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	a7 = a6*33 + cp
	al = ak + 1
	goto v
w:
	co = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	a6 = a5*33 + co
	ak = aj + 1
	goto z
A:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a5 = a4*33 + cn
	aj = ai + 1
	goto w
x:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a4 = a3*33 + cm
	ai = ah + 1
	goto A
ar:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))))
	a3 = i*33 + cl
	ah = af - z + 1
	goto x
ao:
	a8 = i
	a9 = v
	goto y
ap:
	a6 = i
	ak = v
	goto z
aq:
	a4 = i
	ai = v
	goto A
au:
	I = ba + bc
	ct = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ct != am|-2147483648 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if an == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if cu != ag {
		goto f
	}
	m.StepsLeft = b - 1
	cv = Fn7207(m, an+16, af, ag)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		A = I
		goto av
	}
f:
	bb = I + 12
	goto at
aw:
	if A == 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if bq&65280 == 0 {
		goto ax
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ + 1
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	br = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	if br&65280 == 0 {
		goto ay
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS + 1
ay:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6734(m, cT, k, l2)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, _consts[21]))
	if cV == 0 {
		goto d
	}
	goto b
an:
	w = ao - B
	switch bf {
	default:
		av = j
	case 1:
		goto az
	case 2:
		bk = j
		au = w
		goto B
	case 3:
		goto aA
	case 4:
		bi = j
		as = w
		goto C
	case 5:
		goto aB
	case 6:
		bg = j
		aq = w
		goto D
	case 7:
		goto aC
	}
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bo = bn + (cL|av)<<2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != -1 {
		goto aF
	}
	C = 0
aG:
	goto aw
E:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	av = bl*33 + cK
	goto aD
B:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bl = bk*33 + cJ
	bm = au + 1
	goto E
F:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bk = bj*33 + cI
	au = at + 1
	goto B
C:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bj = bi*33 + cH
	at = as + 1
	goto F
G:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bi = bh*33 + cG
	as = ar + 1
	goto C
D:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bh = bg*33 + cF
	ar = aq + 1
	goto G
aC:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))))
	bg = j*33 + cE
	aq = ao - B + 1
	goto D
az:
	bl = j
	bm = w
	goto E
aA:
	bj = j
	at = w
	goto F
aB:
	bh = j
	ar = w
	goto G
aF:
	J = bn + bp
	cM = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cM != av|-2147483648 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aw == 0 {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cN != ap {
		goto g
	}
	m.StepsLeft = b - 1
	cO = Fn7207(m, aw+16, ao, ap)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		C = J
		goto aG
	}
g:
	bo = J + 12
	goto aE
u:
	m.StepsLeft = b
	return 0
ai:
	bt = -1
	goto aj
}
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, c, C, k, D, E, l, F, n, o, p, g, f, q, G int32
	var i, r, s, H, t, I, u, d, J, K, L, v, w, h, x, N int32
	var O, y, j, P, Q, z, R, S, A, T, U int32
	_ = T
	B = m.G0
	e = B - 16
	m.G0 = e
	if l5 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn3221(m, l5)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	k = Fn6832(m, l2, l3, l6)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	F = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l2 - F
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	if E&64 != 0 {
		goto d
	}
	n = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if o < 5 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	g = c + 96
	f = p + 64
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p+o<<4) <= uint32(f) {
		goto b
	}
	q = 4
	G = *(*int32)(unsafe.Add(a, uint32(f+q)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(f+r)))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = s
	*(*int32)(unsafe.Add(a, uint32(g+q))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if s&65280 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
g:
	t = 12
	I = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(g+t))) = I
	u = 16
	g = g + u
	f = f + u
	goto f
b:
	m.StepsLeft = b - 1
	T = Fn5241(m, l0, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	if l1 < 256 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn5205(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = 4
	h = L + v<<(uint(w)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b - 1
	x = Fn6832(m, l2, l3, l6)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l4
	if O&64 != 0 {
		goto i
	}
	y = 262
j:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	j = v + 3
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j - P + Q
	goto b
a:
	m.StepsLeft = b
	return
d:
	n = 6
	goto e
h:
	m.StepsLeft = b - 1
	z = Fn6832(m, l2, l3, l6)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	S = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if S&64 != 0 {
		goto k
	}
	A = 262
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	goto b
i:
	y = 6
	goto j
k:
	A = 6
	goto l
}
func Fn6824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, ar, I, as, j, at, k, d, au, J, av, aw, ax, K, l int32
	var ay, r, L, s, az, N, t, u, v, O, P, Q, R, S, w, x int32
	var y, aA, aB, aC, T, h, z, e, i, A, U, aD, V, f, W, aE int32
	var B, aF, aG, X, aH, g, C, D, aI, Y, E, F, G, Z, aa, ab int32
	var ac, ad, H, ae, af, aJ, ag, ah, ai, aK, aL, aM, aN, aj, n, aO int32
	var o, p, ak, al, aP, am, an, ao, aQ, aR, aS, aT, ap, q, aU int32
	aq = m.G0
	c = aq - 32
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar == 1 {
		goto k
	}
	I = 1
	m.StepsLeft = b - 1
	Fn3420(m, I, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	k = l0 + 16
	d = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch au + -4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 3:
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ak != 10 {
		am = d
		an = ak
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = al + 8
	an = aP
o:
	ao = an & 255
	switch ao {
	case 0:
		ap = 8464064
		goto f
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	aT = Fn3416(m, ao)
	a = m.M
	b = m.StepsLeft
	q = aT
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8457016, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	T = 0
	h = aB
	z = aC
	e = T
	i = T
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if A == 0 {
		o = e
		p = i
		goto c
	}
	if A != 10 {
		V = A
		f = h
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = aD
	f = U + 8
u:
	switch V&255 + -4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ae != 10 {
		ag = f
		ah = ae
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = aJ
x:
	ai = ah & 255
	switch ai {
	case 0:
		aj = 8464064
		goto g
	default:
	case 2:
		goto y
	case 3:
		goto z
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	aN = Fn3416(m, ai)
	a = m.M
	b = m.StepsLeft
	n = aN
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8457310, c+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
m:
	m.StepsLeft = b - 1
	l = Fn6826(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == r {
		goto B
	}
	L = 2
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != az {
		x = L
		goto h
	}
	N = 16
	t = 0
	if s == t {
		w = t
		goto i
	}
	u = l + N
	v = r + N
	O = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P != Q {
		goto D
	}
	R = 1
	S = O + -1
	if S != 0 {
		u = u + R
		v = v + R
		O = S
		goto C
	}
	w = t
i:
	if w != 0 {
		x = L
		goto h
	}
B:
	x = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto a
l:
	m.StepsLeft = b - 1
	J = Fn6825(m, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if J == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == ax {
		goto E
	}
	K = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto a
E:
	K = 3
	goto F
D:
	w = P - Q
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	h = h + (aA<<1&8 ^ 24)
	z = z + -1
	e = o
	i = p
	goto s
w:
	if i != 0 {
		g = i
		goto G
	}
	m.StepsLeft = b - 1
	X = Fn6826(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if X == 0 {
		goto a
	}
	g = X
G:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == C {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D != aI {
		o = e
		p = g
		goto c
	}
	Y = 16
	E = 0
	if D == E {
		H = E
		goto j
	}
	F = g + Y
	G = C + Y
	Z = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aa != ab {
		goto J
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		F = F + ac
		G = G + ac
		Z = ad
		goto I
	}
	H = E
j:
	if H != 0 {
		o = e
		p = g
		goto c
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
v:
	if e != 0 {
		B = e
		goto K
	}
	m.StepsLeft = b - 1
	W = Fn6825(m, k)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if W == 0 {
		goto a
	}
	B = W
K:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF != aG {
		o = B
		p = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
J:
	H = aa - ab
	goto j
g:
	n = aj
	goto e
z:
	aj = 8477836
	goto g
y:
	n = 8481809
	goto e
A:
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	n = aM + 16
	goto e
f:
	q = ap
	goto d
q:
	ap = 8477836
	goto f
p:
	q = 8481809
	goto d
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	q = aS + 16
	goto d
}
func Fn7258(m *base.Module, l0 int64, l1 int64) float64 {
	b := m.M
	var E, a, f, F, G, p, c, u, g, v, H int32
	var h, i, n, w, j, x, y, d, z, q, r, I, J, A, s, t int64
	var B, K, o, C, e, D, k, l int64
	_ = G
	E = m.G0
	a = E - 32
	m.G0 = a
	h = l1 & 281474976710655
	i = int64(uint64(l1)>>48) & 32767
	f = base.I32_wrap_i64(i)
	if 2045 < uint32(f+-15361) {
		goto g
	}
	n = int64(uint64(l0)>>60) | h<<4
	w = l0 & 1152921504606846975
	if uint64(w) < 576460752303423489 {
		goto h
	}
	j = n + 1
b:
	F = base.B2i32(4503599627370495 < uint64(j))
	if 4503599627370495 < uint64(j) {
		goto i
	}
	x = j
j:
	k = x
	l = base.I64_extend_i32_u(F) + base.I64_extend_i32_u(f+-15360)
a:
	m.G0 = a + 32
	return base.F64_reinterpret_i64(l<<52 | l1&int64(-9223372036854775807-1) | k)
g:
	if l0|h == 0 {
		goto c
	}
	if i != 32767 {
		goto c
	}
	k = int64(uint64(l0)>>60) | h<<4 | 2251799813685248
	l = 2047
	goto a
h:
	if w != 576460752303423488 {
		j = n
		goto b
	}
	j = n&1 + n
	goto b
i:
	x = 0
	goto j
c:
	if !(uint32(f) <= 17406) {
		k = 0
		l = 2047
		goto a
	}
	G = base.B2i32(i == 0)
	if i == 0 {
		goto k
	}
	p = 15361
l:
	c = p - f
	if !(c <= 112) {
		y = 0
		k = y
		l = y
		goto a
	}
	if i == 0 {
		goto m
	}
	d = h | 281474976710656
n:
	if p == f {
		v = 0
		goto o
	}
	u = a + 16
	g = 128 - c
	if g&64 == 0 {
		goto p
	}
	q = 0
	r = l0 << (uint(base.I64_extend_i32_u(g+-64)) % 64)
d:
	*(*int64)(unsafe.Add(b, uint32(u))) = q
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = r
	I = *(*int64)(unsafe.Add(b, uint32(a)+16))
	J = *(*int64)(unsafe.Add(b, uint32(a)+24))
	v = base.B2i32(I|J != 0)
o:
	if c&64 == 0 {
		goto q
	}
	s = int64(uint64(d) >> (uint(base.I64_extend_i32_u(c+-64)) % 64))
	t = 0
e:
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	B = *(*int64)(unsafe.Add(b, uint32(a)))
	K = *(*int64)(unsafe.Add(b, uint32(a)+8))
	o = int64(uint64(B)>>60) | K<<4
	C = B&1152921504606846975 | base.I64_extend_i32_u(v)
	if uint64(C) < 576460752303423489 {
		goto r
	}
	e = o + 1
f:
	H = base.B2i32(4503599627370495 < uint64(e))
	if 4503599627370495 < uint64(e) {
		goto s
	}
	D = e
t:
	k = D
	l = base.I64_extend_i32_u(H)
	goto a
k:
	p = 15360
	goto l
m:
	d = h
	goto n
p:
	if g == 0 {
		q = l0
		r = d
		goto d
	}
	z = base.I64_extend_i32_u(g)
	q = l0 << (uint(z) % 64)
	r = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(64-g))%64)) | d<<(uint(z)%64)
	goto d
q:
	if c == 0 {
		s = l0
		t = d
		goto e
	}
	A = base.I64_extend_i32_u(c)
	s = d<<(uint(base.I64_extend_i32_u(64-c))%64) | int64(uint64(l0)>>(uint(A)%64))
	t = int64(uint64(d) >> (uint(A) % 64))
	goto e
r:
	if C != 576460752303423488 {
		e = o
		goto f
	}
	e = o&1 + o
	goto f
s:
	D = e ^ 4503599627370496
	goto t
}
