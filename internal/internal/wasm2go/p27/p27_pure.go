package p27

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p21"
	"unsafe"
)

func Fn149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, c, e, B, f, j, k, C, D, E, l, g, n, o, F int32
	var G, p, q, H, r, h, I, s, t, J, K, L, N, O, P, i int32
	var Q, u, v, R, S, T, U, V, w, x, y, z, W int32
	d = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(e) {
		goto e
	}
	if e == 0 {
		goto b
	}
	f = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j != 6 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	l = E
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
h:
	if e != 2 {
		goto b
	}
	g = l0 - -64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n == 6 {
		goto i
	}
	if n == 1 {
		r = 0
		goto c
	}
	o = 2
	m.StepsLeft = b - 1
	F = Fn2829(m, g, c+24, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	p = g
	q = o
j:
	w = 9
	x = p
	y = 5
	z = q
k:
	m.StepsLeft = b - 1
	Fn2807(m, w, z, 0, y, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		w = 1
		x = d
		y = 0
		z = d
		goto k
	}
a:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto l
	}
	t = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+108))
	m.StepsLeft = b - 1
	Fn2907(m, J, K, N, c+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if P != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto n
	}
	v = 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+316))
	m.StepsLeft = b - 1
	Fn2907(m, R, S, U, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	r = H
	goto c
f:
	k = 1
	if j == k {
		l = 0
		goto g
	}
	m.StepsLeft = b - 1
	C = Fn2829(m, f, c+28, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	p = f
	q = k
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto p
	}
	s = 262
q:
	t = s
	goto m
p:
	s = 6
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Q&64 != 0 {
		goto r
	}
	u = 262
s:
	v = u
	goto o
r:
	u = 6
	goto s
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, e, v, w, x, y, z, i, l, A, n, B, C, D, E int32
	var c, o, p, F, g, q, G, H, I, J, r, d, s, K, j, L int32
	var N, h, k, t, O, P, Q int32
	_ = P
	u = m.G0
	f = u - 16
	m.G0 = f
	e = l3 & 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto c
	}
d:
	n = l2*24 + 32
	if e != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4609(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o & 64
	if int32(uint32(o)>>7)&1 == e {
		goto g
	}
	if p == 0 {
		goto h
	}
b:
	j = l1
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	L = Fn4417(m, j, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	h = c + 48
	k = l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	P = Fn4465(m, O, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return c
c:
	if e != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	y = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	l = 8
	m.StepsLeft = b - 1
	Fn4429(m, i, l, l, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
l:
	m.StepsLeft = b - 1
	w = Fn4614(m, 44)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = w
		goto m
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	B = Fn4614(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto f
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = g&-8 + 24
	if e != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	I = Fn4609(m, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 22
	d = I
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	s = d + 16
	if g != 0 {
		goto p
	}
q:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(K)
	j = d
	goto i
g:
	if p != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
	goto b
n:
	m.StepsLeft = b - 1
	G = Fn4614(m, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 150
	d = G
	goto o
p:
	base.MemoryCopy(m, s, l1+16, g)
	goto q
k:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h-16))) = t
	h = h + 24
	k = k - 1
	goto j
}
func Fn166(m *base.Module, l0 int32) {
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
	if s&1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4339(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if N&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6156(m, i)
	a = m.M
	b = m.StepsLeft
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4476(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if x&64 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if A&64 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4476(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4610(m, c)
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
k:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, j, f, c, l, e, q, k, n, r, s, t, u, g, v int32
	var w, h, x, y, i, z, o, A, B int32
	m.StepsLeft = b - 1
	d = Fn4613(m, 3, l1, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	f = l0
	c = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l0+l1) {
		goto e
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	g = c - j
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
		y = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = y & -513
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
d:
	f = l
	c = c + 1
	goto b
e:
	l = f + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e == 32 {
		goto f
	}
	k = 255
	n = 0
	if base.B2i32(base.B2i32(uint32(e) < 48)&base.B2i32(uint32((e-47)&k) < 254)|base.B2i32(uint32((e-58)&k) < 7)|base.B2i32(122 < uint32(e)) == n)&(base.B2i32(e == 95)|base.B2i32(uint32((e-97)&k) < 250)) == n {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	goto d
f:
	q = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	goto d
g:
	r = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
	f = l
	c = c + 3
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	o = g + 1
	if o != 0 {
		goto h
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return i
h:
	base.MemoryCopy(m, i+16, j, o)
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	goto k
}
func Fn199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, j, f, d, e, l, k, n, q, r, s, t, g, u, v int32
	var h, w, x, i, y, o, z, A int32
	m.StepsLeft = b - 1
	c = Fn4613(m, 3, l1, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	f = l0
	d = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l0+l1) {
		goto d
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(t)
	g = d - j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, c, g&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
		x = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = x & -513
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = f + 1
	k = 255
	n = 0
	if base.B2i32(base.B2i32(e != 95)&base.B2i32(uint32((e-91)&k) < 6)|(base.B2i32(uint32(e) < 48)&base.B2i32(uint32((e-47)&k) < 254)|base.B2i32(uint32((e-58)&k) < 7)) == n)&(base.B2i32(e == 126)|base.B2i32(uint32(e) < 123)) != n {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
		f = l
		d = d + 1
		goto b
	}
	q = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	f = l
	d = d + 3
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	o = g + 1
	if o != 0 {
		goto e
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return i
e:
	base.MemoryCopy(m, i+16, j, o)
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A - 1
	goto h
}
func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, h, g, i, x, j, o, y, p, z, k, q, r, s int32
	var t, f, d, u, c, A, l, v, B, C, D, E, F int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == n {
		goto e
	}
	if 1431655766 <= uint32(l2) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = g + l2*3
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(x) {
		k = h
		q = i
		r = g
		s = g
		goto f
	}
	j = i
	o = g
g:
	m.StepsLeft = b - 1
	Fn4634(m, l0, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = p
	q = j
	r = z
	s = o
f:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	t = k + r + 16
	f = l1
	d = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l1+l2) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = s - t + d
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558745, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 1431655765 < uint32(l2) {
		goto a
	}
	j = l2 * 3
	o = n
	goto g
b:
	m.StepsLeft = b
	return
d:
	f = u
	d = d + 1
	goto c
h:
	u = f + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l3|base.B2i32(c != 32) == 0 {
		goto i
	}
	l = 255
	v = 0
	if base.B2i32(base.B2i32(c != 95)&base.B2i32(uint32((c-91)&l) < 6)|(base.B2i32(uint32(c) < 48)&base.B2i32(uint32((c-47)&l) < 254)|base.B2i32(uint32((c-58)&l) < 7)) == v)&(l3&base.B2i32(c == 126)|base.B2i32(uint32(c) < 123)) == v {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	goto d
i:
	A = 43
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	goto d
j:
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(D)
	f = u
	d = d + 3
	goto c
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, f, g, w, x, y, z, A, c, s, t, u, h, B, i, C int32
	var D, E, F, j, G, k, H, d, I, J, e, l, K, L, n, N int32
	var o, O, p, P, Q, q, v, R, S int32
	if l1 == 0 {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(r != 142)&base.B2i32(r != 132) == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn334(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn329(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	s = c - 533
	if int32(1)<<(uint(s)%32)&617 != 0 {
		goto h
	}
	t = 0
i:
	if t != 0 {
		goto a
	}
	u = c - 68
	if base.B2i32(uint32(u) <= 3)&base.B2i32(u != 1) != 0 {
		goto a
	}
	switch c - 772 {
	case 0:
		goto a
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if base.B2i32(c == 133)|base.B2i32(uint32(c-1024) < 2)|base.B2i32(c == 279) != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) <= uint32(i) {
		d = i
		goto c
	}
	e = i
	l = h
f:
	K = 59
	*(*uint8)(unsafe.Add(a, uint32(e+l+15))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(O) {
		q = o
		v = n
		goto m
	}
	p = o
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, p)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p
	v = Q
m:
	R = 10
	*(*uint8)(unsafe.Add(a, uint32(q+v+15))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
d:
	m.StepsLeft = b
	return
g:
	f = 0
	g = l1 + 12
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(w) <= uint32(f) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn333(m, l0, x, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		f = f + 1
		g = g + 4
		goto o
	}
b:
	m.StepsLeft = b
	return
h:
	t = base.B2i32(uint32(s) <= 9)
	goto i
c:
	m.StepsLeft = b - 1
	Fn4634(m, l0, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	l = J
	goto f
p:
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(H) {
		e = k
		l = j
		goto f
	}
	d = k
	goto c
e:
	d = 1
	goto c
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if F != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto p
	}
	goto e
l:
	p = 1
	goto n
}
func Fn357(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, b, K int64
	_, _, _, _, _, _ = i, j, k, n, o, s
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	i = 11164580
	E = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int64)(unsafe.Add(a, _consts[13])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = 4
	G = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = G
	j = 11164616
	H = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = H
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = 8
	k = 11164612
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	n = 11164604
	I = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = I
	o = 11164596
	J = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = J
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(p)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[19])) = b
	*(*int64)(unsafe.Add(a, _consts[20])) = b
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = r
	s = 11252080
	K = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_rotl(K, int64(32))
	t = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	u = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = u
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = v
	w = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = x
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = y
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = z
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = A
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = B
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = C
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = D
	return
}
func Fn426(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, w, e, f, h, b, l, i, x, j, n, y, o, z, A int32
	var p, q, r, s, B, t, u, C, D, E, F, v, g, G int32
	k = base.I32_div_u_s(l1+2, int32(3))
	m.StepsLeft = c - 1
	d = Fn4613(m, k, 4, 24)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k << 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = l0
	f = l1
	h = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		b = h + d
		if 3 <= uint32(f) {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			i = 2
			x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(i)%32)))+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(x)
			j = 4
			n = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l<<(uint(j)%32)&48|int32(uint32(n)>>(uint(j)%32)))+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(y)
			o = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(o&63)+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(n<<(uint(i)%32)&60|int32(uint32(o)>>6))+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(A)
			p = 3
			e = e + p
			f = f - p
			h = h + j
			continue
		}
		break
		break
	}
	q = b + 16
	if f == 0 {
		g = q
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		s = 2
		B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32)))+uint32(_consts[35]))))
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(B)
		t = r << 4 & 48
		if f == s {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
			C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4)|t)+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(C)
			D = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2&60)+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(D)
			E = 61
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(E)
			g = b + 20
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[35]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(F)
			v = 61
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(v)
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(v)
			g = b + 20
		}
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g - (d + 16)
	m.StepsLeft = c
	return d
}
func Fn482(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var P, h, u, aD, Q, R, aE, S, v, aF, aG, aH, aI, T, i, w int64
	var aJ, U, V, aK, W, x, aL, aM, aN, aO, X, j, y, aP, Y, Z int64
	var aQ, aa, z, aR, aS, aT, aU, ab, k, A, aV, ac, ad, aW, ae, B int64
	var aX, aY, aZ, a0, af, l, C, a1, ag, ah, a2, ai, D, a3, a4, a5 int64
	var a6, aj, r, E, a7, ak, al, a8, am, F, a9, ba, bb, bc, an, ao int64
	var ap, s, n, G, bd, be, aq, bf, bg, ar, H, as, I, at, J, bh int64
	var au, K, L, t, bi, av, bj, bk, aw, ax, o, N, bl, ay, az, bm int64
	var aA, O, bn, bo, bp, bq int64
	var p, c, d, e, g, b, br, q, aB, bs, bt, aC int32
	P = 0
	h = 1000000
	p = l1 + 48
	c = l1 + 40
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	if u < P {
		goto b
	}
	v = u
c:
	if h <= v {
		goto d
	}
e:
	T = 0
	i = 60
	d = l1 + 32
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	if w < T {
		goto f
	}
	x = w
g:
	if i <= x {
		goto h
	}
i:
	X = 0
	j = 60
	e = l1 + 24
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	if y < X {
		goto j
	}
	z = y
k:
	if j <= z {
		goto l
	}
m:
	ab = 0
	k = 24
	g = l1 + 16
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if A < ab {
		goto n
	}
	B = A
o:
	if k <= B {
		goto p
	}
q:
	af = 0
	l = 12
	b = l1 + 8
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	if C < af {
		goto r
	}
	D = C
s:
	if l <= D {
		goto t
	}
u:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aj = 1
	r = 12
	q = l0 + 8
	E = *(*int64)(unsafe.Add(a, uint32(q)))
	if E < aj {
		goto v
	}
	F = E
w:
	if 13 <= F {
		goto x
	}
y:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	if br != 0 {
		goto z
	}
	I = ao
	at = ap
	J = an
A:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 0 <= J {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = bh - au
	K = I - au
	bt = base.B2i32(K <= 0)
	if K <= 0 {
		goto B
	}
	L = K
C:
	t = at - base.I64_extend_i32_u(bt)
	if t&3 == 0 {
		goto D
	}
E:
	aC = 9004384
F:
	bk = int64(*(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)<<2+aC))))
	aw = J + bk
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	I = L
	at = t
	J = aw
	goto A
b:
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = -1
	R = base.I64_div_s(P+(u^Q), h)
	*(*int64)(unsafe.Add(a, uint32(c))) = aD + (R ^ Q)
	aE = *(*int64)(unsafe.Add(a, uint32(p)))
	S = aE + (R+1)*h
	*(*int64)(unsafe.Add(a, uint32(p))) = S
	v = S
	goto c
d:
	aF = *(*int64)(unsafe.Add(a, uint32(c)))
	aG = base.I64_div_u_s(v, h)
	*(*int64)(unsafe.Add(a, uint32(c))) = aF + aG
	aH = *(*int64)(unsafe.Add(a, uint32(p)))
	aI = base.I64_rem_s(aH, h)
	*(*int64)(unsafe.Add(a, uint32(p))) = aI
	goto e
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	U = -1
	V = base.I64_div_s(T+(w^U), i)
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ + (V ^ U)
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	W = aK + (V+1)*i
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	x = W
	goto g
h:
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	aM = base.I64_div_u_s(x, i)
	*(*int64)(unsafe.Add(a, uint32(d))) = aL + aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	aO = base.I64_rem_s(aN, i)
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	goto i
j:
	aP = *(*int64)(unsafe.Add(a, uint32(e)))
	Y = -1
	Z = base.I64_div_s(X+(y^Y), j)
	*(*int64)(unsafe.Add(a, uint32(e))) = aP + (Z ^ Y)
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	aa = aQ + (Z+1)*j
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	z = aa
	goto k
l:
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	aS = base.I64_div_u_s(z, j)
	*(*int64)(unsafe.Add(a, uint32(e))) = aR + aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	aU = base.I64_rem_s(aT, j)
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	goto m
n:
	aV = *(*int64)(unsafe.Add(a, uint32(g)))
	ac = -1
	ad = base.I64_div_s(ab+(A^ac), k)
	*(*int64)(unsafe.Add(a, uint32(g))) = aV + (ad ^ ac)
	aW = *(*int64)(unsafe.Add(a, uint32(e)))
	ae = aW + (ad+1)*k
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	B = ae
	goto o
p:
	aX = *(*int64)(unsafe.Add(a, uint32(g)))
	aY = base.I64_div_u_s(B, k)
	*(*int64)(unsafe.Add(a, uint32(g))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(e)))
	a0 = base.I64_rem_s(aZ, k)
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	goto q
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ag = -1
	ah = base.I64_div_s(af+(C^ag), l)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a1 + (ah ^ ag)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = a2 + (ah+1)*l
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	D = ai
	goto s
t:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = base.I64_div_u_s(D, l)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a3 + a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = base.I64_rem_s(a5, l)
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	goto u
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	ak = -1
	al = base.I64_div_s(aj+(E^ak), r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7 + (al ^ ak)
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	am = a8 + (al+1)*r
	*(*int64)(unsafe.Add(a, uint32(q))) = am
	F = am
	goto w
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	ba = base.I64_div_u_s(F, r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9 + ba
	bb = *(*int64)(unsafe.Add(a, uint32(q)))
	bc = base.I64_rem_s(bb, r)
	*(*int64)(unsafe.Add(a, uint32(q))) = bc
	goto y
a:
	ax = 0
	o = 12
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	if N < ax {
		goto G
	}
	O = N
H:
	if o <= O {
		goto I
	}
J:
	m.StepsLeft = f
	return
z:
	s = ao
	n = ap
	G = an
K:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 0 <= G {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd - 1
	if n&3 == 0 {
		goto L
	}
M:
	aB = 9004384
N:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aB+base.I32_wrap_i64(s)<<2))))
	ar = G + bg
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	H = s + 1
	bs = base.B2i32(12 < H)
	if 12 < H {
		goto O
	}
	as = H
P:
	s = as
	n = n + base.I64_extend_i32_u(bs)
	G = ar
	goto K
L:
	be = base.I64_rem_s(n, int64(400))
	aq = 0
	bf = base.I64_rem_s(n, int64(100))
	if base.B2i32(be == aq)|base.B2i32(bf != aq) != 0 {
		aB = 9004320
		goto N
	}
	goto M
O:
	as = s - 11
	goto P
B:
	L = I + 11
	goto C
D:
	bi = base.I64_rem_s(t, int64(400))
	av = 0
	bj = base.I64_rem_s(t, int64(100))
	if base.B2i32(bi == av)|base.B2i32(bj != av) != 0 {
		aC = 9004320
		goto F
	}
	goto E
G:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = -1
	az = base.I64_div_s(ax+(N^ay), o)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bl + (az ^ ay)
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = bm + (az+1)*o
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	O = aA
	goto H
I:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = base.I64_div_u_s(O, o)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bn + bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = base.I64_rem_s(bp, o)
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	goto J
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, v, R, d, B, S, i, T, U, C, D, V, W, X, w, x int32
	var Y, Z, aa, ab, E, l, ac, o, ad, F, ae, af, p, G, q, H int32
	var ag, ah, I, j, ai, n, y, b, r, k, J, K, s, t, L, g int32
	var h, aj, e, ak, al, N, O, am, an, ao, z, A, ap, aq, ar, as int32
	var P, u, at, Q, au, av int32
	f = l1
	v = 0
	R = m.G0
	d = R - 80
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	B = d + 16
	base.MemoryFill(m, B, v, int32(33))
	S = 38
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(S)
	i = d - -64
	switch l2 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	default:
		E = v
	}
k:
	l = E
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != 0 {
		goto m
	}
n:
	I = 1
	j = d - -64 | l
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = p + 20
	y = I
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ai) < uint32(y) {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(n-4)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(l2) < 2 {
		goto p
	}
	k = -1
	switch l2 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		s = 127
		t = 9097088
		goto c
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 10:
		goto x
	case 11, 12:
		goto y
	default:
		h = k
	}
b:
	if h == -1 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aj
A:
	switch l2 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto i
	default:
		P = 0
	}
C:
	u = P
e:
	if r != 0 {
		goto D
	}
E:
	Q = d + 16
	au = 59
	*(*uint8)(unsafe.Add(a, uint32(Q+r)+1)) = uint8(au)
	m.StepsLeft = c - 1
	Fn2855(m, l3, d - -64, l+u, Q, r+2)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
z:
	n = n + 12
	y = y + 1
	goto o
g:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	E = 1
	goto k
j:
	if uint32(f) <= 127 {
		goto g
	}
	if uint32(f) <= 2047 {
		goto F
	}
	if uint32(f) <= 65535 {
		goto G
	}
	w = 63
	x = 128
	Y = f&w | x
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(Y)
	Z = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Z)
	aa = int32(uint32(f)>>6)&w | x
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aa)
	ab = int32(uint32(f)>>12)&w | x
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ab)
	l = 4
	goto d
F:
	T = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(T)
	U = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	l = 2
	goto d
G:
	C = 63
	D = 128
	V = f&C | D
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(V)
	W = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(W)
	X = int32(uint32(f)>>6)&C | D
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(X)
	l = 3
	goto d
h:
	m.G0 = d + 80
	m.StepsLeft = c
	return
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o != 0 {
		goto H
	}
I:
	F = d + 16
	ae = 59
	*(*uint8)(unsafe.Add(a, uint32(F+o)+1)) = uint8(ae)
	m.StepsLeft = c - 1
	Fn2855(m, l3, d - -64, l, F, o+2)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	goto h
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, B|1, ad, o)
	goto I
f:
	m.StepsLeft = c
	return
m:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if q != 0 {
		goto J
	}
K:
	H = d + 16
	ag = 59
	*(*uint8)(unsafe.Add(a, uint32(H+q)+1)) = uint8(ag)
	m.StepsLeft = c - 1
	Fn2855(m, l3, d - -64, l, H, q+2)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	goto n
J:
	base.MemoryCopy(m, d+16|1, G, q)
	goto K
p:
	e = b
	goto A
a:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	h = 0
	goto b
x:
	if 93 < uint32(b-32) {
		h = k
		goto b
	}
	g = b
	goto a
y:
	if b == 92 {
		h = k
		goto b
	}
	if 4294967202 <= uint32(b-126) {
		g = b
		goto a
	}
	h = k
	goto b
c:
	if uint32(b) < 128 {
		g = b
		goto a
	}
	m.StepsLeft = c - 1
	L = Fn563(m, t, b, s)
	a = m.M
	c = m.StepsLeft
	if L != 0 {
		g = L
		goto a
	}
	h = k
	goto b
u:
	s = 128
	t = 9098112
	goto c
w:
	s = 128
	t = 9097600
	goto c
v:
	if b == 127 {
		h = k
		goto b
	}
	s = 128
	t = 9096576
	goto c
r:
	if base.B2i32(uint32(b) < 128)|base.B2i32(uint32(b-160) < 96) != 0 {
		g = b
		goto a
	}
	m.StepsLeft = c - 1
	K = Fn563(m, 9096464, b, 27)
	a = m.M
	c = m.StepsLeft
	if K != 0 {
		g = K
		goto a
	}
	h = k
	goto b
s:
	if base.B2i32(uint32(b) < 164)|base.B2i32(uint32(b-191) < 65) != 0 {
		g = b
		goto a
	}
	m.StepsLeft = c - 1
	J = Fn563(m, 9096352, b, 27)
	a = m.M
	c = m.StepsLeft
	if J != 0 {
		g = J
		goto a
	}
	h = k
	goto b
t:
	if base.B2i32(b == 173)|base.B2i32(uint32(b) < 161) != 0 {
		g = b
		goto a
	}
	if b == 8470 {
		goto L
	}
	if b == 167 {
		goto M
	}
	if base.B2i32(b == 1037)|base.B2i32(94 < uint32(b-1025))|(base.B2i32(b == 1104)|base.B2i32(b == 1117)) != 0 {
		h = k
		goto b
	}
	g = b - 864
	goto a
q:
	if uint32(b) <= 255 {
		g = b
		goto a
	}
	h = k
	goto b
L:
	g = 240
	goto a
M:
	g = 253
	goto a
i:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(e)
	P = 1
	goto C
B:
	if uint32(e) <= 127 {
		goto i
	}
	if uint32(e) <= 2047 {
		goto N
	}
	if uint32(e) <= 65535 {
		goto O
	}
	z = 63
	A = 128
	ap = e&z | A
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(ap)
	aq = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aq)
	ar = int32(uint32(e)>>6)&z | A
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ar)
	as = int32(uint32(e)>>12)&z | A
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(as)
	u = 4
	goto e
N:
	ak = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ak)
	al = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(al)
	u = 2
	goto e
O:
	N = 63
	O = 128
	am = e&N | O
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(am)
	an = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(an)
	ao = int32(uint32(e)>>6)&N | O
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ao)
	u = 3
	goto e
D:
	at = *(*int32)(unsafe.Add(a, uint32(n-8)))
	base.MemoryCopy(m, d+16|I, at, r)
	goto E
}
func Fn588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, C, W, X, Y, Z, o, aa, ab, ac, ad, ae, p, c, d int32
	var r, s, D, t, af, E, F, ag, f, ah, G, H, ai, g, aj, ak int32
	var I, J, al, K, am, L, an, N, h, O, ao, ap, aq, u, i, P int32
	var ar, as, at, v, j, Q, au, av, aw, w, k, R, ax, ay, az, x int32
	var l, S, aA, aB, aC, y, n, T, aD, aE, aF, z, q, U, V, aG int32
	var aH, aI, aJ, aK, e, aL, aM int32
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto f
	}
	C = 0
g:
	m.StepsLeft = a
	return C
h:
	if B == 35 {
		goto i
	}
	m.StepsLeft = a - 1
	Y = Fn587(m, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = Y
j:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aa == 35 {
		goto k
	}
	m.StepsLeft = a - 1
	ad = Fn587(m, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = ad
l:
	c = p
	d = o
	r = o
	s = p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if D == 0 {
		goto c
	}
	t = 0
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(s == t)|(base.B2i32(af == t)|base.B2i32(r == t)) != 0 {
		goto c
	}
	E = 46
	m.StepsLeft = a - 1
	F = Fn6136(m, d, E)
	b = m.M
	a = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ag == E {
		goto n
	}
	f = 0
o:
	if f != 0 {
		goto p
	}
q:
	G = 46
	m.StepsLeft = a - 1
	H = Fn6136(m, c, G)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ai == G {
		goto r
	}
	g = 0
s:
	if g != 0 {
		goto t
	}
u:
	ak = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	I = 48
	J = ak - I
	al = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if uint32(al-I) <= 9 {
		goto v
	}
	if uint32(J) < 10 {
		goto w
	}
	h = 9164048
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(h)))
	if O != 0 {
		goto y
	}
	u = -1
z:
	i = 9164048
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(i)))
	if P != 0 {
		goto B
	}
	v = -1
C:
	q = base.B2i32(v < u) - base.B2i32(u < v)
d:
	if q != 0 {
		e = q
		goto b
	}
D:
	if g != 0 {
		goto E
	}
	U = c
F:
	if f != 0 {
		goto G
	}
	V = d
H:
	c = U
	d = V
	r = f
	s = g
	goto m
e:
	if A != 0 {
		goto h
	}
	m.StepsLeft = a
	return 1
f:
	C = -1
	goto g
i:
	m.StepsLeft = a - 1
	W = Fn4619(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		o = W
		goto j
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	ab = Fn4619(m, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = ab
	goto l
b:
	m.StepsLeft = a - 1
	Fn4610(m, o)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, p)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
I:
	if r != 0 {
		goto J
	}
	if s == 0 {
		goto K
	}
	aI = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if uint32(aI-48) < 10 {
		goto L
	}
	m.StepsLeft = a - 1
	aJ = Fn588(m, 8564969, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = aJ
	goto b
c:
	goto I
n:
	f = F
	goto o
p:
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ah)
	goto q
r:
	g = H
	goto s
t:
	aj = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(aj)
	goto u
w:
	l = 9164048
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(l)))
	if S != 0 {
		goto N
	}
	y = -1
O:
	n = 9164048
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(n)))
	if T != 0 {
		goto Q
	}
	z = -1
R:
	q = base.B2i32(z < y) - base.B2i32(y < z)
	goto d
S:
	j = 9164048
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(j)))
	if Q != 0 {
		goto U
	}
	w = -1
V:
	k = 9164048
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(k)))
	if R != 0 {
		goto X
	}
	x = -1
Y:
	q = base.B2i32(x < w) - base.B2i32(w < x)
	goto d
v:
	if 9 < uint32(J) {
		goto S
	}
	m.StepsLeft = a - 1
	K = Fn6128(m, d, 0, 10)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn6128(m, c, 0, 10)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if K == L {
		goto D
	}
	if K < L {
		goto Z
	}
	N = 1
aa:
	e = N
	goto b
Z:
	N = -1
	goto aa
ab:
	h = h + 12
	goto x
y:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(h+4))))
	m.StepsLeft = a - 1
	ap = Fn6146(m, d, O, ao)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(b, uint32(h+8)))
	u = aq
	goto z
ac:
	i = i + 12
	goto A
B:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i+4))))
	m.StepsLeft = a - 1
	as = Fn6146(m, c, P, ar)
	b = m.M
	a = m.StepsLeft
	if as != 0 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(b, uint32(i+8)))
	v = at
	goto C
ad:
	j = j + 12
	goto T
U:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(j+4))))
	m.StepsLeft = a - 1
	av = Fn6146(m, 8564969, Q, au)
	b = m.M
	a = m.StepsLeft
	if av != 0 {
		goto ad
	}
	aw = *(*int32)(unsafe.Add(b, uint32(j+8)))
	w = aw
	goto V
ae:
	k = k + 12
	goto W
X:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(k+4))))
	m.StepsLeft = a - 1
	ay = Fn6146(m, c, R, ax)
	b = m.M
	a = m.StepsLeft
	if ay != 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(b, uint32(k+8)))
	x = az
	goto Y
af:
	l = l + 12
	goto M
N:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l+4))))
	m.StepsLeft = a - 1
	aB = Fn6146(m, d, S, aA)
	b = m.M
	a = m.StepsLeft
	if aB != 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l+8)))
	y = aC
	goto O
ag:
	n = n + 12
	goto P
Q:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(n+4))))
	m.StepsLeft = a - 1
	aE = Fn6146(m, 8564969, T, aD)
	b = m.M
	a = m.StepsLeft
	if aE != 0 {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(b, uint32(n+8)))
	z = aF
	goto R
E:
	U = g + 1
	goto F
G:
	V = f + 1
	goto H
J:
	if uint32(D-48) < 10 {
		goto ah
	}
	m.StepsLeft = a - 1
	aG = Fn588(m, d, 8564969)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	goto b
ah:
	e = 1
	goto b
K:
	e = 0
	goto b
L:
	e = -1
	goto b
}
func Fn768(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, e, ao, ap, c, aq, p, ar, q, as, F, r, at, x, f, G int32
	var H, I, J, y, K, L, N, z, O, P, au, k, g, l, av, Q int32
	var aw, ax, A, R, h, ay, S, T, U, V, W, X, az, Y, Z, aa int32
	var aA, aB, d, aC, s, aD, t, aE, ab, u, aF, B, i, ac, ad, ae int32
	var af, C, ag, ah, ai, D, aj, ak, aG, n, j, o, aH, al, aI, E int32
	var v, w, am int64
	_ = ax
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ao - 1 {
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 0 {
		goto k
	}
	s = d + 1
	if s&3 == 0 {
		i = s
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		n = s
		goto b
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		n = t
		goto b
	}
	ab = 3
	u = d + ab
	if u&ab == 0 {
		i = u
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF == 0 {
		n = u
		goto b
	}
	B = d + 4
	if B&3 != 0 {
		n = B
		goto b
	}
	i = B
a:
	ac = i - 5
	ad = i - 4
l:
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
		goto l
	}
	ai = af
	D = C
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aG != 0 {
		ai = ak
		D = D + aj
		goto m
	}
	n = ak
b:
	j = n - d
n:
	m.StepsLeft = b - 1
	o = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	al = o + 16
	if j != 0 {
		goto o
	}
p:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(j+al))) = uint8(aI)
	E = o
	goto f
g:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	w = base.I64_rem_s(v, int64(60))
	ax = base.B2i32(w == 0)
	if w == 0 {
		goto q
	}
	A = 10
r:
	R = A - 1
	m.StepsLeft = b - 1
	h = Fn4609(m, R&8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = base.I32_wrap_i64(w)
	T = 31
	U = S >> (uint(T) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S ^ U - U
	am = base.I64_div_s(v, int64(3600))
	V = base.I32_wrap_i64(am)
	W = V >> (uint(T) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V ^ W - W
	if v < 0 {
		goto s
	}
	X = 43
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	az = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(v-am*3600)), int32(60))
	Y = base.I32_extend16_s(az)
	Z = Y >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y ^ Z - Z
	if w == 0 {
		goto u
	}
	aa = 8512565
v:
	m.StepsLeft = b - 1
	aA = Fn399(m, h+16, A, aa, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA
	E = h
	goto f
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c&3 == 0 {
		f = c
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq == 0 {
		goto w
	}
	p = c + 1
	if p&3 == 0 {
		f = p
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 0 {
		k = p
		goto e
	}
	q = c + 2
	if q&3 == 0 {
		f = q
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as == 0 {
		k = q
		goto e
	}
	F = 3
	r = c + F
	if r&F == 0 {
		f = r
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		k = r
		goto e
	}
	x = c + 4
	if x&3 != 0 {
		k = x
		goto e
	}
	f = x
d:
	G = f - 5
	H = f - 4
x:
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
		goto x
	}
	N = J
	z = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		N = P
		z = z + O
		goto y
	}
	k = P
e:
	g = k - c
z:
	m.StepsLeft = b - 1
	l = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	Q = l + 16
	if g != 0 {
		goto A
	}
B:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g+Q))) = uint8(aw)
	E = l
	goto f
w:
	g = 0
	goto z
c:
	m.StepsLeft = b
	return
A:
	base.MemoryCopy(m, Q, c, g)
	goto B
q:
	A = 7
	goto r
s:
	X = 45
	goto t
u:
	aa = 8512553
	goto v
k:
	j = 0
	goto n
o:
	base.MemoryCopy(m, al, d, j)
	goto p
}
func Fn771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aj, c, B, r, C, ak, s, al, am, D, an, ao, t, ap, aq int32
	var E, ar, as, u, at, au, F, av, aw, G, H, I, J, K, L, N int32
	var O, P, ax, ay, v, Q, az, R, aA, aB, S, i, n, e, T, aC int32
	var U, V, W, f, aD, aE, j, w, aF, d, aG, o, aH, p, aI, X int32
	var q, aJ, x, g, Y, Z, aa, ab, y, ac, ad, ae, z, af, ag, aK int32
	var k, h, l, aL, ah, aM int32
	var ai, aN, aO float32
	A = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	B = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-4) <= 4294967292 {
		goto j
	}
	s = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 6 {
		goto k
	}
	D = 1
	m.StepsLeft = b - 1
	an = Fn2829(m, s, c+12, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto f
	}
	I = s
	J = D
	K = 4
l:
	L = 9
	N = K
	O = I
	P = J
m:
	m.StepsLeft = b - 1
	Fn2807(m, L, P, 0, N, O)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = ay + 16
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 9184304
	m.StepsLeft = b - 1
	aA = Fn501(m, 8513777, v)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		j = R
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn501(m, 8405533, v)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		j = R
		goto b
	}
	ai = base.F32_convert_i32_s(Q)
	S = 0
	i = S
	n = S
	e = 9164224
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 0 {
		goto o
	}
	if i != 0 {
		j = n
		goto b
	}
	f = 9184320
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		goto q
	}
	aO = *(*float32)(unsafe.Add(a, uint32(f+8)))
	if base.F32_eq(ai, aO) != 0 {
		goto r
	}
s:
	f = f + 16
	goto p
j:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, 3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		L = C
		N = 0
		O = A
		P = A
		goto m
	}
a:
	m.StepsLeft = b
	return
f:
	if r == 1 {
		goto c
	}
	t = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto t
	}
	E = 2
	m.StepsLeft = b - 1
	ar = Fn2822(m, t, c+8, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		G = t
		H = E
		goto u
	}
v:
	if r != 3 {
		goto c
	}
	u = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto w
	}
	F = 3
	m.StepsLeft = b - 1
	av = Fn2822(m, u, c+4, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	G = u
	H = F
u:
	I = G
	J = H
	K = 0
	goto l
k:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	goto c
h:
	if w != 0 {
		goto x
	}
	d = 0
y:
	if d != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
i:
	w = e
	goto h
b:
	w = j
	goto h
o:
	m.StepsLeft = b - 1
	aC = Fn501(m, v, T)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto A
	}
	V = i
	W = n
B:
	i = V
	n = W
	e = e + 16
	goto n
A:
	if base.B2i32(Q == -1)&base.B2i32(i == 0) != 0 {
		goto i
	}
	aN = *(*float32)(unsafe.Add(a, uint32(e+8)))
	if base.F32_eq(aN, ai) != 0 {
		goto i
	}
	if i != 0 {
		goto C
	}
	U = e
D:
	V = 1
	W = U
	goto B
C:
	U = n
	goto D
q:
	j = 0
	goto b
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE == az {
		j = f
		goto b
	}
	goto s
x:
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d = aF
	goto y
z:
	if d&3 == 0 {
		g = d
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aG == 0 {
		goto E
	}
	o = d + 1
	if o&3 == 0 {
		g = o
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aH == 0 {
		k = o
		goto e
	}
	p = d + 2
	if p&3 == 0 {
		g = p
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aI == 0 {
		k = p
		goto e
	}
	X = 3
	q = d + X
	if q&X == 0 {
		g = q
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aJ == 0 {
		k = q
		goto e
	}
	x = d + 4
	if x&3 != 0 {
		k = x
		goto e
	}
	g = x
d:
	Y = g - 5
	Z = g - 4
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aK != 0 {
		ae = ag
		z = z + af
		goto G
	}
	k = ag
e:
	h = k - d
H:
	m.StepsLeft = b - 1
	l = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ah = l + 16
	if h != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ah))) = uint8(aM)
	goto g
E:
	h = 0
	goto H
I:
	base.MemoryCopy(m, ah, d, h)
	goto J
}
func Fn782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, c, i, y, j, z, f, A, k, l, B, C, n, o, p int32
	var q, D, E, g, F, r, s, d, G, t, H, h, u, I, J, K int32
	var v, L, N, O, P, Q, w, R, S, T, U, V, W int32
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != i {
		goto e
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, f, c+28, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	n = f
	o = 9
	p = l
	q = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if r != 0 {
		goto j
	}
	s = 9004296
k:
	m.StepsLeft = b - 1
	d = Fn596(m, g+16, F, c+24, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < H {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if P == 0 {
		goto m
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q + w
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8414140, c+w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.StepsLeft = b - 1
	Fn488(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn497(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = E
	goto c
e:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		n = e
		o = i
		p = e
		q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	g = k
	goto c
j:
	s = r
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if u != 0 {
		goto n
	}
	v = 32
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(v)
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8434769, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	v = u
	goto o
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn783(m, l1, d, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, c, i, y, j, z, f, A, k, l, B, C, n, o, p int32
	var q, D, E, g, F, r, s, d, G, t, H, h, u, I, J, K int32
	var v, L, N, O, P, Q, R, w, S, T, U, V, W, X, Y int32
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != i {
		goto e
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, f, c+28, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	n = f
	o = 9
	p = l
	q = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if r != 0 {
		goto j
	}
	s = 9004296
k:
	m.StepsLeft = b - 1
	d = Fn596(m, g+16, F, c+24, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < H {
		goto l
	}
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
		goto m
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R + w
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn4551(m, S, 8414140, c+w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn488(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn497(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = E
	goto c
e:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		n = e
		o = i
		p = e
		q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	g = k
	goto c
j:
	s = r
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if u != 0 {
		goto n
	}
	v = 32
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(v)
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn4551(m, L, 8434769, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	v = u
	goto o
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn783(m, l1, d, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, c, C, d, i, D, j, q, E, F, r, s, t, G, H int32
	var f, k, I, u, v, J, K, l, n, o, p, L, N, w, O, P int32
	var x, y, Q, R, S, T, U, g, h, z, A int32
	e = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(C-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(i) {
		goto h
	}
	if i == 0 {
		goto i
	}
	j = l0 + 48
	q = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch E - q {
	case 0:
		r = q
		s = e
		goto e
	default:
	case 3:
		goto j
	}
	t = 1
	m.StepsLeft = b - 1
	G = Fn2822(m, j, c+12, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	f = 0
l:
	if i != 2 {
		goto m
	}
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto n
	}
	v = 2
	m.StepsLeft = b - 1
	J = Fn2822(m, k, c+8, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto o
	}
	l = 0
	n = k
	o = v
	p = 9
f:
	m.StepsLeft = b - 1
	Fn2807(m, p, o, 0, l, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	g = 1
	h = d + 12
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 624 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 624
	m.StepsLeft = b - 1
	Fn904(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	Q = Fn901(m, c+12, 4, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn2776(m, S, 8508147, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
m:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	if f == y {
		goto b
	}
	goto c
g:
	switch w {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8525810, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = N
	goto g
h:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		l = 0
		n = e
		o = e
		p = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	f = r
	goto l
j:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 0
	s = F
	goto e
k:
	l = 1
	n = j
	o = t
	p = 9
	goto f
n:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	w = u
	goto g
r:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	if f == x {
		goto b
	}
	goto c
s:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8504277, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	if f != 0 {
		goto c
	}
	goto b
q:
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(h-z)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g + (int32(uint32(A)>>30)^A)*1812433253
	g = g + 1
	h = h + z
	goto p
}
func Fn913(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, I, c, n, J, o, K, p, L, q, r, s, t, N, e, d int32
	var O, P, Q, u, R, S, j, T, U, V, v, W, w, X, x, y int32
	var h, Y, Z, f, aa, ab, ac, z, ad, ae, af, ag, ah, ai, aj, A int32
	var ak, al, k, am, an, ao, B, ap, C, aq, D, E, i, ar, as, g int32
	var at, au, av, F, G, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, H int32
	var aG, aH int32
	_, _, _, _, _ = R, ad, ak, aw, aG
	l = 0
	I = m.G0
	c = I - 80
	m.G0 = c
	n = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != n {
		goto h
	}
	p = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 7 {
		goto i
	}
	q = 9
	r = p
	s = 6
	t = 1
j:
	m.StepsLeft = b - 1
	Fn2807(m, q, t, 0, s, r)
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
	if O != 2 {
		goto k
	}
	j = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T&4 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + (X|j)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	h = y + w
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j == Y {
		goto n
	}
o:
	x = h + 12
	goto m
h:
	o = 1
	m.StepsLeft = b - 1
	Fn2806(m, o, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		q = n
		r = l
		s = l
		t = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q + 16
	u = 0
	m.StepsLeft = b - 1
	R = Fn2795(m, u, u, 8408612, c - -64)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn2845(m, e, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if ah != 0 {
		goto q
	}
	k = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am&4 != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (aq|k)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto d
	}
	i = E + C
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if k == ar {
		goto t
	}
u:
	D = i + 12
	goto s
v:
	if f != 0 {
		goto w
	}
x:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 16
	z = 0
	m.StepsLeft = b - 1
	ad = Fn2795(m, z, z, 8408612, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	goto v
c:
	f = 0
	goto e
l:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(U) <= uint32(j) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = V + 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if W != 0 {
		f = v
		goto e
	}
	goto c
n:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Z == 0 {
		f = h
		goto e
	}
	goto o
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 7 {
		goto p
	}
	goto x
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj + 16
	A = 0
	m.StepsLeft = b - 1
	ak = Fn2795(m, A, A, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(e-4)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(e-8)))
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
	aG = Fn2795(m, H, H, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
z:
	if g != 0 {
		goto A
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av + F
	G = 0
	m.StepsLeft = b - 1
	aw = Fn2795(m, G, G, 8408612, c+F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
f:
	goto z
d:
	g = 0
	goto f
r:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) <= uint32(k) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ao + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ap != 0 {
		g = B
		goto f
	}
	goto d
t:
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if as == 0 {
		g = i
		goto f
	}
	goto u
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at == 7 {
		goto y
	}
	goto g
	goto g
}
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, c, j, aa, D, k, E, f, l, F, G, ab, n, ac, ad, g int32
	var H, o, I, J, ae, p, q, d, r, af, K, s, L, t, h, N int32
	var O, ag, u, ah, ai, P, i, v, Q, R, aj, w, x, e, ak, S int32
	var y, z, A, B, al, am, T, U, C, V, W, X, Y int32
	Z = m.G0
	c = Z - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		goto b
	}
	D = c + 31
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k < 0 {
		goto c
	}
	ad = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(ad)
	g = k
	H = D
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = H - 1
	I = 10
	J = base.I32_div_u_s(g, I)
	ae = g - J*I | 48
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(ae)
	if 9 < uint32(g) {
		g = J
		H = o
		goto d
	}
	p = o
e:
	q = p
	d = D - p
f:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r != 0 {
		goto g
	}
	K = c + 19
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if s < 0 {
		goto h
	}
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ai)
	P = K
	i = s
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = P - 1
	Q = 10
	R = base.I32_div_u_s(i, Q)
	aj = i - R*Q | 48
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(aj)
	if 9 < uint32(i) {
		P = v
		i = R
		goto i
	}
	w = v
j:
	x = w
	e = K - w
k:
	if q == x {
		goto l
	}
	ak = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto m
	}
	S = e
n:
	y = q
	z = x
	A = S
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto p
	}
	B = 1
	al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	T = Fn6049(m, al)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	U = Fn6049(m, am)
	b = m.M
	a = m.StepsLeft
	if T == U {
		y = y + B
		z = z + B
		A = A - B
		goto o
	}
	C = T - U
a:
	m.G0 = c + 32
	V = 0 - C
	if V != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	Y = base.B2i32(uint32(X) < uint32(W)) - base.B2i32(uint32(W) < uint32(X))
r:
	m.StepsLeft = a
	return Y
b:
	aa = *(*int32)(unsafe.Add(b, uint32(j)+12))
	q = j + 16
	d = aa
	goto f
c:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(E)
	f = E - k
	l = c + 30
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 10
	G = base.I32_div_u_s(f, F)
	ab = f - G*F | 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(ab)
	n = l - 1
	if 9 < uint32(f) {
		f = G
		l = n
		goto s
	}
	ac = 45
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(ac)
	p = n
	goto e
g:
	af = *(*int32)(unsafe.Add(b, uint32(r)+12))
	x = r + 16
	e = af
	goto k
h:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(L)
	t = c + 18
	h = L - s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 10
	O = base.I32_div_u_s(h, N)
	ag = h - O*N | 48
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(ag)
	u = t - 1
	if 9 < uint32(h) {
		t = u
		h = O
		goto t
	}
	ah = 45
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(ah)
	w = u
	goto j
l:
	C = 0
	goto a
m:
	S = d
	goto n
p:
	C = base.B2i32(uint32(e) < uint32(d)) - ak
	goto a
q:
	Y = V
	goto r
}
func Fn947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, c, k, Z, D, l, E, f, n, F, G, aa, o, ab, ac, g int32
	var H, p, I, J, ad, q, r, d, s, ae, K, t, L, u, h, N int32
	var O, af, v, ag, ah, P, i, w, Q, R, ai, x, y, e, aj, S int32
	var z, A, B, C, ak, al, T, U, j, V, W, X int32
	Y = m.G0
	c = Y - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k != 0 {
		goto b
	}
	D = c + 31
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l < 0 {
		goto c
	}
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(ac)
	g = l
	H = D
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = H - 1
	I = 10
	J = base.I32_div_u_s(g, I)
	ad = g - J*I | 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(ad)
	if 9 < uint32(g) {
		g = J
		H = p
		goto d
	}
	q = p
e:
	r = q
	d = D - q
f:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if s != 0 {
		goto g
	}
	K = c + 19
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if t < 0 {
		goto h
	}
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ah)
	P = K
	i = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = P - 1
	Q = 10
	R = base.I32_div_u_s(i, Q)
	ai = i - R*Q | 48
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ai)
	if 9 < uint32(i) {
		P = w
		i = R
		goto i
	}
	x = w
j:
	y = x
	e = K - x
k:
	if r == y {
		goto l
	}
	aj = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto m
	}
	S = e
n:
	z = r
	A = y
	B = S
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto p
	}
	C = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	m.StepsLeft = a - 1
	T = Fn6049(m, ak)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	U = Fn6049(m, al)
	b = m.M
	a = m.StepsLeft
	if T == U {
		z = z + C
		A = A + C
		B = B - C
		goto o
	}
	j = T - U
a:
	if j == 0 {
		goto q
	}
	X = j
r:
	m.G0 = c + 32
	m.StepsLeft = a
	return X
b:
	Z = *(*int32)(unsafe.Add(b, uint32(k)+12))
	r = k + 16
	d = Z
	goto f
c:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(E)
	f = E - l
	n = c + 30
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 10
	G = base.I32_div_u_s(f, F)
	aa = f - G*F | 48
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(aa)
	o = n - 1
	if 9 < uint32(f) {
		f = G
		n = o
		goto s
	}
	ab = 45
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(ab)
	q = o
	goto e
g:
	ae = *(*int32)(unsafe.Add(b, uint32(s)+12))
	y = s + 16
	e = ae
	goto k
h:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(L)
	u = c + 18
	h = L - t
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 10
	O = base.I32_div_u_s(h, N)
	af = h - O*N | 48
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(af)
	v = u - 1
	if 9 < uint32(h) {
		u = v
		h = O
		goto t
	}
	ag = 45
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ag)
	x = v
	goto j
l:
	j = 0
	goto a
m:
	S = d
	goto n
p:
	j = base.B2i32(uint32(e) < uint32(d)) - aj
	goto a
q:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	X = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
	goto r
}
func Fn949(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j != 0 {
		V = *(*int32)(unsafe.Add(b, uint32(j)+12))
		q = j + 16
		d = V
	} else {
		z = c + 31
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if k < 0 {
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
				n = l - 1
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
		} else {
			Y = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(Y)
			g = k
			D = z
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = D - 1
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
		}
		q = p
		d = z - p
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r != 0 {
		aa = *(*int32)(unsafe.Add(b, uint32(r)+12))
		x = r + 16
		e = aa
	} else {
		G = c + 19
		s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if s < 0 {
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
				u = t - 1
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
		} else {
			ad = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ad)
			K = G
			i = s
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = K - 1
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
		}
		x = w
		e = G - w
	}
	if q == x {
		y = 0
	} else {
		af = base.B2i32(uint32(d) < uint32(e))
		if uint32(d) < uint32(e) {
			O = d
		} else {
			O = e
		}
		m.StepsLeft = a - 1
		P = Fn6131(m, q, x, O)
		b = m.M
		a = m.StepsLeft
		if P != 0 {
			Q = P
		} else {
			Q = base.B2i32(uint32(e) < uint32(d)) - af
		}
		y = Q
	}
	if y == 0 {
		R = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		S = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		T = base.B2i32(uint32(S) < uint32(R)) - base.B2i32(uint32(R) < uint32(S))
	} else {
		T = y
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return T
}
func Fn1050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, J, e, v, w, K, k, x, L, l, N, O, y, P, Q, n int32
	var o, p, q, R, S, T, U, V, r, W, X, z, d, s, A, i int32
	var Y, Z, aa, B, g, C, D, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var f, ak, t, al, am, an, E, ao, c, ap, aq, h, F, u, ar, G int32
	var as, H, I int32
	j = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto f
	}
	k = l0 + 48
	x = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 7 {
		goto g
	}
	if v == 1 {
		goto b
	}
	l = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto h
	}
	y = 2
	m.StepsLeft = b - 1
	P = Fn2822(m, l, e+12, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	n = l
	o = y
	p = x
	q = 0
d:
	m.StepsLeft = b - 1
	Fn2807(m, p, o, 0, q, n)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	m.StepsLeft = b - 1
	U = Fn4431(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+20))
	X = *(*int32)(unsafe.Add(a, uint32(r)+16))
	z = 0
	d = X
	s = W
	A = z
	i = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Y&4 != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = aa
	g = Z
	C = i
	D = d + 24
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab != 0 {
		goto m
	}
n:
	d = D
	s = s - 1
	A = g
	i = C
	goto j
f:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		n = j
		o = j
		p = w
		q = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	n = k
	o = 1
	p = x
	q = 6
	goto d
h:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	goto b
k:
	B = i
	g = A
	C = i + 1
	D = d + 16
	goto l
m:
	if g == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ai = Fn4417(m, g, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	t = Fn4453(m, ak, f, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if am&64 != 0 {
		c = t
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		c = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = t
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ap == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(aq != 10)|base.B2i32(F != 1) == 0 {
		goto r
	}
	H = F
	I = h
s:
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
e:
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn4467(m, ac, B, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto c
p:
	m.StepsLeft = b - 1
	ag = Fn4418(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = ag
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if G&65280 == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	H = as
	I = u
	goto s
}
func Fn1073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, j, S, y, k, z, l, f, A, B, T, n, U, V, C int32
	var g, o, D, E, W, p, q, d, r, X, F, s, G, h, t, H int32
	var I, Y, u, Z, aa, i, J, v, K, L, ab, w, x, e, ac, N int32
	var O, P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		S = *(*int32)(unsafe.Add(b, uint32(j)+12))
		q = j + 16
		d = S
	} else {
		y = c + 31
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if k < 0 {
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
				n = l - 1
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
		} else {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			C = y
			g = k
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = C - 1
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
		}
		q = p
		d = y - p
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r != 0 {
		X = *(*int32)(unsafe.Add(b, uint32(r)+12))
		x = r + 16
		e = X
	} else {
		F = c + 19
		s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if s < 0 {
			G = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(G)
			h = G - s
			t = c + 18
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				H = 10
				I = base.I32_div_u_s(h, H)
				Y = h - I*H | 48
				*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(Y)
				u = t - 1
				if 9 < uint32(h) {
					h = I
					t = u
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(Z)
			w = u
		} else {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			i = s
			J = F
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = J - 1
				K = 10
				L = base.I32_div_u_s(i, K)
				ab = i - L*K | 48
				*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ab)
				if 9 < uint32(i) {
					i = L
					J = v
					continue
				}
				break
				break
			}
			w = v
		}
		x = w
		e = F - w
	}
	if q == x {
		Q = 0
	} else {
		ac = base.B2i32(uint32(d) < uint32(e))
		if uint32(d) < uint32(e) {
			N = d
		} else {
			N = e
		}
		m.StepsLeft = a - 1
		O = Fn6131(m, q, x, N)
		b = m.M
		a = m.StepsLeft
		if O != 0 {
			P = O
		} else {
			P = base.B2i32(uint32(e) < uint32(d)) - ac
		}
		Q = P
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return Q
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, c, h, O, u, i, v, j, d, w, x, P, k, Q, R, y int32
	var e, l, z, A, S, n, B, C, o, T, D, p, E, f, q, F int32
	var G, U, r, V, W, g, H, s, I, J, X, t, K, L, Y int32
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h != 0 {
		O = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = O
	} else {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if i < 0 {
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
				k = j - 1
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
		} else {
			R = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(R)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y - 1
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
		}
		B = n
		C = u - n
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o != 0 {
		T = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = T
	} else {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if p < 0 {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			f = E - p
			q = c + 18
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				U = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(U)
				r = q - 1
				if 9 < uint32(f) {
					f = G
					q = r
					continue
				}
				break
				break
			}
			V = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
			t = r
		} else {
			W = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(W)
			g = p
			H = D
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H - 1
				I = 10
				J = base.I32_div_u_s(g, I)
				X = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(X)
				if 9 < uint32(g) {
					g = J
					H = s
					continue
				}
				break
				break
			}
			t = s
		}
		K = t
		L = D - t
	}
	m.StepsLeft = a - 1
	Y = Fn897(m, B, C, K, L, base.B2i32(l2 != 0))
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return Y
}
func Fn1112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, c, v, w, x, N, O, g, y, k, d, h, P, z, A int32
	var l, n, B, C, Q, R, D, i, E, j, F, S, e, G, T, U int32
	var V, H, o, I, J, W, p, q, r, s, t, X, Y, Z, aa, ab int32
	var ac, ad, f, ae, K, af, ag, ah, ai, aj, ak int32
	_ = Z
	u = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(v) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto e
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto j
	}
	H = y
k:
	o = 1
	if H&255 == o {
		goto e
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	if J == I {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = W + 16
	q = 4
	r = g
	s = o
	t = 0
f:
	m.StepsLeft = b - 1
	Fn2807(m, q, s, p, t, r)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ab = *(*int32)(unsafe.Add(a, _consts[40]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2908(m, ab, ac, 8485304, 6, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ae - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	if ai != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1113(m, O-16, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
e:
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Z = Fn2846(m, c, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	w = 1
	x = 0
	m.StepsLeft = b - 1
	Fn2806(m, x, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		p = x
		q = w
		r = u
		s = u
		t = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	if d == 0 {
		e = k
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if h == d {
		e = k
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if P&1 != 0 {
		goto n
	}
	D = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(i == d)
	if i == d {
		j = E
		goto d
	}
	if i != 0 {
		D = i
		goto o
	}
	j = E
d:
	F = j
p:
	if F == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	e = S
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if G&65280 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = V
	goto k
n:
	z = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if z == 0 {
		goto r
	}
	A = z + 1
	l = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		j = C
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	if R != d {
		A = n
		l = l + 4
		goto s
	}
	j = C
	goto d
r:
	F = 0
	goto p
l:
	p = I
	q = 9
	r = g
	s = o
	t = 19
	goto f
m:
	m.StepsLeft = b - 1
	Fn2636(m, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aw, v, d, e, c, n, E, bc, F, aa, G, bd, H, ab, I, be int32
	var ax, J, ac, K, bf, ay, h, i, w, az, bg, L, ad, bh, aA, aB int32
	var aC, aD, ae, aE, af, o, p, N, aF, bi, aG, aH, aI, ag, ah, aJ int32
	var aK, aL, aM, bj, f, q, g, O, bk, aN, P, ai, Q, bl, aO, R int32
	var aj, S, bm, ak, T, al, U, bn, aP, aQ, j, k, x, aR, bo, V int32
	var am, bp, aS, aT, aU, aV, an, aW, ao, r, s, W, aX, bq, aY, aZ int32
	var t, br, ap, aq, ar, a0, a1, a2, as, a3, at, bs, y, X, Y, au int32
	var bt, a4, a5, l, z, bu, bv, bw, bx, a6, av, Z, u, A, by, a7 int32
	var bz, B, C, bA, a8, a9, ba, bb, bB, D int32
	aw = 16
	v = l2 + aw
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = l1 + aw
	c = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch c {
	case 0:
		Z = e
		goto f
	case 1:
		goto n
	default:
	}
	ag = 2
	if uint32(d) < uint32(c) {
		D = ag
		goto a
	}
	ah = d + e
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(c)) == 0 {
		goto o
	}
	bs = m.G0
	y = bs - 1024
	m.G0 = y
	if uint32(ah-e) <= uint32(c-1) {
		goto g
	}
	X = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X == 1024 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(X+y))) = c + 1
	X = X + 4
	goto p
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = D
	m.StepsLeft = a
	return
f:
	u = Z - e
	if l3 != 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	B = bz - u
	m.StepsLeft = a - 1
	C = Fn4609(m, B&-8+24)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(C))) = 94489280513
	a8 = C + 16
	if B != 0 {
		goto s
	}
t:
	a9 = a8
	ba = B
	bb = C
u:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(a9+ba))) = uint8(bB)
	*(*int32)(unsafe.Add(b, uint32(l0))) = bb
	D = 262
	goto a
i:
	if av != 0 {
		Z = av
		goto f
	}
	D = 2
	goto a
n:
	n = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	E = 0
	if base.B2i32(e&3 == E)|base.B2i32(d == E) == E {
		goto v
	}
	h = e
	i = d
	w = base.B2i32(d != E)
d:
	if w == 0 {
		goto j
	}
	az = n & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(az == bg)|base.B2i32(uint32(i) < 4) == 0 {
		goto w
	}
	aE = h
	af = i
x:
	if af == 0 {
		goto j
	}
	o = aE
	p = af
b:
	N = o
	aF = p
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if n&255 == bi {
		goto z
	}
	aG = 1
	aH = aF - aG
	if aH != 0 {
		N = N + aG
		aF = aH
		goto y
	}
j:
	aI = 0
A:
	av = aI
	goto i
v:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bc == n&255 {
		goto B
	}
	F = d - 1
	aa = 0
	G = l1 + 17
	if base.B2i32(G&3 == aa)|base.B2i32(F == aa) != 0 {
		h = G
		i = F
		w = base.B2i32(F != aa)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bd == n&255 {
		o = G
		p = F
		goto b
	}
	H = d - 2
	ab = 0
	I = l1 + 18
	if base.B2i32(I&3 == ab)|base.B2i32(H == ab) != 0 {
		h = I
		i = H
		w = base.B2i32(H != ab)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if be == n&255 {
		o = I
		p = H
		goto b
	}
	ax = 3
	J = d - ax
	ac = 0
	K = l1 + 19
	if base.B2i32(K&ax == ac)|base.B2i32(J == ac) != 0 {
		h = K
		i = J
		w = base.B2i32(J != ac)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bf == n&255 {
		o = K
		p = J
		goto b
	}
	ay = d - 4
	h = l1 + 20
	i = ay
	w = base.B2i32(ay != 0)
	goto d
B:
	o = e
	p = d
	goto b
w:
	L = h
	ad = i
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(L)))
	aA = bh ^ az*16843009
	aB = -2139062144
	if (16843008-aA|aA)&aB != aB {
		o = L
		p = ad
		goto b
	}
	aC = 4
	aD = L + aC
	ae = ad - aC
	if 3 < uint32(ae) {
		L = aD
		ad = ae
		goto C
	}
	aE = aD
	af = ae
	goto x
z:
	aI = N
	goto A
o:
	aJ = c - 2
	aK = ah - c
	aL = 1
	aM = c - aL
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(v+aM))))
	f = e
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aK) < uint32(f) {
		D = ag
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	g = aK + aL - f
	O = 0
	if base.B2i32(f&3 == O)|base.B2i32(g == O) == O {
		goto E
	}
	j = f
	k = g
	x = base.B2i32(g != O)
e:
	if x == 0 {
		goto k
	}
	aR = q & 255
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aR == bo)|base.B2i32(uint32(k) < 4) == 0 {
		goto F
	}
	aW = j
	ao = k
G:
	if ao == 0 {
		goto k
	}
	r = aW
	s = ao
c:
	W = r
	aX = s
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if q&255 == bq {
		goto I
	}
	aY = 1
	aZ = aX - aY
	if aZ != 0 {
		W = W + aY
		aX = aZ
		goto H
	}
k:
	t = 0
J:
	if t == 0 {
		D = ag
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(t+aM))))
	if br == bj {
		goto K
	}
L:
	f = t + 1
	goto D
E:
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bk == q&255 {
		goto M
	}
	aN = 1
	P = g - aN
	ai = 0
	Q = f + aN
	if base.B2i32(Q&3 == ai)|base.B2i32(P == ai) != 0 {
		j = Q
		k = P
		x = base.B2i32(P != ai)
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bl == q&255 {
		r = Q
		s = P
		goto c
	}
	aO = 2
	R = g - aO
	aj = 0
	S = f + aO
	if base.B2i32(S&3 == aj)|base.B2i32(R == aj) != 0 {
		j = S
		k = R
		x = base.B2i32(R != aj)
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bm == q&255 {
		r = S
		s = R
		goto c
	}
	ak = 3
	T = g - ak
	al = 0
	U = f + ak
	if base.B2i32(U&ak == al)|base.B2i32(T == al) != 0 {
		j = U
		k = T
		x = base.B2i32(T != al)
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bn == q&255 {
		r = U
		s = T
		goto c
	}
	aP = 4
	aQ = g - aP
	j = f + aP
	k = aQ
	x = base.B2i32(aQ != 0)
	goto e
M:
	r = f
	s = g
	goto c
F:
	V = j
	am = k
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = *(*int32)(unsafe.Add(b, uint32(V)))
	aS = bp ^ aR*16843009
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		r = V
		s = am
		goto c
	}
	aU = 4
	aV = V + aU
	an = am - aU
	if 3 < uint32(an) {
		V = aV
		am = an
		goto N
	}
	aW = aV
	ao = an
	goto G
I:
	t = W
	goto J
K:
	ap = 0
	if aJ == ap {
		at = ap
		goto l
	}
	aq = l2 + 17
	ar = t + 1
	a0 = aJ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if a1 == a2 {
		goto P
	}
	at = a1 - a2
l:
	if at == 0 {
		Z = t
		goto f
	}
	goto L
P:
	as = 1
	a3 = a0 - as
	if a3 != 0 {
		aq = aq + as
		ar = ar + as
		a0 = a3
		goto O
	}
	at = ap
	goto l
Q:
	av = a6
	goto i
m:
	m.G0 = y + 1024
	goto Q
g:
	a6 = 0
	goto m
q:
	Y = c
	au = v
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y != 0 {
		goto S
	}
	a5 = ah - c
	l = e
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a5) < uint32(l) {
		goto g
	}
	z = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == z {
		a6 = l
		goto m
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(v+z))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(l+z))))
	if bu == bv {
		z = z + 1
		goto U
	}
	if l == a5 {
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(l+c))))
	bx = *(*int32)(unsafe.Add(b, uint32(y+bw<<2)))
	l = l + bx
	goto T
S:
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	*(*int32)(unsafe.Add(b, uint32(y+bt<<2))) = Y
	a4 = 1
	Y = Y - a4
	au = au + a4
	goto R
r:
	m.StepsLeft = a - 1
	A = Fn4609(m, u&-8+24)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(A))) = 94489280513
	a7 = A + 16
	if u != 0 {
		goto V
	}
W:
	a9 = a7
	ba = u
	bb = A
	goto u
h:
	m.StepsLeft = a
	return
V:
	base.MemoryCopy(m, a7, e, u)
	goto W
s:
	base.MemoryCopy(m, a8, Z, B)
	goto t
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, bh, g, bi, av, bj, Y, bk, bl, aw, bm, bn, Z, bo, ax, ay int32
	var bp, bq, br, C, az, w, o, f, d, c, p, D, bs, E, aa, F int32
	var bt, G, ab, H, bu, aA, I, ac, J, bv, aB, i, j, x, aC, bw int32
	var K, ad, bx, aD, aE, aF, aG, ae, aH, af, q, r, L, aI, by, aJ int32
	var aK, aL, ag, aM, aN, aO, aP, bz, e, s, h, N, bA, aQ, O, ah int32
	var P, bB, aR, Q, ai, R, bC, aj, S, ak, T, bD, aS, aT, k, l int32
	var y, aU, bE, U, al, bF, aV, aW, aX, aY, am, aZ, an, t, u, V int32
	var a0, bG, a1, a2, v, bH, ao, ap, aq, a3, a4, a5, ar, a6, as, bI int32
	var z, W, X, at, bJ, a7, a8, n, A, bK, bL, bM, bN, a9, B, ba int32
	var bb, bc, bd, be, bf, bg, bO int32
	au = 0
	bh = m.G0
	g = bh - 16
	m.G0 = g
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bi != 2 {
		goto p
	}
	Y = l0 + 48
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bk == 6 {
		goto q
	}
	aw = 1
	m.StepsLeft = a - 1
	bm = Fn2829(m, Y, g+12, aw)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto f
	}
	if bm == 0 {
		bb = Y
		bc = aw
		goto i
	}
r:
	Z = l0 - -64
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bo == 6 {
		goto s
	}
	ay = 2
	m.StepsLeft = a - 1
	bp = Fn2829(m, Z, g+8, ay)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	if bp == 0 {
		bb = Z
		bc = ay
		goto i
	}
	br = *(*int32)(unsafe.Add(b, uint32(g)+8))
	C = br
t:
	az = 16
	w = C + az
	o = *(*int32)(unsafe.Add(b, uint32(g)+12))
	f = o + az
	d = *(*int32)(unsafe.Add(b, uint32(o)+12))
	c = *(*int32)(unsafe.Add(b, uint32(C)+12))
	switch c {
	case 0:
		B = f
		goto a
	case 1:
		goto u
	default:
	}
	if uint32(d) < uint32(c) {
		goto g
	}
	ag = f + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(c)) == 0 {
		goto v
	}
	bI = m.G0
	z = bI - 1024
	m.G0 = z
	if uint32(ag-f) <= uint32(c-1) {
		goto h
	}
	W = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == 1024 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(W+z))) = c + 1
	W = W + 4
	goto w
j:
	m.G0 = g + 16
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn2807(m, bg, bf, 0, bd, be)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto f
	}
	goto j
p:
	av = 2
	m.StepsLeft = a - 1
	Fn2806(m, av, av)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj == 0 {
		bd = 0
		be = au
		bf = au
		bg = 1
		goto k
	}
f:
	m.StepsLeft = a
	return
i:
	bd = 4
	be = bb
	bf = bc
	bg = 9
	goto k
q:
	bl = *(*int32)(unsafe.Add(b, uint32(Y)))
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = bl
	goto r
s:
	ax = *(*int32)(unsafe.Add(b, uint32(Z)))
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = ax
	C = ax
	goto t
a:
	if B != 0 {
		goto y
	}
	ba = 2
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ba
	goto j
u:
	p = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	D = 0
	if base.B2i32(f&3 == D)|base.B2i32(d == D) == D {
		goto A
	}
	i = f
	j = d
	x = base.B2i32(d != D)
d:
	if x == 0 {
		goto l
	}
	aC = p & 255
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aC == bw)|base.B2i32(uint32(j) < 4) == 0 {
		goto B
	}
	aH = i
	af = j
C:
	if af == 0 {
		goto l
	}
	q = aH
	r = af
b:
	L = q
	aI = r
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if p&255 == by {
		goto E
	}
	aJ = 1
	aK = aI - aJ
	if aK != 0 {
		L = L + aJ
		aI = aK
		goto D
	}
l:
	aL = 0
F:
	B = aL
	goto a
A:
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bs == p&255 {
		goto G
	}
	E = d - 1
	aa = 0
	F = o + 17
	if base.B2i32(F&3 == aa)|base.B2i32(E == aa) != 0 {
		i = F
		j = E
		x = base.B2i32(E != aa)
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bt == p&255 {
		q = F
		r = E
		goto b
	}
	G = d - 2
	ab = 0
	H = o + 18
	if base.B2i32(H&3 == ab)|base.B2i32(G == ab) != 0 {
		i = H
		j = G
		x = base.B2i32(G != ab)
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bu == p&255 {
		q = H
		r = G
		goto b
	}
	aA = 3
	I = d - aA
	ac = 0
	J = o + 19
	if base.B2i32(J&aA == ac)|base.B2i32(I == ac) != 0 {
		i = J
		j = I
		x = base.B2i32(I != ac)
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bv == p&255 {
		q = J
		r = I
		goto b
	}
	aB = d - 4
	i = o + 20
	j = aB
	x = base.B2i32(aB != 0)
	goto d
G:
	q = f
	r = d
	goto b
B:
	K = i
	ad = j
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = *(*int32)(unsafe.Add(b, uint32(K)))
	aD = bx ^ aC*16843009
	aE = -2139062144
	if (16843008-aD|aD)&aE != aE {
		q = K
		r = ad
		goto b
	}
	aF = 4
	aG = K + aF
	ae = ad - aF
	if 3 < uint32(ae) {
		K = aG
		ad = ae
		goto H
	}
	aH = aG
	af = ae
	goto C
E:
	aL = L
	goto F
g:
	B = 0
	goto a
v:
	aM = c - 2
	aN = ag - c
	aO = 1
	aP = c - aO
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(w+aP))))
	e = f
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aN) < uint32(e) {
		goto g
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	h = aN + aO - e
	N = 0
	if base.B2i32(e&3 == N)|base.B2i32(h == N) == N {
		goto J
	}
	k = e
	l = h
	y = base.B2i32(h != N)
e:
	if y == 0 {
		goto m
	}
	aU = s & 255
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(aU == bE)|base.B2i32(uint32(l) < 4) == 0 {
		goto K
	}
	aZ = k
	an = l
L:
	if an == 0 {
		goto m
	}
	t = aZ
	u = an
c:
	V = t
	a0 = u
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if s&255 == bG {
		goto N
	}
	a1 = 1
	a2 = a0 - a1
	if a2 != 0 {
		V = V + a1
		a0 = a2
		goto M
	}
m:
	v = 0
O:
	if v == 0 {
		goto g
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(v+aP))))
	if bH == bz {
		goto P
	}
Q:
	e = v + 1
	goto I
J:
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bA == s&255 {
		goto R
	}
	aQ = 1
	O = h - aQ
	ah = 0
	P = e + aQ
	if base.B2i32(P&3 == ah)|base.B2i32(O == ah) != 0 {
		k = P
		l = O
		y = base.B2i32(O != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bB == s&255 {
		t = P
		u = O
		goto c
	}
	aR = 2
	Q = h - aR
	ai = 0
	R = e + aR
	if base.B2i32(R&3 == ai)|base.B2i32(Q == ai) != 0 {
		k = R
		l = Q
		y = base.B2i32(Q != ai)
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bC == s&255 {
		t = R
		u = Q
		goto c
	}
	aj = 3
	S = h - aj
	ak = 0
	T = e + aj
	if base.B2i32(T&aj == ak)|base.B2i32(S == ak) != 0 {
		k = T
		l = S
		y = base.B2i32(S != ak)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bD == s&255 {
		t = T
		u = S
		goto c
	}
	aS = 4
	aT = h - aS
	k = e + aS
	l = aT
	y = base.B2i32(aT != 0)
	goto e
R:
	t = e
	u = h
	goto c
K:
	U = k
	al = l
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = *(*int32)(unsafe.Add(b, uint32(U)))
	aV = bF ^ aU*16843009
	aW = -2139062144
	if (16843008-aV|aV)&aW != aW {
		t = U
		u = al
		goto c
	}
	aX = 4
	aY = U + aX
	am = al - aX
	if 3 < uint32(am) {
		U = aY
		al = am
		goto S
	}
	aZ = aY
	an = am
	goto L
N:
	v = V
	goto O
P:
	ao = 0
	if aM == ao {
		as = ao
		goto n
	}
	ap = C + 17
	aq = v + 1
	a3 = aM
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if a4 == a5 {
		goto U
	}
	as = a4 - a5
n:
	if as == 0 {
		B = v
		goto a
	}
	goto Q
U:
	ar = 1
	a6 = a3 - ar
	if a6 != 0 {
		ap = ap + ar
		aq = aq + ar
		a3 = a6
		goto T
	}
	as = ao
	goto n
V:
	B = a9
	goto a
o:
	m.G0 = z + 1024
	goto V
h:
	a9 = 0
	goto o
x:
	X = c
	at = w
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X != 0 {
		goto X
	}
	a8 = ag - c
	n = f
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a8) < uint32(n) {
		goto h
	}
	A = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == A {
		a9 = n
		goto o
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(w+A))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(n+A))))
	if bK == bL {
		A = A + 1
		goto Z
	}
	if n == a8 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	bN = *(*int32)(unsafe.Add(b, uint32(z+bM<<2)))
	n = n + bN
	goto Y
X:
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	*(*int32)(unsafe.Add(b, uint32(z+bJ<<2))) = X
	a7 = 1
	X = X - a7
	at = at + a7
	goto W
y:
	ba = 3
	goto z
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, e, N, h, O, P, Q, u, R, v, w, f, S, T, U int32
	var i, d, V, j, W, X, Y, x, y, z, Z, aa, ab, k, g, l int32
	var A, ac, B, n, o, p, C, D, E, q, F, r, G, H, I, ad int32
	var s, J, K, ae, t, af int32
	L = m.G0
	b = L - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N != 6 {
		goto e
	}
	v = l1
	w = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	i = v
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if V == 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if j&65280 != 0 {
		goto i
	}
	x = j
j:
	if x&255 == 6 {
		goto k
	}
	z = b + 16
	m.StepsLeft = c - 1
	Z = Fn2830(m, z, b+8, 2)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = z
	g = ab
b:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(l) <= uint32(ac) {
		goto m
	}
	H = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	s = k
o:
	if i != b+32 {
		t = s
		goto p
	}
	J = i
	K = s
q:
	m.StepsLeft = c - 1
	Fn4337(m, J)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = K
p:
	if b+16 == t {
		goto r
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
s:
	f = b + 32
	m.StepsLeft = c - 1
	S = Fn2830(m, f, b+12, 1)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		i = f
		goto g
	}
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, f)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	J = f
	K = l2
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	if h&65280 != 0 {
		goto t
	}
	u = h
u:
	if u&255 != 6 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = b + 32
	w = R
	goto f
t:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	u = Q
	goto u
a:
	m.StepsLeft = c
	return
l:
	I = b + 16
	m.StepsLeft = c - 1
	Fn2808(m, 2, 4, I)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = I
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = l2
	g = d
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	x = Y
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	k = b + 16
	g = y
	goto b
m:
	B = 16
	n = 0
	if l == n {
		r = n
		goto d
	}
	o = A + B
	p = g + B
	C = l
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D == E {
		goto w
	}
	r = D - E
d:
	if r != 0 {
		goto x
	}
	G = 3
y:
	H = G
	goto n
w:
	q = 1
	F = C - q
	if F != 0 {
		o = o + q
		p = p + q
		C = F
		goto v
	}
	r = n
	goto d
x:
	G = 2
	goto y
r:
	m.StepsLeft = c - 1
	Fn4337(m, t)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, h, z, A, B, p, C, q, r, f, D, E, F int32
	var i, G, j, H, k, I, J, s, d, K, L, N, l, O, n, P int32
	var t, Q, R, S, u, T, U, V, W, g, v, w, X, o, Y int32
	x = m.G0
	b = x - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y != 6 {
		goto f
	}
	q = l1
	r = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = q
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		l = l2
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if j&65280 != 0 {
		goto i
	}
	s = j
j:
	d = b + 16
	if s&255 == 6 {
		l = d
		goto b
	}
	m.StepsLeft = c - 1
	K = Fn2830(m, d, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		n = d
		goto c
	}
	m.StepsLeft = c - 1
	Fn2808(m, 2, 4, d)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = d
d:
	if i != b+32 {
		o = g
		goto k
	}
	v = i
	w = g
l:
	m.StepsLeft = c - 1
	Fn4337(m, v)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = w
k:
	if b+16 == o {
		goto m
	}
e:
	m.G0 = b + 48
	m.StepsLeft = c
	return
n:
	f = b + 32
	m.StepsLeft = c - 1
	D = Fn2830(m, f, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		i = f
		goto h
	}
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = f
	w = l2
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if h&65280 != 0 {
		goto o
	}
	p = h
p:
	if p&255 != 6 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = b + 32
	r = C
	goto g
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	p = B
	goto p
a:
	m.StepsLeft = c
	return
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if P == 4 {
		goto q
	}
	m.StepsLeft = c - 1
	Q = Fn2823(m, l3, b+4, 3)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn1198(m, l0, T, U, u)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = n
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	n = l
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	s = J
	goto j
r:
	m.StepsLeft = c - 1
	Fn2808(m, 3, 0, l3)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = n
	goto d
q:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = t
	goto s
m:
	m.StepsLeft = c - 1
	Fn4337(m, o)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, l, G, n, H, o, j, I, p, q, J, K, r, s, t int32
	var u, L, N, k, h, c, O, v, P, Q, i, e, d, f, w, x int32
	var y, z, A, B, C, R, S, D, E int32
	F = m.G0
	g = F - 16
	m.G0 = g
	l = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != l {
		goto e
	}
	j = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto f
	}
	q = 1
	m.StepsLeft = b - 1
	J = Fn2829(m, j, g+12, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto g
	}
	r = q
	s = 9
	t = j
	u = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	c = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = c + 16
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(v+h))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = c + 16
	e = Q
	d = i
	f = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i+R != d {
		goto m
	}
n:
	goto i
g:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = N
	goto b
e:
	n = 1
	m.StepsLeft = b - 1
	Fn2806(m, n, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		o = 0
		r = o
		s = l
		t = 0
		u = o
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	k = p
	goto b
j:
	base.MemoryCopy(m, v, k+16, h)
	goto k
d:
	e = D
	d = d + 1
	f = E
	goto c
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 92 {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
		C = 1
		D = e - C
		E = f + C
		goto d
	}
	x = 1
	y = f + x
	if e == x {
		e = 0
		f = y
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 48 {
		goto o
	}
	A = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	B = 2
	D = e - B
	E = f + B
	goto d
o:
	A = z
	goto p
m:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - i
	goto n
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, B, f, C, D, E, F, G, c, h, i, k, q, H, I, J int32
	var r, s, j, t, l, u, K, n, v, L, w, N, e, x, O, P int32
	var Q, R, y, S, z, A, T, U, V, W, o, X, Y, p, g, Z int32
	var aa, ab int32
	_, _ = T, V
	d = 0
	B = m.G0
	f = B - 16
	m.G0 = f
	if base.B2i32(l2 == d)|base.B2i32(l3 == d) == d {
		goto e
	}
	if l5 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	X = Fn1239(m, l2, l1, l4, l3, l6, l0, l8)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = X
g:
	if l7 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l7)))
	Z = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if Z != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4338(m, g+8)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = p
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2809(m, 2, 8472578, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	D = Fn4430(m)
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
	c = G
	h = d
	i = d
	k = F
	q = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		p = i
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l5)+8)))
	if H&4 != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+20))
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = J
	s = h
	j = I
	t = c + 24
k:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l == 0 {
		o = i
		goto d
	}
	if l == 10 {
		goto l
	}
	n = c
	v = l
m:
	if v&255 == 6 {
		goto n
	}
	m.StepsLeft = a - 1
	w = Fn4361(m, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = w
	x = w
o:
	m.StepsLeft = a - 1
	O = Fn1239(m, l2, l1, l4, l3, x, f, l8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	y = R - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	z = O + i
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	V = Fn4464(m, A, r, f)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = z
d:
	c = t
	h = s
	i = o
	k = k - 1
	q = j
	goto i
j:
	r = h
	s = h + 1
	j = q
	t = c + 16
	goto k
l:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(u)+16)))
	n = u + 8
	v = K
	goto m
n:
	L = *(*int32)(unsafe.Add(b, uint32(n)))
	e = 0
	x = L
	goto o
p:
	m.StepsLeft = a - 1
	T = Fn4455(m, A, j, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = z
	goto d
h:
	m.StepsLeft = a - 1
	Fn2897(m, g, p)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, l, w, i, x, n, y, z, A, e, B, C, D, o int32
	var E, F, G, d, f, H, I, J, h, K, L, g, N, p, q, r int32
	var s, O, P, k, Q, j, R, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn1297(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	m.StepsLeft = b - 1
	Fn1289(m, c, l0+48, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1298(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	if B != 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	j = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R&64 != 0 {
		goto i
	}
	t = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	l = 1
	m.StepsLeft = b - 1
	Fn2806(m, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	if e == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F)+16)) = uint8(G)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(H) <= uint32(f) {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, d, f&-8+24)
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
k:
	j = d
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn4609(m, f&-8+24)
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
	if r != 0 {
		goto n
	}
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		k = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P - 1
	k = g
	goto e
l:
	q = f
	goto m
n:
	s = 16
	base.MemoryCopy(m, g+s, d+s, r)
	goto o
i:
	t = 6
	goto j
}
func Fn1358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var aN, aO, bQ, bR, cQ, cR, cS, cT, cU, cV, cW, cX, cY, V, W, X int64
	var Y, Z, aa, ab, ac, s, aP, t, aQ, u, aR, ad, aS, h, aT, aU int64
	var aV, aW, aX, i, aY, cZ, c0, bS, c1, c2, aZ, a0, c, bT, bU, bV int64
	var bW, bX, bY, bZ, c3, b0, b1, b2, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, ae, af, ag, ah, ai, aj, ak, al, v, a1, w, a2, x, a3, am int64
	var a4, j, a5, a6, a7, a8, a9, k, ba, dd, de, b3, df, dg, bb, bc int64
	var d, b4, b5, b6, b7, b8, b9, ca, cb, cc, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, an, ao, ap, aq, ar, as, at, au, y, bd, z, be, A int64
	var bf, av, bg, l, bh, bi, bj, bk, bl, n, bm, dq, dr, cd, ds, dt int64
	var bn, bo, e, ce, cf, cg, ch, ci, cj, ck, cl, cm, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, aw, ax, ay, az, aA, aB, aC, aD, B, bp, C int64
	var bq, D, br, aE, bs, o, bt, bu, bv, bw, bx, p, by, dD, dE, cn int64
	var dF, dG, bz, bA, f, co, cp, cq, cr, cs, ct, cu int64
	var aF, bB, cv, q, cw, dH, E, cx, bC, F, cy, aG, G, bD, H, cz int32
	var cA, r, g, cB, aH, bE, cC, dI, I, cD, bF, J, cE, aI, K, bG int32
	var L, cF, cG, bH, dJ, N, cH, bI, O, cI, aJ, P, bJ, Q, cJ, cK int32
	var bK, cL, aK, bL, cM, bM, dK, R, cN, bN, S, cO, aL, T, bO, U int32
	var cP, aM, bP int32
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	if base.B2i32(aN == 0) == 0 {
		goto d
	}
	r = l0
	g = l1
e:
	if 128 <= uint32(g) {
		goto f
	}
	cK = r
	bK = g
g:
	if bK != 0 {
		cL = cK
		aK = bK
		goto a
	}
h:
	m.StepsLeft = b
	return
d:
	aF = l2 + 88
	bB = base.I32_wrap_i64(aN)
	cv = 256 - bB
	if uint32(cv) < uint32(l1) {
		goto i
	}
	q = l1
j:
	if q != 0 {
		goto k
	}
l:
	aO = aN + base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = aO
	if uint64(aO) < 129 {
		goto b
	}
	cw = base.I32_wrap_i64(aO) & -128
	dH = m.G0
	E = dH - 640
	m.G0 = E
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	bR = bQ + base.I64_extend_i32_u(cw)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = bR
	if uint64(bR) < uint64(bQ) {
		goto m
	}
n:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	cx = aF
	V = cR
	W = cS
	X = cT
	Y = cU
	Z = cV
	aa = cW
	ab = cX
	ac = cY
	bC = int32(uint32(cw) >> 3)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	m.G0 = E + 640
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	b0 = c3 & 127
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = b0
	cA = base.I32_wrap_i64(b0)
	if cA == 0 {
		goto b
	}
	base.MemoryCopy(m, aF, aF+(q+bB)&-128, cA)
b:
	r = l0 + q
	g = l1 - q
	goto e
i:
	q = cv
	goto j
k:
	base.MemoryCopy(m, aF+bB, l0, q)
	goto l
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = cQ + 1
	goto n
p:
	F = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = cx + F
	if F != 128 {
		c = *(*int64)(unsafe.Add(a, uint32(cy)))
		bT = 56
		bU = 65280
		bV = 40
		bW = 16711680
		bX = 24
		bY = 4278190080
		bZ = 8
		*(*int64)(unsafe.Add(a, uint32(F+E))) = c<<(uint(bT)%64) | c&bU<<(uint(bV)%64) | (c&bW<<(uint(bX)%64) | c&bY<<(uint(bZ)%64)) | (int64(uint64(c)>>(uint(bZ)%64))&bY | int64(uint64(c)>>(uint(bX)%64))&bW | (int64(uint64(c)>>(uint(bV)%64))&bU | int64(uint64(c)>>(uint(bT)%64))))
		F = F + 8
		goto q
	}
	aG = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 512 {
		H = aG + E
		c1 = *(*int64)(unsafe.Add(a, uint32(H)))
		c2 = *(*int64)(unsafe.Add(a, uint32(H+72)))
		aZ = *(*int64)(unsafe.Add(a, uint32(H+112)))
		cz = 8
		a0 = *(*int64)(unsafe.Add(a, uint32(H+cz)))
		*(*int64)(unsafe.Add(a, uint32(H+128))) = c1 + (c2 + (base.I64_rotl(aZ, int64(45)) ^ base.I64_rotl(aZ, int64(3)) ^ int64(uint64(aZ)>>6))) + (base.I64_rotl(a0, int64(63)) ^ base.I64_rotl(a0, int64(56)) ^ int64(uint64(a0)>>7))
		aG = aG + cz
		goto r
	}
	bD = 0
	aP = aa
	aQ = ab
	aR = W
	aS = X
	aT = Y
	aV = V
	aX = Z
	aY = ac
	G = bD
	s = aP
	t = aQ
	u = aR
	ad = aS
	h = aT
	aU = aV
	aW = aX
	i = aY
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 640 {
		cx = cy
		V = V + aU
		W = u + W
		X = ad + X
		Y = Y + h
		Z = Z + aW
		aa = s + aa
		ab = t + ab
		ac = ac + i
		bC = bC - 16
		goto o
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(G+E)))
	c0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
	bS = cZ + (c0 + ((u^ad)&h ^ u + aU + (base.I64_rotl(h, int64(50)) ^ base.I64_rotl(h, int64(46)) ^ base.I64_rotl(h, int64(23)))))
	bD = G + 8
	aP = t
	aQ = i
	aR = ad
	aS = h
	aT = bS + aW
	aV = u
	aX = s
	aY = base.I64_rotl(i, int64(36)) ^ base.I64_rotl(i, int64(30)) ^ base.I64_rotl(i, int64(25)) + (s&t ^ i&(s^t)) + bS
	G = bD
	s = aP
	t = aQ
	u = aR
	ad = aS
	h = aT
	aU = aV
	aW = aX
	i = aY
	goto s
a:
	bL = l2 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if aK != 0 {
		goto t
	}
u:
	bM = aK + cM
	if uint32(bM) < 128 {
		bP = bM
		goto c
	}
	dK = m.G0
	R = dK - 640
	m.G0 = R
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	cm = cl + base.I64_extend_i32_u(int32(128))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = cm
	if uint64(cm) < uint64(cl) {
		goto v
	}
w:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cN = bL
	aw = dv
	ax = dw
	ay = dx
	az = dy
	aA = dz
	aB = dA
	aC = dB
	aD = dC
	bN = 16
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l2))) = aD
	m.G0 = R + 640
	aM = bM - 128
	if aM == 0 {
		bP = aM
		goto c
	}
	base.MemoryCopy(m, bL, l2+216, aM)
	bP = aM
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = base.I64_extend_i32_u(bP)
	goto h
z:
	cL = aH
	aK = g - (g-1)&-128
	goto a
f:
	if r&7 != 0 {
		goto A
	}
	bH = g & -128
	dJ = m.G0
	N = dJ - 640
	m.G0 = N
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	cc = cb + base.I64_extend_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = cc
	if uint64(cc) < uint64(cb) {
		goto B
	}
C:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cH = r
	an = di
	ao = dj
	ap = dk
	aq = dl
	ar = dm
	as = dn
	at = do
	au = dp
	bI = int32(uint32(bH) >> 3)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	m.G0 = N + 640
	cK = r + bH
	bK = g & 127
	goto g
A:
	cB = l2 + 88
	aH = r
	bE = g
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) < 129 {
		goto z
	}
	cC = 128
	base.MemoryCopy(m, cB, aH, cC)
	dI = m.G0
	I = dI - 640
	m.G0 = I
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	b2 = b1 + base.I64_extend_i32_u(cC)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = b2
	if uint64(b2) < uint64(b1) {
		goto G
	}
H:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = cB
	ae = c5
	af = c6
	ag = c7
	ah = c8
	ai = c9
	aj = da
	ak = db
	al = dc
	bF = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = I + 640
	cG = 128
	aH = aH + cG
	bE = bE - cG
	goto F
G:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c4 + 1
	goto H
J:
	J = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD + J
	if J != 128 {
		d = *(*int64)(unsafe.Add(a, uint32(cE)))
		b4 = 56
		b5 = 65280
		b6 = 40
		b7 = 16711680
		b8 = 24
		b9 = 4278190080
		ca = 8
		*(*int64)(unsafe.Add(a, uint32(J+I))) = d<<(uint(b4)%64) | d&b5<<(uint(b6)%64) | (d&b7<<(uint(b8)%64) | d&b9<<(uint(ca)%64)) | (int64(uint64(d)>>(uint(ca)%64))&b9 | int64(uint64(d)>>(uint(b8)%64))&b7 | (int64(uint64(d)>>(uint(b6)%64))&b5 | int64(uint64(d)>>(uint(b4)%64))))
		J = J + 8
		goto K
	}
	aI = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 512 {
		L = aI + I
		df = *(*int64)(unsafe.Add(a, uint32(L)))
		dg = *(*int64)(unsafe.Add(a, uint32(L+72)))
		bb = *(*int64)(unsafe.Add(a, uint32(L+112)))
		cF = 8
		bc = *(*int64)(unsafe.Add(a, uint32(L+cF)))
		*(*int64)(unsafe.Add(a, uint32(L+128))) = df + (dg + (base.I64_rotl(bb, int64(45)) ^ base.I64_rotl(bb, int64(3)) ^ int64(uint64(bb)>>6))) + (base.I64_rotl(bc, int64(63)) ^ base.I64_rotl(bc, int64(56)) ^ int64(uint64(bc)>>7))
		aI = aI + cF
		goto L
	}
	bG = 0
	a1 = aj
	a2 = ak
	a3 = af
	a4 = ag
	a5 = ah
	a7 = ae
	a9 = ai
	ba = al
	K = bG
	v = a1
	w = a2
	x = a3
	am = a4
	j = a5
	a6 = a7
	a8 = a9
	k = ba
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 640 {
		cD = cE
		ae = ae + a6
		af = x + af
		ag = am + ag
		ah = ah + j
		ai = ai + a8
		aj = v + aj
		ak = w + ak
		al = al + k
		bF = bF - 16
		goto I
	}
	dd = *(*int64)(unsafe.Add(a, uint32(K+I)))
	de = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	b3 = dd + (de + ((x^am)&j ^ x + a6 + (base.I64_rotl(j, int64(50)) ^ base.I64_rotl(j, int64(46)) ^ base.I64_rotl(j, int64(23)))))
	bG = K + 8
	a1 = w
	a2 = k
	a3 = am
	a4 = j
	a5 = b3 + a8
	a7 = x
	a9 = v
	ba = base.I64_rotl(k, int64(36)) ^ base.I64_rotl(k, int64(30)) ^ base.I64_rotl(k, int64(25)) + (v&w ^ k&(v^w)) + b3
	K = bG
	v = a1
	w = a2
	x = a3
	am = a4
	j = a5
	a6 = a7
	a8 = a9
	k = ba
	goto M
B:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = dh + 1
	goto C
E:
	O = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH + O
	if O != 128 {
		e = *(*int64)(unsafe.Add(a, uint32(cI)))
		ce = 56
		cf = 65280
		cg = 40
		ch = 16711680
		ci = 24
		cj = 4278190080
		ck = 8
		*(*int64)(unsafe.Add(a, uint32(O+N))) = e<<(uint(ce)%64) | e&cf<<(uint(cg)%64) | (e&ch<<(uint(ci)%64) | e&cj<<(uint(ck)%64)) | (int64(uint64(e)>>(uint(ck)%64))&cj | int64(uint64(e)>>(uint(ci)%64))&ch | (int64(uint64(e)>>(uint(cg)%64))&cf | int64(uint64(e)>>(uint(ce)%64))))
		O = O + 8
		goto N
	}
	aJ = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 512 {
		Q = aJ + N
		ds = *(*int64)(unsafe.Add(a, uint32(Q)))
		dt = *(*int64)(unsafe.Add(a, uint32(Q+72)))
		bn = *(*int64)(unsafe.Add(a, uint32(Q+112)))
		cJ = 8
		bo = *(*int64)(unsafe.Add(a, uint32(Q+cJ)))
		*(*int64)(unsafe.Add(a, uint32(Q+128))) = ds + (dt + (base.I64_rotl(bn, int64(45)) ^ base.I64_rotl(bn, int64(3)) ^ int64(uint64(bn)>>6))) + (base.I64_rotl(bo, int64(63)) ^ base.I64_rotl(bo, int64(56)) ^ int64(uint64(bo)>>7))
		aJ = aJ + cJ
		goto O
	}
	bJ = 0
	bd = as
	be = at
	bf = ao
	bg = ap
	bh = aq
	bj = an
	bl = ar
	bm = au
	P = bJ
	y = bd
	z = be
	A = bf
	av = bg
	l = bh
	bi = bj
	bk = bl
	n = bm
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 640 {
		cH = cI
		an = an + bi
		ao = A + ao
		ap = av + ap
		aq = aq + l
		ar = ar + bk
		as = y + as
		at = z + at
		au = au + n
		bI = bI - 16
		goto D
	}
	dq = *(*int64)(unsafe.Add(a, uint32(P+N)))
	dr = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	cd = dq + (dr + ((A^av)&l ^ A + bi + (base.I64_rotl(l, int64(50)) ^ base.I64_rotl(l, int64(46)) ^ base.I64_rotl(l, int64(23)))))
	bJ = P + 8
	bd = z
	be = n
	bf = av
	bg = l
	bh = cd + bk
	bj = A
	bl = y
	bm = base.I64_rotl(n, int64(36)) ^ base.I64_rotl(n, int64(30)) ^ base.I64_rotl(n, int64(25)) + (y&z ^ n&(y^z)) + cd
	P = bJ
	y = bd
	z = be
	A = bf
	av = bg
	l = bh
	bi = bj
	bk = bl
	n = bm
	goto P
t:
	base.MemoryCopy(m, bL+cM, cL, aK)
	goto u
v:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = du + 1
	goto w
y:
	S = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = cN + S
	if S != 128 {
		f = *(*int64)(unsafe.Add(a, uint32(cO)))
		co = 56
		cp = 65280
		cq = 40
		cr = 16711680
		cs = 24
		ct = 4278190080
		cu = 8
		*(*int64)(unsafe.Add(a, uint32(S+R))) = f<<(uint(co)%64) | f&cp<<(uint(cq)%64) | (f&cr<<(uint(cs)%64) | f&ct<<(uint(cu)%64)) | (int64(uint64(f)>>(uint(cu)%64))&ct | int64(uint64(f)>>(uint(cs)%64))&cr | (int64(uint64(f)>>(uint(cq)%64))&cp | int64(uint64(f)>>(uint(co)%64))))
		S = S + 8
		goto Q
	}
	aL = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 512 {
		U = aL + R
		dF = *(*int64)(unsafe.Add(a, uint32(U)))
		dG = *(*int64)(unsafe.Add(a, uint32(U+72)))
		bz = *(*int64)(unsafe.Add(a, uint32(U+112)))
		cP = 8
		bA = *(*int64)(unsafe.Add(a, uint32(U+cP)))
		*(*int64)(unsafe.Add(a, uint32(U+128))) = dF + (dG + (base.I64_rotl(bz, int64(45)) ^ base.I64_rotl(bz, int64(3)) ^ int64(uint64(bz)>>6))) + (base.I64_rotl(bA, int64(63)) ^ base.I64_rotl(bA, int64(56)) ^ int64(uint64(bA)>>7))
		aL = aL + cP
		goto R
	}
	bO = 0
	bp = aB
	bq = aC
	br = ax
	bs = ay
	bt = az
	bv = aw
	bx = aA
	by = aD
	T = bO
	B = bp
	C = bq
	D = br
	aE = bs
	o = bt
	bu = bv
	bw = bx
	p = by
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 640 {
		cN = cO
		aw = aw + bu
		ax = D + ax
		ay = aE + ay
		az = az + o
		aA = aA + bw
		aB = B + aB
		aC = C + aC
		aD = aD + p
		bN = bN - 16
		goto x
	}
	dD = *(*int64)(unsafe.Add(a, uint32(T+R)))
	dE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	cn = dD + (dE + ((D^aE)&o ^ D + bu + (base.I64_rotl(o, int64(50)) ^ base.I64_rotl(o, int64(46)) ^ base.I64_rotl(o, int64(23)))))
	bO = T + 8
	bp = C
	bq = p
	br = aE
	bs = o
	bt = cn + bw
	bv = D
	bx = B
	by = base.I64_rotl(p, int64(36)) ^ base.I64_rotl(p, int64(30)) ^ base.I64_rotl(p, int64(25)) + (B&C ^ p&(B^C)) + cn
	T = bO
	B = bp
	C = bq
	D = br
	aE = bs
	o = bt
	bu = bv
	bw = bx
	p = by
	goto S
}
func Fn1366(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, c, C, j, D, f, E, k, F, G, l, g, H, I, n int32
	var o, J, K, p, q, r, s, t, u, L, v, w, x, y, z, e int32
	var N, h, O, P, Q, d, R, S, T, U, V, W, A int32
	i = 0
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 2 {
		goto d
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	F = Fn2829(m, f, c, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		p = f
		q = k
		goto f
	}
	l = c
g:
	g = l0 - -64
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto h
	}
	n = 2
	o = c + 124
	m.StepsLeft = b - 1
	J = Fn2829(m, g, o, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		v = o
		goto c
	}
	p = g
	q = n
f:
	r = 4
	s = p
	t = q
	u = 9
i:
	m.StepsLeft = b - 1
	Fn2807(m, u, t, 0, r, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(w)
	base.MemoryFill(m, c|1, int32(36), int32(122))
	z = 123
	if uint32(z) <= uint32(y) {
		goto j
	}
	e = y
k:
	if e != 0 {
		goto l
	}
m:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(N)
	m.StepsLeft = b - 1
	h = Fn1365(m, H+16, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W&64 != 0 {
		goto o
	}
	A = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto b
d:
	j = 2
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		r = 0
		s = i
		t = i
		u = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	l = f
	goto g
h:
	v = g
	goto c
j:
	e = z
	goto k
l:
	base.MemoryCopy(m, c, x+16, e)
	goto m
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	d = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if base.B2i32(Q != 42)|base.B2i32(P != 48) != 0 {
		U = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(U)
		V = 12330
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(V)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		goto b
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(S)
	T = 12586
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
o:
	A = 6
	goto p
}
func Fn1380(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, l, w, j, x, y, n, z, A, d, B, o, C, p int32
	var D, E, F, k, q, G, e, f, g, h, H, I, r, J, K, s int32
	var L, N, O, P, t, Q, R, u, S int32
	i = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto h
	}
	j = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto i
	}
	n = 1
	m.StepsLeft = b - 1
	z = Fn2829(m, j, c+12, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	e = 4
	f = j
	g = n
	h = 9
c:
	m.StepsLeft = b - 1
	Fn2807(m, h, g, 0, e, f)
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
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	s = Fn1378(m, J, K, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	t = m.T0[P].(func(*base.Module, int32, int32) int32)(m, O, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I
	goto f
h:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 0
		f = i
		g = i
		h = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	d = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch B - 1 {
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
	D = Fn2831(m, d, c+8, c+4, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	e = 29
	f = d
	g = p
	h = 9
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	goto e
d:
	if l == 2 {
		r = 0
		goto f
	}
	q = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 7 {
		goto l
	}
	e = 6
	f = q
	g = 3
	h = 9
	goto c
g:
	k = 0
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	k = 1
	goto d
n:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	k = o
	goto d
j:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8461700, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R != 0 {
		goto b
	}
	u = 0
	m.StepsLeft = b - 1
	Fn4551(m, u, 8450682, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, u, d, g, J, K, h, L, e, v, f, i, N, O, P int32
	var Q, w, R, x, S, T, U, V, j, y, z, W, k, X, Y, Z int32
	var aa, ab, ac, ad, l, A, B, ae, n, af, ag, ah, ai, o, C, aj int32
	var D, ak, al, am, an, p, E, F, ao, q, ap, aq, ar, as, at, au int32
	var av, r, G, H, aw, s, ax, ay, az, aA, t int32
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	c = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == I {
		goto m
	}
	C = l0 + 55 + c<<1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if l1 != aj {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if l1 != ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if al != 0 {
		goto n
	}
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	p = l0 + 120
	E = an + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E - 1
	if F == 0 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p + 12
	if ao != D {
		p = q
		E = F
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(q-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto c
	}
h:
	t = 0
i:
	m.StepsLeft = b
	return t
m:
	u = 1
	if l2 == 3 {
		t = u
		goto i
	}
	d = l0 + 23
	g = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(J) <= uint32(g) {
		t = u
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K == l1 {
		goto q
	}
r:
	d = d + 2
	g = g + 1
	goto p
q:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	e = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == L {
		goto t
	}
	w = l0 + 55 + e<<1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if h != R {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if h != S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		goto u
	}
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	j = l0 + 120
	y = V + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y - 1
	if z == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = j + 12
	if W != x {
		j = k
		y = z
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(k-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(k-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto d
	}
j:
	o = 0
k:
	if o == 0 {
		goto h
	}
	goto r
t:
	v = 1
	if l2+1 == 3 {
		o = v
		goto k
	}
	f = l0 + 23
	i = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(N) <= uint32(i) {
		o = v
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if O == h {
		goto y
	}
z:
	f = f + 2
	i = i + 1
	goto x
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	m.StepsLeft = b - 1
	Q = Fn1386(m, l0, P, l2+2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto j
	}
	goto z
b:
	e = e + 1
	goto s
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	l = l0 + 217
	A = ad + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = l + 3
	if ae != x {
		l = n
		A = B
		goto A
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai != 0 {
		goto j
	}
	goto b
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		goto b
	}
	goto d
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto f
	}
	goto v
a:
	c = c + 1
	goto l
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	r = l0 + 217
	G = av + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G - 1
	if H == 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = r + 3
	if aw != D {
		r = s
		G = H
		goto B
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aA != 0 {
		goto h
	}
	goto a
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au != 0 {
		goto a
	}
	goto c
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != 0 {
		goto e
	}
	goto g
	goto g
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, i, p, q, r, s, t, u, v, j, f, k, w, d, g int32
	var l, x, n, o, y, z, A, B, h, D, E, F, G, H, e int32
	C = m.G0
	c = C - 8208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	if l1&1 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l2)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	if l1&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
c:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(l2)+12)) = l1 & -257
	p = 4096
	m.StepsLeft = a - 1
	q = Fn6130(m, l0, i, p)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto d
	}
	r = p
e:
	if r == 4096 {
		e = -3
		goto a
	}
	s = -1
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 2147483646 < uint32(t) {
		e = s
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = 2147483646
	if base.B2i32(uint32(v) < uint32(u))|base.B2i32(uint32(v-t) <= uint32(u)) != 0 {
		e = s
		goto a
	}
	if l1&4096 != 0 {
		goto f
	}
	d = l0
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = c + 16 + g
	if 8189 < uint32(g) {
		h = l
		goto b
	}
	x = d + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if n != 92 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if o != 0 {
		goto i
	}
	y = x
j:
	if o != 0 {
		goto k
	}
	z = 92
l:
	A = y
	B = z | 16384
m:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(B)
	d = A
	g = g + 2
	goto g
a:
	m.G0 = c + 8208
	m.StepsLeft = a
	return e
d:
	r = q - l0
	goto e
b:
	D = 0
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(D)
	if l1&128 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	G = Fn1407(m, c+16, l2, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto o
	}
	e = G
	goto a
f:
	j = l0
	f = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c + 16 + f
	if 8189 < uint32(f) {
		h = k
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w == 0 {
		h = k
		goto b
	}
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(w)
	j = j + 1
	f = f + 2
	goto p
h:
	if n == 0 {
		h = l
		goto b
	}
	A = x
	B = n
	goto m
i:
	y = d + 2
	goto j
k:
	z = o
	goto l
n:
	m.StepsLeft = a - 1
	E = Fn1406(m, c+16, l2, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		e = E
		goto a
	}
o:
	m.StepsLeft = a
	return 0
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, q, I, J, K, i, L, j, N, r, k, O, l, e, s int32
	var t, u, v, n, w, x, y, o, z, A, P, g, f, h, Q, B int32
	var R, C, d, S, T, U, V, W, X, Y, Z, aa, D, ab, ac, ad int32
	var ae, af, E, ag, F, p, ah, G int32
	H = m.G0
	c = H - 96
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1459(m, q, l4, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J == 0 {
		goto f
	}
	if l1&3 == 0 {
		e = l1
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 0 {
		goto g
	}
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
b:
	s = e - 5
	t = e - 4
h:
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
		goto h
	}
	y = v
	o = n
i:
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
		goto i
	}
	g = A
c:
	f = g - l1
j:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	B = h + 16
	if f != 0 {
		goto k
	}
l:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(R)
	C = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn4587(m)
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
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	V = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	X = Fn4113(m, W, d, c+80, 3, c+32)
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
	D = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if X == -1 {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if F&254 != 2 {
		p = 0
		goto e
	}
	p = base.B2i32(F == 3)
e:
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = p
n:
	m.G0 = c + 96
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
f:
	G = 0
	goto n
g:
	f = 0
	goto j
k:
	base.MemoryCopy(m, B, l1, f)
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 16
	E = 0
	m.StepsLeft = b - 1
	Fn5906(m, E, 2, 8568418, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = E
	goto e
}
func Fn1499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, v, I, J, w, n, x, y, K, L, z, N, O, P, Q, R int32
	var S, aw, e, ax, o, ay, p, az, q, aA, A, g, T, U, V, W int32
	var B, X, Y, Z, C, aa, ab, aB, j, h, k, aC, ac, aD, f, ad int32
	var c, aE, aF, aG, aH, aI, aJ, D, r, aK, aL, aM, aN, aO, ae, aP int32
	var af, aQ, ag, ah, aR, ai, d, aS, s, aT, t, aU, aj, u, aV, E int32
	var i, ak, al, am, an, F, ao, ap, aq, G, ar, as, aW, l, H, aX int32
	var aY, aZ, a0, a1, a2, at, a3, a4, a5, au int32
	av = m.G0
	v = av - 16
	m.G0 = v
	I = 8556304
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if J == 0 {
		goto h
	}
	w = l1 + 1
	n = I
	x = 6
	y = J
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(x == K)|(base.B2i32(y != L)|base.B2i32(L == K)) != 0 {
		P = n
		Q = y
		goto j
	}
	z = 1
	N = n + z
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if O != 0 {
		w = w + z
		n = N
		x = x - z
		y = O
		goto i
	}
	P = N
	Q = 0
j:
	R = P
	S = Q
k:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if S-aw != 0 {
		f = l1
		goto f
	}
	e = l1 + 7
	if l4 == 0 {
		f = e
		goto f
	}
	if e&3 == 0 {
		g = e
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ax == 0 {
		goto l
	}
	o = l1 + 8
	if o&3 == 0 {
		g = o
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ay == 0 {
		j = o
		goto c
	}
	p = l1 + 9
	if p&3 == 0 {
		g = p
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if az == 0 {
		j = p
		goto c
	}
	q = l1 + 10
	if q&3 == 0 {
		g = q
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aA == 0 {
		j = q
		goto c
	}
	A = l1 + 11
	if A&3 != 0 {
		j = A
		goto c
	}
	g = A
b:
	T = g - 5
	U = g - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 4
	W = T + V
	B = U + V
	X = *(*int32)(unsafe.Add(b, uint32(B)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = B
		goto m
	}
	Z = W
	C = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 1
	ab = Z + aa
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aB != 0 {
		Z = ab
		C = C + aa
		goto n
	}
	j = ab
c:
	h = j - e
o:
	m.StepsLeft = a - 1
	k = Fn4609(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	ac = k + 16
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l4))) = k
	aD = 0
	*(*uint8)(unsafe.Add(b, uint32(h+ac))) = uint8(aD)
	f = e
f:
	ad = 0
	m.StepsLeft = a - 1
	c = Fn4618(m, 1, 84)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	aG = Fn1405(m, f, aF&-1073741825, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch aG + 3 {
	case 0, 3:
		goto r
	default:
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	au = ad
s:
	m.G0 = v + 16
	m.StepsLeft = a
	return au
h:
	R = I
	S = 0
	goto k
l:
	h = 0
	goto o
a:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, ac, e, h)
	goto q
r:
	if l3&1024 != 0 {
		goto g
	}
	aJ = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+80)) = uint8(aJ)
	D = 0
	r = ad
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(aK) <= uint32(r) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(b, uint32(aL+D)))
	m.StepsLeft = a - 1
	aN = Fn2285(m, aM, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto u
	}
v:
	D = D + 4
	r = r + 1
	goto t
g:
	m.StepsLeft = a - 1
	aR = Fn6144(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ai = Fn6132(m, f, 47, aR+1)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		goto w
	}
	d = f
x:
	if d&3 == 0 {
		i = d
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aS == 0 {
		goto y
	}
	s = d + 1
	if s&3 == 0 {
		i = s
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aT == 0 {
		l = s
		goto e
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aU == 0 {
		l = t
		goto e
	}
	aj = 3
	u = d + aj
	if u&aj == 0 {
		i = u
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aV == 0 {
		l = u
		goto e
	}
	E = d + 4
	if E&3 != 0 {
		l = E
		goto e
	}
	i = E
d:
	ak = i - 5
	al = i - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 4
	an = ak + am
	F = al + am
	ao = *(*int32)(unsafe.Add(b, uint32(F)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = F
		goto z
	}
	aq = an
	G = F
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = aq + ar
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aW != 0 {
		aq = as
		G = G + ar
		goto A
	}
	l = as
e:
	H = l - d
B:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = H
	m.StepsLeft = a - 1
	aX = Fn4620(m, d, H)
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
	if a0 != 0 {
		goto C
	}
	at = f
D:
	m.StepsLeft = a - 1
	Fn1496(m, c, at, 1, v+12)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a4 = Fn2377(m, 9205972, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	au = a4
	goto s
u:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if ae == 0 {
		goto E
	}
	ag = ae
F:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = ah + 1
	*(*int32)(unsafe.Add(b, uint32(ag+ah<<2))) = r
	goto v
E:
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	af = Fn4613(m, aP, 4, 0)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = af
	ag = af
	goto F
w:
	d = ai + 1
	goto x
y:
	H = 0
	goto B
C:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)))
	at = a2
	goto D
}
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, e, f, p, q, r, s, t, g, u, h, v, i, w, j int32
	var x, y, z, A, B, k, C, l, D, E, F, n, d int32
	c = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	if base.B2i32(l0 == c)|base.B2i32(base.B2i32(l1 == c) == base.B2i32(l2 != c)) != 0 {
		d = 2
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if p == f {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	if q == 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	if s == 0 {
		g = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	g = base.B2i32(t != 0)
b:
	if g != 1 {
		goto g
	}
	if l1 == 0 {
		goto e
	}
	if base.B2i32(l1 == 0)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		i = c
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto h
	default:
		i = c
	}
d:
	if i != 0 {
		goto e
	}
	d = 1
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
g:
	d = 10
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, 9206484, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l1 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn1514(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		goto l
	}
	n = 3
m:
	d = n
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch v - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto p
	default:
		i = c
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
	A = Fn1522(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 1 {
		goto q
	}
	k = 0
r:
	d = k
	goto a
q:
	k = 3
	goto r
j:
	m.StepsLeft = b - 1
	l = Fn1533(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if l != 0 {
		d = l
		goto a
	}
	goto k
l:
	n = 0
	goto m
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, C, D, E, F, G, H, I, J, K, p, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, q, Z, aa, ab, ac, r, ad int32
	var ae, af, f, s, d, g, ag, h, ah, ai, i, j, k, aj, t, u int32
	var ak, al, am, an, v, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var e, l, aK, w, x, n, aL, y, o, z, A int64
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	E = Fn1870(m, C, D, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn1870(m, 8550484, 1, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if I != 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+64)))
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if uint32(an) < 2 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ao != 47 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(v)+1)))
	if ap != 47 {
		goto c
	}
	m.StepsLeft = a - 1
	aq = Fn1870(m, 8558060, 2, l2)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
c:
	as = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	at = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	au = Fn1870(m, as, at, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if aw != 0 {
		goto g
	}
d:
	if l3 != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	if aD == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aE = Fn1870(m, 8564989, 1, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	aH = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	aI = Fn1870(m, aG, aH, l2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
	}
b:
	m.G0 = c + 128
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	J = Fn1870(m, 8556313, 2, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if p == 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	O = Fn1870(m, N, p, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if Q != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	X = Fn1870(m, 8534202, 1, l2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
l:
	q = l1 + 12
	if l0 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ab = Fn1860(m, q, l2)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = ab
n:
	if r != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+50)))
	if ad != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	ae = Fn1870(m, 8550484, 1, l2)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	e = int64(*(*uint16)(unsafe.Add(b, uint32(l1)+48)))
	f = 128
	if base.B2i32(e == 0) == 0 {
		goto o
	}
	ag = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ag)
	u = 1
p:
	m.StepsLeft = a - 1
	ak = Fn1870(m, c, u, l2)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if L == 0 {
		goto l
	}
	goto i
j:
	m.StepsLeft = a - 1
	R = Fn1870(m, 8550484, 1, l2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	U = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	m.StepsLeft = a - 1
	V = Fn1870(m, T, U, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	goto k
m:
	m.StepsLeft = a - 1
	Z = Fn1859(m, l0, q, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = Z
	goto n
e:
	if e < 0 {
		goto q
	}
r:
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(ai)
	if uint32(f) < uint32(d) {
		goto s
	}
	i = d
t:
	o = y
	j = s - i
	k = c + i - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		u = h
		goto p
	}
	z = 10
	A = base.I64_div_u_s(o, z)
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(o-A*z))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(aj)
	t = 1
	o = A
	j = j + t
	k = k - t
	goto u
v:
	w = e >> 63
	x = e ^ w - w
	if uint32(d) <= uint32(f) {
		goto w
	}
	n = x
	g = f
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == g {
		goto y
	}
	aL = base.I64_div_u_s(n, int64(10))
	n = aL
	g = g + 1
	goto x
o:
	s = base.I32_wrap_i64(int64(uint64(e) >> 63))
	l = e
	d = s
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto v
	}
	aK = base.I64_div_s(l, int64(10))
	l = aK
	d = d + 1
	goto z
w:
	y = x
	h = d
	goto e
y:
	y = n
	h = f
	goto e
q:
	ah = 45
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ah)
	goto r
s:
	i = f
	goto t
g:
	m.StepsLeft = a - 1
	ax = Fn1870(m, 8534644, 1, l2)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	aB = Fn1870(m, az, aA, l2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, am, d, F, G, an, n, ao, H, I, ap, aq, ar, c, J, as int32
	var o, at, p, au, q, av, r, aw, x, e, K, L, N, O, y, P int32
	var Q, R, z, S, T, ax, g, U, s, V, f, W, t, ay, X, Y int32
	var A, B, Z, aa, az, aA, ab, u, ac, v, ad, aB, C, ae, af, aC int32
	var ag, aD, ah, ai, aj, aE, h, i, j, k, l, aF, ak, al, D, E int32
	var aG int32
	w = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto j
	}
	n = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto k
	}
	I = 1
	m.StepsLeft = b - 1
	ap = Fn2829(m, n, d+12, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if ap == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ar
m:
	if c == 0 {
		goto g
	}
	J = 16
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c + J
	if o&3 == 0 {
		e = o
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 0 {
		goto n
	}
	p = c + 17
	if p&3 == 0 {
		e = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		g = p
		goto b
	}
	q = c + 18
	if q&3 == 0 {
		e = q
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == 0 {
		g = q
		goto b
	}
	r = c + 19
	if r&3 == 0 {
		e = r
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw == 0 {
		g = r
		goto b
	}
	x = c + 20
	if x&3 != 0 {
		g = x
		goto b
	}
	e = x
a:
	K = e - 5
	L = e - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	y = L + N
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = y
		goto o
	}
	R = O
	z = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax != 0 {
		R = T
		z = z + S
		goto p
	}
	g = T
b:
	U = g - o
q:
	if as == U {
		goto g
	}
	h = 0
	i = 9
	j = 1
	k = J
	l = n
c:
	m.StepsLeft = b - 1
	Fn2807(m, i, j, h, k, l)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn1903(m, l0, l1, D, E, l2, l2, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	goto r
h:
	D = ak
	E = al - 8
	goto e
j:
	G = 1
	m.StepsLeft = b - 1
	Fn2806(m, G, 2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		h = 0
		i = G
		j = w
		k = w
		l = w
		goto c
	}
d:
	m.StepsLeft = b
	return
k:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	c = H
	goto m
l:
	h = 0
	i = 9
	j = I
	k = 16
	l = n
	goto c
g:
	if F != 1 {
		goto s
	}
	af = c
t:
	D = af
	E = 0
	goto e
n:
	U = 0
	goto q
i:
	if ag&255 == 1 {
		goto u
	}
	ah = 0
	ai = 2
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	if aj == ah {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = aE + 16
	i = 4
	j = ai
	k = 0
	l = s
	goto c
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ag = aC
	goto i
s:
	s = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 8 {
		ag = V
		goto i
	}
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f != 0 {
		goto x
	}
	C = c
y:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae != 0 {
		ak = C
		al = ae
		goto h
	}
	af = C
	goto t
x:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if t == f {
		ak = c
		al = W
		goto h
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ay&1 != 0 {
		goto z
	}
	ab = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(u == f)
	if u == f {
		v = ac
		goto f
	}
	if u != 0 {
		ab = u
		goto A
	}
	v = ac
f:
	ad = v
B:
	if ad == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = aB
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if X == 0 {
		goto C
	}
	Y = X + 1
	A = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = Y - 1
	Z = 0
	aa = base.B2i32(B != Z)
	if B == Z {
		v = aa
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+284))
	aA = *(*int32)(unsafe.Add(a, uint32(az+A)))
	if aA != f {
		Y = B
		A = A + 4
		goto D
	}
	v = aa
	goto f
C:
	ad = 0
	goto B
u:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = aD
	E = 0
	goto e
v:
	h = ah
	i = 9
	j = ai
	k = 19
	l = s
	goto c
}
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, am, d, y, F, an, o, ao, G, H, ap, aq, ar, c, I, as int32
	var p, at, q, au, r, av, s, aw, z, e, J, K, L, N, A, O int32
	var P, Q, B, R, S, ax, g, T, U, t, V, C, f, u, ay, W int32
	var X, D, E, Y, Z, az, aA, aa, v, ab, w, ac, aB, aC, ad, ae int32
	var af, ag, aD, h, i, j, k, l, aE, n, ah, aF, ai, aj, ak, al int32
	var aG int32
	x = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-4) <= 4294967292 {
		goto i
	}
	o = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto j
	}
	H = 1
	m.StepsLeft = b - 1
	ap = Fn2829(m, o, d+12, H)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	if ap == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ar
l:
	if c == 0 {
		goto g
	}
	I = 16
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = c + I
	if p&3 == 0 {
		e = p
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at == 0 {
		goto m
	}
	q = c + 17
	if q&3 == 0 {
		e = q
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 0 {
		g = q
		goto b
	}
	r = c + 18
	if r&3 == 0 {
		e = r
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 0 {
		g = r
		goto b
	}
	s = c + 19
	if s&3 == 0 {
		e = s
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 0 {
		g = s
		goto b
	}
	z = c + 20
	if z&3 != 0 {
		g = z
		goto b
	}
	e = z
a:
	J = e - 5
	K = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	N = J + L
	A = K + L
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = A
		goto n
	}
	Q = N
	B = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = Q + R
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ax != 0 {
		Q = S
		B = B + R
		goto o
	}
	g = S
b:
	T = g - p
p:
	if as == T {
		goto g
	}
	h = 0
	i = 9
	j = 1
	k = I
	l = o
c:
	m.StepsLeft = b - 1
	Fn2807(m, i, j, h, k, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn1903(m, l0, l1, aj, ak, l2, l2, al)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	goto q
d:
	if n != 0 {
		goto r
	}
	ah = 0
s:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 3 {
		goto t
	}
	ai = 0
u:
	aj = aF
	ak = ah
	al = ai
	goto h
i:
	F = 1
	m.StepsLeft = b - 1
	Fn2806(m, F, 3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		h = 0
		i = F
		j = x
		k = x
		l = x
		goto c
	}
e:
	m.StepsLeft = b
	return
j:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	c = G
	goto l
k:
	h = 0
	i = 9
	j = H
	k = 16
	l = o
	goto c
g:
	if y == 1 {
		goto v
	}
	t = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 8 {
		goto w
	}
	ad = V
x:
	if ad == 1 {
		n = 0
		goto d
	}
	ae = 0
	af = 2
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	if ag == ae {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = aD + 16
	i = 4
	j = af
	k = 0
	l = t
	goto c
m:
	T = 0
	goto p
v:
	U = 0
	aj = c
	ak = U
	al = U
	goto h
w:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	if f == 0 {
		n = C
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if u == f {
		n = C
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ay&1 != 0 {
		goto z
	}
	aa = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(v == f)
	if v == f {
		w = ab
		goto f
	}
	if v != 0 {
		aa = v
		goto A
	}
	w = ab
f:
	ac = w
B:
	if ac != 0 {
		goto C
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ad = aC
	goto x
z:
	W = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if W == 0 {
		goto D
	}
	X = W + 1
	D = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = X - 1
	Y = 0
	Z = base.B2i32(E != Y)
	if E == Y {
		w = Z
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+284))
	aA = *(*int32)(unsafe.Add(a, uint32(az+D)))
	if aA != f {
		X = E
		D = D + 4
		goto E
	}
	w = Z
	goto f
D:
	ac = 0
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aB
	goto d
y:
	h = ae
	i = 9
	j = af
	k = 19
	l = t
	goto c
r:
	ah = n - 8
	goto s
t:
	ai = l0 + 80
	goto u
}
func Fn1919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Y, d, v, Z, w, aa, k, x, y, ab, ac, ad, ae, l, c int32
	var af, g, ag, h, ah, i, ai, j, aj, n, e, z, A, B, C, o int32
	var D, E, F, p, G, H, ak, f, I, J, K, L, N, O, al, am int32
	var P, Q, R, an, ao, q, ap, S, T, aq, U, ar, as, V, W, at int32
	var au, av, r, X, s, t, aw, ax int32
	u = 0
	Y = m.G0
	d = Y - 32
	m.G0 = d
	v = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != v {
		goto g
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	l = ae
i:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	c = l
j:
	if c == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = c + 16
	if g&3 == 0 {
		e = g
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ag == 0 {
		goto l
	}
	h = c + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ah == 0 {
		f = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == 0 {
		f = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj == 0 {
		f = j
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
b:
	z = e - 5
	A = e - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto m
	}
	F = C
	p = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ak != 0 {
		F = H
		p = p + G
		goto n
	}
	f = H
c:
	I = f - g
o:
	if af == I {
		goto p
	}
	J = 1
q:
	K = 9
	L = k
	N = J
	O = 17
r:
	m.StepsLeft = b - 1
	Fn2807(m, K, N, 0, O, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	q = m.T0[ao].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	S = *(*int32)(unsafe.Add(a, uint32(q-4)))
	T = d + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aq == 1 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	W = V + 16
	at = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	au = Fn1536(m, S, W, W+at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = au
t:
	X = 11247104
	switch r {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if r == 12 {
		s = X
		t = 8398828
		goto f
	}
	s = 11247100
	t = 8448939
f:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn2776(m, aw, t, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto w
	}
	P = 262
x:
	Q = P
	goto e
k:
	Q = 1
	goto e
g:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		K = v
		L = u
		N = u
		O = 0
		goto r
	}
a:
	m.StepsLeft = b
	return
h:
	y = 1
	if x == y {
		l = 0
		goto i
	}
	m.StepsLeft = b - 1
	ab = Fn2829(m, k, d+28, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		J = y
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = ad
	goto j
l:
	I = 0
	goto o
w:
	P = 6
	goto x
s:
	U = 0
	m.StepsLeft = b - 1
	ar = Fn1536(m, S, U, U)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	r = ar
	goto t
v:
	s = X
	t = 8506871
	goto f
}
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, W, X, v, Y, j, Z, w, x, g, y, aa, ab int32
	var c, h, e, ac, ad, ae, af, ag, ah, ai, aj, f, z, ak, k, A int32
	var al, B, l, am, n, C, an, D, o, ao, p, E, ap, F, G, aq int32
	var H, I, J, ar, i, q, as, at, r, s, K, L, N, t, O, P int32
	var Q, R, au, av, S, aw, ax, ay, u, az int32
	var aA int64
	_ = ax
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	Fn4337(m, 11247760)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	m.StepsLeft = b - 1
	V = Fn1966(m, l0, l1, l2, l3, l5, 20, 1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[55])) = Y
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[56])) = j
	if v&65280 != 0 {
		goto k
	}
l:
	w = 11252760
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = -1
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		u = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != 0 {
		goto n
	}
o:
	w = g + 32
	goto m
a:
	m.StepsLeft = b
	return 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return V
k:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	goto l
c:
	if u != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if ab&16 == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	ax = Fn4460(m, aw, 8443680, 20, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
r:
	u = 0
	goto c
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aa != 1 {
		goto p
	}
	goto o
q:
	c = 8443680
	h = 20
	e = 5381
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(h) {
		goto t
	}
	switch h - 1 {
	case 0:
		goto u
	case 1:
		p = c
		E = e
		goto e
	case 2:
		goto v
	case 3:
		n = c
		C = e
		goto f
	case 4:
		goto w
	case 5:
		k = c
		A = e
		goto g
	case 6:
		goto x
	default:
		H = e
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if J != 0 {
		goto z
	}
A:
	u = x
	goto c
t:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = 33
	z = 8
	c = c + z
	h = h - z
	e = ac + (ad+(ae+(af+(ag+(ah+(ai+(aj+e*f)*f)*f)*f)*f)*f)*f)*f
	goto s
h:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	H = aq + F*33
	goto y
e:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	F = ap + E*33
	G = p + 1
	goto h
i:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	E = ao + D*33
	goto e
f:
	an = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	D = an + C*33
	o = n + 1
	goto i
j:
	am = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	C = am + B*33
	goto f
g:
	al = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = al + A*33
	l = k + 1
	goto j
x:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	A = ak + e*33
	goto g
u:
	F = e
	G = c
	goto h
v:
	D = e
	o = c
	goto i
w:
	B = e
	l = c
	goto j
z:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+76))
	i = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if as != H|-2147483648 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if at != 20 {
		goto d
	}
	r = q + 16
	s = 8443680
	K = 20
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L == N {
		goto D
	}
	P = L - N
E:
	if P != 0 {
		goto d
	}
	Q = g + i<<2
	R = Q + 48
	m.StepsLeft = b - 1
	Fn4337(m, R)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Q+56))) = av
	*(*int64)(unsafe.Add(a, uint32(R))) = aA
	goto r
d:
	S = i + 4
	if J<<2 != S {
		i = S
		goto B
	}
	goto A
D:
	t = 1
	O = K - t
	if O != 0 {
		r = r + t
		s = s + t
		K = O
		goto C
	}
	P = 0
	goto E
}
func Fn1975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, B, c, C, D, j, E, F, G, H, I, J, r, e, k, s int32
	var f, l, n, o, t, u, K, g, v, L, N, p, O, P, Q, h int32
	var q, w, x, y, R, S, z, A, T, d int32
	var U, V int64
	_, _ = C, G
	i = 0
	B = m.G0
	c = B - 528
	m.G0 = c
	m.StepsLeft = a - 1
	C = Fn2389(m, l0, 8581207, 6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = c + 16
	m.StepsLeft = a - 1
	E = Fn1974(m, l0, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 229 {
		goto e
	}
	h = c + 16 | 5
	q = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h-1))))
	if w != 124 {
		goto g
	}
	x = q + 1
	if x == 3 {
		goto h
	}
	y = x
i:
	h = h + 1
	q = y
	goto f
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
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if T == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = z
	d = A
	goto b
e:
	m.StepsLeft = a - 1
	G = Fn2389(m, l0, 8581214, 6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn1974(m, l0, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 227 {
		d = i
		goto b
	}
	r = j | 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = r + 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if uint32(base.I32_extend8_s(k)-58) < 4294967286 {
		goto k
	}
	s = 0
l:
	if s != 0 {
		r = e
		goto j
	}
	if k == 0 {
		d = i
		goto b
	}
	f = e
	l = i
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != 4 {
		goto n
	}
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(f-1))) = uint8(g)
	*(*uint8)(unsafe.Add(b, uint32(l1)+15)) = uint8(g)
	U = *(*int64)(unsafe.Add(b, uint32(e)+7))
	*(*int64)(unsafe.Add(b, uint32(l1)+7)) = U
	V = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = V
	v = c + 12
	m.StepsLeft = a - 1
	L = Fn6127(m, f, v, 10)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p == 0 {
		d = g
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O != 44 {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn6127(m, p+1, v, 10)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = l1
	A = P + L<<8
	goto d
k:
	s = k
	goto l
n:
	n = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n + 1
	t = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if uint32(t-48) < 10 {
		n = o
		goto o
	}
	if t != 44 {
		goto c
	}
	u = 1
	K = 46
	*(*uint8)(unsafe.Add(b, uint32(o-u))) = uint8(K)
	f = o
	l = l + u
	goto m
h:
	m.StepsLeft = a - 1
	R = Fn6127(m, h, c+12, 10)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = 0
	A = R
	goto d
g:
	if w != 0 {
		y = q
		goto i
	}
	goto c
	goto c
}
func Fn2054(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, c, v, g, w, d, x, h, y, z, i, e, A, B, j int32
	var C, D, k, l, n, o, p, q, E, r, F, s, t, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	f = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	y = Fn2829(m, d, c, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = d
		l = h
		goto f
	}
	i = c
g:
	e = l0 - -64
	A = *(*int32)(unsafe.Add(b, uint32(i)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B == 6 {
		goto h
	}
	j = 2
	m.StepsLeft = a - 1
	C = Fn2829(m, e, c, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		r = c
		goto b
	}
	k = e
	l = j
f:
	n = 9
	o = k
	p = l
	q = 4
i:
	m.StepsLeft = a - 1
	Fn2807(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return
b:
	F = *(*int32)(unsafe.Add(b, uint32(r)))
	base.MemoryFill(m, c, int32(0), int32(48))
	s = 16
	m.StepsLeft = a - 1
	t = Fn6034(m, A+s, F+s, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	H = Fn4430(m)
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
	Fn2849(m, l1, 8515058, 6, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8456137, 6, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8435535, 7, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8394424, 7, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8450925, 6, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8445637, 7, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8394316, 7, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8394308, 7, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8504635, 8, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	g = 2
	m.StepsLeft = a - 1
	Fn2806(m, g, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = 1
		o = f
		p = f
		q = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	i = d
	goto g
h:
	r = e
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
}
func Fn2056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fF, e, bL, fG, bM, fH, bN, aS, fI, bO, fJ, fK, fL, t, fM, af int32
	var fN, ag, fO, ah, fP, ai, fQ, aT, B, bP, bQ, bR, bS, aU, bT, bU int32
	var bV, aV, bW, bX, fR, J, bY, bZ, b0, b1, b2, fS, b3, k, f, l int32
	var fT, r, b4, aW, b5, fU, b6, aj, K, b7, fV, aX, b8, b9, ca, ak int32
	var fW, cb, cc, aY, cd, fX, ce, al, L, cf, fY, aZ, cg, ch, ci, am int32
	var fZ, cj, ck, a0, cl, f0, cm, an, N, cn, f1, a1, co, cp, cq, ao int32
	var f2, cr, cs, a2, ct, f3, cu, ap, O, cv, f4, a3, cw, cx, cy, f5 int32
	var cz, f6, cA, p, v, x, a4, cB, cC, cD, cE, a5, cF, cG, cH, a6 int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aq int32
	var ar, a7, a8, a9, cX, cY, f7, C, D, P, ba, cZ, bb, c0, c1, c2 int32
	var c3, c4, c5, g, f8, c6, f9, c7, ga, c8, gb, c9, gc, da, gd, db int32
	var ge, dc, gf, gg, dd, de, df, n, dg, bc, dh, gh, di, as, Q, dj int32
	var gi, bd, dk, dl, dm, at, gj, dn, do, be, dp, gk, dq, au, R, dr int32
	var gl, bf, ds, dt, du, av, gm, dv, dw, bg, dx, gn, dy, aw, S, dz int32
	var gp, bh, dA, dB, dC, ax, gq, dD, dE, bi, dF, gr, dG, ay, T, dH int32
	var gs, bj, dI, dJ, dK, gt, c, y, gu, h, i, gv, s, dL, bk, dM int32
	var gw, dN, az, U, dO, gx, bl, dP, dQ, dR, aA, gy, dS, dT, bm, dU int32
	var gz, dV, aB, V, dW, gA, bn, dX, dY, dZ, aC, gB, d0, d1, bo, d2 int32
	var gC, d3, aD, W, d4, gD, bp, d5, d6, d7, aE, gE, d8, d9, bq, ea int32
	var gF, eb, aF, X, ec, gG, br, ed, ee, ef, gH, eg, gI, eh, q, w int32
	var z, bs, ei, ej, ek, el, bt, em, en, eo, bu, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aG, aH, bv, bw, bx, eE int32
	var eF, gJ, E, F, Y, by, eG, bz, eH, eI, eJ, eK, eL, eM, j, gK int32
	var eN, gL, eO, gM, eP, gN, eQ, gO, eR, gP, eS, gQ, eT, gR, gS, eU int32
	var eV, eW, o, eX, bA, eY, gT, eZ, aI, Z, e0, gU, bB, e1, e2, e3 int32
	var aJ, gV, e4, e5, bC, e6, gW, e7, aK, aa, e8, gX, bD, e9, fa, fb int32
	var aL, gY, fc, fd, bE, fe, gZ, ff, aM, ab, fg, g0, bF, fh, fi, fj int32
	var aN, g1, fk, fl, bG, fm, g2, fn, aO, ac, fo, g3, bH, fp, fq, fr int32
	var g4, d, A, g5, fs, u, g6, aP, g7, aQ, g8, ft, aR, g9, bI, G int32
	var fu, fv, fw, fx, bJ, fy, fz, fA, bK, fB, fC, ha, ad, H, ae, hb int32
	var fD, hc, fE, hd int32
	var I int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fV, fY, f1, f4, gi, gl, gp, gs, gx, gA, gD, gG, gU, gX, g0, g3
	fF = m.G0
	e = fF - 1088
	m.G0 = e
	bL = 1
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fG != bL {
		goto v
	}
	aS = l0 + 48
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fI == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	fJ = Fn2829(m, aS, e, 1)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto e
	}
	if fJ == 0 {
		goto x
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	t = fL
y:
	if t == 0 {
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	af = t + 16
	if af&3 == 0 {
		B = af
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fN == 0 {
		goto z
	}
	ag = t + 17
	if ag&3 == 0 {
		B = ag
		goto f
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fO == 0 {
		J = ag
		goto g
	}
	ah = t + 18
	if ah&3 == 0 {
		B = ah
		goto f
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if fP == 0 {
		J = ah
		goto g
	}
	ai = t + 19
	if ai&3 == 0 {
		B = ai
		goto f
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if fQ == 0 {
		J = ai
		goto g
	}
	aT = t + 20
	if aT&3 != 0 {
		J = aT
		goto g
	}
	B = aT
f:
	bP = B - 5
	bQ = B - 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 4
	bS = bP + bR
	aU = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = aU
		goto A
	}
	bV = bS
	aV = aU
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = bV + bW
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if fR != 0 {
		bV = bX
		aV = aV + bW
		goto B
	}
	J = bX
g:
	bY = J - af
C:
	if fM == bY {
		goto p
	}
x:
	bZ = 16
	b0 = aS
	b1 = 9
	b2 = 1
D:
	m.StepsLeft = b - 1
	Fn2807(m, b1, b2, 0, bZ, b0)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto e
	}
q:
	m.G0 = e + 1088
	m.StepsLeft = b
	return
p:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+1072)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+1080)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+1040)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+1056)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+1064)) = I
	b3 = 16
	k = t + b3
	f = e + 1040 | 8
	l = 0
	fT = m.G0
	r = fT - b3
	switch int32(1) {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 5
	y = -1
c:
	if y != 0 {
		goto G
	}
	h = e + 1072 | 4
	i = 0
	gv = m.G0
	s = gv - 16
	switch i {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 5
	A = -1
d:
	if A == 0 {
		goto J
	}
	g5 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+1072)) = uint16(g5)
	fs = -4
K:
	if fs != 0 {
		goto L
	}
	u = e
M:
	if u&3 == 0 {
		G = u
		goto h
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if g6 == 0 {
		goto N
	}
	aP = u + 1
	if aP&3 == 0 {
		G = aP
		goto h
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if g7 == 0 {
		ad = aP
		goto i
	}
	aQ = u + 2
	if aQ&3 == 0 {
		G = aQ
		goto h
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if g8 == 0 {
		ad = aQ
		goto i
	}
	ft = 3
	aR = u + ft
	if aR&ft == 0 {
		G = aR
		goto h
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if g9 == 0 {
		ad = aR
		goto i
	}
	bI = u + 4
	if bI&3 != 0 {
		ad = bI
		goto i
	}
	G = bI
h:
	fu = G - 5
	fv = G - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 4
	fx = fu + fw
	bJ = fv + fw
	fy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fz = -2139062144
	if (16843008-fy|fy)&fz == fz {
		fu = fx
		fv = bJ
		goto O
	}
	fA = fx
	bK = bJ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 1
	fC = fA + fB
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ha != 0 {
		fA = fC
		bK = bK + fB
		goto P
	}
	ad = fC
i:
	H = ad - u
Q:
	m.StepsLeft = b - 1
	ae = Fn4609(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	fD = ae + 16
	if H != 0 {
		goto R
	}
S:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(H+fD))) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	goto q
v:
	bM = 1
	m.StepsLeft = b - 1
	Fn2806(m, bM, bM)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH == 0 {
		bN = 0
		bZ = bN
		b0 = 0
		b1 = bL
		b2 = bN
		goto D
	}
e:
	m.StepsLeft = b
	return
w:
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	t = bO
	goto y
z:
	bY = 0
	goto C
J:
	fE = 0
	m.StepsLeft = b - 1
	Fn5906(m, fE, 2, 8415251, fE)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
a:
	y = c
	goto c
F:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cz == 58 {
		goto T
	}
	cA = k
U:
	p = 0
	v = cA
	x = -1
	a4 = cz
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 0
	if base.B2i32(a4&255 == 58)&base.B2i32(x < cB) == cB {
		goto W
	}
	a6 = 1
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<(uint(a6)%32)))) = uint16(cI)
	cJ = v + a6
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cK == cI {
		goto X
	}
	if p != 7 {
		dd = cJ
		de = p
		df = cK
		goto r
	}
Y:
	y = 0
	goto c
E:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	aW = b4 - 48
	if 9 < uint32(aW) {
		c = l
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32(b5-48) {
		goto Z
	}
	if b4 == 48 {
		c = l
		goto a
	}
	fU = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	b6 = 48
	aj = fU - b6
	K = 10
	b7 = aW*K + b5 - b6
	fV = base.B2i32(uint32(aj) < uint32(K))
	if uint32(aj) < uint32(K) {
		goto aa
	}
	aX = b7
ab:
	if 255 < uint32(aX) {
		c = l
		goto a
	}
	if uint32(aj) < uint32(K) {
		goto ac
	}
	b8 = 2
ad:
	b9 = aX
	ca = b8
ae:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b9)
	ak = k + ca
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fW != 46 {
		c = l
		goto a
	}
	cb = ak + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	aY = cc - 48
	if 9 < uint32(aY) {
		c = l
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(ak)+2)))
	if 9 < uint32(cd-48) {
		goto af
	}
	if cc == 48 {
		c = l
		goto a
	}
	fX = int32(*(*int8)(unsafe.Add(a, uint32(ak)+3)))
	ce = 48
	al = fX - ce
	L = 10
	cf = aY*L + cd - ce
	fY = base.B2i32(uint32(al) < uint32(L))
	if uint32(al) < uint32(L) {
		goto ag
	}
	aZ = cf
ah:
	if 255 < uint32(aZ) {
		c = l
		goto a
	}
	if uint32(al) < uint32(L) {
		goto ai
	}
	cg = 2
aj:
	ch = aZ
	ci = cg
ak:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ch)
	am = ci + cb
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fZ != 46 {
		c = l
		goto a
	}
	cj = am + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	a0 = ck - 48
	if 9 < uint32(a0) {
		c = l
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(am)+2)))
	if 9 < uint32(cl-48) {
		goto al
	}
	if ck == 48 {
		c = l
		goto a
	}
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(am)+3)))
	cm = 48
	an = f0 - cm
	N = 10
	cn = a0*N + cl - cm
	f1 = base.B2i32(uint32(an) < uint32(N))
	if uint32(an) < uint32(N) {
		goto am
	}
	a1 = cn
an:
	if 255 < uint32(a1) {
		c = l
		goto a
	}
	if uint32(an) < uint32(N) {
		goto ao
	}
	co = 2
ap:
	cp = a1
	cq = co
aq:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cp)
	ao = cq + cj
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if f2 != 46 {
		c = l
		goto a
	}
	cr = ao + 1
	cs = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	a2 = cs - 48
	if 9 < uint32(a2) {
		c = l
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	if uint32(ct-48) <= 9 {
		goto ar
	}
	cx = 1
	cy = a2
as:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cy)
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cx+cr))))
	y = base.B2i32(f5 == 0)
	goto c
Z:
	b9 = aW
	ca = 1
	goto ae
aa:
	aX = aj + b7*K
	goto ab
ac:
	b8 = 3
	goto ad
af:
	ch = aY
	ci = 1
	goto ak
ag:
	aZ = al + cf*L
	goto ah
ai:
	cg = 3
	goto aj
al:
	cp = a0
	cq = 1
	goto aq
am:
	a1 = an + cn*N
	goto an
ao:
	co = 3
	goto ap
ar:
	if cs == 48 {
		c = l
		goto a
	}
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	cu = 48
	ap = f3 - cu
	O = 10
	cv = a2*O + ct - cu
	f4 = base.B2i32(uint32(ap) < uint32(O))
	if uint32(ap) < uint32(O) {
		goto at
	}
	a3 = cv
au:
	if 255 < uint32(a3) {
		c = l
		goto a
	}
	if uint32(ap) < uint32(O) {
		goto av
	}
	cw = 2
aw:
	cx = cw
	cy = a3
	goto as
at:
	a3 = ap + cv*O
	goto au
av:
	cw = 3
	goto aw
T:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if f6 == 58 {
		cA = t + 17
		goto U
	}
	y = 0
	goto c
ax:
	n = 0
	dg = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bc = dg - 48
	if 9 < uint32(bc) {
		c = n
		goto a
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if 9 < uint32(dh-48) {
		goto ay
	}
	if dg == 48 {
		c = n
		goto a
	}
	gh = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	di = 48
	as = gh - di
	Q = 10
	dj = bc*Q + dh - di
	gi = base.B2i32(uint32(as) < uint32(Q))
	if uint32(as) < uint32(Q) {
		goto az
	}
	bd = dj
aA:
	if 255 < uint32(bd) {
		c = n
		goto a
	}
	if uint32(as) < uint32(Q) {
		goto aB
	}
	dk = 2
aC:
	dl = bd
	dm = dk
aD:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dl)
	at = D + dm
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gj != 46 {
		c = n
		goto a
	}
	dn = at + 1
	do = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	be = do - 48
	if 9 < uint32(be) {
		c = n
		goto a
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(at)+2)))
	if 9 < uint32(dp-48) {
		goto aE
	}
	if do == 48 {
		c = n
		goto a
	}
	gk = int32(*(*int8)(unsafe.Add(a, uint32(at)+3)))
	dq = 48
	au = gk - dq
	R = 10
	dr = be*R + dp - dq
	gl = base.B2i32(uint32(au) < uint32(R))
	if uint32(au) < uint32(R) {
		goto aF
	}
	bf = dr
aG:
	if 255 < uint32(bf) {
		c = n
		goto a
	}
	if uint32(au) < uint32(R) {
		goto aH
	}
	ds = 2
aI:
	dt = bf
	du = ds
aJ:
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(dt)
	av = du + dn
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gm != 46 {
		c = n
		goto a
	}
	dv = av + 1
	dw = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	bg = dw - 48
	if 9 < uint32(bg) {
		c = n
		goto a
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(av)+2)))
	if 9 < uint32(dx-48) {
		goto aK
	}
	if dw == 48 {
		c = n
		goto a
	}
	gn = int32(*(*int8)(unsafe.Add(a, uint32(av)+3)))
	dy = 48
	aw = gn - dy
	S = 10
	dz = bg*S + dx - dy
	gp = base.B2i32(uint32(aw) < uint32(S))
	if uint32(aw) < uint32(S) {
		goto aL
	}
	bh = dz
aM:
	if 255 < uint32(bh) {
		c = n
		goto a
	}
	if uint32(aw) < uint32(S) {
		goto aN
	}
	dA = 2
aO:
	dB = bh
	dC = dA
aP:
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(dB)
	ax = dC + dv
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if gq != 46 {
		c = n
		goto a
	}
	dD = ax + 1
	dE = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	bi = dE - 48
	if 9 < uint32(bi) {
		c = n
		goto a
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(ax)+2)))
	if uint32(dF-48) <= 9 {
		goto aQ
	}
	dJ = 1
	dK = bi
aR:
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(dK)
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+dD))))
	c = base.B2i32(gt == 0)
	goto a
r:
	p = p + 1
	v = dd
	x = de
	a4 = df
	goto V
aS:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	dd = a7 + 1
	de = x
	df = gg
	goto r
l:
	if P < 0 {
		goto m
	}
	cZ = 1
	bb = r + P<<(uint(cZ)%32)
	c0 = (C-P)<<(uint(cZ)%32) + 2
	if c0 != 0 {
		goto aT
	}
aU:
	if 6 < C {
		goto m
	}
	c1 = 1
	c2 = 7 - C
	if c2 <= c1 {
		goto aV
	}
	c3 = c2
aW:
	c4 = c3 << 1
	if c4 == 0 {
		goto m
	}
	base.MemoryFill(m, bb, int32(0), c4)
m:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	g = 8
	f8 = c5<<(uint(g)%32) | int32(uint32(c5)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(f8)
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	f9 = c6<<(uint(g)%32) | int32(uint32(c6)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(f9)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	ga = c7<<(uint(g)%32) | int32(uint32(c7)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ga)
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	gb = c8<<(uint(g)%32) | int32(uint32(c8)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gb)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	gc = c9<<(uint(g)%32) | int32(uint32(c9)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(gc)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	gd = da<<(uint(g)%32) | int32(uint32(da)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(gd)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	ge = db<<(uint(g)%32) | int32(uint32(db)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ge)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	gf = dc<<(uint(g)%32) | int32(uint32(dc)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(gf)
	if ba == 0 {
		goto ax
	}
	y = 1
	goto c
j:
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<1))) = uint16(aq)
	a7 = v + ar
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a8 == 0 {
		goto aX
	}
	a9 = 0
	if p == 7 {
		c = a9
		goto a
	}
	if a8 == 58 {
		goto aS
	}
	if base.B2i32(x < 0)&base.B2i32(uint32(p) <= 5)|base.B2i32(a8 != 46) != 0 {
		c = a9
		goto a
	}
	cX = 1
	cY = p + cX
	f7 = 0
	*(*uint16)(unsafe.Add(a, uint32(r|cY&7<<(uint(cX)%32)))) = uint16(f7)
	C = cY
	D = v
	P = x
	ba = a9
	goto l
s:
	cM = 4
	cN = cL + a5<<(uint(cM)%32)
	cO = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	cP = cO - 48
	if 10 <= uint32(cP) {
		goto aY
	}
	cR = cP
aZ:
	cS = cN<<(uint(cM)%32) + cR
	cT = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	cU = cT - 48
	if 10 <= uint32(cU) {
		goto a0
	}
	cW = cU
a1:
	aq = cS<<4 + cW
	ar = 4
	goto j
a2:
	cL = cH - 87
	goto s
W:
	cC = base.I32_extend8_s(a4)
	cD = cC - 48
	if 10 <= uint32(cD) {
		goto a3
	}
	a5 = cD
a4:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	cG = cF - 48
	if uint32(cG) < 10 {
		cL = cG
		goto s
	}
	cH = cF | 32
	if uint32(cH-97) <= 5 {
		goto a2
	}
	aq = a5
	ar = 1
	goto j
a3:
	cE = cC | 32
	if 5 < uint32(cE-97) {
		goto Y
	}
	a5 = cE - 87
	goto a4
X:
	C = p
	D = cJ
	P = p
	ba = a6
	goto l
a5:
	aq = cS
	ar = 3
	goto j
a6:
	aq = cN
	ar = 2
	goto j
aY:
	cQ = cO | 32
	if 5 < uint32(cQ-97) {
		goto a6
	}
	cR = cQ - 87
	goto aZ
a0:
	cV = cT | 32
	if 5 < uint32(cV-97) {
		goto a5
	}
	cW = cV - 87
	goto a1
aX:
	if base.B2i32(p == 7)|base.B2i32(0 <= x) != 0 {
		C = p
		D = v
		P = x
		ba = 1
		goto l
	}
	y = 0
	goto c
aT:
	base.MemoryCopy(m, bb-C<<1+14, bb, c0)
	goto aU
aV:
	c3 = c1
	goto aW
ay:
	dl = bc
	dm = 1
	goto aD
az:
	bd = as + dj*Q
	goto aA
aB:
	dk = 3
	goto aC
aE:
	dt = be
	du = 1
	goto aJ
aF:
	bf = au + dr*R
	goto aG
aH:
	ds = 3
	goto aI
aK:
	dB = bg
	dC = 1
	goto aP
aL:
	bh = aw + dz*S
	goto aM
aN:
	dA = 3
	goto aO
aQ:
	if dE == 48 {
		c = n
		goto a
	}
	gr = int32(*(*int8)(unsafe.Add(a, uint32(ax)+3)))
	dG = 48
	ay = gr - dG
	T = 10
	dH = bi*T + dF - dG
	gs = base.B2i32(uint32(ay) < uint32(T))
	if uint32(ay) < uint32(T) {
		goto a7
	}
	bj = dH
a8:
	if 255 < uint32(bj) {
		c = n
		goto a
	}
	if uint32(ay) < uint32(T) {
		goto a9
	}
	dI = 2
ba:
	dJ = dI
	dK = bj
	goto aR
a7:
	bj = ay + dH*T
	goto a8
a9:
	dI = 3
	goto ba
G:
	gu = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+1040)) = uint16(gu)
	fs = -4
	goto K
b:
	A = d
	goto d
I:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eg == 58 {
		goto bb
	}
	eh = k
bc:
	q = 0
	w = eh
	z = -1
	bs = eg
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 0
	if base.B2i32(bs&255 == 58)&base.B2i32(z < ei) == ei {
		goto be
	}
	bu = 1
	ep = 0
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<(uint(bu)%32)))) = uint16(ep)
	eq = w + bu
	er = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if er == ep {
		goto bf
	}
	if q != 7 {
		eU = eq
		eV = q
		eW = er
		goto t
	}
bg:
	A = 0
	goto d
H:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	bk = dL - 48
	if 9 < uint32(bk) {
		d = i
		goto b
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32(dM-48) {
		goto bh
	}
	if dL == 48 {
		d = i
		goto b
	}
	gw = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	dN = 48
	az = gw - dN
	U = 10
	dO = bk*U + dM - dN
	gx = base.B2i32(uint32(az) < uint32(U))
	if uint32(az) < uint32(U) {
		goto bi
	}
	bl = dO
bj:
	if 255 < uint32(bl) {
		d = i
		goto b
	}
	if uint32(az) < uint32(U) {
		goto bk
	}
	dP = 2
bl:
	dQ = bl
	dR = dP
bm:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dQ)
	aA = k + dR
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if gy != 46 {
		d = i
		goto b
	}
	dS = aA + 1
	dT = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	bm = dT - 48
	if 9 < uint32(bm) {
		d = i
		goto b
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	if 9 < uint32(dU-48) {
		goto bn
	}
	if dT == 48 {
		d = i
		goto b
	}
	gz = int32(*(*int8)(unsafe.Add(a, uint32(aA)+3)))
	dV = 48
	aB = gz - dV
	V = 10
	dW = bm*V + dU - dV
	gA = base.B2i32(uint32(aB) < uint32(V))
	if uint32(aB) < uint32(V) {
		goto bo
	}
	bn = dW
bp:
	if 255 < uint32(bn) {
		d = i
		goto b
	}
	if uint32(aB) < uint32(V) {
		goto bq
	}
	dX = 2
br:
	dY = bn
	dZ = dX
bs:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dY)
	aC = dZ + dS
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if gB != 46 {
		d = i
		goto b
	}
	d0 = aC + 1
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	bo = d1 - 48
	if 9 < uint32(bo) {
		d = i
		goto b
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(aC)+2)))
	if 9 < uint32(d2-48) {
		goto bt
	}
	if d1 == 48 {
		d = i
		goto b
	}
	gC = int32(*(*int8)(unsafe.Add(a, uint32(aC)+3)))
	d3 = 48
	aD = gC - d3
	W = 10
	d4 = bo*W + d2 - d3
	gD = base.B2i32(uint32(aD) < uint32(W))
	if uint32(aD) < uint32(W) {
		goto bu
	}
	bp = d4
bv:
	if 255 < uint32(bp) {
		d = i
		goto b
	}
	if uint32(aD) < uint32(W) {
		goto bw
	}
	d5 = 2
bx:
	d6 = bp
	d7 = d5
by:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(d6)
	aE = d7 + d0
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if gE != 46 {
		d = i
		goto b
	}
	d8 = aE + 1
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	bq = d9 - 48
	if 9 < uint32(bq) {
		d = i
		goto b
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(aE)+2)))
	if uint32(ea-48) <= 9 {
		goto bz
	}
	ee = 1
	ef = bq
bA:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(ef)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ee+d8))))
	A = base.B2i32(gH == 0)
	goto d
bh:
	dQ = bk
	dR = 1
	goto bm
bi:
	bl = az + dO*U
	goto bj
bk:
	dP = 3
	goto bl
bn:
	dY = bm
	dZ = 1
	goto bs
bo:
	bn = aB + dW*V
	goto bp
bq:
	dX = 3
	goto br
bt:
	d6 = bo
	d7 = 1
	goto by
bu:
	bp = aD + d4*W
	goto bv
bw:
	d5 = 3
	goto bx
bz:
	if d9 == 48 {
		d = i
		goto b
	}
	gF = int32(*(*int8)(unsafe.Add(a, uint32(aE)+3)))
	eb = 48
	aF = gF - eb
	X = 10
	ec = bq*X + ea - eb
	gG = base.B2i32(uint32(aF) < uint32(X))
	if uint32(aF) < uint32(X) {
		goto bB
	}
	br = ec
bC:
	if 255 < uint32(br) {
		d = i
		goto b
	}
	if uint32(aF) < uint32(X) {
		goto bD
	}
	ed = 2
bE:
	ee = ed
	ef = br
	goto bA
bB:
	br = aF + ec*X
	goto bC
bD:
	ed = 3
	goto bE
bb:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gI == 58 {
		eh = t + 17
		goto bc
	}
	A = 0
	goto d
bF:
	o = 0
	eX = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	bA = eX - 48
	if 9 < uint32(bA) {
		d = o
		goto b
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if 9 < uint32(eY-48) {
		goto bG
	}
	if eX == 48 {
		d = o
		goto b
	}
	gT = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	eZ = 48
	aI = gT - eZ
	Z = 10
	e0 = bA*Z + eY - eZ
	gU = base.B2i32(uint32(aI) < uint32(Z))
	if uint32(aI) < uint32(Z) {
		goto bH
	}
	bB = e0
bI:
	if 255 < uint32(bB) {
		d = o
		goto b
	}
	if uint32(aI) < uint32(Z) {
		goto bJ
	}
	e1 = 2
bK:
	e2 = bB
	e3 = e1
bL:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(e2)
	aJ = F + e3
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gV != 46 {
		d = o
		goto b
	}
	e4 = aJ + 1
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(e4))))
	bC = e5 - 48
	if 9 < uint32(bC) {
		d = o
		goto b
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+2)))
	if 9 < uint32(e6-48) {
		goto bM
	}
	if e5 == 48 {
		d = o
		goto b
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+3)))
	e7 = 48
	aK = gW - e7
	aa = 10
	e8 = bC*aa + e6 - e7
	gX = base.B2i32(uint32(aK) < uint32(aa))
	if uint32(aK) < uint32(aa) {
		goto bN
	}
	bD = e8
bO:
	if 255 < uint32(bD) {
		d = o
		goto b
	}
	if uint32(aK) < uint32(aa) {
		goto bP
	}
	e9 = 2
bQ:
	fa = bD
	fb = e9
bR:
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(fa)
	aL = fb + e4
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gY != 46 {
		d = o
		goto b
	}
	fc = aL + 1
	fd = int32(*(*int8)(unsafe.Add(a, uint32(fc))))
	bE = fd - 48
	if 9 < uint32(bE) {
		d = o
		goto b
	}
	fe = int32(*(*int8)(unsafe.Add(a, uint32(aL)+2)))
	if 9 < uint32(fe-48) {
		goto bS
	}
	if fd == 48 {
		d = o
		goto b
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(aL)+3)))
	ff = 48
	aM = gZ - ff
	ab = 10
	fg = bE*ab + fe - ff
	g0 = base.B2i32(uint32(aM) < uint32(ab))
	if uint32(aM) < uint32(ab) {
		goto bT
	}
	bF = fg
bU:
	if 255 < uint32(bF) {
		d = o
		goto b
	}
	if uint32(aM) < uint32(ab) {
		goto bV
	}
	fh = 2
bW:
	fi = bF
	fj = fh
bX:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(fi)
	aN = fj + fc
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if g1 != 46 {
		d = o
		goto b
	}
	fk = aN + 1
	fl = int32(*(*int8)(unsafe.Add(a, uint32(fk))))
	bG = fl - 48
	if 9 < uint32(bG) {
		d = o
		goto b
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aN)+2)))
	if uint32(fm-48) <= 9 {
		goto bY
	}
	fq = 1
	fr = bG
bZ:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(fr)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(fq+fk))))
	d = base.B2i32(g4 == 0)
	goto b
t:
	q = q + 1
	w = eU
	z = eV
	bs = eW
	goto bd
b0:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	eU = bv + 1
	eV = z
	eW = gS
	goto t
n:
	if Y < 0 {
		goto o
	}
	eG = 1
	bz = s + Y<<(uint(eG)%32)
	eH = (E-Y)<<(uint(eG)%32) + 2
	if eH != 0 {
		goto b1
	}
b2:
	if 6 < E {
		goto o
	}
	eI = 1
	eJ = 7 - E
	if eJ <= eI {
		goto b3
	}
	eK = eJ
b4:
	eL = eK << 1
	if eL == 0 {
		goto o
	}
	base.MemoryFill(m, bz, int32(0), eL)
o:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	j = 8
	gK = eM<<(uint(j)%32) | int32(uint32(eM)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(gK)
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	gL = eN<<(uint(j)%32) | int32(uint32(eN)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(gL)
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	gM = eO<<(uint(j)%32) | int32(uint32(eO)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(gM)
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	gN = eP<<(uint(j)%32) | int32(uint32(eP)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(gN)
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	gO = eQ<<(uint(j)%32) | int32(uint32(eQ)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(gO)
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	gP = eR<<(uint(j)%32) | int32(uint32(eR)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(gP)
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	gQ = eS<<(uint(j)%32) | int32(uint32(eS)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(gQ)
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	gR = eT<<(uint(j)%32) | int32(uint32(eT)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(gR)
	if by == 0 {
		goto bF
	}
	A = 1
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<1))) = uint16(aG)
	bv = w + aH
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if bw == 0 {
		goto b5
	}
	bx = 0
	if q == 7 {
		d = bx
		goto b
	}
	if bw == 58 {
		goto b0
	}
	if base.B2i32(z < 0)&base.B2i32(uint32(q) <= 5)|base.B2i32(bw != 46) != 0 {
		d = bx
		goto b
	}
	eE = 1
	eF = q + eE
	gJ = 0
	*(*uint16)(unsafe.Add(a, uint32(s|eF&7<<(uint(eE)%32)))) = uint16(gJ)
	E = eF
	F = w
	Y = z
	by = bx
	goto n
u:
	et = 4
	eu = es + bt<<(uint(et)%32)
	ev = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	ew = ev - 48
	if 10 <= uint32(ew) {
		goto b6
	}
	ey = ew
b7:
	ez = eu<<(uint(et)%32) + ey
	eA = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	eB = eA - 48
	if 10 <= uint32(eB) {
		goto b8
	}
	eD = eB
b9:
	aG = ez<<4 + eD
	aH = 4
	goto k
ca:
	es = eo - 87
	goto u
be:
	ej = base.I32_extend8_s(bs)
	ek = ej - 48
	if 10 <= uint32(ek) {
		goto cb
	}
	bt = ek
cc:
	em = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	en = em - 48
	if uint32(en) < 10 {
		es = en
		goto u
	}
	eo = em | 32
	if uint32(eo-97) <= 5 {
		goto ca
	}
	aG = bt
	aH = 1
	goto k
cb:
	el = ej | 32
	if 5 < uint32(el-97) {
		goto bg
	}
	bt = el - 87
	goto cc
bf:
	E = q
	F = eq
	Y = q
	by = bu
	goto n
cd:
	aG = ez
	aH = 3
	goto k
ce:
	aG = eu
	aH = 2
	goto k
b6:
	ex = ev | 32
	if 5 < uint32(ex-97) {
		goto ce
	}
	ey = ex - 87
	goto b7
b8:
	eC = eA | 32
	if 5 < uint32(eC-97) {
		goto cd
	}
	eD = eC - 87
	goto b9
b5:
	if base.B2i32(q == 7)|base.B2i32(0 <= z) != 0 {
		E = q
		F = w
		Y = z
		by = 1
		goto n
	}
	A = 0
	goto d
b1:
	base.MemoryCopy(m, bz-E<<1+14, bz, eH)
	goto b2
b3:
	eK = eI
	goto b4
bG:
	e2 = bA
	e3 = 1
	goto bL
bH:
	bB = aI + e0*Z
	goto bI
bJ:
	e1 = 3
	goto bK
bM:
	fa = bC
	fb = 1
	goto bR
bN:
	bD = aK + e8*aa
	goto bO
bP:
	e9 = 3
	goto bQ
bS:
	fi = bE
	fj = 1
	goto bX
bT:
	bF = aM + fg*ab
	goto bU
bV:
	fh = 3
	goto bW
bY:
	if fl == 48 {
		d = o
		goto b
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(aN)+3)))
	fn = 48
	aO = g2 - fn
	ac = 10
	fo = bG*ac + fm - fn
	g3 = base.B2i32(uint32(aO) < uint32(ac))
	if uint32(aO) < uint32(ac) {
		goto cf
	}
	bH = fo
cg:
	if 255 < uint32(bH) {
		d = o
		goto b
	}
	if uint32(aO) < uint32(ac) {
		goto ch
	}
	fp = 2
ci:
	fq = fp
	fr = bH
	goto bZ
cf:
	bH = aO + fo*ac
	goto cg
ch:
	fp = 3
	goto ci
L:
	u = k
	goto M
N:
	H = 0
	goto Q
R:
	base.MemoryCopy(m, fD, u, H)
	goto S
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 2 {
	case 0:
		goto f
	case 1:
		k = 1
		goto d
	default:
	}
	l = 1
	n = l0 + 48
	m.StepsLeft = b - 1
	A = Fn2819(m, n, c+47, l)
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
g:
	m.StepsLeft = b - 1
	Fn2807(m, p, q, 0, r, o)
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
	if e != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if G == 1 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aa)
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_convert_i64_s(ab), float64(1e+06))
	m.StepsLeft = b - 1
	W = Fn4528(m, 0, 8498805, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto b
e:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		j = 0
		o = j
		p = i
		q = g
		r = j
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(k)
	goto c
f:
	k = 0
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	E = Fn5983(m, 0, 1000, d+8)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(d)+8))
	u = 1000000000
	v = base.I64_div_u_s(t, u)
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	F = base.I32_div_u_s(base.I32_wrap_i64(t-v*u), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(F)
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_div(base.F64_convert_i64_s(Y), float64(1e+06)), base.F64_convert_i64_s(Z))
	goto b
k:
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	H = Fn670(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn480(m, w, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8515061, 3, base.I32_wrap_i64(w))
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8515048, 4, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = base.I32_div_s(Q, int32(-60))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8400595, 11, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8485739, 7, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn496(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2114(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, f, v, g, h, w, x, d, y, z, A, B, i, j, k int32
	var l, n, o, p, C, c, D, E, F, G, H, I, J, K, L, N int32
	var q, O, P, r, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, s, ad, t, ae int32
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != e {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i != 0 {
		goto g
	}
	j = 9
h:
	if i != 0 {
		goto i
	}
	k = 14
j:
	l = k
	n = j
	o = h
	p = 1
k:
	m.StepsLeft = b - 1
	Fn2807(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	D = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	m.StepsLeft = b - 1
	F = Fn2388(m, c, 11, 0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if N != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if r != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	Fn2854(m, l1, 8483133, 11, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2854(m, l1, 8491970, 4, c+58)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8421822, 12, X-Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if ab != 0 {
		goto r
	}
	s = 1
s:
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8489739, 8, base.B2i32(s == 0))
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if t != 0 {
		goto t
	}
c:
	m.StepsLeft = b
	return
d:
	f = 1
	m.StepsLeft = b - 1
	Fn2806(m, f, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	j = 1
	goto h
i:
	k = 0
	goto j
l:
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8398436, 9, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8507734, 7, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn2387(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8475152, 3, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
	m.StepsLeft = b - 1
	Fn2856(m, l1, 8516325, 12, c+40)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	Fn2854(m, l1, 8483079, 12, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	s = ac & 1
	goto s
t:
	m.StepsLeft = b - 1
	Fn2854(m, l1, 8467930, 3, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, s, c, f, k, t, u, e, l, n, v, g, w, h, x int32
	var y, z, d, i, A, o, B, p, C, q int32
	j = 0
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = s
	f = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		q = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = u
	l = c + 24
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	if n == 10 {
		goto i
	}
	g = c
j:
	if e == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if w != 7 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x&4 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+20))
	z = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = z
	i = y * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2420(m, l0, e+16, o+16, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
d:
	p = 24
	d = d + p
	i = i - p
	goto k
b:
	m.StepsLeft = a
	return q
l:
	m.StepsLeft = a - 1
	Fn4555(m, 8478054, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	q = -1
	goto b
g:
	e = k
	l = c + 16
	goto h
c:
	goto l
a:
	c = l
	f = f - 1
	k = e
	goto f
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	g = v + 8
	goto j
e:
	m.StepsLeft = a
	return 0
}
func Fn2139(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, c, n, C, o, D, E, e, F, G, H, I, p, q, r int32
	var s, f, J, K, L, t, N, O, g, P, u, v, Q, R, S, h int32
	var w, x, T, U, y, z, A, i, j, k, l, V int32
	var W, X int64
	d = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto e
	}
	o = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 9 {
		goto f
	}
g:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto h
	}
	r = 9
i:
	if q != 0 {
		goto j
	}
	s = 14
k:
	i = r
	j = o
	k = p
	l = s
b:
	m.StepsLeft = b - 1
	Fn2807(m, i, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		i = 1
		j = d
		k = d
		l = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto m
	}
	t = 2
	m.StepsLeft = b - 1
	N = Fn2822(m, f, c+28, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		z = f
		A = t
		goto d
	}
n:
	if n != 2 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	X = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
p:
	m.StepsLeft = b - 1
	T = Fn2388(m, J, 4, 0, c+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	y = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto l
f:
	E = *(*int32)(unsafe.Add(a, _consts[58]))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == F {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == H {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
h:
	r = p
	goto i
j:
	s = 0
	goto k
d:
	i = 9
	j = z
	k = A
	l = 0
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	goto n
o:
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto s
	}
	v = 3
	m.StepsLeft = b - 1
	Q = Fn2822(m, g, c+24, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		z = g
		A = v
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = S
t:
	W = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	w = 1000000
	x = base.I32_div_s(h, w)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W + base.I64_extend_i32_s(x)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(h - x*w)
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	h = u
	goto t
q:
	y = 2
	goto r
}
func Fn2170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, i, D, j, E, k, f, F, l, G, H, n, o, p, q int32
	var I, g, J, d, K, L, N, r, O, s, t, u, P, Q int32
	var R, h float64
	var v, w, x, y, S, T, z, A, B, C, U int64
	_ = K
	e = m.G0
	c = e + -64
	m.G0 = c
	i = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != i {
		goto d
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 5 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	G = Fn2825(m, f, e+-8, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	n = l
	o = f
	p = 9
	q = 20
f:
	m.StepsLeft = b - 1
	Fn2807(m, p, n, 0, q, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	g = e + -24
	J = m.G0
	d = J - 16
	m.G0 = d
	if g != 0 {
		goto g
	}
h:
	m.G0 = d + 16
	h = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_ge(h, float64(0))&base.F64_le(h, float64(1.8446744073e+10)) == 0 {
		goto i
	}
	y = base.I64_trunc_sat_f64_u(base.F64_mul(h, float64(1e+09)))
	S = *(*int64)(unsafe.Add(a, uint32(c)+48))
	T = *(*int64)(unsafe.Add(a, uint32(c)+40))
	z = S*1000 + T*1000000000
	if uint64(y) < uint64(z) {
		goto j
	}
	A = y - z
	B = 1000000000
	C = base.I64_div_u_s(A, B)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	s = base.I32_wrap_i64(A - C*B)
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	m.StepsLeft = b - 1
	t = Fn5976(m, e+-40)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto l
	}
	u = 0
m:
	if u == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	if P == 27 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		k = 0
		n = k
		o = 0
		p = i
		q = k
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	R = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = R
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	K = Fn5983(m, 0, 1000, d+8)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	w = 1000000000
	x = base.I64_div_u_s(v, w)
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	L = base.I32_div_u_s(base.I32_wrap_i64(v-x*w), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(L)
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = 18446744073
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8397071, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	r = 0
	m.StepsLeft = b - 1
	Fn5906(m, r, 2, 8486009, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[57])) = t
	u = -1
	goto m
o:
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = Q
	goto k
}
func Fn2173(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, w, c, x, y, p, l, d, i, z, A, B, q, f, r, s int32
	var C, n, e, t, g, D, E, F, G, h, H, u, I, J, K, L int32
	var N, O, P, Q, v, j, k, R, S, T, U, V int32
	_, _ = P, U
	o = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o
	l = x
	d = y
	i = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	p = f
	l = l - 1
	d = s
	i = r
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if f != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	U = Fn4467(m, T, q, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	j = e
	k = v
	goto c
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z&4 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = B
	f = A
	r = i
	s = d + 24
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C - 6 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto b
	}
h:
	q = i
	f = p
	r = i + 1
	s = d + 16
	goto i
k:
	m.StepsLeft = b - 1
	J = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2173(m, L, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	P = Fn4453(m, O, f, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	n = 6
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t&64 != 0 {
		v = n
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
	if t&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	h = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	u = h + 16
	if g != 0 {
		goto o
	}
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u+g))) = uint8(I)
	j = h
	k = 262
	goto c
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[60])))
	j = F
	k = n
	goto c
l:
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	j = D
	k = n
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	v = 262
	goto d
a:
	m.StepsLeft = b
	return
o:
	base.MemoryCopy(m, u, e+16, g)
	goto p
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn2856(m, l1, f+16, R, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2175(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, g, p, q, r, s, t, u, d, v, w, h int32
	var x, y, z, A, B, e, C, D, i, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, j, R, f, S, T, U, V, W, X int32
	_, _, _, _, _ = t, A, H, O, W
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	t = Fn4453(m, g, s, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+108))
	m.StepsLeft = b - 1
	A = Fn4453(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&64 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	i = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	H = Fn4453(m, E, G, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	J = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = Fn4453(m, K, N, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if Q == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	R = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	f = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+120))
	m.StepsLeft = b - 1
	W = Fn4453(m, T, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	h = 6
	goto e
f:
	i = 6
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	goto i
}
func Fn2177(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, b, i, j, B, k, l, C, D, f, n, o, p, q, r int32
	var s, t, E, F, u, v, G, H, w, I, J, x, d, y, K, L int32
	var g, h, z, N, O, P int32
	var Q, R int64
	e = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if i == e {
		goto d
	}
	l = l0 + 48
	m.StepsLeft = c - 1
	C = Fn2832(m, l, b+32, b+12, 0, b+8)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto f
	}
	n = 12
g:
	if f != 0 {
		goto h
	}
	o = 9
i:
	p = o
	q = n
	r = f
	s = l
	t = 1
j:
	m.StepsLeft = c - 1
	Fn2807(m, p, t, r, q, s)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn2833(m, b+12)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = i - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if G&8 != 0 {
		goto m
	}
	w = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	m.StepsLeft = c - 1
	I = Fn4109(m, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if x == 0 {
		goto c
	}
	if x != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	if z&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	goto c
d:
	j = 1
	m.StepsLeft = c - 1
	Fn2806(m, j, -1)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		k = 0
		p = j
		q = k
		r = e
		s = e
		t = k
		goto j
	}
a:
	m.StepsLeft = c
	return
f:
	n = 0
	goto g
h:
	o = 2
	goto i
k:
	v = l0 - -64
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = H
	goto n
o:
	Q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	m.StepsLeft = c - 1
	Fn4605(m, d)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, h, y, i, z, j, g, A, k, l, B, C, n, o, p int32
	var q, D, E, r, F, s, G, t, H, u, c, v, d, I, J, K int32
	var L, f, N, w, O int32
	x = m.G0
	e = x - 16
	m.G0 = e
	h = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != h {
		goto d
	}
	g = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, g, e+12, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto f
	}
	n = l
	o = 9
	p = g
	q = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, o, n, 0, q, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	s = Fn4428(m, F, r)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(G)+20))
	H = *(*int32)(unsafe.Add(a, _consts[42]))
	if t != 0 {
		goto i
	}
	u = H
j:
	c = u
k:
	if c == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&64 != 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if v&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = f + 16
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(O)
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = E
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		j = 0
		n = j
		o = h
		p = 0
		q = j
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	r = k
	goto c
h:
	c = 0
	goto k
i:
	u = t
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
q:
	base.MemoryCopy(m, w, c+16, d)
	goto r
}
func Fn2229(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, b, s, t, g, u, h, v, w, i, x, y, e, j, z int32
	var A, B, k, l, C, D, E, F, G, H, I, J, K, L, n, N int32
	var O, o, P, Q, R, S, p int32
	var d, q int64
	_, _, _, _ = w, A, J, L
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	if f&1048576 != 0 {
		goto f
	}
	if f&2 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = R
h:
	m.StepsLeft = c
	return p
f:
	r = m.G0
	b = r - 48
	m.G0 = b
	m.StepsLeft = c - 1
	s = Fn2230(m, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
j:
	m.G0 = b + 48
	m.StepsLeft = c
	return l1
a:
	m.StepsLeft = c
	return 0
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	if u == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if 2 <= h {
		goto k
	}
	w = 11248408
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	if i <= 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	e = x + y*(i-1)
m:
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if z&32 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	A = Fn2232(m, j, b+12)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn2227(m)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if F&2 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 11248440
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	if n&1 != 0 {
		goto n
	}
	o = n
o:
	*(*int32)(unsafe.Add(a, _consts[69])) = o | 8
c:
	m.StepsLeft = c - 1
	Fn2233(m, b+12)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	goto b
k:
	m.StepsLeft = c - 1
	Fn65(m, 0, 1390, b+12)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	k = b + 16
	q = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = q
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	goto b
l:
	e = 0
	goto m
n:
	m.StepsLeft = c - 1
	Fn2280(m)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	o = O
	goto o
g:
	p = 0
	goto h
}
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, c, y, z, V, W, X, Y, A, B, q, r, Z, aa, C, g int32
	var ab, d, D, ac, j, E, ad, ae, k, af, l, ag, F, n, ah, s int32
	var e, G, H, I, J, t, K, L, N, u, O, P, ai, h, i, v int32
	var aj, w, ak, al, am, an, o, f, ao, Q, R, ap, p, aq, S, ar int32
	var as, at, T, au, av, aw, x int32
	U = m.G0
	c = U - 4128
	m.G0 = c
	if l2 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	x = 0
e:
	m.G0 = c + 4128
	m.StepsLeft = a
	return x
j:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto k
l:
	y = 0
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(l1 == y)|base.B2i32(z == 46)|base.B2i32(z == 47) == y {
		goto n
	}
o:
	m.StepsLeft = a - 1
	W = Fn2291(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = W
	goto e
p:
	Y = *(*int32)(unsafe.Add(b, _consts[76]))
	if base.B2i32(Y != 0) == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[77]))
	if A != 0 {
		goto q
	}
	B = 11252760
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(B)))
	if q == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if r != 0 {
		goto t
	}
u:
	B = q + 32
	goto r
n:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if V != 0 {
		goto p
	}
	goto o
a:
	m.StepsLeft = a
	return 0
f:
	f = o
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ao == 0 {
		goto g
	}
	Q = 58
	m.StepsLeft = a - 1
	R = Fn6136(m, f, Q)
	b = m.M
	a = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ap == Q {
		goto w
	}
	p = 0
x:
	if p != 0 {
		goto y
	}
	S = 0
z:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	m.StepsLeft = a - 1
	ar = Fn399(m, c+32, 4096, 8427406, c+16)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 4096 <= ar {
		goto A
	}
h:
	m.StepsLeft = a - 1
	T = Fn2291(m, c+32, l2)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if T == 0 {
		f = S
		goto v
	}
	m.StepsLeft = a - 1
	Fn4610(m, o)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = T
	goto e
b:
	m.StepsLeft = a - 1
	am = Fn4619(m, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = am
	goto f
i:
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = ab
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto C
	}
	D = d - 1
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g+15+d))))
	if ac != 47 {
		d = D
		goto B
	}
	j = D
D:
	if j == 0 {
		goto b
	}
	E = g + 16
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ad == 91 {
		goto b
	}
	if l1&3 == 0 {
		e = l1
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ae == 0 {
		goto E
	}
	k = l1 + 1
	if k&3 == 0 {
		e = k
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if af == 0 {
		h = k
		goto d
	}
	l = l1 + 2
	if l&3 == 0 {
		e = l
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ag == 0 {
		h = l
		goto d
	}
	F = 3
	n = l1 + F
	if n&F == 0 {
		e = n
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ah == 0 {
		h = n
		goto d
	}
	s = l1 + 4
	if s&3 != 0 {
		h = s
		goto d
	}
	e = s
c:
	G = e - 5
	H = e - 4
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 4
	J = G + I
	t = H + I
	K = *(*int32)(unsafe.Add(b, uint32(t)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = t
		goto F
	}
	N = J
	u = t
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 1
	P = N + O
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ai != 0 {
		N = P
		u = u + O
		goto G
	}
	h = P
d:
	i = h - l1
H:
	m.StepsLeft = a - 1
	v = Fn4609(m, i+d+1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if i != 0 {
		goto I
	}
J:
	w = v + i
	ak = 58
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ak)
	if j != 0 {
		goto K
	}
L:
	al = 0
	*(*uint8)(unsafe.Add(b, uint32(w+d))) = uint8(al)
	o = v
	goto f
q:
	C = A
M:
	g = C
	goto i
N:
	aa = *(*int32)(unsafe.Add(b, uint32(r)+100))
	C = aa
	goto M
s:
	g = 0
	goto i
t:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Z != 1 {
		goto N
	}
	goto u
C:
	j = -1
	goto D
E:
	i = 0
	goto H
I:
	base.MemoryCopy(m, v, l1, i)
	goto J
K:
	base.MemoryCopy(m, w+1, E, j)
	goto L
g:
	m.StepsLeft = a - 1
	Fn4610(m, o)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
w:
	p = R
	goto x
y:
	aq = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aq)
	S = p + 1
	goto z
A:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn5906(m, 0, 8, 8513170, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, R, c, y, z, l, h, n, i, o, A, S, T, p, B, C int32
	var D, q, r, U, V, W, E, F, s, j, t, k, u, G, X, Y int32
	var v, H, I, J, w, x, Z, aa, ab, K, e, ac, ad, L, g, ae int32
	var af, ag, N, O, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, P, Q, aG int32
	var f int32
	_ = au
	d = 0
	R = m.G0
	c = R - 480
	m.G0 = c
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		f = d
		goto b
	}
	y = 8556296
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z != 0 {
		goto e
	}
	D = y
f:
	q = D
	r = 0
c:
	m.StepsLeft = a - 1
	U = Fn6049(m, r)
	b = m.M
	a = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	W = Fn6049(m, V)
	b = m.M
	a = m.StepsLeft
	E = 8556296
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if F != 0 {
		goto g
	}
	J = E
h:
	w = J
	x = 0
d:
	m.StepsLeft = a - 1
	Z = Fn6049(m, x)
	b = m.M
	a = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	m.StepsLeft = a - 1
	ab = Fn6049(m, aa)
	b = m.M
	a = m.StepsLeft
	if U-W != 0 {
		goto i
	}
	K = 7
j:
	e = l1 + K
	m.StepsLeft = a - 1
	ac = Fn2287(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		f = d
		goto b
	}
	if Z-ab != 0 {
		goto k
	}
	L = 7
l:
	g = l2 + L
	m.StepsLeft = a - 1
	ae = Fn2287(m, g)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn6009(m, e, g)
	b = m.M
	a = m.StepsLeft
	if ag == -1 {
		goto m
	}
	P = 1
	Q = 0
	m.StepsLeft = a - 1
	Fn1988(m, P, Q, Q)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = P
b:
	m.G0 = c + 480
	m.StepsLeft = a
	return f
e:
	l = l1 + 1
	h = y
	n = 6
	i = z
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	A = 0
	if base.B2i32(o == A)|base.B2i32(n == A) != 0 {
		q = h
		r = i
		goto c
	}
	if i != o {
		goto o
	}
p:
	p = 1
	B = h + p
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if C != 0 {
		l = l + p
		h = B
		n = n - p
		i = C
		goto n
	}
	D = B
	goto f
o:
	m.StepsLeft = a - 1
	S = Fn6049(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	T = Fn6049(m, o)
	b = m.M
	a = m.StepsLeft
	if S != T {
		q = h
		r = i
		goto c
	}
	goto p
g:
	s = l2 + 1
	j = E
	t = 6
	k = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	G = 0
	if base.B2i32(u == G)|base.B2i32(t == G) != 0 {
		w = j
		x = k
		goto d
	}
	if k != u {
		goto r
	}
s:
	v = 1
	H = j + v
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if I != 0 {
		s = s + v
		j = H
		t = t - v
		k = I
		goto q
	}
	J = H
	goto h
r:
	m.StepsLeft = a - 1
	X = Fn6049(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Y = Fn6049(m, u)
	b = m.M
	a = m.StepsLeft
	if X != Y {
		w = j
		x = k
		goto d
	}
	goto s
i:
	K = 0
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	L = 0
	goto l
m:
	N = *(*int32)(unsafe.Add(b, _consts[57]))
	if N == 75 {
		goto t
	}
	m.StepsLeft = a - 1
	aD = Fn1487(m, N, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = aD
	m.StepsLeft = a - 1
	Fn5908(m, e, g, c - -64)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = d
	goto b
t:
	O = 0
	m.StepsLeft = a - 1
	ah = Fn2358(m, e, g, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	aA = Fn1487(m, az, c+224, 256)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aA
	m.StepsLeft = a - 1
	Fn5908(m, e, g, c+48)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = d
	goto b
u:
	m.StepsLeft = a - 1
	aj = Fn6251(m, e, c+80, 0)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	aw = Fn1487(m, av, c+224, 256)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = aw
	m.StepsLeft = a - 1
	Fn5908(m, e, g, c+32)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = d
	goto b
v:
	*(*int32)(unsafe.Add(b, _consts[57])) = 52
	ak = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	al = Fn1487(m, ak, c+224, 256)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = al
	m.StepsLeft = a - 1
	Fn5908(m, e, g, c+16)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, _consts[57]))
	if ao != 63 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[57])) = 52
	ap = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	aq = Fn1487(m, ap, c+224, 256)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = aq
	m.StepsLeft = a - 1
	Fn5908(m, e, g, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, _consts[57]))
	if at != 63 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	au = Fn6006(m, e)
	b = m.M
	a = m.StepsLeft
	f = 1
	goto b
}
func Fn2330(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ao, c, ap, C, aq, t, ar, D, as, at, au, d, av, k, aw int32
	var l, ax, n, ay, o, az, u, g, E, F, G, H, v, I, J, K int32
	var w, L, N, aA, i, O, x, aB, P, aC, aD, aE, e, aF, Q, p int32
	var aG, q, aH, r, aI, s, aJ, y, h, R, S, T, U, z, V, W int32
	var X, A, Y, Z, aK, j, aa, ab, ac, ad, ae, af, ag, aL, ah, ai int32
	var f, aM, aN, aO, aj, ak, aP, aQ, al, aR, am, aS, aT, an, aU int32
	_ = aQ
	B = 0
	ao = m.G0
	c = ao - 16
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != 2 {
		goto i
	}
	t = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	as = Fn2829(m, t, c+12, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = au
l:
	if d == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = d + 16
	if k&3 == 0 {
		g = k
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aw == 0 {
		goto m
	}
	l = d + 17
	if l&3 == 0 {
		g = l
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ax == 0 {
		i = l
		goto c
	}
	n = d + 18
	if n&3 == 0 {
		g = n
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ay == 0 {
		i = n
		goto c
	}
	o = d + 19
	if o&3 == 0 {
		g = o
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az == 0 {
		i = o
		goto c
	}
	u = d + 20
	if u&3 != 0 {
		i = u
		goto c
	}
	g = u
b:
	E = g - 5
	F = g - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	v = F + G
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = v
		goto n
	}
	K = H
	w = v
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 0 {
		K = N
		w = w + L
		goto o
	}
	i = N
c:
	O = i - k
p:
	if av == O {
		goto g
	}
k:
	ab = t
	ac = 1
q:
	ad = 16
	ae = ac
	af = ab
	ag = 9
r:
	m.StepsLeft = b - 1
	Fn2807(m, ag, ae, 0, ad, af)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	ai = 0
	m.StepsLeft = b - 1
	f = Fn1179(m, e+16, ah, ai, ai)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 64 <= uint32(aN) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aj = 16
	m.StepsLeft = b - 1
	ak = Fn2295(m, d+aj, f+aj, c+4, 5)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if 0 <= ak {
		goto u
	}
v:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aS&64 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	an = aT - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
i:
	C = 2
	m.StepsLeft = b - 1
	Fn2806(m, C, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		ad = 0
		ae = B
		af = B
		ag = 1
		goto r
	}
a:
	m.StepsLeft = b
	return
g:
	x = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	aC = Fn2829(m, x, c+8, 2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aE
y:
	if e == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + 16
	if p&3 == 0 {
		h = p
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aG == 0 {
		goto A
	}
	q = e + 17
	if q&3 == 0 {
		h = q
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH == 0 {
		j = q
		goto e
	}
	r = e + 18
	if r&3 == 0 {
		h = r
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI == 0 {
		j = r
		goto e
	}
	s = e + 19
	if s&3 == 0 {
		h = s
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		j = s
		goto e
	}
	y = e + 20
	if y&3 != 0 {
		j = y
		goto e
	}
	h = y
d:
	R = h - 5
	S = h - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	z = S + T
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = z
		goto B
	}
	X = U
	A = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aK != 0 {
		X = Z
		A = A + Y
		goto C
	}
	j = Z
e:
	aa = j - p
D:
	if Q == aa {
		ah = Q
		goto h
	}
x:
	ab = x
	ac = 2
	goto q
j:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	d = D
	goto l
m:
	O = 0
	goto p
w:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	e = P
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, 12))
	ah = aF
	goto h
A:
	aa = 0
	goto D
s:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(aO)
	goto t
u:
	m.StepsLeft = b - 1
	aQ = Fn5982(m, ak)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	aR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aR&64 != 0 {
		goto E
	}
	am = 262
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	goto v
E:
	am = 6
	goto F
}
func Fn2347(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, U, c, q, x, V, r, W, y, X, Y, Z, d, aa, g, ab int32
	var h, ac, i, ad, j, ae, s, e, z, A, B, C, t, D, E, F int32
	var u, G, H, af, f, I, J, ag, K, L, N, ah, ai, O, P, Q int32
	var R, k, l, n, o, aj, ak, al, am, S, T, an, v, ao, w, ap int32
	var aq, ar, as, at int32
	_ = as
	p = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-4) <= 4294967292 {
		goto k
	}
	r = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	X = Fn2829(m, r, c+12, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Z
n:
	if d == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = d + 16
	if g&3 == 0 {
		e = g
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ab == 0 {
		goto o
	}
	h = d + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		f = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		f = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		f = j
		goto c
	}
	s = d + 20
	if s&3 != 0 {
		f = s
		goto c
	}
	e = s
b:
	z = e - 5
	A = e - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	t = A + B
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = t
		goto p
	}
	F = C
	u = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != 0 {
		F = H
		u = u + G
		goto q
	}
	f = H
c:
	I = f - g
r:
	if aa == I {
		goto g
	}
m:
	k = r
	l = 9
	n = 1
	o = 16
d:
	m.StepsLeft = b - 1
	Fn2807(m, l, n, 0, o, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	w = Fn2415(m, d+16, 8515694, ao|8, 0, v)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if w != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
f:
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	if S != 0 {
		v = S
		goto e
	}
	m.StepsLeft = b - 1
	T = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = T
	v = T
	goto e
t:
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	al = Fn4136(m, P, 8398149, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = al
	goto e
k:
	x = 1
	m.StepsLeft = b - 1
	Fn2806(m, x, 3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		k = p
		l = x
		n = p
		o = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	J = 1
	if q == J {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ag - 2 {
	case 0:
		goto u
	case 1:
		K = J
		goto i
	default:
	}
	L = 2
	N = l0 - -64
	m.StepsLeft = b - 1
	ah = Fn2819(m, N, c+11, L)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto j
	}
	k = N
	l = 9
	n = L
	o = 2
	goto d
l:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	d = y
	goto n
o:
	I = 0
	goto r
j:
	O = 3
	if q != O {
		goto f
	}
	P = l0 + 80
	Q = 9
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if R == Q {
		goto t
	}
	if R == 1 {
		goto f
	}
	k = P
	l = Q
	n = O
	o = 15
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(K)
	goto j
u:
	K = 0
	goto i
s:
	m.StepsLeft = b - 1
	aq = Fn2399(m, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn2379(m, w, 3)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	goto h
}
func Fn2351(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, X, d, x, y, Y, k, Z, z, aa, ab, ac, c, ad, g, ae int32
	var h, af, i, ag, j, ah, l, e, A, B, C, D, n, E, F, G int32
	var o, H, I, ai, f, J, K, L, N, p, q, r, s, aj, ak, al int32
	var am, O, P, an, t, Q, R, u, ao, v, S, ap, T, U, V, aq int32
	var ar, as, W int32
	w = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto i
	}
	k = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	aa = Fn2829(m, k, d+12, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ac
l:
	if c == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = c + 16
	if g&3 == 0 {
		e = g
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ae == 0 {
		goto m
	}
	h = c + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		f = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == 0 {
		f = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 0 {
		f = j
		goto c
	}
	l = c + 20
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
b:
	A = e - 5
	B = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	n = B + C
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = n
		goto n
	}
	G = D
	o = n
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai != 0 {
		G = I
		o = o + H
		goto o
	}
	f = I
c:
	J = f - g
p:
	if ad == J {
		goto f
	}
k:
	p = 1
	q = k
	r = 9
	s = 16
g:
	m.StepsLeft = b - 1
	Fn2807(m, r, p, 0, s, q)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	Q = c + 16
	R = 0
	m.StepsLeft = b - 1
	u = Fn2409(m, Q, R, R)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if u != 0 {
		goto q
	}
r:
	S = 0
	m.StepsLeft = b - 1
	Fn5906(m, S, 2, 8442100, S)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	O = *(*int32)(unsafe.Add(a, _consts[78]))
	if O != 0 {
		t = O
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = P
	t = P
	goto e
s:
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	al = Fn4136(m, K, 8398149, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = al
	goto e
i:
	y = 1
	m.StepsLeft = b - 1
	Fn2806(m, y, 2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		p = w
		q = w
		r = y
		s = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	if x == 1 {
		goto h
	}
	K = l0 - -64
	L = 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == L {
		goto s
	}
	if N == 1 {
		goto h
	}
	p = 2
	q = K
	r = L
	s = 15
	goto g
j:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	c = z
	goto l
m:
	J = 0
	goto p
t:
	T = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if T == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ar = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, Q, 8, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto v
	}
	W = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto d
q:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto t
	}
	goto r
u:
	U = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if U != 0 {
		goto x
	}
	V = 8442173
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8473451, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
x:
	V = U
	goto y
v:
	W = 3
	goto w
}
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, aC, aD, aE, c, V, aF, aG, aH, s, aI, t, aJ, W, u, aK int32
	var I, h, X, Y, Z, aa, J, ab, ac, ad, K, ae, af, aL, n, i int32
	var aM, d, aN, ag, aO, aP, o, p, aQ, aR, aS, aT, aU, ah, ai, aV int32
	var aW, aX, q, L, aj, ak, al, N, v, am, an, O, w, ao, ap, aq int32
	var P, x, ar, e, f, r, g, aY, y, Q, z, R, as, S, at, au int32
	var T, A, B, C, j, k, l, D, av, E, aw, U, ax, ay, az, F int32
	var G, aZ, a0, H int32
	var aA int64
	_ = a0
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aD = Fn4595(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	c = aD
k:
	V = 0
	base.MemoryFill(m, c+8, V, int32(120))
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(base.B2i32(l2 != V))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aG == 1 {
		goto l
	}
m:
	if l2 == 0 {
		goto g
	}
	if l2&3 == 0 {
		h = l2
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aH == 0 {
		goto n
	}
	s = l2 + 1
	if s&3 == 0 {
		h = s
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aI == 0 {
		n = s
		goto d
	}
	t = l2 + 2
	if t&3 == 0 {
		h = t
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aJ == 0 {
		n = t
		goto d
	}
	W = 3
	u = l2 + W
	if u&W == 0 {
		h = u
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aK == 0 {
		n = u
		goto d
	}
	I = l2 + 4
	if I&3 != 0 {
		n = I
		goto d
	}
	h = I
c:
	X = h - 5
	Y = h - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	J = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = J
		goto o
	}
	ad = aa
	K = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL != 0 {
		ad = af
		K = K + ae
		goto p
	}
	n = af
d:
	i = n - l2
q:
	aM = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	d = Fn4614(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	ag = d + 16
	if i != 0 {
		goto r
	}
s:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ag))) = uint8(aO)
	aP = m.G0
	o = aP - 16
	m.G0 = o
	m.StepsLeft = b - 1
	p = Fn6155(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(p))) = 657129996289
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	m.StepsLeft = b - 1
	aQ = Fn4453(m, 11252860, d, o)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.G0 = o + 16
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = aU - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
h:
	if aS != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	aB = Fn4614(m, 128)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = aB
		goto k
	}
b:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 4
	goto m
g:
	if l2 != 0 {
		goto t
	}
	ai = 11157668
u:
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	aW = Fn4133(m, c, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aW
	q = c + 58
	L = 15
	if (q^l3)&3 != 0 {
		goto v
	}
	aj = 0
	if base.B2i32(l3&3 == aj)|0 == aj {
		goto w
	}
	e = l3
	f = L
	r = 1
	g = q
e:
	if r == 0 {
		F = e
		G = g
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(aY == 0)|base.B2i32(uint32(f) < 4) != 0 {
		A = e
		B = f
		C = g
		goto i
	}
	y = e
	Q = f
	z = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	as = -2139062144
	if (16843008-R|R)&as != as {
		j = y
		k = Q
		l = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	S = 4
	at = z + S
	au = y + S
	T = Q - S
	if 3 < uint32(T) {
		y = au
		Q = T
		z = at
		goto x
	}
	A = au
	B = T
	C = at
i:
	if B == 0 {
		F = A
		G = C
		goto f
	}
	j = A
	k = B
	l = C
a:
	D = j
	av = k
	E = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aw)
	if aw == 0 {
		F = D
		G = E
		goto f
	}
	U = 1
	ax = E + U
	ay = D + U
	az = av - U
	if az != 0 {
		D = ay
		av = az
		E = ax
		goto y
	}
	F = ay
	G = ax
f:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aZ)
	m.StepsLeft = b - 1
	a0 = Fn6144(m, F)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = H
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aA
	m.StepsLeft = b
	return c
n:
	i = 0
	goto q
r:
	base.MemoryCopy(m, ag, l2, i)
	goto s
t:
	ai = 11157672
	goto u
v:
	A = l3
	B = L
	C = q
	goto i
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ak)
	if ak == 0 {
		goto z
	}
	al = 14
	N = c + 59
	v = l3 + 1
	if base.B2i32(v&3 == 0)|0 != 0 {
		e = v
		f = al
		r = 1
		g = N
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(am)
	if am == 0 {
		j = v
		k = al
		l = N
		goto a
	}
	an = 13
	O = c + 60
	w = l3 + 2
	if base.B2i32(w&3 == 0)|0 != 0 {
		e = w
		f = an
		r = 1
		g = O
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ao)
	if ao == 0 {
		j = w
		k = an
		l = O
		goto a
	}
	ap = 12
	aq = 3
	P = c + 61
	x = l3 + aq
	if base.B2i32(x&aq == 0)|0 != 0 {
		e = x
		f = ap
		r = 1
		g = P
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ar)
	if ar == 0 {
		j = x
		k = ap
		l = P
		goto a
	}
	e = l3 + 4
	f = 11
	r = 1
	g = c + 62
	goto e
z:
	j = l3
	k = L
	l = q
	goto a
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, q, o, r, f, A, B, C, D, s, t, k, g, d int32
	var E, F, G, H, I, l, J, K, L, N, u, v, h, O, P, n int32
	var Q, R, w, x, p, S, y, c, T, U, V, z int32
	i = l1
	e = l2
	j = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		c = j
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if o < q {
		goto f
	}
	k = i
	g = e
	d = j
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if F&2 == 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if 0 <= l {
		goto j
	}
	if d != 0 {
		c = d
		goto a
	}
	z = l
k:
	m.StepsLeft = b
	return z
l:
	if 0 < c {
		goto m
	}
n:
	z = c
	goto k
a:
	goto l
f:
	r = q - o
	if uint32(r) < uint32(e) {
		goto o
	}
	f = e
p:
	if f != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = B + f
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	D = C | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(D)
	s = f + j
	t = e - f
	if t == 0 {
		c = s
		goto a
	}
	k = i + f
	g = t
	d = s
	goto g
o:
	f = r
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	base.MemoryCopy(m, i, A+o, f)
	goto r
e:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	R = Q | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(R)
	w = g - n
	x = k + n
	p = n + d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S == 11157616 {
		i = x
		e = w
		j = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(y == 8643248)|base.B2i32(y == 8643284) != 0 {
		i = x
		e = w
		j = p
		goto b
	}
	c = p
	goto a
j:
	if l == 0 {
		c = d
		goto a
	}
	n = l
	goto e
c:
	m.StepsLeft = b - 1
	K = Fn2383(m, l0, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = N - u
	if uint32(v) < uint32(g) {
		goto t
	}
	h = g
u:
	if h <= 0 {
		c = d
		goto a
	}
	if h != 0 {
		goto v
	}
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = P + h
	n = h
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G != 1 {
		goto c
	}
	goto i
d:
	m.StepsLeft = b
	return 0
s:
	if d != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b
	return -1
t:
	h = v
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	base.MemoryCopy(m, k, O+u, h)
	goto w
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = T + c
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	V = U & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(V)
	goto n
}
func Fn2458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, P, c, Q, w, x, R, k, d, S, T, l, U, y, z, q int32
	var r, A, B, V, W, C, n, D, o, E, X, s, F, G, H, I int32
	var J, p, K, Y, L, Z, aa, ab, ac, f, g, h, i, j, ad, N int32
	var ae, t, O, u, v, af int32
	e = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x&-2 != 2 {
		goto h
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto i
	}
	s = d
j:
	F = 1
	if s != 0 {
		goto k
	}
	f = 9
	g = k
	h = F
	i = e
	j = 18
a:
	m.StepsLeft = b - 1
	Fn2807(m, f, h, i, j, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2459(m, l1, k, J, v, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto l
f:
	u = O
	v = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	O = t
	goto f
m:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	u = N
	v = ae
	goto c
h:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		f = 1
		g = e
		h = e
		i = e
		j = 0
		goto a
	}
b:
	m.StepsLeft = b
	return
k:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = 3
	g = k
	h = F
	i = ac + 16
	j = 0
	goto a
d:
	G = l0 - -64
	H = 9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I != 8 {
		goto n
	}
	J = G
o:
	if x == 2 {
		O = w
		goto f
	}
	p = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch K - 6 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto m
	default:
	}
	if K == 1 {
		t = 0
		goto g
	}
q:
	L = 3
	m.StepsLeft = b - 1
	Z = Fn2829(m, p, c+12, L)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = ab
	v = 0
	goto c
i:
	if d == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if l == d {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U&1 != 0 {
		goto s
	}
	C = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(n == d)
	if n == d {
		o = D
		goto e
	}
	if n != 0 {
		C = n
		goto t
	}
	o = D
e:
	E = o
u:
	if E != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	s = X
	goto j
s:
	y = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if y == 0 {
		goto v
	}
	z = y + 1
	q = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = z - 1
	A = 0
	B = base.B2i32(r != A)
	if r == A {
		o = B
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+284))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	if W != d {
		z = r
		q = q + 4
		goto w
	}
	o = B
	goto e
v:
	E = 0
	goto u
n:
	if I == 1 {
		J = 0
		goto o
	}
	f = H
	g = G
	h = 2
	i = e
	j = 19
	goto a
p:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	t = Y
	goto g
r:
	f = H
	g = p
	h = L
	i = e
	j = 33
	goto a
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, g, V, y, W, c, X, z, A, Y, Z, j, k, aa, B int32
	var l, C, h, i, ab, D, ac, ad, E, n, F, o, p, ae, q, G int32
	var af, H, ag, ah, I, ai, d, aj, J, ak, K, L, al, r, am, an int32
	var N, ao, ap, aq, ar, as, at, au, O, f, av, P, Q, R, s, t int32
	var u, v, aw, ax, S, T, w, e int32
	_, _ = Y, ao
	x = 0
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	y = V & 32768
	W = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if y|W == x {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn4115(m, l1, 0, 1152)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = 0
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if base.B2i32(y == J)&base.B2i32(ak == 1) == J {
		goto k
	}
	if d == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq == 1 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if as&32 == 0 {
		e = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+316))
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	if at == au {
		e = d
		goto b
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(O)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != av {
		goto c
	}
	P = 16
	Q = O + P
	R = l1 + P
	if Q == R {
		goto m
	}
	s = Q
	t = R
	u = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto o
	}
	v = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[87]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[87]))))
	if S == T {
		s = s + v
		t = t + v
		u = u - v
		goto n
	}
	w = S - T
f:
	if w == 0 {
		e = l0
		goto b
	}
c:
	e = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	c = Fn4417(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[88]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto p
	}
	j = A
q:
	k = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(k+(aa|j)<<2)))
	if B == -1 {
		goto g
	}
	l = B + k
	C = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if C == c {
		o = l
		goto h
	}
	h = l
	i = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ab != j) != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != ac {
		goto i
	}
	m.StepsLeft = b - 1
	ad = Fn6131(m, i+16, c+16, D)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		o = h
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == -1 {
		goto g
	}
	n = E + k
	F = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if F != c {
		h = n
		i = F
		goto r
	}
	o = n
h:
	p = o
s:
	if p != 0 {
		goto t
	}
	q = x
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	H = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	if base.B2i32(l2 == 0)|q != 0 {
		e = q
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = l1 + I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah + I
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8431985, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Y = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = Z
	goto q
g:
	p = 0
	goto s
t:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ae
	goto u
v:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	if d != 0 {
		e = d
		goto b
	}
	if l2 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	if K != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	L = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = L
	r = 0
	m.StepsLeft = b - 1
	Fn4429(m, L, r, r, r)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[89]))
	N = an
x:
	m.StepsLeft = b - 1
	ao = Fn4463(m, N, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
w:
	N = K
	goto x
l:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if ar&16 != 0 {
		goto e
	}
	e = d
	goto b
m:
	w = 0
	goto f
o:
	w = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto f
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, j, k, r, D, s, l, t, f, g, E, u, F, G, v int32
	var n, w, o, h, p, x, H, I, J, K, L, N, O, P, Q, q int32
	var R, i, S, T, d, y, z, U, e, V, W, X, Y, Z, aa, ab int32
	var A, ac, B, ad, ae, af, ag, ah, ai int32
	_, _ = J, ah
	C = m.G0
	c = C - 16
	m.G0 = c
	j = l2 + 40
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|D)<<2)))
	if s == -1 {
		goto d
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == l0 {
		o = l
		goto e
	}
	f = l
	g = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(E != r) != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != F {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn6131(m, g+16, l0+16, u)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		o = f
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto d
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != l0 {
		f = n
		g = w
		goto g
	}
	o = n
e:
	h = o
h:
	if h != 0 {
		goto i
	}
	if l3 == 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = N | 16
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O == 1 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if q != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		d = l1
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S&64 != 0 {
		d = l1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	d = l1
a:
	if l3 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	ah = Fn4455(m, j, l0, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	h = 0
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == l1 {
		goto q
	}
	x = 0
r:
	if x != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	J = Fn2499(m, p, H, l1, I, l2, h, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
q:
	x = l3
	goto r
b:
	m.StepsLeft = b
	return
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&64 == 0 {
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	P = Fn2500(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = P
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = y + 1
	z = y * 24
	U = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	e = z + U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = W & -17
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if X&64 == 0 {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.StepsLeft = b - 1
		ab = Fn4510(m, l0+16, aa)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	B = (A | ac) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(B+ad)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int32)(unsafe.Add(a, uint32(af+B))) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ag + 1
	goto c
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 1
	goto u
}
func Fn2505(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, B, e, q, C, r, h, c, d, g, D, E, f, i, F, G int32
	var H, I, J, s, K, j, t, u, v, L, k, l, n, N, w, x int32
	var O, P, Q, R, o, y, z, S, T, U, A, V int32
	_ = I
	p = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto d
	}
	r = p
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	c = 0
	d = h
	g = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(c) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	j = K + c<<2
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		goto h
	}
	if l1 != t {
		k = c
		l = d
		n = g
		goto b
	}
	if uint32(r) <= uint32(c) {
		goto i
	}
	k = c
	l = d
	n = 1
b:
	c = k + 1
	d = l
	g = n
	goto f
d:
	C = *(*int32)(unsafe.Add(a, uint32(q)+268))
	r = C
	goto e
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U + A
	*(*int32)(unsafe.Add(a, uint32(e))) = T + A
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8433519, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
j:
	if uint32(d) < uint32(h) {
		goto k
	}
	w = h<<2 + 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O == 1 {
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn4611(m, x, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = Q
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = o
	y = o
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(y+z<<2))) = l1
	m.StepsLeft = b - 1
	Fn2506(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
g:
	if g == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	f = E
	i = D * 24
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F != 0 {
		goto p
	}
q:
	s = 24
	f = f + s
	i = i - s
	goto o
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	I = Fn2495(m, l0, G, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto q
	}
a:
	m.StepsLeft = b
	return
h:
	u = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = u
	v = (u - c) << 2
	if v != 0 {
		goto r
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	k = c - 1
	l = L
	n = g
	goto b
r:
	base.MemoryCopy(m, j, j+4, v)
	goto s
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	y = N
	goto n
l:
	m.StepsLeft = b - 1
	P = Fn6158(m, x, w)
	a = m.M
	b = m.StepsLeft
	o = P
	goto m
}
func Fn2525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, d, z, e, A, k, B, l, g, h, i, C, D, n, E int32
	var F, G, o, p, f, H, j, q, I, J, K, r, s, t, L, N int32
	var O, u, P, Q, R, v, w, x, S, T, U int32
	y = m.G0
	c = y - 48
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn2528(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn2528(m, l0, l1)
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
	if I == 2 {
		goto e
	}
	r = q
	s = q
f:
	t = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + t
	*(*int32)(unsafe.Add(a, uint32(c))) = e + t
	m.StepsLeft = b - 1
	Fn4542(m, 64, s, r, 8431653, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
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
	O = Fn152(m, N, 8490998, 20, 0)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto b
	}
	u = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 2 {
		goto g
	}
	v = u
	w = u
h:
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + x
	m.StepsLeft = b - 1
	Fn4542(m, 8192, w, v, 8494795, c+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = B * 24
	h = l
	i = l + 20
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto j
	}
	n = 0
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E == 2 {
		goto l
	}
	o = 0
	p = 0
m:
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n + f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + f
	m.StepsLeft = b - 1
	Fn4542(m, 64, p, o, 8489574, c+f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
n:
	j = 24
	g = g - j
	h = h + j
	i = i + j
	goto i
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if C == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	n = D
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = G
	p = F
	goto m
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = K
	s = J
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = R
	w = Q
	goto h
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, P, c, Q, R, S, t, T, u, U, v, w, g, V, W int32
	var h, x, d, X, Y, i, l, Z, y, e, aa, ab, ac, z, ad, A int32
	var ae, B, C, j, af, ag, n, D, ah, ai, aj, E, ak, al, o, am int32
	var an, ao, p, ap, F, aq, ar, as, G, at, H, au, I, J, k, av int32
	var aw, q, K, ax, ay, az, L, aA, aB, r, aC, aD, aE, s, aF, N int32
	var aG int32
	_ = P
	f = 11253624
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[91])) = O
	P = 11253576
	c = int32(uint32(l0) >> 3)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if Q&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	U = *(*int32)(unsafe.Add(a, _consts[94]))
	v = u + (U|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto b
	}
	g = w + u
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c == V {
		goto l
	}
m:
	v = g + 12
	goto k
a:
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aG - N) >> 4
	m.StepsLeft = b
	return
n:
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = x & -4
	switch x&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto a
	}
c:
	goto n
b:
	h = 0
	goto c
j:
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(R) <= uint32(c) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	t = S + c<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if T != 0 {
		h = t
		goto c
	}
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if W == 0 {
		h = g
		goto c
	}
	goto m
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq&4 != 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = H + (au|c)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto d
	}
	k = J + H
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if c == av {
		goto s
	}
t:
	I = k + 12
	goto r
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = Y
	l = X * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if Z == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&3 != 1 {
		goto e
	}
	e = y & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aa&4 != 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = A + (ae|c)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto f
	}
	j = C + A
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c == af {
		goto x
	}
y:
	B = j + 12
	goto w
e:
	F = 24
	i = i + F
	l = l - F
	goto u
z:
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	ah = *(*int32)(unsafe.Add(a, _consts[96]))
	if D == ah {
		goto A
	}
	E = D
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 13
	al = *(*int32)(unsafe.Add(a, _consts[91]))
	o = al + 16
	*(*int32)(unsafe.Add(a, _consts[91])) = o
	am = *(*int32)(unsafe.Add(a, _consts[96]))
	if am == o {
		goto C
	}
	p = o
D:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 48
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = ap + 16
	goto e
g:
	goto z
f:
	n = 0
	goto g
v:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ab) <= uint32(c) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = ac + c<<4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ad != 0 {
		n = z
		goto g
	}
	goto f
x:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ag == 0 {
		n = j
		goto g
	}
	goto y
A:
	m.StepsLeft = b - 1
	Fn4333(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[91]))
		E = aj
		goto B
	}
h:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn4333(m, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[91]))
	p = ao
	goto D
E:
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	ax = *(*int32)(unsafe.Add(a, _consts[96]))
	if K == ax {
		goto F
	}
	L = K
G:
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	aA = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 13
	aB = *(*int32)(unsafe.Add(a, _consts[91]))
	r = aB + 16
	*(*int32)(unsafe.Add(a, _consts[91])) = r
	aC = *(*int32)(unsafe.Add(a, _consts[96]))
	if aC == r {
		goto H
	}
	s = r
I:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 48
	aF = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = aF + 16
	goto a
i:
	goto E
d:
	q = 0
	goto i
q:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ar) <= uint32(c) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = as + c<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if at != 0 {
		q = G
		goto i
	}
	goto d
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aw == 0 {
		q = k
		goto i
	}
	goto t
F:
	m.StepsLeft = b - 1
	Fn4333(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[91]))
	L = az
	goto G
H:
	m.StepsLeft = b - 1
	Fn4333(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, _consts[91]))
	s = aE
	goto I
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if z == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if A&32 == 0 {
		goto f
	}
	f = d + 44
	i = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if !(uint32(B) <= uint32(i)) {
		C = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = C | 2
		f = f + 16
		i = i + 1
		goto g
	}
f:
	D = 11252764
	E = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = 0
	c = G
	o = n
	g = n
	j = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H&4 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = I
	p = J
	q = g
	r = c + 24
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 0 {
		goto k
	}
l:
	c = r
	o = h
	g = q
	j = j - 1
	goto h
c:
	*(*int32)(unsafe.Add(a, _consts[97])) = E
	goto e
m:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8424217, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
i:
	h = o
	p = g
	q = g + 1
	r = c + 16
	goto j
k:
	if s == 10 {
		goto n
	}
	k = c
o:
	if h == 0 {
		goto p
	}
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
b:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y != 0 {
		goto c
	}
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 1 {
		goto m
	}
	k = t + 8
	goto o
p:
	m.StepsLeft = b - 1
	e = Fn4355(m, p)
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
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, p, C, D, E, e, F, G, H, q, I, J, K, f, L int32
	var N, O, r, P, Q, R, g, S, T, U, s, V, W, X, h, Y int32
	var Z, t, c, i, u, j, v, k, aa, ab, ac, d, l, w, n, x int32
	var y, z, ad, ae, af, o, ag int32
	var ah, ai, aj, ak int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+65)))
	if B != 0 {
		goto b
	}
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if H != 0 {
		goto d
	}
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	if O != 0 {
		goto f
	}
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if U != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if t != 0 {
		goto j
	}
	k = 0
k:
	m.StepsLeft = b - 1
	aa = Fn2981(m, A, k, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ac != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if y != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return aa
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == C {
		goto p
	}
	e = p
q:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 16
	goto c
p:
	m.StepsLeft = b - 1
	Fn4333(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = E
		goto q
	}
a:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == I {
		goto r
	}
	f = q
s:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 16
	goto e
r:
	m.StepsLeft = b - 1
	Fn4333(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = K
	goto s
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == P {
		goto t
	}
	g = r
u:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 16
	goto g
t:
	m.StepsLeft = b - 1
	Fn4333(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = R
	goto u
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == V {
		goto v
	}
	h = s
w:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(h))) = ak
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 16
	goto i
v:
	m.StepsLeft = b - 1
	Fn4333(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = X
	goto w
j:
	i = t
	j = 0
	c = i
	u = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if v != 0 {
		i = v
		j = c
		c = i
		u = j
		goto x
	}
	k = c
	goto k
l:
	l = k
	n = 0
	d = l
	w = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	if x != 0 {
		l = x
		n = d
		d = l
		w = n
		goto y
	}
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == ad {
		goto z
	}
	o = z
A:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 16
	goto o
z:
	m.StepsLeft = b - 1
	Fn4333(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = af
	goto A
}
func Fn2680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, c, v, J, w, K, k, d, L, N, g, O, x, y, l int32
	var n, z, A, P, Q, B, h, C, i, D, R, o, E, S, p, q int32
	var r, s, t, T, U, V, W, e, X, Y, Z, aa, ab, F, G, ac int32
	var ad, ae, u, af, H, ag, ah int32
	var j int64
	f = 0
	I = m.G0
	c = I - 32
	m.G0 = c
	v = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != v {
		goto f
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto g
	}
	o = d
h:
	E = 1
	if o == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = 3
	q = E
	r = k
	s = S + 16
	t = 0
d:
	m.StepsLeft = b - 1
	Fn2807(m, p, q, s, t, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	if U != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if X == 2 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	Fn4551(m, Z, 8508503, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
f:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		p = v
		q = f
		r = f
		s = f
		t = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if g == d {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if O&1 != 0 {
		goto m
	}
	B = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(h == d)
	if h == d {
		i = C
		goto c
	}
	if h != 0 {
		B = h
		goto n
	}
	i = C
c:
	D = i
o:
	if D != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[98]))
	o = R
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if x == 0 {
		goto p
	}
	y = x + 1
	l = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = y - 1
	z = 0
	A = base.B2i32(n != z)
	if n == z {
		i = A
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+284))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	if Q != d {
		y = n
		l = l + 4
		goto q
	}
	i = A
	goto c
p:
	D = 0
	goto o
i:
	p = 9
	q = E
	r = k
	s = f
	t = 18
	goto d
j:
	V = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	Fn4551(m, V, 8397675, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+184))
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = F
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	if G != 0 {
		goto s
	}
t:
	ac = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ac
	*(*int32)(unsafe.Add(a, _consts[101])) = e
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	if H&65280 != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn2675(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if Y == 0 {
		goto r
	}
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(G)+180)) = F
	goto t
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	goto v
}
func Fn2693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, t, u, K, v, w, x, L, f, y, N, i, j, k, l int32
	var O, P, n, z, o, p, A, Q, d, q, R, S, T, U, e, B int32
	var C, D, V, r, h, g, E, W, F, X, Y, Z, G, aa, H, ab int32
	var I, ac, ad, ae, af, ag, ah, s int32
	J = m.G0
	c = J - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto g
	}
	w = l0 + 48
	x = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 8 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if t == 1 {
		n = 10170688
		goto d
	}
	y = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 7 {
		goto i
	}
	i = 6
	j = y
	k = x
	l = 2
e:
	m.StepsLeft = b - 1
	Fn2807(m, k, l, 0, i, j)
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
d:
	z = 11252760
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto l
	}
m:
	z = o + 32
	goto j
i:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	n = P
	goto d
g:
	u = 1
	m.StepsLeft = b - 1
	Fn2806(m, u, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		v = 0
		i = v
		j = 0
		k = u
		l = v
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	i = 18
	j = w
	k = x
	l = 1
	goto e
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if e == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B&1 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == d {
		goto c
	}
	if B&4 == 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn2575(m, e, Y, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
f:
	goto n
k:
	d = 0
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A|base.B2i32(Q != 1) != 0 {
		d = A
		goto f
	}
	goto m
o:
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429930, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
c:
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aa != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = ag
s:
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D != 0 {
		goto t
	}
	r = C
u:
	h = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto w
	}
	if d != h {
		goto x
	}
	F = 1
y:
	if F != 0 {
		goto c
	}
	goto q
t:
	V = *(*int32)(unsafe.Add(a, uint32(D)+12))
	r = V
	goto u
x:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = X
	goto v
w:
	g = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 0
	if base.B2i32(g == E)|base.B2i32(r == g) != 0 {
		F = base.B2i32(g != E)
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = W
	goto z
r:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ad = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, f, d, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = ad
	goto s
A:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab + I
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8501216, c+I)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2703(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn2837(m, v, 8466404, c+16)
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
	if g < 0 {
		goto e
	}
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
	Fn4551(m, l, 8484730, l)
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
e:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
c:
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+27)))
	if C&2 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(I) <= uint32(g) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(p) <= uint32(g) {
		goto h
	}
	f = e + g<<4 + 48
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q&65280 == 0 {
		h = f
		goto d
	}
	if q&255 == 10 {
		goto j
	}
	k = f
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
f:
	m.StepsLeft = b - 1
	d = Fn4098(m)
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
	Fn4551(m, 0, 8391962, c)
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
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	if n&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
l:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8452625, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)+56))
	j = 4
	L = *(*int32)(unsafe.Add(a, uint32(i)+44))
	f = e + K<<(uint(j)%32) + L<<(uint(j)%32) + (g-p)<<(uint(j)%32) + 48
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = r + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if O == 0 {
		h = s
		goto d
	}
	k = s
	goto k
}
func Fn2749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, o, z, A, p, B, c, C, q, D, k, f, d, e, r int32
	var s, t, E, g, F, G, H, I, J, K, L, h, u, l, N, O int32
	var n, P, Q, R, v, i, j, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	o = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b - 1
	Fn4434(m, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	k = B * 24
	f = D
	d = q
	e = C + q<<4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R + (d - Q)
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
a:
	w = 24
	k = k - w
	f = f + w
	d = i
	e = j
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	i = d + 1
	j = h + 16
	goto a
c:
	v = 6
	goto d
g:
	r = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == 0 {
		i = d
		j = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if E&11 != l2 {
		i = d
		j = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		i = d
		j = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if F == 0 {
		i = d
		j = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(G) <= uint32(d) {
		goto h
	}
	h = e
	u = s
i:
	if u == 13 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		goto c
	}
	n = g
k:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	v = 262
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I + (d - H)
	m.StepsLeft = b - 1
	Fn4433(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = L + d<<4
	u = K
	goto i
j:
	l = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if N&64 == 0 {
		n = l
		goto k
	}
	goto c
	goto c
}
func Fn2764(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, g, az, aA, aB, t, V, W, u, j, v, k, w, X, aC, aD int32
	var x, Y, Z, aa, y, z, aE, aF, aG, aH, c, aI, ab, aJ, aK, A int32
	var B, aL, ac, C, ad, n, o, aM, ae, aN, aO, af, D, ag, E, F int32
	var aP, G, aQ, aR, ah, aS, aT, H, I, ai, e, d, l, aj, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, f, ak, h, a2, al, J, a3, am, K, a4 int32
	var an, L, a5, ao, N, a6, ap, O, a7, aq, ar, a8, P, as, a9, at int32
	var au, p, ba, Q, bb, bc, R, bd, S, av, be, bf, aw, bg, bh, q int32
	var i, T, bi, U, bj, bk, bl, bm, r, bn, bo, bp, s, ax int32
	_, _, _ = aH, aJ, aT
	ay = m.G0
	g = ay - 16
	m.G0 = g
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	m.StepsLeft = b - 1
	aA = Fn2837(m, az, 8523688, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = 8498167
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if W != 0 {
		goto s
	}
	aa = V
t:
	y = aa
	z = 0
e:
	m.StepsLeft = b - 1
	aE = Fn6049(m, z)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	m.StepsLeft = b - 1
	aG = Fn6049(m, aF)
	a = m.M
	b = m.StepsLeft
	if aE-aG != 0 {
		goto u
	}
	aT = 11250896
	H = 8482683
	I = 4
	ai = 0
	e = 5381
	d = ai
	l = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = I + l
	if 8 <= uint32(aj) {
		goto w
	}
	h = H - l
	switch aj - 1 {
	case 0:
		goto x
	case 1:
		ap = e
		O = h
		goto f
	case 2:
		goto y
	case 3:
		an = e
		L = h
		goto g
	case 4:
		goto z
	case 5:
		al = e
		J = h
		goto h
	case 6:
		goto A
	default:
		P = e
	}
B:
	as = *(*int32)(unsafe.Add(a, _consts[104]))
	a9 = *(*int32)(unsafe.Add(a, _consts[105]))
	at = as + (a9|P)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		goto D
	}
	p = au + as
	ba = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ba != P|-2147483648 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if Q == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bb != I {
		goto c
	}
	m.StepsLeft = b - 1
	bc = Fn6131(m, Q+16, H, I)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		R = p
		goto i
	}
c:
	at = p + 12
	goto C
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if av != 0 {
		goto E
	}
F:
	aw = *(*int32)(unsafe.Add(a, _consts[106]))
	bg = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	q = bh
	i = base.B2i32(av != 0)
	T = bg * 24
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto H
	}
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	u = t + 17
	j = V
	v = 4
	k = W
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = 0
	if base.B2i32(w == X)|base.B2i32(v == X) != 0 {
		y = j
		z = k
		goto e
	}
	if k != w {
		goto J
	}
K:
	x = 1
	Y = j + x
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Z != 0 {
		u = u + x
		j = Y
		v = v - x
		k = Z
		goto I
	}
	aa = Y
	goto t
J:
	m.StepsLeft = b - 1
	aC = Fn6049(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn6049(m, w)
	a = m.M
	b = m.StepsLeft
	if aC != aD {
		y = j
		z = k
		goto e
	}
	goto K
u:
	aH = 11250896
	m.StepsLeft = b - 1
	c = Fn4417(m, t, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == 0 {
		goto L
	}
	A = ab
M:
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	aL = *(*int32)(unsafe.Add(a, _consts[105]))
	ac = *(*int32)(unsafe.Add(a, uint32(B+(aL|A)<<2)))
	if ac == -1 {
		goto l
	}
	C = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ad == c {
		E = C
		goto m
	}
	n = C
	o = ad
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aM != A) != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae != aN {
		goto n
	}
	m.StepsLeft = b - 1
	aO = Fn6131(m, o+16, c+16, ae)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		E = n
		goto m
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if af == -1 {
		goto l
	}
	D = af + B
	ag = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ag != c {
		n = D
		o = ag
		goto N
	}
	E = D
m:
	F = E
O:
	if F != 0 {
		goto P
	}
	G = 0
Q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aQ&64 != 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = aR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
o:
	if G != 0 {
		S = G
		goto k
	}
	goto j
L:
	m.StepsLeft = b - 1
	aJ = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = aK
	goto M
l:
	F = 0
	goto O
P:
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aP
	goto Q
R:
	if R == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bd
	goto k
w:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[111]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))))
	f = 33
	ak = 8
	e = aU + (aV+(aW+(aX+(aY+(aZ+(a0+(a1+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + ak
	l = l - ak
	goto v
p:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	P = a8 + aq*33
	goto B
f:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aq = a7 + ap*33
	ar = O + 1
	goto p
q:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ap = a6 + ao*33
	O = N + 1
	goto f
g:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ao = a5 + an*33
	N = L + 1
	goto q
r:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = a4 + am*33
	L = K + 1
	goto g
h:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	am = a3 + al*33
	K = J + 1
	goto r
A:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))))
	al = a2 + e*33
	J = H - l + 1
	goto h
x:
	aq = e
	ar = h
	goto p
y:
	ao = e
	N = h
	goto q
z:
	am = e
	K = h
	goto r
i:
	goto R
D:
	R = 0
	goto i
E:
	m.StepsLeft = b - 1
	be = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	goto F
H:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if bi == 0 {
		s = i
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bj != 1 {
		s = i
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if bk != S {
		s = i
		goto d
	}
	if i == 0 {
		goto S
	}
T:
	r = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bn&64 == 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn2861(m, l1, r)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	s = 1
d:
	ax = 24
	q = q + ax
	i = s
	T = T - ax
	goto G
S:
	m.StepsLeft = b - 1
	bl = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bl
	goto T
U:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bo + 1
	goto V
}
func Fn2794(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c, e, as, D, E, F, G, at, H, au, av, I, u, aw, f int32
	var g, J, ax, v, K, L, ay, N, az, O, P, n, o, Q, w, R int32
	var aA, S, aB, aC, T, x, aD, U, aE, V, aF, aG, aH, aI, aJ, j int32
	var W, d, aK, p, aL, q, aM, X, r, aN, y, h, Y, Z, aa, ab int32
	var z, ac, ad, ae, A, af, ag, aO, k, i, l, aP, ah, ai, aQ, aR int32
	var aS, aj, ak, s, B, aT, t, aU, aV, aW, aX, al, C, aY, am, an int32
	var aZ, a0, ao, a1, a2, a3, a4, ap, aq, a5, a6, a7 int32
	var a8, a9 int64
	ar = m.G0
	c = ar - 32
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn2630(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E == D {
		goto e
	}
	F = e + 32
	G = E << 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if at&2 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if H == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[115]))
	av = *(*int32)(unsafe.Add(a, uint32(au+H)))
	I = av
h:
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aw != 1 {
		goto i
	}
	n = u
	o = F
	Q = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = a9
	w = 16
	R = Q - w
	if R != 0 {
		n = n + w
		o = o + w
		Q = R
		goto j
	}
e:
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	if aA != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
l:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	if T != x {
		goto m
	}
	V = x
n:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+120))
	m.StepsLeft = b - 1
	Fn2779(m, V, e, 5, aG, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[117]))
	if aI != l0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	if j != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	W = Fn4103(m)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto s
	}
	d = 8519145
t:
	if d&3 == 0 {
		h = d
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aK == 0 {
		goto u
	}
	p = d + 1
	if p&3 == 0 {
		h = p
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aL == 0 {
		k = p
		goto c
	}
	q = d + 2
	if q&3 == 0 {
		h = q
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM == 0 {
		k = q
		goto c
	}
	X = 3
	r = d + X
	if r&X == 0 {
		h = r
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aN == 0 {
		k = r
		goto c
	}
	y = d + 4
	if y&3 != 0 {
		k = y
		goto c
	}
	h = y
b:
	Y = h - 5
	Z = h - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	z = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = z
		goto v
	}
	ae = ab
	A = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aO != 0 {
		ae = ag
		A = A + af
		goto w
	}
	k = ag
c:
	i = k - d
x:
	m.StepsLeft = b - 1
	l = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ah = l + 16
	if i != 0 {
		goto y
	}
z:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ah))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	Fn2779(m, ai, e, 3, aR, c+16)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[118]))
	if aj == -1 {
		goto A
	}
	am = aj
B:
	an = am
C:
	ap = an
D:
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	Fn2779(m, 0, e, aq, a6, c+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
f:
	I = l0 + 28
	goto h
i:
	f = u
	g = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	ax = *(*int32)(unsafe.Add(a, uint32(f+J)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(f+K)))
	*(*int32)(unsafe.Add(a, uint32(g+K))) = L
	*(*int32)(unsafe.Add(a, uint32(g+J))) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if L&65280 != 0 {
		goto F
	}
G:
	N = 12
	az = *(*int32)(unsafe.Add(a, uint32(f+N)))
	*(*int32)(unsafe.Add(a, uint32(g+N))) = az
	O = 16
	P = f + O
	if P != u+G {
		f = P
		g = g + O
		goto E
	}
	goto e
F:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	goto G
k:
	S = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	m.StepsLeft = b - 1
	Fn2761(m, c, S, aB<<1&2, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	aD = Fn4407(m, T, x)
	a = m.M
	b = m.StepsLeft
	if aD&1 != 0 {
		goto H
	}
	U = 11250216
I:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aE
	goto n
H:
	U = 11250092
	goto I
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aZ&64 != 0 {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
	ao = 262
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	Fn2779(m, 0, e, 3, a2, c+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[120]))
	ap = a4
	goto D
o:
	aJ = *(*int32)(unsafe.Add(a, _consts[121]))
	if l0 != aJ {
		goto r
	}
	goto p
s:
	d = W + 16
	goto t
u:
	i = 0
	goto x
y:
	base.MemoryCopy(m, ah, d, i)
	goto z
A:
	ak = 11252760
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ak)))
	if s == 0 {
		goto M
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if B != 0 {
		goto N
	}
O:
	ak = s + 32
	goto L
P:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	if aV == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if aW != 149 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aX != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[122]))
	if al != 0 {
		C = al
		goto g
	}
d:
	C = t
g:
	aY = *(*int32)(unsafe.Add(a, uint32(C)+20))
	am = aY
	goto B
M:
	an = 0
	goto C
N:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aT != 1 {
		goto P
	}
	goto O
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(B)+64))
	C = aU
	goto g
J:
	ao = 6
	goto K
}
func Fn2924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, h, c, i, r, s, t, u, d, j, v, k, w, x, e int32
	var l, y, n, z, A, B, C, D, E, F, G, H, I, J, o, K int32
	var L, N, O, p, f int32
	var P, Q float64
	g = 0
	q = m.G0
	h = 32
	c = q - h
	m.G0 = c
	i = l0 & h
	if l0&16 != 0 {
		goto h
	}
i:
	if i == 0 {
		goto f
	}
j:
	m.StepsLeft = b - 1
	F = Fn2824(m, l1, c+16, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = Q
b:
	f = 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
f:
	if l0&64 != 0 {
		goto k
	}
l:
	o = 12
	if l0&o != o {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn2817(m, l1, c+11, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if O != 0 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto b
h:
	if i == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	t = Fn4410(m, s, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch t - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto j
	}
g:
	m.StepsLeft = b - 1
	A = Fn2821(m, l1, c+28, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E != 0 {
		f = g
		goto c
	}
	goto i
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	P = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = P
	goto b
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto e
	}
	if j&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
r:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
k:
	m.StepsLeft = b - 1
	I = Fn2828(m, l1, c+12, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	goto l
m:
	p = 3
	goto n
}
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, S, T, w, U, d, V, W, X, Y, h, Z, aa, x, ab int32
	var y, ac, ad, ae, af, p, e, z, ag, A, B, q, r, C, D, ah int32
	var ai, E, i, F, j, G, aj, H, s, k, ak, al, I, am, J, an int32
	var ao, ap, aq, t, f, ar, K, L, u, v, N, O, as, at, P, l int32
	var Q, n, R, c int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&4194304 != 0 {
		goto f
	}
	if g&32768 != 0 {
		goto g
	}
	H = 0
h:
	if H != 0 {
		c = 1
		goto a
	}
	s = 0
	if g&16777216 == s {
		c = s
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(k)+4)))
	if ak&32 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ap = Fn4081(m, k, l0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	t = ap
j:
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
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if ar&1 != 0 {
		goto l
	}
	P = l2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(P)+8))
	Q = base.B2i32(l == f)
	if l == f {
		n = Q
		goto c
	}
	if l != 0 {
		P = l
		goto m
	}
	n = Q
c:
	R = n
n:
	c = R
a:
	m.StepsLeft = a
	return c
f:
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g&524288 != 0 {
		goto o
	}
	w = o + 4
	U = *(*int32)(unsafe.Add(b, uint32(o)))
	d = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(w+U<<3) {
		goto q
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	m.StepsLeft = a
	return int32(uint32(aj)>>7) & base.B2i32(l0 == l2)
o:
	m.StepsLeft = a - 1
	S = Fn4080(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = a
		return S
	}
b:
	m.StepsLeft = a
	return 0
q:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d+6))))
	if V&8 != 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if Z&32 != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	ae = Fn4081(m, h, l0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	p = ae
t:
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
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if ag&1 != 0 {
		goto v
	}
	E = l2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = base.B2i32(i == e)
	if i == e {
		j = F
		goto d
	}
	if i != 0 {
		E = i
		goto w
	}
	j = F
d:
	G = j
x:
	if G != 0 {
		c = z
		goto a
	}
e:
	d = d + 8
	goto p
r:
	W = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	X = Fn4080(m, l0, W, l2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto e
	}
	m.StepsLeft = a
	return 1
s:
	aa = *(*int32)(unsafe.Add(b, _consts[123]))
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(int32(uint32(x-1)>>2)) < uint32(aa) {
		goto y
	}
z:
	m.StepsLeft = a - 1
	ac = Fn4115(m, h, 0, 128)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	p = ac
	goto t
y:
	ab = *(*int32)(unsafe.Add(b, _consts[115]))
	y = *(*int32)(unsafe.Add(b, uint32(ab+x)))
	if y != 0 {
		e = y
		goto u
	}
	goto z
v:
	A = *(*int32)(unsafe.Add(b, uint32(l2)+268))
	if A == 0 {
		goto A
	}
	B = A + 1
	q = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = B - 1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		j = D
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+284))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+q)))
	if ai != e {
		B = r
		q = q + 4
		goto B
	}
	j = D
	goto d
A:
	G = 0
	goto x
g:
	H = base.B2i32(l0 == l2)
	goto h
i:
	al = *(*int32)(unsafe.Add(b, _consts[123]))
	I = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(int32(uint32(I-1)>>2)) < uint32(al) {
		goto C
	}
D:
	m.StepsLeft = a - 1
	an = Fn4115(m, k, 0, 128)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	t = an
	goto j
C:
	am = *(*int32)(unsafe.Add(b, _consts[115]))
	J = *(*int32)(unsafe.Add(b, uint32(am+I)))
	if J != 0 {
		f = J
		goto k
	}
	goto D
l:
	K = *(*int32)(unsafe.Add(b, uint32(l2)+268))
	if K == 0 {
		goto E
	}
	L = K + 1
	u = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = L - 1
	N = 0
	O = base.B2i32(v != N)
	if v == N {
		n = O
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(l2)+284))
	at = *(*int32)(unsafe.Add(b, uint32(as+u)))
	if at != f {
		L = v
		u = u + 4
		goto F
	}
	n = O
	goto c
E:
	R = 0
	goto n
}
func Fn2942(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, l, n, g, v, w, o, x, y, z, A, B, C, D int32
	var p, q, E, F, G, h, H, r, I, J, K, i, L, j, d, N int32
	var k, O, P, s, Q, R, S, t, T, u, U, V int32
	e = m.G0
	c = e + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto d
	}
	j = l
	d = f
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N == 1 {
		goto f
	}
	k = 512
g:
	if j != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 16
	m.StepsLeft = b - 1
	Fn4545(m, k, 8523434, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn4337(m, e+-16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn152(m, n, 8496188, 9, 0)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		i = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		i = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	x = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	y = Fn154(m, e+-16, x, g, l, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	B = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+108))
	p = 0
	m.StepsLeft = b - 1
	q = Fn2912(m, A, B, D, p, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if F == 6 {
		goto l
	}
	h = w
m:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if H != 0 {
		goto n
	}
	r = 8581403
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	m.StepsLeft = b - 1
	I = Fn4528(m, 0, 8523159, e+-32)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, e+-16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = I
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = L
	d = i
	goto e
a:
	m.StepsLeft = b
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	h = G
	goto m
n:
	r = 8570457
	goto o
f:
	k = 2
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	s = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P + s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O + s
	m.StepsLeft = b - 1
	Fn4545(m, k, 8523325, e+-48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, g, x, d, c, k, y, l, z, A, n, B, C, o, D int32
	var E, F, p, e, G, q, h, H, r, I, s, J, K, t, L, N int32
	var O, P, Q, i, R, u, S, v, T, U, V, f int32
	_ = O
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	O = Fn4384(m, l0+N, j, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = V
a:
	m.StepsLeft = b
	return f + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = F + k
	m.StepsLeft = b - 1
	e = Fn4609(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = H + 1
	if r != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D&E&512 | 22
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + I
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 262
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		f = l1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	t = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		f = l1
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = l1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + y
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	n = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		f = l1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto j
	}
	f = l1
	goto a
k:
	n = 6
	goto l
b:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, q, d+16, h)
	goto g
h:
	base.MemoryCopy(m, q+h, c+16, r)
	goto i
}
func Fn3036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, z, g, A, B, c, d, l, C, h, D, E, n, F, i int32
	var G, H, I, J, o, e, K, p, j, L, q, N, r, k, O, P int32
	var s, Q, R, t, S, T, U, V, u, v, w, x int32
	_ = T
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 6 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = l + n
	m.StepsLeft = b - 1
	e = Fn4609(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = e + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = L + 1
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I&J&512 | 22
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + N
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	k = r
c:
	v = k
	w = 262
k:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	x = l1
l:
	m.StepsLeft = b
	return x + 28
d:
	v = u
	w = 6
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O == 0 {
		goto m
	}
	s = g
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Q == 0 {
		goto o
	}
	t = f
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	T = Fn4384(m, l0+S, s, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = V
	goto l
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + C
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		u = h
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	k = h
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + F
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		u = i
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	k = i
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, p, d+16, j)
	goto h
i:
	base.MemoryCopy(m, p+j, c+16, q)
	goto j
m:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 11252440
	goto n
o:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 11252440
	goto p
}
func Fn3095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, x, U, y, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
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
	X = Fn3091(m, l0, l1, d, c)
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
	if base.F64_eq(o, p) != 0 {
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
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	if g != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ab
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ae
	goto e
r:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	o = ac
	p = ad
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, q, i, j, k, r, s, t, l, u, n, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, o, p float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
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
	Z = Fn3091(m, l0, l1, d, c)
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn2986(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return ac
e:
	if base.F64_eq(o, p) != 0 {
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
	if e == f {
		g = 1
		goto f
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if L <= 57 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != O {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto q
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	if g != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto t
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ae
	p = base.F64_convert_i32_s(H)
	goto e
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != G {
		goto d
	}
	goto c
r:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(J)
	p = ah
	goto e
s:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	o = af
	p = ag
	goto e
u:
	m.StepsLeft = b - 1
	P = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
n:
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto u
	}
	goto o
q:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto p
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, q, i, j, k, r, s, t, l, u, n, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, o, p float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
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
	Z = Fn3091(m, l0, l1, d, c)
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn2986(m, l0, z)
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
	if base.F64_eq(o, p) != 0 {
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
	if e == f {
		g = 1
		goto f
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if L <= 57 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != O {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto q
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	if g != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto t
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ae
	p = base.F64_convert_i32_s(H)
	goto e
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != G {
		goto d
	}
	goto c
r:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(J)
	p = ah
	goto e
s:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	o = af
	p = ag
	goto e
u:
	m.StepsLeft = b - 1
	P = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
n:
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto u
	}
	goto o
q:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto p
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, x, U, y, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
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
	X = Fn3108(m, l0, l1, d, c)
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
	if base.F64_ne(o, p) != 0 {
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
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	if g == 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ab
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
q:
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ae
	goto e
r:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	o = ac
	p = ad
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, q, i, j, k, r, s, t, l, u, n, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, o, p float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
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
	Z = Fn3108(m, l0, l1, d, c)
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn2986(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return ac
e:
	if base.F64_ne(o, p) != 0 {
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
	if e == f {
		g = 1
		goto f
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if L <= 57 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != O {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto q
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	if g == 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto t
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ae
	p = base.F64_convert_i32_s(H)
	goto e
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == G {
		goto d
	}
	goto c
r:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(J)
	p = ah
	goto e
s:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	o = af
	p = ag
	goto e
u:
	m.StepsLeft = b - 1
	P = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
n:
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto u
	}
	goto o
q:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto p
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, q, i, j, k, r, s, t, l, u, n, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, o, p float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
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
	Z = Fn3108(m, l0, l1, d, c)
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn2986(m, l0, z)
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
	if base.F64_ne(o, p) != 0 {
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
	if e == f {
		g = 1
		goto f
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if L <= 57 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != O {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto q
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	if g == 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto t
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ae
	p = base.F64_convert_i32_s(H)
	goto e
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == G {
		goto d
	}
	goto c
r:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(J)
	p = ah
	goto e
s:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	o = af
	p = ag
	goto e
u:
	m.StepsLeft = b - 1
	P = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
n:
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto u
	}
	goto o
q:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto p
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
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
	if z == 12 {
		goto f
	}
	c = i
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
	if C == 10 {
		goto h
	}
	k = c
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	d = k
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if s&65280 == 0 {
		g = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	g = d
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + O
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if t&65280 != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if V == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	w = W - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return Z + 28
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	c = A
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if D != 0 {
		goto m
	}
	r = j + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if I == 0 {
		d = r
		goto c
	}
	k = r
	goto i
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	G = Fn2966(m, c, h, 1, int32(uint32(F)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		g = G
		goto d
	}
b:
	m.StepsLeft = b
	return 0
j:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3149(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 12 {
		goto e
	}
	c = i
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
	if F == 10 {
		goto g
	}
	l = c
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	f = l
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
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	if n&65280 != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if X == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ab + 28
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	c = D
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if G != 0 {
		goto m
	}
	r = j + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if O == 0 {
		f = r
		goto c
	}
	l = r
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	k = Fn2966(m, c, g, 2, int32(uint32(I)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(k)+4))
		L = *(*int32)(unsafe.Add(a, uint32(k)+8))
		N = *(*int32)(unsafe.Add(a, uint32(k)))
		h = N
		n = L
		v = K
		goto i
	}
b:
	m.StepsLeft = b
	return 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, x, y, c, z, j, A, B, d, C, D, k, E, F, G int32
	var H, r, I, e, f, J, K, g, l, L, s, N, O, t, P, Q int32
	var R, h, S, T, i, n, U, u, V, W, o, X, v, Y, w, Z int32
	var aa, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if x == 0 {
		goto e
	}
	c = q
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A == 12 {
		goto g
	}
	d = j
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if C == 0 {
		h = d
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto i
	}
	e = d
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J == 10 {
		goto k
	}
	g = c
l:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if s&65280 != 0 {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Q&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
e:
	m.StepsLeft = b - 1
	Fn2963(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = 11252440
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	d = B
	goto h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 10 {
		goto p
	}
	i = c
q:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if u&65280 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if E != 0 {
		goto r
	}
	r = k + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if I == 0 {
		h = r
		goto c
	}
	e = r
	goto j
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn2967(m, d, c, 8, int32(uint32(G)>>31))
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	g = K + 8
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	goto n
o:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	i = T + 8
	goto q
}
func Fn3158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, d, x, y, j, z, A, B, C, n, D, e, f, E int32
	var o, k, g, F, G, p, H, I, q, J, K, r, L, N, O, h int32
	var P, s, l, i, Q, R, t, S, T, u, U, V int32
	var W, X int64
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
	if y == 10 {
		goto e
	}
	e = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 10 {
		goto g
	}
	k = c
	g = 0
h:
	W = *(*int64)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if I == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V + 28
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 10 {
		goto k
	}
	l = c
	i = 0
l:
	X = *(*int64)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	if i == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if T == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if z != 0 {
		goto n
	}
	n = j + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if D == 0 {
		h = n
		goto d
	}
	e = n
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn2967(m, d, c, 4, int32(uint32(B)>>31))
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	k = o + 8
	g = o
	goto h
i:
	m.StepsLeft = b - 1
	Fn4605(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	l = s + 8
	i = s
	goto l
m:
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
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
	if A == 10 {
		goto e
	}
	l = f
f:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	c = l
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I == 10 {
		goto g
	}
	n = i
	h = j
h:
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	if h == 0 {
		d = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s == 0 {
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	d = c
a:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + Q
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if u&65280 != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return W + 28
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if B != 0 {
		goto m
	}
	q = k + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if G == 0 {
		c = q
		goto d
	}
	l = q
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	E = Fn2966(m, f, i, 4, int32(uint32(D)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		d = E
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	n = r + 8
	h = r
	goto h
i:
	m.StepsLeft = b - 1
	Fn4605(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	d = c
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3161(m *base.Module, l0 int32, l1 int32) int32 {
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
	if x == 0 {
		goto e
	}
	g = q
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
	if B == 10 {
		goto g
	}
	k = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = k
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J == 10 {
		goto i
	}
	i = g
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if t&65280 == 0 {
		h = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	h = c
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + P
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if u&65280 != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return V + 28
e:
	m.StepsLeft = b - 1
	Fn2963(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 11252440
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C != 0 {
		goto n
	}
	s = j + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if H == 0 {
		c = s
		goto c
	}
	k = s
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	F = Fn2966(m, e, g, 8, int32(uint32(E)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	h = F
	goto d
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	i = K + 8
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	goto l
m:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, l, n, o, p, D, E, f, q, F, g, G, H, h, I, r int32
	var J, s, K, L, N, O, c, t, P, Q, d, R, S, T, u, U int32
	var V, i, v, w, x, W, j, y, X, e, Y, z, Z, aa, k, ab int32
	var A, ac, B, ad, ae, af int32
	var ag int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2963(m, n, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	f = 11252440
	q = E
h:
	if q&255 == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		c = g
		t = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if I == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return af + 56
d:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	d = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, t, l0+C, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	i = 0
	if base.B2i32(V == i)|base.B2i32(d == i) == i {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ab == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	f = o
	q = p
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	t = F
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&65280 == 0 {
		e = d
		goto f
	}
	if v&255 == 10 {
		goto l
	}
	j = d
m:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
	e = j
f:
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(z))) = ag
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if W == 0 {
		e = x
		goto f
	}
	j = x
	goto m
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto f
	}
	if uint32(h) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 3 {
	case 0:
		goto a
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
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = K
p:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N != 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if O != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
e:
	m.StepsLeft = b
	return f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if u == 1 {
		l = i
		goto q
	}
	f = i
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	e = l1 + 28
	goto p
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto a
	}
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4376(m, c)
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
k:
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
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	n = S
	goto u
}
func Fn3340(m *base.Module, l0 int32, l1 int32) int32 {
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
	if h == 3 {
		goto e
	}
	if uint32(h) <= 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 3 {
	case 0:
		goto a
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
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 2
	e = l1 + 28
o:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N != 0 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if P != 1 {
		f = e
		goto d
	}
	l = e
q:
	m.StepsLeft = b - 1
	Q = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	f = Q
d:
	m.StepsLeft = b
	return f
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if q == 1 {
		l = i
		goto q
	}
	f = i
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return u + 28
	}
c:
	m.StepsLeft = b
	return 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = L
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto a
	}
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4376(m, c)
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
j:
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
i:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto r
	}
	n = g
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	n = S
	goto s
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O
}
func Fn3347(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = w - 1
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(n) <= uint32(g) {
		goto d
	}
	o = g
e:
	y = *(*int32)(unsafe.Add(a, uint32(h)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+o<<4)+11)))
	if z&6 == 0 {
		goto c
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
	if uint32(p) <= uint32(g) {
		goto f
	}
	q = g
g:
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r = 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+q<<(uint(r)%32))+11)))
	if G&r != 0 {
		d = l1
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	f = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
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
	Fn4545(m, 8, 8494179, s)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = K
a:
	m.StepsLeft = c
	return d + 28
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	d = l1
	goto a
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if x&64 == 0 {
		goto c
	}
	o = n
	goto e
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if E&64 == 0 {
		goto h
	}
	q = p
	goto g
b:
	m.StepsLeft = c
	return 0
i:
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	t = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto j
	}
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
j:
	m.StepsLeft = c - 1
	Fn4605(m, e)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, c, z, l, g, n, A, o, B, C, D, h, p, q, E int32
	var d, r, s, F, G, e, H, I, t, J, i, K, u, L, v, N int32
	var O, P, j, f, Q, R, S, w, T, U, x, V int32
	var W, X, Y int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = k + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = z - 1
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(n) <= uint32(l) {
		goto d
	}
	o = l
e:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+o<<4)+11)))
	if C&6 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p == 12 {
		goto f
	}
	d = h
	r = p
g:
	if r&255 == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = e
i:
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
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + P
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q == 10 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto a
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if A&64 == 0 {
		goto c
	}
	o = n
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	d = q
	r = E
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	t = G
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w == 0 {
		goto k
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if U == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
	goto a
k:
	m.StepsLeft = b - 1
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, e, r, s, t, u, v, i, w, j, x, y, z, A, B int32
	var g, C, D, E, F, G, H, k, I, l, J, K, n, L, N, O int32
	var P, Q, f, R, S, T, U, V int32
	var c, o, h, p float64
	_, _ = P, T
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch r - 1 {
	case 0:
		goto g
	case 1:
		f = 0
		goto b
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		n = e
		goto d
	default:
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	Fn3443(m, e)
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
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, J)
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
	T = Fn4467(m, S, f, d)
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
	P = Fn4453(m, N, O, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = F
	goto b
j:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto l
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = g
	goto b
g:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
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
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, x)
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
	f = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	goto e
m:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), o)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	p = h
o:
	g = base.I32_trunc_sat_f64_u(p)
	goto e
n:
	p = base.F64_add(base.F64_ceil(h), o)
	goto o
}
func Fn3431(m *base.Module, l0 int32, l1 int32) int32 {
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
	if x&1 != 0 {
		goto d
	}
	if i != 10 {
		c = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		goto e
	}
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
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	m.StepsLeft = b - 1
	P = Fn4465(m, O, c)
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
	Fn2953(m)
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
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, U)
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
	if i == 12 {
		goto f
	}
	d = g
	n = i
g:
	if n == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = h
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if D == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = d
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	d = l
	n = y
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	goto i
b:
	m.StepsLeft = b
	return 0
e:
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = f
	goto a
}
func Fn3471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, f, v, c, w, g, h, x, i, y, z, A, B, j int32
	var C, k, D, E, F, l, n, G, H, I, o, J, K, L, N, O int32
	var p, P, Q, q, R, S, T, U, V, W, X, r, Y, s, Z, e int32
	_ = D
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+252))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g != 0 {
		goto f
	}
	h = c
g:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto i
	}
	o = l
j:
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+X)+8)) = 0
	e = 1
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	h = 0
	goto g
h:
	if c != 0 {
		goto m
	}
	j = g
n:
	if j == 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+F)+8)) = 0
	e = 1
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	j = B
	goto n
q:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
o:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 16
	k = 0
	m.StepsLeft = b - 1
	D = Fn2795(m, k, k, 8438233, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto p
k:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = l3 + Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+Z)+12)) = r
	e = base.B2i32(K != 0)
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+U)+8)) = 0
	e = 1
	goto b
i:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if H != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	o = I
	goto j
s:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3520(m *base.Module, l0 int32, l1 int32) int32 {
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
	if z == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = q
	j = q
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
	if k == 0 {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if O != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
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
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Z + 28
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	e = p
	j = A
	goto g
b:
	m.StepsLeft = b
	return 0
d:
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
	Fn2962(m, d, l, n, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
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
	if d == f {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
i:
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
	Fn4605(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, o, p, q, x, y, r, i, z, A, s, g, B, t, C int32
	var e, j, d, D, E, k, F, G, H, f, I, J, h, K, L, N int32
	var O, P, l, u, n, Q, R, S, T, v, U, V int32
	var W int64
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q == 0 {
		goto e
	}
	r = q
	i = p
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = t
	j = t
h:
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
	if k == 0 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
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
e:
	m.StepsLeft = b - 1
	Fn2963(m, o, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
		r = y
		i = 11252440
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	e = s
	j = B
	goto h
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
	Fn2962(m, d, l, n, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
i:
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
	if d == f {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
j:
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
	Fn4605(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, f, K, L, N, q, O, P, Q, R, S, T int32
	var U, V, r, W, X, e, j, s, Y, t, k, u, g, h, Z, v int32
	var aa, ab, w, l, x, n, y, ac, ad, ae, af, ag, ah, d, ai, aj int32
	var ak, z, al, A, am, B, C, i, an, ao, o int32
	var c, D, p, E float64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch F {
	case 0:
		goto n
	case 1:
		goto f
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
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+180))
	m.StepsLeft = b - 1
	Fn4552(m, ag, l1, 3)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ai&4 != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = A + (am|d)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto d
	}
	i = C + A
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if d == an {
		goto t
	}
g:
	B = i + 12
	goto s
q:
	m.StepsLeft = b - 1
	Fn2954(m, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = ae
	goto b
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4478(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn2956(m, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
o:
	d = 1
	goto b
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if G&64 == 0 {
		goto w
	}
x:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto y
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto z
	}
	f = base.I32_trunc_sat_f64_s(c)
i:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(f)) == 0 {
		goto A
	}
B:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4478(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	goto x
y:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		f = 0
		goto i
	}
a:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	D = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), D)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	E = p
D:
	f = base.I32_trunc_sat_f64_u(E)
	goto i
C:
	E = base.F64_add(base.F64_ceil(p), D)
	goto D
A:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto B
j:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if P == 0 {
		d = f
		goto b
	}
	goto c
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
	goto v
h:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if X != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(s|Y)<<2)))
	if t == -1 {
		goto k
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == e {
		n = k
		goto l
	}
	g = k
	h = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(Z != s) != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != aa {
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn6131(m, h+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		n = g
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto k
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != e {
		g = l
		h = x
		goto E
	}
	n = l
l:
	y = n
F:
	m.StepsLeft = b
	return y
k:
	y = 0
	goto F
G:
	m.StepsLeft = b
	return o
e:
	goto G
d:
	o = 0
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aj) <= uint32(d) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = ak + d<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if al != 0 {
		o = z
		goto e
	}
	goto d
t:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ao == 0 {
		o = i
		goto e
	}
	goto g
	goto g
}
func Fn3757(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 12 {
		goto g
	}
	e = g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 0 {
		goto i
	}
	f = o
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch A - 8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3201(m, e, f, l1, l0)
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
	t = X - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, Y)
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
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	goto h
i:
	m.StepsLeft = b - 1
	Fn2963(m, n, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		f = 11252440
		goto j
	}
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
	if k != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3755(m, h, j, c, l1, l0)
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	r = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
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
	if C == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, f)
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 8 {
		goto l
	}
	q = p + 8
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = D
	goto f
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L == 15 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3325(m, k, P, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
	goto c
}
func Fn3762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, e, u, f, l, n, v, o, g, w, x, y, z, h int32
	var A, B, C, i, d, D, E, j, F, G, H, I, J, K, L, N int32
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
	switch l - 8 {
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
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3201(m, f, e, l1, l0)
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
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, T)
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
	if j != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3755(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	h = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		i = h
		d = h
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
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x
	d = 0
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 15 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3325(m, j, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto d
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, d, v, w, x, j, y, z, A, B, k, l int32
	var n, C, g, o, D, e, h, p, E, i, f, F, G, H, I, J int32
	var K, L, N, O, q, P, Q, R, S, T int32
	_ = L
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
	if w != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k&65280 == 0 {
		e = d
		goto c
	}
	if k&255 == 10 {
		goto g
	}
	g = d
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
	e = g
c:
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
	if h&65280 != 0 {
		goto i
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if G&1 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4411(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != c+16 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+B)+8)) = 0
	goto d
n:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = l + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if C == 0 {
		e = n
		goto c
	}
	g = n
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4409(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3767(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 12 {
		goto g
	}
	e = g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 0 {
		goto i
	}
	f = o
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch A - 8 {
	case 0:
		q = e
		goto c
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3201(m, e, f, l1, l0)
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
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Y + 28
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	goto h
i:
	m.StepsLeft = b - 1
	Fn2963(m, n, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		f = 11252440
		goto j
	}
a:
	m.StepsLeft = b
	return 0
e:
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
	if k != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3765(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	if d == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		d = i
		j = i
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 8 {
		goto l
	}
	q = p + 8
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = D
	goto e
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K == 15 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3327(m, k, N, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 1
	goto f
}
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch A - 8 {
	case 0:
		k = f
		goto c
	default:
	case 2:
		goto g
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
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if V != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if Y != 1 {
		w = u
		goto e
	}
	x = u
k:
	m.StepsLeft = b - 1
	aa = Fn2986(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b
	return aa
f:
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
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = e
	goto a
l:
	m.StepsLeft = b - 1
	h = Fn4358(m, g)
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
	goto f
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = E & 1
	goto a
c:
	g = l0 + y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	l = D
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if B != 8 {
		goto m
	}
	k = j + 8
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W
e:
	m.StepsLeft = b
	return w
n:
	if c == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if Z == 1 {
		x = v
		goto k
	}
	w = v
	goto e
i:
	if s == 34 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto p
	}
	t = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = t
	m.StepsLeft = b
	return l1 + 28
p:
	t = 3
	goto q
j:
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, g, i, j, y, z, e, A, k, B, l, C, D, E, F, h int32
	var G, d, n, o, H, p, I, J, K, L, f, N, O, q, P, c int32
	var Q, R, r, S, s, t, T, u, U, v, w, V, W int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 0 {
		goto f
	}
	e = j
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch A - 8 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if Q != 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if T != 1 {
		v = t
		goto d
	}
	w = t
l:
	m.StepsLeft = b - 1
	V = Fn2986(m, l0, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.StepsLeft = b
	return V
f:
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = 11252440
		goto g
	}
b:
	m.StepsLeft = b
	return 0
e:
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
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = f
	goto a
m:
	m.StepsLeft = b - 1
	h = Fn4358(m, e)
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
	n = h
	goto e
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = E & 1
	goto a
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C != 6 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	n = D
	goto e
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B != 8 {
		goto n
	}
	l = k + 8
	goto c
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
d:
	m.StepsLeft = b
	return v
o:
	if c == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if U == 1 {
		w = u
		goto l
	}
	v = u
	goto d
j:
	if r == 34 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	s = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = s
	m.StepsLeft = b
	return l1 + 28
q:
	s = 3
	goto r
k:
	m.StepsLeft = b
	return l1 + 56
p:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3831(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w&2 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	if o&65280 == 0 {
		goto b
	}
	g = n
f:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn2963(m, p, l0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	h = 11252440
	s = I
h:
	if s&255 == 10 {
		goto i
	}
	d = h
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if j&65280 != 0 {
		goto k
	}
	t = j
l:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
	m.StepsLeft = c - 1
	x = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	Fn4545(m, 8, 8494328, 0)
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
		goto f
	}
	goto b
g:
	h = q
	s = r
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	d = J + 8
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = N
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto n
}
func Fn3880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, n, B, C, D, o, E, p, g, f, F, G, H, I int32
	var J, K, L, N, O, q, P, Q, e, d, R, r, S, i, T, U int32
	var V, W, X, j, Y, Z, k, aa, ab, s, t, u, ac, l, v, ad int32
	var h, ae, w, x, y, af int32
	var ag int64
	_ = K
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = A & -4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn2961(m, c+20, n, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = Q
	d = q
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if R&28 == 0 {
		k = d
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	if r == 0 {
		goto j
	}
	i = r
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i == T {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if U&8 == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+32))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	X = Fn2542(m, W, i)
	a = m.M
	b = m.StepsLeft
	j = X
g:
	if j != 0 {
		k = d
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y == 8 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	k = 11252440
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa))) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ab
	y = 12
o:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = y
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return af + 28
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&65280 == 0 {
		h = d
		goto h
	}
	if s&255 == 10 {
		goto p
	}
	l = d
q:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ad + 1
	h = l
h:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0+w))) = ag
	x = w
	y = ae
	goto o
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = E + n
	g = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if g == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 0 {
		e = f
		d = g
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if G&33554431 == 0 {
		e = f
		d = g
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	K = Fn4173(m, J, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 16
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(D&15-o) {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	S = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	i = S
	goto k
l:
	j = 1
	goto g
m:
	j = 0
	goto g
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = t + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if ac == 0 {
		h = u
		goto h
	}
	l = u
	goto q
}
func Fn3907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, V, d, W, X, Y, f, Z, v, aa, ab, ac, w, ad, x int32
	var y, z, j, k, A, ae, af, B, ag, C, ah, e, D, ai, aj, l int32
	var n, ak, E, o, F, g, h, al, G, am, an, H, p, I, q, r int32
	var ao, J, ap, s, aq, ar, as, at, au, K, av, aw, ax, L, N, ay int32
	var O, t, az, aA, aB, aC, P, i, Q, aD, aE, R, aF, aG, u, aH int32
	var S, aI, T, aJ, aK, aL int32
	_ = ai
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
	switch W - 7 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 10 {
		goto o
	}
	O = d
	t = L
p:
	switch t {
	case 0:
		P = 8464064
		goto d
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	aC = Fn2802(m, t)
	a = m.M
	b = m.StepsLeft
	i = aC
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if ax != 0 {
		goto t
	}
	Q = 8402768
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4553(m, 8457059, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aH == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aI - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aL + 28
m:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	d = aw + 8
	goto j
l:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aa = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, c+28)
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
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[127]))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(w)+268))
	if y == x {
		goto v
	}
	z = y + 1
	j = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = z - 1
	A = 0
	if k == A {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)+284))
	af = *(*int32)(unsafe.Add(a, uint32(ae+j)))
	if af != ad {
		z = k
		j = j + 4
		goto w
	}
x:
	B = base.B2i32(k != A)
y:
	if B == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = ag + 40
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ah)+300))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		goto z
	}
	l = D
A:
	n = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n+(ak|l)<<2)))
	if E == -1 {
		goto g
	}
	o = E + n
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F == e {
		q = o
		goto h
	}
	g = o
	h = F
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(al != l) != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != am {
		goto i
	}
	m.StepsLeft = b - 1
	an = Fn6131(m, h+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		q = g
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	p = H + n
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I != e {
		g = p
		h = I
		goto B
	}
	q = p
h:
	r = q
C:
	if r != 0 {
		goto D
	}
	J = 0
E:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn4111(m, J, f, ap, c+8, s, s, s)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar == 4 {
		goto F
	}
	m.StepsLeft = b - 1
	at = Fn4350(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = at
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	B = 0
	goto y
z:
	m.StepsLeft = b - 1
	ai = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = aj
	goto A
g:
	r = 0
	goto C
D:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	J = ao
	goto E
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = as
	goto G
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	t = ay
	goto p
d:
	i = P
	goto c
r:
	P = 8477836
	goto d
q:
	i = 8481809
	goto c
s:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	i = aB + 16
	goto c
t:
	Q = 8475133
	goto u
}
func Fn3960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, i, j, s, k, t, u, v, w, x, y, z, n, A, o int32
	var B, C, D, e, E, F, f, G, H, g, p, q, I, J, h, d int32
	var K, L, N, O, P, l int32
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&65280 != 0 {
		goto f
	}
g:
	if k&255 != 11 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	x = Fn4107(m, c, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = D
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return l
f:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2147483392
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	f = Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto k
	}
	if p == 1 {
		goto l
	}
	q = l0 + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if I != 0 {
		h = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn2963(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 11252440
b:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	m.StepsLeft = b - 1
	N = Fn152(m, d, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P + 56
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = H + 56
	goto e
k:
	h = l0 + g
	goto b
l:
	h = g
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	goto n
o:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | 4
	goto p
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn6131(m, s+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(C == 0)
e:
	if i != 0 {
		goto i
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	Q = Fn4304(m, P)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	k = Fn4283(m, c+24, f, l2, 0)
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
	if l2 == 1 {
		goto l
	}
	switch l - 84 {
	case 0, 3:
		goto f
	case 1, 2:
		goto b
	default:
	}
	switch l - 93 {
	case 0, 3:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	Fn4249(m, c+24, f, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4219(m, c, p)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	d = Fn4301(m, l0, 81, c+24, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if n == 173 {
		goto o
	}
	h = 3
p:
	switch l2 - 1 {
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
	}
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
c:
	if l3 != 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 1 {
		r = d
		goto g
	}
	m.StepsLeft = b - 1
	Fn4303(m, d, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = d
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return r
x:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8522593, 0)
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
	if p == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4219(m, c, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 1 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if F == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4354(m, c+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	e = Fn4301(m, l0, 80, c, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if j == 173 {
		goto y
	}
	g = 3
z:
	switch l2 - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
d:
	r = e
	goto g
a:
	m.StepsLeft = b
	return 0
y:
	g = 1
	goto z
E:
	O = g*5 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(O)
	goto d
D:
	N = g<<2 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(N)
	goto d
C:
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	L = K + g*3
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(L)
	goto d
B:
	J = g<<1 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(J)
	goto d
A:
	I = g + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(I)
	goto d
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	S = R | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(S)
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 2
	goto b
l:
	switch l - 84 {
	case 0, 3, 9:
		goto f
	case 1:
		goto F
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
F:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U | 2
	goto b
m:
	switch l2 {
	case 0, 3:
		goto G
	default:
	case 5:
		goto H
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	goto n
H:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8470958, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = 1
	goto p
u:
	ag = h*5 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ag)
	goto c
t:
	af = h<<2 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(af)
	goto c
s:
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	ae = ad + h*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ae)
	goto c
r:
	ac = h<<1 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ac)
	goto c
q:
	ab = h + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ab)
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	goto w
}
func Fn4286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, N, O, P, i, j, Q, l, R, x, S, e, T, U, V int32
	var W, c, y, z, X, f, Y, Z, aa, ab, d, n, ac, A, o, p int32
	var q, B, C, D, r, E, s, t, ad, ae, F, af, ag, ah, G, ai int32
	var k, aj, u, ak, al, v, am, w, H, an, I, ao, g, J, ap, aq int32
	var K, ar, as, at, au, av int32
	_, _ = ar, at
	L = m.G0
	h = L - 32
	m.G0 = h
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N != 256 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if P != 64 {
		goto b
	}
	i = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if base.B2i32(uint32(j-512) < 4)|base.B2i32(j == 256) == 0 {
		goto m
	}
	if j == 256 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = Q
	goto l
c:
	m.G0 = h + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4219(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if R != 64 {
		goto b
	}
	x = l + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if S == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	V = Fn4361(m, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if X == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	aa = Fn4361(m, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
g:
	if c == d {
		t = 1
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != ac {
		t = 0
		goto h
	}
	A = 16
	o = 0
	if n == o {
		s = o
		goto i
	}
	p = c + A
	q = d + A
	B = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto q
	}
	s = C - D
i:
	t = base.B2i32(s == 0)
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	if t == 0 {
		goto b
	}
	k = 0
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aj != 256 {
		g = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ak != 64 {
		g = k
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if al != 6 {
		g = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if v == w {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if H != an {
		g = k
		goto d
	}
	I = 16
	m.StepsLeft = b - 1
	ao = Fn6131(m, v+I, w+I, H)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(ao == 0)
d:
	J = g
s:
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn4221(m, h+8, l1, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn4235(m, l0, 31, h+8, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
m:
	if j != 256 {
		goto b
	}
	goto e
n:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		c = e
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	c = e
	goto f
a:
	m.StepsLeft = b
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Y&64 != 0 {
		d = f
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	d = f
	goto g
q:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto p
	}
	s = o
	goto i
r:
	J = 1
	goto s
t:
	K = 0
	m.StepsLeft = b - 1
	ar = Fn4228(m, l0, l1, K, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, n, i, j, A, l, o, p, B, c, C, q, d, e, D int32
	var r, E, F, f, g, G, s, H, h, I, J, K, L, N, O, P int32
	var t, u, Q, k, R, S, T, U, V, v, w, x, W, X, Y, Z int32
	_, _ = W, Y
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z != 6 {
		goto b
	}
	n = l1 + 8
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	j = i + 16
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = A
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto f
	}
	o = l - 1
	p = o + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 58 {
		l = o
		goto e
	}
	c = p
g:
	if uint32(c) <= uint32(j) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if C != 58 {
		goto c
	}
	q = c - j
	d = q - 1
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto h
	}
i:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = F + (q ^ -1)
	m.StepsLeft = b - 1
	g = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	if f != 0 {
		goto j
	}
k:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(H)
	m.StepsLeft = b - 1
	h = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 369
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn4263(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	m.StepsLeft = b - 1
	O = Fn4263(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	t = *(*int32)(unsafe.Add(a, _consts[128]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = u + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	m.StepsLeft = b - 1
	Fn4337(m, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Y = Fn4291(m, l0, l2, 0, l3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	x = 0
	m.StepsLeft = b - 1
	W = Fn4182(m, x, 128, x, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	k = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+26)) = uint8(S)
	T = 59
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(T)
	m.StepsLeft = b - 1
	U = Fn4263(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	v = *(*int32)(unsafe.Add(a, _consts[128]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = w + 4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	goto d
f:
	c = 0
	goto g
a:
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, r, j, d)
	goto i
j:
	base.MemoryCopy(m, s, c+1, f)
	goto k
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d, P, Q, R, c, S, s, t, T, U, i, j, V, u, k int32
	var v, g, h, W, w, X, Y, x, l, y, n, o, e, Z, aa, ab int32
	var ac, z, p, ad, A, ae, q, B, af, ag, C, ah, D, ai, E, r int32
	var aj, ak, al, am, F, an, ao, f, ap, aq, ar, G, as, at, H, I int32
	var J, au, av, K, aw, ax, L, N int32
	_ = T
	O = m.G0
	d = O - 48
	m.G0 = d
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if P != 64 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Q != 6 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn4417(m, R, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto h
	}
	i = t
i:
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(V|i)<<2)))
	if u == -1 {
		goto c
	}
	k = u + j
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == c {
		n = k
		goto d
	}
	g = k
	h = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(W != i) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != X {
		goto e
	}
	m.StepsLeft = b - 1
	Y = Fn6131(m, h+16, c+16, w)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		n = g
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto c
	}
	l = x + j
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != c {
		g = l
		h = y
		goto j
	}
	n = l
d:
	o = n
k:
	if o == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Z != 1 {
		goto l
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+100))
	z = 1
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad == z {
		goto n
	}
	if p&512 != 0 {
		q = z
		goto g
	}
	A = 0
	if p&8192 == A {
		q = A
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+100))
	q = base.B2i32(ae != ac)
g:
	B = q
o:
	if B == 0 {
		goto p
	}
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	D = d + 24
	m.StepsLeft = b - 1
	Fn4219(m, D, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	r = Fn4182(m, E, 118, E, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+25)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if al&64 != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am + 1
	F = 262
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	m.StepsLeft = b - 1
	an = Fn4184(m, d+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l1
s:
	m.G0 = d + 48
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	f = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aq = 61
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+44))
	G = l1 + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if as != 1 {
		goto t
	}
	J = G
u:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+26)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J << 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av&64 != 0 {
		goto v
	}
	K = 262
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	m.StepsLeft = b - 1
	aw = Fn4184(m, d+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
		L = *(*int32)(unsafe.Add(a, _consts[128]))
		N = *(*int32)(unsafe.Add(a, uint32(L)+52))
		*(*int32)(unsafe.Add(a, uint32(L)+52)) = N + 4
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
		goto s
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	T = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = U
	goto i
c:
	o = 0
	goto k
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if aa&2 == 0 {
		goto f
	}
	goto m
n:
	B = int32(uint32(p&8) >> 3)
	goto o
q:
	F = 6
	goto r
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)+56))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(H) < uint32(l1) {
		goto x
	}
	I = l1
y:
	J = at + G - I
	goto u
x:
	I = H
	goto y
v:
	K = 6
	goto w
}
func Fn4369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, h, f, i, j, k, d, e, c, l, n, y, o, p, z int32
	var A, B, C, D, E, F, G, g, q int32
	var r, s, t int64
	var u, H, v, I, J, K, L, N, O, P, Q, R float64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	h = w | x<<4&240
	switch h - 68 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	switch h - 84 {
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
	R = Fn4370(m, Q, base.F64_convert_i32_s(F))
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
	P = Fn4370(m, base.F64_convert_i32_s(D), O)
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
	N = Fn4370(m, K, L)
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
	if 0 <= f {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn4370(m, base.F64_convert_i32_s(A), base.F64_convert_i32_s(f))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto a
i:
	if f == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = 4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = 4
	goto c
k:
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
	if e <= 0 {
		goto n
	}
	if e&1 == 0 {
		goto o
	}
	l = e - 1
	r = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	n = base.I32_wrap_i64(r)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) == n>>31 {
		e = l
		c = n
		goto m
	}
	u = base.F64_convert_i32_s(d)
	m.StepsLeft = b - 1
	H = Fn4370(m, u, base.F64_convert_i32_u(l))
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_mul(u, base.F64_convert_i32_s(c)), H)
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = 4
	goto c
p:
	v = base.F64_convert_i32_s(d)
	m.StepsLeft = b - 1
	I = Fn4370(m, base.F64_mul(v, v), base.F64_convert_i32_u(o))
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
func Fn4421(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, H, b, t, I, J, u, v, K, L, w, N, x, j, O, f int32
	var y, z, A, B, P, Q, R, S, k, T, l, n, o, C, D, E int32
	var p, F, q, d int32
	var G int64
	var r, U, V, W, g, s, h, i float64
	e = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	t = l0 + 16
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 0
	m.StepsLeft = c - 1
	v = Fn4343(m, t, J, b+20, b+8, u, b+28, u)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if v == 0 {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < L {
		goto a
	}
	w = 16
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = 0
	m.StepsLeft = c - 1
	j = Fn4343(m, l1+w, N, b+w, b, x, b+24, x)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if j == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(f == 0)|base.B2i32(f != y) != 0 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(r, U), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(f == 1)&base.F64_gt(r, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
	if base.F64_lt(r, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	z = 5
	A = base.B2i32(v == z)
	B = 0
	if base.B2i32(A == B)&base.B2i32(j != z) == B {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = base.B2i32(R == S)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != T {
		d = e
		goto b
	}
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = t
	o = l1 + 16
	C = k
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == E {
		goto i
	}
	q = D - E
f:
	d = base.B2i32(q == 0)
	goto b
e:
	m.StepsLeft = c
	return 0
g:
	if A == 0 {
		goto j
	}
	if j != 5 {
		goto k
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+8))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(g, s) != 0 {
		h = g
		i = s
		goto d
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto a
	}
	h = g
	i = s
d:
	d = base.F64_eq(h, i)
	goto b
j:
	if y != 0 {
		d = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	h = base.F64_convert_i32_s(P)
	i = V
	goto d
k:
	if f != 0 {
		d = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*float64)(unsafe.Add(a, uint32(b)+8))
	h = W
	i = base.F64_convert_i32_s(Q)
	goto d
i:
	p = 1
	F = C - p
	if F != 0 {
		n = n + p
		o = o + p
		C = F
		goto h
	}
	q = l
	goto f
}
func Fn4446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, l, n, F, t, G, u, H, v, w, I, f, x int32
	var J, K, y, z, L, g, A, N, O, i, B, P, C, Q, d, D int32
	var h, R, j, o, S, T, k, p, U, V, E, q, W int32
	var X int64
	r = *(*int32)(unsafe.Add(a, _consts[129]))
	c = r + l0*12
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 != s {
		goto f
	}
	i = e
g:
	if 4294967293 < uint32(i-1) {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if B == 255 {
		goto c
	}
	P = B - 1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(P)
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C != 255 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(D) < uint32(d) {
		goto j
	}
	h = D
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R&4 != 0 {
		goto l
	}
	k = d
	p = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == h {
		q = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V != 0 {
		E = k
		goto d
	}
	k = k + 1
	p = p + 24
	goto m
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return W
f:
	l = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != l {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	z = y + l0*12
	L = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = L
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != g {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l0
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	i = O
	goto g
o:
	n = r + l*12
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 != F {
		K = *(*int32)(unsafe.Add(a, uint32(n)+8))
		l = K
		goto n
	}
	if 4294967293 < uint32(e-1) {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if t == 255 {
		goto e
	}
	G = t - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(G)
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u != 255 {
		goto r
	}
s:
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	v = *(*int32)(unsafe.Add(a, _consts[129]))
	w = v + l0*12
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = I
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != f {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l0
	goto a
r:
	H = u + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(H)
	goto s
u:
	x = v + f*12
	J = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	m.StepsLeft = b - 1
	Fn4451(m, f)
	a = m.M
	b = m.StepsLeft
	f = J
	goto t
q:
	A = y + g*12
	N = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	m.StepsLeft = b - 1
	Fn4451(m, g)
	a = m.M
	b = m.StepsLeft
	g = N
	goto p
h:
	Q = C + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(Q)
	goto i
j:
	h = d
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	goto a
d:
	q = E
	goto b
l:
	j = d
	o = d<<4 | 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == h {
		q = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+o))))
	if T != 0 {
		E = j
		goto d
	}
	j = j + 1
	o = o + 16
	goto v
}
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, r, L, h, s, N, t, i, u, d, e, O, j, P int32
	var k, l, n, v, w, x, o, y, p, z, q, A, f, B, Q, R int32
	var S, T, U, V, W, X, C, D, Y, E, F, g, G, Z, H, aa int32
	var c, ab, ac, ad int32
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h+(s|N)<<2)))
	if t == -1 {
		goto a
	}
	i = t + h
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == l1 {
		f = i
		goto d
	}
	d = i
	e = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(O != s) != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != P {
		goto e
	}
	k = 0
	if j == k {
		p = k
		goto f
	}
	l = e + 16
	n = l1 + 16
	v = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w == x {
		goto l
	}
	p = w - x
f:
	if p == 0 {
		f = d
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto a
	}
	q = z + h
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A != l1 {
		d = q
		e = A
		goto j
	}
	f = q
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B != 0 {
		goto m
	}
n:
	c = f
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	m.StepsLeft = b
	return c
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	K = Fn4510(m, l1+16, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto h
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&64 == 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + D
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = C * 24
	g = E + F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = E + (G|Z)<<2
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	c = g
	goto o
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S) < uint32(T) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto a
i:
	if r&8 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
l:
	o = 1
	y = v - o
	if y != 0 {
		l = l + o
		n = n + o
		v = y
		goto k
	}
	p = k
	goto f
m:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto n
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X & -17
	goto q
}
func Fn4454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, s, N, h, t, O, u, i, v, d, e, P, j, Q int32
	var k, l, n, w, x, y, o, z, p, A, q, B, c, R, S, r int32
	var C, T, U, V, W, X, Y, Z, aa, D, E, ab, F, G, f, H int32
	var ac, I, ad, g, ae, af, ag int32
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s&12 != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(t|O)<<2)))
	if u == -1 {
		goto a
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		c = i
		goto d
	}
	d = i
	e = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(P != t) != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != Q {
		goto e
	}
	k = 0
	if j == k {
		p = k
		goto f
	}
	l = e + 16
	n = l1 + 16
	w = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x == y {
		goto l
	}
	p = x - y
f:
	if p == 0 {
		c = d
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == -1 {
		goto a
	}
	q = A + h
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != l1 {
		d = q
		e = B
		goto j
	}
	c = q
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R == 12 {
		goto m
	}
	r = c
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto o
	}
p:
	g = r
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	L = Fn4510(m, l1+16, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto h
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&64 == 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + E
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = D * 24
	f = F + G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = F + (H|ac)<<2
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	g = f
	goto q
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(V) < uint32(W) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto a
i:
	if s&8 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
l:
	o = 1
	z = w - o
	if z != 0 {
		l = l + o
		n = n + o
		w = z
		goto k
	}
	p = k
	goto f
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	r = S
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto p
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa & -17
	goto s
}
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, V, W, X, Y, Z, aa, ab, ac, e, x, ad, j, y int32
	var ae, z, k, af, l, A, ag, B, n, ah, o, C, ai, D, E, aj int32
	var F, g, G, ak, H, al, I, J, p, am, q, an, r, s, t, K int32
	var L, N, u, O, v, ao, ap, aq, ar, w, P, as, Q, R, at, au int32
	var av, aw, ax, ay, S, f, T, az, h, aA, aB, aC, U, aD, aE, aF int32
	var aG int64
	c = l1
	i = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(i) {
		goto m
	}
	switch i - 1 {
	case 0:
		goto n
	case 1:
		o = c
		C = d
		goto d
	case 2:
		goto o
	case 3:
		l = c
		A = d
		goto e
	case 4:
		goto p
	case 5:
		j = c
		y = d
		goto f
	case 6:
		goto q
	default:
		F = d
	}
r:
	g = F | -2147483648
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G&12 != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = H + (al|g)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto g
	}
	p = J + H
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if am != g {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if q == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if an != l2 {
		goto a
	}
	r = 0
	if l2 == r {
		v = r
		goto h
	}
	s = q + 16
	t = l1
	K = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == N {
		goto v
	}
	v = L - N
h:
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	V = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	x = 8
	c = c + x
	i = i - x
	d = V + (W+(X+(Y+(Z+(aa+(ab+(ac+d*e)*e)*e)*e)*e)*e)*e)*e
	goto l
i:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	F = aj + D*33
	goto r
d:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	D = ai + C*33
	E = o + 1
	goto i
j:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	C = ah + B*33
	goto d
e:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	B = ag + A*33
	n = l + 1
	goto j
k:
	af = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	A = af + z*33
	goto e
f:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	z = ae + y*33
	k = j + 1
	goto k
q:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = c + 1
	y = ad + d*33
	goto f
n:
	D = d
	E = c
	goto i
o:
	B = d
	n = c
	goto j
p:
	z = d
	k = c
	goto k
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + P
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as + P
	Q = 24
	R = l2&-8 + Q
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if au&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ax = Fn4609(m, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	S = 22
	f = ax
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	T = f + 16
	if l2 != 0 {
		goto y
	}
z:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+T))) = uint8(az)
	h = w*Q + at
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA & -17
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aG
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = (aC | g) << 2
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(U+aD)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aF+U))) = w * 24
	m.StepsLeft = b
	return
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ap) < uint32(aq) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
A:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto g
s:
	if G&8 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
a:
	I = p + 12
	goto t
v:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto u
	}
	v = r
	goto h
w:
	m.StepsLeft = b - 1
	av = Fn4614(m, R)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	S = 150
	f = av
	goto x
y:
	base.MemoryCopy(m, T, l1, l2)
	goto z
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, r, E, ag, p, F, f, i, G, ah, H, b, s, t, ai, aj int32
	var v, I, ak, al, am, an, ao, ap, aq, ar, J, as, at, au, av, d int32
	var K, L, N, w, aw, u, O, ax, q, P, g, j, Q, ay, R, S int32
	var h, e, T, U, V, x, y, W, z, X, Y, k, l, az, aA, Z int32
	var aB, A, B, C, aa, D, ab, ac, n, o, aC, aD, ad, aE, ae int32
	af = m.G0
	r = af - 16
	m.G0 = r
	E = -2
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = l0
	F = ag + 119
	f = E
	i = 0
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = F & 255
	if uint32(G) <= 6 {
		goto n
	}
	H = 0
o:
	b = H + p + 3
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto i
	case 1:
		goto p
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto f
	case 10, 11, 12, 14:
		goto q
	case 21, 26:
		goto r
	case 36, 38, 40, 42, 44:
		goto s
	case 49:
		goto t
	case 51, 52:
		goto i
	default:
	}
	if 2 <= uint32(s-4) {
		goto f
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[130]))))
	b = b + av
	goto c
j:
	m.G0 = r + 16
	m.StepsLeft = c
	return ae
a:
	ae = 0
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ae = o
	goto j
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	ad = aC + (p + aD<<8)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 120 {
		p = ad
		F = 239
		f = n
		i = o
		goto m
	}
	goto u
n:
	ah = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[131])))
	H = ah
	goto o
v:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = d - 127
	L = 0
	if base.B2i32(16 < uint32(K))|base.B2i32(int32(1)<<(uint(K)%32)&102353 == L) == L {
		goto w
	}
	switch d - 48 {
	case 0, 1, 8:
		D = b
		goto g
	case 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto x
	default:
	}
	if base.B2i32(d == 29)|base.B2i32(uint32(d-35) < 2) != 0 {
		C = b
		goto k
	}
	if d == 30 {
		D = b
		goto g
	}
	if d != 41 {
		goto y
	}
	C = b + 2
k:
	if l2 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32(f) <= 4294967293 {
		goto z
	}
	n = 0
	o = aa
	goto d
f:
	goto v
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[130]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = at + (b + au)
	goto c
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ap != 149 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	J = aq + (b + ar<<8)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as != 121 {
		goto f
	}
	b = J + 3
	goto c
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = an + (b + ao<<8) + 4
	goto c
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = al + (b + am<<8)
	goto c
q:
	t = b
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	v = ai + (t + aj<<8)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I == 120 {
		t = v
		goto A
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[130]))))
	b = v + ak
	goto c
w:
	N = r + 12
	w = l2 + (base.B2i32(d == 127) | base.B2i32(d == 131))
	aw = m.G0
	u = aw - 16
	m.G0 = u
	O = -2
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = b
	P = ax + 119
	g = O
	j = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = P & 255
	if uint32(Q) <= 6 {
		goto C
	}
	R = 0
D:
	S = 1
	m.StepsLeft = c - 1
	h = Fn4688(m, R+q+3, S)
	a = m.M
	c = m.StepsLeft
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	T = e - 127
	U = 0
	if base.B2i32(16 < uint32(T))|base.B2i32(S<<(uint(T)%32)&102353 == U) == U {
		goto E
	}
	switch e - 48 {
	case 0, 1, 8:
		z = h
		goto h
	case 2, 3, 4, 5, 7:
		goto b
	case 6:
		goto F
	default:
	}
	if base.B2i32(e == 29)|base.B2i32(uint32(e-35) < 2) != 0 {
		y = h
		goto l
	}
	if e == 30 {
		z = h
		goto h
	}
	if e != 41 {
		goto G
	}
	y = h + 2
l:
	if w == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if uint32(g) <= 4294967293 {
		goto H
	}
	k = 0
	l = W
e:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	Z = az + (q + aA<<8)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aB == 120 {
		q = Z
		P = 239
		g = k
		j = l
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	A = l
I:
	m.G0 = u + 16
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 4294967293 < uint32(B) {
		goto a
	}
	if 4294967293 < uint32(f) {
		goto J
	}
	if base.B2i32(A != i)|base.B2i32(B != f) != 0 {
		goto a
	}
	n = f
	o = i
	goto d
b:
	A = 0
	goto I
C:
	ay = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[131])))
	R = ay
	goto D
E:
	m.StepsLeft = c - 1
	V = Fn4681(m, h, u+12, w+(base.B2i32(e == 127)|base.B2i32(e == 131)))
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 4294967293 < uint32(x) {
		goto b
	}
	if 4294967293 < uint32(g) {
		goto K
	}
	if base.B2i32(V != j)|base.B2i32(x != g) != 0 {
		goto b
	}
	k = g
	l = j
	goto e
K:
	k = x
	l = V
	goto e
H:
	if W != j {
		goto b
	}
	k = g
	l = j
	goto e
h:
	if w == 0 {
		goto b
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if X < 0 {
		goto b
	}
	Y = X & 255
	if 4294967293 < uint32(g) {
		goto L
	}
	if Y == j {
		k = g
		l = j
		goto e
	}
	goto b
F:
	z = h + 2
	goto h
G:
	if e == 43 {
		y = h
		goto l
	}
	goto b
L:
	k = 1
	l = Y
	goto e
J:
	n = B
	o = A
	goto d
z:
	if aa != i {
		goto a
	}
	n = f
	o = i
	goto d
g:
	if l2 == 0 {
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if ab < 0 {
		goto a
	}
	ac = ab & 255
	if 4294967293 < uint32(f) {
		goto M
	}
	if ac == i {
		n = f
		o = i
		goto d
	}
	goto a
x:
	D = b + 2
	goto g
y:
	if d == 43 {
		C = b
		goto k
	}
	goto a
M:
	n = 1
	o = ac
	goto d
}
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, f, y, i, z, A, B, q, C, r, s, g, D, E, F int32
	var j, G, k, H, l, I, J, t, e, K, L, N, n, O, u, P int32
	var d, Q, R, S, h, T, U, o, v, w, V, p, W int32
	x = m.G0
	b = x - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y != 6 {
		goto e
	}
	r = l1
	s = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = r
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		n = l2
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if k&65280 != 0 {
		goto h
	}
	t = k
i:
	e = b + 16
	if t&255 == 6 {
		n = e
		goto b
	}
	m.StepsLeft = c - 1
	K = Fn2830(m, e, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		u = e
		goto c
	}
	m.StepsLeft = c - 1
	Fn2808(m, 2, 4, e)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = e
j:
	if j != b+32 {
		p = o
		goto k
	}
	v = j
	w = o
l:
	m.StepsLeft = c - 1
	Fn4337(m, v)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = w
k:
	if p != b+16 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4337(m, p)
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
m:
	g = b + 32
	m.StepsLeft = c - 1
	D = Fn2830(m, g, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		j = g
		goto g
	}
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, g)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = g
	w = l2
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if i&65280 != 0 {
		goto n
	}
	q = i
o:
	if q&255 != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = b + 32
	s = C
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	q = B
	goto o
a:
	m.StepsLeft = c
	return
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	d = Fn4703(m, P)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = 0
	m.StepsLeft = c - 1
	Fn4706(m, d, S, l0, h, h, h, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U - 1
	o = u
	goto j
b:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	u = n
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = J
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
}
func Fn4726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, c, i, y, z, o, A, j, B, C, D, k, d, p, f int32
	var E, F, G, q, g, r, s, t, l, H, I, u, e, n, J, K int32
	var v, L, N, O, P, Q, R, w, S, T int32
	_, _ = L, O
	h = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l5 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	m.StepsLeft = b - 1
	j = Fn4431(m, A)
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
	d = D
	p = h
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	if E&4 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = G
	g = F
	r = f
	s = d + 24
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 6 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	u = I
	e = 0
j:
	m.StepsLeft = b - 1
	n = Fn4727(m, l1, l2, l3, l4, u, l7, c+28, l8)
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
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if g != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	O = Fn4464(m, j, q, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	if e == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	k = k - 1
	d = s
	p = g
	f = r
	goto f
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return T
e:
	m.StepsLeft = b - 1
	i = Fn4727(m, l1, l2, l3, l4, l5, l7, c+28, l8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z&64 != 0 {
		goto o
	}
	o = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	goto b
o:
	o = 6
	goto p
g:
	q = f
	g = p
	r = f + 1
	s = d + 16
	goto h
i:
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn4358(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	u = l
	e = l
	goto j
k:
	v = 6
	goto l
m:
	m.StepsLeft = b - 1
	L = Fn4455(m, j, g, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, w, x, h, c, g, l, i, y, z, n, e int32
	var f, A, B, C, D, E, j, F, G, o, H, p, I, q, J, r int32
	var K, L, N, O, k int32
	if l0 != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if t&64 == 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = x
	c = l4
	g = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		k = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if l != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	n = z
	e = 0
k:
	m.StepsLeft = b - 1
	f = Fn4703(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B + 1
	m.StepsLeft = b - 1
	C = Fn4749(m, f, c, l2, l3, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E - 1
	j = C
m:
	if e == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	q = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	if p&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	if j == 0 {
		goto e
	}
	r = j
o:
	h = h - 1
	c = r
	g = g + (v<<1&8 ^ 24)
	goto i
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 1
	m.StepsLeft = b - 1
	L = Fn4749(m, d, l4, l2, l3, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O - 1
	k = L
	goto b
f:
	m.StepsLeft = b - 1
	d = Fn4703(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = u + 1
	goto h
j:
	if l == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		n = i
		e = i
		goto k
	}
	k = c
	goto b
q:
	r = c
	goto o
l:
	j = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn4730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, f, B, g, C, D, k, E, F, h, G, H, l, I int32
	var J, i, K, L, n, N, O, j, P, Q, o, R, S, p, q, T int32
	var d, U, V, W, X, Y, Z, aa, r, s, t, u, v, w, x, y int32
	var z, ab int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto e
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	E = Fn2829(m, g, c+12, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		r = g
		s = k
		goto c
	}
g:
	h = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto h
	}
	l = 2
	m.StepsLeft = b - 1
	I = Fn2829(m, h, c+8, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		r = h
		s = l
		goto c
	}
i:
	if f == 2 {
		goto b
	}
	i = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 4 {
		goto j
	}
	n = 3
	m.StepsLeft = b - 1
	N = Fn2822(m, i, c+4, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		p = i
		q = n
		goto k
	}
l:
	if f != 4 {
		goto b
	}
	j = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P == 4 {
		goto m
	}
	o = 4
	m.StepsLeft = b - 1
	R = Fn2822(m, j, c, o)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	p = j
	q = o
k:
	t = p
	u = q
	v = 0
n:
	w = v
	x = t
	y = u
	z = 9
o:
	m.StepsLeft = b - 1
	Fn2807(m, z, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		w = 0
		x = e
		y = e
		z = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
c:
	t = r
	u = s
	v = 4
	goto n
f:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	goto i
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn4703(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4731(m, d, W, l1, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa - 1
	goto d
j:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var T, c, f, n, aL, o, p, U, V, q, W, X, Y, r, g, Z int32
	var aa, s, h, ab, ac, ad, t, u, v, w, ae, af, ag, aM, ah, aN int32
	var i, x, j, aO, y, ai, aj, z, ak, al, am, A, an, ao, ap, B int32
	var aq, ar, as, at, C, D, E, F, au, av, aP, G, H, d, I, aw int32
	var e, aQ, k, J, l, aR, K, ax, ay, L, az, aA, aB, N, aC, aD int32
	var aE, O, aF, aG, aH, aI, P, Q, R, S, aJ, aK, aS int32
	if l2 == 0 {
		T = int32(uint32(l3) >> 3)
		c = l0
		f = l1
		n = T - 1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if 0 <= n {
				aL = *(*int32)(unsafe.Add(a, uint32(c)))
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				p = 1
				U = 572662306
				V = 3
				q = (int32(uint32(o)>>(uint(p)%32))^o)&U*V ^ o
				W = 2
				X = 202116108
				Y = 5
				r = (int32(uint32(q)>>(uint(W)%32))^q)&X*Y ^ q
				g = 4
				Z = 15728880
				aa = 17
				s = (int32(uint32(r)>>(uint(g)%32))^r)&Z*aa ^ r
				h = 8
				ab = 65280
				ac = 257
				ad = (int32(uint32(s)>>(uint(h)%32))^s)&ab*ac ^ s
				t = *(*int32)(unsafe.Add(a, uint32(f+g)))
				u = (int32(uint32(t)>>(uint(p)%32))^t)&U*V ^ t
				v = (int32(uint32(u)>>(uint(W)%32))^u)&X*Y ^ u
				w = (int32(uint32(v)>>(uint(g)%32))^v)&Z*aa ^ v
				ae = (int32(uint32(w)>>(uint(h)%32))^w)&ab*ac ^ w
				af = 16
				*(*int32)(unsafe.Add(a, uint32(c))) = aL ^ (ad&65535 | ae<<(uint(af)%32))
				ag = c + g
				aM = *(*int32)(unsafe.Add(a, uint32(ag)))
				*(*int32)(unsafe.Add(a, uint32(ag))) = aM ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
				c = c + h
				f = f + h
				n = n - p
				continue
			}
			break
			break
		}
		ah = l3 & 7
		aN = m.G0
		i = aN - 16
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		if ah != 0 {
			base.MemoryCopy(m, i+8, l1+l3&-8, ah)
		} else {
		}
		x = 3
		j = l0 + T<<(uint(x)%32)
		aO = *(*int32)(unsafe.Add(a, uint32(j)))
		y = *(*int32)(unsafe.Add(a, uint32(i)+8))
		ai = 1
		aj = 572662306
		z = (int32(uint32(y)>>(uint(ai)%32))^y)&aj*x ^ y
		ak = 2
		al = 202116108
		am = 5
		A = (int32(uint32(z)>>(uint(ak)%32))^z)&al*am ^ z
		an = 4
		ao = 15728880
		ap = 17
		B = (int32(uint32(A)>>(uint(an)%32))^A)&ao*ap ^ A
		aq = 8
		ar = 65280
		as = 257
		at = (int32(uint32(B)>>(uint(aq)%32))^B)&ar*as ^ B
		C = *(*int32)(unsafe.Add(a, uint32(i)+12))
		D = (int32(uint32(C)>>(uint(ai)%32))^C)&aj*x ^ C
		E = (int32(uint32(D)>>(uint(ak)%32))^D)&al*am ^ D
		F = (int32(uint32(E)>>(uint(an)%32))^E)&ao*ap ^ E
		au = (int32(uint32(F)>>(uint(aq)%32))^F)&ar*as ^ F
		av = 16
		*(*int32)(unsafe.Add(a, uint32(j))) = aO ^ (at&65535 | au<<(uint(av)%32))
		aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP ^ (au&-65536 | int32(uint32(at)>>(uint(av)%32)))
	} else {
		G = l1
		H = int32(uint32(l2) >> 3)
		d = l3
		I = l2 & 7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			aw = 8 - I
			if uint32(aw) < uint32(d) {
				e = aw
			} else {
				e = d
			}
			aQ = m.G0
			k = aQ - 16
			*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
			if e != 0 {
				base.MemoryCopy(m, k+8+I, G, e)
			} else {
			}
			J = 3
			l = l0 + H<<(uint(J)%32)
			aR = *(*int32)(unsafe.Add(a, uint32(l)))
			K = *(*int32)(unsafe.Add(a, uint32(k)+8))
			ax = 1
			ay = 572662306
			L = (int32(uint32(K)>>(uint(ax)%32))^K)&ay*J ^ K
			az = 2
			aA = 202116108
			aB = 5
			N = (int32(uint32(L)>>(uint(az)%32))^L)&aA*aB ^ L
			aC = 4
			aD = 15728880
			aE = 17
			O = (int32(uint32(N)>>(uint(aC)%32))^N)&aD*aE ^ N
			aF = 8
			aG = 65280
			aH = 257
			aI = (int32(uint32(O)>>(uint(aF)%32))^O)&aG*aH ^ O
			P = *(*int32)(unsafe.Add(a, uint32(k)+12))
			Q = (int32(uint32(P)>>(uint(ax)%32))^P)&ay*J ^ P
			R = (int32(uint32(Q)>>(uint(az)%32))^Q)&aA*aB ^ Q
			S = (int32(uint32(R)>>(uint(aC)%32))^R)&aD*aE ^ R
			aJ = (int32(uint32(S)>>(uint(aF)%32))^S)&aG*aH ^ S
			aK = 16
			*(*int32)(unsafe.Add(a, uint32(l))) = aR ^ (aI&65535 | aJ<<(uint(aK)%32))
			aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
			*(*int32)(unsafe.Add(a, uint32(l)+4)) = aS ^ (aJ&-65536 | int32(uint32(aI)>>(uint(aK)%32)))
			G = G + e
			H = H + 1
			d = d - e
			I = 0
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn4795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var P, f, g, o, h, p, Q, R, i, c, S, T, U, V, W, X int32
	var q, Y, Z, aa, r, s, ab, ac, ad, ae, af, t, u, ag, aQ, v int32
	var w, x, ah, j, k, y, ai, aj, ak, al, am, an, ao, ap, z, aq int32
	var ar, as, A, at, au, av, aw, ax, B, C, D, E, d, F, ay, e int32
	var aR, G, H, I, az, l, n, J, aA, aB, aC, aD, aE, aF, aG, aH int32
	var K, aI, aJ, aK, L, aL, aM, aN, aO, aP, N, O int32
	if l2 == 0 {
		P = int32(uint32(l3) >> 3)
		f = l0
		g = l1
		o = P - 1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if 0 <= o {
				h = 4
				p = *(*int32)(unsafe.Add(a, uint32(f)))
				Q = 16
				R = int32(uint32(p) >> (uint(Q) % 32))
				i = *(*int32)(unsafe.Add(a, uint32(f+h)))
				c = 8
				S = 65280
				T = (R ^ int32(uint32(i)>>(uint(c)%32))) & S
				U = T<<(uint(c)%32) ^ (i&-65536 | R)
				V = U ^ T
				W = 15728880
				X = 17
				q = (int32(uint32(V)>>(uint(h)%32))^U)&W*X ^ V
				Y = 2
				Z = 202116108
				aa = 5
				r = (int32(uint32(q)>>(uint(Y)%32))^q)&Z*aa ^ q
				s = 1
				ab = 572662306
				ac = 3
				*(*int32)(unsafe.Add(a, uint32(g+h))) = (int32(uint32(r)>>(uint(s)%32))^r)&ab*ac ^ r
				ad = (p ^ i<<(uint(c)%32)) & S
				ae = p&65535 | i<<(uint(Q)%32) ^ ad<<(uint(c)%32)
				af = ae ^ ad
				t = (int32(uint32(af)>>(uint(h)%32))^ae)&W*X ^ af
				u = (int32(uint32(t)>>(uint(Y)%32))^t)&Z*aa ^ t
				*(*int32)(unsafe.Add(a, uint32(g))) = (int32(uint32(u)>>(uint(s)%32))^u)&ab*ac ^ u
				f = f + c
				g = g + c
				o = o - s
				continue
			}
			break
			break
		}
		ag = l3 & 7
		aQ = m.G0
		v = 16
		w = aQ - v
		x = 3
		ah = l0 + P<<(uint(x)%32)
		j = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		k = 8
		y = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = int32(uint32(y) >> (uint(v) % 32))
		aj = 65280
		ak = (int32(uint32(j)>>(uint(k)%32)) ^ ai) & aj
		al = ak<<(uint(k)%32) ^ (j&-65536 | ai)
		am = al ^ ak
		an = 4
		ao = 15728880
		ap = 17
		z = (int32(uint32(am)>>(uint(an)%32))^al)&ao*ap ^ am
		aq = 2
		ar = 202116108
		as = 5
		A = (int32(uint32(z)>>(uint(aq)%32))^z)&ar*as ^ z
		at = 1
		au = 572662306
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = (int32(uint32(A)>>(uint(at)%32))^A)&au*x ^ A
		av = (y ^ j<<(uint(k)%32)) & aj
		aw = y&65535 | j<<(uint(v)%32) ^ av<<(uint(k)%32)
		ax = aw ^ av
		B = (int32(uint32(ax)>>(uint(an)%32))^aw)&ao*ap ^ ax
		C = (int32(uint32(B)>>(uint(aq)%32))^B)&ar*as ^ B
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = (int32(uint32(C)>>(uint(at)%32))^C)&au*x ^ C
		if ag != 0 {
			base.MemoryCopy(m, l1+l3&-8, w+8, ag)
		} else {
		}
	} else {
		D = l1
		E = int32(uint32(l2) >> 3)
		d = l3
		F = l2 & 7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			ay = 8 - F
			if uint32(ay) < uint32(d) {
				e = ay
			} else {
				e = d
			}
			aR = m.G0
			G = 16
			H = aR - G
			I = 3
			az = l0 + E<<(uint(I)%32)
			l = *(*int32)(unsafe.Add(a, uint32(az)+4))
			n = 8
			J = *(*int32)(unsafe.Add(a, uint32(az)))
			aA = int32(uint32(J) >> (uint(G) % 32))
			aB = 65280
			aC = (int32(uint32(l)>>(uint(n)%32)) ^ aA) & aB
			aD = aC<<(uint(n)%32) ^ (l&-65536 | aA)
			aE = aD ^ aC
			aF = 4
			aG = 15728880
			aH = 17
			K = (int32(uint32(aE)>>(uint(aF)%32))^aD)&aG*aH ^ aE
			aI = 2
			aJ = 202116108
			aK = 5
			L = (int32(uint32(K)>>(uint(aI)%32))^K)&aJ*aK ^ K
			aL = 1
			aM = 572662306
			*(*int32)(unsafe.Add(a, uint32(H)+12)) = (int32(uint32(L)>>(uint(aL)%32))^L)&aM*I ^ L
			aN = (J ^ l<<(uint(n)%32)) & aB
			aO = J&65535 | l<<(uint(G)%32) ^ aN<<(uint(n)%32)
			aP = aO ^ aN
			N = (int32(uint32(aP)>>(uint(aF)%32))^aO)&aG*aH ^ aP
			O = (int32(uint32(N)>>(uint(aI)%32))^N)&aJ*aK ^ N
			*(*int32)(unsafe.Add(a, uint32(H)+8)) = (int32(uint32(O)>>(uint(aL)%32))^O)&aM*I ^ O
			if e != 0 {
				base.MemoryCopy(m, D, H+8+F, e)
			} else {
			}
			D = D + e
			E = E + 1
			d = d - e
			F = 0
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn4910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, y, f, h, W, g, z, i, X, Y, A, Z, aa, ab, x int32
	var ac, ad, l, j, B, C, D, ae, af, n, k, E, F, G, H, I int32
	var J, K, o, ag, ah, L, N, ai, aj, O, ak, P, p, al, am, Q int64
	var R, an, ao, S, ap, T, U, d, q, r, s, t, u, v, w, e int64
	V = m.G0
	c = V - 80
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if y != 0 {
		f = y
	} else {
		f = l1 - -64
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(J) {
		h = c + 16
		W = m.G0
		g = W + -64
		m.G0 = g
		z = 64
		base.MemoryCopy(m, h, l1, z)
		i = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(z) <= uint32(i) {
			X = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(g))) = X
			Y = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			A = l1 + 256
			Z = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn4912(m, h, g, Y, A, int32(uint32(i-1)>>6), f, Z)
			a = m.M
			b = m.StepsLeft
			aa = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			ab = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn4915(m, h, A+aa+-64, f+ab-7)
			a = m.M
			b = m.StepsLeft
		} else {
			x = 64 - i
			if x != 0 {
				base.MemoryCopy(m, g, l1+i+448, x)
			} else {
			}
			if i != 0 {
				base.MemoryCopy(m, g+x, l1+256, i)
			} else {
			}
			ac = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn4915(m, h, g, f+ac-7)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = g - -64
		K = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		ad = m.G0
		l = ad - 16
		m.G0 = l
		o = K * -7046029288634856825
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if j != 64 {
				B = f + 11 + j
				C = 8
				ag = *(*int64)(unsafe.Add(a, uint32(B+C)))
				D = h + j
				ah = *(*int64)(unsafe.Add(a, uint32(D+C)))
				L = ag ^ ah
				N = 0
				ai = *(*int64)(unsafe.Add(a, uint32(B)))
				aj = *(*int64)(unsafe.Add(a, uint32(D)))
				O = ai ^ aj
				m.StepsLeft = b - 1
				Fn6173(m, l, L, N, O, N)
				a = m.M
				b = m.StepsLeft
				ak = *(*int64)(unsafe.Add(a, uint32(l)+8))
				o = ak ^ L*O + o
				j = j + 16
				continue
			}
			break
			break
		}
		m.G0 = l + 16
		P = (int64(uint64(o)>>37) ^ o) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(c))) = int64(uint64(P)>>32) ^ P
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		af = m.G0
		n = af - 16
		m.G0 = n
		p = K*-4417276706812531889 ^ -1
		k = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if k != 64 {
				E = f + ae - 11 + k
				F = 8
				al = *(*int64)(unsafe.Add(a, uint32(E+F)))
				G = h + k
				am = *(*int64)(unsafe.Add(a, uint32(G+F)))
				Q = al ^ am
				R = 0
				an = *(*int64)(unsafe.Add(a, uint32(E)))
				ao = *(*int64)(unsafe.Add(a, uint32(G)))
				S = an ^ ao
				m.StepsLeft = b - 1
				Fn6173(m, n, Q, R, S, R)
				a = m.M
				b = m.StepsLeft
				ap = *(*int64)(unsafe.Add(a, uint32(n)+8))
				p = ap ^ Q*S + p
				k = k + 16
				continue
			}
			break
			break
		}
		m.G0 = n + 16
		T = (int64(uint64(p)>>37) ^ p) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(T)>>32) ^ T
	} else {
		H = l1 + 256
		I = base.I32_wrap_i64(J)
		U = *(*int64)(unsafe.Add(a, uint32(l1)+544))
		if base.B2i32(U == 0) == 0 {
			m.StepsLeft = b - 1
			Fn4911(m, c, H, I, U, 10372544)
			a = m.M
			b = m.StepsLeft
		} else {
			m.StepsLeft = b - 1
			Fn4911(m, c, H, I, 0, f)
			a = m.M
			b = m.StepsLeft
		}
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
func Fn4952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, i, c, P, Q, R, j, S, k, T, y, l, U, p, d, z int32
	var A, B, C, q, D, E, F, r, G, H, V, g, I, W, X, J int32
	var Y, s, e, Z, aa, ab, t, ac, ad, ae, af, ag, ah, ai, aj, K int32
	var f, ak, u, al, am, an, v, ao, h, ap, L, N, n, o, w, aq int32
	var ar, x, as, at, au, av int32
	_ = af
	O = m.G0
	i = O - 1024
	m.G0 = i
	m.StepsLeft = a - 1
	c = Fn4943(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	if l5 == 0 {
		s = 0
		goto e
	}
	if l2&3 == 0 {
		d = l2
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if R == 0 {
		goto h
	}
	j = l2 + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if S == 0 {
		g = j
		goto d
	}
	k = l2 + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if T == 0 {
		g = k
		goto d
	}
	y = 3
	l = l2 + y
	if l&y == 0 {
		d = l
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		g = l
		goto d
	}
	p = l2 + 4
	if p&3 != 0 {
		g = p
		goto d
	}
	d = p
c:
	z = d - 5
	A = d - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto i
	}
	F = C
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V != 0 {
		F = H
		r = r + G
		goto j
	}
	g = H
d:
	I = g - l2
k:
	if I != l3 {
		goto l
	}
	X = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	J = Fn2415(m, l2, 8515694, 8, 0, X)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if J != 0 {
		s = J
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
b:
	m.G0 = i + 1024
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8461743, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	e = Fn4953(m, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32, int32))(m, e, l6)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l5 != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn4609(m, K&-8+24)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	u = f + 16
	al = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, u, e)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if l4 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	h = Fn4613(m, v, 2, 24)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = v << 1
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	L = h + 16
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	n = L
	o = u
	w = N
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w != 0 {
		goto p
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(L+N<<1))) = uint8(au)
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	goto b
h:
	I = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8422045, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn2385(m, s, i, 1024)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < t {
		goto q
	}
	m.StepsLeft = a - 1
	af = Fn2379(m, s, 3)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if 0 <= t {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
q:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, e, i, t)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(v+u))) = uint8(ao)
	goto b
p:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(aq)>>4))+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(ar)
	x = 1
	as = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(as&15)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(b, uint32(n+x))) = uint8(at)
	n = n + 2
	o = o + x
	w = w - x
	goto o
}
func Fn4973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, n, L, N, O, P, i, o, Q, v, R, w, S, d, T int32
	var j, U, k, V, x, l, W, p, e, y, z, A, B, q, C, D int32
	var E, r, F, G, X, g, f, h, Y, H, Z, aa, s, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, I, am, J, an, ao, ap, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay, az, aA int32
	_, _, _, _, _, _ = ab, af, an, aq, au, az
	K = m.G0
	c = K - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	i = n - 16
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if Q != 0 {
		goto f
	}
	I = o
g:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	J = 0
	m.StepsLeft = b - 1
	an = Fn2795(m, J, J, 8499790, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = c + 8
	m.StepsLeft = b - 1
	aq = Fn4465(m, ap, t)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	au = Fn4465(m, at, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn2535(m, n)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	az = Fn4465(m, ay, t)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
f:
	v = n - 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R&1 != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d&3 == 0 {
		e = d
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T == 0 {
		goto j
	}
	j = d + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		g = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		g = k
		goto c
	}
	x = 3
	l = d + x
	if l&x == 0 {
		e = l
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 0 {
		g = l
		goto c
	}
	p = d + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
b:
	y = e - 5
	z = e - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	q = z + A
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = q
		goto k
	}
	E = B
	r = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		E = G
		r = r + F
		goto l
	}
	g = G
c:
	f = g - d
m:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	H = h + 16
	if f != 0 {
		goto n
	}
o:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+H))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = c + 8
	m.StepsLeft = b - 1
	ab = Fn4465(m, aa, s)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	af = Fn4465(m, ae, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, i, c+28, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	I = al
	goto g
i:
	w = 0
	m.StepsLeft = b - 1
	Fn2776(m, w, 8499735, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
j:
	f = 0
	goto m
n:
	base.MemoryCopy(m, H, d, f)
	goto o
}
func Fn5022(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, k, l, n, x, y, o, z, A, B, i, C, D int32
	var c, e, E, F, G, g, H, I, f, J, p, q, r, s, K, L int32
	var j, N, h, O, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(k-12)))
	m.StepsLeft = b - 1
	Fn5023(m, d+8, l, A, 8581403)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	h = N
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto i
	}
	t = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto k
	}
l:
	o = 0
	m.StepsLeft = b - 1
	Fn4551(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	if x == y {
		goto b
	}
	goto l
h:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i+C)+16)) = uint8(D)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(E) <= uint32(e) {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4611(m, c, e&-8+24)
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
m:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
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
		goto n
	}
	q = p
o:
	r = q + 1
	if r != 0 {
		goto p
	}
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		j = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L - 1
	j = f
	goto e
n:
	q = e
	goto o
p:
	s = 16
	base.MemoryCopy(m, f+s, c+s, r)
	goto q
i:
	t = 6
	goto j
}
func Fn5069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, g, l, x, y, n, z, A, B, C, D, E int32
	var j, F, G, c, e, H, I, J, h, K, L, f, N, o, p, q int32
	var r, O, P, k, Q, i, R, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if g == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	m.StepsLeft = b - 1
	Fn5024(m, d+8, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	i = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto i
	}
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 0 {
		goto k
	}
l:
	n = 0
	m.StepsLeft = b - 1
	Fn4551(m, n, 8408976, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	if x == y {
		goto b
	}
	goto l
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F)+16)) = uint8(G)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(H) <= uint32(e) {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, c, e&-8+24)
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
m:
	i = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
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
		goto n
	}
	p = o
o:
	q = p + 1
	if q != 0 {
		goto p
	}
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		k = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P - 1
	k = f
	goto e
n:
	p = e
	goto o
p:
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
	goto q
i:
	s = 6
	goto j
}
func Fn5153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, c, n, y, z, o, A, B, C, D, h, E, F, p int32
	var G, H, I, J, K, d, i, L, N, e, j, O, k, P, Q, q int32
	var R, l, S, T, f, U, r, s, V, g, W, t, X, Y, Z, aa int32
	var u int32
	_ = Z
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if c == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn2842(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 != 0 {
		goto g
	}
	p = h
h:
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2579(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	H = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(c)+104))
	K = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d = K
	i = J * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&4 != 0 {
		goto j
	}
	if j&16 == 0 {
		goto b
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto l
	}
	q = k
m:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	l = q + R<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S == 12 {
		goto n
	}
	f = l
o:
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 0 {
		goto p
	}
	s = U & 33554431
q:
	if s != 0 {
		goto b
	}
	if r == 10 {
		goto r
	}
	g = f
s:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if W != 0 {
		goto t
	}
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Z = Fn4453(m, Y, N, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	u = 24
	d = d + u
	i = i - u
	goto i
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto v
	}
w:
	o = 0
	m.StepsLeft = b - 1
	Fn4551(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
v:
	y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = *(*int32)(unsafe.Add(a, _consts[133]))
	if y == z {
		goto c
	}
	goto w
g:
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)))
	p = F
	goto h
j:
	if j&16 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if O == c {
		goto k
	}
	goto b
l:
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+k)))
	q = Q
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	f = T
	goto o
p:
	s = 0
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	g = V + 8
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	goto u
}
func Fn5159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, k, l, n, x, y, o, z, A, i, B, C, c int32
	var e, D, E, F, g, G, H, f, I, p, q, r, s, J, K, j int32
	var L, h, N, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if l == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5160(m, d+8, l, k-32, 8581403)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	h = L
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto i
	}
	t = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto k
	}
l:
	o = 0
	m.StepsLeft = b - 1
	Fn4551(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	if x == y {
		goto b
	}
	goto l
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B)+16)) = uint8(C)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(D) <= uint32(e) {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4611(m, c, e&-8+24)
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
m:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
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
		goto n
	}
	q = p
o:
	r = q + 1
	if r != 0 {
		goto p
	}
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		j = f
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K - 1
	j = f
	goto e
n:
	q = e
	goto o
p:
	s = 16
	base.MemoryCopy(m, f+s, c+s, r)
	goto q
i:
	t = 6
	goto j
}
func Fn5182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, K, L, N, O, f, u, P, Q, v, R, S, w, T, x int32
	var y, U, V, e, W, X, g, k, Y, l, Z, aa, ab, ac, ad, z int32
	var c, A, ae, af, n, o, ag, B, p, C, h, i, ah, D, ai, aj int32
	var E, q, F, r, s, ak, t, j, al, G, H, I, am, an int32
	_ = ae
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	L = Fn2837(m, K, 8523688, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == -1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if f == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if S&1 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if w == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	x = *(*int32)(unsafe.Add(a, uint32(T+w)))
	if x != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	U = Fn2839(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = U
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = X
	k = W * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto n
	}
	n = A
o:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o+(ag|n)<<2)))
	if B == -1 {
		goto e
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == c {
		r = p
		goto f
	}
	h = p
	i = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ah != n) != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != ai {
		goto g
	}
	m.StepsLeft = b - 1
	aj = Fn6131(m, i+16, c+16, D)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		r = h
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == -1 {
		goto e
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != c {
		h = q
		i = F
		goto p
	}
	r = q
f:
	s = r
q:
	if s == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if G&65280 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H&15 != 8 {
		goto s
	}
	I = 0
t:
	if I == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4341(m, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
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
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u != 0 {
		goto v
	}
w:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	if P == Q {
		goto a
	}
	goto w
c:
	e = f + 128
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 0 {
		e = y
		goto d
	}
	goto k
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if Y == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Z != 11 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	ac = Fn2841(m, l, aa, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto a
	}
h:
	z = 24
	g = g + z
	k = k - z
	goto l
n:
	m.StepsLeft = b - 1
	ae = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = af
	goto o
e:
	s = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8412542, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
s:
	I = H & 128
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	goto a
}
func Fn5224(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, i, l, x, y, n, z, A, B, C, j, D int32
	var E, c, e, F, G, H, g, I, J, f, K, o, p, q, r, L int32
	var N, k, O, h, P, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if i == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn5161(m, d+8, A, B+16, 8581403)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[42]))
	h = O
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto i
	}
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 0 {
		goto k
	}
l:
	n = 0
	m.StepsLeft = b - 1
	Fn4551(m, n, 8408976, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	if x == y {
		goto b
	}
	goto l
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j+D)+16)) = uint8(E)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(F) <= uint32(e) {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4611(m, c, e&-8+24)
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
m:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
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
		goto n
	}
	p = o
o:
	q = p + 1
	if q != 0 {
		goto p
	}
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		k = f
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N - 1
	k = f
	goto e
n:
	p = e
	goto o
p:
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
	goto q
i:
	s = 6
	goto j
}
func Fn5322(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, i, l, x, y, n, z, A, B, j, C, D int32
	var c, e, E, F, G, g, H, I, f, J, o, p, q, r, K, L int32
	var k, N, h, O, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if i == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn5267(m, d+8, A+16, i, 8581403)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	h = N
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto i
	}
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 0 {
		goto k
	}
l:
	n = 0
	m.StepsLeft = b - 1
	Fn4551(m, n, 8408976, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	if x == y {
		goto b
	}
	goto l
h:
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(j+C)+16)) = uint8(D)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(E) <= uint32(e) {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4611(m, c, e&-8+24)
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
m:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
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
		goto n
	}
	p = o
o:
	q = p + 1
	if q != 0 {
		goto p
	}
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		k = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L - 1
	k = f
	goto e
n:
	p = e
	goto o
p:
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
	goto q
i:
	s = 6
	goto j
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, j, s, t, u, v, k, w, x, l, y, f, z int32
	var e, A, B, n, C, D, g, E, F, G, H, I, J, K, L, N int32
	var d, O, P, Q, o, R, S, h, p, T, U, V, W, X, Y int32
	_, _, _ = t, E, W
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	i = l1 - 24
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		goto c
	}
	if l2 == 0 {
		goto e
	}
	j = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = Fn256(m, l1, s, i, 8408114, 9, 0, 2, j, l3)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1-36))))
	if v != 0 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if x != 0 {
		goto h
	}
i:
	f = l1 + -64
	if l2 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	e = Fn5335(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1-48)))
	if e == B {
		goto b
	}
	n = l1 - 35
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if C == 1 {
		goto l
	}
	g = 0
m:
	m.StepsLeft = b - 1
	E = Fn4465(m, e, l3)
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
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	j = c
	goto f
a:
	m.StepsLeft = b
	return
g:
	k = 0
	m.StepsLeft = b - 1
	Fn4551(m, k, 8502040, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	goto i
n:
	m.StepsLeft = b - 1
	H = Fn5336(m, c, f, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto o
	}
	m.StepsLeft = b - 1
	d = Fn5335(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1-48)))
	if d == P {
		goto p
	}
	o = l1 - 35
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R == 1 {
		goto q
	}
	h = 0
r:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	W = Fn4467(m, d, V, l3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	if h == 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	goto b
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 1 {
		goto n
	}
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = D
	goto m
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn4552(m, K, l2, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn5337(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
q:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	h = S
	goto r
s:
	m.StepsLeft = b - 1
	Fn4454(m, d, p, l3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5337(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, d, F, aa, ab, G, ac, ad, ae, H, af, i, ag, ah, ai, aj int32
	var ak, c, al, I, am, an, r, e, J, ao, ap, s, t, aq, K, u int32
	var L, k, l, ar, N, as, at, O, v, P, w, n, au, j, av, aw int32
	var ax, ay, az, Q, R, aA, aB, S, aC, T, f, g, x, aD, U, o int32
	var y, aE, aF, p, z, aG, aH, h, A, B, V, aI, aJ, C, D, W int32
	var aK, aL, E, q, X, aM, aN, Y, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY int32
	_, _, _, _, _ = ac, ao, aO, aS, aW
	Z = m.G0
	d = Z - 32
	m.G0 = d
	if l0 == 0 {
		goto e
	}
	F = l1 - 16
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if aa == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = 0
	m.StepsLeft = b - 1
	ac = Fn256(m, l1, ab, F, 8407117, 11, G, 1, l2, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1-36))))
	if ae != 0 {
		goto n
	}
	i = l1 + -64
	m.StepsLeft = b - 1
	ag = Fn5336(m, d+20, i, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto o
	}
	m.StepsLeft = b - 1
	c = Fn5335(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = l1 - 35
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 1 {
		goto p
	}
	r = 0
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e != 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aW = Fn4475(m, c, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
s:
	if r == 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aY != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto b
a:
	m.StepsLeft = b
	return
n:
	H = 0
	m.StepsLeft = b - 1
	Fn4551(m, H, 8502040, H)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn4552(m, aj, l2, 5)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	r = an
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J == 0 {
		goto t
	}
	s = J
u:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(t+(aq|s)<<2)))
	if K == -1 {
		goto f
	}
	u = K + t
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L == e {
		w = u
		goto g
	}
	k = u
	l = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ar != s) != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != as {
		goto h
	}
	m.StepsLeft = b - 1
	at = Fn6131(m, l+16, e+16, N)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		w = k
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == -1 {
		goto f
	}
	v = O + t
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P != e {
		k = v
		l = P
		goto v
	}
	w = v
g:
	n = w
w:
	if n == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if au == 12 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aS = Fn4472(m, c, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn5337(m, d+20)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	ao = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = ap
	goto u
f:
	n = 0
	goto w
x:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az | 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	Q = l1 - 44
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto y
	}
	S = R
z:
	aC = *(*int32)(unsafe.Add(a, _consts[129]))
	T = aC + S*12 + 4
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(g) < uint32(f) {
		goto A
	}
	x = g
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = aD & 4
	if U != 0 {
		goto C
	}
	p = g
	z = g*24 + 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == x {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+z))))
	if aH != 0 {
		h = p
		goto i
	}
	p = p + 1
	z = z + 24
	goto D
y:
	m.StepsLeft = b - 1
	Fn5349(m, c, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = aB
	goto z
j:
	q = i
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if X&33554432 != 0 {
		goto F
	}
	if X&16777216 != 0 {
		goto G
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	Y = base.B2i32(aN == 8)
H:
	if Y != 0 {
		goto I
	}
k:
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
A:
	x = f
	goto B
d:
	goto j
i:
	if uint32(f) <= uint32(h) {
		goto d
	}
	if U != 0 {
		goto J
	}
	C = h
	D = h*24 + 32
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == f-1 {
		goto l
	}
	W = C + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+D))))
	if aL == 0 {
		C = W
		D = D + 24
		goto K
	}
	E = W
m:
	*(*int32)(unsafe.Add(a, uint32(T))) = E
	goto j
C:
	o = g
	y = g<<4 | 8
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == x {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	if aF != 0 {
		h = o
		goto i
	}
	o = o + 1
	y = y + 16
	goto L
l:
	E = f
	goto m
J:
	A = h
	B = h<<4 + 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == f-1 {
		goto l
	}
	V = A + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+B))))
	if aJ == 0 {
		A = V
		B = B + 16
		goto M
	}
	E = V
	goto m
F:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	q = aM + -64
	goto E
G:
	Y = 1
	goto H
I:
	m.StepsLeft = b - 1
	aO = Fn5350(m, i, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, f, n, o, d, ab, p, I, ac, ad, J, ae, A, h, B, af int32
	var K, q, C, ag, ah, r, D, ai, aj, s, L, i, ak, al, c, am int32
	var an, ao, ap, N, aq, ar, O, P, as, at, E, j, F, au, Q, t int32
	var G, av, aw, u, H, ax, ay, v, az, R, S, aA, aB, w, x, T int32
	var aC, U, aD, V, aE, aF, l, y, W, aG, z, aH, X, aI, aJ, aK int32
	var aL, e, aM, aN, aO, aP, aQ, Y, Z, aR, k, aS, aT, aU, g int32
	var aV int64
	_ = as
	aa = m.G0
	f = aa - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = n + -64
	m.StepsLeft = b - 1
	d = Fn5335(m, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	p = n - 44
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == -1 {
		goto m
	}
	J = I
n:
	ae = *(*int32)(unsafe.Add(a, _consts[129]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, uint32(ae+J*12+4)))
	if uint32(h) < uint32(A) {
		goto o
	}
	B = h
p:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = af & 4
	if K != 0 {
		goto q
	}
	r = h
	D = h*24 + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == B {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+D))))
	if aj != 0 {
		s = r
		goto j
	}
	r = r + 1
	D = D + 24
	goto r
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn5349(m, d, o)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	J = ad
	goto n
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am != 1 {
		g = c
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if an == 10 {
		g = c
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n-56))))
	if ao != 8 {
		g = c
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n-37))))
	if ap&3 != 0 {
		g = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == -1 {
		goto s
	}
	O = N
t:
	P = 12
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[129]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(at+O*P+4)))
	if uint32(j) < uint32(E) {
		goto u
	}
	F = j
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = au & 4
	if Q != 0 {
		goto w
	}
	u = j
	H = j*24 + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == F {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+H))))
	if ay != 0 {
		v = u
		goto k
	}
	u = u + 1
	H = H + 24
	goto x
g:
	if i == 0 {
		goto y
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ak != 12 {
		c = i
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	c = al
	goto e
o:
	B = A
	goto p
d:
	i = 0
	goto g
j:
	if uint32(A) <= uint32(s) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 0 {
		goto z
	}
	i = L + s*24
	goto g
q:
	q = h
	C = h<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == B {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+C))))
	if ah != 0 {
		s = q
		goto j
	}
	q = q + 1
	C = C + 16
	goto A
z:
	i = L + s<<4
	goto g
y:
	c = 0
	goto e
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
s:
	m.StepsLeft = b - 1
	Fn5349(m, d, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	O = ar
	goto t
h:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = 0
	aC = m.G0
	U = aC - 16
	m.G0 = U
	aD = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if aD != 0 {
		goto B
	}
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if aE != 0 {
		e = T
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aF == 0 {
		e = T
		goto c
	}
	e = -1
c:
	m.G0 = U + 16
	if e == 0 {
		g = c
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aM&33554431 == 0 {
		g = c
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aN&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	k = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149697
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn2964(m, k+24, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	g = c
	goto a
u:
	F = E
	goto v
f:
	goto h
k:
	if uint32(E) <= uint32(v) {
		goto f
	}
	if Q != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = az + v*24
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if S != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, 0)) = aA
G:
	goto h
w:
	t = j
	G = j<<4 | 8
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == F {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+G))))
	if aw != 0 {
		v = t
		goto k
	}
	t = t + 1
	G = G + 16
	goto H
E:
	*(*int32)(unsafe.Add(a, 0)) = v
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(f+P))) = S
	goto h
I:
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if y&14 == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	if W == 0 {
		goto J
	}
	z = W
K:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aH == z {
		goto i
	}
	if y&8 != 0 {
		goto L
	}
M:
	if y&4 != 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	aL = Fn2542(m, aK, z)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto l
	}
i:
	e = l
	goto c
B:
	m.StepsLeft = b - 1
	V = Fn4428(m, w+84, x)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto I
	}
	goto C
l:
	e = -1
	goto c
J:
	m.StepsLeft = b - 1
	aG = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	z = aG
	goto K
L:
	m.StepsLeft = b - 1
	X = Fn2541(m, z, w, x)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto O
	}
	if y&1 != 0 {
		goto i
	}
	goto M
O:
	e = X
	goto c
N:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aI != w {
		e = 0
		goto c
	}
	goto l
D:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aQ + Y
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + Y
	Z = 0
	m.StepsLeft = b - 1
	Fn4551(m, Z, 8427917, f)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	g = Z
	goto a
}
func Fn5488(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, c, r, k, s, f, t, u, v, w, x, g, y int32
	var h, z, A, l, i, B, j, C, D, n, d, E, F, G, H int32
	_ = w
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if r == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c-40)))
	if f&15 == 0 {
		goto f
	}
	if f&2 != 0 {
		goto g
	}
	if f&4 != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-36)))
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4551(m, k, 8507004, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 16
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	w = Fn2795(m, v, 0, 8559061, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	Fn4354(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(c-72)))
	y = *(*int32)(unsafe.Add(a, uint32(c-68)))
	h = *(*int32)(unsafe.Add(a, uint32(c+-64)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if h&65280 != 0 {
		goto j
	}
	l = h
k:
	if l&255 == 6 {
		goto a
	}
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	l = A
	goto k
h:
	i = *(*int32)(unsafe.Add(a, uint32(c-88)))
	B = *(*int32)(unsafe.Add(a, uint32(c-84)))
	j = *(*int32)(unsafe.Add(a, uint32(c-80)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if j&65280 != 0 {
		goto l
	}
	n = j
m:
	if n&255 != 6 {
		goto c
	}
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	n = D
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn5533(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, j, s, t, u, g, v, w, x, y, z, k, A, B, l int32
	var h, C, e, D, E, n, F, G, f, H, c, I, o, J, K, L int32
	var N, d, O, p, P, Q, R, S int32
	var q int64
	i = l0 - 120
	m.StepsLeft = b - 1
	Fn5447(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if j != 0 {
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-112))))
	if t != 0 {
		goto i
	}
j:
	g = l0 - 48
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 7 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	m.StepsLeft = b - 1
	Fn241(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if y == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0-40)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k&-2 == 2 {
		goto k
	}
	l = k
l:
	if l&-2 != 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if h != 0 {
		goto m
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if e == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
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
	f = l0 - 40
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if c == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn2833(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
f:
	m.StepsLeft = b - 1
	Fn2628(m, l0)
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
g:
	m.StepsLeft = b - 1
	Fn241(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn4337(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4337(m, l0-16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	l = B
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C - 1
	goto n
o:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, q, l, H, r, I, d, J, n, g, s, t, h, u, o int32
	var K, L, v, N, w, O, i, j, x, c, P, y, z, p, A, B int32
	var Q, k, e, f, R, C, S, T, U, D, V, W, X, E, Y, Z int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = q - 4152
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn5543(m, q-4168)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = O
	j = w + 16
b:
	x = 0
	m.StepsLeft = b - 1
	c = Fn1179(m, j, i, x, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto i
	}
	A = p - 1
	B = A + y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Q != 46 {
		p = A
		goto h
	}
	k = B
j:
	if k != 0 {
		goto k
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	E = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	r = 0
	m.StepsLeft = b - 1
	Fn4551(m, r, 8499515, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = base.B2i32(g != 0) & base.B2i32(uint32(g) < uint32(s))
	if t != 0 {
		goto l
	}
	h = n + 16
m:
	if t != 0 {
		goto n
	}
	u = 0
o:
	o = s + u
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		i = o
		j = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		i = o
		j = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = o
	j = h
	goto b
l:
	h = n + g + 17
	goto m
n:
	u = g ^ -1
	goto o
i:
	k = 0
	goto j
k:
	e = z + (k - y ^ -1)
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = f + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	base.MemoryCopy(m, C, k+1, e)
	goto q
}
func Fn5617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, l, C, n, o, h, D, E, F, G, H int32
	var I, J, p, q, K, L, r, N, f, d, O, s, t, P, i, u int32
	var Q, v, j, R, S, e, g, T, w, U, V, W, X, k int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5612(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	A = Fn2387(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = 0
	m.StepsLeft = b - 1
	q = Fn2394(m, J, p, p, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = q
	d = L
h:
	if l3 != 0 {
		e = d
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = 0
	if base.B2i32(O&1 == s)|base.B2i32(d == s) != 0 {
		e = d
		goto b
	}
	t = f + d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	if P != 10 {
		e = d
		goto b
	}
	i = d - 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	u = 0
	if i == u {
		j = u
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t-2))))
	if Q != 13 {
		j = i
		goto d
	}
	v = d - 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	j = v
d:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = S
b:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = g + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(U)
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = X + l2
	k = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
f:
	l = -1
	if l1 != 0 {
		k = l
		goto e
	}
	m.StepsLeft = b - 1
	Fn5618(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = l
	goto e
c:
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = W
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(h+r))) = uint8(N)
	f = h
	d = r
	goto h
g:
	o = 1
	m.StepsLeft = b - 1
	h = Fn4613(m, n+o, o, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	G = Fn2394(m, E, h, F+1, c+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	base.MemoryCopy(m, w, f, e)
	goto j
}
func Fn5642(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, c, l, n, o, L, e, N, p, q, O, P, r, f, s int32
	var g, h, Q, R, t, u, v, i, w, S, T, x, y, z, A, B int32
	var C, D, U, E, F, V, G, j, H, I, k, J, W int32
	d = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto h
	}
	e = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	p = 1
	q = c + 12
	m.StepsLeft = b - 1
	O = Fn2829(m, e, q, p)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		r = q
		goto c
	}
	x = e
	y = p
	z = 4
j:
	A = z
	B = x
	C = 9
	D = y
k:
	m.StepsLeft = b - 1
	Fn2807(m, C, D, 0, A, B)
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
l:
	m.StepsLeft = b - 1
	J = Fn2389(m, I, s+16, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if J < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
e:
	if k != 0 {
		goto l
	}
	goto d
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < 0 {
		goto d
	}
	if uint32(j) < uint32(g) {
		goto n
	}
	H = g
o:
	I = G
	k = H
	goto e
g:
	F = 0
	m.StepsLeft = b - 1
	Fn4551(m, F, 8499515, F)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	E = *(*int32)(unsafe.Add(a, uint32(l-4128)))
	if E != 0 {
		G = E
		goto f
	}
	goto g
h:
	o = 1
	m.StepsLeft = b - 1
	Fn2806(m, o, 2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		A = 0
		B = d
		C = o
		D = d
		goto k
	}
a:
	m.StepsLeft = b
	return
c:
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if n != f {
		goto q
	}
	v = f
r:
	i = *(*int32)(unsafe.Add(a, uint32(l-4128)))
	if i == 0 {
		goto g
	}
	if v != 0 {
		I = i
		k = g
		goto e
	}
	G = i
	goto f
i:
	r = e
	goto c
s:
	w = 2
	m.StepsLeft = b - 1
	S = Fn2822(m, h, c+8, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto p
	}
	x = h
	y = w
	z = 1
	goto j
q:
	h = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch Q - 1 {
	case 0:
		t = 0
		u = f
	default:
		goto s
	case 3:
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	v = u
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	t = R
	u = 0
	goto u
n:
	H = j
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5650(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, v, w, c, k, x, l, y, d, n, z, o, A, B int32
	var e, p, C, q, D, f, r, E, s, F, g, t, G, u, H, I int32
	h = l0 - 4168
	i = *(*int32)(unsafe.Add(a, uint32(l0-4164)))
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
	Fn2628(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0-4152)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch B - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0-4116)))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto e
	}
	if r&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0-4156)))
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	u = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto f
	}
	if t&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn5612(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0-4124)))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	if p&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
m:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn5773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, g, w, x, y, e, z, A, h, B, C, D, i, j, E int32
	var F, d, k, p, G, H, f, q, I, l, J, K, L, n, r, N int32
	var O, P, s, Q, R, S, T, o, t, U, V, W, u, X, Y, Z int32
	_ = S
	v = m.G0
	c = v - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	x = Fn2837(m, w, 8470412, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	e = g - 16
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	Fn5769(m, e, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	i = g - 12
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = F
	k = E
	p = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if h != o {
		goto f
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn2845(m, g, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G&4 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = H
	q = d + 24
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I == 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	S = Fn4452(m, R, f, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	d = q
	k = k - 1
	p = f
	goto d
h:
	f = p
	q = d + 16
	goto i
j:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	n = K + L<<4
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if r&65280 != 0 {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	goto l
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if o != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	goto g
o:
	m.StepsLeft = b - 1
	U = Fn4611(m, t, o<<4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = U
	goto p
}
func Fn5838(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, c, n, L, o, N, p, O, q, r, s, t, P, e, d int32
	var Q, R, S, u, T, U, j, V, W, X, v, Y, w, Z, x, y int32
	var h, aa, ab, f, ac, ad, ae, z, af, ag, ah, ai, aj, ak, al, A int32
	var am, an, k, ao, ap, aq, B, ar, C, as, D, E, i, at, au, g int32
	var av, aw, ax, F, G, ay, az, aA, H, I, aB, aC, aD, aE, J, aF int32
	var aG, aH, aI, aJ int32
	_, _, _, _, _, _ = T, af, am, ay, aF, aI
	l = 0
	K = m.G0
	c = K - 80
	m.G0 = c
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto g
	}
	p = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 7 {
		goto h
	}
	q = 9
	r = p
	s = 6
	t = 1
i:
	m.StepsLeft = b - 1
	Fn2807(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q != 2 {
		goto j
	}
	j = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V&4 != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + (Z|j)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	h = y + w
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j == aa {
		goto m
	}
n:
	x = h + 12
	goto l
g:
	o = 1
	m.StepsLeft = b - 1
	Fn2806(m, o, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		q = n
		r = l
		s = l
		t = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S + 16
	u = 0
	m.StepsLeft = b - 1
	T = Fn2795(m, u, u, 8408612, c - -64)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn2845(m, e, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	if aj != 0 {
		goto p
	}
	k = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao&4 != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (as|k)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto d
	}
	i = E + C
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if k == at {
		goto s
	}
t:
	D = i + 12
	goto r
u:
	if f != 0 {
		goto v
	}
w:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 16
	z = 0
	m.StepsLeft = b - 1
	af = Fn2795(m, z, z, 8408612, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	goto u
c:
	f = 0
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(W) <= uint32(j) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = X + 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Y != 0 {
		f = v
		goto e
	}
	goto c
m:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ab == 0 {
		f = h
		goto e
	}
	goto n
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ac == 7 {
		goto o
	}
	goto w
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al + 16
	A = 0
	m.StepsLeft = b - 1
	am = Fn2795(m, A, A, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	H = 16
	I = e - H
	m.StepsLeft = b - 1
	aB = Fn5839(m, aA, I, l0+H, 1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn5808(m, I, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	if g != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax + F
	G = 0
	m.StepsLeft = b - 1
	ay = Fn2795(m, G, G, 8408612, c+F)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	goto z
d:
	g = 0
	goto f
q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ap) <= uint32(k) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = aq + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ar != 0 {
		g = B
		goto f
	}
	goto d
s:
	au = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if au == 0 {
		g = i
		goto f
	}
	goto t
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av == 7 {
		goto x
	}
	goto B
y:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE + 16
	J = 0
	m.StepsLeft = b - 1
	aF = Fn2795(m, J, J, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5841(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, c, o, K, p, L, q, N, r, s, t, u, O, d, e int32
	var j, P, Q, R, S, T, v, U, V, k, W, X, Y, w, Z, x int32
	var aa, y, z, h, ab, ac, f, ad, ae, af, A, ag, ah, ai, aj, ak int32
	var al, am, B, an, ao, l, ap, aq, ar, C, as, D, at, E, F, i int32
	var au, av, g, aw, ax, ay, G, H, az, aA, aB, aC, aD, aE, aF, I int32
	var aG, aH, aI, aJ int32
	_, _, _, _, _, _ = U, ag, an, az, aG, aI
	n = 0
	J = m.G0
	c = J - 80
	m.G0 = c
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != o {
		goto g
	}
	q = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto h
	}
	r = 9
	s = q
	t = 6
	u = 1
i:
	m.StepsLeft = b - 1
	Fn2807(m, r, u, 0, t, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e - 16
	m.StepsLeft = b - 1
	P = Fn5808(m, j, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R != 2 {
		goto j
	}
	k = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = x + (aa|k)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto c
	}
	h = z + x
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if k == ab {
		goto m
	}
n:
	y = h + 12
	goto l
g:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = o
		s = n
		t = n
		u = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T + 16
	v = 0
	m.StepsLeft = b - 1
	U = Fn2795(m, v, v, 8408612, c - -64)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn2845(m, e, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak != 0 {
		goto p
	}
	l = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ap&4 != 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (at|l)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	i = F + D
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if l == au {
		goto s
	}
t:
	E = i + 12
	goto r
u:
	if f != 0 {
		goto v
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 16
	A = 0
	m.StepsLeft = b - 1
	ag = Fn2795(m, A, A, 8408612, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
e:
	goto u
c:
	f = 0
	goto e
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(X) <= uint32(k) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = Y + 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if Z != 0 {
		f = w
		goto e
	}
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ac == 0 {
		f = h
		goto e
	}
	goto n
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 7 {
		goto o
	}
	goto w
p:
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am + 16
	B = 0
	m.StepsLeft = b - 1
	an = Fn2795(m, B, B, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
x:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aC = Fn5839(m, aB, j, l0+16, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aI = Fn5808(m, j, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	if g != 0 {
		goto A
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay + G
	H = 0
	m.StepsLeft = b - 1
	az = Fn2795(m, H, H, 8408612, c+G)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
f:
	goto z
d:
	g = 0
	goto f
q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aq) <= uint32(l) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ar + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if as != 0 {
		g = C
		goto f
	}
	goto d
s:
	av = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if av == 0 {
		g = i
		goto f
	}
	goto t
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aw == 7 {
		goto x
	}
	goto B
y:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF + 16
	I = 0
	m.StepsLeft = b - 1
	aG = Fn2795(m, I, I, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, q, r, s, e, i, g, h, w, c, x, j, y, z int32
	var t, k, A, d, B, l, u int32
	var f, v int64
	if l2&1327360 != 0 {
		goto b
	}
	n = 3
	o = l2 & n
	p = 0
	if l1&4 != 0 {
		goto e
	}
	q = l1
f:
	r = 0
	if l2&16|(base.B2i32(o == n)|base.B2i32(o == p))|(base.B2i32(q == r)|base.B2i32(l0 == r)) != 0 {
		goto b
	}
	s = l0 + 24
	if uint32(s) < uint32(l0) {
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn6155(m, s)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l0
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	i = e + 24
	if l2&32 == 0 {
		goto i
	}
	if l0 == 0 {
		goto a
	}
	base.MemoryFill(m, i, int32(0), l0)
a:
	m.StepsLeft = a
	return i
b:
	*(*int32)(unsafe.Add(b, _consts[57])) = 28
	m.StepsLeft = a
	return -1
e:
	q = p
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[57])) = 48
	m.StepsLeft = a
	return -1
h:
	*(*int32)(unsafe.Add(b, _consts[57])) = 48
	m.StepsLeft = a
	return -1
i:
	g = l0
	h = i
	f = l4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = m.G0
	c = w - 48
	m.G0 = c
	if f < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = h
	m.StepsLeft = a - 1
	x = m.Wasi_snapshot_preview1.Fd_pread(m, l3, c+40, int32(1), f, c+36)
	b = m.M
	a = m.StepsLeft
	j = x & 65535
	if j != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+36))
	d = A
c:
	m.G0 = c + 48
	if d < 0 {
		goto m
	}
	if d == 0 {
		goto a
	}
	l = g - d
	u = h + d
	v = f + base.I64_extend_i32_u(d)
n:
	if l != 0 {
		g = l
		h = u
		f = v
		goto j
	}
	goto a
k:
	*(*int32)(unsafe.Add(b, _consts[57])) = 28
	d = -1
	goto c
l:
	if j != 76 {
		k = j
		goto d
	}
	m.StepsLeft = a - 1
	y = Fn5984(m, l3, c+8)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		k = 76
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if z&2 != 0 {
		goto o
	}
	t = 8
p:
	k = t
d:
	*(*int32)(unsafe.Add(b, _consts[57])) = k
	d = -1
	goto c
o:
	t = 70
	goto p
m:
	B = *(*int32)(unsafe.Add(b, _consts[57]))
	if B == 27 {
		l = g
		u = h
		v = f
		goto n
	}
	m.StepsLeft = a
	return -1
}
func Fn6010(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, d, C, p, g, D, q, E, F, r, h, G, H, I, e, J int32
	var s, t, i, u, v, j, f, K, w, x, c, L, y, l, N, n int32
	var k, O, z, o int32
	var A int64
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(b, _consts[135])))
	p = C & 1
	if p|p != 0 {
		goto b
	}
	g = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = m.Wasi_snapshot_preview1.Fd_prestat_get(m, g, d+8)
	b = m.M
	a = m.StepsLeft
	q = D & 65535
	if q != 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if F == 0 {
		goto i
	}
j:
	g = g + 1
	goto g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5995(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = a - 1
	Fn5995(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto k
h:
	if q != 8 {
		goto d
	}
	E = 1
	*(*uint8)(unsafe.Add(b, _consts[135])) = uint8(E)
	goto b
i:
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	h = Fn6155(m, r+1)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	G = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, g, h, r)
	b = m.M
	a = m.StepsLeft
	if G&65535 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(h+H))) = uint8(I)
	e = *(*int32)(unsafe.Add(b, _consts[136]))
	J = *(*int32)(unsafe.Add(b, _consts[137]))
	if e == J {
		goto l
	}
m:
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch L - 46 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	l = 0
	m.StepsLeft = a - 1
	N = Fn6144(m, c)
	b = m.M
	a = m.StepsLeft
	n = N + 1
	m.StepsLeft = a - 1
	k = Fn6155(m, n)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(k == l)|base.B2i32(n == l) == l {
		goto q
	}
r:
	if k == 0 {
		o = -1
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[136])) = e + 1
	O = *(*int32)(unsafe.Add(b, _consts[138]))
	z = O + e<<3
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(z))) = k
	o = 0
e:
	m.StepsLeft = a - 1
	Fn6156(m, h)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto c
	}
	goto j
l:
	s = *(*int32)(unsafe.Add(b, _consts[138]))
	t = 8
	if e != 0 {
		goto s
	}
	i = 4
t:
	A = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(i)
	u = base.I32_wrap_i64(A)
	if uint32(t|i) < 65536 {
		j = u
		goto u
	}
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != 0 {
		goto v
	}
	v = u
w:
	j = v
u:
	m.StepsLeft = a - 1
	f = Fn6155(m, j)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f-4))))
	w = 0
	if base.B2i32(K&3 == w)|base.B2i32(j == w) != 0 {
		goto f
	}
	base.MemoryFill(m, f, int32(0), j)
f:
	if f == 0 {
		o = -1
		goto e
	}
	x = e << 3
	if x != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, _consts[137])) = i
	*(*int32)(unsafe.Add(b, _consts[138])) = f
	m.StepsLeft = a - 1
	Fn6156(m, s)
	b = m.M
	a = m.StepsLeft
	goto m
s:
	i = e << 1
	goto t
v:
	v = -1
	goto w
x:
	base.MemoryCopy(m, f, s, x)
	goto y
n:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y == 0 {
		c = c + 1
		goto a
	}
	if y != 47 {
		goto p
	}
	c = c + 2
	goto a
o:
	c = c + 1
	goto a
q:
	base.MemoryCopy(m, k, c, n)
	goto r
}
func Fn6083(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, d, k, v, l, n, g, w, x, J, o, K, L, N, O, p int32
	var P, Q, q, y, z, r, e, A, h, B, C, c, D, i, R, E int32
	var f, s, F, t, u, j, G, S, H int32
	_ = Q
	I = m.G0
	d = I - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	if l3 <= 1 {
		goto a
	}
	k = l3
	v = l0
	l = d | 4
	n = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = v + (0 - l1)
	w = 2
	x = k - w
	J = *(*int32)(unsafe.Add(b, uint32(l4+x<<(uint(w)%32))))
	o = g - J
	m.StepsLeft = a - 1
	K = Fn6125(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 <= K {
		goto d
	}
e:
	m.StepsLeft = a - 1
	p = Fn6125(m, o, g, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = base.B2i32(0 <= p)
	if 0 <= p {
		goto f
	}
	q = g
g:
	*(*int32)(unsafe.Add(b, uint32(l))) = q
	y = 1
	z = n + y
	if 0 <= p {
		goto h
	}
	r = x
i:
	if 1 < r {
		k = r
		v = q
		l = l + 4
		n = z
		goto c
	}
	e = z
j:
	if uint32(e) < 2 {
		goto a
	}
	A = d + e<<2
	*(*int32)(unsafe.Add(b, uint32(A))) = d + 240
	if l1 == 0 {
		goto a
	}
	h = l1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = 256
	if uint32(C) <= uint32(h) {
		goto l
	}
	c = h
m:
	D = 0
	i = base.B2i32(c == D)
	if i == D {
		goto n
	}
o:
	E = e & -2
	f = d
	s = B
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = f + 4
	t = *(*int32)(unsafe.Add(b, uint32(F)))
	if i == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(b, uint32(f))) = c + s
	u = f + 8
	j = *(*int32)(unsafe.Add(b, uint32(u)))
	if i == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(F))) = c + t
	G = E - 2
	if G != 0 {
		E = G
		f = u
		s = j
		goto p
	}
	if e&1 != 0 {
		goto u
	}
v:
	H = h - c
	if H != 0 {
		h = H
		goto k
	}
a:
	m.G0 = d + 496
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	N = Fn6125(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 <= N {
		e = n
		goto j
	}
	goto e
f:
	q = o
	goto g
h:
	r = k - y
	goto i
l:
	c = C
	goto m
n:
	R = *(*int32)(unsafe.Add(b, uint32(A)))
	base.MemoryCopy(m, R, B, c)
	goto o
q:
	base.MemoryCopy(m, s, t, c)
	goto r
s:
	base.MemoryCopy(m, t, j, c)
	goto t
u:
	if i == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(u))) = c + j
	goto v
w:
	S = *(*int32)(unsafe.Add(b, uint32(f+12)))
	base.MemoryCopy(m, j, S, c)
	goto x
}
func Fn6230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, g, w, D, E, F, k, x, l, G, h, y, H, I, n, z int32
	var o, J, i, A, K, L, j, d, e int32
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
	if uint64(N) < uint64(B) {
		Q = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = Q + 1
	} else {
	}
	l = 128 - x
	if uint32(k) < uint32(l) {
		y = 0
		H = x
	} else {
		G = l1 + 80
		if l != 0 {
			base.MemoryCopy(m, x+G, w, l)
		} else {
		}
		m.StepsLeft = b - 1
		Fn4783(m, l1, G)
		a = m.M
		b = m.StepsLeft
		h = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(k) <= uint32(h+127) {
				break
			}
			m.StepsLeft = b - 1
			Fn4783(m, l1, w+h)
			a = m.M
			b = m.StepsLeft
			h = h + 128
			continue
			break
		}
		y = h
		H = 0
	}
	I = k - y
	if I != 0 {
		base.MemoryCopy(m, l1+H+80, w+y, I)
	} else {
	}
	n = 16
	C = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	O = C + base.I64_extend_i32_u(n)<<3
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = O
	z = int32(uint32(base.I32_wrap_i64(C))>>3) & 127
	if uint64(O) < uint64(C) {
		R = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R + 1
	} else {
	}
	o = 128 - z
	if uint32(n) < uint32(o) {
		A = 0
		K = z
	} else {
		J = l1 + 80
		if o != 0 {
			base.MemoryCopy(m, z+J, g, o)
		} else {
		}
		m.StepsLeft = b - 1
		Fn4783(m, l1, J)
		a = m.M
		b = m.StepsLeft
		i = o
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(n) <= uint32(i+127) {
				break
			}
			m.StepsLeft = b - 1
			Fn4783(m, l1, g+i)
			a = m.M
			b = m.StepsLeft
			i = i + 128
			continue
			break
		}
		A = i
		K = 0
	}
	L = n - A
	if L != 0 {
		base.MemoryCopy(m, l1+K+80, g+A, L)
	} else {
	}
	j = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if j != (l2+7)&-8 {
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
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
