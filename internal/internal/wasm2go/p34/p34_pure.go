package p34

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p33"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, k, s, Q, R, S, T, t, u, v, w, x, y int64
	var U, c, z, A, B, C, g, V, j, W, X, l, n, Y, o, Z int32
	var h, aa, d, ab, ac, ad, ae, af, ag, i, D, E, ah, ai, F, aj int32
	var e, p, G, H, I, J, K, ak, f, q, L, N, O, P int32
	_, _ = S, aa
	r = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	z = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	A = l0
	B = z
	k = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(A) {
		goto b
	}
	C = 16
	g = c + C
	V = m.G0
	j = V - C
	m.G0 = j
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(X) <= uint32(W) {
		n = 0
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn48(m, g, j+8)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		n = l
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Q = int64(uint64(s) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = base.I32_wrap_i64(s) & 7
	n = l
c:
	m.G0 = j + 16
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y != 1 {
		goto g
	}
	o = 16
	Z = m.G0
	h = Z - o
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	aa = Fn48(m, c+o, h+8)
	a = m.M
	b = m.StepsLeft
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + o
	t = R
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = ai
	B = ah
	k = t
	goto f
b:
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	F = 8488643
	m.StepsLeft = b - 1
	aj = Fn7221(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn56(m, c+4, 15, F, aj)
	a = m.M
	b = m.StepsLeft
	e = c + 4
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G != 0 {
		goto j
	}
	if p == 0 {
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	Fn7238(m, p)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	v = 0
k:
	I = c + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7238(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
l:
	y = v
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return y
g:
	d = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch ab {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 5:
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ag
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	D = i
r:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(D) <= uint32(E) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
s:
	t = k
	goto h
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	i = af + 4
	goto a
p:
	m.StepsLeft = b - 1
	T = Fn49(m, d)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	i = ae + base.I32_wrap_i64(T)
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	i = ad + 8
	goto a
n:
	m.StepsLeft = b - 1
	S = Fn49(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ac
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	K = 8483650
	m.StepsLeft = b - 1
	ak = Fn7221(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn56(m, c+4, 15, K, ak)
	a = m.M
	b = m.StepsLeft
	f = c + 4
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L != 0 {
		goto t
	}
	if q == 0 {
		w = 0
		goto e
	}
	m.StepsLeft = b - 1
	Fn7238(m, q)
	a = m.M
	b = m.StepsLeft
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	x = 0
u:
	O = c + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7238(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
v:
	y = x
	goto m
d:
	v = u
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	u = base.I64_extend_i32_u(p)<<32 | base.I64_extend_i32_u(G)
	goto d
e:
	x = w
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	w = base.I64_extend_i32_u(q)<<32 | base.I64_extend_i32_u(L)
	goto e
}
func Fn215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, u, c, i, j, v, k, l, e, n, o, w, x, y, f, z int32
	var d, A, p, g, B, C, D, E, F, G, q, r, s, t, H int32
	_ = B
	h = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i) < 2 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	q = j
	r = h
	s = k
	t = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, q, r, 0, s, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	l = 1
	if i == 0 {
		g = l
		goto b
	}
	e = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 6 {
		goto h
	}
	o = 1
	if n == o {
		f = 0
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn3453(m, e, c+28, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	q = 9
	r = o
	s = 5
	t = e
	goto f
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+108))
	m.StepsLeft = b - 1
	Fn3555(m, C, D, F, c+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
d:
	if d == 0 {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto j
	}
	p = 262
k:
	g = p
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = z
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	d = f
	goto d
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	f = y
	goto c
j:
	p = 6
	goto k
}
func Fn304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, C, q, r, s, D, t, E, F, g, u, h, v, i int32
	var c, j, k, l, G, H, w, x, y, d, e, I, J, K, n, L int32
	var N, O, z, P, A, Q, R, S, T, U, V, B, W int32
	_ = U
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == 0 {
		goto a
	}
	o = 80
	m.StepsLeft = b - 1
	p = Fn7212(m, f, o)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C == o {
		goto f
	}
	q = 0
g:
	if q != 0 {
		goto h
	}
	r = 112
	m.StepsLeft = b - 1
	s = Fn7212(m, f, r)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if D == r {
		goto i
	}
	t = 0
j:
	if t == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if E&255 == 0 {
		goto d
	}
a:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if O == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	A = P + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	S = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 775
	*(*int32)(unsafe.Add(a, _consts[5])) = S
k:
	m.StepsLeft = b - 1
	U = Fn5226(m, 11252608, l0, 11257232)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == 0 {
		goto a
	}
	u = 8520319
	h = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == h {
		d = u
		e = h
		goto c
	}
	i = g + 1
	c = u
	j = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j & 255
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto m
	}
	d = c
	e = k
c:
	m.StepsLeft = b - 1
	I = Fn7086(m, e)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	K = Fn7086(m, J)
	a = m.M
	b = m.StepsLeft
	if I-K != 0 {
		goto a
	}
	n = 0
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto k
h:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if F != 0 {
		goto a
	}
	goto d
f:
	q = p
	goto g
i:
	t = s
	goto j
n:
	d = x
	e = h
	goto c
m:
	if j&255 == l {
		goto o
	}
	m.StepsLeft = b - 1
	G = Fn7086(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	H = Fn7086(m, l)
	a = m.M
	b = m.StepsLeft
	if G != H {
		d = c
		e = k
		goto c
	}
o:
	w = 1
	x = c + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y != 0 {
		i = i + w
		c = x
		j = y
		goto l
	}
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, l, t, d, c, u, v, w, g, h, n, x, y, o, z int32
	var A, i, B, C, D, E, j, k, e, p, q, F, G, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) < 1073741824 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn118(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn332(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w + g
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(base.B2i32(l2 != h))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8582652
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	n = Fn339(m, d, g, g, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	y = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(base.B2i32(y == 0))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+56))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = D * 24
	k = E
	e = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if p == 0 {
		q = e
		goto e
	}
	if p != 12 {
		goto c
	}
	q = e + 1
e:
	j = j + -24
	k = k + 24
	e = q
	goto d
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	m.StepsLeft = b - 1
	F = Fn5217(m, i, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = F
	m.StepsLeft = b
	return c
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[10])) = k
	c = 11253624
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if g != n {
		d = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	d = p
c:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = r + 16
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != t {
		e = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	e = v
e:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = x + 16
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+137)))
	if y == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if i != z {
		f = i
		goto g
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	f = B
g:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = D + 16
f:
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (E - j) >> 4
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, h, i, q, r, f, s, j, t, e, g int32
	var u, k, v, w int32
	var x, y int64
	l = m.G0
	c = l - 64
	m.G0 = c
	if l6 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	if l6 == 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	y = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
c:
	if l1 != 0 {
		d = l1
		goto d
	}
	if l0 != 0 {
		goto f
	}
	d = 0
d:
	if l2 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		g = h
		goto b
	}
g:
	if d == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn5195(m, d+40, l3, l4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r + f
	m.StepsLeft = b - 1
	Fn5345(m, f, 8427359, c+f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8430792, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l0 == 0 {
		k = d
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = u
j:
	m.StepsLeft = b - 1
	Fn4818(m, g, l0, k, l5, l6, c+32, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c + 64
	m.StepsLeft = b
	return l5
e:
	if l2 == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	g = e
	goto b
h:
	m.StepsLeft = b - 1
	j = Fn3644(m, l3, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	e = j
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var f, c, g, e, h, i, j, k, a, l int32
	f = l0
	m.StepsLeft = d - 1
	c = Fn417(m, 24)
	b = m.M
	d = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(f)
	if l1 == e {
		if l2 == 0 {
			if l3 == 0 {
				if l4 != 0 {
					k = int32(*(*uint16)(unsafe.Add(b, uint32(l4))))
					switch k + -64 {
					case 0:
						a = l4 + 20
					case 1:
						a = l4 + 20
					default:
						a = l4 + 4
					}
				} else {
					a = 11252084
				}
			} else {
				j = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
				switch j + -64 {
				case 0:
					a = l3 + 20
				case 1:
					a = l3 + 20
				default:
					a = l3 + 4
				}
			}
		} else {
			i = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
			switch i + -64 {
			case 0:
				a = l2 + 20
			case 1:
				a = l2 + 20
			default:
				a = l2 + 4
			}
		}
	} else {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
		switch h + -64 {
		case 0:
			a = l1 + 20
		case 1:
			a = l1 + 20
		default:
			a = l1 + 4
		}
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = d
	return c
}
func Fn907(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, G, u, H, d, e, I, c, J, j, f, K, v, w, k, l int32
	var x, y, L, N, z, g, A, h, B, O, i, C, P, Q, R, S int32
	var n, D, T, o, p, q, r, s, U, E, V, F, W, X, Y, Z int32
	var aa, ab int32
	_ = W
	t = 1
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G == t {
		goto f
	}
	u = 1
	m.StepsLeft = a - 1
	Fn3420(m, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	o = d
	p = t
	q = d
	r = d
	s = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, p, o, s, r, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(b, _consts[12]))
	if E != 0 {
		goto h
	}
	F = V
i:
	m.StepsLeft = a - 1
	W = Fn3473(m, l1, F)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	m.StepsLeft = a - 1
	aa = Fn646(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y+-8))) = aa
	m.StepsLeft = a
	return
f:
	e = l0 + 48
	I = 0
	c = *(*int32)(unsafe.Add(b, _consts[13]))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 8 {
		n = c
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if f == c {
		i = j
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if K&1 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if v != 0 {
		goto k
	}
	B = 0
l:
	if B == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)))
	i = O
e:
	C = i + -8
	P = *(*int32)(unsafe.Add(b, uint32(C)))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	Fn908(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	D = 1
	if n != 0 {
		goto n
	}
	o = D
	p = 9
	q = e
	r = 18
	s = I
	goto c
m:
	S = *(*int32)(unsafe.Add(b, _consts[13]))
	n = S
	goto d
b:
	B = h
	goto l
j:
	z = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto b
	}
	if g != 0 {
		z = g
		goto o
	}
	h = A
	goto b
k:
	w = v + 1
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = w + -1
	x = 0
	y = base.B2i32(l != x)
	if l == x {
		h = y
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+284))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		w = l
		k = k + 4
		goto p
	}
	h = y
	goto b
n:
	T = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = D
	p = 3
	q = e
	r = 0
	s = T + 16
	goto c
h:
	F = E
	goto i
}
func Fn909(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, G, u, H, d, e, I, c, J, j, f, K, v, w, k, l int32
	var x, y, L, N, z, g, A, h, B, O, i, C, P, Q, R, S int32
	var n, D, T, o, p, q, r, s, U, E, V, F, W, X, Y, Z int32
	var aa, ab int32
	_ = W
	t = 1
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G == t {
		goto f
	}
	u = 1
	m.StepsLeft = a - 1
	Fn3420(m, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	o = d
	p = t
	q = d
	r = d
	s = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, p, o, s, r, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(b, _consts[12]))
	if E != 0 {
		goto h
	}
	F = V
i:
	m.StepsLeft = a - 1
	W = Fn3473(m, l1, F)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	m.StepsLeft = a - 1
	aa = Fn646(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y+-8))) = aa
	m.StepsLeft = a
	return
f:
	e = l0 + 48
	I = 0
	c = *(*int32)(unsafe.Add(b, _consts[14]))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 8 {
		n = c
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if f == c {
		i = j
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if K&1 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if v != 0 {
		goto k
	}
	B = 0
l:
	if B == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)))
	i = O
e:
	C = i + -8
	P = *(*int32)(unsafe.Add(b, uint32(C)))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	Fn908(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	D = 1
	if n != 0 {
		goto n
	}
	o = D
	p = 9
	q = e
	r = 18
	s = I
	goto c
m:
	S = *(*int32)(unsafe.Add(b, _consts[14]))
	n = S
	goto d
b:
	B = h
	goto l
j:
	z = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto b
	}
	if g != 0 {
		z = g
		goto o
	}
	h = A
	goto b
k:
	w = v + 1
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = w + -1
	x = 0
	y = base.B2i32(l != x)
	if l == x {
		h = y
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+284))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		w = l
		k = k + 4
		goto p
	}
	h = y
	goto b
n:
	T = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = D
	p = 3
	q = e
	r = 0
	s = T + 16
	goto c
h:
	F = E
	goto i
}
func Fn910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, s, h, t, d, e, u, i, v, w, j, k, l, n int32
	var x, o, y, p, z, A, B, q, f, C, D, E, F, G, H, I int32
	var J float64
	_ = z
	r = m.G0
	c = r - 32
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	j = d
	k = g
	l = d
	n = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, k, l, 0, j, n)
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
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if o != 0 {
		goto f
	}
	p = y
g:
	m.StepsLeft = b - 1
	z = Fn3473(m, c+8, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = B + -8
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C != 4 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn899(m, q, D, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
d:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u&254 != 4 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	goto c
a:
	m.StepsLeft = b
	return
j:
	i = 1
	m.StepsLeft = b - 1
	v = Fn3450(m, e, c+28, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	j = 22
	k = 9
	l = i
	n = e
	goto e
f:
	p = o
	goto g
h:
	J = *(*float64)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn900(m, q, J)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn911(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, G, u, H, d, e, I, c, J, j, f, K, v, w, k, l int32
	var x, y, L, N, z, g, A, h, B, O, i, C, P, Q, R, S int32
	var n, D, T, o, p, q, r, s, U, E, V, F, W, X, Y, Z int32
	var aa, ab int32
	_ = W
	t = 1
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G == t {
		goto f
	}
	u = 1
	m.StepsLeft = a - 1
	Fn3420(m, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	o = d
	p = t
	q = d
	r = d
	s = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, p, o, s, r, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(b, _consts[13]))
	if E != 0 {
		goto h
	}
	F = V
i:
	m.StepsLeft = a - 1
	W = Fn3473(m, l1, F)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	m.StepsLeft = a - 1
	aa = Fn646(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y+-8))) = aa
	m.StepsLeft = a
	return
f:
	e = l0 + 48
	I = 0
	c = *(*int32)(unsafe.Add(b, _consts[12]))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 8 {
		n = c
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if f == c {
		i = j
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if K&1 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if v != 0 {
		goto k
	}
	B = 0
l:
	if B == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)))
	i = O
e:
	C = i + -8
	P = *(*int32)(unsafe.Add(b, uint32(C)))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	Fn908(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	D = 1
	if n != 0 {
		goto n
	}
	o = D
	p = 9
	q = e
	r = 18
	s = I
	goto c
m:
	S = *(*int32)(unsafe.Add(b, _consts[12]))
	n = S
	goto d
b:
	B = h
	goto l
j:
	z = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto b
	}
	if g != 0 {
		z = g
		goto o
	}
	h = A
	goto b
k:
	w = v + 1
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = w + -1
	x = 0
	y = base.B2i32(l != x)
	if l == x {
		h = y
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+284))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		w = l
		k = k + 4
		goto p
	}
	h = y
	goto b
n:
	T = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = D
	p = 3
	q = e
	r = 0
	s = T + 16
	goto c
h:
	F = E
	goto i
}
func Fn912(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, G, u, H, d, e, I, c, J, j, f, K, v, w, k, l int32
	var x, y, L, N, z, g, A, h, B, O, i, C, P, Q, R, S int32
	var n, D, T, o, p, q, r, s, U, E, V, F, W, X, Y, Z int32
	var aa, ab int32
	_ = W
	t = 1
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G == t {
		goto f
	}
	u = 1
	m.StepsLeft = a - 1
	Fn3420(m, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	o = d
	p = t
	q = d
	r = d
	s = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, p, o, s, r, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(b, _consts[13]))
	if E != 0 {
		goto h
	}
	F = V
i:
	m.StepsLeft = a - 1
	W = Fn3473(m, l1, F)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	m.StepsLeft = a - 1
	aa = Fn646(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y+-8))) = aa
	m.StepsLeft = a
	return
f:
	e = l0 + 48
	I = 0
	c = *(*int32)(unsafe.Add(b, _consts[14]))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 8 {
		n = c
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if f == c {
		i = j
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if K&1 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if v != 0 {
		goto k
	}
	B = 0
l:
	if B == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)))
	i = O
e:
	C = i + -8
	P = *(*int32)(unsafe.Add(b, uint32(C)))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	Fn908(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	D = 1
	if n != 0 {
		goto n
	}
	o = D
	p = 9
	q = e
	r = 18
	s = I
	goto c
m:
	S = *(*int32)(unsafe.Add(b, _consts[14]))
	n = S
	goto d
b:
	B = h
	goto l
j:
	z = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto b
	}
	if g != 0 {
		z = g
		goto o
	}
	h = A
	goto b
k:
	w = v + 1
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = w + -1
	x = 0
	y = base.B2i32(l != x)
	if l == x {
		h = y
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+284))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		w = l
		k = k + 4
		goto p
	}
	h = y
	goto b
n:
	T = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = D
	p = 3
	q = e
	r = 0
	s = T + 16
	goto c
h:
	F = E
	goto i
}
func Fn913(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, s, h, t, d, e, u, i, v, w, j, k, l, n int32
	var x, o, y, p, z, A, B, q, f, C, D, E, F, G, H, I int32
	var J float64
	_ = z
	r = m.G0
	c = r - 32
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	j = d
	k = g
	l = d
	n = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, k, l, 0, j, n)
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
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if o != 0 {
		goto f
	}
	p = y
g:
	m.StepsLeft = b - 1
	z = Fn3473(m, c+8, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = B + -8
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C != 4 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn899(m, q, D, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
d:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u&254 != 4 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	goto c
a:
	m.StepsLeft = b
	return
j:
	i = 1
	m.StepsLeft = b - 1
	v = Fn3450(m, e, c+28, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	j = 22
	k = 9
	l = i
	n = e
	goto e
f:
	p = o
	goto g
h:
	J = *(*float64)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn900(m, q, J)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn929(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, d, e, q, r, h, s, t, u, v int32
	var w, x, y, z, A, f, g, B, C, i, D, E, F, G int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8402745, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn5201(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	d = 0
	e = 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if q <= d {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = r + e
	s = *(*int32)(unsafe.Add(b, uint32(h+-8)))
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn3488(m, c, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		d = d + 1
		e = e + 16
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn3484(m, l0, 8421279, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8402733, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn5201(m, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	f = 0
	g = 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if B <= f {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = C + g
	D = *(*int32)(unsafe.Add(b, uint32(i+-8)))
	E = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn3488(m, c, D, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn3484(m, l0, 8416593, 6, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, g, v, h, w, d, e, x, i, j, y, z, k, l, n int32
	var o, A, p, q, B, C, D, E, F, G, f, H, I, r, J, K int32
	var L, s, N, O, t, P, Q, R int32
	u = m.G0
	c = u - 32
	m.G0 = c
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	k = d
	l = g
	n = d
	o = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, l, n, 0, k, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	D = Fn842(m, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	f = c + 8
	if f == F {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
f:
	*(*int32)(unsafe.Add(a, _consts[17])) = G
	*(*int32)(unsafe.Add(a, _consts[16])) = 1
	r = 16
	m.StepsLeft = b - 1
	J = Fn935(m, c+r, q+r, B)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = c + 8
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[16])) = N
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[17])) = O
	goto b
d:
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto h
	}
	p = e
	goto c
a:
	m.StepsLeft = b
	return
h:
	i = c + 16
	j = 1
	m.StepsLeft = b - 1
	y = Fn3453(m, e, i, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		p = i
		goto c
	}
	k = 4
	l = 9
	n = j
	o = e
	goto e
g:
	t = c + 8
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[16])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[17])) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
}
func Fn950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, k, l, n, f, o, p, q, g, c, r, s, t int32
	var u, v, h, w, x, y, z, A, B int32
	var C int64
	i = 0
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	if l == 8 {
		goto c
	}
	f = i
d:
	m.StepsLeft = b - 1
	o = Fn3463(m, k, f, 8526769, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	c = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	if c != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn908(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	f = l0 + e
	goto d
b:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch u + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + B*3600
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto a
i:
	C = *(*int64)(unsafe.Add(a, uint32(c)+176))
	v = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	h = Fn634(m, C, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b - 1
	Fn652(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, s, h, t, i, d, u, j, k, v, w, l, n, o int32
	var p, x, y, e, z, A, f, B, C, D, q, E, F int32
	var G int64
	r = m.G0
	c = r - 16
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	l = g
	n = i
	o = i
e:
	p = 0
	m.StepsLeft = b - 1
	Fn3421(m, l, n, p, p, o)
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
c:
	if uint32(e) < 1000000 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn3435(m, z, 1, 8459517, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = y
	goto c
d:
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 4 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = j
	goto c
a:
	m.StepsLeft = b
	return
h:
	k = 1
	m.StepsLeft = b - 1
	v = Fn3446(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	l = 9
	n = k
	o = d
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if B != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn908(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	q = Fn842(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
}
func Fn964(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, g, t, h, u, i, e, v, j, k, w, x, l, n, o int32
	var p, y, z, d, A, B, q, r, C, D, f, E int32
	s = m.G0
	c = s - 16
	m.G0 = c
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	l = g
	n = i
	o = i
e:
	p = 0
	m.StepsLeft = b - 1
	Fn3421(m, l, n, p, p, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if uint32(d) < 1000000 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn3435(m, A, 1, 8459517, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = z
	goto c
d:
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 4 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = j
	goto c
a:
	m.StepsLeft = b
	return
h:
	k = 1
	m.StepsLeft = b - 1
	w = Fn3446(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	l = 9
	n = k
	o = e
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	if r != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn908(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = base.I64_extend_i32_u(d)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
}
func Fn967(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, b, q, r, f, g, h, s, t, u, i, j, v, w, x int32
	var y, k, l, z, A, B, C, D, E, d, F, G, n, H, I, o int32
	_ = D
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 23
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(e)
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if r == 8 {
		goto c
	}
	h = e
d:
	m.StepsLeft = c - 1
	s = Fn3463(m, q, h, 8515536, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	j = i + -8
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = c - 1
	Fn908(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	h = l0 + f
	goto d
a:
	m.StepsLeft = c
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	l = k + -8
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn908(m, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	D = Fn3473(m, l1, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	n = Fn814(m, F, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if I != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 0
g:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = o
	*(*uint8)(unsafe.Add(a, uint32(d+-8))) = uint8(o)
	goto b
}
func Fn970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, c, u, K, v, L, l, h, N, w, x, O, P, Q, d, y int32
	var R, e, S, i, T, j, U, k, V, n, f, z, A, B, C, o int32
	var D, E, F, p, G, H, W, g, I, q, r, s, t, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	_ = ae
	J = m.G0
	c = J - 16
	m.G0 = c
	u = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K == u {
		goto g
	}
	v = 1
	m.StepsLeft = a - 1
	Fn3420(m, v, v)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	q = u
	r = l
	s = l
	t = l
d:
	m.StepsLeft = a - 1
	Fn3421(m, q, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Z = Fn969(m, Y+-24, d, c+8)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(b, _consts[20]))
	m.StepsLeft = a - 1
	ae = Fn3405(m, ad, ac, 8434877, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5416(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
g:
	h = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	d = w
i:
	if d == 0 {
		goto f
	}
	y = 16
	R = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = d + y
	if e&3 == 0 {
		f = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if S != 0 {
		goto j
	}
	I = e - e
k:
	if R == I {
		goto f
	}
	q = 9
	r = y
	s = h
	t = 1
	goto d
a:
	m.StepsLeft = a
	return
h:
	x = 1
	m.StepsLeft = a - 1
	O = Fn3453(m, h, c+12, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		q = 9
		r = 16
		s = h
		t = x
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = Q
	goto i
c:
	I = g - e
	goto k
b:
	z = f + -5
	A = f + -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto l
	}
	F = C
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		F = H
		p = p + G
		goto m
	}
	g = H
	goto c
j:
	i = d + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		g = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		g = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V == 0 {
		g = k
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
}
func Fn982(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, f, c, j, k, l, g, n, o, p, d, q, r, s, t int32
	var u, v, e, w, x, y, z, A, B, C, D, E int32
	var F, G float64
	h = 0
	i = m.G0
	f = 16
	c = i - f
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	g = h
d:
	m.StepsLeft = b - 1
	n = Fn3463(m, j, g, 8526769, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+-24))))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn908(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = l0 + f
	goto d
a:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d+-20)))
	if t != 3 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	e = d + -16
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8492475, 12, w+104)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*float64)(unsafe.Add(a, uint32(y)+112))
	m.StepsLeft = b - 1
	Fn3479(m, l1, 8491570, 8, F)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*float64)(unsafe.Add(a, uint32(A)+120))
	m.StepsLeft = b - 1
	Fn3479(m, l1, 8491592, 9, G)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+128))
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8413883, 8, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1015(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, d, E, F, G, e, H, I int32
	_, _, _, _, _, _, _ = j, p, u, y, B, E, H
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1016(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5232(m, l1, 8401593, 5, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1016(m, l, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn5232(m, l1, 8403488, 7, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1016(m, r, s, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn5232(m, l1, 8498334, 3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1017(m, w, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn5232(m, l1, 8465268, 8, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c))) = A
	m.StepsLeft = a - 1
	B = Fn5232(m, l1, 8424945, 11, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+25)))
	if D != 0 {
		goto b
	}
	d = 2
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	E = Fn5232(m, l1, 8481320, 18, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+26)))
	if G != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	H = Fn5232(m, l1, 8481339, 16, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	d = 3
	goto c
d:
	e = 3
	goto e
}
func Fn1066(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, h, r, i, s, f, d, t, j, u, v, k, l, n, o int32
	var w, x, e, y, g, p int32
	var z float64
	q = m.G0
	c = q - 16
	m.G0 = c
	h = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == h {
		goto d
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, i, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	k = f
	l = f
	n = h
	o = f
e:
	m.StepsLeft = b - 1
	Fn3421(m, n, k, 0, l, o)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y != 4 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != -2147483648 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = x
	goto c
d:
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t&254 != 4 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
a:
	m.StepsLeft = b
	return
i:
	j = 1
	m.StepsLeft = b - 1
	u = Fn3450(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	k = j
	l = 22
	n = 9
	o = d
	goto e
f:
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(z)
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	p = g >> 31
	*(*int32)(unsafe.Add(a, uint32(l1))) = g ^ p - p
	goto b
}
func Fn1104(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, j, x, k, y, l, g, z, n, o, A, B, p, q, r int32
	var s, C, D, f, e, c, E, t, h, i, u, F, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	j = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x == j {
		goto c
	}
	k = 1
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	p = l
	q = j
	r = l
d:
	s = 0
	m.StepsLeft = a - 1
	Fn3421(m, q, p, s, s, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto f
	}
	e = 1
g:
	m.StepsLeft = a - 1
	c = Fn5415(m, e&56+24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(t)
	h = f
	i = e + 15
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h&u)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(F)
	v = int32(uint32(h) >> (uint(u) % 32))
	if v != 0 {
		h = v
		i = i + -1
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto e
i:
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = D
	goto b
c:
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z != 4 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
	f = n
	goto b
a:
	m.StepsLeft = a
	return
j:
	o = 1
	m.StepsLeft = a - 1
	A = Fn3446(m, g, d+12, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	p = o
	q = 9
	r = g
	goto d
f:
	e = 32 - base.I32_clz(f)
	goto g
}
func Fn1106(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, j, w, k, x, l, g, y, n, o, z, A, p, q, r int32
	var s, B, C, f, e, c, D, t, h, i, E, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	j = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w == j {
		goto c
	}
	k = 1
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	p = l
	q = j
	r = l
d:
	s = 0
	m.StepsLeft = a - 1
	Fn3421(m, q, p, s, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto f
	}
	e = 1
g:
	m.StepsLeft = a - 1
	c = Fn5415(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(c+e+16))) = uint8(t)
	h = f
	i = e + 15
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(E)
	u = int32(uint32(h) >> 4)
	if u != 0 {
		h = u
		i = i + -1
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto e
i:
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = C
	goto b
c:
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 4 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
	f = n
	goto b
a:
	m.StepsLeft = a
	return
j:
	o = 1
	m.StepsLeft = a - 1
	z = Fn3446(m, g, d+12, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	p = o
	q = 9
	r = g
	goto d
f:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto g
}
func Fn1166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, c, x, n, y, z, A, B, C, o, p, f, q, g, h int32
	var i, D, E, F, r, G, s int32
	var t, j, k, d, l, H, u, v int64
	e = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn4818(m, x, n, y, c, e, e, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	if A == 0 {
		goto c
	}
	s = 8
	v = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 10 {
		o = c
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = C + 8
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if f == 0 {
		goto f
	}
	q = 8
	if uint32(f) < uint32(q) {
		goto g
	}
	g = q
h:
	t = 0
	i = p + 16
	k = t
	l = t
	h = i
	j = k
	d = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I64_extend_i32_u(g)<<3 == d {
		r = g
		u = j
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	k = H<<(uint(d)%64) + j
	l = d + 8
	h = i
	j = k
	d = l
	goto i
b:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = r
	v = u
	goto d
f:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Fn5351(m, E, 8471818, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 8
	u = 0
	goto b
g:
	g = f
	goto h
}
func Fn1226(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, s, J, i, t, K, L, c, u, e, N, O, P, Q, R int32
	var v, w, x, y, z, A, S, d, T, U, f, V, j, k, B, W int32
	var X, l, n, C, Y, Z, o, p, aa, ab, ac, ad, g, D, E, F int32
	var ae, q, G, af, h, ag, H int32
	var ah int64
	r = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == r {
		goto g
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	x = i
	y = i
	z = r
	A = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, z, y, 0, x, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn1227(m, c, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if U != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	t = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 10 {
		c = t
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	c = L + 8
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u != 7 {
		w = u
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(N) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R + -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto b
	}
	w = v
k:
	if w == 8 {
		goto b
	}
	x = 6
	y = 1
	z = 9
	A = c
	goto h
a:
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V&4 == 0 {
		goto l
	}
	j = f<<4 + -8
	k = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	B = k + -1
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+j))))
	if X == 0 {
		j = j + -16
		k = B
		goto m
	}
	o = B
d:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ab == 1 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+27)))
	if ad == 0 {
		goto n
	}
e:
	m.StepsLeft = b - 1
	g = Fn1229(m, d, 0)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto o
	}
	H = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
n:
	m.StepsLeft = b
	return
c:
	o = f
	goto d
l:
	l = f*24 + -16
	n = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	C = n + -1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+l))))
	if Z == 0 {
		l = l + -24
		n = C
		goto q
	}
	o = C
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D&65280 == 0 {
		h = g
		goto f
	}
	if D&255 != 10 {
		q = g
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = E + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ae == 0 {
		h = F
		goto f
	}
	q = F
r:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
	h = q
f:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ah
	H = ag
	goto p
}
func Fn1230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, s, L, i, t, N, O, c, u, e, P, Q, R, S, T int32
	var v, w, x, y, z, A, U, d, V, W, B, f, C, X, j, k int32
	var D, Y, Z, l, n, E, aa, ab, o, p, ac, ad, ae, af, g, F int32
	var G, H, ag, q, I, ah, h, ai, J int32
	var aj int64
	r = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == r {
		goto g
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	x = i
	y = i
	z = r
	A = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, z, y, 0, x, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn1227(m, c, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	t = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 10 {
		c = t
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	c = O + 8
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u != 7 {
		w = u
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(P) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T + -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto b
	}
	w = v
k:
	if w == 8 {
		goto b
	}
	x = 6
	y = 1
	z = 9
	A = c
	goto h
a:
	m.StepsLeft = b
	return
i:
	B = d + 32
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(C) <= uint32(f) {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X&4 == 0 {
		goto m
	}
	j = f<<4 + -8
	k = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	D = k + -1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+j))))
	if Z == 0 {
		j = j + -16
		k = D
		goto n
	}
	o = D
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = o
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == 1 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if af == 0 {
		goto o
	}
e:
	m.StepsLeft = b - 1
	g = Fn1229(m, d, 0)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto p
	}
	J = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
o:
	m.StepsLeft = b
	return
c:
	o = C
	goto d
m:
	l = f*24 + -16
	n = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	E = n + -1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+l))))
	if ab == 0 {
		l = l + -24
		n = E
		goto r
	}
	o = E
	goto d
p:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F&65280 == 0 {
		h = g
		goto f
	}
	if F&255 != 10 {
		q = g
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = G + 8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if ag == 0 {
		h = H
		goto f
	}
	q = H
s:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
	h = q
f:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aj
	J = ai
	goto q
}
func Fn1231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, z, T, n, A, U, V, d, B, h, W, X, Y, Z, aa int32
	var C, D, E, F, G, H, ab, c, ac, ad, I, e, f, o, ae, J int32
	var j, p, af, ag, k, q, ah, ai, g, r, s, K, aj, ak, t, u int32
	var L, al, am, v, w, an, ao, ap, aq, i, N, O, P, ar, x, Q int32
	var as, l, at, R int32
	var au int64
	y = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S == y {
		goto j
	}
	z = 1
	m.StepsLeft = b - 1
	Fn3420(m, z, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	E = n
	F = n
	G = y
	H = n
k:
	m.StepsLeft = b - 1
	Fn3421(m, G, F, 0, E, H)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn1227(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
j:
	A = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U != 10 {
		d = A
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	d = V + 8
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B != 7 {
		D = B
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(W) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 7 {
		goto b
	}
	D = C
n:
	if D == 8 {
		goto b
	}
	E = 6
	F = 1
	G = 9
	H = d
	goto k
a:
	m.StepsLeft = b
	return
l:
	I = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(f) < uint32(e) {
		goto o
	}
	o = f
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ae & 4
	if J == 0 {
		goto q
	}
	j = f
	p = f<<4 | 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == j {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+p))))
	if ag != 0 {
		g = j
		goto d
	}
	j = j + 1
	p = p + 16
	goto r
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ao == 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+27)))
	if aq == 0 {
		goto s
	}
f:
	m.StepsLeft = b - 1
	i = Fn1229(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto t
	}
	R = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
s:
	m.StepsLeft = b
	return
o:
	o = e
	goto p
c:
	goto e
d:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if J == 0 {
		goto v
	}
	r = g
	s = g<<4 + 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e+-1 == r {
		goto g
	}
	K = r + 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+s))))
	if ak == 0 {
		r = K
		s = s + 16
		goto w
	}
	v = K
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	goto e
q:
	k = f
	q = f*24 + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == k {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+q))))
	if ai != 0 {
		g = k
		goto d
	}
	k = k + 1
	q = q + 24
	goto x
g:
	v = e
	goto h
v:
	t = g
	u = g*24 + 32
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e+-1 == t {
		goto g
	}
	L = t + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+u))))
	if am == 0 {
		t = L
		u = u + 24
		goto y
	}
	v = L
	goto h
t:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&65280 == 0 {
		l = i
		goto i
	}
	if N&255 != 10 {
		x = i
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = O + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if ar == 0 {
		l = P
		goto i
	}
	x = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	l = x
i:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	R = at
	goto u
}
func Fn1232(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, s, H, l, t, I, J, c, u, e, K, L, N, O, P int32
	var v, w, x, y, z, A, Q, d, R, S, g, T, h, n, U, V int32
	var i, o, W, X, j, p, Y, Z, aa, ab, f, B, C, D, ac, q int32
	var E, ad, k, ae, F int32
	var af int64
	r = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == r {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	x = l
	y = l
	z = r
	A = l
g:
	m.StepsLeft = b - 1
	Fn3421(m, z, y, 0, x, A)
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
	d = Fn1227(m, c, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if S != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	t = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 10 {
		c = t
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	c = J + 8
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u != 7 {
		w = u
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(K) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto b
	}
	w = v
j:
	if w == 8 {
		goto b
	}
	x = 6
	y = 1
	z = 9
	A = c
	goto g
a:
	m.StepsLeft = b
	return
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T&4 == 0 {
		goto k
	}
	h = 0
	n = 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == h {
		j = g
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+n))))
	if V == 0 {
		goto m
	}
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = j
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == 1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+27)))
	if ab == 0 {
		goto n
	}
d:
	m.StepsLeft = b - 1
	f = Fn1229(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto o
	}
	F = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
n:
	m.StepsLeft = b
	return
k:
	i = 0
	o = 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == i {
		j = g
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+o))))
	if X == 0 {
		goto r
	}
	j = i
	goto c
m:
	h = h + 1
	n = n + 16
	goto l
r:
	i = i + 1
	o = o + 24
	goto q
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B&65280 == 0 {
		k = f
		goto e
	}
	if B&255 != 10 {
		q = f
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = C + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if ac == 0 {
		k = D
		goto e
	}
	q = D
s:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	k = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	F = ae
	goto p
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, n, o, d, p, q, e, r, s, f, t, u, v, c, g int32
	var w, i, x int32
	var y, z, A int64
	var j, k, B float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch l + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	u = Fn5157(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	if u < 0 {
		goto f
	}
	c = l2
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if i&65280 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
h:
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(j, base.F64_convert_i32_s(s)) != 0 {
		goto j
	}
	f = l2
k:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.StepsLeft = b
	return
b:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(k, B) != 0 {
		goto l
	}
	e = l2
m:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.StepsLeft = b
	return
n:
	k = base.F64_convert_i32_s(h)
	goto b
d:
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch q + -4 {
	case 0:
		goto i
	case 1:
		k = j
		goto b
	default:
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch n + -4 {
	case 0:
	case 1:
		goto n
	default:
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < o {
		goto o
	}
	d = l2
p:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.StepsLeft = b
	return
o:
	d = l1
	goto p
l:
	e = l1
	goto m
j:
	f = l1
	goto k
e:
	m.StepsLeft = b
	return
f:
	c = l1
	goto g
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, n, o, d, p, q, e, r, s, f, t, u, v, c, g int32
	var w, i, x int32
	var y, z, A int64
	var j, k, B float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch l + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	u = Fn5157(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	if u < 0 {
		goto f
	}
	c = l1
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if i&65280 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
h:
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(j, base.F64_convert_i32_s(s)) != 0 {
		goto j
	}
	f = l2
k:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.StepsLeft = b
	return
b:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(k, B) != 0 {
		goto l
	}
	e = l2
m:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.StepsLeft = b
	return
n:
	k = base.F64_convert_i32_s(h)
	goto b
d:
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch q + -4 {
	case 0:
		goto i
	case 1:
		k = j
		goto b
	default:
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch n + -4 {
	case 0:
	case 1:
		goto n
	default:
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < o {
		goto o
	}
	d = l1
p:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.StepsLeft = b
	return
o:
	d = l2
	goto p
l:
	e = l1
	goto m
j:
	f = l1
	goto k
e:
	m.StepsLeft = b
	return
f:
	c = l2
	goto g
}
func Fn1277(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, l, C, e, n, D, o, p, q, r, E, f, F, s, t int32
	var g, h, G, i, u, v, w, H, c, x, y, z, I, j, A, J int32
	var d, K int32
	var L int64
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == k {
		goto c
	}
	l = 1
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	o = e
	p = k
	q = e
	r = e
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, o, 0, r, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 1
	t = 8
	g = F<<(uint(s)%32)&t ^ 24
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = G
	u = h + s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + -1
	if v == 0 {
		goto g
	}
	w = i + (0 - g)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+(g*(h+-1)+t)))))
	if H == 0 {
		i = w
		u = v
		goto f
	}
	c = w + g*h
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x&65280 == 0 {
		d = c
		goto b
	}
	if x&255 != 10 {
		j = c
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if I == 0 {
		d = z
		goto b
	}
	j = z
h:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	d = j
b:
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l1))) = L
g:
	m.StepsLeft = b
	return
c:
	n = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 7 {
		goto e
	}
	o = 1
	p = 9
	q = n
	r = 6
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn1337(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, u, b, v, l, w, d, x, y, n, o, z, A, p, e, q int32
	var r, f, g, h, i, j, B, C, s, t, D, E int32
	_ = D
	k = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = k
	if v == 2 {
		goto c
	}
	l = 2
	m.StepsLeft = a - 1
	Fn3420(m, l, l)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	f = d
	g = d
	h = 1
	i = k
	j = d
b:
	m.StepsLeft = a - 1
	Fn3421(m, h, j, i, g, f)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn3458(m, b+60)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	D = Fn1338(m, y, s, b+60, t, l1, t)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
c:
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	f = l0 + 48
	g = 6
	h = 9
	i = 0
	j = 1
	goto b
a:
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 + 64
	o = 0
	m.StepsLeft = a - 1
	z = Fn3457(m, n, o, b+80, b+60, o, b+56)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	p = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto g
	}
	q = 9
h:
	if e != 0 {
		goto i
	}
	r = 12
j:
	f = n
	g = r
	h = q
	i = e
	j = p
	goto b
g:
	q = p
	goto h
i:
	r = 0
	goto j
}
func Fn1339(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, u, b, v, l, w, d, x, y, n, o, z, A, p, e, q int32
	var r, f, g, h, i, j, B, C, s, t, D, E int32
	_ = D
	k = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = k
	if v == 2 {
		goto c
	}
	l = 2
	m.StepsLeft = a - 1
	Fn3420(m, l, l)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	f = d
	g = d
	h = 1
	i = k
	j = d
b:
	m.StepsLeft = a - 1
	Fn3421(m, h, j, i, g, f)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn3458(m, b+60)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	D = Fn1338(m, y, s, b+60, l1, t, t)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
c:
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	f = l0 + 48
	g = 6
	h = 9
	i = 0
	j = 1
	goto b
a:
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 + 64
	o = 0
	m.StepsLeft = a - 1
	z = Fn3457(m, n, o, b+80, b+60, o, b+56)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	p = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto g
	}
	q = 9
h:
	if e != 0 {
		goto i
	}
	r = 12
j:
	f = n
	g = r
	h = q
	i = e
	j = p
	goto b
g:
	q = p
	goto h
i:
	r = 0
	goto j
}
func Fn1340(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, v, b, w, n, x, d, y, z, o, p, A, B, q, e, r int32
	var s, f, g, h, i, j, C, D, t, k, E, F, u int32
	l = 0
	v = m.G0
	b = v - 128
	m.G0 = b
	w = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = l
	if w == 2 {
		goto c
	}
	n = 2
	m.StepsLeft = a - 1
	Fn3420(m, n, n)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	f = d
	g = d
	h = 1
	i = l
	j = d
b:
	m.StepsLeft = a - 1
	Fn3421(m, h, j, i, g, f)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn3458(m, b+60)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = b + 8
	base.MemoryCopy(m, t, b+80, int32(48))
	k = 0
	m.StepsLeft = a - 1
	E = Fn1338(m, z, t, b+60, k, k, k)
	c = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		goto f
	}
	u = 2
g:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = u
	goto d
c:
	y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if y == 7 {
		goto h
	}
	f = l0 + 48
	g = 6
	h = 9
	i = 0
	j = 1
	goto b
a:
	m.StepsLeft = a
	return
h:
	z = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	o = l0 + 64
	p = 0
	m.StepsLeft = a - 1
	A = Fn3457(m, o, p, b+80, b+60, p, b+56)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	q = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto i
	}
	r = 9
j:
	if e != 0 {
		goto k
	}
	s = 12
l:
	f = o
	g = s
	h = r
	i = e
	j = q
	goto b
i:
	r = q
	goto j
k:
	s = 0
	goto l
f:
	u = 3
	goto g
}
func Fn1341(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, v, b, w, l, x, d, y, z, n, o, A, B, p, e, q int32
	var r, f, g, h, i, j, C, D, s, t, E, F, u int32
	k = 0
	v = m.G0
	b = v - 128
	m.G0 = b
	w = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = k
	if w == 2 {
		goto c
	}
	l = 2
	m.StepsLeft = a - 1
	Fn3420(m, l, l)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	f = d
	g = d
	h = 1
	i = k
	j = d
b:
	m.StepsLeft = a - 1
	Fn3421(m, h, j, i, g, f)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn3458(m, b+60)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	E = Fn1338(m, z, s, b+60, t, t, 1)
	c = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	u = 3
g:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = u
	goto d
c:
	y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if y == 7 {
		goto h
	}
	f = l0 + 48
	g = 6
	h = 9
	i = 0
	j = 1
	goto b
a:
	m.StepsLeft = a
	return
h:
	z = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 + 64
	o = 0
	m.StepsLeft = a - 1
	A = Fn3457(m, n, o, b+80, b+60, o, b+56)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	p = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto i
	}
	q = 9
j:
	if e != 0 {
		goto k
	}
	r = 12
l:
	f = n
	g = r
	h = q
	i = e
	j = p
	goto b
i:
	q = p
	goto j
k:
	r = 0
	goto l
f:
	u = 2
	goto g
}
func Fn1381(m *base.Module) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, l, u, v, w, x, d, e, n, f, g, o int32
	var h, i, j, p int32
	var y, z, k int64
	q = m.G0
	c = q - 16
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if r != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	d = s
	e = t
b:
	n = base.I32_div_s(d, int32(52774))
	f = (n*-52774+d)*40692 + n*-3791
	if f < 0 {
		goto c
	}
	g = f
d:
	*(*int32)(unsafe.Add(a, _consts[26])) = g
	o = base.I32_div_s(e, int32(53668))
	h = (o*-53668+e)*40014 + o*-12211
	if h < 0 {
		goto e
	}
	i = h
f:
	*(*int32)(unsafe.Add(a, _consts[27])) = i
	m.G0 = c + 16
	j = i - g
	if j < 1 {
		goto g
	}
	p = j
h:
	m.StepsLeft = b
	return base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(p)), float64(4.656613e-10))
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	l = 8
	m.StepsLeft = b - 1
	u = Fn1382(m, c+l, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	if u == -1 {
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = y
k:
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(x)
	d = base.I32_wrap_i64(int64(uint64(k) >> 32))
	e = base.I32_wrap_i64(k)
	goto b
j:
	m.StepsLeft = b - 1
	z = Fn1383(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		k = z
		goto k
	}
i:
	m.StepsLeft = b
	return float64(0)
c:
	g = f + 2147483399
	goto d
e:
	i = h + 2147483563
	goto f
g:
	p = j + 2147483562
	goto h
}
func Fn1394(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, g, v, h, d, w, x, i, y, z, e, A, j, k int32
	var B, C, D, f, l, E, F, G, H, n, o, p, q, r, s, I int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 2 {
		goto d
	}
	g = 2
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	p = 1
	q = h
	r = h
e:
	s = 0
	m.StepsLeft = b - 1
	Fn3421(m, p, q, s, s, r)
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
d:
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 4 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
g:
	e = l0 + 64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 4 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	f = j
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l <= f {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8558410, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	p = 9
	q = n
	r = o
	goto e
f:
	i = 1
	m.StepsLeft = b - 1
	y = Fn3446(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = i
		o = d
		goto c
	}
	goto g
h:
	k = 2
	m.StepsLeft = b - 1
	B = Fn3446(m, e, c+8, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = k
		o = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = D
	goto i
j:
	m.StepsLeft = b - 1
	F = Fn1123(m, l, f, c+4, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
}
func Fn1436(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, h, i, j, x, d, e, y, z, k, A, B, l, f, C int32
	var n, o, D, E, p, q, r, s, t, u, v, F, G, g, H, I int32
	w = m.G0
	c = w - 16
	m.G0 = c
	h = 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = -3
	if uint32(j) < uint32(i+j) {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3420(m, 1, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	s = d
	t = h
	u = d
	v = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, t, u, 0, s, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1437(m, l1, H, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = G
	goto b
d:
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 6 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = z
i:
	l = 1
	if i == l {
		g = l
		goto b
	}
	f = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C != 4 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	g = n
	goto b
a:
	m.StepsLeft = a
	return
c:
	s = p
	t = 9
	u = q
	v = r
	goto e
h:
	k = 1
	m.StepsLeft = a - 1
	A = Fn3453(m, e, c+12, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	p = 4
	q = k
	r = e
	goto c
j:
	o = 2
	m.StepsLeft = a - 1
	D = Fn3446(m, f, c+8, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	p = 0
	q = o
	r = f
	goto c
}
func Fn1450(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, H, l, I, d, e, J, K, n, L, N, f, O, o, P int32
	var Q, p, q, R, r, g, s, h, i, j, t, u, v, w, x, k int32
	var y, z, A, B, C, D, E, F, S int32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H == 2 {
		goto d
	}
	l = 2
	m.StepsLeft = a - 1
	Fn3420(m, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	C = 1
	D = d
	E = d
	F = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, C, E, 0, D, F)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	e = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 6 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
h:
	f = l0 + 64
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if O == 6 {
		p = f
		goto i
	}
	o = 2
	m.StepsLeft = a - 1
	P = Fn3453(m, f, c+8, o)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		A = o
		B = f
		goto b
	}
	p = c + 8
i:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = *(*int32)(unsafe.Add(b, uint32(q)+12))
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	g = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if uint32(R) < uint32(g) {
		z = 2
		goto j
	}
	s = 16
	h = 0
	if g == h {
		k = h
		goto c
	}
	i = q + s
	j = r + s
	t = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u != v {
		goto l
	}
	w = 1
	x = t + -1
	if x != 0 {
		i = i + w
		j = j + w
		t = x
		goto k
	}
	k = h
c:
	if k != 0 {
		goto m
	}
	y = 3
n:
	z = y
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = z
	goto f
a:
	m.StepsLeft = a
	return
b:
	C = 9
	D = 4
	E = A
	F = B
	goto e
g:
	n = 1
	m.StepsLeft = a - 1
	L = Fn3453(m, e, c+12, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		A = n
		B = e
		goto b
	}
	goto h
l:
	k = u - v
	goto c
m:
	y = 2
	goto n
}
func Fn1452(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, n, I, e, f, J, K, o, L, N, g, O, p, q int32
	var P, Q, R, h, d, r, s, t, i, j, k, u, v, w, x, y int32
	var l, z, A, B, C, D, E, F, S int32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 2 {
		goto e
	}
	n = 2
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	C = 1
	D = e
	E = e
	F = e
f:
	m.StepsLeft = b - 1
	Fn3421(m, C, E, 0, D, F)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	f = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
h:
	g = l0 + 64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 6 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	h = p
j:
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(d) <= uint32(s) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = b
	return
c:
	C = 9
	D = 4
	E = A
	F = B
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	L = Fn3453(m, f, c+12, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		A = o
		B = f
		goto c
	}
	goto h
i:
	q = 2
	m.StepsLeft = b - 1
	P = Fn3453(m, g, c+8, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		A = q
		B = g
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = R
	goto j
k:
	t = 16
	i = 0
	if d == i {
		l = i
		goto d
	}
	j = r + s - d + t
	k = h + t
	u = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v != w {
		goto m
	}
	x = 1
	y = u + -1
	if y != 0 {
		j = j + x
		k = k + x
		u = y
		goto l
	}
	l = i
d:
	if l != 0 {
		goto n
	}
	z = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
m:
	l = v - w
	goto d
n:
	z = 2
	goto o
}
func Fn1482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, v, j, w, g, h, x, k, l, y, z, n, o, p int32
	var q, A, B, r, s, d, C, t, D, e, f, E, F int32
	u = m.G0
	c = u - 16
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == i {
		goto c
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	n = g
	o = i
	p = g
	q = g
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, n, 0, q, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e = D + 15
	f = d + 16
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e+1 < 17 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	e = e + -1
	f = f + 1
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = B
	goto b
c:
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	r = k
	goto b
a:
	m.StepsLeft = b
	return
i:
	l = 1
	m.StepsLeft = b - 1
	y = Fn3453(m, h, c+12, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	n = l
	o = 9
	p = h
	q = 4
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	goto e
}
func Fn1489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, u, j, v, f, g, w, k, l, x, y, n, o, p int32
	var q, z, A, h, e, c, B, r, s, C, D int32
	t = m.G0
	d = t - 16
	m.G0 = d
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == i {
		goto c
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	n = f
	o = f
	p = i
	q = f
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, n, 0, o, q)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	c = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	s = c + 16
	if e == r {
		goto f
	}
	base.MemoryCopy(m, s, h+16, e)
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(C)
	m.StepsLeft = b - 1
	Fn1490(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = A
	goto b
c:
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	h = k
	goto b
a:
	m.StepsLeft = b
	return
h:
	l = 1
	m.StepsLeft = b - 1
	x = Fn3453(m, g, d+12, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	n = l
	o = 4
	p = 9
	q = g
	goto d
}
func Fn1491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, n, F, o, G, j, k, H, p, q, I, J, r, s, t int32
	var u, K, L, l, h, c, N, v, w, O, P, i, e, f, d, x int32
	var y, z, A, B, Q, R, C, D int32
	E = m.G0
	g = E - 16
	m.G0 = g
	n = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F == n {
		goto d
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	r = j
	s = j
	t = n
	u = j
e:
	m.StepsLeft = b - 1
	Fn3421(m, t, r, 0, s, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	c = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = c + 16
	if h == v {
		goto g
	}
	base.MemoryCopy(m, w, l+16, h)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(w+h))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = c + 16
	e = P
	f = i
	d = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x != 92 {
		goto i
	}
	y = 1
	z = f + y
	if e == y {
		e = 0
		f = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 48 {
		goto j
	}
	B = A
k:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	C = e + -2
	D = f + 2
l:
	e = C
	f = D
	d = d + 1
	goto c
m:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = L
	goto b
d:
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	l = p
	goto b
a:
	m.StepsLeft = b
	return
n:
	q = 1
	m.StepsLeft = b - 1
	I = Fn3453(m, k, g+12, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto m
	}
	r = q
	s = 4
	t = 9
	u = k
	goto e
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == i+Q {
		goto o
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - i
o:
	goto f
i:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	C = e + -1
	D = f + 1
	goto l
j:
	B = 0
	goto k
}
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, h, w, d, e, x, y, i, z, A, f, B, j, k int32
	var C, D, E, g, l, n, F, G, H, o, p, q, r, s, t, I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 2 {
		goto c
	}
	h = 2
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	q = 1
	r = d
	s = d
	t = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, q, s, 0, r, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
g:
	f = l0 + 64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B != 6 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	g = j
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 16
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	H = Fn1116(m, l+n, F, g+n, G, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto e
a:
	m.StepsLeft = b
	return
b:
	q = 9
	r = 4
	s = o
	t = p
	goto d
f:
	i = 1
	m.StepsLeft = b - 1
	z = Fn3453(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		o = i
		p = e
		goto b
	}
	goto g
h:
	k = 2
	m.StepsLeft = b - 1
	C = Fn3453(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		o = k
		p = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto i
}
func Fn1643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, o, c, S, T, p, B, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ao, f, ae, af, ap, aq, ar, as, at, au, av, aw, ax, ag int32
	var C, r, s, t, u, v, w, x, y, g, ah, z, h, D, d, E int32
	var e, F, i, G, H, I, A, J, K, L, j, N, k, O, ay, az int32
	var ai, l, P, aA, aB, aj, Q, ak, al, n, am, an int32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = R + o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(R) <= uint32(c) {
		p = S
	} else {
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
		p = T
	}
	B = l0 + 44
	U = 56
	if uint32(o) < uint32(U) {
		q = U
	} else {
		q = 120
	}
	V = q - o
	if V == 0 {
	} else {
		base.MemoryCopy(m, B+o, int32(9199632), V)
	}
	W = B + q
	X = 11
	Y = 16711680
	Z = 5
	aa = 65280
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c<<(uint(X)%32)&Y | c<<27 | int32(uint32(c)>>(uint(Z)%32))&aa | int32(uint32(c)>>21)&255
	ab = p << 3
	ac = 24
	*(*int32)(unsafe.Add(a, uint32(W))) = p<<(uint(X)%32)&Y | (ab|int32(uint32(c)>>29))<<(uint(ac)%32) | int32(uint32(p)>>(uint(Z)%32))&aa | int32(uint32(ab)>>(uint(ac)%32))
	ad = q + 8
	ao = m.G0
	f = ao - 256
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = ae + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	if uint32(ae) <= uint32(af) {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + 1
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = B
	C = int32(uint32(ad) >> 2)
	r = aq
	s = ar
	t = as
	u = at
	v = au
	w = av
	x = aw
	y = ax
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if C == 0 {
			break
		}
		g = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ah = ag + g
			if g != 64 {
				ak = *(*int32)(unsafe.Add(a, uint32(ah)))
				al = 16711935
				*(*int32)(unsafe.Add(a, uint32(f+g))) = base.I32_rotr(ak&al, int32(8)) | base.I32_rotr(ak, int32(24))&al
				g = g + 4
				continue
			}
			break
			break
		}
		z = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if z != 192 {
				l = f + z
				P = *(*int32)(unsafe.Add(a, uint32(l+56)))
				aA = *(*int32)(unsafe.Add(a, uint32(l+36)))
				aB = *(*int32)(unsafe.Add(a, uint32(l)))
				aj = 4
				Q = *(*int32)(unsafe.Add(a, uint32(l+aj)))
				*(*int32)(unsafe.Add(a, uint32(l+64))) = base.I32_rotl(P, int32(15)) ^ base.I32_rotl(P, int32(13)) ^ int32(uint32(P)>>10) + aA + aB + (base.I32_rotl(Q, int32(25)) ^ base.I32_rotl(Q, int32(14)) ^ int32(uint32(Q)>>3))
				z = z + aj
				continue
			}
			break
			break
		}
		D = 0
		E = u
		F = y
		G = s
		I = r
		J = t
		L = v
		N = w
		O = x
		h = D
		d = E
		e = F
		i = G
		H = I
		A = J
		K = L
		j = N
		k = O
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h == 256 {
				break
			}
			ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
			az = *(*int32)(unsafe.Add(a, uint32(f+h)))
			ai = (A^i)&d ^ i + H + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7))) + ay + az
			D = h + 4
			E = ai + K
			F = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (k&j ^ e&(k^j)) + ai
			G = A
			I = i
			J = d
			L = j
			N = k
			O = e
			h = D
			d = E
			e = F
			i = G
			H = I
			A = J
			K = L
			j = N
			k = O
			continue
			break
		}
		ag = ah
		C = C + -16
		r = H + r
		s = i + s
		t = A + t
		u = d + u
		v = K + v
		w = j + w
		x = k + x
		y = e + y
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = f + 256
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n == 32 {
			break
		}
		am = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		an = 16711935
		*(*int32)(unsafe.Add(a, uint32(l1+n))) = base.I32_rotr(am&an, int32(8)) | base.I32_rotr(am, int32(24))&an
		n = n + 4
		continue
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var h, A, c, e, p, i, f, j, d, k, g, l, n, q, r, B int32
	var s, t, u, v, C, w, x, o, y, D, E, z int32
	h = 0
	A = m.G0
	c = A - 16
	e = h
	p = l0
	i = h
	f = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 18 {
			break
		}
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		j = 0
		d = p
		k = i
		g = j
		l = j
		n = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if g == 4 {
				break
			}
			q = 8
			r = n << (uint(q) % 32)
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
			B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			s = r | B
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
			t = l << (uint(q) % 32)
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
			u = int32(*(*int8)(unsafe.Add(a, uint32(d))))
			v = t | u
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
			C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			if C != 0 {
				w = d + 1
			} else {
				w = l0
			}
			if g != 0 {
				x = u & 128
			} else {
				x = 0
			}
			d = w
			k = x | k
			g = g + 1
			l = v
			n = s
			continue
			break
		}
		o = e << 2
		y = *(*int32)(unsafe.Add(a, uint32(c+8+l3&1<<2)))
		*(*int32)(unsafe.Add(a, uint32(l1+o))) = y
		D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
		*(*int32)(unsafe.Add(a, uint32(l2+o))) = y ^ D
		e = e + 1
		p = d
		i = k
		f = n ^ l | f
		continue
		break
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 65536
	*(*int32)(unsafe.Add(a, uint32(l2))) = E ^ l3<<15&(i<<9)&(z-(f&65535|int32(uint32(f)>>16)))&z
	m.StepsLeft = b
	return
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, b, g, p, j, q, h, d, k, i, r, s, t, u, v, e int32
	var l, n, f int32
	o = m.G0
	b = o - 48
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = 0
	m.StepsLeft = a - 1
	g = Fn1677(m, b+12, -1, b+24, b+28)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g != 0 {
		goto g
	}
	j = 4
	q = *(*int32)(unsafe.Add(c, uint32(b)+32))
	if q != 1887007846 {
		e = j
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+44))
	if uint32(h) < 8 {
		e = j
		goto a
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d + 4
	if uint32(h) < uint32(k) {
		e = 4
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, 4)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	if d == 4 {
		goto e
	}
	s = *(*int32)(unsafe.Add(c, uint32(i)))
	if s == 1718187617 {
		goto f
	}
	t = *(*int32)(unsafe.Add(c, uint32(i)))
	if t == 1936291425 {
		goto f
	}
	if uint32(d) <= 128 {
		goto e
	}
	e = 3
a:
	l = 3
	if e == l {
		goto i
	}
	n = l
j:
	f = n
c:
	m.G0 = b + 48
	m.StepsLeft = a
	return f
d:
	f = 1
	goto c
g:
	if uint32(g) < 3 {
		f = 1
		goto c
	}
	e = g
	goto a
b:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	u = Fn1678(m, b+12, h-d+-4)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = base.B2i32(u != 0)
	goto c
f:
	goto k
e:
	d = k
	goto h
i:
	n = 2
	goto j
}
func Fn1746(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, f, q, R, r, S, k, l, T, s, t, U, V, W, c, X int32
	var u, v, d, Y, h, Z, i, aa, j, ab, n, e, w, x, y, z int32
	var o, A, B, C, p, D, E, ac, g, F, G, H, I, J, K, L int32
	var ad, N, O, ae, af, P, ag int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == q {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	k = 0
	I = k
	J = q
	K = k
	L = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, J, I, 0, K, L)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return
e:
	if N == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn1744(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	af = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if af&64 != 0 {
		goto j
	}
	P = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	goto d
g:
	l = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 6 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	c = s
m:
	if c != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, 12))
	N = X
	goto e
c:
	m.StepsLeft = b
	return
f:
	I = G
	J = 9
	K = H
	L = l
	goto h
l:
	t = 1
	m.StepsLeft = b - 1
	U = Fn3453(m, l, f+12, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		G = t
		H = 16
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = W
	goto m
n:
	u = 16
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c + u
	if d&3 == 0 {
		e = d
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 0 {
		goto o
	}
	F = d - d
p:
	if v == F {
		N = v
		goto e
	}
	G = 1
	H = u
	goto f
b:
	F = g - d
	goto p
a:
	w = e + -5
	x = e + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto q
	}
	C = z
	p = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac != 0 {
		C = E
		p = p + D
		goto r
	}
	g = E
	goto b
o:
	h = c + 17
	if h&3 == 0 {
		e = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z == 0 {
		g = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		g = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab == 0 {
		g = j
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto d
j:
	P = 6
	goto k
}
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, c, n, f, o, p, q, r, s, t, i, u, e, v int32
	var w, x, y, j, z, A, k, B, g int32
	var C int64
	l = m.G0
	d = l - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	q = Fn4820(m, p, c, d+16, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = -1
	if q != e {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568319, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if j == 7 {
		goto f
	}
	if j != 0 {
		k = e
		goto d
	}
	g = e
	goto c
d:
	m.StepsLeft = b - 1
	Fn5095(m, d+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = k
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1761(m, z, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	goto d
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, d, r, O, s, P, k, l, t, u, Q, R, S, T, n, c int32
	var U, e, V, h, W, i, X, j, Y, o, f, v, w, x, y, p int32
	var z, A, B, q, C, D, Z, g, E, F, G, H, I, J, aa, ab int32
	var K, L, ac int32
	N = m.G0
	d = N - 32
	m.G0 = d
	r = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O == r {
		goto f
	}
	s = 1
	m.StepsLeft = a - 1
	Fn3420(m, s, s)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	k = 0
	G = k
	H = r
	I = k
	J = k
g:
	m.StepsLeft = a - 1
	Fn3421(m, H, J, 0, G, I)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
h:
	m.G0 = d + 32
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = L
	m.StepsLeft = a - 1
	Fn1828(m, l0, l1, l2, d+8)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ab&64 != 0 {
		goto j
	}
	K = 262
k:
	L = K
	goto d
l:
	L = 1
	goto d
f:
	l = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto m
	}
	u = 1
	if t == u {
		n = 0
		goto e
	}
	m.StepsLeft = a - 1
	Q = Fn3453(m, l, d+28, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		F = u
		goto n
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+28))
	c = S
o:
	if c == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = c + 16
	if e&3 == 0 {
		f = e
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V != 0 {
		goto p
	}
	E = e - e
q:
	if U == E {
		goto i
	}
	F = 1
n:
	G = 17
	H = 9
	I = l
	J = F
	goto g
c:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = n
	c = n
	goto o
m:
	T = *(*int32)(unsafe.Add(b, uint32(l)))
	n = T
	goto e
b:
	E = g - e
	goto q
a:
	v = f + -5
	w = f + -4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	p = w + x
	z = *(*int32)(unsafe.Add(b, uint32(p)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = p
		goto r
	}
	B = y
	q = p
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Z != 0 {
		B = D
		q = q + C
		goto s
	}
	g = D
	goto b
p:
	h = c + 17
	if h&3 == 0 {
		f = h
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if W == 0 {
		g = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		f = i
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		g = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		f = j
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		g = j
		goto b
	}
	o = c + 20
	if o&3 != 0 {
		g = o
		goto b
	}
	f = o
	goto a
j:
	K = 6
	goto k
}
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, k, v, y, g, as, U, V, z, at, W, au, A, av, B, aw int32
	var C, ax, X, ay, q, c, az, l, aA, aB, aC, aD, aE, aF, aG, D int32
	var aH, w, h, Y, Z, aI, aa, E, aJ, ab, aK, ac, F, aL, G, aM int32
	var H, aN, ad, aO, r, d, aP, x, n, aQ, aR, aS, aT, aU, aV, aW int32
	var I, aX, i, ae, af, aY, ag, J, aZ, ah, a0, ai, K, a1, L, a2 int32
	var N, a3, aj, a4, s, e, a5, o, a6, a7, a8, a9, ba, bb, bc, O int32
	var bd, ak, j, al, am, be, an, P, bf, ao, bg, ap, Q, bh, R, bi int32
	var S, bj, aq, bk, t, u, p, bl, bm, bn, bo, bp, bq, br, T, bs int32
	var f int32
	ar = m.G0
	k = ar - 16
	m.G0 = k
	v = 1
	if l0 == 0 {
		f = v
		goto a
	}
	if l1 == 0 {
		f = v
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		f = v
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(y)
	g = k + 12
	if uint32(l2) <= uint32(l1) {
		q = y
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	U = as + -48
	switch U {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3, 4, 5, 6, 7, 8, 9:
		goto u
	default:
		q = y
	}
b:
	c = q
c:
	if c == 0 {
		f = v
		goto a
	}
	if uint32(l2) <= uint32(c) {
		f = v
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az != 46 {
		f = v
		goto a
	}
	l = k + 12
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch aA + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aH)
	w = 1
	h = k + 12
	Y = c + w
	Z = 0
	if uint32(l2) <= uint32(Y) {
		r = Z
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aa = aI + -48
	switch aa {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3, 4, 5, 6, 7, 8, 9:
		goto C
	default:
		r = Z
	}
d:
	d = r
e:
	if d == 0 {
		f = w
		goto a
	}
	if uint32(l2) <= uint32(d) {
		f = w
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aP != 46 {
		f = w
		goto a
	}
	x = 1
	n = k + 12
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aQ + -1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
G:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aX)
	i = k + 12
	ae = d + 1
	af = 0
	if uint32(l2) <= uint32(ae) {
		s = af
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ag = aY + -48
	switch ag {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3, 4, 5, 6, 7, 8, 9:
		goto K
	default:
		s = af
	}
f:
	e = s
g:
	if e == 0 {
		f = x
		goto a
	}
	if uint32(l2) <= uint32(e) {
		f = x
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a5 != 46 {
		f = x
		goto a
	}
	o = k + 12
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch a6 + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
O:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bd)
	ak = 1
	j = k + 12
	al = e + ak
	am = 0
	if uint32(l2) <= uint32(al) {
		t = am
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	an = be + -48
	switch an {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3, 4, 5, 6, 7, 8, 9:
		goto S
	default:
		t = am
	}
h:
	u = t
i:
	if u != l2 {
		f = ak
		goto a
	}
	p = k + 12
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch bl + -1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
W:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bs)
	f = 0
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return f
u:
	m.StepsLeft = b - 1
	Fn1874(m, g, U&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn1877(m, g, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	q = ay
	goto b
X:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = av + -48
	switch B {
	case 0, 1, 2, 3, 4:
		goto Y
	case 5:
		goto Z
	case 6, 7, 8, 9:
		goto aa
	default:
		q = A
		goto b
	}
n:
	c = l2
	goto c
t:
	m.StepsLeft = b - 1
	Fn1874(m, g, 2)
	a = m.M
	b = m.StepsLeft
	A = l1 + 1
	if uint32(A) < uint32(l2) {
		goto X
	}
	goto n
s:
	V = 1
	m.StepsLeft = b - 1
	Fn1874(m, g, V)
	a = m.M
	b = m.StepsLeft
	z = l1 + V
	if uint32(l2) <= uint32(z) {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	W = (at + -48) & 255
	if 9 < uint32(W) {
		q = z
		goto b
	}
	m.StepsLeft = b - 1
	Fn1874(m, g, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn1877(m, g, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	c = au
	goto c
r:
	m.StepsLeft = b - 1
	Fn1874(m, g, 0)
	a = m.M
	b = m.StepsLeft
	c = l1 + 1
	goto c
aa:
	m.StepsLeft = b - 1
	Fn1874(m, g, B&255)
	a = m.M
	b = m.StepsLeft
	c = l1 + 2
	goto c
Z:
	m.StepsLeft = b - 1
	Fn1874(m, g, 5)
	a = m.M
	b = m.StepsLeft
	C = l1 + 2
	if uint32(l2) <= uint32(C) {
		q = l2
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	X = (ax + -48) & 255
	if 5 < uint32(X) {
		q = C
		goto b
	}
	m.StepsLeft = b - 1
	Fn1874(m, g, X)
	a = m.M
	b = m.StepsLeft
	c = l1 + 3
	goto c
Y:
	m.StepsLeft = b - 1
	Fn1874(m, g, B&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aw = Fn1877(m, g, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	c = aw
	goto c
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	goto y
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	D = aE*10 + aF*100 + aG
	goto j
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	D = aC*10 + aD
	goto j
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	D = aB
	goto j
C:
	m.StepsLeft = b - 1
	Fn1874(m, h, aa&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aO = Fn1877(m, h, c+2, l2)
	a = m.M
	b = m.StepsLeft
	r = aO
	goto d
ab:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = aL + -48
	switch G {
	case 0, 1, 2, 3, 4:
		goto ac
	case 5:
		goto ad
	case 6, 7, 8, 9:
		goto ae
	default:
		r = F
		goto d
	}
o:
	d = l2
	goto e
B:
	ac = 2
	m.StepsLeft = b - 1
	Fn1874(m, h, ac)
	a = m.M
	b = m.StepsLeft
	F = c + ac
	if uint32(F) < uint32(l2) {
		goto ab
	}
	goto o
A:
	m.StepsLeft = b - 1
	Fn1874(m, h, 1)
	a = m.M
	b = m.StepsLeft
	E = c + 2
	if uint32(l2) <= uint32(E) {
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ab = (aJ + -48) & 255
	if 9 < uint32(ab) {
		r = E
		goto d
	}
	m.StepsLeft = b - 1
	Fn1874(m, h, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aK = Fn1877(m, h, c+3, l2)
	a = m.M
	b = m.StepsLeft
	d = aK
	goto e
z:
	m.StepsLeft = b - 1
	Fn1874(m, h, 0)
	a = m.M
	b = m.StepsLeft
	d = c + 2
	goto e
ae:
	m.StepsLeft = b - 1
	Fn1874(m, h, G&255)
	a = m.M
	b = m.StepsLeft
	d = c + 3
	goto e
ad:
	m.StepsLeft = b - 1
	Fn1874(m, h, 5)
	a = m.M
	b = m.StepsLeft
	H = c + 3
	if uint32(l2) <= uint32(H) {
		r = l2
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ad = (aN + -48) & 255
	if 5 < uint32(ad) {
		r = H
		goto d
	}
	m.StepsLeft = b - 1
	Fn1874(m, h, ad)
	a = m.M
	b = m.StepsLeft
	d = c + 4
	goto e
ac:
	m.StepsLeft = b - 1
	Fn1874(m, h, G&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aM = Fn1877(m, h, c+3, l2)
	a = m.M
	b = m.StepsLeft
	d = aM
	goto e
k:
	*(*uint8)(unsafe.Add(a, uint32(l0+x))) = uint8(I)
	goto G
F:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	I = aU*10 + aV*100 + aW
	goto k
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	I = aS*10 + aT
	goto k
D:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	I = aR
	goto k
K:
	m.StepsLeft = b - 1
	Fn1874(m, i, ag&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a4 = Fn1877(m, i, d+2, l2)
	a = m.M
	b = m.StepsLeft
	s = a4
	goto f
af:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = a1 + -48
	switch L {
	case 0, 1, 2, 3, 4:
		goto ag
	case 5:
		goto ah
	case 6, 7, 8, 9:
		goto ai
	default:
		s = K
		goto f
	}
p:
	e = l2
	goto g
J:
	ai = 2
	m.StepsLeft = b - 1
	Fn1874(m, i, ai)
	a = m.M
	b = m.StepsLeft
	K = d + ai
	if uint32(K) < uint32(l2) {
		goto af
	}
	goto p
I:
	m.StepsLeft = b - 1
	Fn1874(m, i, 1)
	a = m.M
	b = m.StepsLeft
	J = d + 2
	if uint32(l2) <= uint32(J) {
		goto p
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ah = (aZ + -48) & 255
	if 9 < uint32(ah) {
		s = J
		goto f
	}
	m.StepsLeft = b - 1
	Fn1874(m, i, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn1877(m, i, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = a0
	goto g
H:
	m.StepsLeft = b - 1
	Fn1874(m, i, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn1874(m, i, L&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn1874(m, i, 5)
	a = m.M
	b = m.StepsLeft
	N = d + 3
	if uint32(l2) <= uint32(N) {
		s = l2
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aj = (a3 + -48) & 255
	if 5 < uint32(aj) {
		s = N
		goto f
	}
	m.StepsLeft = b - 1
	Fn1874(m, i, aj)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn1874(m, i, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a2 = Fn1877(m, i, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = a2
	goto g
l:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(O)
	goto O
N:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	O = ba*10 + bb*100 + bc
	goto l
M:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	O = a8*10 + a9
	goto l
L:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	O = a7
	goto l
S:
	m.StepsLeft = b - 1
	Fn1874(m, j, an&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bk = Fn1877(m, j, e+2, l2)
	a = m.M
	b = m.StepsLeft
	t = bk
	goto h
aj:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = bh + -48
	switch R {
	case 0, 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	case 6, 7, 8, 9:
		goto am
	default:
		t = Q
		goto h
	}
q:
	u = l2
	goto i
R:
	ap = 2
	m.StepsLeft = b - 1
	Fn1874(m, j, ap)
	a = m.M
	b = m.StepsLeft
	Q = e + ap
	if uint32(Q) < uint32(l2) {
		goto aj
	}
	goto q
Q:
	m.StepsLeft = b - 1
	Fn1874(m, j, 1)
	a = m.M
	b = m.StepsLeft
	P = e + 2
	if uint32(l2) <= uint32(P) {
		goto q
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ao = (bf + -48) & 255
	if 9 < uint32(ao) {
		t = P
		goto h
	}
	m.StepsLeft = b - 1
	Fn1874(m, j, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn1877(m, j, e+3, l2)
	a = m.M
	b = m.StepsLeft
	u = bg
	goto i
P:
	m.StepsLeft = b - 1
	Fn1874(m, j, 0)
	a = m.M
	b = m.StepsLeft
	u = e + 2
	goto i
am:
	m.StepsLeft = b - 1
	Fn1874(m, j, R&255)
	a = m.M
	b = m.StepsLeft
	u = e + 3
	goto i
al:
	m.StepsLeft = b - 1
	Fn1874(m, j, 5)
	a = m.M
	b = m.StepsLeft
	S = e + 3
	if uint32(l2) <= uint32(S) {
		t = l2
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aq = (bj + -48) & 255
	if 5 < uint32(aq) {
		t = S
		goto h
	}
	m.StepsLeft = b - 1
	Fn1874(m, j, aq)
	a = m.M
	b = m.StepsLeft
	u = e + 4
	goto i
ak:
	m.StepsLeft = b - 1
	Fn1874(m, j, R&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bi = Fn1877(m, j, e+3, l2)
	a = m.M
	b = m.StepsLeft
	u = bi
	goto i
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(T)
	goto W
V:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	T = bp*10 + bq*100 + br
	goto m
U:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	T = bn*10 + bo
	goto m
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	T = bm
	goto m
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, c, u, v, w, i, x, y, z, A, j, d, B, g, C int32
	var D, k, l, n, o, e, E, F, G, p, f, H, h, I, J, q int32
	var r, K int32
	if !(uint32(l1) < uint32(l2)) {
		s = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(s)+20)) = l2
		m.StepsLeft = a
		return l2
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t == 91 {
		goto f
	}
	c = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l2) {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn1902(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		n = l2
		goto b
	}
i:
	m.StepsLeft = a - 1
	Fn1887(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
f:
	o = l1 + 1
	m.StepsLeft = a - 1
	e = Fn1893(m, l0, o, l2, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(F)+16)) = o
	if uint32(l2) <= uint32(e) {
		q = l2
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G == 58 {
		goto j
	}
	r = e
k:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a
	return n
l:
	m.StepsLeft = a - 1
	y = Fn1902(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	if uint32(l2) <= uint32(c) {
		k = l2
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if A == 58 {
		goto m
	}
	l = c
n:
	n = l
	goto b
h:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto o
	default:
	}
	goto l
a:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	i = Fn1894(m, l0, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto g
	}
	goto c
e:
	l = k
	goto n
m:
	j = c + 1
	d = j
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(d) {
		g = l2
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((B+-48)&255) <= 9 {
		goto r
	}
	g = d
q:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(C)+40)) = j
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(D)+44)) = g
	k = g
	goto e
r:
	d = d + 1
	goto p
d:
	r = q
	goto k
j:
	p = e + 1
	f = p
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(f) {
		h = l2
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32((H+-48)&255) <= 9 {
		goto u
	}
	h = f
t:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(I)+40)) = p
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(J)+44)) = h
	q = h
	goto d
u:
	f = f + 1
	goto s
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, j, f, p, q, r, s, t, g, c, u, k, h, v, d int32
	var w, x, y, z, l, A, n, B, C, D, E, F, e int32
	_ = C
	o = m.G0
	i = o - 96
	m.G0 = i
	j = 2
	if l0 == 0 {
		e = j
		goto a
	}
	if l1 == 0 {
		e = j
		goto a
	}
	if l2 != 0 {
		goto e
	}
	c = 10433448
f:
	if uint32(l1) <= uint32(l0) {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u|32 == 118 {
		goto d
	}
	e = 1
a:
	m.G0 = i + 96
	m.StepsLeft = b
	return e
e:
	f = 0
	if l2 == f {
		g = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p == 0 {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q == 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if s == 0 {
		g = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = base.B2i32(t != 0)
b:
	if g == 1 {
		c = l2
		goto f
	}
	e = 10
	goto a
d:
	k = 3
	h = l1 - l0
	if 4294967290 < uint32(h) {
		e = k
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	d = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, h+5)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if d == 0 {
		e = k
		goto a
	}
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(y)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	l = d + 3
	if h == x {
		goto g
	}
	base.MemoryCopy(m, l, l0, h)
g:
	A = 93
	*(*uint16)(unsafe.Add(a, uint32(l+h))) = uint16(A)
	m.StepsLeft = b - 1
	n = Fn1890(m, i+12, d, d+h+4, 0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if n != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn1891(m, i+12, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		e = n
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, j, e, p, q, r, s, t, f, h, u, v, w, g, k int32
	var x, l, i, y, n, z, A, d int32
	var B, C int64
	_ = z
	o = m.G0
	b = o - 144
	m.G0 = b
	j = 2
	if l1 == 0 {
		d = j
		goto a
	}
	if l2 == 0 {
		d = j
		goto a
	}
	if l3 != 0 {
		goto d
	}
	h = 10433448
e:
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u|32 != 118 {
		goto c
	}
	d = 1
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
d:
	e = 0
	if l3 == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if s == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = base.B2i32(t != 0)
b:
	if f == 1 {
		h = l3
		goto e
	}
	d = 10
	goto a
c:
	base.MemoryFill(m, b+96, int32(0), int32(44))
	v = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(v)
	w = 12079
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(w)
	g = l2 - l1
	if 39 < uint32(g) {
		d = 1
		goto a
	}
	k = b + 96 | 3
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, k, l1, g)
f:
	x = 93
	*(*uint16)(unsafe.Add(a, uint32(k+g))) = uint16(x)
	l = b + 96
	m.StepsLeft = c - 1
	i = Fn1890(m, b+12, l, l+g+4, 0, h)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if i != 0 {
		d = i
		goto a
	}
	if l0 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
h:
	m.StepsLeft = c - 1
	z = Fn1891(m, b+12, h)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		d = i
		goto a
	}
g:
	m.StepsLeft = c
	return 0
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, Z, c, x, d, G, aa, k, H, I, l, ab, n, J, K int32
	var o, ac, p, L, N, O, q, ad, P, g, e, f, ae, t, y, af int32
	var Q, R, S, z, A, u, h, i, v, T, ag, U, w, r, ah, V int32
	var W, ai, j, s, aj, X, Y, ak, al, B, C, D int32
	E = 1
	m.StepsLeft = b - 1
	F = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if c == 0 {
		D = E
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if x == 0 {
		D = E
		goto e
	}
	d = x - c
	G = 0
	if c&3 == G {
		goto f
	}
	if d == 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa != 58 {
		goto k
	}
	h = c
	i = d
b:
	v = h
	T = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag != 58 {
		goto m
	}
	w = v
n:
	if x == c {
		goto g
	}
	if w != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	V = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	W = r + 16
	if d == V {
		goto o
	}
	base.MemoryCopy(m, W, c, d)
o:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(W+d))) = uint8(ai)
	B = r
	C = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	D = C
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	w = 0
	goto n
a:
	if g == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae == 58 {
		A = e
		u = f
		goto i
	}
	if uint32(f) < 4 {
		A = e
		u = f
		goto i
	}
	t = e
	y = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = af ^ 976894522
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		h = t
		i = y
		goto b
	}
	S = t + 4
	z = y + -4
	if 3 < uint32(z) {
		t = S
		y = z
		goto p
	}
	A = S
	u = z
i:
	if u == 0 {
		goto d
	}
	h = A
	i = u
	goto b
f:
	g = base.B2i32(d != G)
	e = c
	f = d
	goto a
k:
	k = d + -1
	H = 0
	I = base.B2i32(k != H)
	l = c + 1
	if l&3 == H {
		g = I
		e = l
		f = k
		goto a
	}
	if k == 0 {
		g = I
		e = l
		f = k
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 58 {
		h = l
		i = k
		goto b
	}
	n = d + -2
	J = 0
	K = base.B2i32(n != J)
	o = c + 2
	if o&3 == J {
		g = K
		e = o
		f = n
		goto a
	}
	if n == 0 {
		g = K
		e = o
		f = n
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ac == 58 {
		h = o
		i = n
		goto b
	}
	p = d + -3
	L = 0
	N = base.B2i32(p != L)
	O = 3
	q = c + O
	if q&O == L {
		g = N
		e = q
		f = p
		goto a
	}
	if p == 0 {
		g = N
		e = q
		f = p
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad == 58 {
		h = q
		i = p
		goto b
	}
	P = d + -4
	g = base.B2i32(P != 0)
	e = c + 4
	f = P
	goto a
m:
	U = T + -1
	if U != 0 {
		v = v + 1
		T = U
		goto l
	}
	goto d
g:
	if w == 0 {
		goto j
	}
	j = w - c
	if j < 1 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn5415(m, j&2147483640+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	X = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	Y = s + 16
	if j == X {
		goto q
	}
	base.MemoryCopy(m, Y, c, j)
q:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+j))) = uint8(ak)
	B = s
	C = 262
	goto h
j:
	al = *(*int32)(unsafe.Add(a, _consts[30]))
	B = al
	C = 6
	goto h
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, g, b, h, u, v, e, f, w, d, i, l, j, n, x, y int32
	var z, A, k, B, o, C, p, q, D, r, E, F, G, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = t
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(g) < uint32(l2) {
		goto f
	}
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return 15
f:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if 127 < uint32(b) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(v+h))) = uint8(b)
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = G + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	g = s
	goto e
b:
	goto g
h:
	if 65511 < uint32(b) {
		d = 65535
		goto a
	}
	if 13277 < uint32(b) {
		goto i
	}
	if 945 <= uint32(b+-161) {
		goto j
	}
	e = -322
	f = 10929536
c:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1+e))))
	d = w
a:
	i = d & 65535
	if i != 65535 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto l
	}
	m.StepsLeft = c
	return 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) < uint32(k+2) {
		goto b
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 190
	q = base.I32_div_u_s(i&65535, p)
	D = q + -127
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = i - q*p + 65
	*(*uint8)(unsafe.Add(a, uint32(r+E))) = uint8(F)
	goto d
i:
	if uint32(b) < 19968 {
		d = 65535
		goto a
	}
	if 55204 <= uint32(b) {
		goto m
	}
	e = -39936
	f = 10941584
	goto c
j:
	if uint32(b) <= 8212 {
		d = 65535
		goto a
	}
	e = -16426
	f = 10931440
	goto c
m:
	if uint32(b) < 63744 {
		d = 65535
		goto a
	}
	if b == 65511 {
		d = 65535
		goto a
	}
	e = -127488
	f = 11012064
	goto c
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(x) < uint32(j+n) {
		goto b
	}
	if j == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, y+n, l, j)
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + A
	goto d
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, n, o, v, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if i < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(j*12)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d != 2097151 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto h
	}
	m.StepsLeft = c
	return 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
}
func Fn2179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, i, c, f, n, j, k, o, p, l, q, r, h, s, t, g int32
	var d, e int32
	_ = n
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	c = i & 255
	if i < 0 {
		goto c
	}
	f = 1
	n = base.B2i32(l1-a < f)
	if l1-a < f {
		goto d
	}
	j = a + f
e:
	if l1-a < f {
		goto f
	}
	k = c
g:
	d = j
	e = k
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	return e
c:
	if c&224 != 192 {
		goto h
	}
	if l1-a < 2 {
		g = l1
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + 2
	e = c<<6&1984 | o&127
	goto a
d:
	j = l1
	goto e
f:
	k = 2097151
	goto g
b:
	d = g
	e = 2097151
	goto a
h:
	if c&240 != 224 {
		goto i
	}
	if l1-a < 3 {
		g = l1
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	l = 127
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	d = a + 3
	e = p&l<<6 | c<<12&61440 | q&l
	goto a
i:
	if c&248 != 240 {
		goto j
	}
	if l1-a < 4 {
		g = l1
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	h = 127
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	d = a + 4
	e = r&h<<12 | c<<18&1835008 | s&h<<6 | t&h
	goto a
j:
	g = a + 1
	goto b
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, w, x, k, d, e, l, y, f, n, z, A, o, B, i int32
	var j, C, p, D, q, E, r, g, F, s, G, H, I, t, J, u int32
	var v, K int32
	var L, N int64
	c = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(l0) {
		goto e
	}
	h = c + -8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(w) <= uint32(x) {
		c = h
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	*(*int64)(unsafe.Add(a, uint32(h))) = L
	if uint32(c) < uint32(l1) {
		goto f
	}
	k = h
g:
	c = k
	goto b
e:
	d = l0 + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 2097151 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if l == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if uint32(y) <= uint32(l) {
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	m.StepsLeft = b - 1
	z = Fn2213(m, f)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	o = 3
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(o)%32))+uint32(_consts[62]))))
	i = B << (uint(o) % 32)
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	if uint32(e) < uint32(j) {
		g = n
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))))
	if uint32(j+C) <= uint32(e) {
		g = n
		goto c
	}
	p = 3
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))))
	q = (e-j)<<(uint(p)%32) + D<<(uint(p)%32)
	E = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	if E != 0 {
		goto k
	}
	r = 0
l:
	g = r
c:
	if g == 0 {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if F != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	G = Fn2213(m, s)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[67]))))
	v = I
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(v)
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d))) = 2097151
a:
	d = d + 8
	goto h
f:
	k = c + 8
	goto g
i:
	m.StepsLeft = b
	return
m:
	if 20 < uint32(e+-4449) {
		goto d
	}
	if 18 < uint32(f+-4352) {
		goto d
	}
	u = (e+f*21)*28 + -2639516
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = 0
	goto n
k:
	r = q + 10063440
	goto l
d:
	t = f + -44032
	if 11171 < uint32(t) {
		goto a
	}
	J = base.I32_rem_u_s(t&65535, int32(28))
	if 26 < uint32(e+-4520) {
		goto a
	}
	if J != 0 {
		goto a
	}
	u = e + f + -4519
	goto o
}
func Fn2265(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 2096991 < uint32(l0+-160) {
		goto b
	}
	b = 0
	if 1114111 < uint32(l0) {
		a = b
		goto a
	}
	if l0&2095104 == 55296 {
		a = b
		goto a
	}
	if uint32(l0+-64976) < 32 {
		a = b
		goto a
	}
	if uint32(l0+-65534) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-131070) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-196606) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-262142) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-327678) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-393214) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-458750) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-524286) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-589822) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-655358) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-720894) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-786430) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-851966) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-917502) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-983038) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-1048574) < 2 {
		a = b
		goto a
	}
	if uint32(l0+-1114110) < 2 {
		a = b
		goto a
	}
	return 1
a:
	return a
b:
	c = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&c)+uint32(_consts[68]))))
	a = base.B2i32(d != c)
	goto a
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, i, s, t, u, v, w, j, d, x, y, k, l, f int32
	var z, A, B, n, C, D, E, g, h, o, F, p, G, e int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l2 != 4097 {
		e = -1
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	s = Fn2932(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		e = 0
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2939(m, i, l1, 4096, c+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		e = -1
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = 0
	m.StepsLeft = a - 1
	d = Fn1434(m, l1, w, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = y + -1
	l = 4096
	if uint32(k) < uint32(l) {
		goto d
	}
	f = l
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, d+16, f)
f:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+f+-1))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	n = B + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[69]))) = uint8(D)
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = E
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 4097
	if g == 0 {
		e = h
		goto a
	}
	o = l1 + -1 + g
	F = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	p = F + -9
	if 23 < uint32(p) {
		e = h
		goto a
	}
	if int32(1)<<(uint(p)%32)&8388627 == 0 {
		e = h
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(G)
	g = g + -1
	goto g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
d:
	f = k
	goto e
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, r, s, f, t, u, e, v, l, w, n int32
	var o, x, y, g, z, p, q, A int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + l3
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= uint32(i) {
		goto d
	}
	p = h
	q = c
e:
	if l3 == 0 {
		goto f
	}
	base.MemoryCopy(m, q+p+16, l2, l3)
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + l3
	m.StepsLeft = b
	return
d:
	k = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k << 1
	if uint32(d) <= uint32(i) {
		k = d
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 1 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5417(m, c, d&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u & -513
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = z
	q = g
	goto e
a:
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = w + 1
	if n == l {
		goto h
	}
	o = 16
	base.MemoryCopy(m, e+o, c+o, n)
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		g = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + -1
	g = e
	goto c
b:
	m.StepsLeft = b
	return
}
func Fn2541(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, k, w, d, e, l, x, n, o, y, z, p, q, A int32
	var f, g, h, i, B, r, C, D, s, E, F, j, G, H, I, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == 2 {
		goto d
	}
	k = 2
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	f = 1
	g = d
	h = d
	i = d
b:
	m.StepsLeft = a - 1
	Fn3421(m, f, g, 0, i, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	C = *(*int32)(unsafe.Add(b, uint32(r)+12))
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	s = Fn2542(m, D, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn2536(m, r+16, C, s, F, -1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	I = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if I&64 != 0 {
		goto f
	}
	t = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	goto c
d:
	e = l0 + 48
	l = 6
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != l {
		goto h
	}
	p = e
i:
	q = l0 + 64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 7 {
		goto e
	}
	f = 9
	g = 2
	h = q
	i = l
	goto b
a:
	m.StepsLeft = a
	return
h:
	n = c + 12
	o = 1
	m.StepsLeft = a - 1
	y = Fn3453(m, e, n, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		p = n
		goto i
	}
	f = 9
	g = o
	h = e
	i = 4
	goto b
f:
	t = 6
	goto g
}
func Fn2544(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, k, v, e, f, l, w, n, o, x, y, p, q, z int32
	var g, h, i, j, A, r, B, C, s, D, E, d, F, G, H, I int32
	var J, K int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u == 2 {
		goto d
	}
	k = 2
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	g = 1
	h = e
	i = e
	j = e
b:
	m.StepsLeft = a - 1
	Fn3421(m, g, h, 0, j, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	B = *(*int32)(unsafe.Add(b, uint32(r)+12))
	C = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	s = Fn2542(m, C, c+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	d = Fn2536(m, r+16, B, s, E, -1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, s)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	I = Fn2725(m, d+16, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = I
	goto c
d:
	f = l0 + 48
	l = 6
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != l {
		goto f
	}
	p = f
g:
	q = l0 + 64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 7 {
		goto e
	}
	g = 9
	h = 2
	i = q
	j = l
	goto b
a:
	m.StepsLeft = a
	return
f:
	n = c + 12
	o = 1
	m.StepsLeft = a - 1
	x = Fn3453(m, f, n, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		p = n
		goto g
	}
	g = 9
	h = o
	i = f
	j = 4
	goto b
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, g, s, h, t, e, i, j, u, k, l, n, o, v, d int32
	var w, x, y, z, f, A, B, C, D, p, E, q, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == g {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	k = e
	l = e
	n = g
	o = e
e:
	m.StepsLeft = a - 1
	Fn3421(m, n, l, 0, k, o)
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
f:
	m.StepsLeft = a - 1
	d = Fn2594(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8397493, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	i = l0 + 48
	j = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == j {
		goto f
	}
	k = 14
	l = 1
	n = j
	o = i
	goto e
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	y = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A != 845 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn3539(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3484(m, l1, 8454426, 12, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	p = d + 8
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if E == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = F + 1
h:
	m.StepsLeft = a - 1
	Fn3484(m, l1, 8418981, 7, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2605(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, y, n, o, p, q, r, s, z, e, t, u, v, w, x int32
	var g, h, i, j, A, B, c, d, k, C, D, E, F, G, H int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) < 3 {
		goto f
	}
	l = 0
	m.StepsLeft = a - 1
	Fn3420(m, l, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	g = l
	h = 1
	i = n
	j = n
c:
	m.StepsLeft = a - 1
	Fn3421(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	k = Fn2973(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn2596(m, k, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto d
	}
g:
	if d == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	F = Fn2599(m, k, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto d
	}
h:
	H = *(*int32)(unsafe.Add(b, uint32(k)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
d:
	m.StepsLeft = a
	return
i:
	B = *(*int32)(unsafe.Add(b, uint32(v)))
	c = e
	d = B
	goto b
f:
	if f != 0 {
		goto j
	}
	o = 0
	c = o
	d = o
	goto b
a:
	m.StepsLeft = a
	return
j:
	p = l0 + 48
	q = 7
	r = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == q {
		goto k
	}
	if s == 1 {
		e = 0
		goto e
	}
	g = q
	h = r
	i = p
	j = 1
	goto c
e:
	t = 2
	u = 0
	if f != t {
		c = e
		d = u
		goto b
	}
	v = l0 + 64
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == w {
		goto i
	}
	if x == 1 {
		c = e
		d = u
		goto b
	}
	g = w
	h = r
	i = v
	j = t
	goto c
k:
	z = *(*int32)(unsafe.Add(b, uint32(p)))
	e = z
	goto e
}
func Fn2617(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, f, v, N, w, O, l, h, P, x, y, Q, R, S, c, z int32
	var T, d, U, i, V, j, W, k, X, n, e, A, B, C, D, o int32
	var E, F, G, p, H, I, Y, g, J, q, r, s, t, Z, aa, u int32
	var ab, ac, K int32
	L = m.G0
	f = L - 16
	m.G0 = f
	v = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N == v {
		goto g
	}
	w = 1
	m.StepsLeft = a - 1
	Fn3420(m, w, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	l = 0
	q = l
	r = v
	s = l
	t = l
d:
	m.StepsLeft = a - 1
	Fn3421(m, r, q, 0, s, t)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
e:
	m.G0 = f + 16
	m.StepsLeft = a
	return
f:
	aa = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	u = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	ac = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if ac&64 != 0 {
		goto i
	}
	K = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = K
	goto e
g:
	h = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = x
	c = x
l:
	if c == 0 {
		goto f
	}
	z = 16
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = c + z
	if d&3 == 0 {
		e = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if U != 0 {
		goto m
	}
	J = d - d
n:
	if T == J {
		goto f
	}
	q = 1
	r = 9
	s = z
	t = h
	goto d
c:
	m.StepsLeft = a
	return
k:
	y = 1
	m.StepsLeft = a - 1
	Q = Fn3453(m, h, f+12, y)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		q = y
		r = 9
		s = 16
		t = h
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = S
	goto l
b:
	J = g - d
	goto n
a:
	A = e + -5
	B = e + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	o = B + C
	E = *(*int32)(unsafe.Add(b, uint32(o)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = o
		goto o
	}
	G = D
	p = o
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Y != 0 {
		G = I
		p = p + H
		goto p
	}
	g = I
	goto b
m:
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		g = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		g = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		g = k
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto e
i:
	K = 6
	goto j
}
func Fn2638(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, c, q, P, r, Q, s, k, R, t, u, S, T, v, w, x int32
	var y, U, V, l, z, A, W, X, Y, h, Z, i, aa, B, j, ab int32
	var n, d, C, D, E, F, o, G, H, I, p, J, K, ac, f, e int32
	var g, ad, L, N, ae int32
	_ = W
	O = m.G0
	c = O - 48
	m.G0 = c
	q = 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P == q {
		goto e
	}
	r = 1
	m.StepsLeft = a - 1
	Fn3420(m, r, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	v = s
	w = q
	x = s
f:
	y = 0
	m.StepsLeft = a - 1
	Fn3421(m, w, v, y, y, x)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	m.StepsLeft = a
	return
d:
	z = 16711935
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = base.I32_rotr(l&z, int32(8)) | base.I32_rotr(l, int32(24))&z
	A = 40
	m.StepsLeft = a - 1
	W = Fn7051(m, 1, c+A, c, A)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Y != 0 {
		goto h
	}
	e = c - c
i:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	L = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	N = g + 16
	if e == L {
		goto j
	}
	base.MemoryCopy(m, N, c, e)
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(N+e))) = uint8(ae)
	goto g
k:
	V = *(*int32)(unsafe.Add(b, uint32(c)+44))
	l = V
	goto d
e:
	k = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R != 4 {
		goto l
	}
	t = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = t
	l = t
	goto d
a:
	m.StepsLeft = a
	return
l:
	u = 1
	m.StepsLeft = a - 1
	S = Fn3446(m, k, c+44, u)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	v = u
	w = 9
	x = k
	goto f
c:
	e = f - c
	goto i
b:
	C = d + -5
	D = d + -4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	o = D + E
	G = *(*int32)(unsafe.Add(b, uint32(o)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = o
		goto m
	}
	I = F
	p = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ac != 0 {
		I = K
		p = p + J
		goto n
	}
	f = K
	goto c
h:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		f = i
		goto c
	}
	B = 3
	j = c + B
	if j&B == 0 {
		d = j
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		f = j
		goto c
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	d = n
	goto b
}
func Fn2669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, g, u, h, v, e, f, w, i, j, x, y, k, l, n int32
	var o, z, A, p, B, C, q, D, d, r, E, s, F int32
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	k = e
	l = e
	n = g
	o = e
e:
	m.StepsLeft = b - 1
	Fn3421(m, n, k, 0, l, o)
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
c:
	m.StepsLeft = b - 1
	B = Fn190(m, p, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	s = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	if r&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto c
d:
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	p = i
	goto c
a:
	m.StepsLeft = b
	return
h:
	j = 1
	m.StepsLeft = b - 1
	x = Fn3453(m, f, c+12, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	k = j
	l = 4
	n = 9
	o = f
	goto e
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, i, o, p, z, A, q, B, e, r, j, s, l, C, g, D int32
	var t, E, n, F, G, f, d, u, k, v, w, c, H, h, I, J int32
	var K, L, N, x, O int32
	_ = J
	y = m.G0
	i = y - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 0
	if l1 != 0 {
		goto e
	}
	o = 1004
f:
	p = 11247344 + o
	m.StepsLeft = a - 1
	Fn5254(m, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	q = Fn5426(m, l0+16, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 8558091
	j = i + 12
	if e != 0 {
		l = e
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	if s != 0 {
		l = s
		goto d
	}
	f = 0
c:
	if f == 0 {
		goto g
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = f + d
	k = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	if k == 0 {
		goto i
	}
	if uint32(k+-65) < 26 {
		goto j
	}
	v = k
k:
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(v)
	d = d + 1
	goto h
e:
	o = 868
	goto f
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5416(m, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = i + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	C = Fn7229(m, l, r)
	b = m.M
	a = m.StepsLeft
	g = l + C
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		t = 0
		*(*int32)(unsafe.Add(b, uint32(j))) = t
		f = t
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn7216(m, g, r)
	b = m.M
	a = m.StepsLeft
	n = g + E
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		G = 0
		*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(G)
		*(*int32)(unsafe.Add(b, uint32(j))) = n + 1
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	f = g
	goto c
i:
	w = 0
	if d == w {
		e = w
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5420(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	if d == h {
		goto l
	}
	base.MemoryCopy(m, c+16, f, d)
l:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(c+d+16))) = uint8(I)
	m.StepsLeft = a - 1
	J = Fn5237(m, p, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if L&64 != 0 {
		e = h
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)))
	x = N + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	if x != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	e = h
	goto b
j:
	v = k | 32
	goto k
}
func Fn2744(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, e, g, S, T, U, c, A, V, W, n, o, X, B, p, C int32
	var h, i, Y, D, Z, aa, E, q, F, r, s, G, ab, ac, ad, ae int32
	var af, d, H, ag, ah, t, u, ai, I, v, J, j, k, aj, K, ak int32
	var al, L, w, N, x, y, O, am, an, l, z, ao, P, ap, aq, ar int32
	var as, at, au, Q, f int32
	_, _, _, _ = U, V, af, ag
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	g = -1
	m.StepsLeft = b - 1
	S = Fn2727(m, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		f = g
		goto a
	}
	if l0 == 0 {
		f = g
		goto a
	}
	U = 11248488
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 0 {
		n = A
		goto j
	}
	m.StepsLeft = b - 1
	V = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = W
j:
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	X = *(*int32)(unsafe.Add(a, _consts[72]))
	B = *(*int32)(unsafe.Add(a, uint32(o+(X|n)<<2)))
	if B == -1 {
		goto e
	}
	p = o + B
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == c {
		r = p
		goto f
	}
	h = p
	i = C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Y != n {
		goto c
	}
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != Z {
		goto c
	}
	m.StepsLeft = b - 1
	aa = Fn7207(m, i+16, c+16, D)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		r = h
		goto f
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == -1 {
		goto e
	}
	q = o + E
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != c {
		h = q
		i = F
		goto k
	}
	r = q
f:
	s = r
l:
	if s == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, G+16, ab)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		f = g
		goto a
	}
m:
	af = 11248532
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 0 {
		t = H
		goto n
	}
	m.StepsLeft = b - 1
	ag = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ah
n:
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	ai = *(*int32)(unsafe.Add(a, _consts[74]))
	I = *(*int32)(unsafe.Add(a, uint32(u+(ai|t)<<2)))
	if I == -1 {
		goto g
	}
	v = u + I
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == d {
		x = v
		goto h
	}
	j = v
	k = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aj != t {
		goto d
	}
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != ak {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn7207(m, k+16, d+16, K)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		x = j
		goto h
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L == -1 {
		goto g
	}
	w = u + L
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N != d {
		j = w
		k = N
		goto o
	}
	x = w
h:
	y = x
p:
	if y == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(O)+20))
	an = *(*int32)(unsafe.Add(a, uint32(O)+16))
	l = an
	z = am << 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ao == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, P+16, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		f = g
		goto a
	}
r:
	l = l + 16
	z = z + -16
	goto q
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
e:
	s = 0
	goto l
i:
	m.StepsLeft = b - 1
	at = Fn92(m, 11248408, e+12)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = at
	*(*int32)(unsafe.Add(a, _consts[75])) = Q
	f = 0
	goto a
g:
	y = 0
	goto p
}
func Fn2784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, at, l, au, n, av, L, o, aw, v, f, N, O, P, Q, w int32
	var R, S, T, x, U, V, ax, i, W, j, e, d, ay, p, az, q int32
	var aA, X, r, aB, y, g, Y, Z, aa, ab, z, ac, ad, ae, A, af int32
	var ag, aC, k, ah, B, C, aD, ai, aj, D, h, E, F, s, G, aE int32
	var aF, ak, al, am, an, t, u, aG, aH, aI, ao, H, aJ, ap, I, aK int32
	var aL, aq, ar, J, aM, as, K int32
	var aN int64
	c = *(*int32)(unsafe.Add(b, _consts[76]))
	if c != 0 {
		goto i
	}
	j = 8463569
	e = 9
j:
	d = *(*int32)(unsafe.Add(b, _consts[77]))
	if d != 0 {
		goto k
	}
	B = 8551439
	C = 5
l:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aD == 0 {
		goto g
	}
	ai = 8556009
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aj == 0 {
		an = ai
		goto m
	}
	D = j + 1
	h = ai
	E = 4
	F = aj
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = F & 255
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if G == 0 {
		t = h
		u = s
		goto e
	}
	if E == 0 {
		t = h
		u = s
		goto e
	}
	if F&255 == G {
		goto o
	}
	m.StepsLeft = a - 1
	aE = Fn7086(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aF = Fn7086(m, G)
	b = m.M
	a = m.StepsLeft
	if aE != aF {
		t = h
		u = s
		goto e
	}
o:
	ak = 1
	al = h + ak
	am = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if am != 0 {
		D = D + ak
		h = al
		E = E + -1
		F = am
		goto n
	}
	an = al
m:
	t = an
	u = 0
e:
	m.StepsLeft = a - 1
	aG = Fn7086(m, u)
	b = m.M
	a = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	aI = Fn7086(m, aH)
	b = m.M
	a = m.StepsLeft
	if aG-aI != 0 {
		goto g
	}
	ao = l0 + e + C
	*(*int32)(unsafe.Add(b, uint32(l1))) = ao + 10
	m.StepsLeft = a - 1
	H = Fn5415(m, ao+11)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	ap = H + l0
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, ap, j, e)
p:
	I = ap + e
	aK = 0
	aL = int32(*(*uint16)(unsafe.Add(b, _consts[78])))
	*(*uint16)(unsafe.Add(b, uint32(I)+8)) = uint16(aL)
	aN = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(I))) = aN
	aq = C + 1
	if aq == aK {
		K = H
		goto f
	}
	base.MemoryCopy(m, I+10, B, aq)
	m.StepsLeft = a
	return H
i:
	if c&3 == 0 {
		f = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if at != 0 {
		goto q
	}
	W = c - c
r:
	j = c
	e = W
	goto j
b:
	W = i - c
	goto r
a:
	N = f + -5
	O = f + -4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto s
	}
	T = Q
	x = w
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ax != 0 {
		T = V
		x = x + U
		goto t
	}
	i = V
	goto b
q:
	l = c + 1
	if l&3 == 0 {
		f = l
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if au == 0 {
		i = l
		goto b
	}
	n = c + 2
	if n&3 == 0 {
		f = n
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if av == 0 {
		i = n
		goto b
	}
	L = 3
	o = c + L
	if o&L == 0 {
		f = o
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aw == 0 {
		i = o
		goto b
	}
	v = c + 4
	if v&3 != 0 {
		i = v
		goto b
	}
	f = v
	goto a
k:
	if d&3 == 0 {
		g = d
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ay != 0 {
		goto u
	}
	ah = d - d
v:
	B = d
	C = ah
	goto l
d:
	ah = k - d
	goto v
c:
	Y = g + -5
	Z = g + -4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	z = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(z)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = z
		goto w
	}
	ae = ab
	A = z
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aC != 0 {
		ae = ag
		A = A + af
		goto x
	}
	k = ag
	goto d
u:
	p = d + 1
	if p&3 == 0 {
		g = p
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if az == 0 {
		k = p
		goto d
	}
	q = d + 2
	if q&3 == 0 {
		g = q
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aA == 0 {
		k = q
		goto d
	}
	X = 3
	r = d + X
	if r&X == 0 {
		g = r
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aB == 0 {
		k = r
		goto d
	}
	y = d + 4
	if y&3 != 0 {
		k = y
		goto d
	}
	g = y
	goto c
f:
	m.StepsLeft = a
	return K
g:
	ar = e + l0
	*(*int32)(unsafe.Add(b, uint32(l1))) = ar
	m.StepsLeft = a - 1
	J = Fn5415(m, ar+1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto h
	}
	as = e + 1
	if as == 0 {
		K = J
		goto f
	}
	base.MemoryCopy(m, J+l0, j, as)
	K = J
	goto f
h:
	m.StepsLeft = a
	return 0
}
func Fn2810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, G, c, n, H, I, g, J, h, K, s, i, L, o, d, t int32
	var u, v, w, p, x, y, z, q, A, B, N, e, C, O, r, P int32
	var f, Q, D, E, R, j, S, F, T, U, V, W, X, Y, k int32
	l = 0
	G = m.G0
	c = G - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[80]))
	if n == l {
		k = l
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H == 0 {
		k = l
		goto d
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if I != 0 {
		goto f
	}
	C = l0 - l0
g:
	if uint32(C) < 4096 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 4096
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8434671, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = 28
i:
	k = -1
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return k
h:
	m.StepsLeft = a - 1
	r = Fn5425(m, n)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = r
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if Q == 0 {
		goto e
	}
	D = 58
	m.StepsLeft = a - 1
	E = Fn7212(m, f, D)
	b = m.M
	a = m.StepsLeft
	R = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if R == D {
		goto k
	}
	j = 0
l:
	if j != 0 {
		goto m
	}
	F = 0
n:
	m.StepsLeft = a - 1
	T = Fn2812(m, f, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		f = F
		goto j
	}
	m.StepsLeft = a - 1
	Fn5416(m, r)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	goto d
c:
	C = e - l0
	goto g
b:
	t = d + -5
	u = d + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	p = u + v
	x = *(*int32)(unsafe.Add(b, uint32(p)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = p
		goto o
	}
	z = w
	q = p
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	N = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if N != 0 {
		z = B
		q = q + A
		goto p
	}
	e = B
	goto c
f:
	g = l0 + 1
	if g&3 == 0 {
		d = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if J == 0 {
		e = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 0 {
		e = h
		goto c
	}
	s = 3
	i = l0 + s
	if i&s == 0 {
		d = i
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if L == 0 {
		e = i
		goto c
	}
	o = l0 + 4
	if o&3 != 0 {
		e = o
		goto c
	}
	d = o
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	W = *(*int32)(unsafe.Add(b, _consts[80]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = W
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8560189, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn5416(m, r)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = 63
	goto i
m:
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(S)
	F = j + 1
	goto n
k:
	j = E
	goto l
}
func Fn2836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, r, s, i, t, u, v, w, j, k, l, d, n, o, x int32
	var h, p, y, z, e, A, B, q, C, f, D, E int32
	_ = z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	if s == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
e:
	if l1 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t&1 == 0 {
		goto j
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = u
	*(*int32)(unsafe.Add(a, _consts[81])) = 52
	d = -1
a:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		f = d
		goto b
	}
	o = 16
	x = m.G0
	h = x - o
	m.G0 = h
	m.StepsLeft = b - 1
	p = Fn7001(m, n+o, h+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	if p != -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 44
l:
	m.G0 = h + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	q = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	f = d
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D&1 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b - 1
	Fn7238(m, g+-24)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967296
	f = 0
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != -1 {
		goto n
	}
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	v = Fn7156(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		d = v
		goto a
	}
d:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn7026(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn6950(m, j)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto o
	}
	l = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	d = l
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[81])) = k
	l = -1
	goto p
k:
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	z = Fn6996(m, p, y)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	m.StepsLeft = b
	return f
}
func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, i, d, C, D, j, E, F, G, q, r, k, l, n, s, Z int32
	var o, aa, H, ab, t, u, g, p, ac, f, v, ad, ae, c, I, af int32
	var w, x, ag, ah, ai, J, K, aj, L, N, ak, al, h, O, P, Q int32
	var R, am, y, S, z, T, U, V, an, A, W, X, ao, ap, B, e int32
	_, _, _ = ah, aj, ao
	Y = m.G0
	i = Y - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = -1
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = C
	case 3:
		goto k
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return e
b:
	e = 0
	goto a
j:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if -1 < U {
		V = U
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	V = -1
m:
	A = V
n:
	W = -1
	if A == W {
		e = W
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ao = Fn7158(m, X)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto p
	}
o:
	B = 0
	if l2 == B {
		e = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	e = B
	goto a
k:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if -1 < Q {
		R = Q
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	R = -1
r:
	y = R
s:
	S = -1
	if y == S {
		e = S
		goto a
	}
	z = 0
	if l2 == z {
		e = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	e = z
	goto a
i:
	if l2 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		O = D
		goto c
	}
	j = i + 11
	E = 119
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+58)))
	G = F + -97
	if 22 < uint32(G) {
		q = E
		goto d
	}
	if int32(1)<<(uint(G)%32)&4325377 == 0 {
		q = E
		goto d
	}
	q = F
d:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	r = 0
	k = r
	l = r
	n = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 3 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+59+k))))
	if s == 43 {
		goto u
	}
	if s != 98 {
		goto v
	}
	t = l
	u = 1
f:
	k = k + 1
	l = t
	n = u
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	goto b
w:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = i + 11
	ac = m.G0
	f = ac - 32
	m.G0 = f
	v = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	ad = Fn7206(m, 8515888, v, 4)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto x
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	h = ae
g:
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		e = C
		goto a
	}
	O = h
	goto c
e:
	if n != 0 {
		goto y
	}
	o = 1
z:
	if l == 0 {
		H = o
		goto A
	}
	aa = 43
	*(*uint8)(unsafe.Add(a, uint32(j+o))) = uint8(aa)
	H = o + 1
A:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(j+H))) = uint8(ab)
	goto w
v:
	if s != 0 {
		t = l
		u = n
		goto f
	}
	goto e
u:
	t = 1
	u = n
	goto f
y:
	Z = 98
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Z)
	o = 2
	goto z
x:
	m.StepsLeft = b - 1
	c = Fn7235(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		h = 0
		goto g
	}
	I = 0
	base.MemoryFill(m, c, I, int32(112))
	m.StepsLeft = b - 1
	af = Fn7211(m, p, 43)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		x = I
		goto B
	}
	if v == 114 {
		goto C
	}
	w = 4
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = w
B:
	m.StepsLeft = b - 1
	ag = Fn7211(m, p, 101)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		J = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	m.StepsLeft = b - 1
	ah = Fn6924(m, g, 2, f+16)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = ai
E:
	if J&255 != 97 {
		N = x
		goto F
	}
	m.StepsLeft = b - 1
	K = Fn6924(m, g, 3, 0)
	a = m.M
	b = m.StepsLeft
	if K&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K | 1
	m.StepsLeft = b - 1
	aj = Fn6924(m, g, 4, f)
	a = m.M
	b = m.StepsLeft
G:
	L = x | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	N = L
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if N&8 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ak = Fn7007(m, g)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3803
	m.StepsLeft = b - 1
	al = Fn7180(m, c)
	a = m.M
	b = m.StepsLeft
	h = al
	goto g
C:
	w = 8
	goto D
q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = am
	goto s
l:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = an
	goto n
p:
	m.StepsLeft = b
	return 0
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, g, h, p, d, q, r, i, j, s, t, k, u, l int32
	var e, n, v int32
	f = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 2 {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	l = h
	e = f
	n = 0
e:
	m.StepsLeft = b - 1
	Fn3421(m, l, e, 0, e, n)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if g != 0 {
		goto g
	}
b:
	k = 63
	u = *(*int32)(unsafe.Add(a, _consts[83]))
	if u != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = k
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto f
a:
	m.StepsLeft = b
	return
g:
	d = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch q + -1 {
	case 0:
		i = 0
		goto c
	default:
	case 3:
		goto i
	}
	j = 1
	m.StepsLeft = b - 1
	s = Fn3446(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		l = 9
		e = j
		n = d
		goto e
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto c
}
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, d, k, l, n, o, p, e, q, r, f, s, h, i int32
	var t, u int32
	m.StepsLeft = b - 1
	c = Fn5415(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	m.StepsLeft = b - 1
	d = Fn2930(m, l0, g, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if -1 < d {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(n)
	if !(uint32(d) < uint32(int32(uint32(l1)>>1))) {
		m.StepsLeft = b
		return c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn5417(m, c, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r & -513
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	f = Fn5415(m, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = d + 1
	if i == h {
		goto d
	}
	base.MemoryCopy(m, f+16, g, i)
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + -1
e:
	m.StepsLeft = b
	return f
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, g, h, j, k, l, d, e, n, o, f, p, q, r int32
	var b int64
	i = l1
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	m.StepsLeft = c - 1
	h = Fn5388(m)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	m.StepsLeft = c - 1
	k = Fn5415(m, l2*28)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p << 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if q&1 == f {
		goto c
	}
	m.StepsLeft = c - 1
	Fn138(m, 11249468, 1430, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, f, l, d, c, n, k, o, p, g, q, r, s int32
	var t, u, v, w, x, y, z int32
	_ = n
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h < i {
		goto d
	}
	j = h
e:
	e = j
	f = 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	d = l + f
	c = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	n = base.B2i32(uint32(l1) < uint32(c))
	if uint32(l1) < uint32(c) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l1) < uint32(k) {
		g = k
		goto i
	}
h:
	if uint32(l2) < uint32(c) {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l2) <= uint32(o) {
		goto k
	}
j:
	if uint32(l1) < uint32(c) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = p
i:
	if uint32(g) < uint32(l1) {
		goto a
	}
	if uint32(l2) < uint32(c) {
		goto b
	}
	if uint32(g) < uint32(l2) {
		goto b
	}
a:
	e = e + -1
	f = f + 16
	goto f
d:
	j = i
	goto e
b:
	v = 28
	*(*int32)(unsafe.Add(a, _consts[87])) = l0
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = *(*int32)(unsafe.Add(a, uint32(x+l1*v)+20))
	*(*int32)(unsafe.Add(a, _consts[89])) = y
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8500019, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = 28
	*(*int32)(unsafe.Add(a, _consts[87])) = l0
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s+l1*q)+20))
	*(*int32)(unsafe.Add(a, _consts[89])) = t
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8499979, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn3024(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 + -1 {
	case 0:
		a = 379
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
	return 1437
a:
	return a
c:
	a = 1452
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 1451
k:
	return 1450
j:
	return 1449
i:
	return 1448
u:
	return 1447
t:
	return 85
s:
	return 84
r:
	return 1446
q:
	return 1445
p:
	return 1444
b:
	return 1443
h:
	return 1442
g:
	return 1441
f:
	return 1440
e:
	return 1439
l:
	return 1438
d:
	return 380
}
func Fn3043(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, j, k, d, l, e, n int32
	_ = n
	f = 0
	g = m.G0
	c = g - 336
	m.G0 = c
	base.MemoryFill(m, c+8, f, int32(328))
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, 8482480, 7, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10147104
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	k = 0
	m.StepsLeft = b - 1
	d = Fn3526(m, c+8, k, 536879136)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[91])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+248)) = 1456
		e = 11249504
		*(*int32)(unsafe.Add(a, uint32(d)+236)) = e
		base.MemoryCopy(m, e, int32(10147600), int32(104))
		n = 0
		*(*int32)(unsafe.Add(a, _consts[92])) = 1457
		*(*int32)(unsafe.Add(a, _consts[93])) = 1458
		*(*int32)(unsafe.Add(a, _consts[94])) = 1459
		*(*int32)(unsafe.Add(a, _consts[95])) = 1460
		*(*int32)(unsafe.Add(a, _consts[96])) = 1461
		*(*int32)(unsafe.Add(a, _consts[97])) = 1462
		*(*int32)(unsafe.Add(a, _consts[98])) = 1463
		*(*int32)(unsafe.Add(a, _consts[99])) = 1464
		m.G0 = c + 336
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn3075(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, s, t, u, v, l, d, w, e, n, o, f, p int32
	var q, x, r, y, g, h, z, A, B, C int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	j = (c + i) << 2
	k = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if s != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7241(m, k, j)
	b = m.M
	a = m.StepsLeft
	l = t
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+284)) = l
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+284))
	e = d + -1
	n = *(*int32)(unsafe.Add(b, uint32(w+e<<2)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	f = o
	p = c + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p + -1
	if q == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == n {
		d = e
		goto a
	}
	f = f + 4
	p = q
	goto e
b:
	m.StepsLeft = a - 1
	u = Fn5417(m, k, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = u
		goto c
	}
g:
	m.StepsLeft = a
	return
d:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = y | 262144
	g = c
	h = c << 2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if uint32(z) <= uint32(g) {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	B = *(*int32)(unsafe.Add(b, uint32(A+h)))
	m.StepsLeft = a - 1
	Fn3082(m, l0, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	g = g + 1
	h = h + 4
	goto h
f:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	*(*int32)(unsafe.Add(b, uint32(l0)+268)) = r + 1
	*(*int32)(unsafe.Add(b, uint32(o+r<<2))) = n
	d = e
	goto a
i:
	m.StepsLeft = a
	return
}
func Fn3096(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, n, o, f, d, p, h, q, r, i, c, v, s, e int32
	var w, t, x, g, y, j, z, A int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4194304 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = u << 3
	o = n | 4
	f = (n + 11) & -8
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(p-h) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + f
	e = h
e:
	if o == 0 {
		goto f
	}
	base.MemoryCopy(m, e, l, o)
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w&-30408705 | 5242880
	t = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+x<<3) <= uint32(g) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3096(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = g + 8
	goto g
a:
	m.StepsLeft = b
	return
c:
	if k&16777216 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if z&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
	goto a
d:
	q = f + 16
	r = p - d
	if uint32(r) < uint32(q) {
		goto h
	}
	i = r
i:
	m.StepsLeft = b - 1
	c = Fn5415(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[100])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + i
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f
	e = s
	goto e
h:
	i = q
	goto i
b:
	m.StepsLeft = b
	return
}
func Fn3145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, g, h, i, j, p, e, k, q, d, r, s, t, l int32
	var u, v, w, x, n, y, z, A, B, C int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if g == 0 {
		goto d
	}
	if l1 == 0 {
		l = 1
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		d = l1
		goto c
	}
	if h&255 != 10 {
		e = l1
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if p == 0 {
		d = j
		goto c
	}
	e = j
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	d = e
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn4819(m, v, l0, 0, c, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = x + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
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
b:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3143(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3154(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, g, p, d, q, h, r, s, t, u, e, v, f, w, i, x int32
	var y, c, j, z, k, A, l, n, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 1 {
		goto e
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 11253396 {
		goto g
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = n
	*(*int32)(unsafe.Add(a, _consts[102])) = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, s, l0+48, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	goto c
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, g, r, s, h, t, u, e, v, f, w, i, x int32
	var y, c, j, z, k, A, l, n, B int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 11253396 {
		goto g
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = n
	*(*int32)(unsafe.Add(a, _consts[102])) = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	h = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, s, h, h, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if e == d {
		goto b
	}
	if i&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	goto b
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, A, n, B, h, o, C, p, q, r, s, D, E, i, c, F int32
	var G, H, t, I, u, J, v, w, d, K, L, e, x, j, N, O int32
	var f, k, P, y, g, Q, R, S, T, U, z, V int32
	_, _ = E, S
	l = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == l {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	p = h
	q = h
	r = l
	s = h
g:
	m.StepsLeft = b - 1
	Fn3421(m, r, p, 0, q, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	E = 11253576
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	c = int32(uint32(i) >> 3)
	F = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if F&4 == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(G) <= uint32(c) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[105]))
	t = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if I != 0 {
		e = t
		goto c
	}
b:
	e = 0
c:
	if e == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	j = x & -4
	switch x & 3 {
	case 0:
		g = j
		goto e
	default:
	case 2:
		goto j
	}
d:
	R = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	S = Fn3473(m, l1, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = U + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	m.StepsLeft = b - 1
	Fn3174(m, i, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	o = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	p = 1
	q = 18
	r = 9
	s = o
	goto g
a:
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	v = u + (J|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto b
	}
	d = u + w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != c {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		e = d
		goto c
	}
l:
	v = d + 12
	goto k
e:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 8
	m.StepsLeft = b
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = O
	k = N * 24
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if P == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&3 == 0 {
		g = y
		goto e
	}
n:
	f = f + 24
	k = k + -24
	goto m
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, h, u, i, j, v, k, l, w, d, n, f, x, o, y int32
	var z, A, B, p, C, q, D, r, s, g, E, F, c, G, H, I int32
	var J, K, L, N, O int32
	var P int64
	_ = N
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8447900, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i != 10 {
		k = l1
		l = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
f:
	if l&255 == 8 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5353(m, 8409258, 0)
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
	d = l0 + -48
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	f = int32(uint32(n) >> 3)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if x == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(f) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = B + f<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		c = p
		goto d
	}
c:
	c = 0
d:
	if c == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn3174(m, n, d|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn5239(m, d, f, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = q + (D|f)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	g = q + s
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E != f {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == 0 {
		c = g
		goto d
	}
l:
	r = g + 12
	goto k
}
func Fn3234(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, f, e, u, j, v, w, k, l, n, o, x, g, y int32
	var h, z, A, c, p, B, q, r, C, s, D, E, F int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = t
	i = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = f + u + 3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 1 {
		n = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+56))
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(k) < uint32(f) {
		goto d
	}
	l = f
e:
	n = w + j - l
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = n << 4
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	h = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(g) <= uint32(y-h) {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn3574(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	p = o | 262144
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = B << 4
	if q == 0 {
		goto h
	}
	r = 48
	base.MemoryCopy(m, c+r, d+r, q)
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s != 0 {
		d = s
		i = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	m.StepsLeft = b
	return
d:
	l = k
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[109])) = h + g
	c = h
	p = o & -262145
	goto g
a:
	m.StepsLeft = b
	return
}
func Fn3288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, i, g, j, k, l, s, h, n, t, e int32
	var u, f, v, w int32
	var x int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch r {
	case 0:
		f = 8501814
		goto a
	default:
	case 3:
		goto f
	}
	f = 8506201
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	v = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	Fn5351(m, v, 8434289, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i&1 != 0 {
		f = 8451521
		goto a
	}
	if i&2 != 0 {
		f = 8439169
		goto a
	}
	g = d + 192
	j = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if j&65280 == 0 {
		e = g
		goto c
	}
	if j&255 != 10 {
		h = g
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		e = l
		goto c
	}
	h = l
g:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	e = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
}
func Fn3314(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, j, E, f, g, F, G, k, H, I, h, J, l, n int32
	var K, L, N, i, o, p, q, d, r, e, O, s, t, u, v, w int32
	var x, y, z, A, B, P int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 2 {
		goto c
	}
	j = 2
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	y = 1
	z = f
	A = f
	B = f
d:
	m.StepsLeft = b - 1
	Fn3421(m, y, A, 0, z, B)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
g:
	h = l0 + 64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J != 6 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	i = l
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 16
	q = o + p
	d = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = i + p
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q != r {
		goto j
	}
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto e
a:
	m.StepsLeft = b
	return
b:
	y = 9
	z = 4
	A = w
	B = x
	goto d
f:
	k = 1
	m.StepsLeft = b - 1
	H = Fn3453(m, g, c+12, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		w = k
		x = g
		goto b
	}
	goto g
h:
	n = 2
	m.StepsLeft = b - 1
	K = Fn3453(m, h, c+8, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		w = n
		x = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = N
	goto i
j:
	O = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto l
	}
	s = e
m:
	m.StepsLeft = b - 1
	t = Fn7207(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		u = t
		goto n
	}
	u = base.B2i32(uint32(e) < uint32(d)) - O
n:
	v = u
	goto k
l:
	s = d
	goto m
}
func Fn3316(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, o, I, f, g, J, K, p, L, N, h, O, q, r int32
	var P, Q, R, i, s, t, u, d, v, e, S, w, j, k, l, T int32
	var U, x, y, z, n, A, B, C, D, E, F, V int32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 2 {
		goto d
	}
	o = 2
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = 0
	C = 1
	D = f
	E = f
	F = f
e:
	m.StepsLeft = b - 1
	Fn3421(m, C, E, 0, D, F)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	g = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
h:
	h = l0 + 64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 6 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	i = q
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 16
	u = s + t
	d = *(*int32)(unsafe.Add(a, uint32(s)+12))
	v = i + t
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u != v {
		goto k
	}
	n = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto f
a:
	m.StepsLeft = b
	return
c:
	C = 9
	D = 4
	E = A
	F = B
	goto e
g:
	p = 1
	m.StepsLeft = b - 1
	L = Fn3453(m, g, c+12, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		A = p
		B = g
		goto c
	}
	goto h
i:
	r = 2
	m.StepsLeft = b - 1
	P = Fn3453(m, h, c+8, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		A = r
		B = h
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = R
	goto j
k:
	S = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto l
	}
	w = e
m:
	j = u
	k = v
	l = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[111]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[111]))))
	if y == z {
		j = j + x
		k = k + x
		l = l + -1
		goto n
	}
	n = y - z
	goto b
l:
	w = d
	goto m
o:
	n = base.B2i32(uint32(e) < uint32(d)) - S
	goto b
}
func Fn3321(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, g, x, y, i, h, c, e, j, z, A, B, k int32
	var l, f, n, o, C, d, p, D, E, F, G, q, r, H, I, s int32
	var J int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	v = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = 0
	h = x
	c = y
	e = i
	j = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 == 0 {
		goto e
	}
	k = c + 16
	l = e + 1
	f = j
	n = e
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto b
	}
	if o != 10 {
		d = c
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	d = C + 8
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	D = Fn5228(m, p, f, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = D
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 7 {
		goto j
	}
	if r&255 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3321(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	h = h + -1
	c = k
	e = l
	j = f
	goto c
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = c + 24
	l = e
	f = A
	n = B
	goto f
h:
	m.StepsLeft = b - 1
	F = Fn5239(m, p, n, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = F
	goto i
j:
	if r&255 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	goto b
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, l, n, o, u, d, e, v, w, p, x, y, q, z, f int32
	var r, s, A, B, g, h, i, j, C, D, k, E, F int32
	t = m.G0
	c = t - 16
	m.G0 = c
	l = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(l)
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = -3
	if uint32(o) < uint32(n+o) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3420(m, 1, 2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	g = d
	h = l
	i = d
	j = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, h, i, 0, g, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn3340(m, l1, E, k&1, l2, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	k = D
	goto b
e:
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
i:
	q = 1
	if n == q {
		k = q
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch z + -2 {
	case 0:
		goto j
	case 1:
		f = 1
		goto d
	default:
	}
	r = 2
	s = l0 + 64
	m.StepsLeft = a - 1
	A = Fn3443(m, s, c+11, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	g = 2
	h = 9
	i = r
	j = s
	goto c
a:
	m.StepsLeft = a
	return
h:
	p = 1
	m.StepsLeft = a - 1
	x = Fn3453(m, e, c+12, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	g = 4
	h = 9
	i = p
	j = e
	goto c
d:
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(f)
	k = f
	goto b
j:
	f = 0
	goto d
}
func Fn3387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, z, A, B, C, D, g int32
	_ = x
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if i&64 != 0 {
		d = 6
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
	d = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+108))
	m.StepsLeft = b - 1
	Fn3388(m, e, k, e, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p != 0 {
		goto b
	}
c:
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+104))
	m.StepsLeft = b - 1
	Fn3388(m, q, r, 2, t, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	if v != 0 {
		goto b
	}
e:
	if l4 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+100))
	m.StepsLeft = b - 1
	Fn3388(m, y, z, 6, B, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	if D != 0 {
		goto b
	}
f:
	g = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	g = -1
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, l, d, n, y, z, A, e, B, C, o, p, i, j, q int32
	var r, D, E, s, f, t, g, u, F, v, G, H, I, J, k, K int32
	var w, h int32
	x = m.G0
	c = x - 32
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 == 0 {
		goto d
	}
	n = 1
	if l&255 != n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	h = n
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
d:
	if l&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn5117(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn4823(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d == 0 {
		v = e
		goto i
	}
	if e == 0 {
		goto f
	}
	if e == d {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if C&1 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if o != 0 {
		goto k
	}
	u = 0
l:
	if u == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = F
i:
	if v != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 16
	m.StepsLeft = b - 1
	Fn3432(m, l2, 8458821, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	goto c
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	h = w
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J + k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I + k
	m.StepsLeft = b - 1
	Fn3432(m, l2, 8458076, c+k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
b:
	u = g
	goto l
j:
	s = e
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == d)
	if f == d {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto m
	}
	g = t
	goto b
k:
	p = o + 1
	i = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = p + -1
	q = 0
	r = base.B2i32(j != q)
	if j == q {
		g = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+284))
	E = *(*int32)(unsafe.Add(a, uint32(D+i)))
	if E != d {
		p = j
		i = i + 4
		goto n
	}
	g = r
	goto b
}
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, i, j, k, q, f, g, r, s, c, t, u, l, v int32
	var w, n, x, y, z, A, h, e int32
	var B int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[113]))
	i = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if i == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto d
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q < k {
		e = k
		goto a
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 2 < uint32(f) {
		goto f
	}
	g = 0
	if f != 1 {
		h = g
		goto e
	}
	m.StepsLeft = b - 1
	r = Fn3442(m, 8410666, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = g
		goto a
	}
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	e = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
f:
	if f != 3 {
		goto g
	}
	h = 1
	goto e
b:
	m.StepsLeft = b
	return 0
g:
	if f != 8 {
		e = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	l = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
h:
	e = base.B2i32(l == 0)
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3469(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, j, y, k, z, A, l, n, o, g, B, c, d, p, C, h int32
	var q, r, D, s, E, t, u, e, v, f, w, x int32
	var F, G int64
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == i {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if y&2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if k == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[114]))
	A = *(*int32)(unsafe.Add(a, uint32(z+k)))
	l = A
c:
	n = l0 + 32
	o = j << 4
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B == 1 {
		goto d
	}
	c = g
	d = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+p)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 8
	r = *(*int32)(unsafe.Add(a, uint32(c+q)))
	*(*int32)(unsafe.Add(a, uint32(d+q))) = r
	*(*int32)(unsafe.Add(a, uint32(d+p))) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if r&65280 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
f:
	s = 12
	E = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = E
	t = 16
	u = c + t
	if u != g+o {
		c = u
		d = d + t
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	l = l1 + 28
	goto c
d:
	e = g
	v = o
	f = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	w = 16
	x = v + -16
	if x != 0 {
		e = e + w
		v = x
		f = f + w
		goto g
	}
	goto a
	goto a
}
func Fn3470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, d, h, g, o, p, q, e, r, s, t int32
	var f, u, v, w, x, y, z int32
	var A, B, C int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = n
	h = l * 24
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	g = d + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	e = Fn3119(m, p, q, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if 4294967293 < uint32(e+-1) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&16 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u&33554431 == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	w = Fn3590(m, e, c, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = B
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 12
a:
	d = d + 24
	h = h + -24
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	goto f
}
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, e, s, t, c, k, u, G, v, h, l, H, f, I, w, n int32
	var x, o, g, p, q, r, J, K, y, z, A, i, j, L, N, O int32
	var d, B int32
	var C, P, D, Q, E, R int64
	F = m.G0
	e = F - 32
	m.G0 = e
	s = 24
	t = l0 + l1*s
	c = l0
	k = l0 + s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(t) <= uint32(c) {
		goto e
	}
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	G = *(*int32)(unsafe.Add(b, uint32(u)+72))
	if G != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if v == 0 {
		goto a
	}
	h = v
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h)+12)))
	switch H + -1 {
	case 0, 2:
		goto h
	default:
	}
i:
	h = h + 16
	goto g
a:
	B = 24
	c = c + B
	k = k + B
	goto d
e:
	m.G0 = e + 32
	m.StepsLeft = a
	return
h:
	f = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(t) <= uint32(f) {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	w = *(*int32)(unsafe.Add(b, uint32(I)+20))
	n = 0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if x == n {
		i = w
		j = n
		goto b
	}
	o = l + 1
	g = w
	p = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p & 255
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if r != 0 {
		goto l
	}
	i = g
	j = q
b:
	m.StepsLeft = a - 1
	L = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	O = Fn7086(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		f = f + 24
		goto j
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+16))
	d = f + 0
	P = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = P
	D = *(*int64)(unsafe.Add(b, uint32(c)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = Q
	E = *(*int64)(unsafe.Add(b, uint32(c)))
	R = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c))) = R
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(d))) = E
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = E
	goto f
c:
	i = z
	j = n
	goto b
l:
	if p&255 == r {
		goto m
	}
	m.StepsLeft = a - 1
	J = Fn7086(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn7086(m, r)
	b = m.M
	a = m.StepsLeft
	if J != K {
		i = g
		j = q
		goto b
	}
m:
	y = 1
	z = g + y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if A != 0 {
		o = o + y
		g = z
		p = A
		goto k
	}
	goto c
	goto c
}
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, g, l, n, o, h, p, q, i, e, r, f, s int32
	var t, u int32
	j = m.G0
	c = j - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if k != l0 {
		goto c
	}
	d = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + 2
	if l0<<1+2 == g {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if int32(uint32(l)>>(uint(d)%32))&768 == 0 {
		d = g
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + h
	*(*int32)(unsafe.Add(a, uint32(c))) = n + h
	m.StepsLeft = b - 1
	Fn5342(m, l3, 8493869, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 64
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 16
	e = q + i
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = r + i
	switch l0 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn5342(m, l3, 8413343, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b - 1
	Fn5342(m, l3, 8404109, c+48)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	Fn5342(m, l3, 8413674, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, f, k, d, g, h, l, n, o, p, e, q, r, s, i int32
	var t int32
	var u int64
	j = m.G0
	b = j - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != 16384 {
		goto c
	}
	if f&536870912 != 0 {
		goto d
	}
c:
	if f&8192 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(k+-8)))
	if d&131072 != 0 {
		goto a
	}
	if base.B2i32(l3 != 256)&base.B2i32(d&29392896 != 0) != 0 {
		goto e
	}
	g = (l3 ^ 131071) & d
	if d&32768 != 0 {
		goto f
	}
	h = g
g:
	if h == 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	m.StepsLeft = c - 1
	o = Fn4904(m, b+24)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + e
	*(*int32)(unsafe.Add(a, uint32(b))) = l + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + e
	m.StepsLeft = c - 1
	Fn5342(m, l2, 8506037, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + i
	m.StepsLeft = c - 1
	Fn5345(m, l2, 8519162, b+32)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = g & 98303
	goto g
b:
	m.StepsLeft = c
	return
}
func Fn3539(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, h, j, k, l, g, n, o, p, q, r, d, s, t, u int32
	var v, w, e, x, y, z, A, f, B, C int32
	_, _, _ = p, u, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		m.StepsLeft = b
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn3495(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
e:
	m.StepsLeft = b - 1
	z = Fn3492(m, l1, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if B&64 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
g:
	m.StepsLeft = b - 1
	u = Fn3492(m, l1, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, e, o, f, p, q, r, s, h, g, t, u, v, i int32
	var w, d, j, x, k, y int32
	l = m.G0
	b = l - 64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	e = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = c - 1
	Fn3577(m, l0, l1, l3, b+60, b+56, b+52, b+48, b+44)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p == 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	s = *(*int32)(unsafe.Add(a, uint32(f)+100))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + g
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s + g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	m.StepsLeft = c - 1
	Fn3432(m, l2, 8513480, b+g)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn7239(m, d)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b + 64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16
	m.StepsLeft = c - 1
	Fn3432(m, l2, 8458123, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = i
	goto d
e:
	m.StepsLeft = c - 1
	Fn5416(m, d)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3643(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, G, H, j, k, I, v, l, w, f, g, J, x, K, L int32
	var y, n, z, o, p, c, N, q, O, P, Q, h, e, A, r, B int32
	var C, s, d, R, D, i, E, F, S int32
	_ = G
	t = *(*int32)(unsafe.Add(a, _consts[115]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		j = u
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = H
f:
	k = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(k+(I|j)<<2)))
	if v == -1 {
		goto c
	}
	l = k + v
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == l0 {
		o = l
		goto d
	}
	f = l
	g = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if J != j {
		goto a
	}
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != K {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn7207(m, g+16, l0+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		o = f
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto c
	}
	n = k + y
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if z != l0 {
		f = n
		g = z
		goto g
	}
	o = n
d:
	p = o
h:
	if p == 0 {
		m.StepsLeft = b
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto i
	}
	if q == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return c
c:
	p = 0
	goto h
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = (Q + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[100]))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(A-r) < uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + h
	i = r
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if E == 0 {
		goto l
	}
	base.MemoryFill(m, i, int32(0), E)
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F&1 == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(S+F))) = i
	m.StepsLeft = b
	return c
i:
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	P = *(*int32)(unsafe.Add(a, uint32(O+q)))
	if P != 0 {
		goto b
	}
	goto e
j:
	B = h + 16
	C = A - e
	if uint32(C) < uint32(B) {
		goto n
	}
	s = C
o:
	m.StepsLeft = b - 1
	d = Fn5415(m, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + s
	D = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = D + h
	i = D
	goto k
n:
	s = B
	goto o
p:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	goto b
}
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, o, i, d, C, e, U, V, W, X, Y, Z, aa, ab int32
	var g, ac, D, p, ad, E, q, ae, F, r, af, G, s, ag, H, t int32
	var ah, I, J, ai, u, K, aj, L, N, k, ak, v, al, am, w, f int32
	var an, x, ao, ap, aq, l, j, O, y, P, Q, z, h, ar, R, n int32
	var S, T, as int32
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[115]))
	c = 5381
	o = A
	i = A
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + o
	C = l1 + i
	if uint32(C) < 8 {
		goto k
	}
	e = 33
	U = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+U)*e+V)*e+W)*e+X)*e+Y)*e+Z)*e+aa)*e + ab
	o = o + 8
	i = i + -8
	goto j
l:
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if an != 2 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if x&1 != 0 {
		goto m
	}
	if x == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return f
n:
	if w != 0 {
		goto l
	}
	m.StepsLeft = b
	return 0
k:
	g = l0 - i
	switch C {
	default:
		u = c
	case 1:
		goto o
	case 2:
		H = c
		t = g
		goto d
	case 3:
		goto p
	case 4:
		F = c
		r = g
		goto e
	case 5:
		goto q
	case 6:
		D = c
		p = g
		goto f
	case 7:
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	L = K + (aj|u)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != -1 {
		goto u
	}
	w = 0
v:
	goto n
g:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	u = I*33 + ai
	goto s
d:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	I = H*33 + ah
	J = t + 1
	goto g
h:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = G*33 + ag
	t = s + 1
	goto d
e:
	af = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	G = F*33 + af
	s = r + 1
	goto h
i:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = E*33 + ae
	r = q + 1
	goto e
f:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	E = D*33 + ad
	q = p + 1
	goto i
r:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	D = c*33 + ac
	p = l0 - i + 1
	goto f
o:
	I = c
	J = g
	goto g
p:
	G = c
	s = g
	goto h
q:
	E = c
	q = g
	goto i
u:
	k = K + N
	ak = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ak != u|-2147483648 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if al != l1 {
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn7207(m, v+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		w = k
		goto v
	}
b:
	L = k + 12
	goto t
c:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	l = (aq + 7) & -8
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(O-y) < uint32(l) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + l
	n = y
x:
	S = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if S == 0 {
		goto y
	}
	base.MemoryFill(m, n, int32(0), S)
y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if T&1 == 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(as+T))) = n
	m.StepsLeft = b
	return f
m:
	ao = *(*int32)(unsafe.Add(a, _consts[114]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+x)))
	if ap != 0 {
		goto a
	}
	goto c
w:
	P = l + 16
	Q = O - j
	if uint32(Q) < uint32(P) {
		goto A
	}
	z = Q
B:
	m.StepsLeft = b - 1
	h = Fn5415(m, z)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[100])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + z
	R = h + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = R + l
	n = R
	goto x
A:
	z = P
	goto B
C:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	goto a
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, H, I, l, n, c, J, h, f, d, K, L, o, N int32
	var O, p, i, q, P, r, s, e, t, u, v, w, x, y, z, A int32
	var Q, B, j, C, D, k, R, S, E int32
	var T int64
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g&1 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	H = *(*int32)(unsafe.Add(a, uint32(G+g)))
	if H == 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c) <= uint32(J) {
		goto f
	}
	if n&262144 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)+20))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if K&1 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + d*28
g:
	o = h << 4
	N = *(*int32)(unsafe.Add(a, uint32(f)+44))
	O = *(*int32)(unsafe.Add(a, uint32(f)+56))
	p = N + O
	if p != d {
		goto h
	}
	i = l0 + o + 41
	q = d - h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P != 0 {
		goto b
	}
	r = q + 1
	if r != 0 {
		i = i + -16
		q = r
		goto i
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(B) <= uint32(c) {
		goto j
	}
	j = c<<4 + l0 + 56
	C = c - B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	D = C + 1
	if D != 0 {
		j = j + 16
		C = D
		goto k
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k&1 == 0 {
		E = k
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[114]))
	S = *(*int32)(unsafe.Add(a, uint32(R+k)))
	E = S
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[113])) = l0
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn3646(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto m
	}
	goto d
e:
	if g != 0 {
		goto d
	}
	goto c
m:
	m.StepsLeft = b
	return
f:
	if n&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + c*28
	goto a
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q | 524288
	goto a
h:
	s = d - h
	e = l0 + o
	t = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = e + (p-d)<<4
	v = 40
	w = e + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u+v))) = x
	y = 32
	T = *(*int64)(unsafe.Add(a, uint32(e+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = T
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = x | t
	A = s + 1
	if A != 0 {
		s = A
		e = e + -16
		t = z
		goto n
	}
	if z&65280 == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, d, q, r, s, e, h, i, j, k, t, u, v, w int32
	var x, y, l int32
	var n int64
	var z, A, B, C, f, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch q + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	w = Fn3675(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	m.StepsLeft = b
	return w
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch u + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch r + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = z
	g = base.F64_convert_i32_s(t)
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + s
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) == j>>31 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	C = *(*float64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(v)
	g = C
	goto a
g:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	f = A
	g = B
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h == s {
		goto f
	}
	e = d
	c = 0
a:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	if A == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
f:
	if !(4 <= uint32(h)) {
		e = d
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5164(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = v
		c = t
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l == 18 {
		goto h
	}
	if l == 34 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	n = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	F = Fn3659(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.StepsLeft = b
	return F
e:
	m.StepsLeft = b
	return q
i:
	if c != 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
h:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
j:
	n = 3
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if D != 1 {
		q = o
		goto e
	}
	r = o
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if E == 1 {
		r = p
		goto d
	}
	q = p
	goto e
}
func Fn3750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, q, r, d, h, i, s, t, u, c, v, w, j, x int32
	var k, l, y, n, z, o, p, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 0 {
		goto f
	}
	if g != 10 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h == s {
		goto g
	}
	c = 0
b:
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
f:
	m.StepsLeft = b - 1
	Fn3627(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	if !(4 <= uint32(h)) {
		c = 1
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn5164(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	c = t
	goto b
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	A = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = b
	return A
e:
	m.StepsLeft = b
	return o
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if y != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if z == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn3755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h == s {
		goto f
	}
	e = d
	c = 1
a:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	if A == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
f:
	if !(4 <= uint32(h)) {
		e = d
		c = 0
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5164(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = v
		c = t ^ 1
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l == 18 {
		goto h
	}
	if l == 34 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	n = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	F = Fn3659(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.StepsLeft = b
	return F
e:
	m.StepsLeft = b
	return q
i:
	if c != 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
h:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
j:
	n = 3
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if D != 1 {
		q = o
		goto e
	}
	r = o
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if E == 1 {
		r = p
		goto d
	}
	q = p
	goto e
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, q, r, d, h, i, s, t, u, c, v, w, j, x int32
	var k, l, y, n, z, o, p, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 0 {
		goto f
	}
	if g != 10 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h == s {
		goto g
	}
	c = 1
b:
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
f:
	m.StepsLeft = b - 1
	Fn3627(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	if !(4 <= uint32(h)) {
		c = 0
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn5164(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	c = t ^ 1
	goto b
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	A = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = b
	return A
e:
	m.StepsLeft = b
	return o
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if y != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if z == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn3828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, d, q, r, h, s, t, u, v, w, k, x, e, i, y int32
	var l, f, z, A, n, B, C, D, g, j, E, o, F, G int32
	_ = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		g = d
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r != 10 {
		e = d
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	v = Fn3636(m, d, c, 1, int32(uint32(u)>>31))
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G + 28
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if o&65280 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if l&65280 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
e:
	k = h + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if x == 0 {
		g = k
		goto c
	}
	e = k
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, k, l, u, f, n, o, g, p, v, w, c, x, y, z int32
	var A, d, B, h, C, D, i, q, E, F, j, G, r, H, s, I int32
	var J, K int32
	_ = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k != 12 {
		f = e
		n = k
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	f = l
	n = u
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n&255 != 10 {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	p = g + 8
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		c = p
		goto a
	}
	m.StepsLeft = b - 1
	Fn3917(m, g, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = p
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + D
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if q&65280 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if G == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 28
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[117])))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, c, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		d = c
		goto f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, k, c, l, s, f, n, t, u, d, v, w, x, y, e int32
	var z, g, A, B, h, o, C, D, i, E, p, F, q, G, H, I int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + r
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto e
	}
	if l != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[117])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = d
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + B
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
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
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		d = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn3917(m, f, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = n
		goto f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, f, r, s, e, t, u, g, v, w, h, i, x, c int32
	var y, j, z, k, A, l, B, n, o, C, D int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + s
	m.StepsLeft = b - 1
	Fn3949(m, e, f, d+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if i&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return D + 28
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 26 {
		n = c
		o = k
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if A&2 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	o = B
f:
	if o&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, e, q, r, c, d, s, t, u, f, v, g, w, x, y int32
	var z, h, A, i, j, B, k, C, l, n, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 0 {
		e = l2
		goto e
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 11252440
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q != 0 {
		c = l3
		goto f
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11252440
f:
	m.StepsLeft = b - 1
	d = Fn5157(m, e, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if t&6 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h == 18 {
		goto h
	}
	if h == 34 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto j
	}
	i = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	D = Fn3659(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	m.StepsLeft = b
	return l
i:
	if d == 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
h:
	if d != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
j:
	i = 2
	goto k
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if B != 1 {
		l = j
		goto d
	}
	n = j
	goto c
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if C == 1 {
		n = k
		goto c
	}
	l = k
	goto d
}
func Fn4133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, e, s, t, f, u, h, v, i, w, x, y, c int32
	var j, z, A, B, C, D, k, E, F, G, H, l, I, J, g, K int32
	var n, L, o, N, O, P int32
	_, _ = B, E
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 6 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = r
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z&10 == 0 {
		goto g
	}
	k = 11252608
h:
	m.StepsLeft = b - 1
	E = Fn5248(m, k, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	l = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if K == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
e:
	m.StepsLeft = b - 1
	e = Fn5118(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = e
		j = e
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A&16 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	B = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = D
	goto h
}
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, t, u, d, i, j, v, w, e, x, k, y, l, z, A int32
	var g, B, n, c, o, C, D, E, F, G, p, H, I, h, J, q int32
	var K, r, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 12 {
		d = f
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	d = u
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if v != 0 {
		e = j
		goto f
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = 11252440
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x + -8 {
	case 0:
		l = d
		goto c
	default:
	case 2:
		goto g
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
b:
	m.StepsLeft = b
	return 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 6 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	n = A
	c = 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+44))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, o, n, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 8 {
		goto a
	}
	l = k + 8
	goto c
h:
	m.StepsLeft = b - 1
	g = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	n = g
	c = g
	goto i
}
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, q, c, r, s, f, t, i, u, j, v, w int32
	var x, y, g, z, A, d, B, C, k, D, E, h int32
	var F, G int64
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3655(m, l0+4, o, e+12, p+q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if t == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = x
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 10 {
		goto e
	}
	h = l1 + 28
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494179, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = E + 28
	goto c
}
func Fn4341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, h, l, u, n, v, w, x, y, c, o, p, z, f, q int32
	var A, i, g, d, r, B, j, C, D, E, F, G, H, I, J, s int32
	var K, k int32
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	n = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if n != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429930, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = y
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
f:
	c = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if p == f {
		goto a
	}
	if o&4 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q == 0 {
		i = p
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = A
g:
	g = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto i
	}
	d = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = base.B2i32(d != 0)
	if d == i {
		j = r
		goto c
	}
	if d == 0 {
		j = r
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = B
	goto j
b:
	m.StepsLeft = b
	return 0
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = l0 + H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = K + 28
	goto d
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3156(m, c, D, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = G
	goto d
k:
	if j != 0 {
		goto a
	}
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = C
	goto h
c:
	goto k
i:
	if g != f {
		goto l
	}
	j = 1
	goto c
}
func Fn4379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, d, e, x, i, n, y, f, j, o, k, z, A, g, B int32
	var C, D, p, q, E, F, G, r, H, I, J, K, h, s, t, u int32
	var l, L, c int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 0 {
		d = l1
		goto d
	}
	m.StepsLeft = b - 1
	Fn3619(m, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = 11252440
d:
	e = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x + -6 {
	case 0:
		goto e
	default:
		c = e
	case 2:
		goto f
	}
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < h {
		l = h
		goto g
	}
	u = t + h
	if u < 0 {
		c = e
		goto a
	}
	l = u
g:
	if uint32(t) <= uint32(l) {
		c = e
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s+l)+16)))
	m.StepsLeft = b
	return base.B2i32(L == 48)
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, r, d, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = base.B2i32(J == 0)
	goto a
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 4 {
		q = d
		goto h
	}
	if i != 10 {
		f = d
		j = i
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	f = n + 8
	j = y
i:
	o = j & 255
	if uint32(o) < 6 {
		p = j
		goto j
	}
	if o != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < z {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	m.StepsLeft = b - 1
	B = Fn5102(m, k+16, A, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 4 {
		c = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	p = D
j:
	if p&255 != 4 {
		goto k
	}
	q = f
h:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	h = E
	goto c
k:
	m.StepsLeft = b - 1
	F = Fn5109(m, f, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	h = F
	goto c
}
func Fn4388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, q, r, s, t, c, u, v, w, e, f, x, k, l int32
	var y, n, z, A, B, C, g, h, D, o, E, i int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3655(m, j, r, d+12, s+t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 12 < uint32(f) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(x)>>(uint(f<<1)%32))&64 != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
g:
	i = l1 + 28
	goto c
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	B = Fn4389(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = B
	goto c
f:
	k = f + -1
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(k) < uint32(l) {
		n = k
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if y&64 == 0 {
		goto d
	}
	n = l
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+n<<4)+11)))
	if A&2 == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, q, r, c, s, t, f, u, h, v, i, w, x int32
	var y, z, g, d, A, B, C, j, D, E, k, F, l int32
	var G, H int64
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3655(m, l0+4, p, e+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 10 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	l = l1 + 28
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	H = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if E == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	goto b
}
func Fn4403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, d, c, i, j, f, k, q, l, r, s, t, u, n, v int32
	var e, w, x, g, y, o, z, A int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = h + p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = i + -1
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(j) < uint32(k) {
		l = j
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if q&64 == 0 {
		goto a
	}
	l = k
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+l<<4)+11)))
	if s&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3614(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
e:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if o&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn4410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, s, t, f, u, v, g, h, w, x, d, y, z int32
	var A, B, i, j, k, C, D, l, n, E, o, F, G, H, e int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p+q)))
	if c == 0 {
		goto e
	}
	if c&1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if s == int32(uint32(c)>>1) {
		goto f
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = -1
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn5263(m, u, v)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		d = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		d = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(w+x))) = h
	d = 0
b:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, _consts[118]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(y+z))) = B<<(uint(i)%32) | i
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 34 {
		goto g
	}
	if j != 18 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if C == 1 {
		o = k
		goto c
	}
	e = k
d:
	m.StepsLeft = b
	return e
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 3
	e = l1 + 28
	goto d
c:
	m.StepsLeft = b - 1
	F = Fn3659(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	m.StepsLeft = b
	return F
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l == 34 {
		goto k
	}
	if l != 18 {
		goto i
	}
	m.StepsLeft = b
	return l1 + 56
g:
	m.StepsLeft = b
	return l1 + 56
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if E != 1 {
		e = n
		goto d
	}
	o = n
	goto c
j:
	m.StepsLeft = b
	return 0
}
func Fn4441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, i, j, t, c, k, l, n, u, o, e, p, v, w, f int32
	var x, y, g, z, A, B, C, D, E, F, G, H, h, I, q, J int32
	var r, K, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != 12 {
		c = d
		k = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	c = j
	k = t
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k&255 + -8 {
	case 0:
		o = c
		goto c
	default:
	case 2:
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3875(m, c, l, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if I == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = v + w
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	m.StepsLeft = b - 1
	g = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, p, 2, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 15 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 1
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if u != 8 {
		goto g
	}
	o = n + 8
	goto c
h:
	m.StepsLeft = b - 1
	Fn4442(m, e, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn4003(m, g, D, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, i, j, t, c, k, l, n, u, o, e, p, v, w, f int32
	var x, y, g, z, A, B, C, D, E, F, G, h, H, q, I, r int32
	var J, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != 12 {
		c = d
		k = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	c = j
	k = t
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k&255 + -8 {
	case 0:
		o = c
		goto c
	default:
	case 2:
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3875(m, c, l, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if H == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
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
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = v + w
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	m.StepsLeft = b - 1
	g = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, p, 2, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 15 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if u != 8 {
		goto g
	}
	o = n + 8
	goto c
h:
	m.StepsLeft = b - 1
	Fn4452(m, e, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn4005(m, g, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, f, C, l, n, i, j, o, p, D, E int32
	var q, g, r, h, s, F, G, d, H, I, t, J, u, v, K, w int32
	var L, x, y, N, O int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k + -8 {
	case 0:
		goto h
	case 1:
		goto b
	case 2:
		goto i
	default:
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3620(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
b:
	d = 0
d:
	H = *(*int32)(unsafe.Add(b, _consts[23]))
	if H == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return I
i:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	e = F + 8
	goto g
h:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0+A)))
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if f == c {
		d = 1
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if l != 0 {
		goto l
	}
	s = 0
m:
	d = s
	goto d
a:
	s = h
	goto m
k:
	q = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto a
	}
	if g != 0 {
		q = g
		goto n
	}
	h = r
	goto a
l:
	n = l + 1
	i = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n + -1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+284))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		n = j
		i = i + 4
		goto o
	}
	h = p
	goto a
c:
	m.StepsLeft = a
	return 0
j:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t == 18 {
		goto p
	}
	if t == 34 {
		goto q
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto r
	}
	u = 2
s:
	*(*int32)(unsafe.Add(b, uint32(l0+J)+8)) = u
	m.StepsLeft = a
	return l1 + 28
e:
	m.StepsLeft = a - 1
	N = Fn3659(m, l0, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return N
f:
	m.StepsLeft = a
	return x
q:
	if d != 0 {
		goto t
	}
	m.StepsLeft = a
	return l1 + 56
p:
	if d == 0 {
		goto u
	}
	m.StepsLeft = a
	return l1 + 56
r:
	u = 3
	goto s
u:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(b, _consts[116])))
	if K != 1 {
		x = v
		goto f
	}
	y = v
	goto e
t:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[116])))
	if L == 1 {
		y = w
		goto e
	}
	x = w
	goto f
}
func Fn4475(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, f, l, g, n, o, p, q, r, s, t, h, u, i int32
	var v, w, x, d, y, z, A, B, C, j int32
	_ = A
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&65280 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
d:
	if g&255 != 11 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = Fn4814(m, b, q)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn5094(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	A = Fn242(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = C + 28
		goto e
	}
b:
	m.StepsLeft = c
	return 0
}
func Fn4519(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, g, u, d, e, v, f int32
	var w, x, h, i, y, z, A, j int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if k&2 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	l = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c
	return l
c:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if r&16 == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 == 0 {
		h = f
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	h = x
e:
	if h&255 != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i <= y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto g
}
func Fn4579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, f, i, e, p, q, r, s, t, h, j, u, d, v int32
	var k, w, l, x, y, g, z, A int32
	var B int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&1 == 0 {
		goto d
	}
	if f == 10 {
		goto e
	}
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
f:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	g = c
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn3054(m, l0+n, z&-4, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	g = c
	goto b
d:
	if f != 0 {
		h = c
		j = f
		goto h
	}
	if i&2 != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	if s != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	h = 11252440
	j = t
h:
	if j&255 != 10 {
		d = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	d = u + 8
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		g = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	g = d
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, d, q, r, s, t, u, c, v, e, w, g, x, h, y int32
	var z, A, B, i, C, j, k, D, l, E, n, o, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 7 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn4607(m, r, f, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	if A == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b - 1
	Fn4608(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 0
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i == 18 {
		goto h
	}
	if i == 34 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	j = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = j
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	F = Fn3659(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
d:
	m.StepsLeft = b
	return n
i:
	if c != 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
h:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
j:
	j = 3
	goto k
m:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if D != 1 {
		n = k
		goto d
	}
	o = k
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if E == 1 {
		o = l
		goto c
	}
	n = l
	goto d
}
func Fn4620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, d, i, t, u, v, w, c, e, f, x, j, y, k int32
	var z, A, B, C, l, D, n, o, E, p, F, q, r, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h == t {
		goto f
	}
	c = 0
	e = d
a:
	f = l0 + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
f:
	if !(4 <= uint32(h)) {
		c = 1
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5164(m, g, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		c = u
		e = w
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l == 18 {
		goto h
	}
	if l == 34 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	n = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = n
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	G = Fn3659(m, l0, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return G
e:
	m.StepsLeft = b
	return q
i:
	if c != 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
h:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
j:
	n = 3
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if E != 1 {
		q = o
		goto e
	}
	r = o
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if F == 1 {
		r = p
		goto d
	}
	q = p
	goto e
}
func Fn4622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, g, e, h, r, s, d, i, t, u, v, c, w, x, j int32
	var y, k, l, z, n, A, o, p, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h == 0 {
		goto f
	}
	if h != 10 {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	d = r + 8
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == t {
		goto g
	}
	c = 0
b:
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	if w == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x
f:
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	if !(4 <= uint32(i)) {
		c = 1
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn5164(m, f, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	c = u
	goto b
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	B = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return o
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if z != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if A == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn4703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 == 0 {
		goto d
	}
	if h != 2 {
		goto e
	}
	c = l0 + d
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 7 {
		j = 1
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if j == 0 {
		goto g
	}
	m.StepsLeft = b
	return l1 + 56
d:
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto h
	}
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
e:
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
h:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if C != 1 {
		o = n
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn3659(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	o = D
i:
	m.StepsLeft = b
	return o
}
func Fn4704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 == 0 {
		goto d
	}
	if h != 2 {
		goto e
	}
	c = l0 + d
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 7 {
		j = 1
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if j != 0 {
		goto g
	}
	m.StepsLeft = b
	return l1 + 56
d:
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto h
	}
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
e:
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
h:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if C != 1 {
		o = n
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn3659(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	o = D
i:
	m.StepsLeft = b
	return o
}
func Fn4787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, c, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _ = k, n
	g = m.G0
	d = g - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != 0 {
		goto d
	}
	c = d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if f&65280 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if j&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	k = Fn5175(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 5 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if r&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn4786(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	c = l2
	goto e
g:
	m.StepsLeft = b - 1
	n = Fn5177(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	w = Fn3590(m, l0, l1, int32(uint32(v)>>31))
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
i:
	if c != d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, f, w, R, S, c, g, d, e, T, U, V, W, X, Y int32
	var Z, aa, ab, k, x, ac, l, y, ad, n, z, ae, o, A, af, p int32
	var B, ag, C, D, ah, E, F, G, ai, h, q, aj, ak, r, s, t int32
	var H, I, J, K, L, u, N, O, al, am, P, Q, an, ao, ap, aq int32
	var ar, as, i int32
	var at int64
	_, _ = ao, ar
	v = 11252760
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = -1
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
		i = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == 0 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if R != 1 {
		goto o
	}
n:
	v = f + 32
	goto m
a:
	m.StepsLeft = b
	return i
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if S&16 != 0 {
		goto p
	}
	c = l0
	g = l1
	d = 5381
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < 8 {
		goto r
	}
	e = 33
	T = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	c = c + 8
	g = g + -8
	d = (((((((d*e+T)*e+U)*e+V)*e+W)*e+X)*e+Y)*e+Z)*e + aa
	goto q
c:
	i = 0
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	ar = Fn5233(m, aq, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if G == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+76))
	h = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ai+h)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aj != E|-2147483648 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ak != l1 {
		goto d
	}
	r = 0
	if l1 == r {
		u = r
		goto f
	}
	s = q + 16
	t = l0
	H = l1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I != J {
		goto v
	}
	K = 1
	L = H + -1
	if L != 0 {
		s = s + K
		t = t + K
		H = L
		goto u
	}
	u = r
f:
	if u != 0 {
		goto d
	}
	N = f + h<<2
	O = N + 48
	m.StepsLeft = b - 1
	Fn5095(m, O)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(N+56))) = am
	*(*int64)(unsafe.Add(a, uint32(O))) = at
	goto c
r:
	switch g {
	default:
		E = d
	case 1:
		goto w
	case 2:
		p = c
		B = d
		goto g
	case 3:
		goto x
	case 4:
		n = c
		z = d
		goto h
	case 5:
		goto y
	case 6:
		k = c
		x = d
		goto i
	case 7:
		goto z
	}
A:
	goto s
j:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	E = D*33 + ah
	goto A
g:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	C = p + 1
	D = B*33 + ag
	goto j
k:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	B = A*33 + af
	goto g
h:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	A = z*33 + ae
	goto k
l:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	z = y*33 + ad
	goto h
i:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	y = x*33 + ac
	goto l
z:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	x = d*33 + ab
	goto i
w:
	C = c
	D = d
	goto j
x:
	o = c
	A = d
	goto k
y:
	l = c
	y = d
	goto l
e:
	if l3 == 0 {
		i = j
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if Q == 0 {
		i = j
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn5232(m, Q, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
d:
	P = h + 4
	if G<<2 != P {
		h = P
		goto t
	}
	goto e
v:
	u = I - J
	goto f
b:
	m.StepsLeft = b
	return 0
}
func Fn4902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, A, ad, B, C, D, o, p, q, ae, af, E, F, G, r int32
	var ag, ah, e, H, I, ai, J, K, L, s, t, u, aj, ak, N, O int32
	var P, v, Q, R, al, c, f, am, k, an, l, ao, n, ap, w, h int32
	var S, T, U, V, x, W, X, Y, y, Z, aa, aq, i, g, ar, j int32
	var as, ab, ac, at, au, av int32
	if l1 == 0 {
		c = l0
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+256))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d != ad {
		e = d
		H = z
		goto f
	}
	B = 16
	C = l0 + B
	D = A + B
	if C != D {
		goto g
	}
	r = 0
d:
	if r == 0 {
		R = l1
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = ah
	H = ag
f:
	I = *(*int32)(unsafe.Add(a, uint32(H)+260))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if e != ai {
		c = l0
		goto c
	}
	J = 16
	K = l0 + J
	L = I + J
	if K != L {
		goto i
	}
	v = 0
e:
	if v != 0 {
		c = l0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		c = l0
		goto c
	}
	R = Q
h:
	al = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = al
c:
	f = c + 16
	if f&3 == 0 {
		h = f
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if am != 0 {
		goto j
	}
	g = f - f
k:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == ar {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if g == ab {
		goto n
	}
	base.MemoryCopy(m, ac, f, g)
n:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+g))) = uint8(at)
	m.StepsLeft = b
	return j
g:
	o = C
	p = D
	q = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[111]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[111]))))
	if F == G {
		o = o + E
		p = p + E
		q = q + -1
		goto o
	}
	r = F - G
	goto d
p:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
i:
	s = K
	t = L
	u = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto r
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[111]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[111]))))
	if O == P {
		s = s + N
		t = t + N
		u = u + -1
		goto q
	}
	v = O - P
	goto e
r:
	v = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto e
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
s:
	m.StepsLeft = b
	return c
b:
	g = i - f
	goto k
a:
	S = h + -5
	T = h + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	x = T + U
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = x
		goto t
	}
	Y = V
	y = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aq != 0 {
		Y = aa
		y = y + Z
		goto u
	}
	i = aa
	goto b
j:
	k = c + 17
	if k&3 == 0 {
		h = k
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if an == 0 {
		i = k
		goto b
	}
	l = c + 18
	if l&3 == 0 {
		h = l
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ao == 0 {
		i = l
		goto b
	}
	n = c + 19
	if n&3 == 0 {
		h = n
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap == 0 {
		i = n
		goto b
	}
	w = c + 20
	if w&3 != 0 {
		i = w
		goto b
	}
	h = w
	goto a
m:
	m.StepsLeft = b
	return 0
}
func Fn4942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, L, e, i, u, v, N, w, O, P, Q, f, n, x, R int32
	var y, S, T, U, j, z, A, V, B, W, g, X, C, o, p, Y int32
	var D, Z, aa, q, E, k, ab, ac, F, h, r, s, ad, G, ae, af int32
	var t, H, ag, ah, I, ai, aj, J, ak, l, c int32
	d = 0
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if K != 64 {
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if L != 6 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+256))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if i != N {
		f = i
		n = u
		goto g
	}
	w = 16
	m.StepsLeft = b - 1
	O = Fn5150(m, e+w, i, v+w, i)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto l
	}
	g = 1
b:
	m.StepsLeft = b - 1
	Fn5020(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	switch g {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4940(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aj&64 != 0 {
		goto o
	}
	J = 262
p:
	l = J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	c = 1
a:
	m.StepsLeft = b
	return c
h:
	l = 6
	goto d
k:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487140, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(n)+260))
	R = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if f != R {
		j = f
		z = n
		goto i
	}
	y = 16
	m.StepsLeft = b - 1
	S = Fn5150(m, e+y, f, x+y, f)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto q
	}
	g = 2
	goto b
l:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Q
	n = P
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if j != V {
		goto j
	}
	B = 16
	m.StepsLeft = b - 1
	W = Fn5150(m, e+B, j, A+B, j)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto j
	}
	g = 3
	goto b
q:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = U
	z = T
	goto i
j:
	g = 0
	goto b
c:
	m.StepsLeft = b
	return 0
n:
	F = *(*int32)(unsafe.Add(a, _consts[120]))
	if F == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if h == 0 {
		c = d
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	if s == r {
		t = r
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ad&64 != 0 {
		t = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	if G != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	H = base.B2i32(ae != 0)
s:
	if H == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	l = 262
	goto d
m:
	C = *(*int32)(unsafe.Add(a, _consts[120]))
	if C == 0 {
		c = d
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[87]))
	if p == o {
		q = o
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if Y&64 != 0 {
		q = o
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	if D != 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = base.B2i32(Z != 0)
u:
	if E == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ab&64 != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	l = 262
	goto d
f:
	E = q
	goto u
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	q = base.B2i32(aa&2 == 0)
	goto f
e:
	H = t
	goto s
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	t = base.B2i32(af&2 == 0)
	goto e
o:
	J = 6
	goto p
}
func Fn4965(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, A, p, q, g, d, r, e, h, B, f, C, i, D, j int32
	var k, l, s, t, u, v, w, n, x, y, E, F, G, H, I, J int32
	var z int32
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		q = o
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn5286(m, l0+16, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	q = p
e:
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g < d {
		goto f
	}
	r = g
g:
	e = g
	h = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == e {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f = *(*int32)(unsafe.Add(a, uint32(B+h)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != q {
		goto a
	}
	if f == l0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != D {
		goto a
	}
	j = 0
	if i == j {
		n = j
		goto c
	}
	k = f + 16
	l = l0 + 16
	s = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t != u {
		goto k
	}
	v = 1
	w = s + -1
	if w != 0 {
		k = k + v
		l = l + v
		s = w
		goto j
	}
	n = j
c:
	if n == 0 {
		goto b
	}
a:
	e = e + 1
	h = h + 4
	goto h
f:
	r = d
	goto g
d:
	m.StepsLeft = b
	return z<<4 + 48
b:
	z = e
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d + 1
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	if d < x {
		goto l
	}
	y = x + 16
	*(*int32)(unsafe.Add(a, _consts[121])) = y
	E = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	F = Fn5417(m, E, y<<2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 != 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(J+d<<2))) = l0
	z = d
	goto d
k:
	n = t - u
	goto c
m:
	m.StepsLeft = b
	return 0
}
func Fn5115(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, l, n, f, h, o, p, y, i, z, A, g, q, j int32
	var r, s, B, k, e, d, C, t, u, D, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	if 9 < uint32(l0) {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[122])))
	v = x
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return v
a:
	l = c + 15
	if -1 < l0 {
		goto c
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(n)
	f = n - l0
	h = c + 14
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 10
	p = base.I32_div_u_s(f, o)
	y = f - p*o | 48
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(y)
	i = h + -1
	if 9 < uint32(f) {
		f = p
		h = i
		goto d
	}
	z = 45
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(z)
	k = i
e:
	e = l - k
	m.StepsLeft = a - 1
	d = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	t = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	u = d + 16
	if e == t {
		goto g
	}
	base.MemoryCopy(m, u, k, e)
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 534
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(u+e))) = uint8(D)
	v = d
	goto b
c:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(A)
	g = l0
	q = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q + -1
	r = 10
	s = base.I32_div_u_s(g, r)
	B = g - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(B)
	if 9 < uint32(g) {
		g = s
		q = j
		goto h
	}
	k = j
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn5127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, f, l, n, e, o, p, g, q, h, r, s, t, i, u int32
	var v, w, x, y, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	f = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch l + f {
	default:
	case 2:
		goto d
	case 3, 4:
		goto e
	case 5:
		goto f
	case 6, 8:
		c = f
		goto a
	case 7:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	c = j
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, i, l1, 19)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	c = 0 - (base.B2i32(w == -1) | base.B2i32(y != 0))
	goto a
c:
	c = 0
	goto a
f:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if o < 58 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = -1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	g = Fn5102(m, e+16, p, l1, l1, 1, 0, d+15)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	h = -1
	if g == 0 {
		c = h
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if r != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8505899, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	if t != 0 {
		c = h
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	e = n<<4&240 | o
	switch e + -68 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch e + -84 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = 2
	}
c:
	return d
b:
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
	goto c
a:
	j = 5
	goto d
f:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
h:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
e:
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto i
	case 1:
		d = f
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
j:
	h = base.I32_div_s(c, b)
	if c-h*b != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
	goto a
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, l, j, n, c, o, w, x, p, y, z, A, B, q, d int32
	var e, k, r, s, f, t, C, D, u, E, F, G, H, g, v int32
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch i + -2 {
	case 0:
		d = l1
		e = h
		goto b
	case 1:
		q = l1
		goto d
	default:
	}
	if i != 10 {
		c = l1
		o = i
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	switch n + -2 {
	case 0:
		d = j
		e = 0
		goto b
	case 1:
		q = j
		goto d
	default:
		c = j
		o = n
	}
i:
	if o != 8 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	p = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	y = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	A = Fn5140(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = c
	e = A
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch k + -2 {
	case 0:
		g = h
		goto c
	case 1:
		goto g
	default:
	}
	if k != 10 {
		f = l2
		t = k
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	switch s + -2 {
	case 0:
		g = h
		goto c
	case 1:
		goto g
	default:
	}
	f = r + 8
	t = s
j:
	if t != 8 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	u = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if u == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, d, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
h:
	m.StepsLeft = b - 1
	G = Fn5140(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
c:
	if e == g {
		goto k
	}
	v = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
f:
	m.StepsLeft = b
	return 0
d:
	d = q
	e = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	g = 1
	goto c
k:
	v = 2
	goto l
}
func Fn5204(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, q, r, s, t, u, e, v, w, g, c, x, y, z int32
	var h, A, B, i, C, D, j, k, l, f, n int32
	if l1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn5420(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	v = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = e - w<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(g+-8))) = -1
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&128 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	y = Fn5420(m, c<<5)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
f:
	k = 0
	l = k - c<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	f = c << 3
	n = j + f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	if f == k {
		goto g
	}
	base.MemoryFill(m, n+l<<2, int32(255), f)
g:
	m.StepsLeft = b
	return
d:
	if d != 8 {
		goto h
	}
	m.StepsLeft = b - 1
	r = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = r
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	t = Fn5415(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto b
e:
	if c != 8 {
		goto i
	}
	m.StepsLeft = b - 1
	h = Fn5402(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	B = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	i = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + i
	base.MemoryFill(m, h, int32(255), i)
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	C = Fn5415(m, c<<5)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
	goto f
}
func Fn5229(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, e, c, f, g, q, h, r, s, t, u, v, i, j int32
	var w, k, l, x, n, y, z int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(e)>>5)+e) < uint32(p) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 33554431 < uint32(c) {
		goto c
	}
	f = c << 6
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&128 == g {
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn5420(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g - c<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	j = i + c<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = w * 24
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, j, h, k)
f:
	l = h + q<<2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn5208(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215132
	n = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c << (uint(n) % 32)
	m.StepsLeft = b - 1
	Fn5345(m, n, 8558810, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	u = Fn5415(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = u
		goto e
	}
a:
	m.StepsLeft = b
	return
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, s, i, t, u, v, w, j, d, g, x, k, e int32
	var l, n, y, h, o, z, A, B, C, D, p, E int32
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q&4 == 0 {
		goto f
	}
	c = 0
	f = 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(r) <= uint32(c) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	i = s + f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn5242(m, l0, c, i+-8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = c + 1
	f = f + 16
	goto g
c:
	m.StepsLeft = a
	return
f:
	j = 0
	d = j
	g = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(x) <= uint32(g) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = k + d
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if l == 12 {
		goto i
	}
	if l != 0 {
		h = e
		goto e
	}
b:
	d = d + 24
	g = g + 1
	goto h
a:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(e+20)))
	if o == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	z = Fn5226(m, l0, o, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
k:
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if y == 0 {
		goto b
	}
	h = n
	goto e
j:
	B = *(*int32)(unsafe.Add(b, uint32(k+d+16)))
	m.StepsLeft = a - 1
	C = Fn5242(m, l0, B, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
	goto k
}
func Fn5268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, h, t, q, f, i, u, v, g, j, w, x, e, k, l int32
	var r, y, z, n, o, s, A, B, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(d) < uint32(c) {
		goto e
	}
	h = d
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = t & 4
	if q == 0 {
		goto g
	}
	f = d
	i = d<<4 | 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == f {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v != 0 {
		e = f
		goto b
	}
	f = f + 1
	i = i + 16
	goto h
e:
	h = c
	goto f
a:
	m.StepsLeft = a
	return -1
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if q == 0 {
		goto i
	}
	k = e
	l = e<<4 + 24
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+-1 == k {
		goto c
	}
	r = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+l))))
	if z == 0 {
		k = r
		l = l + 16
		goto j
	}
	p = r
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return 0
g:
	g = d
	j = d*24 + 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == g {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		e = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto k
c:
	p = c
	goto d
i:
	n = e
	o = e*24 + 32
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+-1 == n {
		goto c
	}
	s = n + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+o))))
	if B == 0 {
		n = s
		o = o + 24
		goto l
	}
	p = s
	goto d
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var i, c, j, p, n, f, k, q, r, g, l, s, t, h, u, o int32
	var e, v, w, x, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) < uint32(i) {
		goto c
	}
	j = c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = p & 4
	if n == 0 {
		goto e
	}
	f = c
	k = c<<4 | 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == f {
		d = 1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+k))))
	if r != 0 {
		h = f
		goto b
	}
	f = f + 1
	k = k + 16
	goto f
c:
	j = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return
b:
	if uint32(h) < uint32(i) {
		goto g
	}
	d = 1
	goto a
e:
	g = c
	l = c*24 + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == g {
		d = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l))))
	if t != 0 {
		h = g
		goto b
	}
	g = g + 1
	l = l + 24
	goto h
g:
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
j:
	d = 4
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = u + h*24
	e = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 == 0 {
		goto l
	}
	d = 6
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	d = 262
	goto a
}
func Fn5376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, f, s, k, l, g, n, o, p, d, h, t, u int32
	var q, r, v, w, x, y, z, A, B int32
	i = 8
	if uint32(i) < uint32(l1) {
		goto b
	}
	c = i
c:
	if 3072 < uint32(l1) {
		goto d
	}
	e = c + -1
	if 64 < uint32(l1) {
		goto e
	}
	f = int32(uint32(e) >> 3)
f:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = f << 2
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[123])))
	g = s + l
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(g) < uint32(n) {
		goto g
	}
	o = g
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = o
	p = l0 + k + 20
	d = *(*int32)(unsafe.Add(b, uint32(p)))
	if d == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(d+l+-4)))
	q = t ^ u
	r = 16711935
	if h != base.I32_rotr(q&r, int32(8))|base.I32_rotr(q, int32(24))&r {
		goto k
	}
j:
	*(*int32)(unsafe.Add(b, uint32(p))) = h
	m.StepsLeft = a
	return d
b:
	c = l1
	goto c
k:
	m.StepsLeft = a - 1
	Fn5368(m, 8501855)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 2093056 < uint32(l1) {
		goto l
	}
	m.StepsLeft = a - 1
	x = Fn5378(m, l0, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
e:
	j = base.I32_clz(e)
	f = int32(uint32(e)>>(uint(29-j)%32)) - j<<2 + 104
	goto f
g:
	o = n
	goto h
i:
	m.StepsLeft = a - 1
	v = Fn5377(m, l0, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	z = Fn5379(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
}
func Fn5416(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, g, s, d, t, h, e, u, i, j, k, f int32
	var l, v, w, n, x, y, z int32
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == o {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	g = l0 & 2097151
	if g != 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5380(m, c, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return
d:
	d = l0 & -2097152
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != c {
		goto f
	}
	h = int32(uint32(g) >> 12)
	e = *(*int32)(unsafe.Add(a, uint32(d|h<<2)+416))
	if !(-1 < e) {
		u = *(*int32)(unsafe.Add(a, uint32(c)+8))
		i = e << 2 & 124
		j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u - j
		k = c + i
		f = *(*int32)(unsafe.Add(a, uint32(k)+20))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		l = 16711935
		v = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(l0+j+-4))) = base.I32_rotr(f&l, int32(8)) | base.I32_rotr(f, int32(24))&l ^ v
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = l0
		m.StepsLeft = b
		return
	}
	if l0&4095 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = e & 1023
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w - n<<12
	m.StepsLeft = b - 1
	Fn5381(m, c, d, h, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5449(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, t, u, U, V, W, g, X, h, Y, v, i, Z, j, d int32
	var w, x, y, z, k, A, B, C, l, D, E, aa, e, f, n, F int32
	var o, ab, p, ac, G, ad, H, I, J, ae, K, L, af, N, q, O int32
	var r, ag, s, ah, P, ai, Q, R, S, aj, ak int32
	_ = U
	T = m.G0
	c = T - 1088
	m.G0 = c
	t = 1
	if uint32(t) < uint32(l2) {
		goto e
	}
	u = t
f:
	m.StepsLeft = b - 1
	U = Fn167(m, l1, u, 46, 69, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W != 0 {
		goto g
	}
	f = c - c
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		p = f
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = F + f
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(ab) {
		H = o
		I = n
		J = F
		goto j
	}
	p = o
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = p
	I = G
	J = ad
j:
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, I+J+16, c, f)
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = H
	if 9218868437227405311 < base.I64_reinterpret_f64(l1)&9223372036854775807 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	K = 46
	m.StepsLeft = b - 1
	L = Fn7212(m, c, K)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if af == K {
		goto l
	}
	N = 0
m:
	if N != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto n
	}
	s = 2
o:
	m.StepsLeft = b - 1
	Fn5447(m, l0, s)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = s
	S = ai
p:
	aj = 12334
	*(*uint16)(unsafe.Add(a, uint32(Q+S)+16)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = R
d:
	m.G0 = c + 1088
	m.StepsLeft = b
	return
e:
	u = l2
	goto f
c:
	m.StepsLeft = b
	return
b:
	f = e - c
	goto h
a:
	w = d + -5
	x = d + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	k = x + y
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = k
		goto q
	}
	C = z
	l = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 0 {
		C = E
		l = l + D
		goto r
	}
	e = E
	goto b
g:
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 0 {
		e = h
		goto b
	}
	v = 3
	i = c + v
	if i&v == 0 {
		d = i
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Z == 0 {
		e = i
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
	goto a
l:
	N = L
	goto m
n:
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = O + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(ag) {
		Q = q
		R = r
		S = O
		goto p
	}
	s = r
	goto o
}
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	b := m.M
	var a, c, g, o, p, q, r, h, s, i, j, t, k, u, l, d int32
	var v, e, n, w int32
	a = l0
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch c + -85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto c
	case 6, 7, 8, 12:
		goto d
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 33:
		d = a
		goto b
	case 27:
		goto e
	case 32:
		l = a
		goto f
	case 34:
		goto g
	default:
	}
	g = c + -154
	if uint32(g) <= 8 {
		goto h
	}
i:
	if c != 0 {
		d = a
		goto b
	}
	l = 0
f:
	m.StepsLeft = f
	return l
b:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[125]))))
	e = d + v
	if l1 == 0 {
		a = e
		goto a
	}
	if 55 < uint32((c+-29)&255) {
		a = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e+-1))))
	if uint32(n) < 192 {
		a = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(n&63)+uint32(_consts[126]))))
	a = e + w
	goto a
h:
	if int32(1)<<(uint(g)%32)&341 == 0 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + u
	goto b
d:
	j = 2
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((t+-15)&255) < uint32(j) {
		goto j
	}
	k = 0
k:
	d = a + k
	goto b
c:
	h = 2
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((s+-15)&255) < uint32(h) {
		goto l
	}
	i = 0
m:
	d = a + i
	goto b
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	a = a + q<<8 + r
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	a = a + o<<8 + p
	goto a
l:
	i = h
	goto m
j:
	k = j
	goto k
}
func Fn5517(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, e, i, j, f, g, k, l, n, o, p, q, r, s, h int32
	var t, u, v, w int32
	a = l0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d + -118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto c
	case 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto b
	case 10, 11, 12, 14:
		goto e
	case 21, 26:
		goto f
	case 36, 38, 40, 42, 44:
		goto g
	case 49:
		goto h
	case 51, 52:
		goto i
	default:
	}
	if 2 <= uint32(d+-4) {
		goto b
	}
i:
	if l1 == 0 {
		goto b
	}
c:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[125]))))
	a = a + w
	goto a
b:
	m.StepsLeft = c
	return a
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[125]))))
	a = a + u + v
	goto a
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if q != 149 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	h = a + r<<8 + s
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t != 121 {
		goto b
	}
	a = h + 3
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	a = a + o<<8 + p + 4
	goto a
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	a = a + l<<8 + n
	goto a
e:
	if l1 == 0 {
		goto b
	}
	e = a
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	f = e + i<<8 + j
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if g == 120 {
		e = f
		goto j
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[125]))))
	a = f + k
	goto a
}
func Fn5629(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, g, w, D, E, F, k, x, l, G, h, H, y, I, n, z int32
	var o, J, i, K, A, L, j, d, e int32
	var c, p, q, r, s, t, u, v, f, B, N, Q, C, O, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	P = m.G0
	g = P - 16
	m.G0 = g
	c = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c<<(uint(p)%64) | c&q<<(uint(r)%64) | (c&s<<(uint(t)%64) | c&u<<(uint(v)%64)) | (int64(uint64(c)>>(uint(v)%64))&u | int64(uint64(c)>>(uint(t)%64))&s | (int64(uint64(c)>>(uint(r)%64))&q | int64(uint64(c)>>(uint(p)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(g))) = f<<(uint(p)%64) | f&q<<(uint(r)%64) | (f&s<<(uint(t)%64) | f&u<<(uint(v)%64)) | (int64(uint64(f)>>(uint(v)%64))&u | int64(uint64(f)>>(uint(t)%64))&s | (int64(uint64(f)>>(uint(r)%64))&q | int64(uint64(f)>>(uint(p)%64))))
	w = 10316720
	D = 112
	E = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if uint32(E) < uint32(D) {
		F = D
	} else {
		F = 240
	}
	k = F - E
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	N = B + base.I64_extend_i32_u(k)<<3
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = N
	x = int32(uint32(base.I32_wrap_i64(B))>>3) & 127
	if uint64(B) <= uint64(N) {
	} else {
		Q = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = Q + 1
	}
	l = 128 - x
	if uint32(l) <= uint32(k) {
		G = l1 + 80
		if l == 0 {
		} else {
			base.MemoryCopy(m, G+x, w, l)
		}
		m.StepsLeft = b - 1
		Fn5628(m, l1, G)
		a = m.M
		b = m.StepsLeft
		h = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(h+127) < uint32(k) {
				m.StepsLeft = b - 1
				Fn5628(m, l1, w+h)
				a = m.M
				b = m.StepsLeft
				h = h + 128
				continue
			}
			break
			break
		}
		H = 0
		y = h
	} else {
		H = x
		y = 0
	}
	I = k - y
	if I == 0 {
	} else {
		base.MemoryCopy(m, l1+H+80, w+y, I)
	}
	n = 16
	C = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	O = C + base.I64_extend_i32_u(n)<<3
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = O
	z = int32(uint32(base.I32_wrap_i64(C))>>3) & 127
	if uint64(C) <= uint64(O) {
	} else {
		R = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R + 1
	}
	o = 128 - z
	if uint32(o) <= uint32(n) {
		J = l1 + 80
		if o == 0 {
		} else {
			base.MemoryCopy(m, J+z, g, o)
		}
		m.StepsLeft = b - 1
		Fn5628(m, l1, J)
		a = m.M
		b = m.StepsLeft
		i = o
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(i+127) < uint32(n) {
				m.StepsLeft = b - 1
				Fn5628(m, l1, g+i)
				a = m.M
				b = m.StepsLeft
				i = i + 128
				continue
			}
			break
			break
		}
		K = 0
		A = i
	} else {
		K = z
		A = 0
	}
	L = n - A
	if L == 0 {
	} else {
		base.MemoryCopy(m, l1+K+80, g+A, L)
	}
	j = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 48 == j {
			break
		}
		d = l0 + j
		e = l1 + j
		S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
		T = int64(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(T)
		U = *(*int64)(unsafe.Add(a, uint32(e)))
		V = int64(uint64(U) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(V)
		W = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(W)
		X = *(*int64)(unsafe.Add(a, uint32(e)))
		Y = int64(uint64(X) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(Y)
		Z = *(*int64)(unsafe.Add(a, uint32(e)))
		aa = int64(uint64(Z) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aa)
		ab = *(*int64)(unsafe.Add(a, uint32(e)))
		ac = int64(uint64(ab) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(ac)
		ad = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(ad)
		j = j + 8
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn5635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, g, w, D, E, F, k, x, l, G, h, H, y, I, n, z int32
	var o, J, i, K, A, L, j, d, e int32
	var c, p, q, r, s, t, u, v, f, B, N, Q, C, O, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	P = m.G0
	g = P - 16
	m.G0 = g
	c = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c<<(uint(p)%64) | c&q<<(uint(r)%64) | (c&s<<(uint(t)%64) | c&u<<(uint(v)%64)) | (int64(uint64(c)>>(uint(v)%64))&u | int64(uint64(c)>>(uint(t)%64))&s | (int64(uint64(c)>>(uint(r)%64))&q | int64(uint64(c)>>(uint(p)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(g))) = f<<(uint(p)%64) | f&q<<(uint(r)%64) | (f&s<<(uint(t)%64) | f&u<<(uint(v)%64)) | (int64(uint64(f)>>(uint(v)%64))&u | int64(uint64(f)>>(uint(t)%64))&s | (int64(uint64(f)>>(uint(r)%64))&q | int64(uint64(f)>>(uint(p)%64))))
	w = 10316720
	D = 112
	E = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if uint32(E) < uint32(D) {
		F = D
	} else {
		F = 240
	}
	k = F - E
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	N = B + base.I64_extend_i32_u(k)<<3
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = N
	x = int32(uint32(base.I32_wrap_i64(B))>>3) & 127
	if uint64(B) <= uint64(N) {
	} else {
		Q = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = Q + 1
	}
	l = 128 - x
	if uint32(l) <= uint32(k) {
		G = l1 + 80
		if l == 0 {
		} else {
			base.MemoryCopy(m, G+x, w, l)
		}
		m.StepsLeft = b - 1
		Fn5628(m, l1, G)
		a = m.M
		b = m.StepsLeft
		h = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(h+127) < uint32(k) {
				m.StepsLeft = b - 1
				Fn5628(m, l1, w+h)
				a = m.M
				b = m.StepsLeft
				h = h + 128
				continue
			}
			break
			break
		}
		H = 0
		y = h
	} else {
		H = x
		y = 0
	}
	I = k - y
	if I == 0 {
	} else {
		base.MemoryCopy(m, l1+H+80, w+y, I)
	}
	n = 16
	C = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	O = C + base.I64_extend_i32_u(n)<<3
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = O
	z = int32(uint32(base.I32_wrap_i64(C))>>3) & 127
	if uint64(C) <= uint64(O) {
	} else {
		R = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R + 1
	}
	o = 128 - z
	if uint32(o) <= uint32(n) {
		J = l1 + 80
		if o == 0 {
		} else {
			base.MemoryCopy(m, J+z, g, o)
		}
		m.StepsLeft = b - 1
		Fn5628(m, l1, J)
		a = m.M
		b = m.StepsLeft
		i = o
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(i+127) < uint32(n) {
				m.StepsLeft = b - 1
				Fn5628(m, l1, g+i)
				a = m.M
				b = m.StepsLeft
				i = i + 128
				continue
			}
			break
			break
		}
		K = 0
		A = i
	} else {
		K = z
		A = 0
	}
	L = n - A
	if L == 0 {
	} else {
		base.MemoryCopy(m, l1+K+80, g+A, L)
	}
	j = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 64 == j {
			break
		}
		d = l0 + j
		e = l1 + j
		S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
		T = int64(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(T)
		U = *(*int64)(unsafe.Add(a, uint32(e)))
		V = int64(uint64(U) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(V)
		W = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(W)
		X = *(*int64)(unsafe.Add(a, uint32(e)))
		Y = int64(uint64(X) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(Y)
		Z = *(*int64)(unsafe.Add(a, uint32(e)))
		aa = int64(uint64(Z) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aa)
		ab = *(*int64)(unsafe.Add(a, uint32(e)))
		ac = int64(uint64(ab) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(ac)
		ad = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(ad)
		j = j + 8
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, D, q, r, c, g, d, s, j, t, u, v, h, k, l int32
	var e, w, n, f, x, y, z, A, B, C, o int32
	p = l2 << 3
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(p) <= uint32(i^-1) {
		r = i
	} else {
		D = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		q = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+64)) = D + q
		r = i + q
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = r + p
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + c
	if 31 < uint32(g) {
		d = g & 31
		if c != 0 {
			s = l0 + 73
			j = 32 - c
			if j == 0 {
			} else {
				base.MemoryCopy(m, s+c, l1, j)
			}
			t = j
			u = 0
			v = s
		} else {
			t = 0
			u = 1
			v = 0
		}
		k = t
		e = u
		n = v
		h = k
		l = e
		w = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			switch l {
			case 0:
				f = -32
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f == 0 {
						break
					}
					x = *(*int32)(unsafe.Add(b, uint32(w+f+32)))
					y = 16711935
					*(*int32)(unsafe.Add(b, uint32(l0+f+64))) = base.I32_rotr(x&y, int32(8)) | base.I32_rotr(x, int32(24))&y
					f = f + 4
					continue
					break
				}
				m.StepsLeft = a - 1
				Fn5704(m, l0)
				b = m.M
				a = m.StepsLeft
				z = 32
				m.StepsLeft = a - 1
				Fn7205(m, l0+z, z)
				b = m.M
				a = m.StepsLeft
				e = 1
				l = e
				continue
			default:
			}
			A = h + 32
			if uint32(l2) < uint32(A) {
				break
			}
			k = A
			e = 0
			n = l1 + h
			h = k
			l = e
			w = n
			continue
			break
		}
		B = l0 + 73
		if d == 0 {
		} else {
			base.MemoryCopy(m, B, l1+h, d)
		}
		C = 32 - d
		if C == 0 {
		} else {
			base.MemoryFill(m, B+d, int32(0), C)
		}
		o = d
	} else {
		if l2 == 0 {
			o = g
		} else {
			base.MemoryCopy(m, l0+c+73, l1, l2)
			o = g
		}
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(o)
	m.StepsLeft = a
	return
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, j, J, t, u, d, g, e, v, k, w, x, y, h, l, n int32
	var f, z, o, K, i, c, p, A, B, C, L, q, D, E, F, G int32
	var H, I, r int32
	s = l2 << 3
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if uint32(s) <= uint32(j^-1) {
		u = j
	} else {
		J = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		t = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = J + t
		u = j + t
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = u + s
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + d
	if 31 < uint32(g) {
		e = g & 31
		if d != 0 {
			v = l0 + 73
			k = 32 - d
			if k == 0 {
			} else {
				base.MemoryCopy(m, v+d, l1, k)
			}
			w = k
			x = 0
			y = v
		} else {
			w = 0
			x = 1
			y = 0
		}
		l = w
		f = x
		o = y
		h = l
		n = f
		z = o
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			switch n {
			case 0:
				K = m.G0
				i = K - 32
				m.G0 = i
				c = -32
				p = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if c == 0 {
						break
					}
					A = 32
					B = *(*int32)(unsafe.Add(b, uint32(z+c+A)))
					*(*int32)(unsafe.Add(b, uint32(i+c+A))) = B
					C = l0 + c + 64
					L = *(*int32)(unsafe.Add(b, uint32(C)))
					q = L + p
					D = B + q
					*(*int32)(unsafe.Add(b, uint32(C))) = D
					if q != 0 {
						E = 0
					} else {
						E = p
					}
					if uint32(D) < uint32(q) {
						F = 1
					} else {
						F = E
					}
					c = c + 4
					p = F
					continue
					break
				}
				m.StepsLeft = a - 1
				Fn5711(m, l0, i)
				b = m.M
				a = m.StepsLeft
				m.G0 = i + 32
				f = 1
				n = f
				continue
			default:
			}
			G = h + 32
			if uint32(l2) < uint32(G) {
				break
			}
			l = G
			f = 0
			o = l1 + h
			h = l
			n = f
			z = o
			continue
			break
		}
		H = l0 + 73
		if e == 0 {
		} else {
			base.MemoryCopy(m, H, l1+h, e)
		}
		I = 32 - e
		if I == 0 {
		} else {
			base.MemoryFill(m, H+e, int32(0), I)
		}
		r = e
	} else {
		if l2 == 0 {
			r = g
		} else {
			base.MemoryCopy(m, l0+d+73, l1, l2)
			r = g
		}
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(r)
	m.StepsLeft = a
	return
}
func Fn5759(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, r, s, t, u, v, j, d, w, k, e, f, g, h, c, i int32
	var x, l, n, o, p, y int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		j = v + 374761393
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		j = base.I32_rotl(r, int32(7)) + base.I32_rotl(s, int32(1)) + base.I32_rotl(t, int32(12)) + base.I32_rotl(u, int32(18))
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = l1 + 24
	e = k
	f = w + j
	g = d & 15
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 3 < uint32(g) {
			y = *(*int32)(unsafe.Add(a, uint32(e)))
			e = e + 4
			f = base.I32_rotl(y*-1028477379+f, int32(17)) * 668265263
			g = g + -4
			continue
		}
		break
		break
	}
	h = k + d&12
	c = f
	i = d & 3
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == 0 {
			break
		}
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		h = h + 1
		c = base.I32_rotl(x*374761393+c, int32(11)) * -1640531535
		i = i + -1
		continue
		break
	}
	l = (int32(uint32(c)>>15) ^ c) * -2048144777
	n = (int32(uint32(l)>>13) ^ l) * -1028477379
	o = int32(uint32(n)>>16) ^ n
	p = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	m.StepsLeft = b
	return
}
func Fn5775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, n, d, o, f, I, k, e, g, J, K, p, L, N, O, l int32
	var P, Q, i, h, q, r, s, t, u, R int32
	var v, S, j, T, U, w, x, V, W, y, X, z, Y, Z, aa, c int64
	var A, B, C, D, E, F, G int64
	H = m.G0
	n = 64
	d = H - n
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if o != 0 {
		f = o
	} else {
		f = l1 + n
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if uint64(v) < 241 {
		t = l1 + 256
		u = base.I32_wrap_i64(v)
		R = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if R == 0 {
			m.StepsLeft = b - 1
			aa = Fn5778(m, t, u, 0, f)
			a = m.M
			b = m.StepsLeft
			c = aa
		} else {
			Y = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			m.StepsLeft = b - 1
			Z = Fn5778(m, t, u, Y, 10372544)
			a = m.M
			b = m.StepsLeft
			c = Z
		}
	} else {
		I = m.G0
		k = 64
		e = I - k
		m.G0 = e
		base.MemoryCopy(m, d, l1, k)
		g = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(g) < uint32(k) {
			l = 64 - g
			if l == 0 {
			} else {
				base.MemoryCopy(m, e, l1+g+448, l)
			}
			if g == 0 {
			} else {
				base.MemoryCopy(m, e+l, l1+256, g)
			}
			P = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn5792(m, d, e, f+P+-7)
			a = m.M
			b = m.StepsLeft
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(e))) = J
			K = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			p = l1 + 256
			L = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn5789(m, d, e, K, p, int32(uint32(g+-1)>>6), f, L)
			a = m.M
			b = m.StepsLeft
			N = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			O = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn5792(m, d, p+N+-64, f+O+-7)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = e + 64
		S = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		Q = m.G0
		i = Q - 16
		m.G0 = i
		j = S * -7046029288634856825
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h == 64 {
				break
			}
			q = f + 11 + h
			r = 8
			T = *(*int64)(unsafe.Add(a, uint32(q+r)))
			s = d + h
			U = *(*int64)(unsafe.Add(a, uint32(s+r)))
			w = T ^ U
			x = 0
			V = *(*int64)(unsafe.Add(a, uint32(q)))
			W = *(*int64)(unsafe.Add(a, uint32(s)))
			y = V ^ W
			m.StepsLeft = b - 1
			Fn7264(m, i, w, x, y, x)
			a = m.M
			b = m.StepsLeft
			X = *(*int64)(unsafe.Add(a, uint32(i)+8))
			j = w*y ^ X + j
			h = h + 16
			continue
			break
		}
		m.G0 = i + 16
		z = (int64(uint64(j)>>37) ^ j) * 1609587791953885689
		c = int64(uint64(z)>>32) ^ z
	}
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = c<<(uint(A)%64) | c&B<<(uint(C)%64) | (c&D<<(uint(E)%64) | c&F<<(uint(G)%64)) | (int64(uint64(c)>>(uint(G)%64))&F | int64(uint64(c)>>(uint(E)%64))&D | (int64(uint64(c)>>(uint(C)%64))&B | int64(uint64(c)>>(uint(A)%64))))
	m.G0 = d + 64
	m.StepsLeft = b
	return
}
func Fn5806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, n, o, v, w, x, e, f, i, y, z, A, B, C, p int32
	var q, D, r, s, E, F, G, c, j, H, I, k, J, K, L, N int32
	var g, h, l, O, P, Q, R, S, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	o = 2
	v = int32(uint32(n) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	x = w<<3&56 | n<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(x)
	e = d + 8
	f = l1 + 32
	i = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		A = int32(uint32(z) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(A)
		B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(B)
		C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(C)
		p = 4
		e = e + p
		f = f + p
		i = i + -1
		goto c
	}
	q = 118
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(uint32(D)>>3) & 127
	if uint32(r) < uint32(q) {
		goto d
	}
	s = 246
e:
	m.StepsLeft = b - 1
	Fn5797(m, l1, 10374768, s-r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5797(m, l1, d+6, 10)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = 15
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = G + c&j
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + int32(uint32(c)>>27)
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = 31
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I + int32(uint32(c)>>4)&k
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J + int32(uint32(c)>>9)&j
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = K + int32(uint32(c)>>13)&k
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L + int32(uint32(c)>>18)&j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N + int32(uint32(c)>>22)&k
	g = l0
	h = l1
	l = 7
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(S)
	t = 4
	g = g + t
	h = h + t
	l = l + -1
	goto f
d:
	s = q
	goto e
a:
	m.StepsLeft = b
	return
b:
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = d + 16
	m.StepsLeft = b
	return
	goto b
}
func Fn5960(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, h, q, I, J, r, K, s, L, N, O, c, P, i int32
	var Q, j, R, t, k, S, n, d, u, v, w, x, o, y, z, A int32
	var p, B, C, T, f, e, g, U, D, E, V, W, l, X, Y int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(H+-16)))
	if h != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	if q == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	J = *(*int32)(unsafe.Add(a, _consts[127]))
	if I == J {
		goto d
	}
h:
	r = 0
	m.StepsLeft = b - 1
	Fn5351(m, r, 8408976, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L != 1 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+7)))
	if N&4 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	if c&3 == 0 {
		d = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if P != 0 {
		goto i
	}
	e = c - c
j:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if e == D {
		goto k
	}
	base.MemoryCopy(m, E, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(E+e))) = uint8(V)
	m.StepsLeft = b
	return
e:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if X&64 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
b:
	e = f - c
	goto j
a:
	u = d + -5
	v = d + -4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto m
	}
	A = x
	p = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T != 0 {
		A = C
		p = p + B
		goto n
	}
	f = C
	goto b
i:
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		f = j
		goto b
	}
	t = 3
	k = c + t
	if k&t == 0 {
		d = k
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		f = k
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto d
}
func Fn6010(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, e, i, t, u, j, v, w, x, k, f, y, g, l int32
	var n, z, h, c, d, A, o, p, B, C int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(s+-16)))
	if e != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	if t == u {
		goto b
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&12582912 == 4194304 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		x = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = x
		m.StepsLeft = b
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = k + 16
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = y
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto h
	}
	h = 0
i:
	if h == 0 {
		goto j
	}
	c = h - f
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c == o {
		goto k
	}
	base.MemoryCopy(m, p, f, c)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(B)
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto b
c:
	h = n
	goto i
h:
	l = g + -1
	n = l + f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != 92 {
		g = l
		goto g
	}
	goto c
	goto c
}
func Fn6011(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, g, i, u, v, j, w, c, x, k, l, h, n, o int32
	var y, f, d, e, z, p, q, A, B, C int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	if u == v {
		goto b
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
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
b:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&12582912 == 4194304 {
		goto c
	}
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	f = 0
i:
	if f == 0 {
		goto c
	}
	d = l + k + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d == p {
		goto j
	}
	base.MemoryCopy(m, q, f+1, d)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(A)
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
l:
	f = o
	goto i
h:
	n = h + -1
	o = n + k
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y != 92 {
		h = n
		goto g
	}
	goto l
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
}
func Fn6066(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, g, h, p, E, F, q, G, r, d, s, H int32
	var I, i, j, J, t, k, u, e, f, K, v, L, N, w, l, x int32
	var n, o, y, O, P, Q, z, R, S, T, U, V int32
	_ = H
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	C = Fn3462(m, B, 8523688, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	if h != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if E == F {
		goto a
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	r = h + 84
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		i = s
		goto j
	}
	m.StepsLeft = b - 1
	H = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = I
j:
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(J|i)<<2)))
	if t == -1 {
		goto d
	}
	k = j + t
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == d {
		n = k
		goto e
	}
	e = k
	f = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != i {
		goto c
	}
	if f == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != L {
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn7207(m, f+16, d+16, v)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		n = e
		goto e
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto d
	}
	l = j + w
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != d {
		e = l
		f = x
		goto k
	}
	n = l
e:
	o = n
l:
	if o == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if O&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g+-24))))
	if Q == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, R, 2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
d:
	o = 0
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn6077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, d, g, p, q, h, r, s, i, t, u, v int32
	var w, x, j, y, z, f, A, B, C, k, D int32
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
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	if d != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[127]))
	if p == q {
		goto a
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&268435539 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if i != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(i)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t&1 | 2
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e+-24))))
	if u == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
f:
	m.StepsLeft = b - 1
	y = Fn3473(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto i
	}
	k = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	j = 3
	goto h
i:
	k = 3
	goto j
}
func Fn6096(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, n, E, F, o, G, p, H, q, I, i, j, J, r, e int32
	var K, s, t, k, l, u, v, L, N, w, f, x, g, y, O, d int32
	var P, Q, R, S, T, U, V, h, W, X, z, A, B, C, Y int32
	_ = Q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(D+-16)))
	if c != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if n == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if E == F {
		goto b
	}
f:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	p = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == p {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	i = 0
	z = i
	A = i
	B = p
	C = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, B, z, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
g:
	j = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 8 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if e == c {
		d = r
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if s != 0 {
		goto k
	}
	y = 0
l:
	if y == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	d = O
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < P {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn118(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S < 0 {
		goto b
	}
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if T&64 == 0 {
		h = d
		goto n
	}
	m.StepsLeft = b - 1
	U = Fn108(m, d)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
n:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 1
	A = X + 16
	B = 3
	C = j
	goto h
a:
	y = g
	goto l
j:
	w = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(f == c)
	if f == c {
		g = x
		goto a
	}
	if f != 0 {
		w = f
		goto o
	}
	g = x
	goto a
k:
	t = s + 1
	k = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + -1
	u = 0
	v = base.B2i32(l != u)
	if l == u {
		g = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+284))
	N = *(*int32)(unsafe.Add(a, uint32(L+k)))
	if N != c {
		t = l
		k = k + 4
		goto p
	}
	g = v
	goto a
}
func Fn6097(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, n, E, F, o, G, p, H, q, I, i, j, J, r, e int32
	var K, s, t, k, l, u, v, L, N, w, f, x, g, y, O, d int32
	var P, Q, R, S, T, U, V, h, W, X, z, A, B, C, Y int32
	_ = Q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(D+-16)))
	if c != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if n == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if E == F {
		goto b
	}
f:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	p = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == p {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	i = 0
	z = i
	A = i
	B = p
	C = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, B, z, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
g:
	j = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 8 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if e == c {
		d = r
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if s != 0 {
		goto k
	}
	y = 0
l:
	if y == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	d = O
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < P {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn117(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S < 0 {
		goto b
	}
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if T&64 == 0 {
		h = d
		goto n
	}
	m.StepsLeft = b - 1
	U = Fn108(m, d)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
n:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 1
	A = X + 16
	B = 3
	C = j
	goto h
a:
	y = g
	goto l
j:
	w = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(f == c)
	if f == c {
		g = x
		goto a
	}
	if f != 0 {
		w = f
		goto o
	}
	g = x
	goto a
k:
	t = s + 1
	k = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + -1
	u = 0
	v = base.B2i32(l != u)
	if l == u {
		g = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+284))
	N = *(*int32)(unsafe.Add(a, uint32(L+k)))
	if N != c {
		t = l
		k = k + 4
		goto p
	}
	g = v
	goto a
}
func Fn6101(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, c, g, p, q, h, r, s, t, u, i, e int32
	var f, v, w, j, x, y, z, A, B, C, D, E, F, G int32
	_ = F
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(o+-16)))
	if c != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[127]))
	if p == q {
		goto b
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	i = 0
	e = i
	f = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(v) <= uint32(f) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+288))
	j = w + e
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	m.StepsLeft = b - 1
	z = Fn4835(m, x, y, 6)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5906(m, z, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+288))
	E = *(*int32)(unsafe.Add(a, uint32(D+e)))
	m.StepsLeft = b - 1
	F = Fn5226(m, C, E, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = e + 8
	f = f + 1
	goto f
}
func Fn6112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, h, i, u, v, j, w, c, k, l, g, n, o, x int32
	var f, d, e, y, p, q, z, A, B int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	if u == v {
		goto b
	}
e:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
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
b:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto i
	}
	d = l + k + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d == p {
		goto j
	}
	base.MemoryCopy(m, q, f+1, d)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(z)
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
l:
	f = o
	goto h
g:
	n = g + -1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		g = n
		goto f
	}
	goto l
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
}
func Fn6174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, J, r, K, s, i, L, N, j, O, P, Q, R int32
	var S, t, d, T, k, U, l, V, u, n, W, o, e, v, w, x int32
	var y, p, z, A, B, q, C, D, X, g, f, h, Y, E, F, Z int32
	_ = R
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	I = Fn3462(m, H, 8435482, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s = 11249468
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i != 0 {
		goto f
	}
	j = 0
g:
	if j != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	R = Fn3405(m, Q, P, 8399564, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d&3 == 0 {
		e = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T != 0 {
		goto i
	}
	f = d - d
j:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	F = h + 16
	if f == E {
		goto k
	}
	base.MemoryCopy(m, F, d, f)
k:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(r+-16))) = j
	*(*int64)(unsafe.Add(a, uint32(r+-12))) = 0
	goto d
l:
	j = i + 8
	goto g
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	N = Fn7213(m, L, K)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		s = i
		goto e
	}
	goto l
b:
	f = g - d
	goto j
a:
	v = e + -5
	w = e + -4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	y = v + x
	p = w + x
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = p
		goto m
	}
	B = y
	q = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X != 0 {
		B = D
		q = q + C
		goto n
	}
	g = D
	goto b
i:
	k = d + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U == 0 {
		g = k
		goto b
	}
	l = d + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if V == 0 {
		g = l
		goto b
	}
	u = 3
	n = d + u
	if n&u == 0 {
		e = n
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W == 0 {
		g = n
		goto b
	}
	o = d + 4
	if o&3 != 0 {
		g = o
		goto b
	}
	e = o
	goto a
}
func Fn6183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, V, W, D, X, Y, Z, aa, ab, ac, ad, ae, af, l, n int32
	var d, t, u, E, ag, v, o, F, h, w, G, H, e, x, y, z int32
	var I, ah, A, p, J, i, B, K, L, g, ai, j, C, q, N, O int32
	var P, Q, R, S, T, k, r, s, aj, ak, al, am, an, f, ao, ap int32
	var aq int32
	var ar, as int64
	_ = aa
	U = m.G0
	c = U - 128
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D+-24))))
	if X == 10 {
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	aa = Fn3385(m, Z, 8409526, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if ac != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn1122(m, 11255445, 16, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	af = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(af)
e:
	l = c + 4
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l))) = -1167088121787636991
	n = 4
	d = c + n
	t = D + -32
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = u + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag + base.B2i32(uint32(E) < uint32(u)) + 0
	v = int32(uint32(u)>>3) & 63
	o = 64 - v
	if uint32(o) <= uint32(n) {
		goto f
	}
	w = 0
	G = v
g:
	H = n - w
	if H == 0 {
		goto h
	}
	base.MemoryCopy(m, d+G+28, t+w, H)
h:
	e = c + 4
	x = 11255445
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = z + 128
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah + base.B2i32(uint32(I) < uint32(z)) + 0
	A = int32(uint32(z)>>3) & 63
	p = 64 - A
	if uint32(p) <= uint32(y) {
		goto i
	}
	B = 0
	K = A
j:
	L = y - B
	if L == 0 {
		goto k
	}
	base.MemoryCopy(m, e+K+28, x+B, L)
k:
	g = c + 4
	ai = m.G0
	j = ai - 16
	m.G0 = j
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = 16711935
	N = 8
	O = 24
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = base.I32_rotr(C&q, N) | base.I32_rotr(C, O)&q
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = base.I32_rotr(P&q, N) | base.I32_rotr(P, O)&q
	Q = 56
	R = int32(uint32(C)>>3) & 63
	if uint32(R) < uint32(Q) {
		goto l
	}
	S = 120
m:
	m.StepsLeft = b - 1
	Fn1138(m, g, 9193888, S-R)
	a = m.M
	b = m.StepsLeft
	T = 8
	m.StepsLeft = b - 1
	Fn1138(m, g, j+T, T)
	a = m.M
	b = m.StepsLeft
	k = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 20 {
		goto o
	}
	r = c + 96 + k
	s = g + k
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	am = int32(uint32(al) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r+2))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(an)
	k = k + 4
	goto n
f:
	F = c + 32
	if o == 0 {
		goto p
	}
	base.MemoryCopy(m, F+v, t, o)
p:
	m.StepsLeft = b - 1
	Fn1141(m, d, F)
	a = m.M
	b = m.StepsLeft
	h = o
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(h+63) < uint32(n)) {
		w = h
		G = 0
		goto g
	}
	m.StepsLeft = b - 1
	Fn1141(m, d, t+h)
	a = m.M
	b = m.StepsLeft
	h = h + 64
	goto q
i:
	J = c + 32
	if p == 0 {
		goto r
	}
	base.MemoryCopy(m, J+A, x, p)
r:
	m.StepsLeft = b - 1
	Fn1141(m, e, J)
	a = m.M
	b = m.StepsLeft
	i = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(i+63) < uint32(y)) {
		B = i
		K = 0
		goto j
	}
	m.StepsLeft = b - 1
	Fn1141(m, e, x+i)
	a = m.M
	b = m.StepsLeft
	i = i + 64
	goto s
t:
	m.StepsLeft = b - 1
	f = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ar = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = as
	aq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aq
	goto b
l:
	S = Q
	goto m
o:
	m.StepsLeft = b - 1
	Fn7205(m, g, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 16
	goto t
}
func Fn6203(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, F, u, G, d, e, H, c, I, f, J, g, K, v, w, j int32
	var k, x, y, L, N, z, h, A, i, B, O, l, C, P, n, o int32
	var p, q, r, Q, D, E, R, S, s, T, U int32
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F == t {
		goto e
	}
	u = 1
	m.StepsLeft = b - 1
	Fn3420(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = 0
	n = d
	o = t
	p = d
	q = d
	r = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, r, p, n, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	D = f + -32
	E = f + -12
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if R == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5095(m, D)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f+-8))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(f+-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	m.StepsLeft = b
	return
e:
	e = l0 + 48
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[129]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 8 {
		l = c
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g == c {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if v != 0 {
		goto i
	}
	B = 0
j:
	if B != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[129]))
	l = O
g:
	C = 1
	if l != 0 {
		goto k
	}
	n = 18
	o = 9
	p = H
	q = e
	r = C
	goto d
b:
	m.StepsLeft = b
	return
a:
	B = i
	goto j
h:
	z = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == c)
	if h == c {
		i = A
		goto a
	}
	if h != 0 {
		z = h
		goto l
	}
	i = A
	goto a
i:
	w = v + 1
	j = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w + -1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+284))
	N = *(*int32)(unsafe.Add(a, uint32(L+j)))
	if N != c {
		w = k
		j = j + 4
		goto m
	}
	i = y
	goto a
k:
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 0
	o = 3
	p = P + 16
	q = e
	r = C
	goto d
}
func Fn6212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, h, i, u, v, j, w, c, k, l, g, n, o, x int32
	var f, d, e, y, p, q, z, A, B int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	if u == v {
		goto b
	}
e:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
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
b:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto i
	}
	d = f - k ^ -1 + l
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d == p {
		goto j
	}
	base.MemoryCopy(m, q, f+1, d)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(z)
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
l:
	f = o
	goto h
g:
	n = g + -1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		g = n
		goto f
	}
	goto l
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
}
func Fn6224(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, l, n, e, g, o, h, p, q, r, s, d, i, t int32
	var j, u, v, w, x, y int32
	f = l0 + -16
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	switch k + -1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	m.StepsLeft = a - 1
	Fn5095(m, l0+-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn5416(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn6115(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn5956(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if n&1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	h = o + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = h
	if h != 0 {
		goto d
	}
	if g&128 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
d:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn5955(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6250(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, d, u, e, k, v, w, f, l, x, y, r, n, s, z int32
	var A, t, g, B, h, o, C, D, i, p, E, F, j, G, H int32
	_ = G
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(q) < uint32(c) {
		goto e
	}
	d = q
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if u&4 == 0 {
		goto g
	}
	e = c
	k = c<<4 | 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		n = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v+k))))
	if w != 0 {
		r = e
		goto c
	}
	e = e + 1
	k = k + 16
	goto h
i:
	m.StepsLeft = a - 1
	s = Fn5217(m, l0, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = s
	A = *(*int32)(unsafe.Add(b, _consts[130]))
	t = 4
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if B&t == 0 {
		goto j
	}
	h = 0
	o = 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == h {
		j = g
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+o))))
	if D == 0 {
		goto l
	}
	j = h
b:
	*(*int32)(unsafe.Add(b, uint32(A+s*12+t))) = j
	m.StepsLeft = a - 1
	G = Fn6251(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	m.StepsLeft = a
	return
e:
	d = c
	goto f
a:
	goto i
c:
	n = r
	goto a
g:
	f = c
	l = c*24 + 8
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == f {
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x+l))))
	if y != 0 {
		r = f
		goto c
	}
	f = f + 1
	l = l + 24
	goto m
d:
	m.StepsLeft = a
	return
j:
	i = 0
	p = 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == i {
		j = g
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+p))))
	if F == 0 {
		goto o
	}
	j = i
	goto b
l:
	h = h + 1
	o = o + 16
	goto k
o:
	i = i + 1
	p = p + 24
	goto n
}
func Fn6251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ap, i, o, Y, aq, ar, Z, aa, as, at, ab, au, j, A, ac, B int32
	var c, C, av, ad, p, D, aw, ax, q, E, ay, az, r, aA, ae, af int32
	var aB, F, G, d, H, aC, ag, s, I, aD, aE, t, J, aF, aG, u int32
	var ah, k, aH, aI, aJ, ai, aK, aL, l, e, K, aM, aj, v, L, aN int32
	var aO, w, N, aP, aQ, n, aR, O, aS, aT, ak, P, al, f, g, Q int32
	var aU, am, x, R, aV, aW, y, S, aX, aY, h, T, U, an, aZ, a0 int32
	var V, W, ao, a1, a2, X, z int32
	_ = aR
	ap = m.G0
	i = ap - 16
	m.G0 = i
	o = l0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(o)+24))
	if Y&33554432 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(b, uint32(o)))
	o = aq + -64
	goto t
a:
	m.G0 = i + 16
	m.StepsLeft = a
	return z
h:
	z = -1
	goto a
v:
	if Z == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if aa != -1 {
		ab = aa
		goto w
	}
	m.StepsLeft = a - 1
	Fn6250(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ab = at
w:
	au = *(*int32)(unsafe.Add(b, _consts[130]))
	j = au + ab*12 + 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 0
	ac = i + 8
	B = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(c) < uint32(B) {
		goto z
	}
	C = c
A:
	av = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	ad = av & 4
	if ad == 0 {
		goto B
	}
	p = c
	D = c<<4 | 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == p {
		goto b
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw+D))))
	if ax != 0 {
		r = p
		goto i
	}
	p = p + 1
	D = D + 16
	goto C
u:
	if Y&16777216 != 0 {
		Z = 1
		goto D
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(o)+8)))
	Z = base.B2i32(ar == 8)
D:
	goto v
x:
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
		goto E
	}
	H = d
F:
	aC = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	ag = aC & 4
	if ag == 0 {
		goto G
	}
	s = d
	I = d<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == s {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+I))))
	if aE != 0 {
		u = s
		goto j
	}
	s = s + 1
	I = I + 16
	goto H
z:
	C = B
	goto A
b:
	F = 3
	goto c
i:
	if uint32(B) <= uint32(r) {
		goto b
	}
	if ad == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(ac))) = r
J:
	F = 2
	goto c
B:
	q = c
	E = c*24 + 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == q {
		goto b
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay+E))))
	if az != 0 {
		r = q
		goto i
	}
	q = q + 1
	E = E + 24
	goto K
I:
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ae = aA + r*24
	af = *(*int32)(unsafe.Add(b, uint32(ae)+20))
	if af != 0 {
		*(*int32)(unsafe.Add(b, uint32(i+12))) = af
		F = 1
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(ae)+16))
	*(*int32)(unsafe.Add(b, uint32(ac))) = aB
	goto J
k:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(l) {
		goto L
	}
	K = e
M:
	aM = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aj = aM & 4
	if aj != 0 {
		goto N
	}
	v = e
	L = e*24 + 8
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == v {
		goto l
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN+L))))
	if aO != 0 {
		n = v
		goto m
	}
	v = v + 1
	L = L + 24
	goto O
e:
	ai = *(*int32)(unsafe.Add(b, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(b, uint32(ai)+12))
	if aK == 0 {
		z = A
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+16)))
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
E:
	H = G
	goto F
d:
	k = 0
	goto f
j:
	if uint32(G) <= uint32(u) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if ag == 0 {
		goto P
	}
	k = ah + u<<4
	goto f
G:
	t = d
	J = d*24 + 8
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == t {
		goto d
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+J))))
	if aG != 0 {
		u = t
		goto j
	}
	t = t + 1
	J = J + 24
	goto Q
P:
	k = ah + u*24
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
	Q = g
S:
	aU = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	am = aU & 4
	if am == 0 {
		goto T
	}
	x = g
	R = g<<4 | 8
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == x {
		goto g
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV+R))))
	if aW != 0 {
		h = x
		goto o
	}
	x = x + 1
	R = R + 16
	goto U
L:
	K = l
	goto M
l:
	al = 3
	goto n
m:
	aR = base.B2i32(uint32(l) <= uint32(n))
	if uint32(l) <= uint32(n) {
		goto V
	}
	O = 2
W:
	if aj != 0 {
		P = O
		goto p
	}
	if uint32(l) <= uint32(n) {
		P = O
		goto p
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(b, uint32(aS+n*24)+20))
	if aT != 0 {
		goto X
	}
	ak = 2
Y:
	P = ak
p:
	al = P
	goto n
N:
	w = e
	N = e<<4 | 8
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == w {
		goto l
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aP+N))))
	if aQ != 0 {
		n = w
		goto m
	}
	w = w + 1
	N = N + 16
	goto Z
V:
	O = 3
	goto W
X:
	ak = 1
	goto Y
q:
	goto y
R:
	Q = f
	goto S
g:
	goto q
o:
	if uint32(f) <= uint32(h) {
		goto g
	}
	if am == 0 {
		goto aa
	}
	T = h
	U = h<<4 + 24
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f+-1 == T {
		goto r
	}
	an = T + 1
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ+U))))
	if a0 == 0 {
		T = an
		U = U + 16
		goto ab
	}
	X = an
s:
	*(*int32)(unsafe.Add(b, uint32(j))) = X
	goto q
T:
	y = g
	S = g*24 + 8
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == y {
		goto g
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aX+S))))
	if aY != 0 {
		h = y
		goto o
	}
	y = y + 1
	S = S + 24
	goto ac
r:
	X = f
	goto s
aa:
	V = h
	W = h*24 + 32
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f+-1 == V {
		goto r
	}
	ao = V + 1
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1+W))))
	if a2 == 0 {
		V = ao
		W = W + 24
		goto ad
	}
	X = ao
	goto s
}
func Fn6399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, j, x, p, y, z, A, B, C, D, E, F, G, H, I int32
	var J, q, f, k, l, K, g, r, h, L, n, o, s, i, e, N int32
	var t, u, O, v, d, P, Q, R, S, T int32
	_, _, _ = I, Q, S
	w = m.G0
	c = w - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(j+-48)))
	if x != -1 {
		goto f
	}
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8507004, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	A = Fn3462(m, z, 8523688, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+-39))))
	if C&1 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 16
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	I = Fn3405(m, H, G, 8559127, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < k {
		goto h
	}
	if k != 45 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((K+-58)&255) < 246 {
		goto d
	}
h:
	g = f + 16
	r = c + 28
	h = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = base.B2i32(L == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(g+n))))
	if uint32(l) < 2 {
		goto i
	}
	if o == 48 {
		d = h
		goto a
	}
i:
	s = l - n
	if 10 < s {
		d = h
		goto a
	}
	if o < 51 {
		goto j
	}
	if s == 10 {
		d = h
		goto a
	}
j:
	i = n + 1
	e = o + -48
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	if l != i {
		goto l
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != 45 {
		goto m
	}
	t = 0
	if e+-1 < t {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - e
e:
	d = 1
a:
	if d == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Q = Fn5250(m, q, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto c
d:
	m.StepsLeft = b - 1
	S = Fn5247(m, q, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto c
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	v = (O + -48) & 255
	if 9 < uint32(v) {
		d = h
		goto a
	}
	i = i + 1
	e = e*10 + v
	goto k
m:
	u = 0
	if e < u {
		d = u
		goto a
	}
	goto e
	goto e
}
func Fn6444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k, f, t, l, c, g, u, h, n, d, v, w, x, y, e int32
	var z, A, o, B, C, p, D, i, q, E, F, G, H, j, I, r int32
	var J, K, L int32
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[10])) = s
	k = 11253624
	f = l0 + -88
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto a
	}
	l = 0
	c = l
	g = l
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+-84)))
	if u < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = n + c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if v == 0 {
		i = h
		q = n
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != w {
		e = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	e = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(d+o)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	p = C + o
	*(*int32)(unsafe.Add(a, _consts[10])) = p
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	i = p
	q = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(q+c)))
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if i != F {
		j = i
		goto f
	}
	m.StepsLeft = b - 1
	Fn5088(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	j = H
f:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = I + 16
	c = c + 40
	g = g + 1
	goto c
a:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (J - r) >> 4
	m.StepsLeft = b - 1
	K = Fn3115(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return K
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6479(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, k, G, H, s, I, J, d, K, c, L, l, N, n, O int32
	var o, P, p, h, t, u, v, w, q, x, y, z, r, A, B, Q int32
	var i, e, j, R, C, D, S, T, U, V, W, X, E, Y, f int32
	g = 0
	F = m.G0
	k = F - 16
	m.G0 = k
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G != 0 {
		f = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch H {
	case 0, 2:
		goto e
	case 1:
		goto f
	default:
		f = g
	}
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return f
f:
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(J)
	m.StepsLeft = b - 1
	d = Fn6458(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	c = l0 + 64
	if c&3 == 0 {
		h = c
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 0 {
		goto g
	}
	e = c - c
h:
	if d != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	j = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	D = j + 16
	if e == C {
		goto j
	}
	base.MemoryCopy(m, D, c, e)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(S)
	f = g
	goto a
e:
	s = 0
	m.StepsLeft = b - 1
	Fn5351(m, s, 8499515, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		f = -1
		goto a
	}
d:
	m.StepsLeft = b
	return 0
c:
	e = i - c
	goto h
b:
	t = h + -5
	u = h + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	q = u + v
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = q
		goto k
	}
	z = w
	r = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q != 0 {
		z = B
		r = r + A
		goto l
	}
	i = B
	goto c
g:
	l = l0 + 65
	if l&3 == 0 {
		h = l
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N == 0 {
		i = l
		goto c
	}
	n = l0 + 66
	if n&3 == 0 {
		h = n
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O == 0 {
		i = n
		goto c
	}
	o = l0 + 67
	if o&3 == 0 {
		h = o
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P == 0 {
		i = o
		goto c
	}
	p = l0 + 68
	if p&3 != 0 {
		i = p
		goto c
	}
	h = p
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	U = Fn5301(m, d+16, T, k+15, 1, c, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		f = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	E = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	f = g
	goto a
}
func Fn6534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, l, f, n, g, o, p, q, h, d, r, s, t, u int32
	var v, e, w, i, x int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if l != 0 {
		goto e
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8499515, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	if g != 0 {
		d = g
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))))
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn6528(m, l0+16, c+-4168, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	if h == 0 {
		goto g
	}
	d = h
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	if r&8 == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))))
	if s != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&64 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if i&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	m.StepsLeft = b
	return
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))))
	if v == 0 {
		goto j
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6623(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, h, X, Y, i, Z, aa, c, j, k, ab, l, w, ac, ad, n int32
	var x, ae, af, o, y, z, d, A, ag, N, p, B, ah, ai, q, C int32
	var aj, ak, r, O, s, al, D, am, t, P, Q, an, ao, ap, R, aq int32
	var S, e, f, E, ar, T, u, F, as, at, v, G, au, av, g, H int32
	var I, U, aw, ax, J, K, V, ay, az, L int32
	W = m.G0
	h = W - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if X == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return
n:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(b, uint32(i+-40)))
	if Z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = a
	return
o:
	aa = *(*int32)(unsafe.Add(b, uint32(i+-12)))
	c = i + -64
	j = i + -16
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ab&4 == 0 {
		goto p
	}
	l = 0
	w = 8
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == l {
		o = k
		goto c
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+w))))
	if ad == 0 {
		goto r
	}
	o = l
c:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	y = aa & 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(d) < uint32(z) {
		goto t
	}
	A = d
u:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ag & 4
	if N == 0 {
		goto v
	}
	p = d
	B = d<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == p {
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+B))))
	if ai != 0 {
		r = p
		goto g
	}
	p = p + 1
	B = B + 16
	goto w
p:
	n = 0
	x = 8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == n {
		o = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+x))))
	if af == 0 {
		goto y
	}
	o = n
	goto c
r:
	l = l + 1
	w = w + 16
	goto q
y:
	n = n + 1
	x = x + 24
	goto x
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y | 2
	goto b
h:
	if D == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(b, _consts[23]))
	if am != 0 {
		goto i
	}
	t = 0
	P = *(*int32)(unsafe.Add(b, uint32(D)))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+16))
	an = *(*int32)(unsafe.Add(b, uint32(Q)+240))
	ao = *(*int32)(unsafe.Add(b, uint32(an)+4))
	m.StepsLeft = a - 1
	Fn4818(m, ao, P, Q, h, t, t, t)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if R == 0 {
		S = t
		goto A
	}
	m.StepsLeft = a - 1
	Fn5095(m, h)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = base.B2i32(R == 3)
A:
	if y == S {
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y ^ 3
	goto b
C:
	al = *(*int32)(unsafe.Add(b, uint32(s)))
	D = al
	goto h
e:
	if s != 0 {
		goto C
	}
	D = 0
	goto h
t:
	A = z
	goto u
d:
	s = 0
	goto e
g:
	if uint32(z) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N == 0 {
		goto D
	}
	s = O + r<<4
	goto e
v:
	q = d
	C = d*24 + 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == q {
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+C))))
	if ak != 0 {
		r = q
		goto g
	}
	q = q + 1
	C = C + 24
	goto E
D:
	s = O + r*24
	goto e
i:
	goto z
B:
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(f) < uint32(e) {
		goto F
	}
	E = f
G:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+8))
	T = ar & 4
	if T == 0 {
		goto H
	}
	u = f
	F = f<<4 | 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == u {
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(as+F))))
	if at != 0 {
		g = u
		goto j
	}
	u = u + 1
	F = F + 16
	goto I
k:
	goto s
F:
	E = e
	goto G
f:
	goto k
j:
	if uint32(e) <= uint32(g) {
		goto f
	}
	if T == 0 {
		goto J
	}
	H = g
	I = g<<4 + 24
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == H {
		goto l
	}
	U = H + 1
	aw = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw+I))))
	if ax == 0 {
		H = U
		I = I + 16
		goto K
	}
	L = U
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = L
	goto k
H:
	v = f
	G = f*24 + 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == v {
		goto f
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+16))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(au+G))))
	if av != 0 {
		g = v
		goto j
	}
	v = v + 1
	G = G + 24
	goto L
l:
	L = e
	goto m
J:
	J = g
	K = g*24 + 32
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == J {
		goto l
	}
	V = J + 1
	ay = *(*int32)(unsafe.Add(b, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay+K))))
	if az == 0 {
		J = V
		K = K + 24
		goto M
	}
	L = V
	goto m
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[10])) = l
	i = 11253624
	n = *(*int32)(unsafe.Add(a, uint32(l0+-56)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+-48)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+-44)))
	c = o
	e = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if q == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != s {
		f = j
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	f = u
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	g = v + 16
	*(*int32)(unsafe.Add(a, _consts[10])) = g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if g != x {
		h = g
		goto f
	}
	m.StepsLeft = b - 1
	Fn5088(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	h = z
f:
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = B + 16
a:
	c = c + (n<<1&8 ^ 24)
	e = e + -1
	goto c
d:
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - k) >> 4
	m.StepsLeft = b - 1
	D = Fn3115(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return D
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, d, y, e, z, A, B, k, C, l, D, n, o int32
	var f, E, F, g, p, q, c, G, H, I, r, s, h, J, K, L int32
	var N, O, P, Q, R, S, T, i int32
	var j, U, t float64
	if l1 == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 8 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-12))))
	if v&1 == 0 {
		goto h
	}
d:
	m.StepsLeft = b - 1
	w = Fn3146(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b
	return w
h:
	d = l0 + -64
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(e) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = B + e<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 0 {
		g = k
		goto f
	}
e:
	g = 0
f:
	if g == 0 {
		goto g
	}
	if l2 == 0 {
		goto a
	}
	p = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch G + -3 {
	case 0:
		goto a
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
	case 7:
		p = c
		goto j
	default:
	}
g:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (D|e)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto e
	}
	f = l + o
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if E != e {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if F == 0 {
		g = f
		goto f
	}
r:
	n = f + 12
	goto q
a:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return i
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i = base.B2i32(T != 0)
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 1 < uint32(s) {
		goto a
	}
	h = 0
	if s == h {
		i = h
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if J != 48 {
		goto a
	}
	i = h
	goto c
l:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(j, j) != 0 {
		t = j
		goto s
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	t = U
s:
	if base.F64_eq(t, float64(0)) != 0 {
		goto g
	}
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
}
func Fn6656(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, f, j, k, z, A, B, C, D, l, n, o int32
	var p, q, g, d, E, F, G, h, r, s, t, H, i, u, I, e int32
	var J int32
	var K int64
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	x = Fn3462(m, w, 8466404, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f < 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j+-40)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f < z {
		goto f
	}
e:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	Fn3435(m, B, 1, 8490932, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(j+-28)))
	l = D & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	g = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto c
	}
	if f <= g {
		goto c
	}
	q = d + o
	g = g + 1
	goto k
l:
	h = d + 8
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r&65280 == 0 {
		e = h
		goto d
	}
	if r&255 != 10 {
		i = h
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = s + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if H == 0 {
		e = t
		goto d
	}
	i = t
m:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
	e = i
d:
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = K
	goto b
n:
	if d != 0 {
		goto l
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	Fn3435(m, F, 1, 8407268, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	o = n
	goto h
i:
	p = 4
	goto j
c:
	goto n
}
func Fn6670(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, f, n, o, g, p, q, r, s, t, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = r, y, E, L
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e + -40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	r = Fn5240(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + 8
	m.StepsLeft = b - 1
	y = Fn5240(m, x, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = C
	goto d
a:
	m.StepsLeft = b
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn5240(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn3115(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn5284(m, G, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn5240(m, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, f, t, i, u, c, v, w, x, j, k, d, e, y int32
	var g, z, A, B, l, n, o, C, D, p, E, q, F int32
	var G int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = h + -12
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto c
	}
	i = h + -16
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn5205(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 0
	d = k
	e = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if e < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	g = j + e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + (A - z)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	l = B + d
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	n = x + j<<4 + d
	o = 8
	C = *(*int32)(unsafe.Add(a, uint32(l+o)))
	*(*int32)(unsafe.Add(a, uint32(n+o))) = C
	*(*int64)(unsafe.Add(a, uint32(n))) = G
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	p = D + d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if E == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
f:
	d = d + 16
	e = e + 1
	goto d
}
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, f, o, p, g, q, h, r, s, c, t, i, u int32
	var d, v, j, w int32
	e = 3
	if l2&e != e {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if n == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
d:
	m.StepsLeft = b - 1
	Fn3484(m, l0, 8516785, 4, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = l1 + 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
e:
	m.StepsLeft = b - 1
	Fn3484(m, l0, 8389803, 8, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	if l2&1 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto b
}
func Fn6830(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, w, c, h, i, j, x, k, d, y, z, l, A, B, e, C int32
	var n, o, D, E, p, q, r, s, t, u, v, F, G, f, H, I int32
	var J int32
	_ = I
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = -3
	if uint32(i) < uint32(h+i) {
		goto d
	}
	j = 1
	m.StepsLeft = a - 1
	Fn3420(m, j, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	s = j
	t = k
	u = g
	v = k
e:
	m.StepsLeft = a - 1
	Fn3421(m, s, u, 0, t, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	I = Fn6820(m, l1, H, f, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = G
	goto b
d:
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 6 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = z
i:
	if h == 1 {
		f = 0
		goto b
	}
	e = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C != 4 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	f = n
	goto b
a:
	m.StepsLeft = a
	return
c:
	s = 9
	t = p
	u = q
	v = r
	goto e
h:
	l = 1
	m.StepsLeft = a - 1
	A = Fn3453(m, d, c+12, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	p = 4
	q = l
	r = d
	goto c
j:
	o = 2
	m.StepsLeft = a - 1
	D = Fn3446(m, e, c+8, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	p = 0
	q = o
	r = e
	goto c
}
func Fn6831(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, f, r, Q, s, R, t, l, S, u, v, T, U, w, x, y int32
	var z, V, W, A, B, X, n, c, Y, i, Z, j, aa, C, k, ab int32
	var o, d, D, E, F, G, p, H, I, J, q, K, L, ac, g, e int32
	var h, ad, N, O, ae int32
	P = m.G0
	f = P - 16
	m.G0 = f
	r = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == r {
		goto e
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	t = 0
	w = t
	x = r
	y = t
f:
	z = 0
	m.StepsLeft = b - 1
	Fn3421(m, x, w, z, z, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	B = A + -260
	if 151 < uint32(B) {
		n = 0
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[139])))
	n = X
h:
	if n != 0 {
		goto i
	}
	c = 8526785
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 0 {
		goto k
	}
	e = c - c
l:
	m.StepsLeft = b - 1
	h = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	O = h + 16
	if e == N {
		goto m
	}
	base.MemoryCopy(m, O, c, e)
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(O+e))) = uint8(ae)
	goto g
n:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = W
	goto d
e:
	l = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 4 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	A = u
	goto d
c:
	m.StepsLeft = b
	return
o:
	v = 1
	m.StepsLeft = b - 1
	T = Fn3446(m, l, f+12, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T != 0 {
		goto n
	}
	w = v
	x = 9
	y = l
	goto f
i:
	c = n
	goto j
b:
	e = g - c
	goto l
a:
	D = d + -5
	E = d + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	p = E + F
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = p
		goto p
	}
	J = G
	q = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac != 0 {
		J = L
		q = q + K
		goto q
	}
	g = L
	goto b
k:
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Z == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa == 0 {
		g = j
		goto b
	}
	C = 3
	k = c + C
	if k&C == 0 {
		d = k
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 0 {
		g = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		g = o
		goto b
	}
	d = o
	goto a
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, h, P, Q, x, c, o, i, d, y, e, R, S, T, U, V int32
	var W, X, Y, g, Z, z, p, aa, A, q, ab, B, r, ac, C, s int32
	var ad, D, t, ae, E, F, af, u, G, ag, H, I, n, ah, v, ai int32
	var aj, w, j, ak, al, f, am, J, K, an, ao, ap, k, aq, L, N int32
	var ar, l int32
	_ = ao
	O = m.G0
	h = O - 16
	m.G0 = h
	if l1 != 1 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[140])))
	l = Q
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
j:
	if l2 == 0 {
		goto k
	}
	x = 0
	c = 5381
	o = x
	i = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + o
	y = l1 + i
	if uint32(y) < 8 {
		goto m
	}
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
	o = o + 8
	i = i + -8
	goto l
k:
	m.StepsLeft = b - 1
	k = Fn5415(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	L = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	N = k + 16
	if l1 == L {
		goto n
	}
	base.MemoryCopy(m, N, l0, l1)
n:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(N+l1))) = uint8(ar)
	l = k
	goto a
o:
	m.StepsLeft = b - 1
	f = Fn5415(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	K = f + 16
	if l1 == J {
		goto p
	}
	base.MemoryCopy(m, K, l0, l1)
p:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(K+l1))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b - 1
	ao = Fn5228(m, l2, f, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	l = f
	goto a
q:
	if w == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ak&64 != 0 {
		l = j
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
	l = j
	goto a
m:
	g = l0 - i
	switch y {
	default:
		u = c
	case 1:
		goto r
	case 2:
		D = c
		t = g
		goto d
	case 3:
		goto s
	case 4:
		B = c
		r = g
		goto e
	case 5:
		goto t
	case 6:
		z = c
		p = g
		goto f
	case 7:
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = G + (ag|u)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != -1 {
		goto x
	}
	w = 0
y:
	goto q
g:
	af = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	u = E*33 + af
	goto v
d:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	E = D*33 + ae
	F = t + 1
	goto g
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	D = C*33 + ad
	t = s + 1
	goto d
e:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = B*33 + ac
	s = r + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = A*33 + ab
	r = q + 1
	goto e
f:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = z*33 + aa
	q = p + 1
	goto i
u:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	z = c*33 + Z
	p = l0 - i + 1
	goto f
r:
	E = c
	F = g
	goto g
s:
	C = c
	s = g
	goto h
t:
	A = c
	q = g
	goto i
x:
	n = G + I
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ah != u|-2147483648 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ai != l1 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn7207(m, v+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		w = n
		goto y
	}
c:
	H = n + 12
	goto w
b:
	m.StepsLeft = b
	return 0
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, g, h, i, j, k, q, d int32
	var e, l, n, o int64
	p = m.G0
	c = p - 32
	m.G0 = c
	f = int32(uint32(l2&503316480+-33554432) >> 25)
	if 9 < uint32(f) {
		goto c
	}
	g = int32(1) << (uint(f) % 32)
	if g&642 != 0 {
		goto d
	}
	if g&9 != 0 {
		n = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, _consts[81])) = 28
	d = -1
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	h = Fn6952(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = h
	d = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	e = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	l = e
i:
	n = l
	goto b
f:
	e = -4194626
	goto g
h:
	l = e | 4194625
	goto i
e:
	i = -1
	j = 4095
	o = *(*int64)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	k = Fn6969(m, l0, int32(uint32(l2^i)>>24)&1, l1, int32(uint32(l2)>>12)&j, o&n, o, l2&j, c+4)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		*(*int32)(unsafe.Add(b, _consts[81])) = k
		d = i
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = q
	goto a
}
func Fn7040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, s, d, t, u, j, v, k, w, l, c, n, e, x, y, z int32
	var A, g, h, B, C, N, D, E, F, G, f, o, H, p, I, q int32
	var i, r, J, K int32
	L = *(*int32)(unsafe.Add(b, _consts[141]))
	if L != -1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7004(m)
	b = m.M
	a = m.StepsLeft
e:
	s = 0
	d = *(*int32)(unsafe.Add(b, _consts[141]))
	if d == s {
		f = s
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if u == t {
		f = t
		goto a
	}
	j = d
	v = 0
	k = u
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1+1 != 0 {
		goto g
	}
	D = 0
h:
	if D != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = l0
	m.StepsLeft = a
	return 0
a:
	o = f << 2
	H = o + 8
	p = *(*int32)(unsafe.Add(b, _consts[142]))
	if d != p {
		goto j
	}
	m.StepsLeft = a - 1
	I = Fn7241(m, p, H)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		i = I
		goto c
	}
k:
	m.StepsLeft = a - 1
	Fn7239(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -1
l:
	f = E
	goto a
i:
	E = v + 1
	F = j + 4
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		j = F
		v = E
		k = G
		goto f
	}
	goto l
g:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w != 0 {
		goto m
	}
	B = k
	C = 0
n:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	D = C - N
	goto h
m:
	l = l0 + 1
	c = k
	n = l1 + 0
	e = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if e&255 != x {
		g = c
		h = e
		goto b
	}
	if x == 0 {
		g = c
		h = e
		goto b
	}
	if n == 0 {
		g = c
		h = e
		goto b
	}
	y = 1
	z = c + y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if A != 0 {
		l = l + y
		c = z
		n = n + -1
		e = A
		goto o
	}
	g = z
	h = 0
b:
	B = g
	C = h & 255
	goto n
c:
	r = 0
	*(*int32)(unsafe.Add(b, _consts[142])) = i
	*(*int32)(unsafe.Add(b, _consts[141])) = i
	J = i + f<<2
	*(*int32)(unsafe.Add(b, uint32(J))) = l0
	*(*int32)(unsafe.Add(b, uint32(J+4))) = r
	if l2 == r {
		K = r
		goto p
	}
	K = 0
p:
	m.StepsLeft = a
	return K
j:
	m.StepsLeft = a - 1
	q = Fn7236(m, H)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto k
	}
	if f == 0 {
		goto d
	}
	if o == 0 {
		goto d
	}
	base.MemoryCopy(m, q, d, o)
d:
	m.StepsLeft = a - 1
	Fn7239(m, p)
	b = m.M
	a = m.StepsLeft
	i = q
	goto c
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, l, y, r, z, s, g, A, B, C, t, u int32
	var D, e, E, v, h, F, w, G, H, i, d, j, k, I, f, x int32
	var J int32
	c = l2 * l1
	n = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if n != 0 {
		s = n
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = p + -1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q&8 == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q | 32
	r = -1
f:
	if r != 0 {
		f = o
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = z
d:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) <= uint32(s-g) {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	f = B
a:
	if f != c {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	x = 0
j:
	m.StepsLeft = b
	return x
e:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = l + y
	r = 0
	goto f
g:
	t = 0
	if c != 0 {
		goto k
	}
	i = l0
	d = c
	j = g
	k = t
b:
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, j, i, d)
l:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = I + d
	f = k + d
	goto a
c:
	m.StepsLeft = b
	return 0
k:
	u = 0
	D = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if !(u <= D) {
		i = l0
		d = c
		j = g
		k = t
		goto b
	}
	e = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c+e+-1))))
	if E == 10 {
		goto n
	}
	v = e + -1
	if c+v != 0 {
		e = v
		goto m
	}
	i = l0
	d = c
	j = g
	k = 0
	goto b
n:
	h = c + e
	F = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	w = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if uint32(w) < uint32(h) {
		f = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = h + l0
	d = 0 - e
	j = H
	k = h
	goto b
h:
	J = base.I32_div_u_s(f, l1)
	m.StepsLeft = b
	return J
i:
	x = l2
	goto j
}
func Fn7253(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var i, k, a, e, b, l, c int32
	var d, j, f, g int64
	i = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	if l1 < 0 {
		c = i
	} else {
		e = base.I32_wrap_i64(int64(uint64(l1)>>48)) & 32767
		if uint32(e) < 16383 {
			c = i
		} else {
			if uint32(e+-16415) < 4294967264 {
				c = -1
			} else {
				d = l1&281474976710655 | 281474976710656
				b = 16495 - e
				if b&64 == 0 {
					if b == 0 {
						f = l0
						g = d
					} else {
						j = base.I64_extend_i32_u(b)
						f = d<<(uint(base.I64_extend_i32_u(64-b))%64) | int64(uint64(l0)>>(uint(j)%64))
						g = int64(uint64(d) >> (uint(j) % 64))
					}
				} else {
					f = int64(uint64(d) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
					g = 0
				}
				*(*int64)(unsafe.Add(h, uint32(a))) = f
				*(*int64)(unsafe.Add(h, uint32(a)+8)) = g
				l = *(*int32)(unsafe.Add(h, uint32(a)))
				c = l
			}
		}
	}
	m.G0 = a + 16
	return c
}
