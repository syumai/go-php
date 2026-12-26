package p30

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p29"
	"math"
	"unsafe"
)

func Fn122(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, o, t, u, v, p, w, x, y, q, z, e, f, c, A int32
	var g, h, i, j, B, k, C, D, E, F, G, H, r, I, J, K int32
	var L, l, N, n int32
	_ = K
	s = m.G0
	d = s - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if -1 < o {
		p = o
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn118(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = v
c:
	if p&1073741824 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn3224(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = w
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	K = Fn3473(m, d, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		N = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = N | 256
		n = l
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	q = Fn5264(m, 11253036, y)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto f
	}
	e = 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn3221(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = g
	i = g<<2 + -4
	j = c + g<<4 + 28
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < h {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	m.StepsLeft = b - 1
	k = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryCopy(m, k, e, int32(48))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	E = Fn3224(m, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	m.StepsLeft = b - 1
	Fn116(m, c, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = c
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	e = z
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(j+-4))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)+180))
	r = *(*int32)(unsafe.Add(a, uint32(H+i)))
	if r == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c+32+(I+-32)&-16)+12)) = 5
j:
	h = h + -1
	i = i + -4
	j = j + -16
	goto h
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, b, o, h, e, i, j, p, v, w, x, k, q, c, y, z int32
	var l, r, g, A, B, s, C, t, d, u, D, n, E, F, G, H int32
	var I, J, K int32
	f = 0 - l2
	b = l0
	o = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = b + l2
	e = o
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) <= 16 {
		goto e
	}
	i = b + e*l2
	j = b + int32(uint32(e)>>1)*l2
	if uint32(e) < 1024 {
		goto f
	}
	p = int32(uint32(e)>>2) * l2
	m.StepsLeft = a - 1
	Fn128(m, b, b+p, j, j+p, i+f, l3, l4)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, h, j)
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = i + f
	q = h + l2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		goto j
	}
	l = c + l2
	if l != k {
		c = l
		goto i
	}
	d = l
b:
	u = d + f
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, h, u)
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = i - d
	if n <= u-b {
		goto k
	}
	E = base.I32_div_u_s(d-b, l2)
	m.StepsLeft = a - 1
	Fn130(m, b, E+-1, l2, l3, l4)
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = base.I32_div_u_s(n, l2)
	b = d
	o = G
	goto c
e:
	m.StepsLeft = a - 1
	Fn126(m, b, e, l2, l3, l4)
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn129(m, b, j, i+f, l3, l4)
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
l:
	d = c + l2
	goto b
j:
	r = k + f
	if c == r {
		d = c
		goto b
	}
	g = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, g, h)
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		goto n
	}
	s = g + f
	if s != c {
		g = s
		goto m
	}
	d = c
	goto b
n:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, g)
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = c + l2
	if g != t {
		k = g
		q = t
		goto h
	}
	goto l
k:
	H = base.I32_div_u_s(n, l2)
	m.StepsLeft = a - 1
	Fn130(m, d, H, l2, l3, l4)
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = base.I32_div_u_s(d-b, l2)
	e = J + -1
	goto d
}
func Fn276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, j, f, c, k, e, p, q, r, s, t, g, u, v, h int32
	var w, x, i, y, l, n, z, A int32
	m.StepsLeft = b - 1
	d = Fn5419(m, 3, l1, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	f = l0
	c = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l0+l1) <= uint32(f) {
		goto e
	}
	k = f + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e != 32 {
		goto f
	}
	p = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
g:
	f = k
	c = c + 1
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	g = c - j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x & -513
	m.StepsLeft = b
	return h
f:
	if uint32((e+-58)&255) < 7 {
		goto b
	}
	if base.B2i32(uint32(e) < 48)&base.B2i32(uint32((e+-47)&255) < 254) != 0 {
		goto b
	}
	if 122 < uint32(e) {
		goto b
	}
	if base.B2i32(e == 95)|base.B2i32(uint32((e+-97)&255) < 250) != 0 {
		goto h
	}
b:
	q = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
	f = k
	c = c + 3
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	goto g
d:
	m.StepsLeft = b - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	n = g + 1
	if n == l {
		goto i
	}
	base.MemoryCopy(m, i+16, j, n)
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + -1
j:
	m.StepsLeft = b
	return i
}
func Fn283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, j, f, d, e, k, p, q, r, s, g, t, u, h, v int32
	var w, i, x, l, n, y, z int32
	m.StepsLeft = b - 1
	c = Fn5419(m, 3, l1, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	f = l0
	d = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l0+l1) <= uint32(f) {
		goto f
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = f + 1
	if uint32((e+-58)&255) < 7 {
		goto b
	}
	if base.B2i32(uint32(e) < 48)&base.B2i32(uint32((e+-47)&255) < 254) != 0 {
		goto b
	}
	if e == 95 {
		goto g
	}
	if uint32((e+-91)&255) < 6 {
		goto b
	}
g:
	if uint32(e) < 123 {
		goto d
	}
	if e == 126 {
		goto d
	}
b:
	p = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(r)
	f = k
	d = d + 3
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	g = d - j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, c, g&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w & -513
	m.StepsLeft = b
	return h
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	f = k
	d = d + 1
	goto c
e:
	m.StepsLeft = b - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	n = g + 1
	if n == l {
		goto h
	}
	base.MemoryCopy(m, i+16, j, n)
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + -1
i:
	m.StepsLeft = b
	return i
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, h, g, i, v, j, l, w, n, x, k, o, p, q, r int32
	var f, c, s, d, y, t, z, A, B, C, D int32
	u = m.G0
	e = u - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto g
	}
	if 1431655765 < uint32(l2) {
		goto b
	}
	j = l2 * 3
	l = 0
h:
	m.StepsLeft = b - 1
	Fn5447(m, l0, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	k = n
	o = j
	p = l
	q = x
i:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	r = k + q + 16
	f = l1
	c = r
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1+l2) <= uint32(f) {
		goto j
	}
	s = f + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l3 != 0 {
		goto e
	}
	if d != 32 {
		goto e
	}
	y = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
k:
	f = s
	c = c + 1
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558745, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 1431655766 <= uint32(l2) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = g + l2*3
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(v) {
		k = h
		o = i
		p = g
		q = g
		goto i
	}
	j = i
	l = g
	goto h
c:
	m.StepsLeft = b
	return
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p - r + c
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	if uint32((d+-58)&255) < 7 {
		goto a
	}
	if base.B2i32(uint32(d) < 48)&base.B2i32(uint32((d+-47)&255) < 254) != 0 {
		goto a
	}
	if d == 95 {
		goto l
	}
	if uint32((d+-91)&255) < 6 {
		goto a
	}
l:
	t = d & 255
	if uint32(t) < 123 {
		goto f
	}
	if l3&base.B2i32(t == 126) != 0 {
		goto f
	}
a:
	z = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(B)
	f = s
	c = c + 3
	goto d
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	goto k
}
func Fn311(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, W, X, n, d, h, y, Y, Z, aa, z, A, c, e, B, C int32
	var ab, ac, o, p, ad, D, q, E, i, j, ae, F, af, ag, G, r int32
	var H, s, t, ah, ai, aj, I, ak, J, al, K, L, k, am, an, l int32
	var f, ao, ap, N, aq, ar, u, v, O, P, Q, R, S, T, as, at int32
	var au, U, av, aw, ax, g, ay, V, az, aA, aB, aC, w, aD, aE int32
	_, _, _ = ab, as, aw
	x = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = W
	d = X
	h = x
	y = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&4 == 0 {
		goto n
	}
	z = d + 16
	A = h + 1
	c = y
	e = h
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 7 {
		goto p
	}
	if B != 0 {
		goto b
	}
a:
	n = n + -1
	d = z
	h = A
	y = c
	goto l
m:
	m.StepsLeft = b
	return
n:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = d + 24
	A = h
	c = Z
	e = aa
	goto o
q:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(ay) {
		goto r
	}
	w = g
e:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn311(m, w, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	goto a
b:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
s:
	if c == 0 {
		goto t
	}
	if l0 != 11252608 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 7 {
		goto f
	}
	u = c + 16
	v = 8522611
	O = 7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P != Q {
		goto v
	}
	R = 1
	S = O + -1
	if S != 0 {
		u = u + R
		v = v + R
		O = S
		goto u
	}
	T = 0
w:
	if T == 0 {
		goto x
	}
f:
	m.StepsLeft = b - 1
	as = Fn5226(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	goto a
p:
	if c == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		o = C
		goto z
	}
	m.StepsLeft = b - 1
	ab = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = ac
z:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if D == -1 {
		goto g
	}
	q = p + D
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == c {
		s = q
		goto h
	}
	i = q
	j = E
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ae != o {
		goto d
	}
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != af {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn7207(m, j+16, c+16, F)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto h
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G == -1 {
		goto g
	}
	r = p + G
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != c {
		i = r
		j = H
		goto A
	}
	s = r
h:
	t = s
B:
	if t != 0 {
		f = t
		goto i
	}
	goto b
i:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ao == 7 {
		goto q
	}
	goto b
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ah&4 == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ai) <= uint32(e) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = aj + e<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ak != 0 {
		l = I
		goto k
	}
j:
	l = 0
k:
	if l == 0 {
		goto b
	}
	f = l
	goto i
g:
	t = 0
	goto B
C:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = J + (al|e)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto j
	}
	k = J + L
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != e {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if an == 0 {
		l = k
		goto k
	}
E:
	K = k + 12
	goto D
t:
	m.StepsLeft = b - 1
	aw = Fn5242(m, l0, e, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	goto a
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if au == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av + -1
	goto a
v:
	T = P - Q
	goto w
c:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	V = Fn5221(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 != 0 {
		w = V
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + -1
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	w = aC
	goto e
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, c, y, f, z, g, A, h, B, C, t, i, D, E, F int32
	var G, j, d, H, k, I, l, J, n, K, L, u, o, N, O, P int32
	var Q, v, R, p, S, q, T, r, U, V, w, s, W, X, Y int32
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch x + -144 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	v = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if R&v == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		r = v
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(T) {
		w = p
		s = q
		goto g
	}
	r = q
f:
	m.StepsLeft = b - 1
	Fn5447(m, l0, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = V
	s = r
g:
	W = 63
	*(*uint8)(unsafe.Add(a, uint32(w+s+15))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = s
e:
	m.StepsLeft = b - 1
	Fn464(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	j = l1 + 12
	d = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(H) <= uint32(d) {
		goto b
	}
	if d == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto j
	}
	n = 1
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = L
	o = n
l:
	N = 38
	*(*uint8)(unsafe.Add(a, uint32(u+o+15))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = o
i:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn454(m, l0, P, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = j + 4
	d = d + 1
	goto h
c:
	e = l1 + 12
	c = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(y) <= uint32(c) {
		goto b
	}
	if c == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto o
	}
	h = 1
p:
	m.StepsLeft = b - 1
	Fn5447(m, l0, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = C
	i = h
q:
	D = 124
	*(*uint8)(unsafe.Add(a, uint32(t+i+15))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
n:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn454(m, l0, F, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = e + 4
	c = c + 1
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(A) {
		t = f
		i = g
		goto q
	}
	h = g
	goto p
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(J) {
		u = k
		o = l
		goto l
	}
	n = l
	goto k
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, f, g, v, w, x, y, z, c, s, t, h, A, i, B, C int32
	var D, E, j, F, k, G, d, H, I, e, l, J, K, n, L, o int32
	var N, p, O, P, q, u, Q, R int32
	if l1 == 0 {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if r == 142 {
		goto g
	}
	if r != 132 {
		goto h
	}
g:
	f = 0
	g = l1 + 12
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(v) <= uint32(f) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn455(m, l0, w, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = f + 1
	g = g + 4
	goto i
c:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn456(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn451(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	s = c + -533
	if 9 < uint32(s) {
		goto j
	}
	if int32(1)<<(uint(s)%32)&617 != 0 {
		goto a
	}
j:
	t = c + -68
	if 3 < uint32(t) {
		goto k
	}
	if t != 1 {
		goto a
	}
k:
	switch c + -772 {
	case 0:
		goto a
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if uint32(c+-1024) < 2 {
		goto a
	}
	if c == 133 {
		goto a
	}
	if c == 279 {
		goto a
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) <= uint32(i) {
		d = i
		goto d
	}
	e = i
	l = h
f:
	J = 59
	*(*uint8)(unsafe.Add(a, uint32(l+e+15))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto n
	}
	p = 1
o:
	m.StepsLeft = b - 1
	Fn5447(m, l0, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p
	u = P
p:
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(u+q+15))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = q
	goto c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5447(m, l0, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	l = I
	goto f
q:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(G) {
		e = k
		l = j
		goto f
	}
	d = k
	goto d
e:
	d = 1
	goto d
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto q
	}
	goto e
n:
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(N) {
		q = o
		u = n
		goto p
	}
	p = o
	goto o
}
func Fn492(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, d, r, s, t, e, u, v, w, h, x, c, y, z, A int32
	var B, i, C, D, E, j, k, F, G, l, H, I, J, K, L, N int32
	var n, O, P, Q, f, o, R int32
	var p int64
	_, _ = r, F
	g = 0
	q = m.G0
	d = q - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	r = 45
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(t)
	m.StepsLeft = b - 1
	e = Fn5405(m, 32768)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 16
	m.StepsLeft = b - 1
	v = Fn470(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		n = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	c = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3005(m, c, l0, 64)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = c
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A | 67108864
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4872(m, d+60)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = d + 4
	k = 0
	base.MemoryCopy(m, j, int32(11252160), int32(56))
	*(*int64)(unsafe.Add(a, _consts[7])) = -1
	*(*int64)(unsafe.Add(a, _consts[8])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[9])) = 64
	*(*uint16)(unsafe.Add(a, _consts[10])) = uint16(k)
	p = 0
	*(*int64)(unsafe.Add(a, _consts[11])) = p
	*(*int64)(unsafe.Add(a, _consts[12])) = p
	*(*int32)(unsafe.Add(a, _consts[13])) = -1
	F = 104
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = c
	if G != 0 {
		goto d
	}
	l = k
e:
	*(*int32)(unsafe.Add(a, _consts[15])) = l
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn4947(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = h
	m.StepsLeft = b - 1
	Fn4916(m, base.B2i32(l0 == 2))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	m.StepsLeft = b - 1
	Fn3020(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, d+4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4873(m, d+60)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = x
	n = c
b:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn447(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	f = Q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto f
	}
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(s)
	m.G0 = d + 128
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
d:
	l = j
	goto e
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, z, l, e, g, h, b, n, i, A, o, j, B, p, C int32
	var D, q, r, s, E, t, u, v, F, G, w, H, I, x, y, f int32
	var J int32
	k = base.I32_div_u_s(l1+2, int32(3))
	m.StepsLeft = c - 1
	d = Fn5419(m, k, 4, 24)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k << 2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = l0
	g = l1
	h = l
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		b = d + h
		if uint32(g) < 3 {
			break
		}
		n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		i = 2
		A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(i)%32)))+uint32(_consts[16]))))
		*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(A)
		o = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
		j = 4
		B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(j)%32))|n<<(uint(j)%32)&48)+uint32(_consts[16]))))
		*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(B)
		p = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(p&63)+uint32(_consts[16]))))
		*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(C)
		D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>6)|o<<(uint(i)%32)&60)+uint32(_consts[16]))))
		*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(D)
		e = e + 3
		g = g + -3
		h = h + j
		continue
		break
	}
	q = b + 16
	if g == 0 {
		f = q
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		s = 2
		E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32)))+uint32(_consts[16]))))
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(E)
		t = r << 4 & 48
		if g != s {
			I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[16]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(I)
			x = b + 18
			if l2&1 != 0 {
				f = x
			} else {
				y = 61
				*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
				*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(y)
				f = b + 20
			}
		} else {
			u = 1
			v = int32(*(*uint8)(unsafe.Add(a, uint32(e+u))))
			F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>4)|t)+uint32(_consts[16]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(F)
			G = int32(*(*uint8)(unsafe.Add(a, uint32(v<<2&60)+uint32(_consts[16]))))
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(G)
			w = b + 19
			if l2&u != 0 {
				f = w
			} else {
				H = 61
				*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(H)
				f = b + 20
			}
		}
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f - (d + 16)
	m.StepsLeft = c
	return d
}
func Fn572(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, c, o, p, q, A, r, d, B, s, t, C, D, u, v int32
	var w, E, F, e, f, x, G, H, I, g, h, J, K, y, i, j int32
	var k, l, L int32
	n = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto f
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = 0
	i = n
	j = q
	k = r
	l = r
b:
	m.StepsLeft = b - 1
	Fn3421(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto g
	}
	u = d
h:
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	E = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if o != v {
		goto i
	}
	g = 0
d:
	m.StepsLeft = b - 1
	h = Fn570(m, w+16, E, g&1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K&64 != 0 {
		goto k
	}
	y = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto c
a:
	m.StepsLeft = b
	return
g:
	s = c + 12
	t = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, d, s, t)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		u = s
		goto h
	}
	i = t
	j = 9
	k = d
	l = 4
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F + -2 {
	case 0:
		goto m
	case 1:
		e = v
		goto e
	default:
	}
	f = 2
	x = l0 + 64
	m.StepsLeft = b - 1
	G = Fn3443(m, x, c+11, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		i = f
		j = 9
		k = x
		l = f
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	g = I
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(e)
	g = e
	goto d
m:
	e = 0
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	y = 6
	goto l
}
func Fn682(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, o, i, j, p, q, f, g, e, r, c, s, t, u, v int32
	var w, x, y, z, k, A, B, C, D, E, F, G, H, I, J, K int32
	var l, L, N, O, P, Q, R, S, T, U, V, W, h, X int32
	_, _, _, _, _, _, _, _, _, _ = w, y, B, D, G, J, N, P, S, V
	n = m.G0
	d = n - 16
	m.G0 = d
	if l0 != 0 {
		goto d
	}
	i = 0
e:
	j = *(*int32)(unsafe.Add(b, _consts[17]))
	p = *(*int32)(unsafe.Add(b, uint32(j)+20))
	q = *(*int32)(unsafe.Add(b, uint32(j)+16))
	f = q
	g = p * 24
	e = 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if r == 0 {
		h = e
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	s = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if s != i {
		h = e
		goto b
	}
	if e&1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 8479631
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 8479644
	*(*int32)(unsafe.Add(b, uint32(d))) = 8476888
	m.StepsLeft = a - 1
	Fn752(m, 3, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(b, _consts[18]))
	if v != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	w = Fn2725(m, 8534696, 4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn2725(m, 8549957, 14)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	A = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	B = Fn2725(m, k+16, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn2725(m, 8549807, 19)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn683(m, c, 2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn2725(m, 8549807, 19)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn683(m, c, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn2725(m, 8573426, 11)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	h = 0
b:
	f = f + 24
	g = g + -24
	e = h
	goto f
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	i = o
	goto e
g:
	if e&1 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
i:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	L = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	N = Fn2725(m, l+16, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn2725(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn683(m, c, 2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn2725(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn683(m, c, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn2725(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, i, p, q, A, r, j, B, C, s, D, E, k, F int32
	var G, t, H, I, l, u, v, J, K, L, n, N, d, O, P, w int32
	var x, Q, R, y, e, f, g, h, S int32
	o = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -4
	if uint32(p) < uint32(i+p) {
		goto e
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = 0
	e = q
	f = o
	g = r
	h = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, e, f, 0, g, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	j = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
h:
	if i == 1 {
		d = 0
		goto b
	}
	k = l0 + 64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
j:
	if i != 3 {
		d = 0
		goto b
	}
	l = l0 + 80
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u == 6 {
		goto k
	}
	if u == 1 {
		n = 0
		goto d
	}
	v = 3
	m.StepsLeft = b - 1
	J = Fn3453(m, l, c+8, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	e = 9
	f = v
	g = 5
	h = l
	goto c
a:
	m.StepsLeft = b
	return
g:
	s = 1
	m.StepsLeft = b - 1
	D = Fn3453(m, j, c+12, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto h
	}
	e = 9
	f = s
	g = 4
	h = j
	goto c
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto m
	}
	w = 0
n:
	m.StepsLeft = b - 1
	x = Fn731(m, O, 1, P, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	R = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if R&64 != 0 {
		goto o
	}
	y = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto f
i:
	t = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, k, c+4, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	e = 9
	f = t
	g = 0
	h = k
	goto c
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = N
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	d = n
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	n = L
	goto d
m:
	w = d + 16
	goto n
o:
	y = 6
	goto p
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, h, i, y, n, c, z, o, A, e, j, p, q, k, r, s int32
	var f, g, l, d, t, B, C, D, u, E, v, F, G, H, I int32
	var J, w int64
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = x
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if 245 < uint32((i+-58)&255) {
		goto b
	}
	switch i + -43 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn787(m, l0, 519, 8516573)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	w = 0
h:
	m.StepsLeft = a
	return w
b:
	m.StepsLeft = a - 1
	c = Fn5424(m, 1, l2+2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 43
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(o)
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = A
	j = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch p + -43 {
	case 0:
		r = j
		goto e
	default:
	case 2:
		goto j
	}
	f = e
	g = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((g+-58)&255) < 246 {
		goto l
	}
	l = g
	d = 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((l+-48)&255) {
		goto f
	}
	if uint32(l2) <= uint32(d+-1) {
		goto f
	}
	t = f + d
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(l)
	B = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	l = B
	d = d + 1
	goto m
c:
	n = h + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	h = n
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	s = e + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	e = s
	j = r
	goto i
j:
	q = 43
	if j&255 == q {
		goto n
	}
	k = q
o:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(k)
	r = k
	goto e
n:
	k = 45
	goto o
f:
	v = 0
	*(*int32)(unsafe.Add(b, _consts[19])) = v
	m.StepsLeft = a - 1
	J = Fn7202(m, c, v, 10)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 68 {
		w = J
		goto h
	}
	m.StepsLeft = a - 1
	Fn787(m, l0, 550, 8490978)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
l:
	if g&255 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn787(m, l0, 519, 8516573)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
p:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	f = u
	g = E
	goto k
}
func Fn819(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, J, K, L, N, O, f, u, v, P, o, Q, R, w, S, T int32
	var U, g, x, y, V, p, W, X, z, d, Y, h, l, Z, i, A int32
	var B, aa, q, ab, ac, C, ad, ae, af, ag, ah int32
	var n, ai, aj, D, e, E, F, ak, al, am, an, ao, j, ap, aq, r int64
	var ar, s, G, as, at, au, H, t, av, I, aw, ax, ay, az, aA, aB int64
	var aC, k, aD, aE, aF, aG int64
	_, _, _ = R, X, ac
	m.StepsLeft = c - 1
	b = Fn646(m, l0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if K != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if L == 0 {
		goto f
	}
e:
	base.MemoryCopy(m, b+72, l1, int32(104))
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = m.G0
	f = O - 16
	m.G0 = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+176))
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch P + -1 {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, n)
	a = m.M
	c = m.StepsLeft
b:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	m.G0 = f + 16
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if af != 3 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn611(m, b, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if S != 0 {
		goto k
	}
	e = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D * e
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E * e
	F = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F * e
	if D != 0 {
		goto m
	}
	if E|F == 0 {
		goto n
	}
m:
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if ak != 0 {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	j = ao + (am*60+al*3600+an)*e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	U = m.G0
	g = U - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch V + -1 {
	case 0, 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, j)
	a = m.M
	c = m.StepsLeft
c:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	m.G0 = g + 16
r:
	m.StepsLeft = c - 1
	Fn640(m, b)
	a = m.M
	c = m.StepsLeft
	goto i
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	R = Fn635(m, n, Q, f+12, o, o)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	aj = int64(*(*int32)(unsafe.Add(a, uint32(f)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, ai+aj)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	m.StepsLeft = c - 1
	Fn606(m, b, n+base.I64_extend_i32_s(v)+base.I64_extend_i32_s(u*3600))
	a = m.M
	c = m.StepsLeft
	goto b
k:
	e = -1
	goto l
o:
	m.StepsLeft = c - 1
	d = Fn649(m, l1)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = d + 48
	l = d + 40
	r = *(*int64)(unsafe.Add(a, uint32(h)))
	if -1 < r {
		t = r
		goto s
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	s = -1
	G = 1000000
	as = base.I64_div_u_s(r^s, G)
	*(*int64)(unsafe.Add(a, uint32(l))) = ar + (as ^ s)
	at = *(*int64)(unsafe.Add(a, uint32(h)))
	au = base.I64_rem_s(at^s, G)
	H = 999999 - au
	*(*int64)(unsafe.Add(a, uint32(h))) = H
	t = H
s:
	if uint64(t) < 1000000 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(l)))
	I = 1000000
	aw = base.I64_div_u_s(t, I)
	*(*int64)(unsafe.Add(a, uint32(l))) = av + aw
	ax = *(*int64)(unsafe.Add(a, uint32(h)))
	ay = base.I64_rem_s(ax, I)
	*(*int64)(unsafe.Add(a, uint32(h))) = ay
t:
	az = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	k = aC + (aA*60+az*3600+aB)*e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	Z = m.G0
	i = Z - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch aa + -1 {
	case 0, 1:
		goto u
	case 2:
		goto v
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, k)
	a = m.M
	c = m.StepsLeft
d:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	m.G0 = i + 16
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aG = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF + aG*e
	m.StepsLeft = c - 1
	Fn640(m, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn648(m, d)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
q:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	X = Fn635(m, j, W, g+12, p, p)
	a = m.M
	c = m.StepsLeft
	ap = *(*int64)(unsafe.Add(a, uint32(b)+176))
	aq = int64(*(*int32)(unsafe.Add(a, uint32(g)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, ap+aq)
	a = m.M
	c = m.StepsLeft
	goto c
p:
	m.StepsLeft = c - 1
	Fn606(m, b, j+base.I64_extend_i32_s(y)+base.I64_extend_i32_s(x*3600))
	a = m.M
	c = m.StepsLeft
	goto c
v:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	ac = Fn635(m, k, ab, i+12, q, q)
	a = m.M
	c = m.StepsLeft
	aD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	aE = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, aD+aE)
	a = m.M
	c = m.StepsLeft
	goto d
u:
	m.StepsLeft = c - 1
	Fn606(m, b, k+base.I64_extend_i32_s(B)+base.I64_extend_i32_s(A*3600))
	a = m.M
	c = m.StepsLeft
	goto d
}
func Fn821(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, O, P, Q, R, S, e, y, z, T, p, U, V, A, k, W int32
	var X, f, B, C, Y, q, Z, aa, D, d, ab, g, l, ac, h, E int32
	var F, ad, r, ae, af, G, ag, ah, ai, aj, ak int32
	var n, al, am, H, s, I, t, u, J, o, an, ao, ap, aq, ar, i int64
	var as, at, v, au, w, K, av, aw, ax, L, x, ay, N, az, aA, aB int64
	var aC, aD, aE, aF, j, aG, aH, aI, aJ int64
	_, _, _ = V, aa, af
	m.StepsLeft = c - 1
	b = Fn646(m, l0)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if P != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if Q == 0 {
		goto f
	}
e:
	base.MemoryCopy(m, b+72, l1, int32(104))
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = m.G0
	e = S - 16
	m.G0 = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+176))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch T + -1 {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, n)
	a = m.M
	c = m.StepsLeft
b:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	m.G0 = e + 16
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ai != 3 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn611(m, b, aj)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto k
	}
	s = 0 - H
l:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto m
	}
	t = 0 - I
n:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto o
	}
	J = 0 - u
p:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	if s != 0 {
		goto q
	}
	if t|u == 0 {
		goto r
	}
q:
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
r:
	if k != 0 {
		goto s
	}
	o = 1
t:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if an != 0 {
		goto u
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	i = ar - (ap*60+ao*3600+aq)*o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	X = m.G0
	f = X - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch Y + -1 {
	case 0, 1:
		goto v
	case 2:
		goto w
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, i)
	a = m.M
	c = m.StepsLeft
c:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	m.G0 = f + 16
x:
	m.StepsLeft = c - 1
	Fn640(m, b)
	a = m.M
	c = m.StepsLeft
	goto i
h:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	V = Fn635(m, n, U, e+12, p, p)
	a = m.M
	c = m.StepsLeft
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	am = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, al+am)
	a = m.M
	c = m.StepsLeft
	goto b
g:
	m.StepsLeft = c - 1
	Fn606(m, b, n+base.I64_extend_i32_s(z)+base.I64_extend_i32_s(y*3600))
	a = m.M
	c = m.StepsLeft
	goto b
k:
	s = H
	goto l
m:
	t = I
	goto n
o:
	J = u
	goto p
s:
	o = -1
	goto t
u:
	m.StepsLeft = c - 1
	d = Fn649(m, l1)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = d + 48
	l = d + 40
	v = *(*int64)(unsafe.Add(a, uint32(g)))
	if -1 < v {
		x = v
		goto y
	}
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	w = -1
	K = 1000000
	av = base.I64_div_u_s(v^w, K)
	*(*int64)(unsafe.Add(a, uint32(l))) = au + (av ^ w)
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	ax = base.I64_rem_s(aw^w, K)
	L = 999999 - ax
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	x = L
y:
	if uint64(x) < 1000000 {
		goto z
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l)))
	N = 1000000
	az = base.I64_div_u_s(x, N)
	*(*int64)(unsafe.Add(a, uint32(l))) = ay + az
	aA = *(*int64)(unsafe.Add(a, uint32(g)))
	aB = base.I64_rem_s(aA, N)
	*(*int64)(unsafe.Add(a, uint32(g))) = aB
z:
	aC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aE = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	j = aF - (aD*60+aC*3600+aE)*o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	ac = m.G0
	h = ac - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch ad + -1 {
	case 0, 1:
		goto A
	case 2:
		goto B
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, j)
	a = m.M
	c = m.StepsLeft
d:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	m.G0 = h + 16
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI - aJ*o
	m.StepsLeft = c - 1
	Fn640(m, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn648(m, d)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto x
w:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	aa = Fn635(m, i, Z, f+12, q, q)
	a = m.M
	c = m.StepsLeft
	as = *(*int64)(unsafe.Add(a, uint32(b)+176))
	at = int64(*(*int32)(unsafe.Add(a, uint32(f)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, as+at)
	a = m.M
	c = m.StepsLeft
	goto c
v:
	m.StepsLeft = c - 1
	Fn606(m, b, i+base.I64_extend_i32_s(C)+base.I64_extend_i32_s(B*3600))
	a = m.M
	c = m.StepsLeft
	goto c
B:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	af = Fn635(m, j, ae, h+12, r, r)
	a = m.M
	c = m.StepsLeft
	aG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	aH = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, aG+aH)
	a = m.M
	c = m.StepsLeft
	goto d
A:
	m.StepsLeft = c - 1
	Fn606(m, b, j+base.I64_extend_i32_s(F)+base.I64_extend_i32_s(E*3600))
	a = m.M
	c = m.StepsLeft
	goto d
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, ah, ai, aj, ak, al, s, am, c, an, e, ao, f, g, t, u int32
	var v, w, x, y, ap, aq, ar, h, i, z, A, B, C, D, E, as int32
	var at, au, j, k, F, G, H, I, J, K, av, aw, ax, ay, az, l int32
	var n, L, N, O, P, Q, R, aA, o, p, S, T, U, V, W, X int32
	var aB, Y, Z, q, r, aa, ab, ac, ad, ae, af, aC, ag, aD, aE, aF int32
	var aG, aH int64
	d = 0
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch ah + -3 {
	case 0:
		goto f
	default:
		c = d
	case 2:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 8:
		goto j
	case 13:
		goto k
	case 15:
		goto l
	}
b:
	e = c
e:
	if e == 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto m
	default:
	}
	m.StepsLeft = a - 1
	Fn3585(m, 8496298, l1+16)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	m.StepsLeft = a
	return 11252440
a:
	m.StepsLeft = a - 1
	aE = Fn3129(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	m.StepsLeft = a
	return aE
d:
	e = 1
	goto e
l:
	m.StepsLeft = a - 1
	an = Fn7207(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(an == 0)
	goto e
k:
	s = 16
	m.StepsLeft = a - 1
	am = Fn7207(m, l1+s, 8481339, s)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(am == 0)
	goto b
j:
	m.StepsLeft = a - 1
	al = Fn7207(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto d
	}
	c = d
	goto b
i:
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if aG == 7809653462537629289 {
		goto d
	}
	c = d
	goto b
f:
	m.StepsLeft = a - 1
	ak = Fn7207(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto d
	}
	c = d
	goto b
h:
	m.StepsLeft = a - 1
	aj = Fn7207(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto d
	}
	c = d
	goto b
g:
	m.StepsLeft = a - 1
	ai = Fn7207(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		c = d
		goto b
	}
	goto d
m:
	ao = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch ao + -3 {
	case 0:
		goto n
	default:
		goto a
	case 2:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 8:
		goto r
	case 13:
	case 15:
		goto s
	}
	Z = 16
	q = l1 + Z
	r = 8481339
	aa = Z
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ab != ac {
		goto u
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		q = q + ad
		r = r + ad
		aa = ae
		goto t
	}
	af = 0
v:
	if af != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-6))))
	if aC != 0 {
		goto w
	}
	ag = 2
x:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = ag
	m.StepsLeft = a
	return l4
s:
	o = l1 + 16
	p = 8481320
	S = 18
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if T != U {
		goto z
	}
	V = 1
	W = S + -1
	if W != 0 {
		o = o + V
		p = p + V
		S = W
		goto y
	}
	X = 0
A:
	if X != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-7))))
	if aB != 0 {
		goto B
	}
	Y = 2
C:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = Y
	m.StepsLeft = a
	return l4
r:
	l = l1 + 16
	n = 8424945
	L = 11
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if N != O {
		goto E
	}
	P = 1
	Q = L + -1
	if Q != 0 {
		l = l + P
		n = n + P
		L = Q
		goto D
	}
	R = 0
F:
	if R != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0+-12)))
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l4))) = aA
	m.StepsLeft = a
	return l4
q:
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if aH != 7809653462537629289 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	m.StepsLeft = a - 1
	Fn1017(m, ay, l4)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	m.StepsLeft = a
	return l4
n:
	j = l1 + 16
	k = 8498334
	F = 3
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if G != H {
		goto H
	}
	I = 1
	J = F + -1
	if J != 0 {
		j = j + I
		k = k + I
		F = J
		goto G
	}
	K = 0
I:
	if K != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0+-20)))
	aw = *(*int32)(unsafe.Add(b, uint32(l0+-28)))
	m.StepsLeft = a - 1
	Fn1016(m, av, aw, l4)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	m.StepsLeft = a
	return l4
p:
	h = l1 + 16
	i = 8403488
	z = 7
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if A != B {
		goto K
	}
	C = 1
	D = z + -1
	if D != 0 {
		h = h + C
		i = i + C
		z = D
		goto J
	}
	E = 0
L:
	if E != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0+-24)))
	at = *(*int32)(unsafe.Add(b, uint32(l0+-28)))
	m.StepsLeft = a - 1
	Fn1016(m, as, at, l4)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = a
	return l4
o:
	f = l1 + 16
	g = 8401593
	t = 5
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u != v {
		goto N
	}
	w = 1
	x = t + -1
	if x != 0 {
		f = f + w
		g = g + w
		t = x
		goto M
	}
	y = 0
O:
	if y != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0+-32)))
	aq = *(*int32)(unsafe.Add(b, uint32(l0+-28)))
	m.StepsLeft = a - 1
	Fn1016(m, ap, aq, l4)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	m.StepsLeft = a
	return l4
N:
	y = u - v
	goto O
c:
	m.StepsLeft = a
	return 0
K:
	E = A - B
	goto L
H:
	K = G - H
	goto I
E:
	R = N - O
	goto F
z:
	X = T - U
	goto A
B:
	Y = 3
	goto C
u:
	af = ab - ac
	goto v
w:
	ag = 3
	goto x
}
func Fn884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, h, i, j, K, e, f, L, N, k, O, P, l, g, Q int32
	var R, n, o, p, q, S, r, T, U, s, t, u, v, w, x, y int32
	var V, z, W, A, X, B, Y, d, Z, C, aa, D, ab, E, F, ac int32
	var G, ad, H, ae int32
	var af, ag, I int64
	J = m.G0
	c = J - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = -3
	if uint32(i) < uint32(h+i) {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	v = j
	w = e
	x = e
	y = e
i:
	m.StepsLeft = b - 1
	Fn3421(m, v, x, 0, w, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(E)+16)))
	m.StepsLeft = b - 1
	G = Fn880(m, ac, base.I64_extend_i32_s(F), 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != -1 {
		goto j
	}
	H = 0
	m.StepsLeft = b - 1
	Fn6840(m, H, 2, 8460389, H)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = D
	F = ab
	goto c
k:
	B = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Z = Fn6931(m, d, B)
	a = m.M
	b = m.StepsLeft
	if Z == B {
		goto l
	}
	m.StepsLeft = b - 1
	af = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	I = af
m:
	m.G0 = d + 16
	C = base.I32_wrap_i64(I)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aa
	F = C
	goto c
e:
	A = 0
	m.StepsLeft = b - 1
	Fn6840(m, A, 2, 8445599, A)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if W == 1 {
		D = z
		goto d
	}
	goto e
h:
	f = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
p:
	l = 1
	if h == l {
		p = l
		goto f
	}
	g = l0 + 64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch Q + -1 {
	case 0:
		n = 0
		o = 1
		goto g
	default:
	case 3:
		goto q
	}
	r = 2
	m.StepsLeft = b - 1
	T = Fn3446(m, g, c+8, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto n
	}
	s = 1
	t = r
	u = g
r:
	v = 9
	w = s
	x = t
	y = u
	goto i
a:
	m.StepsLeft = b
	return
o:
	k = 1
	m.StepsLeft = b - 1
	O = Fn3453(m, f, c+12, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto p
	}
	s = 4
	t = k
	u = f
	goto r
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if S != 1 {
		goto e
	}
	if p != 0 {
		goto k
	}
	D = q
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = o
	goto f
q:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	n = R
	o = 0
	goto g
l:
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	I = ag
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto b
}
func Fn901(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, q, r, z, S, s, t, u, T, A, B, U, V, C, D, v int32
	var w, d, E, W, c, X, e, Y, F, G, x, y, H, I, Z, aa int32
	var J, f, K, g, L, ab, N, ac, O, P, ad, h, i, j, k, l int32
	var ae, n, o, p, af, ag, ah, ai, Q, aj, ak, al int32
	_ = ag
	R = m.G0
	q = R - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(r) < 3 {
		goto g
	}
	z = 0
	m.StepsLeft = a - 1
	Fn3420(m, z, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	h = s
	i = 1
	j = s
	k = z
	l = s
d:
	m.StepsLeft = a - 1
	Fn3421(m, i, l, h, j, k)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	m.G0 = q + 16
	m.StepsLeft = a
	return
b:
	af = *(*int32)(unsafe.Add(b, _consts[20]))
	m.StepsLeft = a - 1
	ag = Fn3473(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	Q = 0
	m.StepsLeft = a - 1
	aj = Fn897(m, ai+-8, o, p, Q, n, Q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5095(m, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
e:
	n = d
	o = v
	p = w
	goto b
g:
	if r != 0 {
		goto h
	}
	t = 0
	n = t
	o = t
	p = t
	goto b
a:
	m.StepsLeft = a
	return
h:
	u = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T != 6 {
		goto i
	}
	C = u
j:
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	v = D + 16
	w = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if r == 2 {
		goto k
	}
	n = 0
	o = v
	p = w
	goto b
i:
	A = q + 12
	B = 1
	m.StepsLeft = a - 1
	U = Fn3453(m, u, A, B)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		C = A
		goto j
	}
	h = 0
	i = 9
	j = 4
	k = u
	l = B
	goto d
k:
	d = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E != 8 {
		N = E
		goto l
	}
	W = 0
	c = *(*int32)(unsafe.Add(b, _consts[21]))
	if c == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(X)+16))
	if e == c {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if Y&1 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+268))
	if F != 0 {
		goto n
	}
	L = 0
o:
	if L != 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	N = ab
l:
	if N&255 == 1 {
		n = 0
		o = v
		p = w
		goto b
	}
	ac = 0
	O = 2
	P = *(*int32)(unsafe.Add(b, _consts[21]))
	if P != 0 {
		goto p
	}
	h = ac
	i = 9
	j = 19
	k = d
	l = O
	goto d
c:
	L = g
	goto o
m:
	J = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = base.B2i32(f == c)
	if f == c {
		g = K
		goto c
	}
	if f != 0 {
		J = f
		goto q
	}
	g = K
	goto c
n:
	G = F + 1
	x = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = G + -1
	H = 0
	I = base.B2i32(y != H)
	if y == H {
		g = I
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(e)+284))
	aa = *(*int32)(unsafe.Add(b, uint32(Z+x)))
	if aa != c {
		G = y
		x = x + 4
		goto r
	}
	g = I
	goto c
p:
	ad = *(*int32)(unsafe.Add(b, uint32(P)+4))
	h = ad + 16
	i = 4
	j = 0
	k = d
	l = O
	goto d
}
func Fn902(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, q, r, z, S, s, t, u, T, A, B, U, V, C, D, v int32
	var w, d, E, W, c, X, e, Y, F, G, x, y, H, I, Z, aa int32
	var J, f, K, g, L, ab, N, ac, O, P, ad, h, i, j, k, l int32
	var ae, n, o, p, af, ag, ah, ai, Q, aj, ak, al int32
	_ = ag
	R = m.G0
	q = R - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(r) < 3 {
		goto g
	}
	z = 0
	m.StepsLeft = a - 1
	Fn3420(m, z, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	h = s
	i = 1
	j = s
	k = z
	l = s
d:
	m.StepsLeft = a - 1
	Fn3421(m, i, l, h, j, k)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	m.G0 = q + 16
	m.StepsLeft = a
	return
b:
	af = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	ag = Fn3473(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	Q = 0
	m.StepsLeft = a - 1
	aj = Fn897(m, ai+-8, o, p, Q, n, Q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5095(m, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
e:
	n = d
	o = v
	p = w
	goto b
g:
	if r != 0 {
		goto h
	}
	t = 0
	n = t
	o = t
	p = t
	goto b
a:
	m.StepsLeft = a
	return
h:
	u = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T != 6 {
		goto i
	}
	C = u
j:
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	v = D + 16
	w = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if r == 2 {
		goto k
	}
	n = 0
	o = v
	p = w
	goto b
i:
	A = q + 12
	B = 1
	m.StepsLeft = a - 1
	U = Fn3453(m, u, A, B)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		C = A
		goto j
	}
	h = 0
	i = 9
	j = 4
	k = u
	l = B
	goto d
k:
	d = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E != 8 {
		N = E
		goto l
	}
	W = 0
	c = *(*int32)(unsafe.Add(b, _consts[21]))
	if c == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(X)+16))
	if e == c {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if Y&1 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+268))
	if F != 0 {
		goto n
	}
	L = 0
o:
	if L != 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	N = ab
l:
	if N&255 == 1 {
		n = 0
		o = v
		p = w
		goto b
	}
	ac = 0
	O = 2
	P = *(*int32)(unsafe.Add(b, _consts[21]))
	if P != 0 {
		goto p
	}
	h = ac
	i = 9
	j = 19
	k = d
	l = O
	goto d
c:
	L = g
	goto o
m:
	J = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = base.B2i32(f == c)
	if f == c {
		g = K
		goto c
	}
	if f != 0 {
		J = f
		goto q
	}
	g = K
	goto c
n:
	G = F + 1
	x = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = G + -1
	H = 0
	I = base.B2i32(y != H)
	if y == H {
		g = I
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(e)+284))
	aa = *(*int32)(unsafe.Add(b, uint32(Z+x)))
	if aa != c {
		G = y
		x = x + 4
		goto r
	}
	g = I
	goto c
p:
	ad = *(*int32)(unsafe.Add(b, uint32(P)+4))
	h = ad + 16
	i = 4
	j = 0
	k = d
	l = O
	goto d
}
func Fn915(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a0, p, D, E, g, d, t, ah, k, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, q, a9, ai, F, ba, aj, G, bb, ak, H, bc, al, I, bd int32
	var am, J, be, an, ao, bf, K, ap, bg, aq, ar, y, bh, L, bi, bj int32
	var u, bk, N, O, as, h, e, v, at, l, bl, bm, bn, bo, bp, bq int32
	var br, bs, r, bt, au, P, bu, av, Q, bv, aw, R, bw, ax, S, bx int32
	var ay, T, by, az, aA, bz, U, aB, bA, aC, aD, z, bB, V, bC, bD int32
	var A, bE, W, X, aE, i, f, w, aF, n, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, s, bN, aG, Y, bO, aH, Z, bP, aI, aa, bQ, aJ, ab, bR int32
	var aK, ac, bS, aL, aM, bT, ad, aN, bU, aO, aP, B, bV, ae, bW, bX int32
	var x, bY, bZ, aQ, aR, b0, aS, b1, o, b2, b3, b4, af, C, b5, aT int32
	var b6, aU, b7, b8, b9, aV, aW, aX, ca, cb, cc, cd, ag, ce, cf, aY int32
	var cg, aZ, ch, ci, cj, c int32
	_ = cc
	j = 0
	a0 = m.G0
	p = a0 - 16
	m.G0 = p
	D = 8481361
	E = 4
	g = 5381
	d = j
	t = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = E + t
	if uint32(ah) < 8 {
		goto y
	}
	k = 33
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	g = (((((((g*k+a1)*k+a2)*k+a3)*k+a4)*k+a5)*k+a6)*k+a7)*k + a8
	d = d + 8
	t = t + -8
	goto x
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
z:
	if u == 0 {
		c = j
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bk != 6 {
		c = j
		goto a
	}
	N = 8483235
	O = 13
	as = 0
	h = 5381
	e = as
	v = as
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = O + v
	if uint32(at) < 8 {
		goto B
	}
	l = 33
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	h = (((((((h*l+bl)*l+bm)*l+bn)*l+bo)*l+bp)*l+bq)*l+br)*l + bs
	e = e + 8
	v = v + -8
	goto A
y:
	q = D - t
	switch ah {
	default:
		K = g
	case 1:
		goto C
	case 2:
		am = g
		J = q
		goto f
	case 3:
		goto D
	case 4:
		ak = g
		H = q
		goto g
	case 5:
		goto E
	case 6:
		ai = g
		F = q
		goto h
	case 7:
		goto F
	}
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = ap + (bg|K)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != -1 {
		goto I
	}
	u = 0
J:
	goto z
i:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	K = an*33 + bf
	goto G
f:
	be = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	an = am*33 + be
	ao = J + 1
	goto i
j:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	am = al*33 + bd
	J = I + 1
	goto f
g:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	al = ak*33 + bc
	I = H + 1
	goto j
k:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ak = aj*33 + bb
	H = G + 1
	goto g
h:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aj = ai*33 + ba
	G = F + 1
	goto k
F:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	ai = g*33 + a9
	F = D - t + 1
	goto h
C:
	an = g
	ao = q
	goto i
D:
	al = g
	I = q
	goto j
E:
	aj = g
	G = q
	goto k
I:
	y = ap + ar
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bh != K|-2147483648 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if L == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bi != E {
		goto c
	}
	m.StepsLeft = b - 1
	bj = Fn7207(m, L+16, D, E)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		u = y
		goto J
	}
c:
	aq = y + 12
	goto H
K:
	if A == 0 {
		c = j
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bE != 4 {
		c = j
		goto a
	}
	W = 8485030
	X = 8
	aE = 0
	i = 5381
	f = aE
	w = aE
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = X + w
	if uint32(aF) < 8 {
		goto M
	}
	n = 33
	bF = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	i = (((((((i*n+bF)*n+bG)*n+bH)*n+bI)*n+bJ)*n+bK)*n+bL)*n + bM
	f = f + 8
	w = w + -8
	goto L
B:
	r = N - v
	switch at {
	default:
		U = h
	case 1:
		goto N
	case 2:
		ay = h
		T = r
		goto l
	case 3:
		goto O
	case 4:
		aw = h
		R = r
		goto m
	case 5:
		goto P
	case 6:
		au = h
		P = r
		goto n
	case 7:
		goto Q
	}
R:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aB + (bA|U)<<2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != -1 {
		goto T
	}
	A = 0
U:
	goto K
o:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	U = az*33 + bz
	goto R
l:
	by = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	az = ay*33 + by
	aA = T + 1
	goto o
p:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	ay = ax*33 + bx
	T = S + 1
	goto l
m:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	ax = aw*33 + bw
	S = R + 1
	goto p
q:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aw = av*33 + bv
	R = Q + 1
	goto m
n:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	av = au*33 + bu
	Q = P + 1
	goto q
Q:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	au = h*33 + bt
	P = N - v + 1
	goto n
N:
	az = h
	aA = r
	goto o
O:
	ax = h
	S = r
	goto p
P:
	av = h
	Q = r
	goto q
T:
	z = aB + aD
	bB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bB != U|-2147483648 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bC != O {
		goto d
	}
	m.StepsLeft = b - 1
	bD = Fn7207(m, V+16, N, O)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		A = z
		goto U
	}
d:
	aC = z + 12
	goto S
V:
	if x == 0 {
		c = j
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bY != 6 {
		c = j
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	switch bZ + -1 {
	case 0, 1:
		goto W
	case 2:
		goto X
	default:
		c = j
		goto a
	}
M:
	s = W - w
	switch aF {
	default:
		ad = i
	case 1:
		goto Y
	case 2:
		aK = i
		ac = s
		goto r
	case 3:
		goto Z
	case 4:
		aI = i
		aa = s
		goto s
	case 5:
		goto aa
	case 6:
		aG = i
		Y = s
		goto t
	case 7:
		goto ab
	}
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = aN + (bU|ad)<<2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != -1 {
		goto ae
	}
	x = 0
af:
	goto V
u:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	ad = aL*33 + bT
	goto ac
r:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aL = aK*33 + bS
	aM = ac + 1
	goto u
v:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	aK = aJ*33 + bR
	ac = ab + 1
	goto r
s:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aJ = aI*33 + bQ
	ab = aa + 1
	goto v
w:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aI = aH*33 + bP
	aa = Z + 1
	goto s
t:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aH = aG*33 + bO
	Z = Y + 1
	goto w
ab:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	aG = i*33 + bN
	Y = W - w + 1
	goto t
Y:
	aL = i
	aM = s
	goto u
Z:
	aJ = i
	ab = s
	goto v
aa:
	aH = i
	Z = s
	goto w
ae:
	B = aN + aP
	bV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bV != ad|-2147483648 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if bW != X {
		goto e
	}
	m.StepsLeft = b - 1
	bX = Fn7207(m, ae+16, W, X)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		x = B
		goto af
	}
e:
	aO = B + 12
	goto ad
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[47]))
	if aV != 0 {
		aW = aV
		goto ag
	}
	aW = 9004296
ag:
	m.StepsLeft = b - 1
	aX = Fn874(m, b8+16, aW)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if aX == 0 {
		c = b9
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	cc = Fn3473(m, p, cb)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ag+-16))) = aX
	*(*int32)(unsafe.Add(a, uint32(ag+-20))) = 3
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+-24))) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	cg = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = 0
	m.StepsLeft = b - 1
	ch = Fn897(m, cf, aY+16, cg, aZ, p, aZ)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, p)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	c = ch
	goto a
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = 16
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = b - 1
	o = Fn5301(m, aQ+aR, b0, 8570557, 1, aS+aR, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	af = 0
	m.StepsLeft = b - 1
	C = Fn897(m, b3, o+16, b4, af, af, af)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aT&64 != 0 {
		c = C
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		c = C
		goto a
	}
	if aT&128 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
	c = C
	goto a
b:
	m.StepsLeft = b
	return 0
ah:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	c = C
	goto a
}
func Fn953(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, c, g, w, h, x, y, l, z, A, i, B, C, n, D int32
	var E, j, F, G, o, H, I, k, J, K, p, L, N, d, e, q int32
	var r, s, t, O, P, u, Q, R, S, T, U, V int32
	f = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(g+-5) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = 1
	r = f
	s = 0
e:
	t = 0
	m.StepsLeft = b - 1
	Fn3421(m, q, r, t, t, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	u = Fn842(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn952(m, c+16, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto f
d:
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 4 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
h:
	i = l0 + 64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B != 4 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
j:
	if g == 2 {
		goto b
	}
	j = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F != 4 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
l:
	if g != 4 {
		goto b
	}
	k = l0 + 96
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if J != 4 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto b
a:
	m.StepsLeft = b
	return
c:
	q = 9
	r = d
	s = e
	goto e
g:
	l = 1
	m.StepsLeft = b - 1
	z = Fn3446(m, h, c+12, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = l
		e = h
		goto c
	}
	goto h
i:
	n = 2
	m.StepsLeft = b - 1
	D = Fn3446(m, i, c+8, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = n
		e = i
		goto c
	}
	goto j
k:
	o = 3
	m.StepsLeft = b - 1
	H = Fn3446(m, j, c+4, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		d = o
		e = j
		goto c
	}
	goto l
m:
	p = 4
	m.StepsLeft = b - 1
	L = Fn3446(m, k, c, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	d = p
	e = k
	goto c
}
func Fn988(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, e, p, V, q, W, g, X, r, s, t, u, Y, Z, f, aa int32
	var ab, ac, h, d, v, ad, ae, w, c, x, y, z, i, j, A, B int32
	var C, D, E, F, k, l, G, H, I, J, K, L, af, N, n, o int32
	var O, P, Q, R, S, T, ag, ah, ai int32
	U = m.G0
	e = U - 16
	m.G0 = e
	p = 1
	V = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if V == p {
		goto d
	}
	q = 1
	m.StepsLeft = a - 1
	Fn3420(m, q, q)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	g = 0
	r = p
	s = g
	t = g
	u = g
e:
	m.StepsLeft = a - 1
	Fn3421(m, r, s, 0, u, t)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
g:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = Z + -16
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn985(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(b, uint32(f)+16))
	h = ab
	d = ac
	v = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if ad&4 == 0 {
		goto i
	}
	w = d + 16
	c = v
j:
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if x == 0 {
		goto a
	}
	if x == 10 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch y + -1 {
	case 0:
		goto k
	case 1, 2, 4:
		goto b
	case 3:
		goto l
	case 5:
		goto m
	default:
	}
	if y != 11 {
		goto b
	}
	z = c + 16
	i = z
	j = 8471665
	A = 11
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if B != C {
		goto o
	}
	D = 1
	E = A + -1
	if E != 0 {
		i = i + D
		j = j + D
		A = E
		goto n
	}
	F = 0
p:
	if F == 0 {
		goto a
	}
	k = z
	l = 8471597
	G = 11
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if H != I {
		goto r
	}
	J = 1
	K = G + -1
	if K != 0 {
		k = k + J
		l = l + J
		G = K
		goto q
	}
	L = 0
s:
	if L != 0 {
		goto b
	}
a:
	h = h + -1
	d = w
	v = c
	goto h
d:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if X == 7 {
		goto g
	}
	r = 9
	s = 1
	t = l0 + 48
	u = 6
	goto e
c:
	m.StepsLeft = a
	return
i:
	ae = *(*int32)(unsafe.Add(b, uint32(d)+20))
	w = d + 24
	c = ae
	goto j
b:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn923(m, ah, c, d)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto a
l:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if ag == 1937334628 {
		goto a
	}
	goto b
m:
	n = c + 16
	o = 8401557
	O = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if P != Q {
		goto u
	}
	R = 1
	S = O + -1
	if S != 0 {
		n = n + R
		o = o + R
		O = S
		goto t
	}
	T = 0
v:
	if T != 0 {
		goto b
	}
	goto a
k:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	N = af + -100
	if 21 < uint32(N) {
		goto b
	}
	if int32(1)<<(uint(N)%32)&2130485 == 0 {
		goto b
	}
	goto a
o:
	F = B - C
	goto p
r:
	L = H - I
	goto s
u:
	T = P - Q
	goto v
}
func Fn1041(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, c, h, i, x, d, y, j, k, z, A, l, n, o, p int32
	var B, C, e, D, E, q, f, F, G, r, H, I, s, J, K, t int32
	var L, u, v int32
	_ = L
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) < 2 {
		goto f
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = i
	n = g
	o = 0
g:
	p = 0
	m.StepsLeft = b - 1
	Fn3421(m, l, n, p, p, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	if e == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if D == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if E&1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	if q != 0 {
		goto i
	}
	f = 0
j:
	F = *(*int32)(unsafe.Add(a, _consts[52]))
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8561353, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = C
	goto d
f:
	if h == 0 {
		goto c
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 4 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = j
	goto d
a:
	m.StepsLeft = b
	return
n:
	k = 1
	m.StepsLeft = b - 1
	z = Fn3446(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto m
	}
	l = 9
	n = k
	o = d
	goto g
e:
	I = *(*int32)(unsafe.Add(a, _consts[53]))
	if I == 0 {
		t = e
		goto o
	}
	s = 0
	m.StepsLeft = b - 1
	Fn6840(m, s, 2, 8410029, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = K
o:
	L = 112
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = t
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
i:
	f = q + 16
	goto j
k:
	r = 0
	m.StepsLeft = b - 1
	Fn6840(m, r, 2, 8403440, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
}
func Fn1108(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, i, A, d, e, B, C, j, D, E, f, F, G, k int32
	var H, I, g, J, K, l, L, N, n, o, p, q, r, s, t, u int32
	var v, O, w, P, Q, R, S, T, U, h, V, W, x int32
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 3 {
		goto f
	}
	i = 3
	m.StepsLeft = b - 1
	Fn3420(m, i, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	s = 1
	t = d
	u = d
	v = d
g:
	m.StepsLeft = b - 1
	Fn3421(m, s, u, 0, t, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4294967260 < uint32(w+-37) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560798, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
j:
	f = l0 + 64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
l:
	g = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J != 4 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	goto c
a:
	m.StepsLeft = b
	return
d:
	s = 9
	t = p
	u = q
	v = r
	goto g
i:
	j = 1
	m.StepsLeft = b - 1
	D = Fn3453(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto j
	}
	p = 4
	q = j
	r = e
	goto d
e:
	p = 0
	q = n
	r = o
	goto d
k:
	k = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		n = k
		o = f
		goto e
	}
	goto l
m:
	l = 3
	m.StepsLeft = b - 1
	L = Fn3446(m, g, c+4, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	n = l
	o = g
	goto e
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4294967260 < uint32(Q+-37) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560798, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1098(m, S, w, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = Fn1100(m, c+16, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W&64 != 0 {
		goto o
	}
	x = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
o:
	x = 6
	goto p
}
func Fn1189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, s, h, t, i, d, u, v, L, j, N, O, w, e, k int32
	var x, y, P, l, z, n, A, o, f, B, C, Q, p, R, S, D int32
	var g, q, E, F, T, r, U, G, H, I, J int32
	K = m.G0
	c = K - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < h {
			O = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(O)
			w = c + 31
			e = h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = w + -1
				x = 10
				y = base.I32_div_u_s(e, x)
				P = e - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(P)
				if 9 < uint32(e) {
					w = k
					e = y
					continue
				}
				break
				break
			}
			l = k
		} else {
			t = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(t)
			i = c + 30
			d = t - h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				u = 10
				v = base.I32_div_u_s(d, u)
				L = d - v*u | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(L)
				j = i + -1
				if 9 < uint32(d) {
					i = j
					d = v
					continue
				}
				break
				break
			}
			N = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(N)
			l = j
		}
	} else {
		l = s + 16
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if z == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < n {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(S)
			D = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = D + -1
				E = 10
				F = base.I32_div_u_s(g, E)
				T = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(T)
				if 9 < uint32(g) {
					D = q
					g = F
					continue
				}
				break
				break
			}
			r = q
		} else {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(A)
			o = c + 18
			f = A - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				Q = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(Q)
				p = o + -1
				if 9 < uint32(f) {
					o = p
					f = C
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(R)
			r = p
		}
	} else {
		r = z + 16
	}
	U = *(*int32)(unsafe.Add(b, _consts[54]))
	if U != 0 {
	} else {
		*(*int32)(unsafe.Add(b, _consts[54])) = 28034768
	}
	m.StepsLeft = a - 1
	G = Fn7213(m, l, r)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		J = G
	} else {
		H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		J = base.B2i32(uint32(I) < uint32(H)) - base.B2i32(uint32(H) < uint32(I))
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return J
}
func Fn1220(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, s, t, d, u, h, v, w, x, e, y, z, A int32
	var B, C, D, E, F, G, f, i, j, k, l, H, I, J, K, g int32
	var n, o int32
	var L, N, O, P int64
	_, _ = s, A
	p = m.G0
	b = p - 48
	m.G0 = b
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[55])) = 2
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	*(*int32)(unsafe.Add(a, _consts[57])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	m.StepsLeft = c - 1
	s = Fn4816(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d&254 != 2 {
		l = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if u != 0 {
		e = d
		goto c
	}
	h = 0
	m.StepsLeft = c - 1
	Fn6840(m, h, 8192, 8448440, h)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e = x
c:
	if e&255 != 2 {
		l = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	m.StepsLeft = c - 1
	A = Fn4816(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 4 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	f = D
e:
	i = -1
	if i < f {
		goto f
	}
	j = 1
g:
	if f != 0 {
		goto h
	}
	k = 0
i:
	o = k
j:
	m.G0 = b + 48
	m.StepsLeft = c
	return o
a:
	m.StepsLeft = c
	return 0
b:
	if l&255 != 4 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	g = H
l:
	n = 0
	o = base.B2i32(n < g) - base.B2i32(g < n)
	goto j
d:
	m.StepsLeft = c - 1
	E = Fn5109(m, b, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = E
	goto e
f:
	j = i
	goto g
h:
	k = j
	goto i
k:
	m.StepsLeft = c - 1
	I = Fn5109(m, b, 0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = I
	goto l
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, h, i, y, f, j, z, A, k, B, l, n, C, D int32
	var E, F, G, H, I, o, J, K, g, p, L, N, q, O, r, s int32
	var P, Q, t, R, u, S, c int32
	var v, T, e float64
	w = m.G0
	d = w - 32
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x + -4 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(h)
	c = 4
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
c:
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	t = 0
	m.StepsLeft = b - 1
	Fn3433(m, l1, 8508758, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = t
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f != 0 {
		goto h
	}
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	n = 0
	m.StepsLeft = b - 1
	Fn6840(m, n, 2, 8555456, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	if D != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = 4
	goto a
d:
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = v
	e = v
	goto c
g:
	m.StepsLeft = b - 1
	E = Fn5176(m, i, l2, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	switch E + -4 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K == 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g != 0 {
		goto m
	}
	r = 0
n:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	s = 0
	m.StepsLeft = b - 1
	Fn6840(m, s, 2, 8505704, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	if Q != 0 {
		c = s
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = 6
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == 1 {
		k = j
		goto o
	}
	m.StepsLeft = b - 1
	A = Fn4802(m, f)
	a = m.M
	b = m.StepsLeft
	k = A
o:
	m.StepsLeft = b - 1
	B = Fn4808(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = B
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = T
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 1 {
		goto p
	}
	o = 4
q:
	c = o
	goto a
p:
	o = 7
	goto q
m:
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if L == 1 {
		q = p
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn4802(m, g)
	a = m.M
	b = m.StepsLeft
	q = N
r:
	m.StepsLeft = b - 1
	O = Fn4808(m, q, l1)
	a = m.M
	b = m.StepsLeft
	r = O
	goto n
f:
	if base.F64_eq(e, e) != 0 {
		c = 5
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn3433(m, l1, 8508720, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = u
	goto a
}
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, j, S, y, k, z, l, f, A, B, T, n, U, V, C int32
	var g, o, D, E, W, p, q, d, r, X, F, s, G, t, h, H int32
	var I, Y, u, Z, aa, J, i, v, K, L, ab, w, x, e, ac, N int32
	var O, P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j == 0 {
		y = c + 31
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < k {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			C = y
			g = k
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = C + -1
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
		} else {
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
				n = l + -1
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
		}
		q = p
		d = y - p
	} else {
		S = *(*int32)(unsafe.Add(b, uint32(j)+12))
		q = j + 16
		d = S
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r == 0 {
		F = c + 19
		s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < s {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			J = F
			i = s
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = J + -1
				K = 10
				L = base.I32_div_u_s(i, K)
				ab = i - L*K | 48
				*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ab)
				if 9 < uint32(i) {
					J = v
					i = L
					continue
				}
				break
				break
			}
			w = v
		} else {
			G = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(G)
			t = c + 18
			h = G - s
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				H = 10
				I = base.I32_div_u_s(h, H)
				Y = h - I*H | 48
				*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(Y)
				u = t + -1
				if 9 < uint32(h) {
					t = u
					h = I
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(Z)
			w = u
		}
		x = w
		e = F - w
	} else {
		X = *(*int32)(unsafe.Add(b, uint32(r)+12))
		x = r + 16
		e = X
	}
	if q != x {
		ac = base.B2i32(uint32(d) < uint32(e))
		if uint32(d) < uint32(e) {
			N = d
		} else {
			N = e
		}
		m.StepsLeft = a - 1
		O = Fn7207(m, q, x, N)
		b = m.M
		a = m.StepsLeft
		if O != 0 {
			P = O
		} else {
			P = base.B2i32(uint32(e) < uint32(d)) - ac
		}
		Q = P
	} else {
		Q = 0
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return Q
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, c, h, O, u, i, v, j, d, w, x, P, k, Q, R, y int32
	var e, l, z, A, S, n, B, C, o, T, D, p, E, q, f, F int32
	var G, U, r, V, W, H, g, s, I, J, X, t, K, L, Y int32
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < i {
			R = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(R)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y + -1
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
		} else {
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
				k = j + -1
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
		}
		B = n
		C = u - n
	} else {
		O = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = O
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o == 0 {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < p {
			W = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(W)
			H = D
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H + -1
				I = 10
				J = base.I32_div_u_s(g, I)
				X = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(X)
				if 9 < uint32(g) {
					H = s
					g = J
					continue
				}
				break
				break
			}
			t = s
		} else {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			q = c + 18
			f = E - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				U = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(U)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = G
					continue
				}
				break
				break
			}
			V = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
			t = r
		}
		K = t
		L = D - t
	} else {
		T = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = T
	}
	m.StepsLeft = a - 1
	Y = Fn1116(m, B, C, K, L, base.B2i32(l2 != 0))
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return Y
}
func Fn1353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, c, j, W, C, k, D, l, f, E, F, X, n, Y, Z, G int32
	var g, o, H, I, aa, p, q, d, r, ab, J, s, K, t, h, L int32
	var N, ac, u, ad, ae, O, i, v, P, Q, af, w, x, e, ag, R int32
	var y, z, A, ah, ai, S, T, U, B int32
	V = m.G0
	c = V - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(j)+12))
	q = j + 16
	d = W
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(r)+12))
	x = r + 16
	e = ab
e:
	if q != x {
		goto f
	}
	B = 0
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return B
b:
	C = c + 31
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if -1 < k {
		goto g
	}
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(D)
	l = c + 30
	f = D - k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 10
	F = base.I32_div_u_s(f, E)
	X = f - F*E | 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(X)
	n = l + -1
	if 9 < uint32(f) {
		l = n
		f = F
		goto h
	}
	Y = 45
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(Y)
	p = n
i:
	q = p
	d = C - p
	goto c
g:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(Z)
	G = C
	g = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = G + -1
	H = 10
	I = base.I32_div_u_s(g, H)
	aa = g - I*H | 48
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(aa)
	if 9 < uint32(g) {
		G = o
		g = I
		goto j
	}
	p = o
	goto i
d:
	J = c + 19
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if -1 < s {
		goto k
	}
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(K)
	t = c + 18
	h = K - s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 10
	N = base.I32_div_u_s(h, L)
	ac = h - N*L | 48
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(ac)
	u = t + -1
	if 9 < uint32(h) {
		t = u
		h = N
		goto l
	}
	ad = 45
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(ad)
	w = u
m:
	x = w
	e = J - w
	goto e
k:
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ae)
	O = J
	i = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = O + -1
	P = 10
	Q = base.I32_div_u_s(i, P)
	af = i - Q*P | 48
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(af)
	if 9 < uint32(i) {
		O = v
		i = Q
		goto n
	}
	w = v
	goto m
f:
	ag = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto o
	}
	R = e
p:
	y = q
	z = x
	A = R
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	S = 1
	m.StepsLeft = a - 1
	T = Fn7086(m, ah)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	U = Fn7086(m, ai)
	b = m.M
	a = m.StepsLeft
	if T == U {
		y = y + S
		z = z + S
		A = A + -1
		goto q
	}
	B = T - U
	goto a
o:
	R = d
	goto p
r:
	B = base.B2i32(uint32(e) < uint32(d)) - ag
	goto a
}
func Fn1362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, h, A, i, j, d, B, e, C, D, k, E, F, f int32
	var G, l, n, H, I, J, g, o, K, p, L, N, O, P, q, Q int32
	var R, S, r, T, s, t, u, v, w, x, U int32
	var V int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 2 {
		goto e
	}
	h = 2
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	u = 1
	v = i
	w = i
f:
	x = 0
	m.StepsLeft = b - 1
	Fn3421(m, u, v, x, x, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j+-12)))
	B = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 4 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
h:
	f = l0 + 64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G != 4 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	g = l
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o <= g {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560638, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	u = 9
	v = s
	w = t
	goto f
g:
	k = 1
	m.StepsLeft = b - 1
	E = Fn3446(m, e, c+28, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		s = k
		t = e
		goto c
	}
	goto h
i:
	n = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, f, c+24, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		s = n
		t = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = J
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(B)+8))
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c+8, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = q + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(V)>>1)), float64(4.656612873077393e-10)), base.F64_add(base.F64_sub(base.F64_convert_i32_s(Q), base.F64_convert_i32_s(q)), float64(1))))
l:
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto b
d:
	m.StepsLeft = b - 1
	R = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, o, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto l
}
func Fn1389(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, c, g, y, p, h, z, A, q, r, s, B, C, i, j int32
	var D, t, u, E, F, k, l, n, o, G, H, v, I, J, K, L int32
	var d, e, w, N int32
	f = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 3 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 0
	k = 1
	l = f
	n = p
	o = p
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, l, 0, n, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(N)
	goto k
e:
	K = 11165652
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[65])) = L
	d = 1
	e = 11165664
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 624 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d + (int32(uint32(w)>>30)^w)*1812433253
	d = d + 1
	e = e + 4
	goto l
b:
	m.StepsLeft = b - 1
	Fn1131(m, 11165652)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504277, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	if i != 0 {
		goto b
	}
	goto e
g:
	if v == 1 {
		goto n
	}
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = H
	goto g
j:
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	goto b
a:
	m.StepsLeft = b
	return
p:
	h = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z + -1 {
	case 0:
		q = 0
		r = 1
		goto h
	default:
	case 3:
		goto q
	}
	s = 1
	m.StepsLeft = b - 1
	B = Fn3446(m, h, c+12, s)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto r
	}
	k = 9
	l = s
	n = 1
	o = h
	goto c
i:
	if g != 2 {
		goto f
	}
	j = l0 + 64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 4 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	v = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	i = r
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	q = A
	r = 0
	goto h
r:
	i = 0
	goto i
s:
	u = 2
	m.StepsLeft = b - 1
	E = Fn3446(m, j, c+8, u)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto o
	}
	k = 9
	l = u
	n = 0
	o = j
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[66])) = 624
	m.StepsLeft = b - 1
	Fn1126(m, K)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1412(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, r, R, s, S, t, n, T, u, v, U, V, w, x, y int32
	var z, W, X, d, Y, A, B, C, c, Z, j, aa, k, ab, D, l int32
	var ac, o, f, E, F, G, H, p, I, J, K, q, L, N, ad, h int32
	var g, i, ae, O, P, af int32
	Q = m.G0
	e = Q - 16
	m.G0 = e
	r = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == r {
		goto g
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	w = t
	x = r
	y = t
h:
	z = 0
	m.StepsLeft = b - 1
	Fn3421(m, x, w, z, z, y)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	switch d + -131072 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49:
		goto b
	case 45:
		goto i
	default:
	}
	if uint32(d+-327680) < 4 {
		goto b
	}
	if uint32(d+-65536) < 2 {
		goto b
	}
	if d == 14 {
		goto b
	}
	if d == 262159 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8499117, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = X
	goto f
g:
	n = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 4 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	d = u
	goto f
a:
	m.StepsLeft = b
	return
k:
	v = 1
	m.StepsLeft = b - 1
	U = Fn3446(m, n, e+12, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto j
	}
	w = v
	x = 9
	y = n
	goto h
b:
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	if A != 0 {
		C = A
		goto l
	}
	B = 28034768
	*(*int32)(unsafe.Add(a, _consts[54])) = B
	C = B
l:
	m.StepsLeft = b - 1
	c = Fn7090(m, d, C)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto e
	}
	if c&3 == 0 {
		f = c
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z != 0 {
		goto m
	}
	g = c - c
n:
	m.StepsLeft = b - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	P = i + 16
	if g == O {
		goto o
	}
	base.MemoryCopy(m, P, c, g)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(P+g))) = uint8(af)
	goto e
d:
	g = h - c
	goto n
c:
	E = f + -5
	F = f + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	p = F + G
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = p
		goto p
	}
	K = H
	q = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		K = N
		q = q + L
		goto q
	}
	h = N
	goto d
m:
	j = c + 1
	if j&3 == 0 {
		f = j
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa == 0 {
		h = j
		goto d
	}
	k = c + 2
	if k&3 == 0 {
		f = k
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 0 {
		h = k
		goto d
	}
	D = 3
	l = c + D
	if l&D == 0 {
		f = l
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac == 0 {
		h = l
		goto d
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto d
	}
	f = o
	goto c
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, f, l, c, g, h, T, p, U, z, A, B, C, q, V, D int32
	var E, r, s, t, n, F, e, W, G, o, H, X, i, j, u, I int32
	var v, w, x, J, K, L, N, O, y, P, d, k, Y, Q, R, Z int32
	var aa int32
	_ = V
	S = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if S != 0 {
		goto g
	}
	f = l0
	l = l1
	c = l0
	g = l0
	h = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if T == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn7141(m, 0, c, l)
	b = m.M
	a = m.StepsLeft
	switch p {
	case 0:
		goto b
	case 1:
		goto i
	default:
	}
	if -1 < p {
		D = p
		goto j
	}
	q = 0
	m.StepsLeft = a - 1
	V = Fn7141(m, q, q, q)
	b = m.M
	a = m.StepsLeft
	D = 1
j:
	if h != 0 {
		goto k
	}
	E = c
l:
	r = E
	s = g
	t = 1
	n = D
d:
	f = r
	l = l - n
	c = c + n
	g = s
	h = t
	goto h
m:
	aa = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a
	return aa
a:
	u = j - i
	if l2 == 0 {
		d = u
		goto e
	}
	if uint32(u) <= uint32(l3) {
		d = u
		goto e
	}
	I = j - l3
	v = 0
	if l3 == v {
		y = v
		goto f
	}
	w = I
	x = l2
	J = l3
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if K != L {
		goto o
	}
	N = 1
	O = J + -1
	if O != 0 {
		w = w + N
		x = x + N
		J = O
		goto n
	}
	y = v
f:
	if y != 0 {
		goto p
	}
	P = I
q:
	d = P - i
e:
	m.StepsLeft = a - 1
	k = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = d
	Q = 0
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = Q
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	R = k + 16
	if d == Q {
		goto s
	}
	base.MemoryCopy(m, R, i, d)
s:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(R+d))) = uint8(Z)
	m.StepsLeft = a
	return k
g:
	e = l1 + l0 + -1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(l0) {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if W == 47 {
		e = e + -1
		goto t
	}
	G = e + 1
	o = e + 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(o) <= uint32(l0) {
		i = l0
		j = G
		goto a
	}
	H = o + -1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if X != 47 {
		o = H
		goto u
	}
	i = o + 0
	j = G
	goto a
b:
	if h == 1 {
		goto v
	}
	F = g
w:
	i = f
	j = F
	goto a
c:
	if h != 0 {
		goto x
	}
	B = c
y:
	C = 1
	r = B
	s = g
	t = C
	n = C
	goto d
i:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if U != 47 {
		goto c
	}
	z = 1
	if h == z {
		goto z
	}
	A = g
A:
	r = f
	s = A
	t = 0
	n = z
	goto d
z:
	A = c
	goto A
x:
	B = f
	goto y
k:
	E = f
	goto l
v:
	F = c
	goto w
o:
	y = K - L
	goto f
p:
	P = j
	goto q
r:
	m.StepsLeft = a
	return 0
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, l, E, g, d, F, G, n, H, I, J, o, p, q, e int32
	var K, L, r, N, O, P, s, t, u, f, Q, v, w, R, x, S int32
	var T, U, h, i, V, W, y, X, j, k, z, A, B, C, Y int32
	D = m.G0
	c = D - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967293 < uint32(l+-5) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	z = 1
	A = g
	B = g
	C = g
g:
	m.StepsLeft = b - 1
	Fn3421(m, z, C, 0, A, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch F + -6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	n = 1
	m.StepsLeft = b - 1
	H = Fn3453(m, d, c+12, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = d
		k = n
		goto b
	}
	q = 0
k:
	e = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch K + -6 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	r = 2
	m.StepsLeft = b - 1
	N = Fn3453(m, e, c+8, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = e
		k = r
		goto b
	}
	u = 0
n:
	f = l0 + 80
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch Q + -6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	x = 3
	m.StepsLeft = b - 1
	S = Fn3453(m, f, c+4, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		j = f
		k = x
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = 0
	i = U
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 3 {
		goto q
	}
	y = l0 + 96
r:
	m.StepsLeft = b - 1
	Fn1496(m, l1, q, V, u, W, h, i, y, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	z = 9
	A = 26
	B = j
	C = k
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	q = p
	goto k
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	o = J
	p = 0
	goto d
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 0
	p = G
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	u = t
	goto n
l:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	s = P
	t = 0
	goto e
m:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	t = L
	goto e
p:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	h = R
	i = w
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = 0
	i = v
	goto c
q:
	y = 0
	goto r
}
func Fn1517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, n, C, o, D, h, i, E, p, q, F, G, r, s, t int32
	var u, H, I, e, j, J, f, K, v, L, g, w, x, c, y, z int32
	var k, N, l, O, A int32
	B = m.G0
	d = B - 16
	m.G0 = d
	n = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == n {
		goto d
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	r = h
	s = n
	t = h
	u = h
e:
	m.StepsLeft = b - 1
	Fn3421(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	l = J
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O&64 != 0 {
		goto i
	}
	A = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto f
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = I
	goto b
d:
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	e = p
	goto b
a:
	m.StepsLeft = b
	return
l:
	q = 1
	m.StepsLeft = b - 1
	F = Fn3453(m, i, d+12, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	r = q
	s = 9
	t = i
	u = 4
	goto e
g:
	m.StepsLeft = b - 1
	f = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = f + g
	x = e + g
	if uint32(e+L+v) <= uint32(x) {
		goto n
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 25 < uint32((c+-97)&255) {
		goto o
	}
	if uint32(c&255) < 110 {
		goto p
	}
	y = -110
q:
	k = c + y + 97
c:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(k)
	g = g + 1
	goto m
n:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(N)
	l = f
	goto h
o:
	if 25 < uint32((c+-65)&255) {
		k = c
		goto c
	}
	if uint32(c&255) < 78 {
		goto r
	}
	z = -78
s:
	k = c + z + 65
	goto c
p:
	y = -84
	goto q
r:
	z = -52
	goto s
i:
	A = 6
	goto j
}
func Fn1524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, n, G, o, H, h, i, I, p, q, J, K, r, s, t int32
	var u, L, v, w, x, e, N, y, j, c, k, l, f, z, O, A int32
	var B, C, D, P, d, Q, R, S, E int32
	F = m.G0
	g = F - 16
	m.G0 = g
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == n {
		goto c
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	r = h
	s = n
	t = h
	u = h
d:
	m.StepsLeft = b - 1
	Fn3421(m, s, t, 0, r, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	e = Fn5419(m, x, 2, 24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	y = 16
	j = e + y
	c = 0
	k = x
	l = w + y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto g
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if f <= -1 {
		goto h
	}
	A = f
	B = 1
	C = c
i:
	*(*uint8)(unsafe.Add(a, uint32(j+C))) = uint8(A)
	D = c + B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	c = D
	k = k + -1
	l = l + 1
	goto f
c:
	i = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto j
	}
	v = i
	goto b
a:
	m.StepsLeft = b
	return
j:
	p = g + 12
	q = 1
	m.StepsLeft = b - 1
	J = Fn3453(m, i, p, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		v = p
		goto b
	}
	r = 4
	s = 9
	t = q
	u = i
	goto d
g:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(P)
	m.StepsLeft = b - 1
	d = Fn5417(m, e, c&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R & -513
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S&64 != 0 {
		goto k
	}
	E = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto e
h:
	z = 192
	O = int32(uint32(f&z)>>6) | z
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(O)
	A = f & 191
	B = 2
	C = c + 1
	goto i
k:
	E = 6
	goto l
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, q, h, k, E, F, l, G, i, j, n, H, I, J, K int32
	var r, L, s, N, O, P, Q, c, t, u, R, S, T, U, V, W int32
	var X, Y, d, v, w, Z, aa, ab, ac, ad, o, x, ae, y, af, ag int32
	var ah, ai, e, z, A, aj, ak, al, am, an, ao, ap, aq, f, B, C int32
	var ar, as, at, au, av, p int32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	g = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != D {
		goto m
	}
	if l2 == 3 {
		p = 1
		goto e
	}
	q = 1
	h = l0 + 23
	k = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(E) <= uint32(k) {
		p = q
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l1 != F {
		goto k
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	i = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != G {
		goto p
	}
	if l2+q == 3 {
		o = 1
		goto f
	}
	j = l0 + 23
	n = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(H) <= uint32(n) {
		o = 1
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l != I {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	m.StepsLeft = b - 1
	K = Fn1682(m, l0, J, l2+2)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto g
	}
r:
	j = j + 2
	n = n + 1
	goto q
e:
	m.StepsLeft = b
	return p
h:
	p = 0
	goto e
m:
	x = l0 + 55 + g<<1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if l1 != ae {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if l1 != af {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah != 0 {
		goto i
	}
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	e = l0 + 120
	z = ai + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + -1
	if A == 0 {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aj != y&255 {
		e = e + 12
		z = A
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto b
	}
	goto h
k:
	h = h + 2
	k = k + 1
	goto n
u:
	if o == 0 {
		goto h
	}
	goto k
f:
	goto u
g:
	o = 0
	goto f
p:
	r = l0 + 55 + i<<1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if l != L {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if l != N {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != 0 {
		goto j
	}
v:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	c = l0 + 120
	t = Q + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + -1
	if u == 0 {
		goto j
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R != s&255 {
		c = c + 12
		t = u
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto d
	}
	goto g
c:
	i = i + 1
	goto o
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	d = l0 + 217
	v = Y + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + -1
	if w == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != s&255 {
		d = d + 3
		v = w
		goto x
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad != 0 {
		goto g
	}
	goto c
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		goto c
	}
	goto d
a:
	g = g + 1
	goto l
b:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	f = l0 + 217
	B = aq + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ar != y&255 {
		f = f + 3
		B = C
		goto y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		goto h
	}
	goto a
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1688(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, y, z, A, ab, p, q, ac, ad, B, ae, af, C, ag, D int32
	var E, F, ah, ai, r, s, t, u, aj, g, G, ak, al, am, an, H int32
	var ao, I, ap, J, K, j, aq, ar, k, as, L, at, N, au, c, av int32
	var l, aw, n, ax, O, o, ay, v, e, P, Q, R, S, w, T, U int32
	var V, x, W, X, az, h, f, i, aA, Y, Z, aB int32
	_ = ak
	aa = m.G0
	d = aa - 16
	m.G0 = d
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = -3
	if uint32(A) < uint32(z+A) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	r = p
	s = y
	t = p
	u = p
e:
	m.StepsLeft = b - 1
	Fn3421(m, s, t, 0, r, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = g + -1
	if uint32(G) < 20 {
		goto l
	}
	ak = 11246776
	al = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if al&4 == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(am) <= uint32(g) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[71]))
	H = an + g<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ao != 0 {
		k = H
		goto h
	}
g:
	k = 0
h:
	if k == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if L != 0 {
		N = L
		goto i
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
k:
	q = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 4 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
p:
	C = 1
	if z == C {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ag + -2 {
	case 0:
		goto q
	case 1:
		D = C
		goto j
	default:
	}
	E = 2
	F = l0 + 64
	m.StepsLeft = b - 1
	ah = Fn3443(m, F, d+11, E)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	r = 2
	s = 9
	t = E
	u = F
	goto e
a:
	m.StepsLeft = b
	return
o:
	B = 1
	m.StepsLeft = b - 1
	ae = Fn3446(m, q, d+12, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto p
	}
	r = 0
	s = 9
	t = B
	u = q
	goto e
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(D)
	goto d
q:
	D = 0
	goto j
i:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	c = N + (au ^ 1)
	if c&3 == 0 {
		e = c
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if av != 0 {
		goto r
	}
	f = c - c
s:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Z = i + 16
	if f == Y {
		goto t
	}
	base.MemoryCopy(m, Z, c, f)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+f))) = uint8(aB)
	goto f
l:
	at = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[72])))
	N = at
	goto i
m:
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	ap = *(*int32)(unsafe.Add(a, _consts[73]))
	J = I + (ap|g)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto g
	}
	j = I + K
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aq != g {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ar == 0 {
		k = j
		goto h
	}
v:
	J = j + 12
	goto u
c:
	f = h - c
	goto s
b:
	P = e + -5
	Q = e + -4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 4
	S = P + R
	w = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = w
		goto w
	}
	V = S
	x = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	X = V + W
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if az != 0 {
		V = X
		x = x + W
		goto x
	}
	h = X
	goto c
r:
	l = c + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aw == 0 {
		h = l
		goto c
	}
	n = c + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax == 0 {
		h = n
		goto c
	}
	O = 3
	o = c + O
	if o&O == 0 {
		e = o
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ay == 0 {
		h = o
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto c
	}
	e = v
	goto b
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, p, q, r, s, i, t, u, j, f, k, v, e, g, l int32
	var w, n, o, x, y, z, A, h, B, D, E, F, G, d int32
	C = m.G0
	c = C - 8208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	if l1&1 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l3)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	if l1&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 0
c:
	*(*int32)(unsafe.Add(b, uint32(l3)+24)) = l2
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(l3)+12)) = l1 & -257
	q = 4096
	m.StepsLeft = a - 1
	r = Fn7206(m, l0, p, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto d
	}
	s = q
e:
	if s == 4096 {
		d = -3
		goto a
	}
	i = -1
	t = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if 2147483646 < uint32(t) {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 2147483646 < uint32(u) {
		d = i
		goto a
	}
	if uint32(2147483646-t) <= uint32(u) {
		d = i
		goto a
	}
	if l1&4096 == 0 {
		goto f
	}
	j = l0
	f = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c + 16 + f
	if 8189 < uint32(f) {
		h = k
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if v == 0 {
		h = k
		goto b
	}
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(v)
	j = j + 1
	f = f + 2
	goto g
a:
	m.G0 = c + 8208
	m.StepsLeft = a
	return d
d:
	s = r - l0
	goto e
b:
	B = 0
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(B)
	if l1&128 == B {
		goto h
	}
	m.StepsLeft = a - 1
	D = Fn1707(m, c+16, l3, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	d = D
	goto a
f:
	e = l0
	g = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = c + 16 + g
	if 8189 < uint32(g) {
		h = l
		goto b
	}
	w = e + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n == 92 {
		goto k
	}
	if n == 0 {
		h = l
		goto b
	}
	z = w
	A = n
l:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(A)
	e = z
	g = g + 2
	goto j
k:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if o != 0 {
		goto m
	}
	x = w
n:
	if o != 0 {
		goto o
	}
	y = 92
p:
	z = x
	A = y | 16384
	goto l
m:
	x = e + 2
	goto n
o:
	y = o
	goto p
h:
	m.StepsLeft = a - 1
	F = Fn1708(m, c+16, l3, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		d = F
		goto a
	}
i:
	m.StepsLeft = a
	return 0
}
func Fn1769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, r, I, J, K, i, L, j, N, s, k, O, n, e, t int32
	var u, v, w, o, x, y, z, p, A, B, P, g, f, h, Q, C int32
	var D, R, d, S, T, U, V, W, X, Y, E, Z, q, aa, ab, ac int32
	var ad, ae, F, af, ag, G, ah, l int32
	H = m.G0
	c = H - 80
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1767(m, r, l4, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J != 0 {
		goto g
	}
	l = -1
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
g:
	if l1&3 == 0 {
		e = l1
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto h
	}
	f = l1 - l1
i:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	if f == C {
		goto j
	}
	base.MemoryCopy(m, D, l1, f)
j:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 8386112020011577973
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	V = Fn4820(m, U, d, c+64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	E = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	q = -1
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if V != -1 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568355, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = q
	goto d
c:
	f = g - l1
	goto i
b:
	t = e + -5
	u = e + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto l
	}
	z = w
	p = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if P != 0 {
		z = B
		p = p + A
		goto m
	}
	g = B
	goto c
h:
	i = l1 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
		g = j
		goto c
	}
	s = 3
	k = l1 + s
	if k&s == 0 {
		e = k
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O == 0 {
		g = k
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		g = n
		goto c
	}
	e = n
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if F == 7 {
		goto n
	}
	if F != 0 {
		G = q
		goto f
	}
	l = q
	goto d
f:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = G
	goto d
n:
	af = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1761(m, af, l3)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = 0
	goto f
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, q, I, J, K, i, L, j, N, r, k, O, l, e, s int32
	var t, u, v, n, w, x, y, o, z, A, P, g, f, h, Q, B int32
	var C, R, d, S, T, U, V, W, X, Y, Z, aa, D, ab, ac, ad int32
	var ae, af, E, ag, F, p, ah, G int32
	H = m.G0
	c = H - 64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1767(m, q, l3, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J != 0 {
		goto f
	}
	G = 0
g:
	m.G0 = c + 64
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
f:
	if l1&3 == 0 {
		e = l1
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto h
	}
	f = l1 - l1
i:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f == B {
		goto j
	}
	base.MemoryCopy(m, C, l1, f)
j:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	V = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	X = Fn4820(m, W, d, c+48, 1, c+32)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if X != -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 16
	E = 0
	m.StepsLeft = b - 1
	Fn6840(m, E, 2, 8568562, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = E
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = p
	goto g
c:
	f = g - l1
	goto i
b:
	s = e + -5
	t = e + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto l
	}
	y = v
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P != 0 {
		y = A
		o = o + z
		goto m
	}
	g = A
	goto c
h:
	i = l1 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
		g = j
		goto c
	}
	r = 3
	k = l1 + r
	if k&r == 0 {
		e = k
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O == 0 {
		g = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto c
	}
	e = l
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if F&254 != 2 {
		p = 0
		goto e
	}
	p = base.B2i32(F == 3)
	goto e
}
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, q, J, K, L, i, N, j, O, r, k, P, l, e, s int32
	var t, u, v, n, w, x, y, o, z, A, Q, g, f, h, R, B int32
	var C, S, D, d, T, U, V, W, X, Y, Z, aa, ab, E, ac, ad int32
	var ae, af, ag, F, ah, G, p, ai, H int32
	I = m.G0
	c = I - 96
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1767(m, q, l4, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if K != 0 {
		goto f
	}
	H = 0
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return H
a:
	m.StepsLeft = b
	return 0
f:
	if l1&3 == 0 {
		e = l1
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L != 0 {
		goto h
	}
	f = l1 - l1
i:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f == B {
		goto j
	}
	base.MemoryCopy(m, C, l1, f)
j:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(S)
	D = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Y = Fn4820(m, X, d, c+80, 3, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	E = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if Y != -1 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 16
	F = 0
	m.StepsLeft = b - 1
	Fn6840(m, F, 2, 8568418, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = F
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = p
	goto g
c:
	f = g - l1
	goto i
b:
	s = e + -5
	t = e + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto l
	}
	y = v
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		y = A
		o = o + z
		goto m
	}
	g = A
	goto c
h:
	i = l1 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		g = j
		goto c
	}
	r = 3
	k = l1 + r
	if k&r == 0 {
		e = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if P == 0 {
		g = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto c
	}
	e = l
	goto b
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if G&254 != 2 {
		p = 0
		goto e
	}
	p = base.B2i32(G == 3)
	goto e
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, q, I, J, K, i, L, j, N, r, k, O, l, e, s int32
	var t, u, v, n, w, x, y, o, z, A, P, g, f, h, Q, B int32
	var C, R, d, S, T, U, V, W, X, Y, Z, aa, D, ab, ac, ad int32
	var ae, af, E, ag, F, p, ah, G int32
	H = m.G0
	c = H - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1767(m, q, l3, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J != 0 {
		goto f
	}
	G = 0
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
f:
	if l1&3 == 0 {
		e = l1
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto h
	}
	f = l1 - l1
i:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f == B {
		goto j
	}
	base.MemoryCopy(m, C, l1, f)
j:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	X = Fn4820(m, W, d, c+64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if X != -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 16
	E = 0
	m.StepsLeft = b - 1
	Fn6840(m, E, 2, 8568388, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = E
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = p
	goto g
c:
	f = g - l1
	goto i
b:
	s = e + -5
	t = e + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto l
	}
	y = v
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P != 0 {
		y = A
		o = o + z
		goto m
	}
	g = A
	goto c
h:
	i = l1 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
		g = j
		goto c
	}
	r = 3
	k = l1 + r
	if k&r == 0 {
		e = k
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O == 0 {
		g = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto c
	}
	e = l
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if F&254 != 2 {
		p = 0
		goto e
	}
	p = base.B2i32(F == 3)
	goto e
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, g, c, q, r, I, J, s, t, u, i, K, L, v, N, e int32
	var w, l, x, O, n, P, Q, R, y, S, z, A, T, d, B, U int32
	var h, V, W, X, Y, Z, C, D, j, aa, ab, ac, o, p, k, ad int32
	var ae, af, f int32
	var E, ag, F, ah, G, ai int64
	H = m.G0
	g = H - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto f
	}
	f = -1
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
f:
	q = -1
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == q {
		f = q
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I != 1 {
		z = r
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(s)
	t = J & 128
	if t == s {
		goto g
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	i = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = 12289
	v = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	w = -1
	if i == v {
		l = w
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	if 2147482 < uint64(F) {
		l = w
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(i)+8))
	G = 1000
	ai = base.I64_div_s(ah, G)
	l = base.I32_wrap_i64(ai + F*G)
e:
	m.StepsLeft = b - 1
	x = Fn6925(m, e+8, 1, l)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int16)(unsafe.Add(a, uint32(e)+14)))
	m.G0 = e + 16
	if 0 < x {
		goto h
	}
	n = x
i:
	if n != 0 {
		goto j
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(P)
j:
	if -1 < n {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	if Q == 27 {
		goto d
	}
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if R == 0 {
		goto l
	}
	if t != 0 {
		goto m
	}
	y = -1
n:
	f = y
	goto b
c:
	A = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	B = Fn6979(m, z, d+8, 1, A, d+4, d+2)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = B
	h = -1
p:
	m.G0 = d + 16
	if -1 < h {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[19]))
	if V == 6 {
		f = A
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	X = W | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(X)
a:
	f = h
	goto b
g:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ag == -1 {
		goto r
	}
	u = c + 8
s:
	i = u
	goto d
r:
	u = 0
	goto s
h:
	n = O
	goto i
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	z = S
	goto c
m:
	y = 0
	goto n
q:
	if h != 0 {
		goto t
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	Z = Y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(Z)
	f = 0
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = U
	goto p
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if D == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if j == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if aa&1 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ab + h
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto a
	}
	k = 0
	ad = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	Fn2929(m, o, 7, k, k, k, ad, ae, k)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, o, p, q, f, r, s, d, t, u, v, w, c int32
	var x, y, g, z, A, B, C, h, D, E, F, i, G, H, I int32
	var j int64
	if l1&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l2, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	if l1&2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == o {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
e:
	if l1&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l2, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
b:
	if l1&8 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(y) <= uint32(g) {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l2, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		c = x
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == t {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto b
c:
	if l1&16 == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h == D {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
l:
	if l1&32 == 0 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i == G {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l2, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
n:
	m.StepsLeft = b
	return
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
}
func Fn1864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, e, A, B, C, f, D, h, E, F, G, H, I, g, J int32
	var K, L, N, O, P, Q, c int32
	var R int64
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	j = Fn1867(m, l1, 1, l0, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn1867(m, l1, 2, l0+8, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn1867(m, l1, 16, l0+56, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn1867(m, l1, 32, l0+64, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s&4 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if t == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn1867(m, l1, 4, l0+32, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = d
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = R
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z&8 != 0 {
		goto d
	}
	e = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	A = Fn1867(m, l1, 0, e, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = C
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == e {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+8))
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(E) <= uint32(h) {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, l2, h)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l2, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = D
	goto j
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn1867(m, l1, 4, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
	goto c
d:
	m.StepsLeft = a - 1
	P = Fn1867(m, l1, 0, l0+40, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto b
h:
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = O | 8
	goto d
i:
	N = *(*int32)(unsafe.Add(b, uint32(e)+8))
	e = N
	goto g
k:
	g = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(g)+8))
	K = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, l2, g)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = J
	goto l
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
	m.StepsLeft = a
	return 0
}
func Fn1931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, h, i, r, s, t, u, v, j, k, d, w, x, l int32
	var y, n, z, A, B, C, D, E, e, f, F, G, H, I, J, K int32
	var o, L, N, O, P, Q, R, S, p int32
	_, _, _, _, _, _, _, _ = u, x, z, B, D, J, P, R
	g = 0
	q = m.G0
	c = q - 176
	m.G0 = c
	h = c + 92
	base.MemoryFill(m, h, g, int32(84))
	m.StepsLeft = a - 1
	i = Fn1890(m, h, l0, l0+l1, g, 9206484)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	if l3 != 0 {
		goto b
	}
	if i != 1 {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	u = Fn3385(m, t, 8506973, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	R = Fn1891(m, c+92, 9206484)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
g:
	m.G0 = c + 176
	m.StepsLeft = a
	return p
f:
	N = 0
	O = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	P = Fn3385(m, O, 8528987, N)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
e:
	if l2 == 0 {
		goto d
	}
	j = c + 8
	k = 0
	base.MemoryFill(m, j, k, int32(84))
	m.StepsLeft = a - 1
	d = Fn1903(m, j, c+92, l2, k, 9206484)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	if l3 != 0 {
		goto b
	}
	x = base.B2i32(d == 5)
	if d == 5 {
		goto i
	}
	l = 11247100
j:
	y = *(*int32)(unsafe.Add(b, uint32(l)))
	if d == 5 {
		goto k
	}
	n = 8528930
l:
	m.StepsLeft = a - 1
	z = Fn3385(m, y, n, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	D = Fn1866(m, c+92, 9206484)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+136))
	if f == 0 {
		goto c
	}
	if f == e {
		goto c
	}
	m.StepsLeft = a - 1
	F = Fn1932(m, e, f-e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	if l3 != 0 {
		goto b
	}
	H = 0
	I = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	J = Fn3385(m, I, 8490890, H)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn1891(m, c+92, 9206484)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryCopy(m, c+92, c+8, int32(84))
	goto d
i:
	l = 11247104
	goto j
k:
	n = 8479869
	goto l
c:
	m.StepsLeft = a - 1
	o = Fn1933(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.MemoryCopy(m, o, c+92, int32(84))
	p = o
	goto g
}
func Fn2201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, I, c, o, J, i, K, L, p, N, q, O, r, P int32
	var s, j, Q, R, t, k, S, u, e, l, n, v, T, U, w, V int32
	var x, y, z, A, B, C, D, E, W, d, F, X, Y, Z, aa, h int32
	var ab, f int32
	G = m.G0
	g = G - 16
	m.G0 = g
	m.StepsLeft = b - 1
	H = Fn2213(m, l1)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	c = I << 3
	if c+9953488 == 9953488 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	if o == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	if uint32(l4) < uint32(J&127) {
		goto b
	}
	if l4 != 0 {
		goto f
	}
	i = g + 12
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	if -1 < K {
		goto g
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	p = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	q = L<<(uint(p)%32) + N<<(uint(p)%32)
	O = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	j = q + 9994548
e:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = j
	k = Q
h:
	m.StepsLeft = b - 1
	Fn2219(m, l0, l2, l3, k)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == 0 {
		goto d
	}
	e = u
	l = t
	n = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		f = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	T = Fn2213(m, v)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U<<3)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(V)
	e = e + 8
	l = l + w
	n = n + -1
	goto i
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
d:
	f = 0
	goto a
b:
	if 11171 < uint32(l1+-44032) {
		goto j
	}
	x = l1 + 21504
	y = 65535
	z = x & y
	A = 28
	B = base.I32_div_u_s(z, A)
	C = x - B*A
	D = C & y
	if D != 0 {
		goto k
	}
	E = 2
l:
	m.StepsLeft = b - 1
	Fn2219(m, l0, l2, l3, E)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto d
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(F)
	X = base.I32_rem_u_s(B, int32(21))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X + 4449
	Y = base.I32_div_u_s(z, int32(588))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y | 4352
	if D != 0 {
		goto m
	}
	f = d + 16
	goto a
f:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	t = R<<2 + 9994544
	k = o
	goto h
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = r
		P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
		j = P<<2 + 9994544
		goto e
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	j = s
	goto e
c:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn2219(m, l0, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ab)
	f = h + 8
	goto a
k:
	E = 3
	goto l
m:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = (C + 4519) & 65535
	f = d + 24
	goto a
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, W, g, y, d, j, k, e, h, z, A, X, B, C, D, E int32
	var Y, F, G, H, I, J, K, L, Z, l, N, O, s, P, c, f int32
	var Q, R, aa, S, ab, ac, T, t, u, v, n, o, w, ad, ae, U int32
	var V, x, af, p, q, r, ag, ah, ai int32
	_, _ = Y, Z
	i = 0
	W = m.G0
	g = W - 128
	m.G0 = g
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = base.B2i32(y == i)
	j = i
	k = i
	e = i
	h = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 14 {
		goto e
	}
	z = l0 + k
	A = z + 2
	X = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if X != 0 {
		goto f
	}
	B = 1
	C = int32(*(*uint16)(unsafe.Add(b, uint32(z))))
	if C != 0 {
		goto g
	}
	D = d + B
h:
	if C != 0 {
		goto i
	}
	E = h
j:
	H = D
	I = j
	J = e
	K = E
k:
	d = H
	j = I
	k = k + 2
	e = J
	h = K
	goto d
e:
	L = 0
	Z = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto l
	}
	l = j
m:
	if y&65535 != 0 {
		goto n
	}
	N = l0
o:
	if l == l0+2 {
		goto p
	}
	O = l
q:
	if uint32(e) < uint32(d) {
		goto r
	}
	s = e
s:
	if uint32(s) < 2 {
		goto t
	}
	P = O
u:
	c = g
	f = 0
	Q = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 7 < uint32(f) {
		goto w
	}
	if Q&1 == 0 {
		goto x
	}
	R = 1
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(l0+f<<(uint(R)%32)))))
	if aa == 0 {
		p = c
		q = f
		r = R
		goto a
	}
x:
	S = l0 + f<<1
	if P != S {
		goto y
	}
	ab = 58
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ab)
	if f == 0 {
		goto z
	}
	T = c + 1
A:
	p = T
	q = s + -1 + f
	r = 1
a:
	c = p
	f = q + 1
	Q = r
	goto v
f:
	Y = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto B
	}
	F = j
C:
	if uint32(e) < uint32(d) {
		goto D
	}
	G = e
E:
	H = d
	I = F
	J = G
	K = h
	goto k
g:
	D = B
	goto h
i:
	E = A
	goto j
B:
	F = h
	goto C
D:
	G = d
	goto E
l:
	l = h
	goto m
n:
	N = l
	goto o
p:
	O = N
	goto q
r:
	s = d
	goto s
t:
	P = L
	goto u
w:
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ag)
	m.StepsLeft = a - 1
	ah = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, g, c-g, l2)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto F
	}
	m.G0 = g + 128
	m.StepsLeft = a
	return ah
y:
	t = 0
	u = int32(*(*uint16)(unsafe.Add(b, uint32(S))))
	if u == t {
		goto G
	}
	v = u
	n = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v != 0 {
		goto I
	}
	o = u
	w = c + -1 + n
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		U = n
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(o&15)+uint32(_consts[87]))))
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ad)
	o = int32(uint32(o) >> 4)
	w = w + -1
	goto J
z:
	ac = 58
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(ac)
	T = c + 2
	goto A
c:
	x = c + V
	if f != 7 {
		goto K
	}
	p = x
	q = 7
	r = t
	goto a
b:
	V = U
	goto c
G:
	if g+128-c != 0 {
		goto L
	}
	V = 0
	goto c
I:
	v = int32(uint32(v) >> 4)
	n = n + 1
	goto H
L:
	ae = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ae)
	U = 1
	goto b
K:
	af = 58
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(af)
	p = x + 1
	q = f
	r = t
	goto a
F:
	m.StepsLeft = a
	return 0
}
func Fn2530(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, c, r, Q, s, R, k, l, S, t, T, U, V, d, W, u int32
	var e, X, h, Y, i, Z, j, aa, n, f, v, w, x, y, o, z int32
	var A, B, p, C, D, ab, g, E, F, G, H, I, ac, J, ad, K int32
	var L, ae, af, q, ag, N, ah, O, ai, aj, ak, al int32
	_ = ak
	P = m.G0
	c = P - 64
	m.G0 = c
	r = 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q == r {
		goto h
	}
	s = 1
	m.StepsLeft = a - 1
	Fn3420(m, s, s)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	F = k
	G = k
	H = r
	I = k
i:
	m.StepsLeft = a - 1
	Fn3421(m, H, F, 0, G, I)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.G0 = c + 64
	m.StepsLeft = a
	return
e:
	if uint32(J) < 256 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 255
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8417003, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
h:
	l = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S != 6 {
		goto k
	}
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = t
	d = t
l:
	if d != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(b, 12))
	J = W
	goto e
a:
	m.StepsLeft = a
	return
f:
	F = 1
	G = 16
	H = 9
	I = l
	goto i
k:
	m.StepsLeft = a - 1
	T = Fn3453(m, l, c+32, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+32))
	d = V
	goto l
m:
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if X != 0 {
		goto n
	}
	E = e - e
o:
	if u == E {
		J = u
		goto e
	}
	goto f
c:
	E = g - e
	goto o
b:
	v = f + -5
	w = f + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto p
	}
	B = y
	p = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ab != 0 {
		B = D
		p = p + C
		goto q
	}
	g = D
	goto c
n:
	h = d + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Y == 0 {
		g = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Z == 0 {
		g = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aa == 0 {
		g = j
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
j:
	K = d + 16
	m.StepsLeft = a - 1
	L = Fn73(m, K)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		goto d
	}
	m.StepsLeft = a - 1
	ae = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ae
	q = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = *(*int32)(unsafe.Add(b, uint32(L)+16))
	N = *(*int32)(unsafe.Add(b, uint32(ag+q)))
	if N == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(N)))
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = ah
	m.StepsLeft = a - 1
	O = Fn7051(m, 1, c+60, c+32, 16)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if O != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = K
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8433831, c+16)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	q = q + 4
	goto r
s:
	m.StepsLeft = a - 1
	ak = Fn3493(m, l1, O)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2531(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, b, g, E, d, F, h, i, j, k, l, G, n, H, o int32
	var p, I, J, q, r, s, t, K, L, N, O, u, P, Q, v, R int32
	var S, w, T int32
	var x, y, z, A, U, V, W, e, B, C, X int64
	var Y float64
	f = 0
	x = 0
	D = m.G0
	b = D - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	g = b + 32
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	h = Fn6949(m, F, 1, d+8)
	a = m.M
	c = m.StepsLeft
	if h == f {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = h
	j = -1
f:
	m.G0 = d + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k) < 2 {
		goto g
	}
	l = 1
	m.StepsLeft = c - 1
	Fn3420(m, 0, l)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	q = l
	r = n
	s = f
	t = n
h:
	m.StepsLeft = c - 1
	Fn3421(m, q, s, 0, r, t)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	U = y - A*z
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(U)
	j = i
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	v = b + 32
	m.StepsLeft = c - 1
	R = Fn536(m, v, 65, 8397093, b)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(v+R))) = uint8(w)
	m.StepsLeft = c - 1
	Y = Fn143(m, b+32, w)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = Y
	goto c
b:
	u = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	B = 1000000000
	C = base.I64_div_u_s(e, B)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(C)
	X = e - C*B
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(X)
	m.StepsLeft = c - 1
	P = Fn5202(m, b+32, b+16)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto c
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	if O != 0 {
		goto d
	}
	goto b
j:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(N)
	goto d
k:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(L)
	goto b
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	W = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	if j != 0 {
		goto l
	}
	e = V*1000000000 + W
m:
	if k == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch H + -2 {
	case 0:
		goto k
	case 1:
		goto j
	default:
	}
	o = 1
	p = l0 + 48
	m.StepsLeft = c - 1
	I = Fn3443(m, p, b+111, o)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	q = 9
	r = 2
	s = o
	t = p
	goto h
a:
	m.StepsLeft = c
	return
l:
	e = 0
	goto m
}
func Fn2546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, l, B, i, n, C, j, D, E, F, G, H, o, p int32
	var q, r, k, I, s, J, t, u, K, L, v, w, N, e, f, g int32
	var h, O, x, P, Q, y, R, S, d, T, U, V, W, X, Y, Z int32
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 3 {
		goto e
	}
	l = 3
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	e = 1
	f = i
	g = i
	h = i
b:
	m.StepsLeft = b - 1
	Fn3421(m, e, f, 0, h, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	y = Fn2542(m, Q, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn2536(m, x+16, P, y, S, -1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	W = Fn2934(m, I, d+16, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
e:
	n = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 9 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	if D == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = *(*int32)(unsafe.Add(a, _consts[90]))
	if F == G {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	e = q
	f = o
	g = n
	h = r
	goto b
a:
	m.StepsLeft = b
	return
d:
	k = l0 + 64
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = 6
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J != s {
		goto l
	}
	v = k
m:
	w = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 7 {
		goto f
	}
	e = 9
	f = 3
	g = w
	h = s
	goto b
h:
	q = o
	goto i
j:
	r = 0
	goto k
l:
	t = c + 12
	u = 2
	m.StepsLeft = b - 1
	K = Fn3453(m, k, t, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		v = t
		goto m
	}
	e = 9
	f = u
	g = k
	h = 4
	goto b
}
func Fn2582(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, d, A, n, B, o, p, C, e, D, E, F, G, H, q int32
	var r, s, t, I, J, f, g, u, K, L, N, v, w, O, P, c int32
	var Q, R, S, T, x, U, V, y, h, i, j, k, W int32
	l = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 2 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	h = l
	i = 1
	j = o
	k = o
c:
	m.StepsLeft = b - 1
	Fn3421(m, i, j, 0, h, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	p = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 9 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	if D == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, _consts[90]))
	if F == G {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	if r != 0 {
		goto i
	}
	s = 9
j:
	if r != 0 {
		goto k
	}
	t = 14
l:
	h = t
	i = s
	j = q
	k = p
	goto c
a:
	m.StepsLeft = b
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch J + -2 {
	case 0:
		goto m
	case 1:
		f = 1
		goto e
	default:
	}
	g = 2
	u = l0 + 64
	m.StepsLeft = b - 1
	K = Fn3443(m, u, d+15, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = g
		i = 9
		j = g
		k = u
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	v = N
n:
	w = 0
	m.StepsLeft = b - 1
	O = Fn703(m, I, v&255, d+8, w, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c != 0 {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	s = q
	goto j
k:
	t = 0
	goto l
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(f)
	v = f
	goto n
m:
	f = 0
	goto e
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if R != 0 {
		goto r
	}
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	x = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V&64 != 0 {
		goto s
	}
	y = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto b
s:
	y = 6
	goto t
}
func Fn2612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, C, c, n, D, o, p, E, d, F, G, H, I, J, q, r int32
	var s, t, e, K, L, N, u, O, P, f, Q, v, w, R, S, T int32
	var g, x, y, U, V, z, A, B, h, i, j, k, W int32
	var X, Y int64
	l = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 == 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	h = 1
	i = l
	j = o
	k = o
b:
	m.StepsLeft = b - 1
	Fn3421(m, h, i, 0, j, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	p = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 9 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	if F == G {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	if H == I {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	if r != 0 {
		goto h
	}
	s = 9
i:
	if r != 0 {
		goto j
	}
	t = 14
k:
	h = s
	i = q
	j = t
	k = p
	goto b
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 64
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L != 4 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
m:
	if n == 2 {
		goto n
	}
	f = l0 + 80
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Q != 4 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	g = v
p:
	x = 1000000
	y = base.I32_div_s(g, x)
	X = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_s(y) + X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(g - y*x)
q:
	m.StepsLeft = b - 1
	U = Fn2933(m, K, 4, 0, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto r
	}
	z = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto f
h:
	s = q
	goto i
j:
	t = 0
	goto k
d:
	h = 9
	i = A
	j = 0
	k = B
	goto b
l:
	u = 2
	m.StepsLeft = b - 1
	O = Fn3446(m, e, c+28, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		A = u
		B = e
		goto d
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Y = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	goto q
o:
	w = 3
	m.StepsLeft = b - 1
	R = Fn3446(m, f, c+24, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		A = w
		B = f
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = T
	goto p
r:
	z = 2
	goto s
}
func Fn2646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, g, x, h, d, y, z, i, A, B, e, C, D, j int32
	var E, F, k, l, n, o, p, q, G, r, H, s, I, f, t, u int32
	var J, K, L, N, O, P, Q, R int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 2 {
		goto e
	}
	g = 2
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	n = 1
	o = h
	p = h
f:
	q = 0
	m.StepsLeft = b - 1
	Fn3421(m, n, o, q, q, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if -1 < r {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 4 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
i:
	e = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C != 4 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	goto c
a:
	m.StepsLeft = b
	return
d:
	n = 9
	o = k
	p = l
	goto f
h:
	i = 1
	m.StepsLeft = b - 1
	A = Fn3446(m, d, c+44, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		k = i
		l = d
		goto d
	}
	goto i
j:
	j = 2
	m.StepsLeft = b - 1
	E = Fn3446(m, e, c+40, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	k = j
	l = e
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if -1 < s {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(r)
	f = 0
	m.StepsLeft = b - 1
	t = Fn6933(m, 10413952, f, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if t == f {
		u = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = t
	u = -1
l:
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	switch J + -27 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	m.StepsLeft = b - 1
	Fn5355(m, 8477540, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
m:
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
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8425467, 7, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8425450, 11, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2655(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, C, b, j, k, D, e, l, n, E, F, f, o, p, q, r int32
	var s, t, u, G, H, v, w, x, I, J, y, K, L, z, d, A int32
	var N, O, g, h, B, P, Q, R int32
	var S, T int64
	i = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if j != 0 {
		goto d
	}
	k = 1
	m.StepsLeft = c - 1
	Fn3420(m, k, -1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	q = k
	r = e
	s = e
	t = i
	u = e
e:
	m.StepsLeft = c - 1
	Fn3421(m, q, r, t, s, u)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn3458(m, b+12)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	w = 0
	if v != 0 {
		goto g
	}
	x = w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if I&8 == 0 {
		y = w
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = J
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	m.StepsLeft = c - 1
	K = Fn4816(m, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if z == 0 {
		goto b
	}
	if z != 10 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != 1 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	m.StepsLeft = c - 1
	Fn5410(m, d)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
	goto b
d:
	l = l0 + 48
	n = 0
	m.StepsLeft = c - 1
	E = Fn3457(m, l, n, b+32, b+12, n, b+8)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto k
	}
	o = 12
l:
	if f != 0 {
		goto m
	}
	p = 9
n:
	q = p
	r = 1
	s = o
	t = f
	u = l
	goto e
a:
	m.StepsLeft = c
	return
k:
	o = 0
	goto l
m:
	p = 2
	goto n
g:
	x = l0 + 64
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + -1
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	if B&65280 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	goto c
}
func Fn2656(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, y, b, z, p, A, e, q, r, B, C, f, s, t, u, D int32
	var E, F, g, h, i, j, k, G, H, I, J, v, d, w, K, L int32
	var l, n, x, N, O, P int32
	var Q, R int64
	o = 0
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if z == 2 {
		goto e
	}
	p = 2
	m.StepsLeft = c - 1
	Fn3420(m, p, p)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	g = 1
	h = e
	i = e
	j = o
	k = e
d:
	m.StepsLeft = c - 1
	Fn3421(m, g, h, j, k, i)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	m.StepsLeft = c - 1
	I = Fn4816(m, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if v == 0 {
		goto b
	}
	if v != 10 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 1 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	m.StepsLeft = c - 1
	Fn5410(m, d)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	goto b
e:
	q = l0 + 48
	r = 0
	m.StepsLeft = c - 1
	B = Fn3457(m, q, r, b+32, b+12, r, b+8)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	s = 12
j:
	if f != 0 {
		goto k
	}
	t = 9
l:
	g = t
	h = 1
	i = q
	j = f
	k = s
	goto d
a:
	m.StepsLeft = c
	return
h:
	u = l0 + 64
	m.StepsLeft = c - 1
	Fn3458(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 7 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = 9
	h = 2
	i = u
	j = F
	k = 6
	goto d
i:
	s = 0
	goto j
k:
	t = 2
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = w + -1
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if x&65280 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	goto c
}
func Fn2662(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, b, v, w, x, y, n, z, o, e, A, f, B, p, q int32
	var C, D, d, g, E, F, h, r, i, s, G, H, j, t, I, J int32
	var K int32
	var k int64
	_ = J
	l = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	m.StepsLeft = c - 1
	w = Fn3462(m, v, 8558127, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y != 11253396 {
		goto d
	}
	m.StepsLeft = c - 1
	n = Fn5399(m)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, n, o, int32(152))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	q = 0
	m.StepsLeft = c - 1
	C = Fn5419(m, p, 16, q)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	d = 8
	g = q
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(E) <= uint32(g) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = F + d
	r = -8
	i = *(*int32)(unsafe.Add(a, uint32(h+r)))
	s = -4
	G = *(*int32)(unsafe.Add(a, uint32(h+s)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = H + d
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j+s))) = G
	*(*int32)(unsafe.Add(a, uint32(j+r))) = i
	if t&65280 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
h:
	d = d + 16
	g = g + 1
	goto g
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	J = Fn2663(m, b+32)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2666(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, T, c, y, z, A, U, B, n, V, C, W, X, Y, e, Z int32
	var f, aa, j, ab, k, ac, l, ad, o, g, D, E, F, G, p, H int32
	var I, J, q, K, L, ae, h, N, O, af, r, P, ag, ah, s, t int32
	var u, v, ai, Q, R, aj, ak, al, am, an, i, w, d, ao, ap, aq int32
	var ar, as, at, au, S, av, aw, ax, ay, az, aA int32
	_, _, _, _ = am, av, ax, az
	x = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(x)
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	z = -3
	if uint32(z) < uint32(y+z) {
		goto i
	}
	A = 1
	m.StepsLeft = a - 1
	Fn3420(m, A, 2)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = 0
	s = x
	t = A
	u = B
	v = B
f:
	m.StepsLeft = a - 1
	Fn3421(m, t, u, 0, v, s)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
e:
	R = e + 16
	m.StepsLeft = a - 1
	aj = Fn2813(m, R)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
g:
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(Q)
	goto e
k:
	Q = 0
	goto g
i:
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	e = C
m:
	if e == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = e + 16
	if f&3 == 0 {
		g = f
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if aa != 0 {
		goto n
	}
	N = f - f
o:
	if Z == N {
		goto h
	}
p:
	s = n
	t = 9
	u = 1
	v = 16
	goto f
a:
	m.StepsLeft = a
	return
h:
	O = 1
	if y == O {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch af + -2 {
	case 0:
		goto k
	case 1:
		Q = O
		goto g
	default:
	}
	r = 2
	P = l0 + 64
	m.StepsLeft = a - 1
	ag = Fn3443(m, P, c+11, r)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto e
	}
	s = P
	t = 9
	u = r
	v = r
	goto f
l:
	m.StepsLeft = a - 1
	W = Fn3453(m, n, c+12, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = Y
	goto m
c:
	N = h - f
	goto o
b:
	D = g + -5
	E = g + -4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	p = E + F
	H = *(*int32)(unsafe.Add(b, uint32(p)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = p
		goto q
	}
	J = G
	q = p
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ae != 0 {
		J = L
		q = q + K
		goto r
	}
	h = L
	goto c
n:
	j = e + 17
	if j&3 == 0 {
		g = j
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		h = j
		goto c
	}
	k = e + 18
	if k&3 == 0 {
		g = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ac == 0 {
		h = k
		goto c
	}
	l = e + 19
	if l&3 == 0 {
		g = l
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ad == 0 {
		h = l
		goto c
	}
	o = e + 20
	if o&3 != 0 {
		h = o
		goto c
	}
	g = o
	goto b
j:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	if al != 1 {
		goto s
	}
	m.StepsLeft = a - 1
	am = Fn2741(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	i = c + 12
	w = 17
	d = 0
	m.StepsLeft = a - 1
	ao = Fn184(m, 8404242, w, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = ao
	m.StepsLeft = a - 1
	ap = Fn184(m, 8405736, w, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = ap
	m.StepsLeft = a - 1
	aq = Fn184(m, 8463579, 14, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(i))) = aq
	m.StepsLeft = a - 1
	ar = Fn184(m, 8496088, w, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = ar
	m.StepsLeft = a - 1
	as = Fn184(m, 8471801, 16, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = as
	m.StepsLeft = a - 1
	at = Fn498(m, R, c+12)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	if at != -1 {
		goto t
	}
	if S&1 == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	av = Fn2735(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
t:
	if S&1 == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	ax = Fn2740(m, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn2738(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
v:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto d
}
func Fn2670(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, i, z, j, A, g, h, B, k, l, C, D, n, o, p int32
	var q, E, F, r, G, s, H, t, I, u, c, v, d, J, K, L int32
	var N, f, O, w, x, P int32
	y = m.G0
	e = y - 16
	m.G0 = e
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == i {
		goto d
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = 0
	n = g
	o = g
	p = i
	q = g
e:
	m.StepsLeft = b - 1
	Fn3421(m, p, n, 0, o, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	s = Fn5198(m, G, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto f
	}
	c = 0
g:
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = F
	goto c
d:
	h = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	r = k
	goto c
b:
	m.StepsLeft = b
	return
j:
	l = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, h, e+12, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto i
	}
	n = l
	o = 4
	p = 9
	q = h
	goto e
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&64 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
f:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	if t != 0 {
		goto l
	}
	u = I
m:
	c = u
	goto g
l:
	u = t
	goto m
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if v&128 != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto a
p:
	m.StepsLeft = b - 1
	f = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	x = f + 16
	if d == w {
		goto q
	}
	base.MemoryCopy(m, x, c+16, d)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(x+d))) = uint8(P)
	goto a
}
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, s, g, t, h, d, u, v, i, w, j, x, y int32
	var e, z, A, k, B, l, f, C, D, n, E, o int32
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2703(m, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[102])) = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
f:
	c = *(*int32)(unsafe.Add(a, _consts[93]))
	if c == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
g:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = h
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	if d == h {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	i = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
h:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = j
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	if x == j {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2703(m, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
i:
	e = *(*int32)(unsafe.Add(a, _consts[98]))
	if e == 0 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	k = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
j:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = l
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	if f == l {
		goto k
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	n = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
k:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = o
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, c, k, w, x, l, n, o, y, h, p, z, A, B, q int32
	var d, C, D, E, F, r, G, s, H, i, I, J, f, t, K, L int32
	var N, g, O, P, u, Q, e int32
	j = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 6 {
		goto d
	}
	if k != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn2743(m, 10146656, 22, 1391, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	q = 0
	m.StepsLeft = b - 1
	d = Fn5424(m, 1, 88)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn3457(m, l0, q, d, d+48, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn2745(m, F, l1, l2&-61456|1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = H
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = i
	if s&65280 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
f:
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = d
	f = r
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		e = f
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		e = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	u = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn5196(m, 11248444, l+16, n)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	h = 0
j:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	A = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, p+16, z, l1, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = A
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	h = y
	goto j
e:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = q
	goto g
}
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, e, A, B, C, t, D, E, F, G, u, H, f, I, g int32
	var J, K, n, h, v, o, p, q, i, w, j, k, L, N, r, O int32
	var l, P, Q, R, s, S, T, U, V, d int32
	var x, y, W, X int64
	_, _ = S, U
	z = m.G0
	c = z - 288
	m.G0 = c
	e = -1
	m.StepsLeft = a - 1
	A = Fn2964(m, l0, int32(uint32(l2)>>8)&4, c+144, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch A + 1 {
	case 0:
		goto c
	case 1:
		goto f
	default:
		d = e
	}
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	r = Fn2969(m, l0, 8515694, l2|8, 0, l3)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn2969(m, l1, 8515546, 8, 0, l3)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	s = -1
h:
	m.StepsLeft = a - 1
	S = Fn2924(m, r, 3)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		d = s
		goto b
	}
	m.StepsLeft = a - 1
	U = Fn2924(m, l, 3)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = s
	goto b
f:
	C = *(*int32)(unsafe.Add(b, uint32(c)+168))
	if C&61440 != 16384 {
		goto i
	}
	t = 0
	m.StepsLeft = a - 1
	Fn6840(m, t, 2, 8390832, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	E = Fn2964(m, l1, 2, c, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch E + 1 {
	case 0:
		goto c
	case 1:
	default:
		d = e
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if G&61440 != 16384 {
		goto j
	}
	u = 0
	m.StepsLeft = a - 1
	Fn6840(m, u, 2, 8390892, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = e
	goto b
j:
	x = *(*int64)(unsafe.Add(b, uint32(c)+152))
	if x == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if y == 0 {
		goto e
	}
	if x != y {
		goto c
	}
	W = *(*int64)(unsafe.Add(b, uint32(c)+144))
	X = *(*int64)(unsafe.Add(b, uint32(c)))
	if W != X {
		goto c
	}
	d = e
	goto b
e:
	m.StepsLeft = a - 1
	f = Fn2809(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn2809(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if h == 0 {
		j = n
		k = h
		goto d
	}
	if h != n&255 {
		j = n
		k = h
		goto d
	}
	v = 1
	o = f + v
	p = g + v
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if i == 0 {
		j = q
		k = i
		goto d
	}
	w = 1
	if i == q&255 {
		o = o + w
		p = p + w
		goto l
	}
	j = q
	k = i
d:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k-j&255 == 0 {
		d = e
		goto b
	}
	goto c
g:
	m.StepsLeft = a - 1
	Q = Fn2949(m, r, l, -1, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
	goto h
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, s, p, t, f, A, B, C, D, u, v, k, i, e int32
	var E, F, G, H, I, l, J, K, L, N, w, x, j, O, P, n int32
	var Q, R, q, r, o, S, y, c, T, U, V, z int32
	g = l1
	d = l2
	h = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if s <= p {
		k = g
		i = d
		e = h
		goto f
	}
	t = s - p
	if uint32(t) < uint32(d) {
		goto g
	}
	f = d
h:
	if f == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	base.MemoryCopy(m, g, A+p, f)
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = B + f
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	D = C | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(D)
	u = f + h
	v = d - f
	if v == 0 {
		c = u
		goto a
	}
	k = g + f
	i = v
	e = u
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if F&2 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G != 1 {
		goto c
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if -1 < l {
		goto k
	}
	if e != 0 {
		c = e
		goto a
	}
	z = l
l:
	m.StepsLeft = b
	return z
a:
	if c < 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = T + c
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	V = U & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(V)
m:
	z = c
	goto l
n:
	c = o
	goto a
g:
	f = t
	goto h
e:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	R = Q | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(R)
	q = i - n
	r = k + n
	o = n + e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S == 11157616 {
		g = r
		d = q
		h = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 8643248 {
		g = r
		d = q
		h = o
		goto b
	}
	if y == 8643284 {
		g = r
		d = q
		h = o
		goto b
	}
	goto n
k:
	if l == 0 {
		c = e
		goto a
	}
	n = l
	goto e
c:
	m.StepsLeft = b - 1
	K = Fn2928(m, l0, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto o
	}
	if e != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return 0
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = N - w
	if uint32(x) < uint32(i) {
		goto p
	}
	j = i
q:
	if j < 1 {
		c = e
		goto a
	}
	if j == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	base.MemoryCopy(m, k, O+w, j)
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = P + j
	n = j
	goto e
p:
	j = x
	goto q
}
func Fn3013(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, f, s, t, j, h, u, g, v, w, x, k, y, l int32
	var z, A, B, i, C, D, e, E, n, F, o, G, H, c, I, J int32
	var p, K, L, N, O, P int32
	q = *(*int32)(unsafe.Add(a, _consts[104]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	d = *(*int32)(unsafe.Add(a, uint32(q+r)))
	if d == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto d
	}
	if f == l0+128 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j = s * 24
	h = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if u == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == l0 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if w&8 == 0 {
		goto a
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	j = j + -24
	h = h + 24
	goto h
f:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i+D<<4) <= uint32(e) {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if E == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
g:
	e = e + 16
	goto k
i:
	m.StepsLeft = b - 1
	Fn5251(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
		goto d
	}
b:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5251(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
m:
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(O+P))) = 0
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
n:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, f, k, o, D, e, E, g, F, p, q, l, n, r, s int32
	var G, H, t, h, u, i, v, I, J, K, L, N, O, j, P, Q int32
	var w, R, S, x, T, U, V, W, X, y, z, A, Y, B, Z, c int32
	C = m.G0
	d = C - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = f & 8388608
	if l1 == 0 {
		goto f
	}
	if f&16 == 0 {
		goto g
	}
	o = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8550939, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	c = o
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
b:
	if l2 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == U {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if V != 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8550690, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	c = 0
	goto a
f:
	if k == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q == 0 {
		goto b
	}
	if f&16 != 0 {
		goto b
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8551098, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	c = w
	goto a
g:
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if g == e {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if F&1 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if p != 0 {
		goto j
	}
	v = 0
k:
	if v != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O + j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N + j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + j
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8550772, d+j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		c = 0
		goto a
	}
c:
	m.StepsLeft = b
	return 0
d:
	v = i
	goto k
i:
	t = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(h == e)
	if h == e {
		i = u
		goto d
	}
	if h != 0 {
		t = h
		goto l
	}
	i = u
	goto d
j:
	q = p + 1
	l = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = q + -1
	r = 0
	s = base.B2i32(n != r)
	if n == r {
		i = s
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+284))
	H = *(*int32)(unsafe.Add(a, uint32(G+l)))
	if H != e {
		q = n
		l = l + 4
		goto m
	}
	i = s
	goto d
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if S == 0 {
		goto b
	}
	if f&131072 == 0 {
		goto b
	}
	x = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8550615, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	c = x
	goto a
e:
	y = 1
	if k == 0 {
		c = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == z {
		c = y
		goto a
	}
	if z != 0 {
		goto n
	}
	A = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8550854, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	c = A
	goto a
n:
	B = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8551015, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	c = B
	goto a
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, j, k, C, r, s, l, t, f, g, D, u, E, F, v int32
	var n, w, o, h, p, G, H, I, J, K, L, N, O, P, q, Q int32
	var i, R, S, d, x, T, y, e, U, V, W, X, Y, Z, aa, z int32
	var ab, ac, A, ad, ae, af, ag, ah int32
	_, _ = I, ag
	B = m.G0
	c = B - 16
	m.G0 = c
	j = l2 + 40
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(k+(C|r)<<2)))
	if s == -1 {
		goto e
	}
	l = k + s
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == l0 {
		o = l
		goto f
	}
	f = l
	g = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != r {
		goto b
	}
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != E {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn7207(m, g+16, l0+16, u)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		o = f
		goto f
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto e
	}
	n = k + v
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != l0 {
		f = n
		g = w
		goto g
	}
	o = n
f:
	h = o
h:
	if h == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if l3 == 0 {
		goto j
	}
	if p == l1 {
		goto a
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn3077(m, p, G, l1, H, l2, h, l4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	if l3 != 0 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if K&64 == 0 {
		goto l
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = L | 16
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	O = Fn3078(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	d = O
d:
	if l3 != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	y = x * 24
	e = T + y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = V & -17
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if W&64 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + 1
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.StepsLeft = b - 1
		aa = Fn5286(m, l0+16, Z)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	A = (z | ac) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(ab+A)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int32)(unsafe.Add(a, uint32(ae+A))) = y
	af = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = af + 1
	goto a
e:
	h = 0
	goto h
c:
	m.StepsLeft = b
	return
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if q == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		d = l1
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if R&64 != 0 {
		d = l1
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	d = l1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	ag = Fn5228(m, j, l0, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, p, q, r, g, s, t, k, u, v, w, x, d int32
	var l, y, z, h, i, n, A, B, C, D, E, F, G, f int32
	var H, I int64
	o = m.G0
	c = o - 32
	m.G0 = c
	if l2 == 18 {
		goto f
	}
	j = -1
	if l2 != 6 {
		f = j
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if p == 0 {
		f = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)+220))
	g = 0
	m.StepsLeft = b - 1
	Fn4818(m, r, l0, e, c+16, g, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch x + -6 {
	case 0:
		goto b
	default:
	case 4:
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if E != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8479059, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	f = -1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
e:
	f = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	goto e
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 1 {
		goto j
	}
	H = *(*int64)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l + -1
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if n&65280 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto b
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, d, y, z, l, A, f, i, B, C, D, E, F, G, n int32
	var c, o, g, j, H, I, J, h, p, q, r, s, t, K, k, e int32
	var L, N, O, P, Q, R, S, u, T, U, V, W, X, Y, v, Z int32
	_, _, _ = D, P, W
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	d = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	if z != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if A&32 == 0 {
		goto e
	}
	f = d + 44
	i = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(B) <= uint32(i) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C | 2
	f = f + 16
	i = i + 1
	goto f
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return d
e:
	D = 324
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = 0
	c = G
	o = n
	g = n
	j = F
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H&4 == 0 {
		goto h
	}
	h = o
	p = g
	q = g + 1
	r = c + 16
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 0 {
		goto j
	}
	if s != 10 {
		k = c
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 1 {
		goto l
	}
	k = t + 8
k:
	if h != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	e = Fn5115(m, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, e, k, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	u = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	if Y != 0 {
		goto c
	}
j:
	c = r
	o = h
	g = q
	j = j + -1
	goto g
c:
	*(*int32)(unsafe.Add(a, _consts[105])) = E
	goto d
l:
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8424217, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = I
	p = J
	q = g
	r = c + 24
	goto i
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, h, k, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3224(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, c, l, n, e, f, d, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(h) < 1073741824 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn122(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn3221(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if e == 0 {
		goto c
	}
	f = e << 4
	d = c + 40
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	g = f + -16
	if g != 0 {
		f = g
		d = d + 16
		goto d
	}
c:
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3353(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, x, b, y, j, k, z, d, A, e, l, n, B, C, f, o int32
	var p, q, r, s, t, u, D, E, F, g, G, v, H, I, J, K int32
	var w, L, h, N int32
	_ = I
	i = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = 1
	if y == j {
		goto e
	}
	k = 1
	m.StepsLeft = c - 1
	Fn3420(m, k, k)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	q = d
	r = d
	s = d
	t = i
	u = j
f:
	m.StepsLeft = c - 1
	Fn3421(m, u, s, t, r, q)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn3458(m, b+12)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if F == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[107]))
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	v = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if v&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
d:
	m.StepsLeft = c - 1
	I = Fn92(m, 11252976, 11252928)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 0
	goto b
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 1 {
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	goto c
a:
	m.StepsLeft = c
	return
h:
	l = l0 + 48
	n = 0
	m.StepsLeft = c - 1
	B = Fn3457(m, l, n, b+32, b+12, n, b+8)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	o = 13
j:
	if f != 0 {
		goto k
	}
	p = 9
l:
	q = l
	r = o
	s = 1
	t = f
	u = p
	goto f
i:
	o = 0
	goto j
k:
	p = 12
	goto l
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[106])) = w
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[108])) = L
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[107])) = h
	if w&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	goto b
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, o, y, z, p, A, c, B, q, C, k, f, d, e, r int32
	var s, t, D, g, E, F, G, H, I, J, K, h, u, l, L, N int32
	var n, O, P, Q, v, i, j int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b - 1
	Fn5205(m, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	k = A * 24
	f = C
	d = q
	e = B + q<<4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	r = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == 0 {
		i = d
		j = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if D&11 != l2 {
		i = d
		j = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		i = d
		j = e
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if E == 0 {
		i = d
		j = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(F) {
		h = e
		u = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d - G + H
	m.StepsLeft = b - 1
	Fn5203(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = J + d<<4
	u = K
g:
	if u&255 != 13 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if L&64 == 0 {
		n = l
		goto c
	}
i:
	v = 6
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	i = d + 1
	j = h + 16
b:
	k = k + -24
	f = f + 24
	d = i
	e = j
	goto e
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d - P + Q
	m.StepsLeft = b
	return
c:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	v = 262
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 != 0 {
		goto i
	}
	n = g
	goto c
}
func Fn3501(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Z, e, aa, B, f, d, ab, ac, j, ad, k, ae, C, l, af int32
	var r, g, D, E, F, G, s, H, I, J, t, K, L, ag, h, i int32
	var c, ah, N, O, P, n, Q, ai, aj, ak, al, R, am, an, u, v int32
	var ao, S, w, T, o, p, ap, U, aq, ar, V, x, W, y, z, as int32
	var at, au, av, aw, ax, ay, az, X, aA, aB, aC, aD, aE, aF, aG, aH int32
	var Y, q, aI, aJ int32
	_, _ = al, am
	A = 0
	Z = m.G0
	e = Z - 32
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aa != 0 {
		q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto f
	}
	f = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if ab != 1 {
		goto g
	}
	if d&3 == 0 {
		g = d
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac != 0 {
		goto l
	}
	i = d - d
m:
	m.StepsLeft = b - 1
	c = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	O = c + 16
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	n = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + n
	if uint32(P+i) <= uint32(Q) {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(O+n))) = uint8(aj)
	n = n + 1
	goto n
p:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8487823, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 32
	m.StepsLeft = b
	return q
f:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if az == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if X == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC == 0 {
		q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = l0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto p
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = Y
	q = Y
	goto d
g:
	f = f + 16
	goto k
c:
	i = h - d
	goto m
b:
	D = g + -5
	E = g + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	s = E + F
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = s
		goto q
	}
	J = G
	t = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag != 0 {
		J = L
		t = t + K
		goto r
	}
	h = L
	goto c
l:
	j = d + 1
	if j&3 == 0 {
		g = j
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == 0 {
		h = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		g = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		h = k
		goto c
	}
	C = 3
	l = d + C
	if l&C == 0 {
		g = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		h = l
		goto c
	}
	r = d + 4
	if r&3 != 0 {
		h = r
		goto c
	}
	g = r
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	al = 11250896
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != 0 {
		u = R
		goto t
	}
	m.StepsLeft = b - 1
	am = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = an
t:
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	ao = *(*int32)(unsafe.Add(a, _consts[113]))
	S = *(*int32)(unsafe.Add(a, uint32(v+(ao|u)<<2)))
	if S == -1 {
		goto i
	}
	w = v + S
	T = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if T == c {
		y = w
		goto j
	}
	o = w
	p = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ap != u {
		goto e
	}
	if p == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aq {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, p+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		y = o
		goto j
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == -1 {
		goto i
	}
	x = v + V
	W = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if W != c {
		o = x
		p = W
		goto u
	}
	y = x
j:
	z = y
v:
	if z == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at != 0 {
		goto x
	}
w:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn5342(m, 32, 8509052, e+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	q = -1
	goto d
o:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(O+i))) = uint8(ak)
	goto s
x:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
i:
	z = 0
	goto v
}
func Fn3525(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, g, e, z, A, i, B, C, D, j, d, c, k, E int32
	var l, F, f, G, H, I, n, J, K, L, o, p, N, O, q, r int32
	var s, t, u, P, Q, R, h, v, S, T, U int32
	_, _ = B, T
	w = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if w != 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	g = x * 24
	e = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	B = m.T0[i].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	g = g + -24
	e = e + 24
	goto h
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[115])) = d
	goto c
g:
	R = *(*int32)(unsafe.Add(a, _consts[116]))
	h = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+68))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = h + 4
	goto j
i:
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	j = *(*int32)(unsafe.Add(a, _consts[115]))
	d = j
	c = D + j*24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	k = c + -24
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+-16))))
	if E == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+76)))
	if F != 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	m.StepsLeft = b - 1
	Fn3520(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	n = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	K = 24
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = L + -1
	o = d*K + -24
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	N = *(*int32)(unsafe.Add(a, _consts[113]))
	O = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	q = p + (N|O)<<2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if o == r {
		goto l
	}
	s = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = p + s
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != o {
		s = u
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
e:
	d = d + -1
	c = k
	goto k
a:
	m.StepsLeft = b
	return
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	goto e
}
func Fn3583(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, y, o, ad, ae, af, ag, f, z, p, ah, g, ai, A, aj int32
	var B, C, D, ak, E, F, al, G, q, H, am, an, ao, ap, d, aq int32
	var k, ar, l, as, I, n, at, r, e, J, K, L, N, s, O, P int32
	var Q, t, R, S, au, h, i, u, T, v, av, w, aw, U, ax, V int32
	var x, W, X, ay, Y, Z, aa, az, aA, aB, aC, j, aD, aE, ab, aF int32
	_ = aB
	ac = m.G0
	c = ac - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 8
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if ad != 0 {
		g = o
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae != 6 {
		goto g
	}
	if y == 0 {
		g = o
		goto d
	}
g:
	m.StepsLeft = b - 1
	af = Fn5454(m, c+8, l0, y)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af == 0 {
		goto h
	}
	if f == 0 {
		g = o
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = z + 8
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(p) < uint32(ah) {
		B = f
		C = p
		D = z
		goto i
	}
	g = p
d:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	C = g
	D = aj
i:
	*(*int64)(unsafe.Add(a, uint32(B+D)+16)) = 2334395648803104367
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if E != 10 {
		G = l0
		q = E
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	q = al
j:
	H = q & 255
	if H != 0 {
		goto k
	}
	d = 8464064
f:
	if d&3 == 0 {
		e = d
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq != 0 {
		goto l
	}
	i = d - d
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		w = i
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = T + i
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(av) {
		V = u
		x = v
		W = T
		goto o
	}
	w = v
n:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, w)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = U
	x = w
	W = ax
o:
	if i == 0 {
		goto p
	}
	base.MemoryCopy(m, V+W+16, d, i)
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = x
	Y = X
	Z = x
q:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z)+16)) = uint8(aa)
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 16
	aA = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	aB = Fn3405(m, aA, aa, 8431951, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aD&64 != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = f
	Z = ay
	goto q
a:
	m.StepsLeft = b
	return
k:
	if H == 8 {
		am = *(*int32)(unsafe.Add(a, uint32(G)))
		an = *(*int32)(unsafe.Add(a, uint32(am)+16))
		ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
		d = ao + 16
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn3416(m, q&255)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
c:
	i = h - d
	goto m
b:
	J = e + -5
	K = e + -4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	N = J + L
	s = K + L
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = s
		goto r
	}
	Q = N
	t = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = Q + R
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != 0 {
		Q = S
		t = t + R
		goto s
	}
	h = S
	goto c
l:
	k = d + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 0 {
		h = k
		goto c
	}
	l = d + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if as == 0 {
		h = l
		goto c
	}
	I = 3
	n = d + I
	if n&I == 0 {
		e = n
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at == 0 {
		h = n
		goto c
	}
	r = d + 4
	if r&3 != 0 {
		h = r
		goto c
	}
	e = r
	goto b
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, g, y, d, c, k, z, l, A, B, n, C, D, o, E int32
	var F, G, p, e, H, q, r, h, I, s, J, t, K, L, u, N int32
	var O, P, Q, R, i, S, v, T, w, U, V, W, f int32
	_ = P
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y != 6 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + z
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		n = 6
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		f = l1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto c
	}
	f = l1
a:
	m.StepsLeft = b
	return f + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	P = Fn5149(m, l0+O, j, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if S == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	w = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = W
	goto a
c:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = l1
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = G + k
	m.StepsLeft = b - 1
	e = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	r = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == q {
		goto h
	}
	base.MemoryCopy(m, r, d+16, h)
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = I + 1
	if s == 0 {
		goto i
	}
	base.MemoryCopy(m, r+h, c+16, s)
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F&E&512 | 22
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + J
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 262
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		f = l1
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	u = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		f = l1
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn3710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, g, B, C, c, d, l, D, h, E, F, n, G, i int32
	var H, I, J, K, o, e, L, p, q, j, N, r, O, s, k, P int32
	var Q, t, R, S, u, T, U, V, W, v, w, x, y int32
	_ = U
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + D
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		v = h
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	k = h
d:
	w = k
	x = 262
f:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	y = l1
g:
	m.StepsLeft = b
	return y + 28
c:
	w = v
	x = 6
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 0 {
		t = g
		goto h
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 11252440
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if R != 0 {
		u = f
		goto i
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 11252440
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	U = Fn5149(m, l0+T, t, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = W
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + G
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		v = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	k = i
	goto d
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = n + l
	m.StepsLeft = b - 1
	e = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = e + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == p {
		goto k
	}
	base.MemoryCopy(m, q, d+16, j)
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = N + 1
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, q+j, c+16, r)
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J&K&512 | 22
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + O
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	k = s
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, A, B, f, C, g, k, l, D, n, o, E, p, F, G int32
	var H, h, c, i, I, q, J, r, K, L, N, j, O, s, P, t int32
	var Q, R, S, T, u, U, v, w, V, x, W, y, z, X, Y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 10 {
		f = e
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = B + 8
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 10 {
		n = g
		o = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = D
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	p = o & 255
	if E == p {
		goto i
	}
	h = d
	c = 0
b:
	i = l0 + h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if I == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if O == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	t = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	if S == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
i:
	if !(4 <= uint32(p)) {
		h = d
		c = 1
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5164(m, f, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = H
		c = F
		goto b
	}
a:
	m.StepsLeft = b
	return 0
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u == 18 {
		goto k
	}
	if u == 34 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	v = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = v
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	X = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return X
f:
	m.StepsLeft = b
	return y
l:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	v = 3
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if V != 1 {
		y = w
		goto f
	}
	z = w
	goto e
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if W == 1 {
		z = x
		goto e
	}
	y = x
	goto f
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, A, B, f, C, g, k, l, D, n, o, E, p, F, G int32
	var H, h, c, i, I, q, J, r, K, L, N, j, O, s, P, t int32
	var Q, R, S, T, u, U, v, w, V, x, W, y, z, X, Y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 10 {
		f = e
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = B + 8
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 10 {
		n = g
		o = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = D
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	p = o & 255
	if E == p {
		goto i
	}
	h = d
	c = 1
b:
	i = l0 + h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if I == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if O == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	t = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	if S == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
i:
	if !(4 <= uint32(p)) {
		h = d
		c = 0
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5164(m, f, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = H
		c = F ^ 1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u == 18 {
		goto k
	}
	if u == 34 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	v = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = v
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	X = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return X
f:
	m.StepsLeft = b
	return y
l:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	v = 3
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if V != 1 {
		y = w
		goto f
	}
	z = w
	goto e
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if W == 1 {
		z = x
		goto e
	}
	y = x
	goto f
}
func Fn3769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, p, i, j, k, q, r, s, t, u, l, N, O, g, P int32
	var v, Q, w, R, S, T, x, U, y, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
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
	X = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return X
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto m
	}
	g = 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ab
	o = base.F64_convert_i32_s(F)
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
n:
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = ae
	goto e
o:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	n = ac
	o = ad
	goto e
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == L {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	N = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto i
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
i:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, p, i, j, k, q, r, s, t, u, l, N, O, g, P int32
	var v, Q, w, R, S, T, x, U, y, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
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
	X = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return X
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto m
	}
	g = 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ab
	o = base.F64_convert_i32_s(F)
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
n:
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = ae
	goto e
o:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	n = ac
	o = ad
	goto e
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == L {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	N = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto i
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
i:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, y, i, z, A, c, h, q, B, C, j, D, E, F, G int32
	var H, r, I, k, J, d, l, K, s, L, g, n, N, O, o, t int32
	var P, f, Q, u, R, S, T, U, p, V, v, W, w, X, Y, Z int32
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 12 {
		c = i
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	c = A
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if B == q {
		d = c
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C != 10 {
		k = c
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if D == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	G = Fn3635(m, c, h, 1, int32(uint32(F)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + O
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if t&65280 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if V == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	w = W + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return Z + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if s&65280 == 0 {
		g = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	g = d
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	d = k
	goto c
h:
	r = j + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if I == 0 {
		d = r
		goto c
	}
	k = r
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C != 12 {
		c = i
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	c = D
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
	if F != 10 {
		l = c
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	k = Fn3635(m, c, g, 2, int32(uint32(I)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	h = N
	n = L
	v = K
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	if n&65280 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if X == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ab + 28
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
	goto h
d:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	f = l
	goto c
g:
	r = j + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if O == 0 {
		f = r
		goto c
	}
	l = r
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, d, x, y, j, z, A, B, C, D, n, E, e, F int32
	var o, k, f, g, G, H, p, I, J, q, K, L, r, N, O, P int32
	var h, Q, s, l, i, R, S, t, T, U, u, V, W int32
	var X, Y int64
	_ = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		h = d
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 10 {
		e = d
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	C = Fn3636(m, d, c, 4, int32(uint32(B)>>31))
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W + 28
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q != 10 {
		l = c
		i = 0
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	l = s + 8
	i = s
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	if i == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	t = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 10 {
		k = c
		f = 0
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	k = o + 8
	f = o
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int64)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	if f == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	p = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	r = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
f:
	n = j + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if E == 0 {
		h = n
		goto d
	}
	e = n
	goto e
b:
	m.StepsLeft = b
	return 0
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if J == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
	goto c
k:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
	goto a
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, e, x, y, i, f, z, A, k, B, C, D, E, F, q int32
	var G, l, H, c, I, r, n, h, J, K, s, L, N, t, O, d int32
	var o, P, Q, p, u, R, g, S, v, T, U, V, W int32
	var X int64
	j = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	i = l0 + y
	f = l0 + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z == j {
		c = f
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 10 {
		l = f
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if B == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	E = Fn3635(m, f, i, 4, int32(uint32(D)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + Q
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if u&65280 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	v = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return W + 28
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I != 10 {
		n = i
		h = j
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	n = r + 8
	h = r
i:
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	if h == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	s = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = c
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	c = l
	goto d
f:
	q = k + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if G == 0 {
		c = q
		goto d
	}
	l = q
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	d = c
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3835(m *base.Module, l0 int32, l1 int32) int32 {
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
	if x != 0 {
		g = q
		goto f
	}
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 11252440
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
	if B != 10 {
		k = e
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	F = Fn3635(m, e, g, 8, int32(uint32(E)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + P
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if u&65280 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	v = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return V + 28
a:
	m.StepsLeft = b
	return 0
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J != 10 {
		i = g
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	i = K + 8
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if t&65280 == 0 {
		h = c
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	h = c
	goto e
d:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = k
	goto c
g:
	s = j + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if H == 0 {
		c = s
		goto c
	}
	k = s
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, A, B, e, n, C, g, D, E, h, F, G, H, c, o int32
	var I, J, p, K, L, d, N, O, P, q, Q, R, r, s, t, S int32
	var i, u, T, f, U, v, w, x, V, j, W, y, X, z, Y, Z int32
	var aa int32
	var ab int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if A != 0 {
		e = l
		goto f
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 11252440
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D != 6 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	o = E
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		p = e
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	p = J + 8
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b - 1
	d = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, o, p, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		f = d
		goto d
	}
	if r&255 != 10 {
		i = d
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if S == 0 {
		f = t
		goto d
	}
	i = t
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
	f = i
d:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = ab
	w = U
	x = v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = w
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	z = X + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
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
	m.StepsLeft = b
	return aa + 56
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		c = h
		o = h
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = 0
	x = H
	goto k
}
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, h, p, q, r, s, t, i, u, c, v, w, j, k, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, e, N int32
	var O, l, P, Q, f, R int32
	var g, S, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
		m.StepsLeft = b
		return l1 + 28
	}
	if 3 < uint32(h) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if t != 0 {
		goto d
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if u == 1 {
		l = i
		goto e
	}
	f = i
f:
	m.StepsLeft = b
	return f
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
e:
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v + -3 {
	case 0:
		goto a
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
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = K
q:
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	if N != 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if O != 1 {
		f = e
		goto f
	}
	l = e
	goto e
c:
	m.StepsLeft = b
	return 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	e = l1 + 28
	goto q
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto a
	}
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto i
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto a
	}
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x != 48 {
		goto a
	}
	goto b
k:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		n = g
		goto r
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	n = S
r:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, h, p, i, q, r, s, t, u, c, v, w, j, k, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, e, N int32
	var O, P, l, Q, R, f int32
	var g, S, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 3 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if q == 1 {
		l = i
		goto d
	}
	f = i
e:
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b - 1
	Q = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	f = Q
	goto e
f:
	if 3 < uint32(h) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v + -3 {
	case 0:
		goto a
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
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 2
	e = l1 + 28
q:
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	if N == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O
h:
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b
	return 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = L
	goto q
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto a
	}
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto i
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto a
	}
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x != 48 {
		goto a
	}
	goto b
k:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		n = g
		goto s
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	n = S
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if P != 1 {
		f = e
		goto e
	}
	l = e
	goto d
}
func Fn4025(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, v, b, w, g, h, n, x, o, y, z, A, i, B, C, D int32
	var j, p, E, q, F, r, G, f, H, I, s, J, K, L, k, e int32
	var N, O, P, t, Q, R, u, S, d int32
	var T, U, V, W int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l + v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = w + -1
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(g) < uint32(n) {
		o = g
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if x&64 == 0 {
		goto b
	}
	o = n
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+o<<4)+11)))
	if z&6 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + A
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 10 {
		d = l1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(g) < uint32(p) {
		q = g
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if E&64 == 0 {
		goto f
	}
	q = p
e:
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r = 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+q<<(uint(r)%32))+11)))
	if G&r != 0 {
		d = l1
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	f = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	U = *(*int64)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494179, s)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = K
a:
	m.StepsLeft = c
	return d + 28
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 10 {
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	t = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn5410(m, e)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		d = l1
		goto a
	}
c:
	m.StepsLeft = c
	return 0
g:
	W = *(*int64)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	d = l1
	goto a
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if R == 0 {
		d = l1
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
	d = l1
	goto a
}
func Fn4075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, c, z, l, g, n, A, o, B, C, D, h, p, q, E int32
	var r, d, s, F, G, e, H, I, t, J, i, K, u, L, v, N int32
	var O, P, j, f, Q, R, S, w, T, U, x, V int32
	var W, X, Y int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = k + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = z + -1
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(l) < uint32(n) {
		o = l
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if A&64 == 0 {
		goto b
	}
	o = n
d:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+o<<4)+11)))
	if C&6 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p != 12 {
		r = p
		d = h
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	r = E
	d = q
e:
	if r&255 != 10 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	t = G
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if K == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	v = L + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + P
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 10 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto a
f:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
		W = *(*int64)(unsafe.Add(a, uint32(d)))
		I = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		t = e
		goto g
	}
c:
	m.StepsLeft = b
	return 0
h:
	Y = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto a
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if U == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
	goto a
}
func Fn4110(m *base.Module, l0 int32, l1 int32) int32 {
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
	if x&1 == 0 {
		goto d
	}
	if i&255 != 12 {
		d = g
		n = i
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	d = l
	n = y
e:
	if n&255 != 10 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if D == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = d
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	m.StepsLeft = b - 1
	P = Fn5240(m, O, c)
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
	Fn3615(m)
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
	u = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, U)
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
	if i&255 != 10 {
		c = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = f
	goto a
f:
	m.StepsLeft = b - 1
	h = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
		X = *(*int64)(unsafe.Add(a, uint32(d)))
		B = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(d))) = h
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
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
	goto a
}
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, c, u, v, g, i, w, x, o, y, d, j, e, z, A int32
	var k, B, C, D, f, E, F, h, G, H, I, J, K, p, L, N int32
	var q, O, P, l, Q, r, R, s, S, T, U int32
	var V int64
	n = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w != 6 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = n
	j = x
g:
	e = l0 + v
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 2, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != e {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 1 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return U + 28
f:
	m.StepsLeft = b - 1
	o = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		d = o
		j = o
		goto g
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto b
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 15 {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
i:
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J == 0 {
		p = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
}
func Fn4225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, n, o, v, w, i, p, x, q, g, y, r, z, j int32
	var d, e, A, B, k, C, D, E, f, F, G, h, H, I, J, K int32
	var L, s, N, O, t, P, Q int32
	var R int64
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o != 0 {
		i = n
		p = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	i = 11252440
	p = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y
	d = q
g:
	e = l0 + x
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 2, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != e {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 1 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	r = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = r
	d = r
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto b
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		s = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	if K == 0 {
		s = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
}
func Fn4304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, c, u, v, g, i, w, x, o, y, d, j, e, z, A int32
	var k, B, C, D, f, E, F, h, G, H, I, J, K, p, L, N int32
	var q, O, P, l, Q, r, R, s, S, T, U int32
	var V int64
	n = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w != 6 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = n
	j = x
g:
	e = l0 + v
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 5, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 5, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != e {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 1 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return U + 28
f:
	m.StepsLeft = b - 1
	o = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		d = o
		j = o
		goto g
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto b
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 15 {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
i:
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J == 0 {
		p = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
}
func Fn4305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, n, o, v, w, i, p, x, q, g, y, r, z, j int32
	var d, e, A, B, k, C, D, E, f, F, G, h, H, I, J, K int32
	var L, s, N, O, t, P, Q int32
	var R int64
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o != 0 {
		i = n
		p = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	i = 11252440
	p = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y
	d = q
g:
	e = l0 + x
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 5, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 5, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != e {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 1 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	r = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = r
	d = r
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto b
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		s = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	if K == 0 {
		s = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
}
func Fn4342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, g, J, o, p, q, K, e, L, N, O, P, r, s int32
	var Q, t, u, v, R, S, T, U, w, h, V, x, k, y, W, z int32
	var X, A, Y, Z, d, B, C, aa, i, D, ab, l, j, f, E, ac int32
	var n, ad, ae, af, ag, ah, ai, aj, F, ak, al, G int32
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch J + -8 {
	case 0:
		x = g
		goto f
	default:
		e = g
	case 2:
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	if P != 0 {
		goto c
	}
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r != 10 {
		t = e
		u = r
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	u = Q
l:
	v = u & 255
	switch v {
	case 0:
		w = 8464064
		goto g
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	U = Fn3416(m, v)
	a = m.M
	b = m.StepsLeft
	h = U
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn5353(m, 8457689, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = al
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return G
f:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	z = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if z != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X + A
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429930, c+A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 8
	q = o + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == p {
		x = q
		goto f
	}
	e = q
	goto j
a:
	m.StepsLeft = b
	return 0
g:
	h = w
	goto d
n:
	w = 8477836
	goto g
m:
	h = 8481809
	goto d
o:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = T + 16
	goto d
q:
	d = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&1 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if C == i {
		goto b
	}
	if B&4 != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D == 0 {
		l = C
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = ab
r:
	j = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto t
	}
	f = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = base.B2i32(f != 0)
	if f == l {
		n = E
		goto e
	}
	if f == 0 {
		n = E
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = ac
	goto u
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ai = m.T0[z].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ak + 28
	goto p
h:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3156(m, d, ae, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto c
v:
	if n != 0 {
		goto b
	}
	goto h
w:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = ad
	goto s
e:
	goto v
t:
	if j != i {
		goto w
	}
	n = 1
	goto e
}
func Fn4433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, h, u, v, w, x, i, d, j, y, k, z, l int32
	var A, B, n, e, C, D, E, o, f, F, G, H, I, g, J, p int32
	var q int32
	_ = E
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(r)+52))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if w != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[59])) = l0
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i == 0 {
		goto f
	}
	d = c + 48
	j = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if y == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	n = j + -1
	if n != 0 {
		d = d + 16
		j = n
		goto g
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e&134479872 == 0 {
		goto h
	}
	if e&134217728 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	if e&262144 == 0 {
		goto j
	}
	E = 312
	o = *(*int32)(unsafe.Add(a, _consts[123]))
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[124])) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, _consts[125])) = G
	*(*int32)(unsafe.Add(a, _consts[123])) = f
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	if I == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if J == 149 {
		q = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = g
	p = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	goto c
j:
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	goto c
d:
	m.StepsLeft = b
	return q
k:
	q = l1 + 28
	goto d
}
func Fn4449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, e, u, f, l, n, v, o, g, w, x, y, z, h int32
	var A, B, C, d, i, D, E, j, F, G, H, I, J, K, L, N int32
	var O, p, P, Q, k, R, q, S, r, T, U, V int32
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + u
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch l + -8 {
	case 0:
		o = f
		goto e
	case 1:
		goto d
	case 2:
		goto h
	default:
	}
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3875(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if R == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return V + 28
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	j = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G != 15 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		d = h
		i = h
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B&6 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	i = x
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if v != 8 {
		goto d
	}
	o = n + 8
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4442(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4003(m, j, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, f, k, l, t, u, e, n, o, v, p, g, w, x int32
	var y, z, h, A, B, C, d, i, D, E, j, F, G, H, I, J int32
	var K, L, N, O, q, P, Q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t != 0 {
		e = l
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 11252440
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch n + -8 {
	case 0:
		p = f
		goto e
	case 1:
		goto d
	case 2:
		goto h
	default:
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3875(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
a:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	j = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G != 15 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	q = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		d = h
		i = h
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B&6 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	i = x
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if v != 8 {
		goto d
	}
	p = o + 8
	goto e
i:
	m.StepsLeft = b - 1
	Fn4442(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4003(m, j, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, e, u, f, l, n, v, o, g, w, x, y, z, h int32
	var A, B, d, i, C, D, j, E, F, G, H, I, J, K, L, p int32
	var N, O, k, P, q, Q, r, R, S, T int32
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + u
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch l + -8 {
	case 0:
		o = f
		goto e
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3875(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return T + 28
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	j = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F != 15 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 1
d:
	if d == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		d = h
		i = h
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	i = x
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if v != 8 {
		goto c
	}
	o = n + 8
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4452(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4005(m, j, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, g, i, j, y, z, e, A, k, B, l, C, D, E, F, h int32
	var G, n, d, o, H, p, I, J, K, L, f, N, O, q, P, c int32
	var Q, R, r, S, s, t, T, u, U, v, w, V, W int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y != 0 {
		e = j
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = 11252440
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch A + -8 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	if Q == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
b:
	m.StepsLeft = b
	return 0
d:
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
	q = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = f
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
	c = f
	goto a
j:
	m.StepsLeft = b - 1
	h = Fn5118(m, e)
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
	n = h
	d = h
	goto d
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = E & 1
	goto a
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C != 6 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	n = D
	d = 0
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B != 8 {
		goto k
	}
	l = k + 8
	goto c
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 18 {
		goto l
	}
	if r == 34 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	s = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = s
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.StepsLeft = b
	return V
f:
	m.StepsLeft = b
	return v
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
	s = 3
	goto o
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if T != 1 {
		v = t
		goto f
	}
	w = t
	goto e
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if U == 1 {
		w = u
		goto e
	}
	v = u
	goto f
}
func Fn4503(m *base.Module, l0 int32, l1 int32) int32 {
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
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r + -3 {
	case 0:
		goto b
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
n:
	d = 0
a:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
b:
	d = 1
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(E != 0)
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	c = D + 8
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d = base.B2i32(C != 0)
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if y == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	d = z
	goto a
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d = base.B2i32(v != 0)
	goto a
i:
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
h:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		p = f
		goto p
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	p = N
p:
	if base.F64_ne(p, float64(0)) != 0 {
		goto b
	}
	goto n
c:
	m.StepsLeft = b
	return 0
o:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i == 18 {
		goto q
	}
	if i == 34 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto s
	}
	j = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = j
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return n
r:
	if d == 0 {
		goto u
	}
	m.StepsLeft = b
	return l1 + 56
q:
	if d != 0 {
		goto v
	}
	m.StepsLeft = b
	return l1 + 56
s:
	j = 2
	goto t
v:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		n = k
		goto e
	}
	o = k
	goto d
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		o = l
		goto d
	}
	n = l
	goto e
}
func Fn4596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, d, t, U, V, f, W, u, X, Y, Z, aa, v, ab int32
	var w, x, j, k, y, ac, ad, z, ae, A, af, e, B, ag, ah, l int32
	var n, ai, C, o, D, g, h, aj, E, ak, al, F, p, G, q, r int32
	var am, H, an, s, ao, ap, aq, ar, as, I, at, au, av, aw, J, K int32
	var ax, L, N, O, ay, az, aA, aB, P, i, Q, aC, aD, R, aE, aF int32
	_ = ag
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + T
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch t + -7 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto c
	case 3:
		goto m
	default:
	}
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 10 {
		L = d
		N = J
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ax
n:
	O = N & 255
	switch O {
	case 0:
		P = 8464064
		goto f
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aB = Fn3416(m, O)
	a = m.M
	b = m.StepsLeft
	i = aB
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if aw != 0 {
		goto r
	}
	Q = 8402768
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn5353(m, 8457059, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aD
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aF + 28
m:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	d = au + 8
	goto j
l:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if u == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	X = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, c+28)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[60]))
	if Z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	goto b
g:
	aa = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[127]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+268))
	if w != 0 {
		goto t
	}
	z = 0
u:
	if z == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = ae + 40
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	e = *(*int32)(unsafe.Add(a, uint32(af)+300))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != 0 {
		l = B
		goto v
	}
	m.StepsLeft = b - 1
	ag = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = ah
v:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(ai|l)<<2)))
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
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aj != l {
		goto e
	}
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != ak {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn7207(m, h+16, e+16, E)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		q = g
		goto i
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto h
	}
	p = n + F
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != e {
		g = p
		h = G
		goto w
	}
	q = p
i:
	r = q
x:
	if r == 0 {
		H = aa
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	H = am
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn4818(m, H, f, an, c+8, s, s, s)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ap != 4 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = aq
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	x = w + 1
	j = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x + -1
	y = 0
	if k == y {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+284))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+j)))
	if ad != ab {
		x = k
		j = j + 4
		goto B
	}
C:
	z = base.B2i32(k != y)
	goto u
h:
	r = 0
	goto x
z:
	m.StepsLeft = b - 1
	ar = Fn5109(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = ar
	goto A
f:
	i = P
	goto d
p:
	P = 8477836
	goto f
o:
	i = 8481809
	goto d
q:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	i = aA + 16
	goto d
r:
	Q = 8475133
	goto s
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, d, s, c, t, u, v, g, w, x, i, y, j, z, A int32
	var h, B, k, l, C, D, E, n, F, G, H, I, o, J, K, p int32
	var L, q, N, O, P, e int32
	var Q int64
	f = 0
	r = m.G0
	d = r - 32
	m.G0 = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s != 11 {
		e = f
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if t != 65 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	g = Fn252(m, u, l1, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if x == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l&128 == 0 {
		goto h
	}
	if l&15 != 8 {
		goto i
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	e = f
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
c:
	e = -1
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = E & 64
	if n != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
j:
	m.StepsLeft = b - 1
	G = Fn441(m, d+16, c+8, l1, d+15, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	o = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	if G != 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if K == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	e = f
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn5099(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn4924(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, g, f, p, C, q, D, r, E, h, s, t, i, j, k int32
	var F, G, u, v, w, l, H, I, J, K, L, N, x, O, d, P int32
	var Q, R, S, c, T, y, n, U, V, z, o, W, X, Y, Z, aa int32
	var ab, A, ac, ad int32
	_, _ = K, W
	B = m.G0
	e = B - 16
	m.G0 = e
	g = l0 + 12
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = base.B2i32(uint32(p) <= uint32(f))
	if uint32(p) <= uint32(f) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if E != 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = r + 16
	t = 8474180
	if s != t {
		goto h
	}
	l = 0
d:
	if l != 0 {
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if H == 64 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	K = Fn3385(m, J, 8465870, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return C
b:
	g = g + 4
	f = f + 1
	goto f
i:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if N != 1 {
		goto j
	}
	x = h + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if O != 6 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		c = d
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	c = d
e:
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(T)
	y = c + 16
	m.StepsLeft = b - 1
	n = Fn516(m, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	m.StepsLeft = b - 1
	Fn5342(m, 128, 8519023, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	i = s
	j = t
	k = 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[110]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[110]))))
	if v == w {
		i = i + u
		j = j + u
		k = k + -1
		goto m
	}
	l = v - w
	goto d
n:
	l = 0
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn5342(m, 128, 8421049, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	R = Fn5123(m, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto e
l:
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	W = Fn485(m, n)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[133]))
	if o != Y {
		goto o
	}
	if o == 0 {
		goto c
	}
	if n == z {
		goto c
	}
o:
	m.StepsLeft = b - 1
	Fn500(m, o, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, z, f, A, B, U, C, D, V, W, r, c, g, j, X, Y int32
	var Z, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj, d, l, ak, h int32
	var E, F, al, am, s, t, an, G, u, H, n, o, ao, I, ap, aq int32
	var J, v, K, w, x, i, y, L, N, ar, as, at, au, O, p, av int32
	var q, aw, P, Q, R, S, ax, ay, e int32
	var az int64
	_ = al
	T = m.G0
	z = 16
	f = T - z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	if l2 != 0 {
		r = A
		goto l
	}
	B = l1 + 16
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	C = Fn7208(m, B, 92, U)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto m
	}
	D = C + 1
	*(*int32)(unsafe.Add(a, uint32(f+12))) = D
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = B + V - D
m:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = W
l:
	if r&-2 != 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 4 {
		goto n
	}
	j = 0
	if g == 78 {
		goto o
	}
	if g == 84 {
		goto d
	}
	if g == 116 {
		goto d
	}
	if g != 110 {
		d = j
		goto a
	}
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X|32 != 117 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Y|32 != 108 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Z|32 != 108 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	l = aa
h:
	if l == 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	e = 1
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
g:
	h = 0
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != 0 {
		s = F
		goto p
	}
	m.StepsLeft = b - 1
	al = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = am
p:
	t = *(*int32)(unsafe.Add(a, uint32(E)+16))
	an = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(t+(an|s)<<2)))
	if G == -1 {
		goto i
	}
	u = t + G
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == l1 {
		w = u
		goto j
	}
	n = u
	o = H
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ao != s {
		goto f
	}
	if o == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I != ap {
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn7207(m, o+16, l1+16, I)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		w = n
		goto j
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if J == -1 {
		goto i
	}
	v = t + J
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K != l1 {
		n = v
		o = K
		goto q
	}
	w = v
j:
	x = w
r:
	if x == 0 {
		e = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y&4 != 0 {
		e = h
		goto b
	}
	if y&1 == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, _consts[136]))
	if L&256 != 0 {
		goto k
	}
	if y&2 == 0 {
		goto c
	}
	if L&4096 == 0 {
		goto c
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 6 < uint32(N) {
		goto s
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if ar&64 == 0 {
		goto c
	}
	e = h
	goto b
a:
	l = d
	goto h
n:
	k = 0
	if g|32 != 102 {
		d = k
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if af|32 != 97 {
		d = k
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ag|32 != 108 {
		d = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ah|32 != 115 {
		d = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai|32 != 101 {
		d = k
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[137]))
	d = aj
	goto a
d:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ab|32 != 114 {
		d = j
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ac|32 != 117 {
		d = j
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ad|32 != 101 {
		d = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[138]))
	l = ae
	goto h
e:
	if g != 84 {
		d = j
		goto a
	}
	goto d
i:
	x = 0
	goto r
c:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	Q = 1
	if P&65280 == 0 {
		e = Q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if R&128 == 0 {
		goto t
	}
	if R&15 != 8 {
		goto u
	}
t:
	S = 1
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + S
	e = S
	goto b
s:
	if N != 7 {
		e = h
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if as&64 != 0 {
		e = h
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = m.G0
	O = 16
	p = au - O
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 50
	m.StepsLeft = b - 1
	av = Fn5009(m, at, p+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + O
	if av == 0 {
		e = h
		goto b
	}
	goto c
u:
	m.StepsLeft = b - 1
	Fn5099(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		e = Q
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn5013(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, f, aa, i, ab, z, A, B, ac, C, D, h, ad, e, d int32
	var ae, E, af, F, G, H, j, k, l, ag, ah, I, J, K, n, ai int32
	var o, L, N, p, q, r, aj, ak, O, P, Q, s, al, R, S, T int32
	var t, u, v, am, an, U, V, W, w, X, ao, ap, aq, Y, ar, x int32
	var y, as int32
	var g int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aa == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&8192 == 0 {
		x = f
		y = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = *(*int64)(unsafe.Add(a, uint32(ab+-12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	z = base.I32_wrap_i64(int64(uint64(g) >> 32))
	if z&256 != 0 {
		x = f
		y = i
		goto a
	}
	if z&4194304 == 0 {
		goto i
	}
	A = base.I32_wrap_i64(g)
	B = A + 4
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B
	D = B + ac<<3
j:
	h = C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if ad&1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, _consts[128]))
	E = *(*int32)(unsafe.Add(a, uint32(ae)+252))
	af = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if d != af {
		o = d
		goto l
	}
	F = 16
	G = e + F
	H = E + F
	if G != H {
		goto m
	}
	n = 0
e:
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = ai
l:
	if o != 8 {
		R = o
		goto n
	}
	L = e + 16
	N = 8438359
	if L != N {
		goto o
	}
	s = 0
f:
	if s == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = al
n:
	if R != 9 {
		goto d
	}
	S = e + 16
	T = 8438746
	if S != T {
		goto p
	}
	w = 0
g:
	if w == 0 {
		goto b
	}
d:
	X = h + 8
	if uint32(X) < uint32(D) {
		h = X
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	ao = Fn4900(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8458173, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8452713, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y | 16777216
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	C = c + 16
	D = c + 24
	goto j
b:
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = Y
	y = ar
	goto a
m:
	j = G
	k = H
	l = d
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto r
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[110]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[110]))))
	if J == K {
		j = j + I
		k = k + I
		l = l + -1
		goto q
	}
	n = J - K
	goto e
r:
	n = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
o:
	p = L
	q = N
	r = 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto t
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[110]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[110]))))
	if P == Q {
		p = p + O
		q = q + O
		r = r + -1
		goto s
	}
	s = P - Q
	goto f
t:
	s = 0
	goto f
p:
	t = S
	u = T
	v = 9
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto v
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[110]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[110]))))
	if V == W {
		t = t + U
		u = u + U
		v = v + -1
		goto u
	}
	w = V - W
	goto g
v:
	w = 0
	goto g
c:
	m.StepsLeft = b
	return
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, T, U, c, j, q, r, V, s, W, X, Y, h int32
	var o, t, Z, u, aa, ab, ac, k, v, w, ad, x, ae, e, af, y int32
	var ag, ah, z, ai, aj, A, B, ak, al, C, am, an, ao, ap, aq, D int32
	var ar, as, E, f, l, F, G, at, H, au, av, aw, i, p, I, ax int32
	var J, ay, az, aA, n, K, L, aB, N, aC, g, aD, O, aE, aF, P int32
	var aG, aH, aI int32
	Q = m.G0
	d = Q - 32
	m.G0 = d
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if R == 64 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4960(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 1 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if U != 6 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+256))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != V {
		h = j
		o = q
		goto e
	}
	s = 16
	m.StepsLeft = b - 1
	W = Fn5150(m, c+s, j, r+s, j)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto n
	}
	e = 1
c:
	if e != 0 {
		goto o
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	m.StepsLeft = b - 1
	y = Fn5006(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ah&64 != 0 {
		goto p
	}
	z = 262
q:
	A = z
	B = 16
r:
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487140, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if ap != 0 {
		goto s
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aq)
	m.StepsLeft = b - 1
	D = Fn4940(m, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if as&64 != 0 {
		goto t
	}
	E = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	goto b
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	an = Fn4918(m, l0, 109, 0, d+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l2
	goto b
o:
	m.StepsLeft = b - 1
	Fn5020(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	A = e | l2
	B = 8
	goto r
e:
	t = *(*int32)(unsafe.Add(a, uint32(o)+260))
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if h != Z {
		k = h
		v = o
		goto f
	}
	u = 16
	m.StepsLeft = b - 1
	aa = Fn5150(m, c+u, h, t+u, h)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto v
	}
	e = 2
	goto c
n:
	X = *(*int32)(unsafe.Add(a, _consts[128]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Y
	o = X
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(v)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k != ad {
		goto g
	}
	x = 16
	m.StepsLeft = b - 1
	ae = Fn5150(m, c+x, k, w+x, k)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto g
	}
	e = 3
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = ac
	v = ab
	goto f
g:
	e = 0
	goto c
p:
	z = 6
	goto q
s:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, _consts[128]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+256))
	at = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if l != at {
		i = l
		p = F
		goto h
	}
	H = 16
	m.StepsLeft = b - 1
	au = Fn5150(m, f+H, l, G+H, l)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto w
	}
	g = 1
d:
	if g != 0 {
		goto x
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aD)
	m.StepsLeft = b - 1
	O = Fn4940(m, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aF&64 != 0 {
		goto y
	}
	P = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	goto b
t:
	E = 6
	goto u
x:
	m.StepsLeft = b - 1
	Fn5020(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g | l2
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(p)+260))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if i != ax {
		n = i
		K = p
		goto i
	}
	J = 16
	m.StepsLeft = b - 1
	ay = Fn5150(m, f+J, i, I+J, i)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto A
	}
	g = 2
	goto d
w:
	av = *(*int32)(unsafe.Add(a, _consts[128]))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = aw
	p = av
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(K)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if n != aB {
		goto j
	}
	N = 16
	m.StepsLeft = b - 1
	aC = Fn5150(m, f+N, n, L+N, n)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto j
	}
	g = 3
	goto d
A:
	az = *(*int32)(unsafe.Add(a, _consts[128]))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aA
	K = az
	goto i
j:
	g = 0
	goto d
y:
	P = 6
	goto z
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, n, i, j, C, l, o, p, D, c, E, q, d, e, F int32
	var r, s, G, H, f, g, I, t, u, J, h, K, L, N, O, P int32
	var Q, R, v, w, S, k, T, U, V, W, X, x, y, z, Y, Z int32
	var aa, ab int32
	_, _ = Y, aa
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A != 1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if B != 6 {
		goto b
	}
	n = l1 + 8
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	j = i + 16
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = C
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	c = 0
g:
	if uint32(c) <= uint32(j) {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+-1))))
	if E != 58 {
		goto c
	}
	q = c - j
	d = q + -1
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d == r {
		goto h
	}
	base.MemoryCopy(m, s, j, d)
h:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(s+d))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = H + (q ^ -1)
	m.StepsLeft = b - 1
	g = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	u = g + 16
	if f == t {
		goto i
	}
	base.MemoryCopy(m, u, c+1, f)
i:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(J)
	m.StepsLeft = b - 1
	h = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 369
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(L)
	m.StepsLeft = b - 1
	N = Fn5004(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	m.StepsLeft = b - 1
	Q = Fn5063(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = w + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	m.StepsLeft = b - 1
	Fn5095(m, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	aa = Fn5036(m, l0, l2, 0, l3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	z = 0
	m.StepsLeft = b - 1
	Y = Fn4918(m, z, 128, z, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	k = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+26)) = uint8(U)
	V = 59
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(V)
	m.StepsLeft = b - 1
	W = Fn5063(m, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = y + 4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	goto d
j:
	c = p
	goto g
f:
	o = l + -1
	p = o + j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D != 58 {
		l = o
		goto e
	}
	goto j
a:
	m.StepsLeft = b
	return
}
func Fn5121(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, c, r, s, t, u, v, w, x, f, y, i, z int32
	var A, e, j, B, C, g, h, D, k, E, F, G, H, l, I, J int32
	var K, L, N, O, P, Q int32
	var R, S int64
	var n float64
	_ = P
	o = m.G0
	d = o - 16
	m.G0 = d
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch p + -1 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 6:
		goto h
	case 7:
		goto c
	case 9:
		goto i
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	m.StepsLeft = b - 1
	Fn3475(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[128]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	m.StepsLeft = b - 1
	P = Fn5228(m, K, O, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(n, n) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5112(m, 8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 1 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn3475(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn5283(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	t = Fn5221(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
e:
	y = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	i = Fn3221(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == v {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = c
		goto e
	}
a:
	m.StepsLeft = b
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + -1
	f = c
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto b
}
func Fn5134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, h, f, i, j, k, d, e, c, l, n, y, o, p, z int32
	var A, B, C, D, E, F, G, g, q int32
	var r, s, t int64
	var u, H, v, I, J, K, L, N, O, P, Q, R float64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	h = w<<4&240 | x
	switch h + -68 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	switch h + -84 {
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
	R = Fn5135(m, Q, base.F64_convert_i32_s(F))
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
	P = Fn5135(m, base.F64_convert_i32_s(D), O)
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
	N = Fn5135(m, K, L)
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
	if f < 0 {
		goto i
	}
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = 4
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn5135(m, base.F64_convert_i32_s(A), base.F64_convert_i32_s(f))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto k
	}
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
	if e < 1 {
		goto n
	}
	if e&1 == 0 {
		goto o
	}
	l = e + -1
	r = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	n = base.I32_wrap_i64(r)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) == n>>31 {
		e = l
		c = n
		goto m
	}
	u = base.F64_convert_i32_s(d)
	m.StepsLeft = b - 1
	H = Fn5135(m, u, base.F64_convert_i32_u(l))
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_mul(u, base.F64_convert_i32_s(c)), H)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = 4
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = 4
	goto c
p:
	v = base.F64_convert_i32_s(d)
	m.StepsLeft = b - 1
	I = Fn5135(m, base.F64_mul(v, v), base.F64_convert_i32_u(o))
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
func Fn5217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, o, p, B, h, c, i, C, D, e, q, E, r, F, s, t int32
	var u, f, G, j, v, w, H, I, k, g, l, d, J, n, x, y int32
	var z int32
	A = *(*int32)(unsafe.Add(a, _consts[140]))
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if p == 255 {
		goto c
	}
	B = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(B)
c:
	h = A * 12
	c = o
	i = 0 - o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	e = base.I32_div_s(0-(D+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	q = e + 1
	E = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(E) < uint32(q) {
		x = q
		y = e
		goto a
	}
	z = e
g:
	m.StepsLeft = b
	return z
a:
	*(*int32)(unsafe.Add(a, _consts[142])) = x
	z = y
	goto g
e:
	F = *(*int32)(unsafe.Add(a, _consts[140]))
	s = F*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	u = 11253200
	if t != u {
		goto h
	}
	m.StepsLeft = b - 1
	f = Fn5415(m, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = f
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	v = j * 12
	if v == 0 {
		k = f
		g = j
		goto b
	}
	base.MemoryCopy(m, f, u, v)
	k = f
	g = j
b:
	*(*int32)(unsafe.Add(a, _consts[140])) = g + 8
	l = 12
	d = k + g*l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+l, int32(0), int32(84))
	J = *(*int32)(unsafe.Add(a, _consts[141]))
	n = base.I32_div_s(d-J, l)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	x = n + 1
	y = n
	goto a
f:
	r = -12
	h = h + r
	c = c + 12
	i = i + r
	goto d
h:
	m.StepsLeft = b - 1
	w = Fn5417(m, t, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, _consts[141])) = w
		I = *(*int32)(unsafe.Add(a, _consts[140]))
		k = w
		g = I
		goto b
	}
i:
	m.StepsLeft = b
	return 0
}
func Fn5218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, l, n, F, t, G, u, H, v, w, I, f, x int32
	var J, K, y, z, L, g, A, N, O, i, B, P, C, Q, d, D int32
	var h, R, j, o, S, T, k, p, U, V, E, q, W int32
	var X int64
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	c = r + l0*12
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == l0 {
		i = e
		goto c
	}
	l = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == l0 {
		goto h
	}
	n = r + l*12
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != l1 {
		goto i
	}
	if 4294967293 < uint32(e+-1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if t == 255 {
		goto d
	}
	G = t + -1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(G)
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u == 255 {
		goto j
	}
	H = u + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(H)
j:
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	w = v + l0*12
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = I
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == l0 {
		goto l
	}
	x = v + f*12
	J = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	m.StepsLeft = b - 1
	Fn5223(m, f)
	a = m.M
	b = m.StepsLeft
	f = J
	goto k
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return W
c:
	if 4294967293 < uint32(i+-1) {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if B == 255 {
		goto e
	}
	P = B + -1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(P)
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C == 255 {
		goto m
	}
	Q = C + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(Q)
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(D) < uint32(d) {
		goto n
	}
	h = D
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R&4 == 0 {
		goto p
	}
	j = d
	o = d<<4 | 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == j {
		q = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+o))))
	if T != 0 {
		E = j
		goto f
	}
	j = j + 1
	o = o + 16
	goto q
h:
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	z = y + l0*12
	L = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l0 {
		goto s
	}
	A = y + g*12
	N = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	m.StepsLeft = b - 1
	Fn5223(m, g)
	a = m.M
	b = m.StepsLeft
	g = N
	goto r
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	l = K
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l0
	goto a
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	i = O
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l0
	goto t
n:
	h = d
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	goto a
f:
	q = E
	goto b
p:
	k = d
	p = d*24 + 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == k {
		q = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V != 0 {
		E = k
		goto f
	}
	k = k + 1
	p = p + 24
	goto u
}
func Fn5287(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, f, H, I, J, n, K, L, N, g, o, O, P, t, p int32
	var Q, R, d, c, S, i, T, j, U, u, k, V, q, e, v, w int32
	var x, y, r, z, A, B, s, C, D, W, h, E, X, Y, Z, aa int32
	var ab, F, ac int32
	_ = Z
	l = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, _consts[143])) = 2700
	*(*int32)(unsafe.Add(a, _consts[144])) = 2701
	*(*int32)(unsafe.Add(a, _consts[145])) = 2702
	*(*int32)(unsafe.Add(a, _consts[68])) = l
	*(*int32)(unsafe.Add(a, _consts[128])) = l
	m.StepsLeft = b - 1
	Fn5199(m, 11253844, 1024, 2703, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, 11253844)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = 2704
	*(*int32)(unsafe.Add(a, _consts[147])) = 2705
	*(*int32)(unsafe.Add(a, _consts[148])) = 2706
	m.StepsLeft = b - 1
	n = Fn5292(m, 8581403, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = n
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L | 512
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(N)
	g = l
	o = 11253904
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 256 {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn5420(m, 352)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = O
	d = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 352 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	if c&3 == 0 {
		e = c
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 0 {
		goto h
	}
	E = c - c
i:
	m.StepsLeft = b - 1
	X = Fn5292(m, c, E, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[128]))
		*(*int32)(unsafe.Add(a, uint32(aa+d))) = X
		ab = *(*int32)(unsafe.Add(a, _consts[128]))
		F = *(*int32)(unsafe.Add(a, uint32(ab+d)))
		ac = *(*int32)(unsafe.Add(a, uint32(F)+4))
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = ac | 512
		d = d + 4
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(g)
	t = 1
	m.StepsLeft = b - 1
	p = Fn5292(m, f+14, t, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if 127 < uint32(g) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = R | 512
j:
	g = g + 1
	o = o + 4
	goto d
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	E = h - c
	goto i
b:
	v = e + -5
	w = e + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	y = v + x
	r = w + x
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = r
		goto k
	}
	B = y
	s = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if W != 0 {
		B = D
		s = s + C
		goto l
	}
	h = D
	goto c
h:
	i = c + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		h = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		h = j
		goto c
	}
	u = 3
	k = c + u
	if k&u == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		h = k
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		h = q
		goto c
	}
	e = q
	goto b
}
func Fn5356(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, d, p, q, r, g, s, t, u, e, v, h int32
	var w, x, y, z, i, A, B, C, D, E, j, F, G, f, H, I int32
	var J, K int64
	_, _, _ = o, q, E
	k = m.G0
	c = k - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n == 11250240 {
		goto c
	}
	o = 640
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	J = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
	m.StepsLeft = b - 1
	q = Fn92(m, 11252976, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = g
	m.StepsLeft = b - 1
	s = Fn4815(m, g, c+32, c, 1, c+16, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	i = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if D != 0 {
		goto c
	}
	E = 11252976
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	if 1 <= j {
		goto i
	}
	f = 0
j:
	if f != 0 {
		K = *(*int64)(unsafe.Add(a, uint32(f)))
		H = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, _consts[106])) = H
		*(*int64)(unsafe.Add(a, _consts[107])) = K
		I = *(*int32)(unsafe.Add(a, _consts[150]))
		*(*int32)(unsafe.Add(a, _consts[150])) = I + -1
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	G = *(*int32)(unsafe.Add(a, _consts[152]))
	f = F + G*(j+-1)
	goto j
}
func Fn5380(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, c, t, k, e, l, u, f, v, n, g, w, o, p int32
	var q, h, r, x, y, s, z, A, B, C, D, E, F, G int32
	if l1&2097151 != 0 {
		goto c
	}
	i = l0 + 156
	d = 0
	j = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != l1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = c & 2097151
	if l != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5380(m, l0, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5370(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = F - e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G - e
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = c
	j = c + 8
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto h
i:
	f = c & -2097152
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != l0 {
		goto k
	}
	n = int32(uint32(l) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(f|n<<2)+416))
	if -1 < g {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = g << 2 & 124
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w - p
	q = l0 + o
	h = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	r = 16711935
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c+p+-4))) = base.I32_rotr(h&r, int32(8)) | base.I32_rotr(h, int32(24))&r ^ x
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = c
	goto b
a:
	m.StepsLeft = b
	return
l:
	if c&4095 != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y - s<<12
	m.StepsLeft = b - 1
	Fn5381(m, l0, f, n, s)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, r, e, s, t, g, u, v, f, h, w, i, x, j, y, c int32
	var k, z, l, n, A, o, p, d, q int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l4 == 0 {
		c = a
		goto b
	}
	if uint32(a) < 192 {
		c = a
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	e = r & 63
	if a&32 != 0 {
		goto c
	}
	c = a<<6&1984 | e
b:
	if l1 != 2 {
		goto d
	}
	k = 1
	switch c + -10 {
	case 0:
		d = k
		goto a
	default:
		q = 0
	case 3:
		goto e
	}
f:
	return q
c:
	if a&16 == 0 {
		s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
		c = e<<6 | a<<12&61440 | s&63
		goto b
	}
	if a&8 == 0 {
		t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
		g = 63
		u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
		c = e<<12 | a<<18&1835008 | t&g<<6 | u&g
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = 63
	h = v & f
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	i = w & f
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	j = x & f
	if a&4 == 0 {
		c = e<<18 | a<<24&50331648 | j<<12 | i<<6 | h
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	c = e<<24 | a<<30&1073741824 | j<<18 | i<<12 | h<<6 | y&63
	goto b
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	q = 1
	goto f
d:
	n = 1
	switch c + -10 {
	case 0, 1, 2:
		d = n
		goto a
	case 3:
		goto g
	default:
	}
	if uint32(c+-8232) < 2 {
		goto h
	}
	if c == 133 {
		goto i
	}
	return 0
e:
	if uint32(l2+-1) <= uint32(l0) {
		d = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if z == 10 {
		goto j
	}
	l = 1
k:
	d = l
	goto a
j:
	l = 2
	goto k
h:
	d = 3
	goto a
i:
	if l4 != 0 {
		goto l
	}
	p = 1
m:
	d = p
	goto a
g:
	if uint32(l2+-1) <= uint32(l0) {
		d = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if A == 10 {
		goto n
	}
	o = 1
o:
	d = o
	goto a
n:
	o = 2
	goto o
l:
	p = 2
	goto m
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, w, x, h, c, g, l, i, y, z, n, e int32
	var f, A, B, C, D, E, j, F, G, o, H, p, I, q, J, r int32
	var K, L, N, O, k int32
	if l0 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn5539(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return k
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 1
	m.StepsLeft = b - 1
	L = Fn5592(m, d, l4, l2, l3, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + -1
	k = L
	goto c
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if t&64 != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = u + 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = x
	c = l4
	g = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		k = c
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if l == 6 {
		goto k
	}
	if l != 0 {
		goto l
	}
	r = c
m:
	h = h + -1
	c = r
	g = g + (v<<1&8 ^ 24)
	goto j
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	f = Fn5539(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	j = 0
o:
	if e == 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	q = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	if p&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	if j == 0 {
		goto h
	}
	r = j
	goto m
k:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	n = z
	e = 0
	goto e
l:
	m.StepsLeft = b - 1
	i = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		n = i
		e = i
		goto e
	}
	k = c
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B + 1
	m.StepsLeft = b - 1
	C = Fn5592(m, f, c, l2, l3, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E + -1
	j = C
	goto o
p:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, e, n, c, o, f, g, p, q, r, s, t, u, v int32
	var w, h, x, y, z, A, B, C, i, D, E, F, G, j, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k, p, r, t, v, x, z, B, D, F, H, J, L, O, Q, S
	_, _, _, _ = V, X, Z, ab
	m.StepsLeft = a - 1
	k = Fn176(m, 10315152, l1, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	e = 11
	m.StepsLeft = a - 1
	n = Fn5535(m, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn7235(m, n+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn5535(m, e, c)
	b = m.M
	a = m.StepsLeft
	if o == d {
		goto b
	}
	f = c
c:
	*(*int32)(unsafe.Add(b, _consts[154])) = f
	g = 1
	m.StepsLeft = a - 1
	p = Fn238(m, 8525417, 18, g, g, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn238(m, 8525402, 14, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn238(m, 8531320, 19, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn238(m, 8527914, 22, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	x = Fn238(m, 8519298, 19, h, h, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn238(m, 8531340, 24, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn238(m, 8531294, 25, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	D = Fn238(m, 8520621, 16, i, i, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn238(m, 8524249, 13, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 1
	m.StepsLeft = a - 1
	H = Fn238(m, 8524312, 19, j, j, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn238(m, 8524156, 26, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn238(m, 8524129, 26, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn238(m, 8524381, 19, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn238(m, 8524209, 26, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn238(m, 8524183, 25, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a - 1
	V = Fn240(m, 8527180, 12, U, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn238(m, 8524431, 18, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn238(m, 8524412, 18, 44, 1, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn239(m, 8520604, 16, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn7238(m, c)
	b = m.M
	a = m.StepsLeft
	f = 0
	goto c
}
func Fn5786(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, z, f, k, Y, x, g, h, Z, aa, A, ab, ac, ad, y int32
	var ae, B, af, l, i, C, D, E, F, ag, ah, n, j, G, H, I int32
	var J, K int32
	var L, N, o, ai, aj, O, P, ak, al, Q, am, R, p, an, ao, S int64
	var T, ap, aq, U, ar, V, W, d, q, r, s, t, u, v, w, e int64
	X = m.G0
	c = X - 80
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if z != 0 {
		f = z
	} else {
		f = l1 + 64
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if uint64(L) < 241 {
		J = l1 + 256
		K = base.I32_wrap_i64(L)
		W = *(*int64)(unsafe.Add(a, uint32(l1)+544))
		if W == 0 {
			m.StepsLeft = b - 1
			Fn5787(m, c, J, K, 0, f)
			a = m.M
			b = m.StepsLeft
		} else {
			m.StepsLeft = b - 1
			Fn5787(m, c, J, K, W, 10372544)
			a = m.M
			b = m.StepsLeft
		}
	} else {
		k = c + 16
		Y = m.G0
		x = 64
		g = Y - x
		m.G0 = g
		base.MemoryCopy(m, k, l1, x)
		h = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(h) < uint32(x) {
			y = 64 - h
			if y == 0 {
			} else {
				base.MemoryCopy(m, g, l1+h+448, y)
			}
			if h == 0 {
			} else {
				base.MemoryCopy(m, g+y, l1+256, h)
			}
			ae = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn5792(m, k, g, f+ae+-7)
			a = m.M
			b = m.StepsLeft
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(g))) = Z
			aa = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			A = l1 + 256
			ab = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn5789(m, k, g, aa, A, int32(uint32(h+-1)>>6), f, ab)
			a = m.M
			b = m.StepsLeft
			ac = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			ad = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn5792(m, k, A+ac+-64, f+ad+-7)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = g + 64
		B = 16
		N = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		af = m.G0
		l = af - B
		m.G0 = l
		o = N * -7046029288634856825
		i = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if i == 64 {
				break
			}
			C = f + 11 + i
			D = 8
			ai = *(*int64)(unsafe.Add(a, uint32(C+D)))
			E = c + B + i
			aj = *(*int64)(unsafe.Add(a, uint32(E+D)))
			O = ai ^ aj
			P = 0
			ak = *(*int64)(unsafe.Add(a, uint32(C)))
			al = *(*int64)(unsafe.Add(a, uint32(E)))
			Q = ak ^ al
			m.StepsLeft = b - 1
			Fn7264(m, l, O, P, Q, P)
			a = m.M
			b = m.StepsLeft
			am = *(*int64)(unsafe.Add(a, uint32(l)+8))
			o = O*Q ^ am + o
			i = i + 16
			continue
			break
		}
		m.G0 = l + 16
		R = (int64(uint64(o)>>37) ^ o) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(c))) = int64(uint64(R)>>32) ^ R
		F = 16
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		ah = m.G0
		n = ah - F
		m.G0 = n
		p = N*-4417276706812531889 ^ -1
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if j == 64 {
				break
			}
			G = f + ag + -11 + j
			H = 8
			an = *(*int64)(unsafe.Add(a, uint32(G+H)))
			I = c + F + j
			ao = *(*int64)(unsafe.Add(a, uint32(I+H)))
			S = an ^ ao
			T = 0
			ap = *(*int64)(unsafe.Add(a, uint32(G)))
			aq = *(*int64)(unsafe.Add(a, uint32(I)))
			U = ap ^ aq
			m.StepsLeft = b - 1
			Fn7264(m, n, S, T, U, T)
			a = m.M
			b = m.StepsLeft
			ar = *(*int64)(unsafe.Add(a, uint32(n)+8))
			p = S*U ^ ar + p
			j = j + 16
			continue
			break
		}
		m.G0 = n + 16
		V = (int64(uint64(p)>>37) ^ p) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(V)>>32) ^ V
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
func Fn5829(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, c, d, E, l, e, F, G, n, H, I, f, J, o, p int32
	var K, L, q, r, N, O, s, t, u, P, Q, v, w, R, S, g int32
	var T, U, V, x, y, h, i, j, z, A, B, C, W int32
	k = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(d+-5) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	z = 1
	A = k
	B = l
	C = l
h:
	m.StepsLeft = b - 1
	Fn3421(m, z, A, 0, B, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	e = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
k:
	f = l0 + 64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J != 6 {
		goto l
	}
	q = f
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d == 2 {
		g = 0
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O + -2 {
	case 0:
		goto n
	case 1:
		s = 1
		goto c
	default:
	}
	t = 3
	u = l0 + 80
	m.StepsLeft = b - 1
	P = Fn3443(m, u, c+7, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	h = t
	i = 2
	j = u
e:
	z = 9
	A = h
	B = i
	C = j
	goto h
a:
	m.StepsLeft = b
	return
f:
	h = x
	i = 4
	j = y
	goto e
j:
	n = 1
	m.StepsLeft = b - 1
	H = Fn3453(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		x = n
		y = e
		goto f
	}
	goto k
l:
	o = c + 12
	p = 2
	m.StepsLeft = b - 1
	K = Fn3453(m, f, o, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		x = p
		y = f
		goto f
	}
	q = o
	goto m
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	m.StepsLeft = b - 1
	Fn5830(m, l1, T, r+16, N, U, 0, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
d:
	v = 4
	if d != v {
		g = 0
		goto b
	}
	w = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R == 7 {
		goto o
	}
	h = v
	i = 6
	j = w
	goto e
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(s)
	goto d
n:
	s = 0
	goto c
o:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	g = S
	goto b
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f, E, q, j, k, F, g, r, h, G, l, n, s, i, d int32
	var H, t, u, I, v, c, J, K, L, N, O, P, Q, R, S, w int32
	var T, U, x, V, y, W, X, Y, o, z, Z, A, aa, ab, ac, ad int32
	var ae, af, B, ag, p, ah, ai, C, aj, e int32
	_, _, _ = K, N, ad
	D = m.G0
	f = D - 16
	m.G0 = f
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if E != 7 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	if 57 < j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 47 < j {
		goto j
	}
	if j != 45 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if uint32((F+-58)&255) < 246 {
		goto d
	}
j:
	g = l2 + 16
	r = f + 12
	h = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = base.B2i32(G == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(g+l))))
	if uint32(k) < 2 {
		goto k
	}
	if n == 48 {
		c = h
		goto b
	}
k:
	s = k - l
	if 10 < s {
		c = h
		goto b
	}
	if n < 51 {
		goto l
	}
	if s == 10 {
		c = h
		goto b
	}
l:
	i = l + 1
	d = n + -48
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if k != i {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 45 {
		goto o
	}
	t = 0
	if d+-1 < t {
		c = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - d
p:
	c = 1
b:
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	K = Fn5242(m, q, J, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	p = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ah&64 != 0 {
		e = p
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	if C != 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = p
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if P == 0 {
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if Q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 9
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if R&64 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	if w != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if U == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	y = V + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y != 0 {
		goto q
	}
	e = -1
	goto c
d:
	m.StepsLeft = b - 1
	N = Fn5226(m, q, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	v = (I + -48) & 255
	if 9 < uint32(v) {
		c = h
		goto b
	}
	i = i + 1
	d = d*10 + v
	goto m
o:
	u = 0
	if d < u {
		c = u
		goto b
	}
	goto p
a:
	m.StepsLeft = b
	return 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn3138(m, ac, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if af == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + -1
	goto e
q:
	o = -1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z + o
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		e = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = o
	goto c
}
func Fn5908(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, q, f, r, s, t, d, u, v, w, e int32
	var x, y, z, g, A, B, C, D, E, F, G, h, H, I, J, K int32
	var i, L, N, O, P, Q, j, R, S int32
	_, _, _, _, _, _, _, _, _, _ = r, u, x, A, C, E, H, J, O, R
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	n = Fn3462(m, l, 8466404, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f&64 == 0 {
		d = f
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn3494(m, l1, 8410515, 8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = t
e:
	if d&32 == 0 {
		e = d
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn3494(m, l1, 8466242, 5)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = w
f:
	if e&512 == 0 {
		g = e
		goto g
	}
	m.StepsLeft = a - 1
	x = Fn3494(m, l1, 8465311, 7)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = z
g:
	switch g&7 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	}
b:
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = G & 7168
	if h == 4096 {
		goto k
	}
	if h != 2048 {
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn3494(m, l1, 8559034, 14)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i&16 == 0 {
		j = i
		goto l
	}
	L = *(*int32)(unsafe.Add(b, _consts[128]))
	N = *(*int32)(unsafe.Add(b, uint32(L)+80))
	m.StepsLeft = a - 1
	O = Fn3492(m, l1, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = Q
l:
	if j&65664 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	R = Fn3494(m, l1, 8391655, 8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	E = Fn3494(m, l1, 8502116, 9)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	C = Fn3494(m, l1, 8480924, 7)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	A = Fn3494(m, l1, 8514846, 6)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	J = Fn3494(m, l1, 8559021, 12)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, k, l, n, x, y, o, z, A, B, i, C, D int32
	var E, c, e, F, G, g, H, I, f, J, p, q, r, s, K, L int32
	var j, N, h, O, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k+-16)))
	if l != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if x == y {
		goto b
	}
h:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(k+-12)))
	m.StepsLeft = b - 1
	Fn5911(m, d+8, l, A, 8581403)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i+C)+16)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(E) {
		goto j
	}
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
i:
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	h = N
	goto c
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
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
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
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
		goto m
	}
	q = p
n:
	r = q + 1
	if r == 0 {
		goto o
	}
	s = 16
	base.MemoryCopy(m, f+s, c+s, r)
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		j = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + -1
	j = f
	goto e
m:
	q = e
	goto n
k:
	t = 6
	goto l
}
func Fn5957(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, g, l, x, y, n, z, A, B, C, D, E int32
	var j, F, G, H, c, e, I, J, h, K, L, f, N, o, p, q int32
	var r, O, P, k, Q, i, R, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(w+-16)))
	if g != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	if l == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if x == y {
		goto b
	}
h:
	n = 0
	m.StepsLeft = b - 1
	Fn5351(m, n, 8408976, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	m.StepsLeft = b - 1
	Fn5912(m, d+8, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F)+16)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(H) {
		goto j
	}
	i = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, _consts[68]))
	i = Q
	goto c
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, c, e&-8+24)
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
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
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
		goto m
	}
	p = o
n:
	q = p + 1
	if q == 0 {
		goto o
	}
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		k = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P + -1
	k = f
	goto e
m:
	p = e
	goto n
k:
	s = 6
	goto l
}
func Fn5963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, T, U, V, g, r, W, X, s, Y, t, Z, e, c, u int32
	var v, aa, w, x, y, h, i, j, ab, ac, z, A, B, k, ad, ae int32
	var d, C, D, af, E, F, G, l, n, o, ag, ah, H, I, J, p int32
	var K, ai, aj, ak, al, am, an, L, N, ao, ap, aq, ar, O, P, as int32
	var at, au, Q, R, av, aw, ax, q, ay int32
	_, _, _, _ = al, ap, at, aw
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(V+-16)))
	if g != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	if r == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+16))
	X = *(*int32)(unsafe.Add(a, _consts[155]))
	if W == X {
		goto a
	}
h:
	s = 0
	m.StepsLeft = b - 1
	Fn5351(m, s, 8408976, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+11)))
	if Z&1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, _consts[128]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+256))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if c != aa {
		d = c
		C = u
		goto i
	}
	w = 16
	x = e + w
	y = v + w
	if x != y {
		goto j
	}
	k = 0
d:
	if k == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, _consts[128]))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = ae
	C = ad
i:
	D = *(*int32)(unsafe.Add(a, uint32(C)+260))
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if d != af {
		goto l
	}
	E = 16
	F = e + E
	G = D + E
	if F != G {
		goto m
	}
	p = 0
e:
	if p == 0 {
		goto n
	}
l:
	m.StepsLeft = b - 1
	K = Fn4823(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if K != 0 {
		q = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	al = Fn3405(m, ak, aj, 8399538, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	Fn5906(m, q, l1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
n:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if O != 0 {
		goto o
	}
	P = 0
	as = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	at = Fn3405(m, as, P, 8444340, P)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
k:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if L != 0 {
		q = L
		goto c
	}
	N = 0
	ao = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	ap = Fn3405(m, ao, N, 8444407, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
j:
	h = x
	i = y
	j = c
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[110]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[110]))))
	if A == B {
		h = h + z
		i = i + z
		j = j + -1
		goto p
	}
	k = A - B
	goto d
q:
	k = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
m:
	l = F
	n = G
	o = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[110]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[110]))))
	if I == J {
		l = l + H
		n = n + H
		o = o + -1
		goto r
	}
	p = I - J
	goto e
s:
	p = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
o:
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if Q != 0 {
		q = Q
		goto c
	}
	R = 0
	av = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	aw = Fn3405(m, av, R, 8403712, R)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5994(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, k, l, n, x, y, o, z, A, B, i, C, D int32
	var E, c, e, F, G, g, H, I, f, J, p, q, r, s, K, L int32
	var j, N, h, O, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k+-16)))
	if l != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if x == y {
		goto b
	}
h:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(k+-12)))
	m.StepsLeft = b - 1
	Fn5911(m, d+8, l, A, 8581403)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i+C)+16)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(E) {
		goto j
	}
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
i:
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	h = N
	goto c
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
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
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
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
		goto m
	}
	q = p
n:
	r = q + 1
	if r == 0 {
		goto o
	}
	s = 16
	base.MemoryCopy(m, f+s, c+s, r)
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		j = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + -1
	j = f
	goto e
m:
	q = e
	goto n
k:
	t = 6
	goto l
}
func Fn6045(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, d, i, u, v, j, w, x, y, z, A int32
	var B, f, C, D, E, k, F, G, H, I, J, K, l, L, N, O int32
	var e, n, P, Q, R, S, T, g, h, U, o, V int32
	_, _ = z, I
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	r = Fn3462(m, q, 8389025, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if d != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	if u == v {
		goto b
	}
d:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	x = Fn3467(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	z = 324
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	f = Fn3162(m, d, B, 1, c+44)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = A
	if f != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = E + k
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + k
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	I = Fn3405(m, H, G, 8433788, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 10 {
		e = f
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	N = Fn3634(m, l, L, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	e = l + 8
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if P&33554431 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	R = Fn3590(m, n, Q, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
g:
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if o&65280 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	goto b
}
func Fn6049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, k, l, n, x, y, o, z, A, i, B, C, D int32
	var c, e, E, F, g, G, H, f, I, p, q, r, s, J, K, j int32
	var L, h, N, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k+-16)))
	if l != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if x == y {
		goto b
	}
h:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn6050(m, d+8, l, k+-32, 8581403)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B)+16)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(D) {
		goto j
	}
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	h = L
	goto c
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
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
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(p) {
		goto m
	}
	q = p
n:
	r = q + 1
	if r == 0 {
		goto o
	}
	s = 16
	base.MemoryCopy(m, f+s, c+s, r)
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		j = f
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + -1
	j = f
	goto e
m:
	q = e
	goto n
k:
	t = 6
	goto l
}
func Fn6064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, D, E, i, d, o, F, G, p, H, I, J int32
	var K, L, f, j, N, O, P, Q, R, S, e, T, q, r, k, l int32
	var s, t, U, V, u, g, v, h, w, x, W, X, y, Y, n, Z int32
	var aa, ab, ac, ad, ae, af int32
	_, _ = R, W
	z = m.G0
	c = z - 32
	m.G0 = c
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	C = Fn3462(m, B, 8568273, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if E != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 119
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if o == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+16))
	G = *(*int32)(unsafe.Add(a, _consts[155]))
	if F == G {
		goto b
	}
g:
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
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
	m.StepsLeft = b - 1
	I = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	K = *(*int32)(unsafe.Add(a, uint32(d)+60))
	L = *(*int32)(unsafe.Add(a, uint32(d)+56))
	f = L
	j = K * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if N == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	R = Fn6065(m, O, d, P, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	f = f + 24
	j = j + -24
	goto h
i:
	e = *(*int32)(unsafe.Add(a, _consts[156]))
	if d == e {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if T&1 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if q != 0 {
		goto m
	}
	w = 0
n:
	if w == 0 {
		goto b
	}
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+-24))))
	if x != 0 {
		y = i + -32
		goto o
	}
	m.StepsLeft = b - 1
	W = Fn3473(m, c+8, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = c + 8
o:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	n = Fn3039(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ac = Fn6065(m, n, d, aa, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5956(m, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
c:
	w = h
	goto n
l:
	u = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == e)
	if g == e {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto p
	}
	h = v
	goto c
m:
	r = q + 1
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = r + -1
	s = 0
	t = base.B2i32(l != s)
	if l == s {
		h = t
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+284))
	V = *(*int32)(unsafe.Add(a, uint32(U+k)))
	if V != e {
		r = l
		k = k + 4
		goto q
	}
	h = t
	goto c
}
func Fn6089(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, g, r, s, h, t, u, v, w, i, x, j, y int32
	var z, A, B, k, C, D, e, E, F, G, l, H, I, J, K, L int32
	var n, N, f, O, P, Q, o, R, S, T, U, V, W int32
	_, _, _ = A, J, V
	p = m.G0
	c = p - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(q+-16)))
	if d != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	if r == s {
		goto a
	}
d:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	v = Fn3462(m, u, 8468905, c+32)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if i != 0 {
		goto e
	}
	j = 1
f:
	m.StepsLeft = b - 1
	y = Fn3473(m, l1, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	A = 324
	B = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+64))
	m.StepsLeft = b - 1
	e = m.T0[D].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = B
	if e == 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&1 != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G + l
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	J = Fn3405(m, I, H, 8429980, c+l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = base.B2i32(x == 0)
	goto f
g:
	if j != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 16
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	V = Fn3405(m, U, T, 8413561, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4818(m, e, n, N, f, f, f, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	if Q == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R | 256
	goto a
}
func Fn6116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, i, l, x, y, n, z, A, B, C, j, D int32
	var E, F, c, e, G, H, g, I, J, f, K, o, p, q, r, L int32
	var N, k, O, h, P, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w+-16)))
	if i != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	if l == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if x == y {
		goto b
	}
h:
	n = 0
	m.StepsLeft = b - 1
	Fn5351(m, n, 8408976, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn6051(m, d+8, A, B+16, 8581403)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j+D)+16)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(F) {
		goto j
	}
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
i:
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	h = O
	goto c
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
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
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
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
		goto m
	}
	p = o
n:
	q = p + 1
	if q == 0 {
		goto o
	}
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		k = f
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + -1
	k = f
	goto e
m:
	p = e
	goto n
k:
	s = 6
	goto l
}
func Fn6159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, aq, ar, as, J, K, p, at, au, L, f, N, O, q, P int32
	var av, aw, ax, ay, v, Q, e, w, l, g, R, h, az, aA, aB, aC int32
	var aD, aE, aF, aG, i, aH, S, x, aI, T, y, aJ, U, z, aK, V int32
	var A, aL, W, B, aM, X, Y, aN, C, Z, aO, aa, ab, r, aP, D int32
	var aQ, aR, E, aS, aT, aU, aV, aW, aX, ac, aY, F, aZ, d, a0, s int32
	var a1, t, a2, ad, u, a3, G, j, ae, af, ag, ah, H, ai, aj, ak int32
	var I, al, am, a4, n, k, o, a5, an, ao, a6 int32
	_, _ = ay, aW
	ap = m.G0
	c = ap - 32
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	ar = Fn3462(m, aq, 8435482, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = K + 1
	if uint32(p) < 32769 {
		goto l
	}
	m.StepsLeft = b - 1
	at = Fn5415(m, p)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = at
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = N + q
	if uint32(N+O) <= uint32(P) {
		goto o
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(aw)
	q = q + 1
	goto n
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	L = c - (K+16)&-16
	m.G0 = L
	f = L
	goto m
p:
	ay = 11250896
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = 0
	e = 5381
	w = Q
	l = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = f + w
	R = v + l
	if uint32(R) < 8 {
		goto r
	}
	h = 33
	az = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	e = (((((((e*h+az)*h+aA)*h+aB)*h+aC)*h+aD)*h+aE)*h+aF)*h + aG
	w = w + 8
	l = l + -8
	goto q
o:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(f+O))) = uint8(ax)
	goto p
s:
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(p) < 32769 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5095(m, F+32)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if d&3 == 0 {
		j = d
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 != 0 {
		goto u
	}
	k = d - d
v:
	m.StepsLeft = b - 1
	o = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	an = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ao = o + 16
	if k == an {
		goto w
	}
	base.MemoryCopy(m, ao, d, k)
w:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+k))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(J+-16))) = ac
	*(*int64)(unsafe.Add(a, uint32(J+-12))) = 0
	goto d
x:
	if E != 0 {
		goto s
	}
	if uint32(p) < 32769 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	aW = Fn3405(m, aV, aU, 8399569, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
r:
	i = f - l
	switch R {
	default:
		C = e
	case 1:
		goto z
	case 2:
		W = e
		B = i
		goto f
	case 3:
		goto A
	case 4:
		U = e
		z = i
		goto g
	case 5:
		goto B
	case 6:
		S = e
		x = i
		goto h
	case 7:
		goto C
	}
D:
	Z = *(*int32)(unsafe.Add(a, _consts[112]))
	aO = *(*int32)(unsafe.Add(a, _consts[113]))
	aa = Z + (aO|C)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto F
	}
	E = 0
G:
	goto x
i:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	C = X*33 + aN
	goto D
f:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	X = W*33 + aM
	Y = B + 1
	goto i
j:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	W = V*33 + aL
	B = A + 1
	goto f
g:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	V = U*33 + aK
	A = z + 1
	goto j
k:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	U = T*33 + aJ
	z = y + 1
	goto g
h:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	T = S*33 + aI
	y = x + 1
	goto k
C:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	S = e*33 + aH
	x = f - l + 1
	goto h
z:
	X = e
	Y = i
	goto i
A:
	V = e
	A = i
	goto j
B:
	T = e
	y = i
	goto k
F:
	r = Z + ab
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aP != C|-2147483648 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aQ != v {
		goto e
	}
	m.StepsLeft = b - 1
	aR = Fn7207(m, D+16, f, v)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		E = r
		goto G
	}
e:
	aa = r + 12
	goto E
c:
	k = n - d
	goto v
b:
	ae = j + -5
	af = j + -4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	ah = ae + ag
	H = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = H
		goto H
	}
	ak = ah
	I = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	am = ak + al
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a4 != 0 {
		ak = am
		I = I + al
		goto I
	}
	n = am
	goto c
u:
	s = d + 1
	if s&3 == 0 {
		j = s
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a1 == 0 {
		n = s
		goto c
	}
	t = d + 2
	if t&3 == 0 {
		j = t
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a2 == 0 {
		n = t
		goto c
	}
	ad = 3
	u = d + ad
	if u&ad == 0 {
		j = u
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a3 == 0 {
		n = u
		goto c
	}
	G = d + 4
	if G&3 != 0 {
		n = G
		goto c
	}
	j = G
	goto b
}
func Fn6166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, t, u, H, I, v, J, K, L, w, N, O int32
	var h, l, P, Q, n, R, f, S, T, o, x, g, p, q, U, i int32
	var y, j, V, r, s, z, k, e, W, A, B, X, C, d, Y, Z int32
	var aa, ab, ac int32
	_, _ = Z, ab
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(G+-16)))
	if t != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if u == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if H == I {
		goto d
	}
j:
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	K = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	h = O
	l = N * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if P == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+84))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if Q != R {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if f != 0 {
		goto l
	}
	o = 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < p {
		goto m
	}
	if p != 45 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((U+-58)&255) < 246 {
		goto c
	}
m:
	i = g + 16
	y = c + 28
	j = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = base.B2i32(V == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(i+r))))
	if uint32(q) < 2 {
		goto n
	}
	if s == 48 {
		d = j
		goto a
	}
n:
	z = q - r
	if 10 < z {
		d = j
		goto a
	}
	if s < 51 {
		goto o
	}
	if z == 10 {
		d = j
		goto a
	}
o:
	k = r + 1
	e = s + -48
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	if q != k {
		goto q
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if W != 45 {
		goto r
	}
	A = 0
	if e+-1 < A {
		d = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - e
g:
	d = 1
a:
	if d == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Z = Fn5242(m, x, Y, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
e:
	h = h + 24
	l = l + -24
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		o = 6
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	o = 262
	goto f
c:
	m.StepsLeft = b - 1
	ab = Fn5226(m, x, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto e
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	C = (X + -48) & 255
	if 9 < uint32(C) {
		d = j
		goto a
	}
	k = k + 1
	e = e*10 + C
	goto p
r:
	B = 0
	if e < B {
		d = B
		goto a
	}
	goto g
	goto g
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, J, K, L, n, u, N, O, v, P, Q, o, R, S, i int32
	var p, T, q, U, c, V, j, W, k, X, w, l, Y, r, d, x int32
	var y, z, A, s, B, C, D, t, E, F, Z, g, e, h, aa, G int32
	var H, ab, ac, ad, ae, af, ag, ah int32
	_ = ag
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(L+-16)))
	if n != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if u == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	O = *(*int32)(unsafe.Add(a, _consts[155]))
	if N == O {
		goto a
	}
h:
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = int32(uint32(Q) >> 8)
	if o != 8388607 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	S = *(*int32)(unsafe.Add(a, _consts[112]))
	i = S
	p = R * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if T == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if U != o {
		goto e
	}
	if l2 == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if c&3 == 0 {
		d = c
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V != 0 {
		goto n
	}
	e = c - c
o:
	m.StepsLeft = b - 1
	h = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	H = h + 16
	if e == G {
		goto p
	}
	base.MemoryCopy(m, H, c, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(ab)
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad + 16
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	ag = Fn3405(m, af, ae, 8428983, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	goto a
e:
	i = i + 24
	p = p + -24
	goto k
m:
	m.StepsLeft = b - 1
	Fn5941(m, l1, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	goto a
c:
	e = g - c
	goto o
b:
	x = d + -5
	y = d + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	s = y + z
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = s
		goto q
	}
	D = A
	t = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z != 0 {
		D = F
		t = t + E
		goto r
	}
	g = F
	goto c
n:
	j = c + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		g = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		g = k
		goto c
	}
	w = 3
	l = c + w
	if l&w == 0 {
		d = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		g = l
		goto c
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto c
	}
	d = r
	goto b
}
func Fn6220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, i, l, x, y, n, z, A, B, j, C, D int32
	var E, c, e, F, G, g, H, I, f, J, o, p, q, r, K, L int32
	var k, N, h, O, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w+-16)))
	if i != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	if l == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if x == y {
		goto b
	}
h:
	n = 0
	m.StepsLeft = b - 1
	Fn5351(m, n, 8408976, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn6161(m, d+8, A+16, i, 8581403)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(j+C)+16)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(E) {
		goto j
	}
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
i:
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	h = N
	goto c
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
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
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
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
		goto m
	}
	p = o
n:
	q = p + 1
	if q == 0 {
		goto o
	}
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		k = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + -1
	k = f
	goto e
m:
	p = e
	goto n
k:
	s = 6
	goto l
}
func Fn6288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, i, z, c, V, W, X, A, B, Y, Z, C, aa, r, d int32
	var s, ab, D, j, t, ac, ad, k, u, ae, af, l, E, e, F, G int32
	var ag, v, w, H, ah, g, I, ai, J, n, aj, h, ak, K, L, x int32
	var y, N, O, al, am, P, o, Q, p, R, an, q, ao, ap, aq, S int32
	var ar, as, T, at, au, av, aw int32
	_ = ar
	U = m.G0
	f = U - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = i + -64
	m.StepsLeft = b - 1
	c = Fn6236(m, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	A = i + -44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != -1 {
		C = B
		goto i
	}
	m.StepsLeft = b - 1
	Fn6250(m, c, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	C = Z
i:
	aa = *(*int32)(unsafe.Add(a, _consts[141]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(aa+C*12+4)))
	if uint32(d) < uint32(r) {
		goto j
	}
	s = d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = ab & 4
	if D == 0 {
		goto l
	}
	j = d
	t = d<<4 | 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == j {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+t))))
	if ad != 0 {
		l = j
		goto f
	}
	j = j + 1
	t = t + 16
	goto m
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F != 12 {
		v = e
		w = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	v = G
	w = ag
o:
	if w&255 != 10 {
		g = v
		I = w
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	g = H + 8
	I = ah
p:
	if I&255 != 8 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i+-40))))
	if ai&4 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	if e != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
j:
	s = r
	goto k
d:
	e = 0
	goto e
f:
	if uint32(r) <= uint32(l) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D == 0 {
		goto r
	}
	e = E + l<<4
	goto e
l:
	k = d
	u = d*24 + 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == k {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+u))))
	if af != 0 {
		l = k
		goto f
	}
	k = k + 1
	u = u + 24
	goto s
r:
	e = E + l*24
	goto e
g:
	ap = *(*int32)(unsafe.Add(a, uint32(i+-40)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	m.StepsLeft = b - 1
	ar = Fn3473(m, l1, S)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(T+-32))) = g
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(T+-35))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(S)+184))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4819(m, au, av, 0, g, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if n == h {
		q = J
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ak&1 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if K != 0 {
		goto v
	}
	R = 0
w:
	if R == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	q = an
t:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
c:
	R = p
	goto w
u:
	P = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(o == h)
	if o == h {
		p = Q
		goto c
	}
	if o != 0 {
		P = o
		goto x
	}
	p = Q
	goto c
v:
	L = K + 1
	x = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = L + -1
	N = 0
	O = base.B2i32(y != N)
	if y == N {
		p = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+284))
	am = *(*int32)(unsafe.Add(a, uint32(al+x)))
	if am != h {
		L = y
		x = x + 4
		goto y
	}
	p = O
	goto c
}
func Fn6398(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, ab, ac, ad, i, ae, D, af, ag, ah, ai, aj, ak, al, am int32
	var e, d, s, t, an, j, E, k, ao, u, v, F, l, g, ap, G int32
	var H, aq, I, f, n, ar, as, at, J, au, K, av, L, N, o, aw int32
	var ax, w, O, ay, az, x, y, aA, P, z, Q, p, q, aB, R, aC int32
	var aD, S, A, T, B, U, h, aE, V, aF, W, X, Y, aG, C, Z int32
	var aH, r, aI int32
	var aJ int64
	_, _ = al, ay
	aa = m.G0
	c = aa - 48
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	ac = Fn3462(m, ab, 8523688, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(i+-48)))
	if ae != -1 {
		goto k
	}
	D = 0
	m.StepsLeft = b - 1
	Fn5351(m, D, 8507004, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i+-39))))
	if ag&1 != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 16
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	al = Fn3405(m, ak, aj, 8559127, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto c
l:
	e = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < s {
		goto m
	}
	if s != 45 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((an+-58)&255) < 246 {
		goto d
	}
m:
	j = d + 16
	E = c + 44
	k = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = base.B2i32(ao == 45)
	v = int32(*(*int8)(unsafe.Add(a, uint32(j+u))))
	if uint32(t) < 2 {
		goto n
	}
	if v == 48 {
		f = k
		goto a
	}
n:
	F = t - u
	if 10 < F {
		f = k
		goto a
	}
	if v < 51 {
		goto o
	}
	if F == 10 {
		f = k
		goto a
	}
o:
	l = u + 1
	g = v + -48
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	if t != l {
		goto q
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap != 45 {
		goto r
	}
	G = 0
	if g+-1 < G {
		f = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0 - g
s:
	f = 1
a:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar&4 == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(as) <= uint32(n) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = at + n<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if au != 0 {
		w = J
		goto g
	}
f:
	w = 0
g:
	h = w
u:
	if h != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE + V
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565318, c+V)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != 0 {
		x = O
		goto w
	}
	m.StepsLeft = b - 1
	ay = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = az
w:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y+(aA|x)<<2)))
	if P == -1 {
		goto h
	}
	z = y + P
	Q = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Q == d {
		B = z
		goto i
	}
	p = z
	q = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aB != x {
		goto e
	}
	if q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != aC {
		goto e
	}
	m.StepsLeft = b - 1
	aD = Fn7207(m, q+16, d+16, R)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		B = p
		goto i
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S == -1 {
		goto h
	}
	A = y + S
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T != d {
		p = A
		q = T
		goto x
	}
	B = A
i:
	U = B
y:
	h = U
	goto u
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j+l))))
	I = (aq + -48) & 255
	if 9 < uint32(I) {
		f = k
		goto a
	}
	l = l + 1
	g = g*10 + I
	goto p
r:
	H = 0
	if g < H {
		f = H
		goto a
	}
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = K + (av|n)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto f
	}
	o = K + N
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aw != n {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ax == 0 {
		w = o
		goto g
	}
A:
	L = o + 12
	goto z
h:
	U = 0
	goto y
v:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W&65280 == 0 {
		r = h
		goto j
	}
	if W&255 != 10 {
		C = h
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = X + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aG == 0 {
		r = Y
		goto j
	}
	C = Y
B:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
	r = C
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(r)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	goto c
}
func Fn6448(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, j, s, t, u, g, v, w, x, y, z, k, A, B, l int32
	var h, C, e, D, E, n, F, G, f, H, c, I, o, J, K, L int32
	var N, d, O, p, P, Q, R, S int32
	var q int64
	i = l0 + -120
	m.StepsLeft = b - 1
	Fn6355(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+-96)))
	if j == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn333(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-112))))
	if t == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	g = l0 + -48
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 7 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	m.StepsLeft = b - 1
	Fn333(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-32))))
	if y == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+-40)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k&-2 != 2 {
		l = k
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+-16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	l = B
i:
	if l&-2 != 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+-32)))
	if h != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(h)+24))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = C + -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	if e == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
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
	f = l0 + -40
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	if c == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	o = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3458(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
f:
	m.StepsLeft = b - 1
	Fn3219(m, l0)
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
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, g, H, q, I, d, J, n, h, r, s, i, t, o, K int32
	var L, u, N, v, O, j, k, w, c, P, x, y, p, z, A, Q int32
	var l, e, f, R, B, C, S, T, U, D, V, W, X, E, Y, Z int32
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
		goto a
	}
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	if H != 0 {
		goto g
	}
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8499515, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	d = Fn6458(m, g+-4168)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = base.B2i32(h != 0) & base.B2i32(uint32(h) < uint32(r))
	if s != 0 {
		goto i
	}
	i = n + 16
j:
	if s != 0 {
		goto k
	}
	t = 0
l:
	o = r + t
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		j = o
		k = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	u = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		j = o
		k = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = o
	k = i
b:
	w = 0
	m.StepsLeft = b - 1
	c = Fn1434(m, k, j, w, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto n
	}
	l = 0
o:
	if l == 0 {
		goto p
	}
	e = y + (l - x ^ -1)
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = f + 16
	if e == B {
		goto q
	}
	base.MemoryCopy(m, C, l+1, e)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = O
	k = v + 16
	goto b
i:
	i = n + h + 17
	goto j
k:
	t = h ^ -1
	goto l
c:
	m.StepsLeft = b
	return
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	E = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto c
e:
	l = A
	goto o
n:
	z = p + -1
	A = z + x
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q != 46 {
		p = z
		goto m
	}
	goto e
	goto e
}
func Fn6503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, f, k, G, H, l, I, g, n, J, h, K, L int32
	var o, N, p, O, i, q, r, P, Q, s, R, j, t, u, S, T int32
	var v, d, U, V, W, w, x, y, z, A, X, Y, Z, aa, ab, ac int32
	var e, ad, B, C, ae int32
	_, _ = U, aa
	D = m.G0
	c = D - 8208
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	if k != 0 {
		g = k
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn6479(m, f+-4168)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	if l != 0 {
		g = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8389585, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	n = g + 16
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if J == 47 {
		goto f
	}
	h = 0
	m.StepsLeft = b - 1
	K = Fn2818(m, n, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	o = 0
	m.StepsLeft = b - 1
	Fn6840(m, o, 2, 8390781, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	if d != -1 {
		goto h
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[160]))
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = *(*int32)(unsafe.Add(a, _consts[54]))
	if x != 0 {
		z = x
		goto i
	}
	y = 28034768
	*(*int32)(unsafe.Add(a, _consts[54])) = y
	z = y
i:
	if 76 < uint32(w) {
		goto j
	}
	A = w
k:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[161]))))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	m.StepsLeft = b - 1
	Z = Fn7088(m, X+10414028, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 16
	m.StepsLeft = b - 1
	aa = Fn3405(m, V, 0, 8434150, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	R = m.G0
	j = R - 16
	m.G0 = j
	m.StepsLeft = b - 1
	t = Fn7001(m, n, j+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	u = -1
	if t != u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 44
	v = u
m:
	m.G0 = j + 16
	d = v
	goto d
g:
	p = 16
	O = m.G0
	i = O - p
	m.G0 = i
	m.StepsLeft = b - 1
	q = Fn7001(m, c+p, i+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	r = -1
	if q != r {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 44
	s = r
o:
	m.G0 = i + 16
	d = s
	goto d
n:
	P = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	Q = Fn6986(m, q, P, c+4112, 4095)
	a = m.M
	b = m.StepsLeft
	s = Q
	goto o
l:
	S = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	T = Fn6986(m, t, S, c+4112, 4095)
	a = m.M
	b = m.StepsLeft
	v = T
	goto m
h:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c+4112+d))) = uint8(ac)
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = e + 16
	if d == B {
		goto p
	}
	base.MemoryCopy(m, C, c+4112, d)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(C+d))) = uint8(ae)
	goto b
j:
	A = 0
	goto k
}
func Fn6532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, l, C, n, o, h, D, E, F, G, H int32
	var I, J, p, q, K, L, r, N, f, d, O, s, P, i, t, Q int32
	var u, j, R, S, e, g, T, v, w, U, V, W, X, k int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn6527(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	A = Fn2932(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	l = -1
	if l1 != 0 {
		k = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn6533(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n == 0 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	h = Fn5419(m, n+o, o, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	G = Fn2939(m, E, h, F+1, c+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = W
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = X + l2
	k = 0
	goto c
d:
	if l3 != 0 {
		e = d
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if O&1 == 0 {
		e = d
		goto b
	}
	if d == 0 {
		e = d
		goto b
	}
	s = f + d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if P != 10 {
		e = d
		goto b
	}
	i = d + -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	t = 0
	if i == t {
		j = t
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s+-2))))
	if Q != 13 {
		j = i
		goto e
	}
	u = d + -2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	j = u
e:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = S
b:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = g + 16
	if e == v {
		goto k
	}
	base.MemoryCopy(m, w, f, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(U)
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(h+r))) = uint8(N)
	f = h
	d = r
	goto d
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = 0
	m.StepsLeft = b - 1
	q = Fn2939(m, J, p, p, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = q
	d = L
	goto d
}
func Fn6612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, r, D, E, F, e, j, G, H, I, s, J, t, K, u int32
	var v, k, L, N, f, g, o, O, P, Q, w, R, x, S, y, z int32
	var l, T, U, h, V, W, X, Y, Z, aa, n, ab, ac, ad, ae, af int32
	var ag, ah, ai, d, i, p, A, aj, ak, al, am, an, ao, B, ap, aq int32
	var ar, q, as, at int32
	_, _, _, _ = Z, ae, am, aq
	C = m.G0
	c = C - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	E = Fn3462(m, D, 8470412, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G&4 == j {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(H) <= uint32(j) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = I + 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if J != 0 {
		f = s
		goto e
	}
d:
	f = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O&4 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(P) <= uint32(o) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = Q + 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if R != 0 {
		h = w
		goto g
	}
f:
	h = 0
g:
	if f == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 7 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 7 {
		goto k
	}
c:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	Z = Fn3385(m, Y, 8516417, X)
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
a:
	m.StepsLeft = b
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = t + (K|j)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto d
	}
	k = t + v
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if L != j {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if N == 0 {
		f = k
		goto e
	}
m:
	u = k + 12
	goto l
j:
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = x + (S|o)<<2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto f
	}
	l = x + z
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if T != o {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U == 0 {
		h = l
		goto g
	}
o:
	y = l + 12
	goto n
k:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if ab&1 == 0 {
		goto p
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	ae = Fn3385(m, ad, 8414117, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+20))
	d = ah
	i = 0
	p = ai
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto r
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A != 0 {
		goto s
	}
	q = i
h:
	d = d + (ag<<1&8 ^ 24)
	i = q
	p = p + -1
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3471(m, r, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
s:
	if i == 0 {
		q = d
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj == 8 {
		goto t
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	am = Fn3385(m, al, 8392751, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
t:
	if A != 10 {
		B = d
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ao + 8
u:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	aq = Fn6585(m, r+-64, ap, B)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 0
	goto h
}
func Fn6669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, o, p, q, h, i, r, s, t, d, u, v, e int32
	var w, x, y, z, A, B, j, k, C, D, f, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U int32
	_ = T
	l = m.G0
	c = l - 64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
	m.StepsLeft = b - 1
	o = Fn3462(m, n, 8435482, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q == 0 {
		goto b
	}
	h = g + -40
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r < 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6645(m, i, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	u = Fn1527(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	m.StepsLeft = b - 1
	e = Fn1537(m, c+52)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	y = Fn1539(m, e, c+32, d+x, c+52)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 4 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g+-28))) = B
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 58 {
		goto g
	}
	if k != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1528(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1528(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = P - Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	T = Fn3405(m, S, R, 8422118, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j + 1
	m.StepsLeft = b - 1
	f = Fn1537(m, c+52)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	G = Fn1539(m, f, c+32, d+F, c+52)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1536(m, c+52, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn6642(m, J, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, r, s, g, l, t, u, v, n, w, c, x, y, h, z int32
	var A, B, o, i, d, e, C, D, p, E, F, q, f int32
	var G, H, I, J, K, L, N, O, P, Q, R, S int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(j+1) <= uint32(k) {
		n = j
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = s * k
	m.StepsLeft = b - 1
	l = Fn5421(m, r, 2, g, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if g == 0 {
		goto e
	}
	base.MemoryFill(m, l+g, int32(0), g)
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u << 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w | 2
	c = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(uint32(c+-1) >> 1)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x+y*h, l1, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if -1 < A {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = o + i*h
	e = o + i*c
	if i != 32 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = J
	c = h
	goto b
a:
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = D & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = F + q*c
	if q != 32 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	m.StepsLeft = b
	return
f:
	K = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	c = h
	goto b
h:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = S
	m.StepsLeft = b
	return
}
func Fn6807(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, i, u, v, e, j, w, d, k, x int32
	var y, z, A, n, B, C, D, l, E, F, G, H, I, f, J, K int32
	var L, N, O, g, P, Q, R, S, T, U, V, h, W, X, Y, Z int32
	_, _, _, _, _, _ = z, G, L, R, U, Y
	o = m.G0
	c = o - 16
	m.G0 = c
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
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	r = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[163]))
	if i == t {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = v
	j = u * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if w == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	z = Fn3495(m, l1, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	e = e + 24
	j = j + -24
	goto f
a:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if B == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	G = Fn3495(m, c, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if P&64 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
j:
	m.StepsLeft = b - 1
	R = Fn3492(m, c, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	U = Fn5240(m, T, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
k:
	m.StepsLeft = b - 1
	Y = Fn3492(m, l1, h)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
l:
	m.StepsLeft = b - 1
	L = Fn3492(m, c, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7137(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var j, w, x, k, f int32
	var e, l int64
	var n, b, g, d, o, a, h, c, p, q, r, s, t, i, u, v float64
	j = 0
	e = base.I64_reinterpret_f64(l0)
	w = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if w == j {
		x = base.B2i32(-1 < e)
		if -1 < e {
			n = l1
		} else {
			n = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), n))
		g = float64(0)
		k = x
	} else {
		b = l0
		g = l1
		k = j
	}
	d = base.F64_mul(b, b)
	o = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	h = base.F64_add(base.F64_mul(o, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), g)), g))
	c = base.F64_add(b, h)
	if uint64(e&9223372002495037440) < 4604249089280835585 {
		if l2 == 0 {
			v = c
		} else {
			t = base.F64_div(float64(-1), c)
			l = -4294967296
			i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(t) & l)
			u = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & l)
			v = base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(i, base.F64_sub(h, base.F64_sub(u, b))), base.F64_add(base.F64_mul(i, u), float64(1)))), i)
		}
		return v
	}
	f = 1
	p = base.F64_convert_i32_s(f - l2<<(uint(f)%32))
	q = base.F64_add(b, base.F64_sub(h, base.F64_div(base.F64_mul(c, c), base.F64_add(c, p))))
	r = base.F64_sub(p, base.F64_add(q, q))
	if k&f != 0 {
		s = r
	} else {
		s = base.F64_neg(r)
	}
	return s
}
func Fn7151(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, v, w, h, x, y, z, i, j, A, B, k, C, d, D int32
	var E, l, F, G, H, n, o, I, J, K, e, L, N, p, O, P int32
	var Q, q, r, R, S, T, f, U, V, s, W, X, Y, t, u, Z int32
	var aa int32
	var ab, ac, ad, ae int64
	_, _, _, _, _, _, _, _ = y, G, P, X, ab, ac, ad, ae
	g = *(*int32)(unsafe.Add(a, _consts[164]))
	if g == 0 {
		goto e
	}
	c = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == w {
		goto g
	}
	h = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == j {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ab = m.T0[A].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(i-j), 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if k != 0 {
		c = k
		goto f
	}
e:
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[165]))
	if d == C {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == E {
		goto i
	}
	l = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d, l, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n == o {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	ac = m.T0[I].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(n-o), 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[166]))
	if e == K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if L == N {
		goto j
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, p, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == r {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	ad = m.T0[R].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = 0
	f = *(*int32)(unsafe.Add(a, _consts[167]))
	if f == T {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if U == V {
		goto k
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, f, s, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t == u {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	ae = m.T0[Z].(func(*base.Module, int32, int64, int32) int64)(m, f, base.I64_extend_i32_s(t-u), 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn7244(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aP, N, ag, v, b6, H, O, r, am, aQ, aR, aS, aT, aU, u, I int32
	var an, b7, b8, P, aV, aW, b9, ca, g, cb, aX, ah, p, e, cc, w int32
	var ao, cd, ce, Q, aY, aZ, a0, a1, a2, x, R, ap, S, a3, a4, a5 int32
	var a6, k, a7, a8, cf, cg, ch, ci, aq, ar, b, i, T, cj, ck, cl int32
	var a9, cm, ba, bb, cn, co, ai, U, y, as, cp, cq, V, bc, bd, be int32
	var bf, bg, z, W, at, X, bh, bi, l, bj, bk, cr, cs, ct, cu, au int32
	var av, s, aw, bl, bm, bn, cv, ax, bo, bp, J, ay, bq, br, bs, cw int32
	var az, A, cx, bt, bu, bv, B, aA, aB, aC, K, aj, bw, cy, h, bx int32
	var ak, q, f, cz, C, aD, cA, cB, Y, by, bz, bA, bB, bC, D, Z int32
	var aE, aa, bD, bE, bF, bG, n, bH, bI, cC, cD, cE, cF, aF, aG, c int32
	var j, ab, cG, cH, cI, bJ, cJ, bK, bL, cK, cL, al, ac, E, aH, cM int32
	var cN, ad, bM, bN, bO, bP, bQ, F, ae, aI, af, bR, bS, o, bT, bU int32
	var cO, cP, cQ, cR, aJ, aK, t, aL, bV, bW, bX, cS, aM, bY, bZ, L int32
	var aN, b0, b1, b2, cT, aO, G, cU, b3, b4, b5 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cd, cg, ck, cn, cp, cs, cA, cD, cH, cK, cM, cP
	aP = 16
	if uint32(aP) < uint32(l0) {
		goto x
	}
	N = aP
y:
	if N&(N+-1) != 0 {
		goto z
	}
	v = N
A:
	if uint32(l1) < uint32(-64-v) {
		goto B
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = 48
	m.StepsLeft = d
	return b6
z:
	ag = 32
C:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(ag) < uint32(N) {
		ag = ag << 1
		goto C
	}
	v = ag
	goto A
x:
	N = l0
	goto y
B:
	if uint32(l1) < 11 {
		goto D
	}
	H = (l1 + 19) & -16
E:
	m.StepsLeft = d - 1
	O = Fn7236(m, v+H+12)
	a = m.M
	d = m.StepsLeft
	if O == 0 {
		m.StepsLeft = d
		return 0
	}
	r = O + -8
	if (v+-1)&O != 0 {
		goto F
	}
	B = r
m:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aA&3 == 0 {
		goto a
	}
	aB = aA & -8
	if uint32(aB) <= uint32(H+16) {
		goto a
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = H | aA&aC | 2
	K = B + H
	aj = aB - H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj | 3
	bw = B + aB
	cy = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cy | aC
	h = K + aj
	bx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bx&aC != 0 {
		c = K
		j = aj
		goto b
	}
	if bx&2 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	q = ak + aj
	f = K - ak
	cz = *(*int32)(unsafe.Add(a, _consts[168]))
	if f == cz {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 255 < uint32(ak) {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != aD {
		goto I
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = cB & base.I32_rotl(int32(-2), int32(uint32(ak)>>3))
	c = f
	j = q
b:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab&2 != 0 {
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, _consts[170]))
	if h != cG {
		goto K
	}
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	cI = *(*int32)(unsafe.Add(a, _consts[171]))
	bJ = cI + j
	*(*int32)(unsafe.Add(a, _consts[171])) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ | 1
	cJ = *(*int32)(unsafe.Add(a, _consts[168]))
	if c != cJ {
		goto g
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = bK
	*(*int32)(unsafe.Add(a, _consts[168])) = bK
a:
	m.StepsLeft = d
	return B + 8
D:
	H = 16
	goto E
F:
	am = O + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = -8
	aS = 0
	aT = (O+v+-1)&(aS-v) + aR
	if 15 < uint32(aT-r) {
		goto L
	}
	aU = v
M:
	u = aT + aU
	I = u - r
	an = aQ&aR - I
	if aQ&3 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b7 + I
	B = u
	goto m
L:
	aU = aS
	goto M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = 1
	aV = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an | b8&P | aV
	aW = u + an
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b9 | P
	ca = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = I | ca&P | aV
	g = r + I
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cb | P
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aX&P != 0 {
		b = r
		i = I
		goto c
	}
	if aX&2 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	p = ah + I
	e = r - ah
	cc = *(*int32)(unsafe.Add(a, _consts[168]))
	if e == cc {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 255 < uint32(ah) {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != ao {
		goto Q
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = ce & base.I32_rotl(int32(-2), int32(uint32(ah)>>3))
	b = e
	i = p
c:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&2 != 0 {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, _consts[170]))
	if g != cj {
		goto S
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	cl = *(*int32)(unsafe.Add(a, _consts[171]))
	a9 = cl + i
	*(*int32)(unsafe.Add(a, _consts[171])) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9 | 1
	cm = *(*int32)(unsafe.Add(a, _consts[168]))
	if b != cm {
		goto h
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = ba
	*(*int32)(unsafe.Add(a, _consts[168])) = ba
d:
	B = u
	goto m
h:
	goto d
i:
	if Q == 0 {
		b = e
		i = p
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = a7 << 2
	cf = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[173])))
	if e != cf {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[173]))) = k
	if k != 0 {
		goto n
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[174])) = ch & base.I32_rotl(int32(-2), a7)
	b = e
	i = p
	goto c
U:
	k = 0
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = w
	b = e
	i = p
	goto c
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = 3
	if a5&a6 != a6 {
		b = e
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a5 & -2
	*(*int32)(unsafe.Add(a, _consts[172])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
	goto d
P:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if w != e {
		aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(aY)+12)) = w
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = aY
		k = w
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aZ == 0 {
		goto V
	}
	a1 = aZ
	a2 = e + 20
W:
	R = a1
	S = a2
	x = R
	ap = S
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if a3 != 0 {
		R = a3
		S = x + 20
		x = R
		ap = S
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a4 != 0 {
		R = a4
		S = x + 16
		x = R
		ap = S
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	k = x
	goto i
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a0 == 0 {
		goto U
	}
	a1 = a0
	a2 = e + 16
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = k
X:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ar == 0 {
		b = e
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = k
	b = e
	i = p
	goto c
T:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ci != e {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
Z:
	if k == 0 {
		b = e
		i = p
		goto c
	}
	goto n
Y:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = k
	goto Z
p:
	if 255 < uint32(s) {
		goto aa
	}
	aw = s & 248
	bl = aw + 28037188
	bm = *(*int32)(unsafe.Add(a, _consts[169]))
	bn = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bm&bn != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = int32(int64(bm) | int64(bn))
	ax = bl
ac:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+U))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U | 1
	if b != bb {
		s = U
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = U
	goto d
j:
	if V == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bk = bj << 2
	cr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[173])))
	if g != cr {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[173]))) = l
	if l != 0 {
		goto q
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[174])) = ct & base.I32_rotl(int32(-2), bj)
	goto e
ae:
	l = 0
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T & -2
	*(*int32)(unsafe.Add(a, uint32(b+i))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i | 1
	s = i
	goto p
S:
	bb = *(*int32)(unsafe.Add(a, _consts[168]))
	if g == bb {
		cn = 0
		*(*int32)(unsafe.Add(a, _consts[168])) = b
		co = *(*int32)(unsafe.Add(a, _consts[172]))
		ai = co + i
		*(*int32)(unsafe.Add(a, _consts[172])) = ai
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai | 1
		*(*int32)(unsafe.Add(a, uint32(b+ai))) = ai
		goto d
	}
	U = T&-8 + i
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 255 < uint32(T) {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y != as {
		goto ag
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = cq & base.I32_rotl(int32(-2), int32(uint32(T)>>3))
	goto e
af:
	V = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if y == g {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bc
	l = y
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = y
	goto e
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bd == 0 {
		goto ai
	}
	bf = bd
	bg = g + 20
aj:
	W = bf
	X = bg
	z = W
	at = X
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bh != 0 {
		W = bh
		X = z + 20
		z = W
		at = X
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bi != 0 {
		W = bi
		X = z + 16
		z = W
		at = X
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	l = z
	goto j
ai:
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if be == 0 {
		goto ae
	}
	bf = be
	bg = g + 16
	goto aj
q:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = V
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = l
ak:
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if av == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = l
	goto e
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if cu != g {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = l
am:
	if l == 0 {
		goto e
	}
	goto q
al:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = l
	goto am
aa:
	if 16777215 < uint32(s) {
		J = 31
		goto an
	}
	bo = base.I32_clz(int32(uint32(s) >> 8))
	bp = 1
	J = int32(uint32(s)>>(uint(38-bo)%32))&bp | bo<<(uint(bp)%32) ^ 62
an:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ay = J << 2
	bq = *(*int32)(unsafe.Add(a, _consts[174]))
	br = int32(1) << (uint(J) % 32)
	if bq&br != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[173]))) = b
	*(*int32)(unsafe.Add(a, _consts[174])) = int32(int64(bq) | int64(br))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay + 28037452
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175])))
	ax = cv
	goto ac
ao:
	if J == 31 {
		goto ap
	}
	bs = 25 - int32(uint32(J)>>1)
aq:
	cw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[173])))
	az = s << (uint(bs) % 32)
	A = cw
ar:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cx&-8 == s {
		goto as
	}
	bt = A + int32(uint32(az)>>29)&4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if bu != 0 {
		az = az << 1
		A = bu
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bt+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
ap:
	bs = 0
	goto aq
as:
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	goto h
g:
	goto a
k:
	if Y == 0 {
		c = f
		j = q
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = bH << 2
	cC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173])))
	if f != cC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173]))) = n
	if n != 0 {
		goto s
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[174])) = cE & base.I32_rotl(int32(-2), bH)
	c = f
	j = q
	goto b
au:
	n = 0
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = C
	c = f
	j = q
	goto b
G:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = 3
	if bF&bG != bG {
		c = f
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bF & -2
	*(*int32)(unsafe.Add(a, _consts[172])) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q | 1
	goto a
H:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if C != f {
		by = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(by)+12)) = C
		*(*int32)(unsafe.Add(a, uint32(C)+8)) = by
		n = C
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bz == 0 {
		goto av
	}
	bB = bz
	bC = f + 20
aw:
	Z = bB
	aa = bC
	D = Z
	aE = aa
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bD != 0 {
		Z = bD
		aa = D + 20
		D = Z
		aE = aa
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bE != 0 {
		Z = bE
		aa = D + 16
		D = Z
		aE = aa
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	n = D
	goto k
av:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bA == 0 {
		goto au
	}
	bB = bA
	bC = f + 16
	goto aw
s:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aF == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = n
ax:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aG == 0 {
		c = f
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = n
	c = f
	j = q
	goto b
at:
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if cF != f {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = n
az:
	if n == 0 {
		c = f
		j = q
		goto b
	}
	goto s
ay:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = n
	goto az
u:
	if 255 < uint32(t) {
		goto aA
	}
	aL = t & 248
	bV = aL + 28037188
	bW = *(*int32)(unsafe.Add(a, _consts[169]))
	bX = int32(1) << (uint(int32(uint32(t)>>3)) % 32)
	if bW&bX != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = int32(int64(bW) | int64(bX))
	aM = bV
aC:
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac | 1
	if c != bL {
		t = ac
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = ac
	goto a
l:
	if ad == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bU = bT << 2
	cO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[173])))
	if h != cO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[173]))) = o
	if o != 0 {
		goto v
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[174])) = cQ & base.I32_rotl(int32(-2), bT)
	goto f
aE:
	o = 0
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab & -2
	*(*int32)(unsafe.Add(a, uint32(c+j))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j | 1
	t = j
	goto u
K:
	bL = *(*int32)(unsafe.Add(a, _consts[168]))
	if h == bL {
		cK = 0
		*(*int32)(unsafe.Add(a, _consts[168])) = c
		cL = *(*int32)(unsafe.Add(a, _consts[172]))
		al = cL + j
		*(*int32)(unsafe.Add(a, _consts[172])) = al
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = al | 1
		*(*int32)(unsafe.Add(a, uint32(c+al))) = al
		goto a
	}
	ac = ab&-8 + j
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 255 < uint32(ab) {
		goto aF
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != aH {
		goto aG
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = cN & base.I32_rotl(int32(-2), int32(uint32(ab)>>3))
	goto f
aF:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if E == h {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bM
	o = E
	goto l
aG:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = E
	goto f
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bN == 0 {
		goto aI
	}
	bP = bN
	bQ = h + 20
aJ:
	ae = bP
	af = bQ
	F = ae
	aI = af
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bR != 0 {
		ae = bR
		af = F + 20
		F = ae
		aI = af
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bS != 0 {
		ae = bS
		af = F + 16
		F = ae
		aI = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	o = F
	goto l
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bO == 0 {
		goto aE
	}
	bP = bO
	bQ = h + 16
	goto aJ
v:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aJ == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = o
aK:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aK == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = o
	goto f
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if cR != h {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = o
aM:
	if o == 0 {
		goto f
	}
	goto v
aL:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = o
	goto aM
aA:
	if 16777215 < uint32(t) {
		L = 31
		goto aN
	}
	bY = base.I32_clz(int32(uint32(t) >> 8))
	bZ = 1
	L = int32(uint32(t)>>(uint(38-bY)%32))&bZ | bY<<(uint(bZ)%32) ^ 62
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aN = L << 2
	b0 = *(*int32)(unsafe.Add(a, _consts[174]))
	b1 = int32(1) << (uint(L) % 32)
	if b0&b1 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[173]))) = c
	*(*int32)(unsafe.Add(a, _consts[174])) = int32(int64(b0) | int64(b1))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN + 28037452
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto a
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175])))
	aM = cS
	goto aC
aO:
	if L == 31 {
		goto aP
	}
	b2 = 25 - int32(uint32(L)>>1)
aQ:
	cT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[173])))
	aO = t << (uint(b2) % 32)
	G = cT
aR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cU&-8 == t {
		goto aS
	}
	b3 = G + int32(uint32(aO)>>29)&4
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if b4 != 0 {
		aO = aO << 1
		G = b4
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b3+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto a
aP:
	b2 = 0
	goto aQ
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	goto g
}
