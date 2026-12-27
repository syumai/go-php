package p84

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p78"
	"unsafe"
)

func Fn106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, k, u, d, c, v, w, x, g, l, n, y, z, o, A int32
	var B, h, C, D, E, F, i, j, e, p, q, r, G, H, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(t) < 1073741824 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4383(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn4969(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn99(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x + g
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(base.B2i32(l2 != l))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8986440
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	n = Fn105(m, d, g, g, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	z = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(base.B2i32(z == 0))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = E * 24
	j = F
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if p != 0 {
		goto e
	}
	q = e
f:
	r = 24
	i = i - r
	j = j + r
	e = q
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	m.StepsLeft = b - 1
	G = Fn4534(m, h, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	m.StepsLeft = b
	return c
c:
	goto g
e:
	if p != 12 {
		goto c
	}
	q = e + 1
	goto f
}
func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	c = 13435352
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+137)))
	if y != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (E - j) >> 4
	m.StepsLeft = b
	return 0
b:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == n {
		goto h
	}
	d = g
i:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = r + 16
	goto c
h:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		d = p
		goto i
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == t {
		goto j
	}
	e = h
k:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = v
	goto k
f:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == z {
		goto l
	}
	f = i
m:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = D + 16
	goto g
l:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	f = B
	goto m
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, n, o, p, d, h, i, q, r, s, j, t, e, g, u int32
	var k, l, v, w int32
	var x, y int64
	f = m.G0
	c = f + -64
	m.G0 = c
	if l6 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	if l6 == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	y = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
b:
	if l1 != 0 {
		d = l1
		goto c
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p
c:
	if l2 != 0 {
		goto f
	}
g:
	if d != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn3286(m, l3, l4)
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
j:
	if l2 == 0 {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	g = e
d:
	if l0 != 0 {
		goto k
	}
	k = d
l:
	l = 0
	m.StepsLeft = b - 1
	Fn3210(m, g, l0, k, l5, l6, f+-32, l, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return l5
e:
	d = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4471(m, 16, 8506738, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		g = h
		goto d
	}
	goto g
h:
	m.StepsLeft = b - 1
	i = Fn4505(m, d+44, l3, l4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn4471(m, 16, 8504163, f+-48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = u
	goto l
}
func Fn139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, e, i, g, j, k, h, c, x, d, f, l, y, n int32
	var o, z, p, q, A, r, s, B, t int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(i-g) {
		goto c
	}
	j = 32
	k = i - e
	if uint32(k) <= uint32(j) {
		goto d
	}
	h = k
e:
	m.StepsLeft = b - 1
	c = Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	d = c + 16
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = d
	f = l1 + 44
	m.StepsLeft = b - 1
	l = Fn4506(m, f, 8450511, 9)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	o = Fn4506(m, f, 8460313, 12)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	p = 0
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	m.StepsLeft = b - 1
	q = Fn4506(m, f, 8447942, 9)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	m.StepsLeft = b - 1
	s = Fn4506(m, f, 8448091, 11)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
	t = 0
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn4934(m, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = v
		goto a
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 16
	d = g
	goto a
d:
	h = j
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	p = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	r = A
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	t = B
	goto n
}
func Fn156(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, f, j, p, q, k, h, d, g, e, r, s, l, t, c int32
	var u, v, n, w, x, y int32
	var z int64
	i = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == i {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if q&64 != 0 {
		goto e
	}
	k = 1
f:
	h = j - 20
	d = h
	g = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != p+k {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4936(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	k = 2
	goto f
h:
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	l = s - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = l
	if l != 0 {
		goto c
	}
	if l1 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4936(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if c == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	n = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n != 0 {
		goto a
	}
	if l1 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	z = *(*int64)(unsafe.Add(b, uint32(d+4)))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = z
	m.StepsLeft = a - 1
	Fn157(m, f+8, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = d + 20
	g = g + 1
	goto g
j:
	m.StepsLeft = a - 1
	Fn17682(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
b:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
i:
	m.StepsLeft = a - 1
	Fn17682(m, h)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, f, j, d, c, k, h, l, n, g, o, p, q, r, s int32
	var t, u, v int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = i
	f = 12
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[4])) = l0
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(t+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[6])) = u
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8717383, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[4])) = l0
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(a, uint32(p+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[6])) = q
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8717343, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = j + f
	c = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if c == 0 {
		goto a
	}
	k = base.B2i32(uint32(l1) < uint32(c))
	if k == 0 {
		goto g
	}
h:
	if uint32(c) <= uint32(l2) {
		goto i
	}
j:
	if uint32(l1) < uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	g = n
k:
	if uint32(g) < uint32(l1) {
		goto a
	}
	if base.B2i32(uint32(l2) < uint32(c))|base.B2i32(uint32(g) < uint32(l2)) != 0 {
		goto e
	}
a:
	e = e - 1
	f = f + 16
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l1) < uint32(h) {
		g = h
		goto k
	}
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l2) <= uint32(l) {
		goto f
	}
	goto j
b:
	m.StepsLeft = b
	return
}
func Fn361(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, s, t, u, v, w, l, d, x, e, n, o, p int32
	var f, q, y, r, z, g, h, A, B, C, D int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	j = (c + i) << 2
	k = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if s == 1 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn4985(m, k, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+288)) = l
	d = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = z | 262144
	g = c << 2
	h = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(h) < uint32(A) {
		goto g
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	t = Fn4991(m, k, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		l = t
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	e = d - 1
	n = *(*int32)(unsafe.Add(b, uint32(x+e<<2)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	p = c + 1
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p - 1
	if q == 0 {
		r = *(*int32)(unsafe.Add(b, uint32(l0)+272))
		*(*int32)(unsafe.Add(b, uint32(l0)+272)) = r + 1
		*(*int32)(unsafe.Add(b, uint32(o+r<<2))) = n
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if n != y {
		p = q
		f = f + 4
		goto h
	}
	d = e
	goto b
g:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	C = *(*int32)(unsafe.Add(b, uint32(B+g)))
	m.StepsLeft = a - 1
	Fn368(m, l0, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = g + 4
	h = h + 1
	goto f
}
func Fn405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto d
	}
	e = 0
	if c|32 != 102 {
		b = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 97 {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 115 {
		b = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r|32 != 101 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	b = s
a:
	return b
d:
	d = 0
	if c != 78 {
		goto e
	}
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f|32 != 117 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g|32 != 108 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h|32 != 108 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	return i
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j|32 != 114 {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k|32 != 117 {
		b = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l|32 != 101 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	return n
e:
	if base.B2i32(c == 84)|base.B2i32(c == 116) != 0 {
		goto c
	}
	if c != 110 {
		b = d
		goto a
	}
	goto f
b:
	if c != 84 {
		b = d
		goto a
	}
	goto c
	goto c
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, a, l int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn577(m, 24)
	b = m.M
	d = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
		switch h + -64 {
		case 0:
			a = l1 + 20
		case 1:
			a = l1 + 20
		default:
			a = l1 + 4
		}
	} else {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
			switch i + -64 {
			case 0:
				a = l2 + 20
			case 1:
				a = l2 + 20
			default:
				a = l2 + 4
			}
		} else {
			if l3 != 0 {
				j = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
				switch j + -64 {
				case 0:
					a = l3 + 20
				case 1:
					a = l3 + 20
				default:
					a = l3 + 4
				}
			} else {
				if l4 == 0 {
					a = 13433712
				} else {
					k = int32(*(*uint16)(unsafe.Add(b, uint32(l4))))
					switch k + -64 {
					case 0:
						a = l4 + 20
					case 1:
						a = l4 + 20
					default:
						a = l4 + 4
					}
				}
			}
		}
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = d
	return c
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, s, g, t, u, h, v, e, f, w, i, j, k int32
	var x, l, y, n, z, o, A, p, B int32
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn3198(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(l2 == g) != 0 {
		e = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(t) < uint32(l2) {
		e = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = 20
	v = *(*int32)(unsafe.Add(a, uint32(u+l2*h-h)))
	e = v + 16
d:
	m.StepsLeft = b - 1
	f = Fn4451(m, 0, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	if e != 0 {
		goto e
	}
	i = 8986334
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	if e != 0 {
		goto g
	}
	j = 8986334
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if e != 0 {
		goto i
	}
	k = 8986334
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4475(m, l0, 8787651, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	i = 8918408
	goto f
g:
	j = e
	goto h
i:
	k = 8925625
	goto j
k:
	m.StepsLeft = b - 1
	Fn17682(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto e
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q < k {
		e = k
		goto a
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 2 {
		goto f
	}
	if f == 3 {
		goto g
	}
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
	if l == 0 {
		goto h
	}
i:
	e = base.B2i32(l == 0)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	e = 1
	goto a
f:
	g = 0
	if f != 1 {
		h = g
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn693(m, 8456423, l2)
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
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4635(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4374(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn945(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aF, c, D, aG, aH, aI, aJ, E, aK, aL, e, n, F, G, aM int32
	var aN, aO, d, H, I, J, o, h, K, L, N, aP, aQ, O, aR, P int32
	var Q, R, aS, S, aT, T, U, V, W, p, i, X, Y, Z, aU, aV int32
	var aa, aW, ab, ac, ad, aX, ae, aY, af, ag, ah, ai, q, j, aj, ak int32
	var al, aZ, a0, am, a1, an, ao, ap, a2, aq, a3, ar, as, at, au, g int32
	var r, av, a4, a5, s int32
	var a6, aw, ax, ay, az, f, aA, k, t, a7, a8, a9, aB, ba, bb, bc int64
	var u, bd, be, bf, v, bg, bh, bi, bj, w, bk, bl, bm, aC, bn, bo int64
	var bp, x, bq, br, bs, y, bt, bu, bv, bw, aD, l, z, bx, by, bz int64
	var aE, bA, bB, bC, A, bD, bE, bF, B, bG, bH, bI, bJ, bK, bL int64
	C = 0
	aF = m.G0
	c = aF - 336
	m.G0 = c
	base.MemoryFill(m, c+8, C, int32(104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if aG == C {
		goto b
	}
	e = c + 112
	n = 0
	m.StepsLeft = b - 1
	Fn956(m, l1, e, c+120, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	aw = 86400
	ax = base.I64_rem_s(l1, aw)
	ay = ax>>63&aw + ax
	F = base.I32_wrap_i64(ay)
	G = 60
	aM = base.I32_rem_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(aM)
	aN = base.I32_div_u_s(F, int32(3600))
	az = base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aO = base.I32_div_s(base.I32_wrap_i64(az*4294963696+ay), G)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(aO)
	f = *(*int64)(unsafe.Add(a, uint32(c)+112))
	aA = 1
	k = f - aA
	d = c + 8
	H = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I << 3
	o = H + J
	t = k - aA
	a7 = base.I64_div_s(t, int64(4))
	a8 = base.I64_div_s(t, int64(-100))
	a9 = base.I64_div_s(t, int64(400))
	aB = (k*365+a7+a8+a9)*86400 - 62167132800
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	ba = Fn944(m, K, k)
	a = m.M
	b = m.StepsLeft
	bb = int64(*(*int32)(unsafe.Add(a, uint32(K)+16)))
	bc = *(*int64)(unsafe.Add(a, uint32(h)+8))
	u = aB + ba + bb - bc
	L = *(*int32)(unsafe.Add(a, uint32(h)+36))
	m.StepsLeft = b - 1
	bd = Fn944(m, L, k)
	a = m.M
	b = m.StepsLeft
	be = int64(*(*int32)(unsafe.Add(a, uint32(L)+16)))
	bf = *(*int64)(unsafe.Add(a, uint32(h)+24))
	v = bd + aB + be - bf
	if u < v {
		goto c
	}
	O = 8
	*(*int64)(unsafe.Add(a, uint32(o+O))) = u
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	P = 3
	Q = aR << (uint(P) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+Q))) = v
	R = c + 64
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(aS)+44)))
	*(*int64)(unsafe.Add(a, uint32(Q+R+O))) = bi
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(aT)+40)))
	*(*int64)(unsafe.Add(a, uint32(R+S<<(uint(P)%32)))) = bj
	T = S
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 2
	U = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = V << 3
	p = U + W
	w = f - 1
	bk = base.I64_div_s(w, int64(4))
	bl = base.I64_div_s(w, int64(-100))
	bm = base.I64_div_s(w, int64(400))
	aC = (f*365+bk+bl+bm)*86400 - 62167132800
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	X = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	bn = Fn944(m, X, f)
	a = m.M
	b = m.StepsLeft
	bo = int64(*(*int32)(unsafe.Add(a, uint32(X)+16)))
	bp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aC + bn + bo - bp
	Y = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	bq = Fn944(m, Y, f)
	a = m.M
	b = m.StepsLeft
	br = int64(*(*int32)(unsafe.Add(a, uint32(Y)+16)))
	bs = *(*int64)(unsafe.Add(a, uint32(i)+24))
	y = bq + aC + br - bs
	if x < y {
		goto e
	}
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(p+aa))) = x
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = 3
	ac = aW << (uint(ab) % 32)
	*(*int64)(unsafe.Add(a, uint32(U+ac))) = y
	ad = c + 64
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(aX)+44)))
	*(*int64)(unsafe.Add(a, uint32(ac+ad+aa))) = bv
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(aY)+40)))
	*(*int64)(unsafe.Add(a, uint32(ad+ae<<(uint(ab)%32)))) = bw
	af = ae
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 2
	aD = 1
	l = f + aD
	ag = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah << 3
	q = ag + ai
	z = l - aD
	bx = base.I64_div_s(z, int64(4))
	by = base.I64_div_s(z, int64(-100))
	bz = base.I64_div_s(z, int64(400))
	aE = (l*365+bx+by+bz)*86400 - 62167132800
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = b - 1
	bA = Fn944(m, aj, l)
	a = m.M
	b = m.StepsLeft
	bB = int64(*(*int32)(unsafe.Add(a, uint32(aj)+16)))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	A = aE + bA + bB - bC
	ak = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	bD = Fn944(m, ak, l)
	a = m.M
	b = m.StepsLeft
	bE = int64(*(*int32)(unsafe.Add(a, uint32(ak)+16)))
	bF = *(*int64)(unsafe.Add(a, uint32(j)+24))
	B = bD + aE + bE - bF
	if A < B {
		goto g
	}
	am = 8
	*(*int64)(unsafe.Add(a, uint32(q+am))) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 3
	ao = a1 << (uint(an) % 32)
	*(*int64)(unsafe.Add(a, uint32(ag+ao))) = B
	ap = c + 64
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bI = int64(*(*int32)(unsafe.Add(a, uint32(a2)+44)))
	*(*int64)(unsafe.Add(a, uint32(ao+ap+am))) = bI
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(a3)+40)))
	*(*int64)(unsafe.Add(a, uint32(ap+aq<<(uint(an)%32)))) = bJ
	ar = aq
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 2
	as = 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(at) <= uint32(as) {
		goto i
	}
	au = at
j:
	g = c - -64
	r = au - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	if r == av {
		s = av
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < bK {
		goto l
	}
	g = g + 8
	r = r - 1
	goto k
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return s
b:
	if l2 != 0 {
		goto m
	}
	E = D
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+40))
	s = aK + aL*20
	goto a
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(aH+aI<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	E = aJ
	goto n
c:
	*(*int64)(unsafe.Add(a, uint32(o))) = u
	*(*int64)(unsafe.Add(a, uint32(o+8))) = v
	N = d + J
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aP)+44)))
	*(*int64)(unsafe.Add(a, uint32(N)+56)) = bg
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(aQ)+40)))
	*(*int64)(unsafe.Add(a, uint32(N - -64))) = bh
	T = I
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(p))) = x
	*(*int64)(unsafe.Add(a, uint32(p+8))) = y
	Z = d + W
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bt = int64(*(*int32)(unsafe.Add(a, uint32(aU)+44)))
	*(*int64)(unsafe.Add(a, uint32(Z)+56)) = bt
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bu = int64(*(*int32)(unsafe.Add(a, uint32(aV)+40)))
	*(*int64)(unsafe.Add(a, uint32(Z - -64))) = bu
	af = V
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(q))) = A
	*(*int64)(unsafe.Add(a, uint32(q+8))) = B
	al = d + ai
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bG = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+44)))
	*(*int64)(unsafe.Add(a, uint32(al)+56)) = bG
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(a0)+40)))
	*(*int64)(unsafe.Add(a, uint32(al - -64))) = bH
	ar = ah
	goto h
i:
	au = as
	goto j
o:
	s = a4 + a5*20
	goto a
l:
	if l2 != 0 {
		goto p
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	goto o
p:
	bL = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bL
	goto q
}
func Fn1024(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, n, z, o, A, B, g, C, p, D, E, F, h, q, G int32
	var r, s, t, u, v, H, d, I, i, j, J, w, K, k, l, L int32
	var N, O int32
	var e, x, f, P, Q int64
	_ = N
	y = m.G0
	c = y - 16
	m.G0 = c
	n = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != n {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 4 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn697(m, g, c+12, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		r = 9
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = F
g:
	if 0 <= h {
		goto h
	}
	q = 1
	m.StepsLeft = a - 1
	Fn680(m, q, 8890548, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = q
f:
	s = r
	t = g
	u = 1
i:
	v = 0
	m.StepsLeft = a - 1
	Fn673(m, s, u, v, v, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	d = Fn1011(m, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = base.I64_extend_i32_u(h)
	if e == 0 {
		l = 12
		goto j
	}
	i = B - 16
	x = *(*int64)(unsafe.Add(b, uint32(i)))
	f = base.I64_div_u_s(x, e)
	P = int64(*(*uint32)(unsafe.Add(b, uint32(i)+8)))
	Q = base.I64_div_u_s(P+(x-e*f)*1000000000, e)
	j = base.I32_wrap_i64(Q)
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i)+12)))
	if 9223372035 < uint64(f) {
		goto k
	}
	if 999999999 < uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(d))) = f
	w = 0
	K = (base.B2i32(j != w) | base.B2i32(f != 0)) & J
	*(*uint8)(unsafe.Add(b, uint32(d)+12)) = uint8(K)
	k = w
c:
	l = k
j:
	if l != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	N = Fn1012(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	o = 1
	m.StepsLeft = a - 1
	Fn672(m, o, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = n
		t = 0
		u = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	h = p
	goto g
k:
	k = 10
	goto c
l:
	k = 11
	goto c
m:
	m.StepsLeft = a - 1
	Fn1007(m, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, n, o, f, p, e, d, q, h, r, i, s, t int32
	var u, v, w, x, j, y, z, A, B, C, D, E int32
	k = m.G0
	c = k - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4773(m, l1, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != 42 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn790(m, z, l0, A, B, l2)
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
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn790(m, D, l0, l1+16, g, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	e = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if e != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(r)
	m.StepsLeft = b - 1
	i = Fn3215(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	base.MemoryCopy(m, h, f, e)
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn790(m, i, l0, t, u, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1158(m *base.Module, l0 int32, l1 int32) {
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
	Fn722(m, l0, 8432041, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4513(m, n)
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
	if d < q {
		goto c
	}
	m.StepsLeft = a - 1
	Fn729(m, l0, 8487308, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn722(m, l0, 8432012, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn4513(m, y)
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
	if f < B {
		goto e
	}
	m.StepsLeft = a - 1
	Fn729(m, l0, 8472547, 6, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = r + e
	s = *(*int32)(unsafe.Add(b, uint32(h-8)))
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn733(m, c, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = d + 1
	e = e + 16
	goto b
e:
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = C + g
	D = *(*int32)(unsafe.Add(b, uint32(i-8)))
	E = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn733(m, c, D, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
}
func Fn1359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, G, d, c, h, H, i, j, I, v, w, k, e, l, f, n int32
	var x, J, K, o, y, z, A, p, q, L, N, O, B, r, P, C int32
	var s, Q, D, E, t, R, F, u int32
	var S int64
	g = *(*int32)(unsafe.Add(b, _consts[12]))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	G = Fn17670(m, g)
	b = m.M
	a = m.StepsLeft
	d = g
	c = G
f:
	h = *(*int32)(unsafe.Add(b, _consts[13]))
	if h == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	H = Fn17670(m, h)
	b = m.M
	a = m.StepsLeft
	i = h
	j = H
h:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		goto b
	}
	v = 8891283
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if w != 0 {
		goto i
	}
	A = v
j:
	p = A
	q = 0
c:
	m.StepsLeft = a - 1
	L = Fn17569(m, q)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	O = Fn17569(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		goto b
	}
	B = l0 + c + j
	*(*int32)(unsafe.Add(b, uint32(l1))) = B + 10
	m.StepsLeft = a - 1
	r = Fn4984(m, B+11)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	C = r + l0
	if c != 0 {
		goto k
	}
l:
	s = C + c
	Q = int32(*(*uint16)(unsafe.Add(b, _consts[14])))
	*(*uint16)(unsafe.Add(b, uint32(s)+8)) = uint16(Q)
	S = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(s))) = S
	D = j + 1
	if D == 0 {
		u = r
		goto a
	}
	base.MemoryCopy(m, s+10, i, D)
	m.StepsLeft = a
	return r
e:
	d = 8596087
	c = 9
	goto f
g:
	i = 8853302
	j = 5
	goto h
a:
	m.StepsLeft = a
	return u
b:
	E = l0 + c
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a - 1
	t = Fn4984(m, E+1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	F = c + 1
	if F == 0 {
		u = t
		goto a
	}
	base.MemoryCopy(m, l0+t, d, F)
	u = t
	goto a
i:
	k = d + 1
	e = v
	l = 4
	f = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	x = 0
	if base.B2i32(n == x)|base.B2i32(l == x) != 0 {
		p = e
		q = f
		goto c
	}
	if f != n {
		goto n
	}
o:
	o = 1
	y = e + o
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if z != 0 {
		k = k + o
		e = y
		l = l - o
		f = z
		goto m
	}
	A = y
	goto j
n:
	m.StepsLeft = a - 1
	J = Fn17569(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn17569(m, n)
	b = m.M
	a = m.StepsLeft
	if J != K {
		p = e
		q = f
		goto c
	}
	goto o
d:
	m.StepsLeft = a
	return 0
k:
	base.MemoryCopy(m, C, d, c)
	goto l
}
func Fn1424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, l, n, z, e, f, o, A, B, p, g, q, h, r, C int32
	var D, s, i, E, F, G, t, H, u, j, I, J, K, L, v, w int32
	var x, d, N, O, P, k int32
	y = m.G0
	c = y - 4112
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 47 {
		goto b
	}
	if l == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	if c == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn17670(m, h)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(C+1) {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn17664(m, c, h)
	a = m.M
	b = m.StepsLeft
	s = D
j:
	i = s
c:
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn4993(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = E
	m.StepsLeft = b - 1
	G = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = G
	j = l0
d:
	m.StepsLeft = b - 1
	I = Fn1422(m, c+4104, j, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	k = P
e:
	m.G0 = c + 4112
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b - 1
	t = Fn4957(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = u
	j = l0
	goto d
g:
	m.StepsLeft = b - 1
	n = Fn4957(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	if c == e {
		goto m
	}
	m.StepsLeft = b - 1
	A = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(A+1) {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn17664(m, c, f)
	a = m.M
	b = m.StepsLeft
	p = B
o:
	g = p
f:
	if g != 0 {
		goto p
	}
	q = l0
q:
	j = q
	goto d
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	o = Fn17666(m, f)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = o
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 48
	g = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[19])) = 68
	g = 0
	goto f
p:
	q = c
	goto q
h:
	m.StepsLeft = b - 1
	r = Fn17666(m, h)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		s = r
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 48
	i = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[19])) = 68
	i = 0
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn4936(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	w = 4095
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if uint32(w) <= uint32(x) {
		goto r
	}
	d = x
s:
	if d != 0 {
		goto t
	}
u:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(N)
	m.StepsLeft = b - 1
	Fn4936(m, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = l1
	goto e
r:
	d = w
	goto s
t:
	base.MemoryCopy(m, l1, v, d)
	goto u
}
func Fn1483(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, ar, G, as, H, r, at, I, au, J, K, L, N, av, n, O int32
	var s, f, j, P, Q int32
	var aw, t, R, b, S, o, p, T, d, u, U, g, V, W, X, i float64
	var Y, Z, v, aa, ab, ac, ad, w, e, ae, af, ax, ay, az, ag, ah float64
	var ai, aA, aB, k, x, aC, aD, aE, aF, aG, y, aj, z, ak, l, al float64
	var am, an, ao, ap, h, aH, aq, q float64
	var A, B, C, D, aI, E int64
	F = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != F {
		goto j
	}
	r = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 5 {
		goto k
	}
	I = 1
	m.StepsLeft = c - 1
	t = Fn700(m, r, I)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if base.F64_eq(t, t) != 0 {
		R = t
		goto e
	}
	J = I
	K = r
	L = 9
	N = 20
l:
	m.StepsLeft = c - 1
	Fn673(m, L, J, 0, N, K)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(R)
	A = base.I64_reinterpret_f64(b)
	if uint64(A) <= 4604418530035630079 {
		goto m
	}
	if uint64(A) <= 4649454526309335039 {
		goto n
	}
	m.StepsLeft = c - 1
	aH = Fn17588(m, base.F64_add(b, float64(-1416.0996898839683)))
	a = m.M
	c = m.StepsLeft
	aq = float64(2.247116418577895e+307)
	q = base.F64_mul(base.F64_mul(aH, aq), aq)
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = c
	return
j:
	G = 1
	m.StepsLeft = c - 1
	Fn672(m, G, G)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		H = 0
		J = H
		K = 0
		L = F
		N = H
		goto l
	}
d:
	m.StepsLeft = c
	return
k:
	aw = *(*float64)(unsafe.Add(a, uint32(r)))
	R = aw
	goto e
m:
	if uint64(A) < 4490088828488384512 {
		q = float64(1)
		goto c
	}
	B = base.I64_reinterpret_f64(b)
	n = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1078159482 <= uint32(n) {
		goto o
	}
	if uint32(n) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(n) {
		goto f
	}
	if 0 <= B {
		goto q
	}
	s = -1
	o = float64(-1.9082149292705877e-10)
	p = base.F64_add(b, float64(0.6931471803691238))
g:
	T = base.F64_sub(p, o)
	d = T
	f = s
	u = base.F64_sub(base.F64_sub(p, T), o)
r:
	U = base.F64_mul(d, float64(0.5))
	g = base.F64_mul(d, U)
	V = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	W = base.F64_sub(float64(3), base.F64_mul(V, U))
	X = base.F64_mul(g, base.F64_div(base.F64_sub(V, W), base.F64_sub(float64(6), base.F64_mul(d, W))))
	if f == 0 {
		goto s
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(X, u)), u), g)
	switch f + 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	Z = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto v
	}
	ab = float64(1)
	ac = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto w
	}
	ad = base.F64_add(base.F64_sub(d, base.F64_add(i, ac)), ab)
x:
	w = base.F64_mul(ad, Z)
h:
	e = w
a:
	ae = float64(1)
	af = base.F64_add(e, ae)
	q = base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(af, af)), ae)
	goto c
p:
	if uint32(n) < 1016070144 {
		w = b
		goto h
	}
	d = b
	f = 0
	u = float64(0)
	goto r
f:
	O = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	S = base.F64_convert_i32_s(O)
	s = O
	o = base.F64_mul(S, float64(1.9082149292705877e-10))
	p = base.F64_add(b, base.F64_mul(S, float64(-0.6931471803691238)))
	goto g
o:
	if base.F64_ne(b, b) != 0 {
		w = b
		goto h
	}
	if B < 0 {
		goto y
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto f
	}
	e = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
y:
	e = float64(-1)
	goto a
q:
	s = 1
	o = float64(1.9082149292705877e-10)
	p = base.F64_add(b, float64(-0.6931471803691238))
	goto g
s:
	e = base.F64_sub(d, base.F64_sub(base.F64_mul(d, X), g))
	goto a
u:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto z
	}
	Y = base.F64_sub(d, i)
	e = base.F64_add(base.F64_add(Y, Y), float64(1))
	goto a
t:
	e = base.F64_add(base.F64_mul(base.F64_sub(d, i), float64(0.5)), float64(-0.5))
	goto a
z:
	e = base.F64_mul(base.F64_sub(i, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
v:
	v = base.F64_add(base.F64_sub(d, i), float64(1))
	if f == 1024 {
		goto A
	}
	aa = base.F64_mul(v, Z)
B:
	e = base.F64_add(aa, float64(-1))
	goto a
A:
	aa = base.F64_mul(base.F64_add(v, v), float64(8.98846567431158e+307))
	goto B
w:
	ad = base.F64_add(base.F64_sub(ab, ac), base.F64_sub(d, i))
	goto x
n:
	C = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(C)>>52)) & 2047
	if uint32(j-969) < 63 {
		goto C
	}
	if uint32(j) < 969 {
		goto D
	}
	if uint32(j) < 1033 {
		P = 0
		goto i
	}
	if C == -4503599627370496 {
		goto E
	}
	if j == 2047 {
		goto F
	}
	if C < 0 {
		goto G
	}
	m.StepsLeft = c - 1
	ay = Fn17587(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ay
b:
	q = base.F64_mul(base.F64_add(h, base.F64_div(float64(1), h)), float64(0.5))
	goto c
i:
	az = *(*float64)(unsafe.Add(a, _consts[20]))
	ag = *(*float64)(unsafe.Add(a, _consts[21]))
	ah = base.F64_add(base.F64_mul(b, az), ag)
	ai = base.F64_sub(ah, ag)
	aA = *(*float64)(unsafe.Add(a, _consts[22]))
	aB = *(*float64)(unsafe.Add(a, _consts[23]))
	k = base.F64_add(base.F64_mul(ai, aA), base.F64_add(base.F64_mul(ai, aB), b))
	x = base.F64_mul(k, k)
	aC = *(*float64)(unsafe.Add(a, _consts[24]))
	aD = *(*float64)(unsafe.Add(a, _consts[25]))
	aE = *(*float64)(unsafe.Add(a, _consts[26]))
	aF = *(*float64)(unsafe.Add(a, _consts[27]))
	D = base.I64_reinterpret_f64(ah)
	Q = base.I32_wrap_i64(D) << 4 & 2032
	aG = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	y = base.F64_add(base.F64_mul(base.F64_mul(x, x), base.F64_add(base.F64_mul(k, aC), aD)), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(aG, k)))
	aI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	E = aI + D<<45
	if P == 0 {
		goto H
	}
	ap = base.F64_reinterpret_i64(E)
	h = base.F64_add(base.F64_mul(ap, y), ap)
	goto b
C:
	P = j
	goto i
D:
	h = float64(1)
	goto b
E:
	h = float64(0)
	goto b
F:
	h = base.F64_add(b, float64(1))
	goto b
G:
	m.StepsLeft = c - 1
	ax = Fn17586(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ax
	goto b
H:
	if D&2147483648 == 0 {
		goto I
	}
	z = base.F64_reinterpret_i64(E + 4602678819172646912)
	ak = base.F64_mul(z, y)
	l = base.F64_add(ak, z)
	if base.F64_lt(l, float64(1)) != 0 {
		goto J
	}
	an = l
K:
	ao = base.F64_mul(an, float64(2.2250738585072014e-308))
L:
	h = ao
	goto b
I:
	aj = base.F64_reinterpret_i64(E - 4544132024016830464)
	ao = base.F64_mul(base.F64_add(base.F64_mul(aj, y), aj), float64(5.486124068793689e+303))
	goto L
J:
	al = float64(1)
	am = base.F64_add(l, al)
	an = base.F64_add(base.F64_add(am, base.F64_add(base.F64_add(ak, base.F64_sub(z, l)), base.F64_add(l, base.F64_sub(al, am)))), float64(-1))
	goto K
}
func Fn1507(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, j, v, k, w, g, x, l, n, y, z, o, p, q, r int32
	var A, B, f, C, e, c, D, s, h, i, E, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != j {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	y = Fn697(m, g, d+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = g
	q = 9
f:
	r = 0
	m.StepsLeft = a - 1
	Fn673(m, q, o, r, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	C = base.I32_div_u_s((34-base.I32_clz(f))&255, int32(3))
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn4984(m, e&120+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(s)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&7)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(E)
	t = int32(uint32(h) >> 3)
	if t != 0 {
		h = t
		i = i - 1
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = B
	goto b
c:
	k = 1
	m.StepsLeft = a - 1
	Fn672(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = l
	goto b
h:
	e = C
	goto i
}
func Fn1508(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, j, v, k, w, g, x, l, n, y, z, o, p, q, r int32
	var A, B, f, e, c, C, s, h, i, D, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != j {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	y = Fn697(m, g, d+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = g
	q = 9
f:
	r = 0
	m.StepsLeft = a - 1
	Fn673(m, q, o, r, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn4984(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c+16))) = uint8(s)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(D)
	t = int32(uint32(h) >> 4)
	if t != 0 {
		h = t
		i = i - 1
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = B
	goto b
c:
	k = 1
	m.StepsLeft = a - 1
	Fn672(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = l
	goto b
h:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto i
}
func Fn1662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, l, y, d, z, n, o, A, p, B, e, q, r, C, s int32
	var t, u, v, D, E, f, F, c, G, H, I, w, J, K, L, N int32
	var g, h, i, j, O int32
	k = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto c
	}
	B = *(*int32)(unsafe.Add(b, 12))
	s = B
	t = 0
f:
	u = l0 - -64
	m.StepsLeft = a - 1
	v = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E == 10 {
		goto g
	}
	c = u
h:
	m.StepsLeft = a - 1
	Fn4653(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	w = c
i:
	m.StepsLeft = a - 1
	J = Fn4994(m, t+16, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, _consts[31]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, 3, J, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn673(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = 2
	m.StepsLeft = a - 1
	Fn672(m, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 1
		h = 0
		i = k
		j = k
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	C = Fn17670(m, e+q)
	b = m.M
	a = m.StepsLeft
	if r == C {
		s = r
		t = e
		goto f
	}
	g = 9
	h = d
	i = 1
	j = q
	goto b
e:
	n = 1
	m.StepsLeft = a - 1
	o = Fn690(m, d, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	g = 9
	h = d
	i = n
	j = 16
	goto b
k:
	m.StepsLeft = a - 1
	H = Fn785(m, f, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto j
	}
	w = f + 8
	goto i
g:
	f = *(*int32)(unsafe.Add(b, uint32(u)))
	F = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if F != 0 {
		goto k
	}
	c = f + 8
	goto h
}
func Fn1693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, i, t, j, k, l, u, v, d, w, n, o, x, y int32
	var e, f, g, h, z, A, p, B, C, D, E, q, F, G, H int32
	var I, J int64
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	k = l0 + 48
	l = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 7 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto g
	}
	o = 2
	m.StepsLeft = b - 1
	x = Fn697(m, d, c+12, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	e = o
	f = d
	g = l
	h = 0
c:
	m.StepsLeft = b - 1
	Fn673(m, g, e, 0, h, f)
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
d:
	I = *(*int64)(unsafe.Add(a, uint32(v-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	B = Fn1875(m, c, k, p, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 7 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	q = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b - 1
	G = Fn4556(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto d
e:
	i = 2
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = 0
		e = j
		f = 0
		g = 1
		h = j
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	e = 1
	f = k
	g = l
	h = 6
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = n
	goto d
}
func Fn1775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, r, K, s, t, L, N, c, u, e, O, P, Q, R, S int32
	var v, w, x, y, z, A, T, d, U, V, f, W, i, j, B, X int32
	var Y, k, l, C, Z, aa, n, o, ab, ac, ad, ae, D, g, E, F int32
	var G, af, p, H, ag, h, ah, I int32
	var ai int64
	q = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != q {
		goto g
	}
	t = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 10 {
		goto h
	}
	c = t
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto j
	}
	w = u
k:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
l:
	m.StepsLeft = b - 1
	Fn673(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1776(m, c, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 != 0 {
		goto n
	}
	k = f
	l = f*24 - 16
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	C = k - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+l))))
	if aa == 0 {
		k = C
		l = l - 24
		goto o
	}
	n = C
d:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+27)))
	if ae == 0 {
		goto p
	}
e:
	D = 0
	m.StepsLeft = b - 1
	g = Fn1778(m, d, D)
	a = m.M
	b = m.StepsLeft
	if g == D {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&65280 == 0 {
		h = g
		goto f
	}
	if E&255 == 10 {
		goto r
	}
	p = g
s:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
	h = p
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ai
	I = ah
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, r, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	c = N + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	n = f
	goto d
n:
	i = f
	j = f<<4 - 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	B = i - 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+j))))
	if Y == 0 {
		i = B
		j = j - 16
		goto u
	}
	n = B
	goto d
q:
	I = 2
	goto t
r:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = F + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if af == 0 {
		h = G
		goto f
	}
	p = G
	goto s
}
func Fn1781(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, r, I, s, t, J, K, c, u, e, L, N, O, P, Q int32
	var v, w, x, y, z, A, R, d, S, T, B, g, U, l, h, V int32
	var W, n, i, X, Y, j, o, Z, aa, ab, ac, f, C, D, E, ad int32
	var p, F, ae, k, af, G int32
	var ag int64
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != q {
		goto f
	}
	t = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 10 {
		goto g
	}
	c = t
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto i
	}
	w = u
j:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
k:
	m.StepsLeft = b - 1
	Fn673(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1776(m, c, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == 0 {
		goto l
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 != 0 {
		goto m
	}
	n = 8
	i = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == g {
		j = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+n))))
	if Y != 0 {
		goto o
	}
	n = n + 24
	i = i + 1
	goto n
f:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto k
	}
c:
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	c = K + 8
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(L) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+27)))
	if ac == 0 {
		goto q
	}
d:
	m.StepsLeft = b - 1
	f = Fn1778(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&65280 == 0 {
		k = f
		goto e
	}
	if C&255 == 10 {
		goto s
	}
	p = f
t:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	k = p
e:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	G = af
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
q:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = j
	goto p
m:
	l = 8
	h = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == g {
		j = g
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+l))))
	if W == 0 {
		l = l + 16
		h = h + 1
		goto v
	}
	j = h
	goto b
o:
	j = i
	goto b
r:
	G = 2
	goto u
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = D + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ad == 0 {
		k = E
		goto e
	}
	p = E
	goto t
}
func Fn1818(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, s, t, n, f, u, g, h, o, p, v, w, e, x int32
	var y, q, z, A, B, c, r, i, j, C, D, E int32
	k = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == k {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if t&8 == 0 {
		goto d
	}
	n = 10
e:
	f = 0
	m.StepsLeft = a - 1
	Fn673(m, n, d, f, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = k
	h = l0 + 32
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == d {
		goto g
	}
	o = g + 1
	p = h + 16
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h+24))))
	if v == 7 {
		g = o
		h = p
		goto f
	}
	m.StepsLeft = a - 1
	Fn678(m, o, 6, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	l = 1
	m.StepsLeft = a - 1
	Fn672(m, l, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		n = l
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&192 != 0 {
		goto b
	}
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if z == q {
		c = e
		r = q
		goto h
	}
b:
	m.StepsLeft = a - 1
	A = Fn4538(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	r = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = d - 1
	j = l0 - -64
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto j
	}
	if r != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn4578(m, c, C, 303, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = i - 1
	j = j + 16
	goto i
k:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = E + 1
	goto l
}
func Fn1819(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, s, t, n, f, u, g, h, o, p, v, w, e, x int32
	var y, q, z, A, B, c, r, i, j, C, D, E, F int32
	_ = D
	k = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == k {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if t&8 == 0 {
		goto d
	}
	n = 10
e:
	f = 0
	m.StepsLeft = a - 1
	Fn673(m, n, d, f, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = k
	h = l0 + 32
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == d {
		goto g
	}
	o = g + 1
	p = h + 16
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h+24))))
	if v == 7 {
		g = o
		h = p
		goto f
	}
	m.StepsLeft = a - 1
	Fn678(m, o, 6, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	l = 1
	m.StepsLeft = a - 1
	Fn672(m, l, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		n = l
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&192 != 0 {
		goto b
	}
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if z == q {
		c = e
		r = q
		goto h
	}
b:
	m.StepsLeft = a - 1
	A = Fn4538(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	r = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = d - 1
	j = l0 - -64
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto j
	}
	if r != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	D = Fn1815(m, c, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = i - 1
	j = j + 16
	goto i
k:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = F + 1
	goto l
}
func Fn1931(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, i, q, j, e, f, g, r, c, k, s, l, t, u, d int32
	var n, v, o, w, x, y int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		goto d
	}
e:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(y)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4568(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4936(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	e = j
	f = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(r) <= uint32(f) {
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(g+e)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	l = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(u+e+4)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	o = v - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = e + 8
	f = f + 1
	goto h
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn17682(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
i:
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4936(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto e
j:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
l:
	m.StepsLeft = a - 1
	Fn17682(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var h, A, c, p, e, f, i, j, g, d, k, l, n, q, r, B int32
	var s, t, u, v, C, w, x, o, y, D, E, z int32
	h = 0
	A = m.G0
	c = A - 16
	p = l0
	e = h
	f = h
	i = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 18 {
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
			j = 0
			g = j
			d = p
			k = j
			l = j
			n = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 4 {
					q = 8
					r = l << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					s = r | B
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
					t = k << (uint(q) % 32)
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
					g = g + 1
					d = w
					k = v
					l = s
					n = x | n
					continue
				}
				break
				break
			}
			o = e << 2
			y = *(*int32)(unsafe.Add(a, uint32(c+8+l3&1<<2)))
			*(*int32)(unsafe.Add(a, uint32(l1+o))) = y
			D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
			*(*int32)(unsafe.Add(a, uint32(l2+o))) = y ^ D
			p = d
			e = e + 1
			f = k ^ l | f
			i = n
			continue
		}
		break
		break
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 65536
	*(*int32)(unsafe.Add(a, uint32(l2))) = E ^ (z-(f&65535|int32(uint32(f)>>16)))&(l3<<15&(i<<9))&z
	m.StepsLeft = b
	return
}
func Fn2260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, c, u, v, w, i, x, y, z, A, j, d, B, g, C int32
	var D, k, l, n, o, e, E, F, G, p, f, H, h, I, J, q int32
	var r, K int32
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t != 91 {
		goto e
	}
	o = l1 + 1
	m.StepsLeft = a - 1
	e = Fn2256(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(F)+16)) = o
	if uint32(l2) <= uint32(e) {
		q = l2
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G != 58 {
		goto g
	}
	p = e + 1
	f = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l2) {
		goto i
	}
	h = l2
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(I)+40)) = p
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(J)+44)) = h
	q = h
f:
	r = q
k:
	m.StepsLeft = a
	return r
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(s)+20)) = l2
	m.StepsLeft = a
	return l2
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn2251(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	c = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	y = Fn2264(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	if uint32(l2) <= uint32(c) {
		k = l2
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if A != 58 {
		goto p
	}
	j = c + 1
	d = j
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto r
	}
	g = l2
s:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(C)+40)) = j
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(D)+44)) = g
	k = g
o:
	l = k
t:
	n = l
u:
	m.StepsLeft = a
	return n
m:
	m.StepsLeft = a - 1
	u = Fn2264(m, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		n = l2
		goto u
	}
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	i = Fn2257(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto l
	}
	goto b
p:
	l = c
	goto t
v:
	d = d + 1
	goto q
r:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((B-48)&255) <= 9 {
		goto v
	}
	g = d
	goto s
g:
	r = e
	goto k
w:
	f = f + 1
	goto h
i:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32((H-48)&255) <= 9 {
		goto w
	}
	h = f
	goto j
}
func Fn2350(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, x, y, k, l, z, A, n, b, o, g, i, B, p, C int32
	var D, E, F, G, q, r, H, j, I, J, s, t, u, K, L, d int32
	var v, N, e, w int32
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		d = h
		goto a
	}
	g = (o + 3) & -4
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = g + B
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(C) < uint32(p) {
		goto e
	}
	s = i
	t = p
f:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = K + (L - g)
a:
	v = 0
	if d == v {
		e = v
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N + 1
	e = d
b:
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), w)
c:
	m.StepsLeft = c
	return e
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + 1
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k == 0 {
		goto g
	}
	l = k - 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z+l<<2)))
	n = A
h:
	e = n
	goto b
g:
	n = 0
	goto h
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == -1 {
		d = h
		goto a
	}
	m.StepsLeft = c - 1
	E = Fn2333(m, b, g)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = j
	t = J + g
	goto f
i:
	m.StepsLeft = c
	return 0
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, e, l, n, o, p, q, r, s, t, f, g, h, u, i int32
	var v, j, w, c int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	if l2&4 != 0 {
		goto d
	}
	if uint32(l1) < 4 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q|32 != 120 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r|32 != 110 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 45 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 45 {
		goto b
	}
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
b:
	f = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.B2i32(uint32(l0+l1<<2) <= uint32(f))
	if uint32(l0+l1<<2) <= uint32(f) {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 4
	if h == 46 {
		c = g
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn2554(m, h)
	a = m.M
	b = m.StepsLeft
	i = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if i != 0 {
		goto f
	}
	j = 2
g:
	switch j&255 - 1 {
	case 0:
		goto h
	default:
		c = g
		goto a
	case 4:
		goto c
	}
d:
	if 5 <= uint32(l1) {
		goto i
	}
	if l1 == 0 {
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 45 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2-4)))
	if p == 45 {
		c = d
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 45 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 45 {
		goto j
	}
	c = d
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = w
	goto e
h:
	if l2&32 != 0 {
		c = g
		goto a
	}
	goto c
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[33]))))
	j = v
	goto g
}
func Fn2571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, f, g, d, u, v, l, n, o, w, c, x, y, p int32
	var h, z, q, r, A, s, B, t, C, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if uint32(j) < uint32(k+l1+6) {
		goto d
	}
	h = k
e:
	if l3 == 0 {
		goto f
	}
	r = h
g:
	if l1 != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	s = A + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34]))) = s + 1
	B = 46
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(t)
	i = t
a:
	m.StepsLeft = b
	return i
d:
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	g = l1 + (j-f)<<(uint(e)%32) + 6
	if l2 == f {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn2328(m, f, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o == 0 {
		i = e
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = c + g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	p = c + (y - x)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34]))) = p
	h = p
	goto e
j:
	m.StepsLeft = b - 1
	d = Fn2327(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d == 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	n = v - l
	if n == 0 {
		c = d
		goto c
	}
	base.MemoryCopy(m, d, l, n)
	c = d
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 757952120
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	q = z + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34]))) = q
	r = q
	goto g
h:
	base.MemoryCopy(m, r, l0, l1)
	goto i
}
func Fn2603(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l0-160) <= 2096991 {
		goto a
	}
	b = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&b)+uint32(_consts[36]))))
	c = base.B2i32(d != b)
b:
	return c
a:
	a = 2
	if base.B2i32(l0&2095104 == 55296)|base.B2i32(1114111 < uint32(l0))|(base.B2i32(uint32(l0-64976) < 32)|base.B2i32(uint32(l0-65534) < uint32(a)))|(base.B2i32(uint32(l0-131070) < uint32(a))|base.B2i32(uint32(l0-196606) < uint32(a))|(base.B2i32(uint32(l0-262142) < uint32(a))|base.B2i32(uint32(l0-327678) < uint32(a))))|(base.B2i32(uint32(l0-393214) < uint32(a))|base.B2i32(uint32(l0-458750) < uint32(a))|(base.B2i32(uint32(l0-524286) < uint32(a))|base.B2i32(uint32(l0-589822) < uint32(a)))|(base.B2i32(uint32(l0-655358) < uint32(a))|base.B2i32(uint32(l0-720894) < uint32(a))|(base.B2i32(uint32(l0-786430) < uint32(a))|base.B2i32(uint32(l0-851966) < uint32(a)))))|(base.B2i32(uint32(l0-917502) < uint32(a))|base.B2i32(uint32(l0-983038) < uint32(a))|(base.B2i32(uint32(l0-1048574) < uint32(a))|base.B2i32(uint32(l0-1114110) < uint32(a)))) != 0 {
		c = 0
		goto b
	}
	return 1
}
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, q, r, i, j, s, t, u, f, c, k, g, v, w, x int32
	var l, y, z, A, B, h, n, o, C, p int32
	d = l0
	e = l1 - l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(d) < uint32(l1) {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l4+q))))
			if l5&r != 0 {
				i = e + 2
			} else {
				i = e
			}
			d = d + 1
			e = i
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	j = Fn2602(m, l2, l3, e+1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	if j != 0 {
		p = j
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		f = l0
		c = t + u
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(f) < uint32(l1) {
				k = 0
				g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				if base.B2i32(l6 == k)|base.B2i32(g != 32) == k {
					v = 43
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
					h = c + 1
				} else {
					w = int32(*(*uint8)(unsafe.Add(a, uint32(g+l4))))
					if l5&w != 0 {
						x = 37
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
						l = g << 2
						y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
						*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(z)
						A = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
						B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
						*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(B)
						h = c + 3
					} else {
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
						h = c + 1
					}
				}
				f = f + 1
				c = h
				continue
			}
			break
			break
		}
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		C = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o + c - (C + o)
		p = n
	}
	m.StepsLeft = b
	return p
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, e, q, r, f, s, g, h, i, d, t, u, j, k int32
	var l, v, n, w, x, y, z, A, B, C, D int32
	var E int64
	_ = q
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn2591(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	q = Fn2598(m, e, l2, l0, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[38]))
	s = *(*int32)(unsafe.Add(b, _consts[39]))
	if s == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn5013(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	g = l4 | base.B2i32(f != 0)
	if g != 0 {
		goto e
	}
	h = 1
f:
	if h == 0 {
		goto b
	}
	i = c + 16
	m.StepsLeft = a - 1
	d = Fn2629(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[39]))
	if u == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4652(m, c+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
e:
	h = l3
	goto f
g:
	if g == 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4652(m, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	if d != 0 {
		goto k
	}
	j = 8986334
l:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if d != 0 {
		goto m
	}
	k = 8986334
n:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if d != 0 {
		goto o
	}
	l = 8986334
p:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	n = Fn528(m, v, 0, 8502020, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	Fn790(m, x, n, 8472547, 6, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
k:
	j = 8918560
	goto l
m:
	k = d
	goto n
o:
	l = 8918408
	goto p
j:
	m.StepsLeft = a - 1
	Fn4652(m, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = A
	E = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l3))) = E
	goto b
}
func Fn2790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, h, r, s, t, u, v, i, d, w, j, e, x, y int32
	var z, k, A, B, C, g, l, n, D, o, E, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	if l2 != 4097 {
		f = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	r = Fn3133(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn3140(m, h, l1, 4096, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		f = -1
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	m.StepsLeft = a - 1
	d = Fn1595(m, l1, v, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if 4095 <= uint32(j) {
		goto d
	}
	e = j
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		goto f
	}
g:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	k = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[34]))) = uint8(B)
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = C
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 4097
	if g == 0 {
		f = l
		goto a
	}
	n = l1 - 1 + g
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	o = D - 9
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == 0) != 0 {
		f = l
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(E)
	g = g - 1
	goto h
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	e = 4095
	goto e
f:
	base.MemoryCopy(m, l1, d+16, e)
	goto g
}
func Fn2845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, q, r, f, s, t, e, u, v, l, n int32
	var w, x, g, y, o, p, z int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + l3
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	k = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k << 1
	if uint32(d) <= uint32(i) {
		k = d
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 1 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4989(m, c, 1, d, 24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t & -513
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g
	p = y
f:
	if l3 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + l3
	m.StepsLeft = b
	return
d:
	o = c
	p = h
	goto f
a:
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = v + 1
	if l != 0 {
		goto i
	}
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		g = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x - 1
	g = e
	goto c
b:
	m.StepsLeft = b
	return
i:
	n = 16
	base.MemoryCopy(m, e+n, c+n, l)
	goto j
g:
	base.MemoryCopy(m, o+p+16, l2, l3)
	goto h
}
func Fn2861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, l, y, d, n, z, f, A, o, B, g, p, C, q int32
	var D, E, e, r, F, s, t, G, u, i, H, I, J, K, v, h int32
	var L, w, j int32
	x = m.G0
	c = x - 32
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[42]))) = uint8(w)
	j = w
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto g
	}
	d = l0
	n = k
h:
	switch n - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		goto k
	}
	u = d
	i = s
l:
	switch i {
	case 0:
		v = 8596925
		goto e
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn668(m, i)
	a = m.M
	b = m.StepsLeft
	h = K
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4479(m, 8437384, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = -1
	goto d
a:
	r = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41]))) = e
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[42]))) = uint8(F)
	j = 0
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto a
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	f = Fn329(m, z, c+28)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8790938, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p&64 != 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = f
		goto a
	}
	if p&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4936(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = f
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	d = l + 8
	n = y
	goto h
b:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn17682(m, g)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	i = G
	goto l
e:
	h = v
	goto c
n:
	v = 8638543
	goto e
m:
	h = 8651226
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto c
}
func Fn2918(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, u, i, v, j, f, k, w, l, n, o, p, x, y, z, d int32
	var A, g, c, q, e, r, B, C, D, E, s, F, G, H, t, I int32
	h = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != h {
		goto c
	}
	f = l0 + 48
	k = 9
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == k {
		goto d
	}
	l = 1
	n = k
	o = f
	p = 14
e:
	m.StepsLeft = a - 1
	Fn673(m, n, l, 0, p, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	z = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	d = Fn84(m, y, 8527585, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
c:
	i = 1
	m.StepsLeft = a - 1
	Fn672(m, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		l = j
		n = h
		o = 0
		p = j
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	t = 0
	m.StepsLeft = a - 1
	Fn17415(m, t, 2, 8619847, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	g = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if g != 0 {
		goto h
	}
i:
	goto b
j:
	q = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if g == c+8 {
		goto k
	}
	e = 4096
l:
	if q&e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = e | q
	m.StepsLeft = a - 1
	C = Fn1393(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+84))
	s = -1
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = E & (e ^ s)
	if C == s {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn80(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1394(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto g
h:
	c = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if c != 0 {
		goto j
	}
	goto i
k:
	e = 2048
	goto l
m:
	r = 0
	m.StepsLeft = a - 1
	Fn17415(m, r, 2, 8741424, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, u, j, v, k, w, x, c, y, z, A, B, l, n, o, p int32
	var C, q, r, s, D, d, e, f, g, E, h, F, G, H, t, I int32
	i = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	k = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 9 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, _consts[10]))
	if l != 0 {
		goto h
	}
	n = 9
i:
	if l != 0 {
		goto j
	}
	o = 14
k:
	d = n
	e = k
	f = o
	g = 1
c:
	m.StepsLeft = a - 1
	Fn673(m, d, g, 0, f, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn3134(m, p, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto l
	}
	t = 3
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a - 1
	Fn3058(m, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	h = base.B2i32(s != 0)
	goto b
o:
	h = 0
	goto b
e:
	j = 2
	m.StepsLeft = a - 1
	Fn672(m, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 1
		e = i
		f = i
		g = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch C - 2 {
	case 0:
		goto o
	case 1:
		h = 1
		goto b
	default:
	}
	q = 2
	r = l0 - -64
	m.StepsLeft = a - 1
	s = Fn694(m, r, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 2 {
		goto n
	}
	d = 9
	e = r
	f = q
	g = 2
	goto c
f:
	x = *(*int32)(unsafe.Add(b, _consts[44]))
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[45]))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == A {
		goto d
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8698447, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	n = 1
	goto i
j:
	o = 0
	goto k
l:
	t = 2
	goto m
}
func Fn2926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, f, w, g, h, x, y, d, z, A, B, C, i, j, k int32
	var l, n, o, p, D, q, r, E, c, s, F, G, H, I, t int32
	var u int64
	e = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != e {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i != 0 {
		goto f
	}
	j = 9
g:
	if i != 0 {
		goto h
	}
	k = 14
i:
	l = k
	n = j
	o = h
	p = 1
j:
	m.StepsLeft = b - 1
	Fn673(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	s = 8
	m.StepsLeft = b - 1
	F = Fn3134(m, q, s, r, c+s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3063(m, q, 8546827, 2, 1, 56, 8546787, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = r
l:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn672(m, f, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = H
	goto l
}
func Fn3003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, p, C, q, D, r, s, t, E, d, u, e, F, v, w int32
	var G, x, H, f, y, z, I, g, h, i, j, J, A, B, l, n int32
	var o, K int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(k) {
		goto f
	}
	q = 0
	if k == q {
		l = c
		n = c
		o = q
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch D - 2 {
	case 0:
		goto g
	case 1:
		d = 1
		goto d
	default:
	}
	r = 1
	s = l0 + 48
	m.StepsLeft = a - 1
	t = Fn694(m, s, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t == 2 {
		g = s
		h = r
		i = 2
		j = 9
		goto b
	}
	d = base.B2i32(t != 0)
d:
	if k != 2 {
		goto h
	}
	e = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if F != 6 {
		goto i
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	if x != 0 {
		f = x
		goto e
	}
	H = *(*int32)(unsafe.Add(b, 12))
	A = 0
	B = H
j:
	l = B
	n = d
	o = A + 16
c:
	m.StepsLeft = a - 1
	Fn2999(m, n, o, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn673(m, j, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	p = 0
	m.StepsLeft = a - 1
	Fn672(m, p, 2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = p
		h = c
		i = c
		j = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	d = 0
	goto d
h:
	u = 0
	l = u
	n = d
	o = u
	goto c
e:
	y = 16
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	I = Fn17670(m, f+y)
	b = m.M
	a = m.StepsLeft
	if z == I {
		A = f
		B = z
		goto j
	}
	g = e
	h = 2
	i = y
	j = 9
	goto b
i:
	v = 2
	m.StepsLeft = a - 1
	w = Fn690(m, e, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto e
	}
	g = e
	h = v
	i = 16
	j = 9
	goto b
}
func Fn3024(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, e, l, d, n, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_ = B
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = 13342576
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 13346672 <= uint32(e) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	e = e + 4
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	n = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if 0 <= f {
		goto h
	}
	m.StepsLeft = a - 1
	Fn725(m, c, 8404677, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn724(m, c, 8525030, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn728(m, c, 8612528, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn722(m, c, 8492505, 7, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	A = int32(*(*uint16)(unsafe.Add(b, uint32(d)+24)))
	m.StepsLeft = a - 1
	B = Fn4549(m, y, z, A, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = D
	goto f
h:
	m.StepsLeft = a - 1
	Fn722(m, c, 8404677, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, p, q, j, r, s, t, u, k, v, e, l, n, w, x int32
	var i, d, y, z, f, A, B, o, C, g, D, E int32
	_, _ = s, w
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967296
	g = 0
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if D&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return g
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if p != q {
		goto i
	}
	m.StepsLeft = b - 1
	Fn17682(m, h-24)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	goto j
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn17497(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	e = v
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		g = e
		goto b
	}
	n = 16
	m.StepsLeft = b - 1
	w = Fn17524(m, l+n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 13455784
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn17663(m, d+4, x+n)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		i = d
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if A&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	g = e
	goto b
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	t = Fn17617(m, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = t
	goto c
o:
	s = 30233084
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = 52
	e = -1
	goto c
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn3132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, g, d, j, k, l, n, o, e, p, q, f, r, h, s int32
	var t int32
	m.StepsLeft = b - 1
	c = Fn4996(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	m.StepsLeft = b - 1
	d = Fn3131(m, l0, g, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(l)
	if uint32(int32(uint32(l1)>>1)) <= uint32(d) {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4989(m, c, 1, d, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = q & -513
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	f = Fn4984(m, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = d + 1
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return f
f:
	base.MemoryCopy(m, f+16, g, h)
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t - 1
	goto i
}
func Fn3230(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, j, f, d, g, k, l, n, e, o, p, q, r, s, t, b int32
	var i, u int32
	_, _ = l, q
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(f-16) <= uint32(l0) {
		goto c
	}
	d = f
d:
	if d == 16384 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o-e != d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[52])) = p
	q = 13435552
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = r - 1
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[47])) = l0 + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[50])) = u
	m.StepsLeft = c
	return i
c:
	d = (l0 + f + 15) & (0 - f)
	goto d
a:
	m.StepsLeft = c - 1
	s = Fn4984(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	b = s
	goto b
e:
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, _consts[49])) = k
	l = 13435560
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = n - 1
	b = g
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn3272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, p, k, g, e, q, f, l, r, c, d, s, t, u int32
	var v, w, x, y, z, n, A, o, B int32
	var C int64
	_ = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&1 != 0 {
		goto c
	}
	k = l0 + 24
	g = l0 + 28
d:
	e = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = base.B2i32(uint32(g) <= uint32(e))
	if uint32(g) <= uint32(e) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if l&128|base.B2i32(l&33554431 == 0) != 0 {
		e = e + 4
		goto e
	}
	r = m.G0
	c = r - 32
	m.G0 = c
	C = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	d = Fn4771(m, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	w = Fn4773(m, v, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	m.StepsLeft = b - 1
	Fn4477(m, 8789354, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
f:
	m.StepsLeft = b
	return q
c:
	i = h & -2
	j = i + 8
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	k = j
	g = j + p<<2
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, d, p, q, r, e, h, i, j, k, s, t, u, v, w int32
	var x, l int32
	var n int64
	var y, z, A, B, f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn3313(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = y
	g = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != j>>31 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(u)
	g = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	f = z
	g = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch q - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	w = Fn3313(m, l0, l1, d, c)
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
	switch u - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch r - 4 {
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
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != j>>31 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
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
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3275(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 13434128
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		c = 0
		goto c
	}
	if uint32(h) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn4714(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3298(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
e:
	if g != 10 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if z == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3275(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 13434128
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		c = 1
		goto c
	}
	if uint32(h) < 4 {
		c = 0
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn4714(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t ^ 1
c:
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3298(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
e:
	if g != 10 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if z == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, e, l, n, u, f, o, g, p, v, w, c, x, y, z int32
	var A, d, B, h, C, D, i, q, E, F, j, G, r, H, s, I int32
	var J, K int32
	_ = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 12 {
		goto e
	}
	f = e
	o = l
f:
	if o != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	p = g + 8
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		c = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn3525(m, g, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = p
g:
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
	s = H - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4651(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 28
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[55])))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, c, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	f = n
	o = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3529(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l != 10 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		d = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn3525(m, f, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = n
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
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4651(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[55])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto f
e:
	if l != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3275(m, k, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, d, r, f, s, t, e, u, v, g, w, x, h, j, y int32
	var c, z, k, A, l, B, n, C, o, p, D, E int32
	i = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s == i {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	m.StepsLeft = b - 1
	Fn3557(m, e, f, d+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if j&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 26 {
		goto g
	}
	o = c
	p = l
h:
	if p&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4635(m, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return E + 28
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4651(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if B&2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = C
	goto h
}
func Fn3624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		goto d
	}
	m.StepsLeft = b - 1
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 13434128
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	c = l3
g:
	m.StepsLeft = b - 1
	d = Fn4708(m, e, c)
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
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4651(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	if y != 0 {
		goto h
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h != 18 {
		goto i
	}
	if d == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if B != 1 {
		l = j
		goto c
	}
	n = j
k:
	m.StepsLeft = b - 1
	D = Fn3298(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	e = l2
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 13434128
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return l
l:
	if d != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if C == 1 {
		n = k
		goto k
	}
	l = k
	goto c
i:
	if h == 34 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	i = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	m.StepsLeft = b
	return l1 + 28
n:
	i = 2
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, e, s, t, f, u, h, v, i, w, x, y, c int32
	var j, z, A, B, C, D, k, E, F, G, l, H, I, g, J, n int32
	var K, o, L, N, O int32
	_ = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4674(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = e
		j = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, w)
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
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z&10 != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A&16 == 0 {
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = D
j:
	m.StepsLeft = b - 1
	Fn4565(m, k, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4651(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = r
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	k = 13434296
	goto j
i:
	m.StepsLeft = b - 1
	B = Fn3226(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3294(m, l0+4, o, e+12, p+q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		h = l1 + 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn4960(m)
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
	Fn4469(m, 8, 8700194, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = E + 28
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if t == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = x
	goto b
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, i, k, v, l, w, x, y, z, c, n, A, f, B, o int32
	var p, q, g, d, r, C, s, D, E, F, G, H, t, I, J, j int32
	var K, L, h int32
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == B {
		goto a
	}
	if n&4 == 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4431(m, c, E, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = H
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
d:
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8787486, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = z
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	t = m.T0[l].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + J
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = L + 28
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto h
	}
	p = c
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	if f != g {
		goto l
	}
	s = 1
m:
	if s != 0 {
		goto a
	}
	goto f
h:
	p = o
	goto i
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = D
	goto j
k:
	d = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(q == d) != 0 {
		s = base.B2i32(d != r)
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = C
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = K
	goto b
}
func Fn3973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, d, e, w, j, n, x, f, h, k, y, z, g, A, B int32
	var C, o, p, D, E, F, q, G, H, I, J, i, r, s, t, l int32
	var K, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto d
	}
	d = l1
e:
	e = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch w - 6 {
	case 0:
		goto f
	default:
		c = e
	case 2:
		goto g
	}
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	Fn3268(m, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 13434128
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i < 0 {
		goto h
	}
	l = i
i:
	if uint32(s) <= uint32(l) {
		c = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+r)+16)))
	m.StepsLeft = b
	return base.B2i32(K == 48)
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, d, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = base.B2i32(I == 0)
	goto a
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 4 {
		goto j
	}
	p = d
k:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	i = D
	goto c
l:
	m.StepsLeft = b - 1
	E = Fn4665(m, f, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = E
	goto c
j:
	if j == 10 {
		goto m
	}
	f = d
	h = j
n:
	if 6 <= uint32(h) {
		goto o
	}
	o = h
p:
	if o != 4 {
		goto l
	}
	p = f
	goto k
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	f = n + 8
	h = x
	goto n
o:
	if h != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	m.StepsLeft = b - 1
	A = Fn4658(m, k+16, z, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 4 {
		c = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	o = C
	goto p
h:
	t = s + i
	if t < 0 {
		c = e
		goto a
	}
	l = t
	goto i
}
func Fn3982(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3294(m, j, r, d+12, s+t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= 12 {
		goto e
	}
	k = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) <= uint32(k) {
		goto f
	}
	n = k
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+n*20)+11)))
	if A&2 == 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	B = Fn3983(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = B
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto c
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 != 0 {
		goto i
	}
j:
	i = l1 + 28
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(x)>>(uint(f<<1)%32))&64 != 0 {
		goto h
	}
	goto a
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if y&64 == 0 {
		goto a
	}
	n = l
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto j
}
func Fn3989(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3294(m, l0+4, p, e+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = d
a:
	l = l1 + 28
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y
	goto f
e:
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if E == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	goto a
g:
	m.StepsLeft = b - 1
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, t, i, u, v, w, j, x, y, k, c, e, z, f int32
	var A, l, B, n, C, D, E, F, o, G, p, H, q, I, r, s int32
	var J, K int32
	d = 1
	g = 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(h)>>(uint(u)%32))&d == 0 {
		c = d
		e = g
		goto a
	}
	if h == 512 {
		goto e
	}
f:
	c = 0
	e = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	if E != 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto h
	}
	if c == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if H != 1 {
		r = p
		goto d
	}
	s = p
j:
	m.StepsLeft = b - 1
	J = Fn3298(m, l0, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.StepsLeft = b
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	j = Fn4580(m, 13338388, w)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	k = y
l:
	if k == 0 {
		c = d
		e = g
		goto a
	}
	goto f
k:
	k = 0
	goto l
c:
	m.StepsLeft = b
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
d:
	m.StepsLeft = b
	return r
m:
	if c != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if I == 1 {
		s = q
		goto j
	}
	r = q
	goto d
h:
	if o == 34 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = e
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, d, s, t, c, u, i, j, k, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, G, H, I, q, J int32
	var K, L, g int32
	var N int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 7 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto f
	}
	o = d
	h = l
g:
	switch h {
	case 0:
		p = 8596925
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	D = Fn668(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8578568, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+12)) = -1
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	if H != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if J != 1 {
		g = q
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn3298(m, l0, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	k = Fn4538(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	w = Fn4534(m, k, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+12)) = w
		g = l1 + 28
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto g
d:
	f = p
	goto b
i:
	p = 8638543
	goto d
h:
	f = 8651226
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = I
	goto c
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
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
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto a
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3269(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
a:
	d = 0
d:
	H = *(*int32)(unsafe.Add(b, _consts[10]))
	if H != 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(b, _consts[54])))
	if K != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = a - 1
	N = Fn3298(m, l0, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return N
h:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	e = F + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0+A)))
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if c == f {
		d = 1
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto m
	}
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
		goto b
	}
	if g != 0 {
		q = g
		goto n
	}
	h = r
b:
	s = h
o:
	d = s
	goto d
m:
	l = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if l == 0 {
		goto p
	}
	n = l + 1
	i = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		n = j
		i = i + 4
		goto q
	}
	h = p
	goto b
p:
	s = 0
	goto o
c:
	m.StepsLeft = a
	return 0
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return I
e:
	m.StepsLeft = a
	return x
r:
	if d == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[54])))
	if L == 1 {
		y = w
		goto l
	}
	x = w
	goto e
j:
	if t == 34 {
		goto r
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(b, uint32(l0+J)+8)) = u
	m.StepsLeft = a
	return l1 + 28
t:
	u = 3
	goto u
k:
	m.StepsLeft = a
	return l1 + 56
s:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, q, r, d, e, s, g, t, u, f, v, h int32
	var w, i, x, y, z, j, A, B, C, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+72)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	if g&65280 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4651(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if z != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if j <= A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	n = Fn4106(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto h
}
func Fn4196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, d, q, r, s, t, u, c, v, e, w, g, x, h, y int32
	var z, A, B, i, C, j, k, D, l, E, n, o, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4195(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4651(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3298(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn4194(m, r, f, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if E == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4198(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4195(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4651(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3298(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn4194(m, r, f, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if E == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, d, r, s, t, u, v, c, w, e, x, g, y, h int32
	var z, A, B, C, i, D, j, k, E, l, F, n, o, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4195(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4651(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	if B != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if E != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	G = Fn3298(m, l0, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	t = Fn4194(m, s, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if F == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4208(m *base.Module, l0 int32, l1 int32) int32 {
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
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3275(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 13434128
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != t {
		c = 0
		goto c
	}
	if uint32(i) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn4714(m, f, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	if w != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if z != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	B = Fn3298(m, l0, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return B
e:
	if h != 10 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	d = r + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if A == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, c, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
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
	if f&65280 != 0 {
		goto f
	}
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if j&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4727(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 5 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4358(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	c = l2
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn4725(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn3242(m, l0, l1, int32(uint32(t)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if c != d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4652(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn4652(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
}
func Fn4374(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, w, x, y, z, A, B, k, C, l, D, d, e, E, F int32
	var G, H, n, I, J, o, p, K, L, f, N, g, q, O, h, P int32
	var Q, r, s, R, S, T, U, V, i, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, v int32
	_, _, _, _, _, _ = P, R, U, W, Y, ad
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&15 == 1 {
		goto b
	}
	if c&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c | 256
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 2720 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = k
f:
	if l != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(D+d<<2))) = l0 | 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&512 == 0 {
		goto g
	}
	n = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1024 <= uint32(n) {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn4936(m, l0-J)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[56]))
	ad = 13434760
	ae = *(*int32)(unsafe.Add(a, _consts[57]))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(ac+d<<2))) = ae<<(uint(v)%32) | v
	*(*int32)(unsafe.Add(a, _consts[57])) = d
b:
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = C
	goto f
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if y == 0 {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 512
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = H
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o & 1023
	p = int32(uint32(o)>>10) & 1048575
	K = *(*int32)(unsafe.Add(a, _consts[58]))
	if 524288 <= uint32(K) {
		goto k
	}
	U = 13433592
	V = *(*int32)(unsafe.Add(a, _consts[59]))
	i = 2
	t = V + p<<(uint(i)%32)
	W = 13433600
	X = *(*int32)(unsafe.Add(a, _consts[60]))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = X<<(uint(i)%32) | u
	Y = 13433616
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = Z - u
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (t - aa) >> (uint(i) % 32)
l:
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	f = L + p<<2
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&-4 != l0 {
		goto m
	}
	h = f
n:
	P = 13433600
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	r = 2
	s = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q<<(uint(r)%32) | s
	R = 13433616
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = S - s
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[60])) = (h - T) >> (uint(r) % 32)
	goto l
m:
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = g + 2097152
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if l0 != O&-4 {
		g = q
		goto o
	}
	h = q
	goto n
}
func Fn4409(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, A, B, Z, aa, n, o, ab, C, p, D, h, i, ac int32
	var E, ad, ae, F, q, G, r, s, af, ag, ah, f, d, H, I, t int32
	var u, J, ai, K, c, aj, v, L, j, N, O, w, ak, al, g, P int32
	var Q, am, an, x, R, S, k, T, U, l, V, y, W, ao, z, ap int32
	var aq int32
	_ = Z
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Y != 0 {
		goto l
	}
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4395(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
n:
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d&14 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	if H == 0 {
		goto o
	}
	c = H
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj == c {
		goto c
	}
	if d&8 != 0 {
		goto q
	}
r:
	if d&4 != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+32))
	x = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if c == 0 {
		goto t
	}
	R = 1
	if x == c {
		y = R
		goto f
	}
	S = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c != k {
		goto v
	}
	T = 0
w:
	if T != 0 {
		S = k
		goto u
	}
	if k != 0 {
		y = R
		goto f
	}
	U = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if l != 0 {
		goto y
	}
	V = 0
z:
	if V != 0 {
		U = l
		goto x
	}
	y = base.B2i32(l != 0)
f:
	W = y
A:
	if W != 0 {
		z = d
		goto d
	}
B:
	m.StepsLeft = b - 1
	Fn4398(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
l:
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto C
	}
	n = B
D:
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(ab|n)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == l1 {
		r = p
		goto h
	}
	h = p
	i = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != n) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != ad {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn17657(m, i+16, l1+16, E)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		r = h
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != l1 {
		h = q
		i = G
		goto E
	}
	r = q
h:
	s = r
F:
	if s != 0 {
		goto n
	}
	goto m
C:
	m.StepsLeft = b - 1
	Z = Fn4490(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = aa
	goto D
g:
	s = 0
	goto F
b:
	m.StepsLeft = b
	return
d:
	if z&16 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	m.StepsLeft = b - 1
	Fn4469(m, 8, 8758214, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
c:
	z = d
	goto d
o:
	I = 13434448
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	if t == 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto I
	}
J:
	I = t + 32
	goto G
K:
	c = K
	goto p
j:
	goto K
H:
	K = 0
	goto j
I:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J|base.B2i32(ai != 1) != 0 {
		K = J
		goto j
	}
	goto J
q:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		g = v
		goto e
	}
	L = l0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if c != j {
		goto M
	}
	N = 0
N:
	if N != 0 {
		L = j
		goto L
	}
	if j == 0 {
		g = v
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn4508(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ak&4 == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if al == c {
		g = w
		goto e
	}
k:
	g = 0
e:
	if g != 0 {
		goto O
	}
P:
	if d&1 != 0 {
		goto c
	}
	goto r
M:
	N = j
	goto N
O:
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = 16
	if base.B2i32(P&Q == 0)|d&Q != 0 {
		z = P
		goto d
	}
	goto P
s:
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am != l0 {
		goto a
	}
	goto B
t:
	W = 0
	goto A
v:
	T = k
	goto w
y:
	V = base.B2i32(x != l)
	goto z
}
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, q, h, r, s, t, u, v, w, x, d, i, y, j, k int32
	var l, c, e, f, z, n, A, o, B, C int32
	var D int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = p << 5
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&128 != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
b:
	if d == 0 {
		goto e
	}
	i = h + q<<2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -5
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = d + j<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - j<<1
	c = k
	e = l
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(z) {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4936(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4524(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn4934(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	u = Fn4996(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
e:
	m.StepsLeft = b
	return -1
g:
	n = 8
	A = *(*int32)(unsafe.Add(a, uint32(f+n)))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c+o))) = e
	*(*int32)(unsafe.Add(a, uint32(c+n))) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	c = c + 24
	e = e + 1
	f = f + o
	goto f
h:
	m.StepsLeft = b - 1
	Fn17682(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn4545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, g, c, f, p, h, q, r, s, t, u, v, w, e int32
	var i, x, j, k, y, z, A, l int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(g)>>5)+g) < uint32(o) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= 33554431 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215132
	*(*int32)(unsafe.Add(a, uint32(d))) = c << 1
	m.StepsLeft = b - 1
	Fn4931(m, l1, 8899050, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	l = -1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b - 1
	Fn4524(m, l0)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto f
d:
	f = c << 6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
c:
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - c<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	i = e + c<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = x * 24
	if j != 0 {
		goto i
	}
j:
	k = p<<2 + h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4936(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	r = Fn4934(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	t = Fn4996(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
i:
	base.MemoryCopy(m, i, h, j)
	goto j
k:
	m.StepsLeft = b - 1
	Fn17682(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, e, p, q, r, s, t, u, v, w, x, y, z, f int32
	var g, A, h, i, c, j, B, k, C, D, d int32
	var E int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e&12 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) < uint32(u) {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4545(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		d = -1
		goto b
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x&64 == 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = f * 24
	c = h + i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = h + (j|B)<<2
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	d = c
b:
	m.StepsLeft = b
	return d
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4491(m, l1+16, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto e
f:
	if e&8 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn4523(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = -1
		goto b
	}
	goto g
j:
	m.StepsLeft = b - 1
	p = Fn4522(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto c
	}
	d = -1
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z & -17
	goto i
}
func Fn4577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, j, u, v, w, d, e, g, h, k, l, x int32
	var f, i, y, z, A, n, o, p, B, C int32
	var D int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	c = Fn4513(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4519(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = j
	e = v
	g = t + j<<4
	h = w
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C + (d - B)
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if k != 10 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 1 {
		f = e
		goto b
	}
	f = l + 8
b:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y != 0 {
		goto f
	}
	n = i
g:
	D = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = d + 1
	p = g + 16
h:
	d = o
	e = e + (u<<1&8 ^ 24)
	g = p
	h = h - 1
	goto c
e:
	if k != 0 {
		f = e
		goto b
	}
	o = d
	p = g
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	n = A
	goto g
}
func Fn4587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var i, c, j, s, n, o, f, k, t, u, p, g, l, v, w, h int32
	var q, x, r, e, y, z, A, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) < uint32(i) {
		goto c
	}
	j = c
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = s & 4
	if n != 0 {
		goto e
	}
	p = 1
	g = c
	l = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == j {
		d = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	if w != 0 {
		h = g
		q = p
		goto b
	}
	g = g + 1
	l = l + 24
	goto f
c:
	j = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return
b:
	if uint32(i) <= uint32(h) {
		d = q
		goto a
	}
	if n != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = x + h*24
	e = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
i:
	d = 4
	goto a
e:
	o = 1
	f = c
	k = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		d = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+k))))
	if u != 0 {
		h = f
		q = o
		goto b
	}
	f = f + 1
	k = k + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn4671(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, l, n, f, h, o, p, x, i, y, z, g, q, j int32
	var r, s, A, k, e, d, B, t, C, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if uint32(l0) <= 9 {
		goto a
	}
	l = c + 15
	if l0 < 0 {
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(z)
	g = l0
	q = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q - 1
	r = 10
	s = base.I32_div_u_s(g, r)
	A = g - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(A)
	if 9 < uint32(g) {
		g = s
		q = j
		goto c
	}
	k = j
d:
	e = l - k
	m.StepsLeft = a - 1
	d = Fn4984(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	t = d + 16
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 534
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(e+t))) = uint8(C)
	u = d
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	w = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[64])))
	u = w
	goto h
b:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(n)
	f = n - l0
	h = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 10
	p = base.I32_div_u_s(f, o)
	x = f - p*o | 48
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(x)
	i = h - 1
	if 9 < uint32(f) {
		f = p
		h = i
		goto i
	}
	y = 45
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(y)
	k = i
	goto d
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, t, k, e)
	goto g
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, l, j, n, c, o, w, x, p, y, z, A, B, q, e int32
	var f, k, r, s, g, t, C, D, u, E, F, G, H, h, v int32
	d = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch i - 2 {
	case 0:
		e = l1
		f = d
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
	switch n - 2 {
	case 0:
		e = j
		f = d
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
	A = Fn4691(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = c
	f = A
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch k - 2 {
	case 0:
		h = d
		goto c
	case 1:
		goto g
	default:
	}
	if k == 10 {
		goto j
	}
	g = l2
	t = k
k:
	if t != 8 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	u = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if u == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, e, g)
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
	G = Fn4691(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
c:
	if f == h {
		goto l
	}
	v = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
f:
	m.StepsLeft = b
	return 0
d:
	e = q
	f = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	switch s - 2 {
	case 0:
		h = d
		goto c
	case 1:
		goto g
	default:
	}
	g = r + 8
	t = s
	goto k
l:
	v = 2
	goto m
}
func Fn4760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, c, k, l, n, u, v, o, e, w, p, q, f, r int32
	var i, s, x, y, z, d, A, B, C, D, j int32
	_, _ = y, C
	g = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	c = g
	k = l1 + 12
	l = -1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + 1
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(u) <= uint32(n) {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	o = *(*int32)(unsafe.Add(b, uint32(v)+8))
	m.StepsLeft = a - 1
	e = Fn4758(m, l0, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e == 0 {
		j = g
		goto d
	}
	p = 7
	if e&p != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		i = 8717984
		goto a
	}
	f = c | e
	r = 96
	if f&r == r {
		goto j
	}
	switch l0 {
	case 0, 3:
		goto e
	default:
		d = f
	}
b:
	if d == 0 {
		j = g
		goto d
	}
	if e&c == 0 {
		c = d
		k = k + 4
		l = n
		goto f
	}
	A = *(*int32)(unsafe.Add(b, _consts[65]))
	B = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(b, uint32(h))) = B
	m.StepsLeft = a - 1
	C = Fn528(m, A, 0, 8717905, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	j = g
d:
	m.G0 = h + 16
	m.StepsLeft = a
	return j
g:
	j = c
	goto d
c:
	m.StepsLeft = a
	return 0
a:
	s = 0
	x = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	y = Fn507(m, x, i, s)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = s
	goto b
h:
	q = c & p
	goto i
e:
	if c&7168 == 0 {
		d = f
		goto b
	}
	if e&7168 == 0 {
		d = f
		goto b
	}
	i = 8717984
	goto a
j:
	switch l0 {
	case 0:
	case 1:
		i = 8706134
		goto a
	default:
		d = f
		goto b
	case 3:
		goto e
	}
	i = 8389540
	goto a
}
func Fn4769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, e, v, w, x, h, i, j, k, L, N, y, z, l int32
	var O, P, d, A, B, Q, C, D, E, n, o, p, q, R, S, F int32
	var G, r, H, I, T, c, J, f, U, g, V, K, W, X, Y int32
	if l1 == 0 {
		c = l0
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == e {
		goto d
	}
	d = s
	A = t
e:
	B = *(*int32)(unsafe.Add(a, uint32(A)+264))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if d != Q {
		c = l0
		goto a
	}
	C = 16
	D = l0 + C
	E = B + C
	if D == E {
		goto f
	}
	n = D
	o = E
	p = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto h
	}
	q = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[68]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[68]))))
	if F == G {
		n = n + q
		o = o + q
		p = p - q
		goto g
	}
	r = F - G
b:
	if r != 0 {
		c = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		c = l0
		goto a
	}
	I = H
i:
	T = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = T
a:
	J = c + 16
	m.StepsLeft = b - 1
	f = Fn17670(m, J)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != U {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return c
d:
	v = 16
	w = l0 + v
	x = u + v
	if w == x {
		goto m
	}
	h = w
	i = x
	j = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
	k = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[68]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[68]))))
	if y == z {
		h = h + k
		i = i + k
		j = j - k
		goto n
	}
	l = y - z
c:
	if l == 0 {
		I = l1
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[67]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = P
	A = O
	goto e
m:
	l = 0
	goto c
o:
	l = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto c
f:
	r = 0
	goto b
h:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
j:
	m.StepsLeft = b - 1
	g = Fn4984(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	K = g + 16
	if f != 0 {
		goto q
	}
r:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f+K))) = uint8(W)
	m.StepsLeft = b
	return g
p:
	m.StepsLeft = b
	return 0
q:
	base.MemoryCopy(m, K, J, f)
	goto r
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	goto l
}
func Fn4825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, p, C, q, r, d, s, t, e, h, D, f, E, i, F int32
	var j, k, l, u, v, w, n, x, o, y, z, A, G, H, I, J int32
	var K, L, B int32
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == g {
		goto d
	}
	r = p
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	s = 0
	if s < d {
		goto f
	}
	t = s
g:
	e = g
	h = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != t {
		goto i
	}
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(z) < uint32(y) {
		goto j
	}
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&64 == 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(L+d<<2))) = l0
	B = d
n:
	m.StepsLeft = b
	return B<<4 + 48
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	q = Fn4491(m, l0+16, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	r = q
	goto e
f:
	t = d
	goto g
a:
	B = e
	goto n
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+80))
	f = *(*int32)(unsafe.Add(a, uint32(D+h)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != r {
		goto b
	}
	if l0 == f {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != F {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = f + 16
	l = l0 + 16
	u = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto p
	}
	o = v - w
c:
	if o == 0 {
		goto a
	}
b:
	e = e + 1
	h = h + 4
	goto h
p:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto o
	}
	o = j
	goto c
j:
	A = z + 16
	*(*int32)(unsafe.Add(a, _consts[69])) = A
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	H = Fn4985(m, G, A<<2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = H
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
	goto m
}
func Fn4955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k int32
	e = l0 + 168
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4933(m, 8722785)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = a - 1
	Fn4933(m, 8722785)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	Fn4933(m, 8722785)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 != f {
		e = c + 8
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[70]))
	if (g-1)&d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if uint32(h) < uint32(d) {
		goto e
	}
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn5048(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, q, l, g, h, i, r, j, s, n, A, k, B, t, u int32
	var e, o, v, C, D, w, x, y, z, E, p, F, G, H, f int32
	c = 0
	if l0 == c {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		f = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if q == 0 {
		goto c
	}
	l = c
	g = c
	h = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = g + base.B2i32(h == 37)
	r = 1
	j = l + r
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l+d+r))))
	if s != 0 {
		l = j
		g = i
		h = s
		goto d
	}
	if i == 0 {
		f = d
		goto a
	}
	n = 0
	if base.B2i32(i < n)|base.B2i32(uint32(i^2147483647) < uint32(j)) != 0 {
		f = n
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	k = m.T0[A].(func(*base.Module, int32) int32)(m, g+base.B2i32(h&255 == 37)+j+1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	p = n
f:
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	G = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	f = p
a:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u != 0 {
		goto g
	}
h:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(k+(g+base.B2i32(h&255 == 37))+j))) = uint8(E)
	p = k
	goto f
g:
	e = k
	o = t
	v = u
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(v)
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if C == 37 {
		goto j
	}
	w = e
k:
	x = 1
	y = o + x
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if z != 0 {
		e = w + x
		o = y
		v = z
		goto i
	}
	goto h
j:
	D = 37
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(D)
	w = e + 1
	goto k
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, j, q, k, r, s, g, f, h, t, l, u, c, n, v int32
	var w, o, x, y, z, A, B, i, C, D, d int32
	p = m.G0
	e = p - 160
	m.G0 = e
	j = -1
	if l0 == 0 {
		d = j
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q == 0 {
		d = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		d = k
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn17670(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	h = g + f
	if h < 149 {
		c = e
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	l = m.T0[t].(func(*base.Module, int32) int32)(m, h+2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l != 0 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = -5
	d = -1
a:
	m.G0 = e + 160
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	r = Fn5057(m, l0, l1, l3, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	if f != 0 {
		goto e
	}
f:
	n = c + f
	v = 124
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(v)
	if g != 0 {
		goto g
	}
h:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(h+c+1))) = uint8(w)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if x != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	A = Fn5057(m, l0, c, l3, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	i = A
j:
	if c == e {
		d = i
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = i
	goto a
e:
	base.MemoryCopy(m, c, l1, f)
	goto f
g:
	base.MemoryCopy(m, n+1, l2, g)
	goto h
i:
	m.StepsLeft = a - 1
	y = Fn5058(m, l0, o, c, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = y
	goto j
}
func Fn5069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, c, r, k, s, t, g, l, u, f, d, n, h, o int32
	var p, v, w, x, y, z, A, B, q, C int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(j+l1<<2)))
	if e == i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r-1) < 2 {
		goto a
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == k {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t <= 0 {
		goto a
	}
	g = 12
	l = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = u + g
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if n < 0 {
		goto g
	}
	h = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if o == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z+d<<2)))
	m.StepsLeft = b - 1
	Fn5068(m, l0, e, o, A, h, -1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	q = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q < C {
		g = g + 20
		l = q
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto e
g:
	h = l3
	goto h
i:
	if l1 == d {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= p {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5069(m, l0, l1, d, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	m.StepsLeft = b - 1
	Fn5068(m, l0, e, 0, w, -1, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
}
func Fn5163(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, k, W, w, f, l, X, n, x, y, z, A, B, C, d int32
	var o, Y, p, D, E, F, G, Z, H, I, g, q, aa, r, J, K int32
	var L, N, O, P, e, s, ab, t, Q, R, S, ac, T, ad, ae, af int32
	var h, i, U, ag, ah, ai, aj, ak, u, v, j int32
	V = m.G0
	c = V - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W != 47 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
	w = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	X = Fn5164(m, l0, f)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto a
	}
	n = l - 33
	if 31 < uint32(n) {
		goto b
	}
	if int32(1)<<(uint(n)%32)&-1778380823 != 0 {
		goto a
	}
	if n != 4 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((x-48)&255) < 10 {
		goto j
	}
	switch x - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
b:
	F = 1
r:
	if F != 0 {
		goto k
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Z != 47 {
		goto k
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + H
	I = c + 12
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	aa = Fn5164(m, l0, g)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto c
	}
	r = q - 33
	if 31 < uint32(r) {
		goto d
	}
	if int32(1)<<(uint(r)%32)&-1778380823 != 0 {
		goto c
	}
	if r != 4 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((J-48)&255) < 10 {
		goto l
	}
	switch J - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
	}
d:
	S = 0
t:
	if S == 0 {
		goto s
	}
	j = H
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
q:
	j = 1
	goto i
k:
	if l0 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		goto v
	}
	h = k
w:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != i {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	v = i
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	j = 0
	goto i
a:
	z = 0
	if l == z {
		goto b
	}
	A = f
	B = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 37 {
		goto z
	}
	C = 1
A:
	d = A + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	Y = Fn5164(m, l0, d)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto e
	}
	p = o - 33
	if 31 < uint32(p) {
		goto f
	}
	if int32(1)<<(uint(p)%32)&-1778380823 != 0 {
		goto e
	}
	if p != 4 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((D-48)&255) < 10 {
		goto n
	}
	switch D - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	F = 0
	goto r
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((y-48)&255) < 10 {
		goto a
	}
	switch y - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
z:
	C = 3
	goto A
e:
	if z != o {
		A = d
		B = o
		goto y
	}
	goto f
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((E-48)&255) < 10 {
		goto e
	}
	switch E - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
c:
	L = 0
	if q == L {
		goto d
	}
	N = g
	O = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 37 {
		goto C
	}
	P = 1
D:
	e = N + P
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	ab = Fn5164(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto g
	}
	t = s - 33
	if 31 < uint32(t) {
		goto h
	}
	if int32(1)<<(uint(t)%32)&-1778380823 != 0 {
		goto g
	}
	if t != 4 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((Q-48)&255) < 10 {
		goto o
	}
	switch Q - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto o
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	S = 0
	goto t
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((K-48)&255) < 10 {
		goto c
	}
	switch K - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
C:
	P = 3
	goto D
g:
	if L != s {
		N = e
		O = s
		goto B
	}
	goto h
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((R-48)&255) < 10 {
		goto g
	}
	switch R - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
		goto h
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = ac
	goto m
v:
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = af
		goto w
	}
p:
	m.StepsLeft = b
	return 0
x:
	U = i - h
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ag&2 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aj = Fn5166(m, h, U)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto p
	}
	u = aj
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	if u != 0 {
		v = i
		goto m
	}
	j = -1
	goto i
E:
	m.StepsLeft = b - 1
	ah = Fn5027(m, h, U)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	u = ah
	goto F
}
func Fn5164(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var d, c, a, e, f, b int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	c = 1
	a = int32(*(*uint8)(unsafe.Add(g, uint32(l1))))
	e = 255
	if base.B2i32(uint32((a-48)&e) < 10)|base.B2i32(uint32((a&223-65)&e) < 26)|(base.B2i32(a == 95)|base.B2i32(uint32(a-45) < 2))|base.B2i32(a == 126) != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(g, uint32(l0)+36))
	if f&1 != 0 {
		goto c
	}
	if f&4 == 0 {
		goto b
	}
	if base.I32_extend8_s(a) < 33 {
		b = c
		goto a
	}
	switch a - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		b = c
		goto a
	default:
	}
b:
	b = 0
a:
	return b
c:
	switch a - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		b = c
		goto a
	default:
		goto b
	}
}
func Fn5220(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 2828
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2829
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2830
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2831
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 2832
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2833
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2834
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2835
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2836
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2837
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2838
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2839
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2840
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 2841
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2842
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 2843
	b = 2844
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2845
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2846
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2847
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2848
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2849
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2850
	c = 2851
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 2852
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2853
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 2854
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	return
}
func Fn5270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, i, z, e, j, k, l, A, B, C, h, n, D, f int32
	var E, F, G, H, o, I, p, d, q, J, r, K, s, L, N, O int32
	var t, P, Q, R, S, u, v, w, T, U int32
	var g int64
	_ = N
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c = m.T0[x].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	w = 0
h:
	m.StepsLeft = b
	return w
c:
	T = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	i = Fn5129(m, 6000)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if i == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	e = c + 12
	j = 0
	if e == j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if uint32(l0-32) < 4294967265 {
		goto j
	}
	if l0 != 1 {
		goto k
	}
l:
	d = 0
b:
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 0 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto s
	}
t:
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto u
	}
	u = 0
v:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	w = c
	goto h
i:
	d = 115
	goto b
j:
	d = 32
	goto b
k:
	k = l0 * 28
	l = int32(1) << (uint(l0) % 32)
	if l&3671025 == 0 {
		p = k + 10675632
		goto e
	}
	if l&385 != 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	if A == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, _consts[74]))
	if B <= 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	h = 0
	n = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	f = *(*int32)(unsafe.Add(a, uint32(D+h)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn5034(m, C, E)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != 0 {
		p = f
		goto e
	}
f:
	o = n + 1
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	if o < I {
		h = h + 4
		n = o
		goto z
	}
	d = 32
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto l
w:
	d = 32
	goto b
x:
	d = 32
	goto b
y:
	d = 32
	goto b
m:
	m.StepsLeft = b - 1
	Fn5132(m, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn5251(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	N = m.T0[s].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5132(m, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto t
u:
	m.StepsLeft = b - 1
	R = Fn5129(m, 6000)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = R
	goto v
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, c, n, e, f, g, o, p, i, q, r, s, j, d, t int32
	var k, u, v, w, x int32
	_ = u
	h = 0
	l = m.G0
	c = l - 1040
	m.G0 = c
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(e) {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5264(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(k) {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn5266(m, l0, k, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = c + 1040
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 114
	goto a
d:
	if e == 0 {
		goto a
	}
	f = l1
	g = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 1024
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	m.StepsLeft = a - 1
	o = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+16, c+12, f, c+8)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	r = Fn5266(m, l0, q, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r < 0 {
		goto a
	}
	j = g - i
	if j != 0 {
		f = f + i
		g = j
		goto g
	}
	goto a
b:
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 114
	goto a
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, E, e, o, h, i, p, q, j, r, s, F, G, H, I int32
	var J, t, f, k, u, v, w, K, x, y, z, L, g, d, N, O int32
	var P, Q, A, R, S, B, l, C, D int32
	_, _, _ = G, I, P
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
g:
	c = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch E - 3 {
	case 0, 1:
		goto i
	case 2:
		goto j
	default:
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if B != 0 {
		c = B
		goto d
	}
a:
	l = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if C != 0 {
		c = C
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if D != l1 {
		l = D
		goto k
	}
	goto h
j:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == 0 {
		goto l
	}
	d = t
m:
	N = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if N == 6 {
		goto n
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+72))
	if A&8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = A | 8
	m.StepsLeft = a - 1
	Fn5412(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+72))
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = S & -9
	goto a
i:
	e = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if l2 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	I = Fn5143(m, l0, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
o:
	if e != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	G = Fn5143(m, l0, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
p:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if o != 0 {
		goto r
	}
	s = e
s:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(F)
	goto q
r:
	h = e
	i = o
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 32
	if uint32(i) <= uint32(p) {
		goto u
	}
	q = i
v:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	j = h + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r != 0 {
		h = j
		i = r
		goto t
	}
	s = j
	goto s
u:
	q = p
	goto v
b:
	m.StepsLeft = a
	return
l:
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+44))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+48))
	if v == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	w = Fn5118(m, v, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		g = w
		goto f
	}
e:
	K = *(*int32)(unsafe.Add(b, uint32(f)+40))
	if K == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(x)+48))
	if y == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn5118(m, y, k)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		g = z
		goto f
	}
c:
	m.StepsLeft = a - 1
	L = Fn5182(m, k)
	b = m.M
	a = m.StepsLeft
	g = L
f:
	if g == 0 {
		goto a
	}
	d = g
	goto m
n:
	O = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	P = Fn5143(m, l0, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, g, i, j, k, h, v, w, x, y, z, A, B int32
	var d, l, n, o, C, p, q, r, D, f, E, F, G, H, I, J int32
	var e int64
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 38 {
		goto j
	}
	m.StepsLeft = b - 1
	A = Fn5028(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if d != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5401(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	g = l1 + 1
	if g == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	j = 0
	if j < i {
		goto m
	}
	k = j
n:
	h = k
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if v == 59 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn5027(m, g, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
l:
	h = 0
	goto o
m:
	k = i
	goto n
p:
	m.StepsLeft = b - 1
	w = Fn5027(m, g, h-1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto c
k:
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5118(m, n, d)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		f = o
		goto e
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn5118(m, q, d)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		f = r
		goto e
	}
b:
	m.StepsLeft = b - 1
	D = Fn5182(m, d)
	a = m.M
	b = m.StepsLeft
	f = D
e:
	if f != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	if F == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	E = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	goto r
s:
	m.StepsLeft = b
	return c
t:
	m.StepsLeft = b
	return c
}
func Fn5429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, D, u, e, f, k, E, g, l, F, G, H, v, n, w int32
	var x, o, I, J, p, y, d, q, K, L, h, r, N, O, P, z int32
	var s, A, B, i, Q, R, C, j int32
	c = 0
	if l0 == c {
		j = c
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if t == 18 {
		j = c
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if D == l1 {
		j = c
		goto b
	}
	if t != 1 {
		d = c
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if u == 0 {
		d = c
		goto d
	}
	e = c
	f = u
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if k == 0 {
		o = e
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if E == 18 {
		o = e
		goto e
	}
	g = k
	l = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if l1 != F {
		goto h
	}
	n = l
i:
	w = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if w != 0 {
		g = w
		l = n
		goto g
	}
	if n < 0 {
		goto j
	}
	x = e
k:
	o = x
e:
	m.StepsLeft = a - 1
	I = Fn5430(m, f, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto l
	}
	p = o
m:
	y = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if y != 0 {
		e = p
		f = y
		goto f
	}
	d = p
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 0 {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if K == 5 {
		i = d
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if L == 18 {
		i = d
		goto c
	}
	h = q
	r = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if l1 != N {
		goto o
	}
	s = r
p:
	A = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if A != 0 {
		h = A
		r = s
		goto n
	}
	if s < 0 {
		goto q
	}
	B = d
r:
	i = B
c:
	m.StepsLeft = a - 1
	Q = Fn5430(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto s
	}
	C = i
t:
	j = C
b:
	m.StepsLeft = a
	return j
h:
	m.StepsLeft = a - 1
	G = Fn5429(m, g, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		goto u
	}
	v = l
v:
	n = v
	goto i
a:
	m.StepsLeft = a
	return 0
u:
	v = -1
	goto v
j:
	x = -1
	goto k
l:
	p = -1
	goto m
o:
	m.StepsLeft = a - 1
	O = Fn5429(m, h, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto w
	}
	z = r
x:
	s = z
	goto p
w:
	z = -1
	goto x
q:
	B = -1
	goto r
s:
	C = -1
	goto t
}
func Fn5441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, o, l, p, n, d, q, r, s, t, u, v, w, g, h int32
	var x, y, z, c, i, j, A, B, C, D, e int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l0 == l1) != 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 18 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		e = f
		goto a
	}
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn5440(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
e:
	e = l0
a:
	m.StepsLeft = b
	return e
h:
	n = 2
	if base.B2i32(l == n)^base.B2i32(k == n) != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto k
	}
l:
	if g != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	y = Fn5429(m, l1, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y < 0 {
		e = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	if j != 0 {
		goto q
	}
r:
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A == 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l0 == C {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 18 {
		goto h
	}
	goto g
d:
	m.StepsLeft = b
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 2 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1 == t {
		goto w
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto j
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if r != l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	goto c
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l1
	goto r
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if B != l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	goto u
}
func Fn5529(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, j, k, f, g, l, u, d, v, n, w, o, x, y int32
	var p, z, A, B, C, D, e, q, E, r, F, G, s, h, H, I int32
	var J, K int32
	i = 0
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch t - 1 {
	case 0, 8:
		goto h
	default:
	case 3:
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
d:
	H = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		goto c
	}
	h = s
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		h = c
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < k {
		goto j
	}
	r = j
k:
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = c
	goto d
j:
	f = k
	g = i
	l = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(u+g)))
	if d == 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v != 18 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w == 18 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto o
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	e = D
b:
	q = l + 1
	if q < e {
		f = e
		g = g + 4
		l = q
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = E
	goto k
m:
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
o:
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5531(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, i, c, s, j, k, l, n, f, t, u, g, v int32
	var w, o, h, e, x, y, z, A int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i < c {
		goto f
	}
	if c <= 0 {
		goto g
	}
	if 999999 < uint32(c) {
		goto c
	}
	j = 1000000
	k = 1
	l = int32(uint32(c+k) >> (uint(k) % 32))
	if uint32(j-l) < uint32(c) {
		goto h
	}
	n = l + c
i:
	f = n
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, f<<2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = g
	h = w
k:
	*(*int32)(unsafe.Add(a, uint32(o+h<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto l
	}
d:
	m.StepsLeft = b - 1
	Fn5529(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+132))
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	m.StepsLeft = b - 1
	Fn5490(m, p, 0, q, 12, d+136)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = s
	h = i
	goto k
g:
	f = 10
	goto j
h:
	n = j
	goto i
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+132))
	y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	m.StepsLeft = b - 1
	Fn5490(m, x, 0, y, 12, e+136)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, t, c, u, v, w, x, y, i, z, f, j, A int32
	var g, k, B, l, n, C, D, o, E, F, p, G, H, q, I, J int32
	var K, h int32
	d = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	if l1 == d {
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn6016(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5492(m, l1+136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5552(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn5613(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if w != 0 {
		f = d
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if x != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+28))
	z = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	f = z
c:
	j = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if j != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if q != 0 {
		goto h
	}
d:
	J = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = f
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(e))) = 8522838
	m.StepsLeft = a - 1
	Fn5527(m, c, 23, 8958794, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = d
	goto c
f:
	A = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 0 < A {
		goto i
	}
	p = j
j:
	G = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
i:
	g = 0
	k = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+28))
	l = *(*int32)(unsafe.Add(b, uint32(B+g)))
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn5529(m, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
m:
	o = k + 1
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if o < E {
		g = g + 4
		k = o
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = F
	goto j
l:
	m.StepsLeft = a - 1
	Fn5532(m, n, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
h:
	m.StepsLeft = a - 1
	Fn5528(m, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, d, j, r, c, s, k, t, l, u, v, w int32
	var x, n, y, o, p, z, q, A, B, C, D, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(f <= 0) {
		g = f - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
		h = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		m.StepsLeft = b
		return h
	}
b:
	i = 16
	if l1 <= i {
		goto c
	}
	d = l1
d:
	j = d << 2
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c = m.T0[r].(func(*base.Module, int32) int32)(m, j+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	n = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n != 0 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == o {
		goto g
	}
	q = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, p, q, B, 19, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	d = i
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto i
	}
	l = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, k, l, v, 19, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = t
	goto j
f:
	m.StepsLeft = b
	return c
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = z
	goto h
}
func Fn5742(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, T, n, A, o, p, B, U, C, f, D, q, E, r, s, F int32
	var V, G, g, W, H, X, t, I, u, v, J, Y, K, h, Z, w int32
	var L, x, y, N, aa, O, i, c, ab, ac, P, ad, Q, z, j, ae int32
	var d, af, ag, R, ah, k, l, ai, aj, e int32
	S = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if T != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = 8768584
	if n == A {
		goto i
	}
	if n == 0 {
		goto j
	}
	o = n
	p = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != U {
		goto l
	}
	C = 1
	if B != 0 {
		o = o + C
		p = p + C
		goto k
	}
	f = 1
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 0 {
		goto m
	}
	H = D
n:
	if H == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if X != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	I = 8641523
	if t == I {
		goto o
	}
	if t == 0 {
		goto p
	}
	u = t
	v = I
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if J != Y {
		goto r
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto q
	}
	h = 1
f:
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	L = 8890087
	if w == L {
		goto s
	}
	if w == 0 {
		goto t
	}
	x = w
	y = L
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if N != aa {
		goto v
	}
	O = 1
	if N != 0 {
		x = x + O
		y = y + O
		goto u
	}
	i = 1
g:
	if i == 0 {
		goto a
	}
w:
	m.StepsLeft = a - 1
	c = Fn5476(m, l0, 8396729)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ac == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	P = Fn5174(m, c, 8830725)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if P != 0 {
		k = P
		l = c
		goto c
	}
	e = c
d:
	m.StepsLeft = a
	return e
c:
	ai = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = k
	goto d
a:
	Q = l0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 0
	j = *(*int32)(unsafe.Add(b, uint32(Q)+20))
	if j == z {
		e = z
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if ae != 1 {
		e = z
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5476(m, j, 8396729)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if d == 0 {
		Q = j
		goto y
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ag == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	R = Fn5174(m, d, 8830725)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if R == 0 {
		e = d
		goto d
	}
	k = R
	l = d
	goto c
i:
	f = 1
	goto e
j:
	f = 0
	goto e
l:
	f = 0
	goto e
m:
	q = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = 8890087
	if q == E {
		goto A
	}
	if q == 0 {
		goto B
	}
	r = q
	s = E
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if F != V {
		goto D
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto C
	}
	g = 1
h:
	if g != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	H = W
	goto n
A:
	g = 1
	goto h
B:
	g = 0
	goto h
D:
	g = 0
	goto h
o:
	h = 1
	goto f
p:
	h = 0
	goto f
r:
	h = 0
	goto f
s:
	i = 1
	goto g
t:
	i = 0
	goto g
v:
	i = 0
	goto g
b:
	m.StepsLeft = a
	return 0
x:
	k = 0
	l = c
	goto c
z:
	k = 0
	l = d
	goto c
}
func Fn5840(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, g, r, h, s, d, t, u, v, w, i int32
	var x, j, y, e, z, A, l, B int32
	var k int64
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	g = m.T0[q].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	w = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	i = m.T0[w].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	if l0 == l {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	f = 0
	m.StepsLeft = b - 1
	Fn5490(m, f, f, f, 16, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	h = 0
	m.StepsLeft = b - 1
	Fn5490(m, h, h, h, 16, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn5490(m, d, d, d, 16, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[72]))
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
e:
	j = 0
	m.StepsLeft = b - 1
	Fn5490(m, j, j, j, 16, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	m.StepsLeft = b - 1
	Fn5490(m, e, e, e, 16, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
	goto b
}
func Fn5872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, i, u, v, j, w, x, y, z, A, e, d, f, B, C int32
	var D, k, E, F, G, l, n, H, I, J, g, c, o, K, L, N int32
	var O, P, Q, p, q, R, r, S, T, U, V, s int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h | 256
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	j = Fn5873(m, u, i, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e != 0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = O
i:
	if r != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn5989(m, 45)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	s = U
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn5874(m, l1, l0, x, 8662809, y, z, 1, 8559254)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn5872(m, c, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p != 0 {
		s = p
		goto j
	}
	m.StepsLeft = b - 1
	q = Fn5989(m, 45)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	r = q
	goto i
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	C = Fn5031(m, f, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	F = Fn5125(m, E)
	a = m.M
	b = m.StepsLeft
	if F < 2 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if f != 0 {
		goto q
	}
	l = 8925670
r:
	m.StepsLeft = b - 1
	n = Fn5118(m, G, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		g = 0
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = Fn5118(m, I, e)
	a = m.M
	b = m.StepsLeft
	g = J
e:
	c = g
d:
	if c != 0 {
		goto k
	}
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5874(m, l1, l0, o, 8542104, K, L, 14, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto h
l:
	c = 0
	goto d
m:
	c = 0
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	k = Fn5118(m, D, e)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		g = k
		goto e
	}
	goto o
p:
	c = 0
	goto d
q:
	l = f
	goto r
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) == d {
		goto c
	}
	e = d
d:
	m.StepsLeft = b
	return e
c:
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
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
	if p < 0 {
		goto f
	}
	if 7 < uint32(l2) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	z = Fn5867(m, y+20, 10, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, C, D, E, 16, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	e = c
	goto d
a:
	m.StepsLeft = b
	return 0
e:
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
f:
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
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn6026(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, t, h, d, f, u, v, w, n, x, y, z, A, o, p, q int32
	var a, B, r, i, C, j, D, k, s, l, E, F, G, e int32
	g = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f == g {
		e = g
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+52)))
	if u&64 != 0 {
		e = g
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = *(*int32)(unsafe.Add(b, uint32(d)+20))
	y = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if y == 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if A != 0 {
		goto h
	}
	o = n - w
	if v&8 != 0 {
		goto i
	}
	p = 10000000
j:
	if uint32(p) < uint32(o) {
		goto k
	}
	if 249 < uint32(x-n) {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	j = Fn5293(m, f, 250)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+16))
	s = 0
	if base.B2i32(k == s)|base.B2i32(d == s) != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = o + l
	E = *(*int32)(unsafe.Add(b, uint32(k)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = l + E
d:
	if 0 <= j {
		e = j
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+28))
	m.StepsLeft = c - 1
	Fn6020(m, l0, F)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = j
b:
	m.G0 = h + 16
	m.StepsLeft = c
	return e
f:
	z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if z == 0 {
		e = g
		goto b
	}
	goto g
h:
	e = -1
	goto b
i:
	p = 1000000000
	goto j
k:
	switch int32(113) {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		q = 8640408
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	case 33:
		goto C
	case 35, 36:
		goto D
	case 37:
		goto E
	case 38:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 45:
		goto I
	case 47:
		goto J
	case 48:
		goto K
	case 49:
		goto L
	case 50:
		goto M
	case 51:
		goto N
	case 53:
		goto O
	case 54:
		goto P
	case 55:
		goto Q
	case 56:
		goto R
	case 58:
		goto S
	case 59:
		goto T
	case 60:
		goto U
	case 61:
		goto V
	case 63:
		goto W
	case 66:
		goto X
	case 68:
		goto Y
	case 69:
		goto Z
	case 70:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 74:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 81:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	case 87:
		goto an
	case 88:
		goto ao
	case 91:
		goto ap
	case 94:
		goto aq
	case 95:
		goto ar
	case 109:
		goto as
	case 113:
		goto at
	case 114:
		goto e
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch int32(-1386) {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto e
	case 16:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	case 19:
		goto aP
	case 20:
		goto aQ
	case 21:
		goto aR
	case 22:
		goto aS
	case 23:
		goto aT
	case 24:
		goto aU
	case 25:
		goto aV
	case 26:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 31:
		goto a1
	case 32:
		goto a2
	case 33:
		goto a3
	case 34:
		goto a4
	case 35:
		goto a5
	case 36:
		goto a6
	case 37:
		goto a7
	case 38:
		goto a8
	case 39:
		goto a9
	case 40:
		goto ba
	case 41:
		goto bb
	case 42:
		goto bc
	case 43:
		goto bd
	case 44:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 47:
		goto bh
	case 48:
		goto bi
	case 49:
		goto bj
	case 50:
		goto bk
	case 51:
		goto bl
	case 52:
		goto bm
	case 53:
		goto bn
	case 54:
		goto bo
	case 55:
		goto bp
	case 56:
		goto bq
	case 57:
		goto br
	default:
	}
m:
	q = 8682433
p:
	a = q
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 8969439
	*(*int32)(unsafe.Add(b, uint32(h))) = a
	if B != 0 {
		goto bs
	}
	r = 1
bt:
	i = 0
	m.StepsLeft = c - 1
	Fn6021(m, l0, r, 114, 3, 8969439, i, i, i, 8957848, h)
	b = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = -1
	goto b
br:
	a = 8595692
	goto a
bq:
	a = 8399234
	goto a
bp:
	a = 8650079
	goto a
bo:
	a = 8650108
	goto a
bn:
	a = 8603279
	goto a
bm:
	a = 8730023
	goto a
bl:
	a = 8725098
	goto a
bk:
	a = 8450330
	goto a
bj:
	a = 8522360
	goto a
bi:
	a = 8596965
	goto a
bh:
	a = 8419980
	goto a
bg:
	a = 8522438
	goto a
bf:
	a = 8522165
	goto a
be:
	a = 8520994
	goto a
bd:
	a = 8391049
	goto a
bc:
	a = 8604296
	goto a
bb:
	a = 8420293
	goto a
ba:
	a = 8469667
	goto a
a9:
	a = 8604703
	goto a
a8:
	a = 8591417
	goto a
a7:
	a = 8680151
	goto a
a6:
	a = 8664503
	goto a
a5:
	a = 8719409
	goto a
a4:
	a = 8468811
	goto a
a3:
	a = 8566140
	goto a
a2:
	a = 8721941
	goto a
a1:
	a = 8389915
	goto a
a0:
	a = 8393648
	goto a
aZ:
	a = 8723291
	goto a
aY:
	a = 8701827
	goto a
aX:
	a = 8703234
	goto a
aW:
	a = 8677523
	goto a
aV:
	a = 8520654
	goto a
aU:
	a = 8393435
	goto a
aT:
	a = 8701851
	goto a
aS:
	a = 8591344
	goto a
aR:
	a = 8619463
	goto a
aQ:
	a = 8611311
	goto a
aP:
	a = 8485371
	goto a
aO:
	a = 8494929
	goto a
aN:
	a = 8393774
	goto a
aM:
	a = 8520291
	goto a
aL:
	a = 8597924
	goto a
aK:
	a = 8468759
	goto a
aJ:
	a = 8680428
	goto a
aI:
	a = 8468932
	goto a
aH:
	a = 8461642
	goto a
aG:
	a = 8521649
	goto a
aF:
	a = 8744567
	goto a
aE:
	a = 8491761
	goto a
aD:
	a = 8739727
	goto a
aC:
	a = 8392557
	goto a
aB:
	a = 8682624
	goto a
aA:
	a = 8515870
	goto a
az:
	a = 8677144
	goto a
ay:
	a = 8741210
	goto a
ax:
	a = 8523411
	goto a
s:
	a = 8529190
	goto a
A:
	a = 8627724
	goto a
av:
	a = 8391080
	goto a
au:
	a = 8498015
	goto a
e:
	a = 8437697
	goto a
at:
	a = 8744832
	goto a
ah:
	a = 8627385
	goto a
as:
	a = 8619562
	goto a
ar:
	a = 8572871
	goto a
am:
	a = 8603896
	goto a
al:
	a = 8745549
	goto a
o:
	a = 8437966
	goto a
n:
	a = 8389935
	goto a
ae:
	a = 8921323
	goto a
af:
	a = 8670633
	goto a
B:
	a = 8936806
	goto a
C:
	a = 8925370
	goto a
ad:
	a = 8924347
	goto a
ac:
	a = 8707348
	goto a
U:
	a = 8725276
	goto a
x:
	a = 8924364
	goto a
ai:
	a = 8664913
	goto a
R:
	a = 8724814
	goto a
Q:
	a = 8732529
	goto a
S:
	a = 8731477
	goto a
aq:
	a = 8724446
	goto a
T:
	a = 8448604
	goto a
aw:
	a = 8448744
	goto a
aj:
	a = 8724739
	goto a
ab:
	a = 8924334
	goto a
w:
	a = 8448683
	goto a
P:
	a = 8724893
	goto a
O:
	a = 8724931
	goto a
Y:
	a = 8724776
	goto a
N:
	a = 8724853
	goto a
M:
	a = 8566438
	goto a
X:
	a = 8566398
	goto a
L:
	a = 8566356
	goto a
ap:
	a = 8717449
	goto a
ak:
	a = 8732413
	goto a
K:
	a = 8566840
	goto a
J:
	a = 8656370
	goto a
W:
	a = 8671166
	goto a
I:
	a = 8669907
	goto a
ag:
	a = 8903013
	goto a
aa:
	a = 8621279
	goto a
Z:
	a = 8621430
	goto a
V:
	a = 8434907
	goto a
H:
	a = 8724996
	goto a
G:
	a = 8724966
	goto a
E:
	a = 8488935
	goto a
F:
	a = 8725072
	goto a
an:
	a = 8448641
	goto a
D:
	a = 8725043
	goto a
ao:
	a = 8543133
	goto a
z:
	a = 8924389
	goto a
y:
	a = 8670291
	goto a
v:
	a = 8617832
	goto a
u:
	a = 8617802
	goto a
t:
	a = 8437911
	goto a
l:
	a = 8521974
	goto a
r:
	a = 8641277
	goto a
q:
	a = 8640443
	goto a
bs:
	r = 5
	goto bt
c:
	m.StepsLeft = c
	return 0
	goto d
}
func Fn6069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, j, k, l, g, n, o, d, p, q, r, s, h, t, f int32
	var i, u int32
	e = m.G0
	c = e + -64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	g = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 26, 3, l1, g, g, g, 8967186, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if q&-9 == 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	h = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 27, 2, l1, h, h, h, 8967186, e+-32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l != 0 {
		goto c
	}
	goto g
a:
	m.StepsLeft = b
	return
h:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	m.StepsLeft = b - 1
	Fn6021(m, l0, 4, 26, 2, l1, d, d, d, 8967186, e+-16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	i = 1
	m.StepsLeft = b - 1
	Fn6021(m, l0, i, 27, i, l1, f, f, f, 8967186, e+-48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if s&128 != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn6071(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, b, l, g, d, n, o, p, q, h, r, e, s, t, u int32
	var i, v, w, x, y, z, A, j int32
	_ = o
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	if l&524288 != 0 {
		goto c
	}
	g = 10000000
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	o = Fn6072(m, l0, b+12, l1, d, d, b+8, n, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto e
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(q+h))) = uint8(u)
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch i {
	case 0:
		goto g
	default:
	case 2:
		goto b
	}
	m.StepsLeft = c - 1
	Fn6024(m, l0, i, 8619295)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
c:
	g = 1000000000
	goto d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	Fn6019(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
e:
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	e = m.T0[r].(func(*base.Module, int32) int32)(m, 1)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		t = 0
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = v
	goto i
}
func Fn6114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, j, d, o, p, k, q, r, s, f, t, l, u, g, v int32
	var h, w, i, e, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c <= n {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l != 0 {
		h = l
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32) int32)(m, c<<4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
	if g == 0 {
		goto b
	}
	h = g
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(w+i<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = i + 1
	e = h + i<<4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if c <= 0 {
		goto e
	}
	if 107374182 < uint32(c) {
		goto b
	}
	j = 1
	d = int32(uint32(c+j)>>(uint(j)%32)) + c
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	k = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, d<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, d<<4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	h = f
	goto c
e:
	d = 10
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn6178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, A, k, l, B, d, n, o, p, C, q, r, s, t int32
	var D, u, e, f, g, E, v, w, x, F, G, H, I, c, J, y int32
	var z int32
	_ = E
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto d
	}
	if i == 0 {
		e = h
		f = 1
		goto b
	}
	l = 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	d = (B - 1) & 255
	if uint32(d) < uint32(l) {
		goto e
	}
	n = 1
	o = l0 + 48
	m.StepsLeft = b - 1
	p = Fn694(m, o, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 2 {
		goto f
	}
	q = o
	r = 9
	s = n
	t = l
g:
	m.StepsLeft = b - 1
	Fn673(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	E = base.B2i32(g == 3032)
	if f != 0 {
		goto h
	}
	if e&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = 3032
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	if I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3033
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
c:
	if g == 3032 {
		goto j
	}
	z = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
f:
	u = 0
	e = base.B2i32(p == u)
	f = u
	goto b
e:
	e = base.B2i32(d != 2)
	f = base.B2i32(d == 0)
	goto b
d:
	j = 1
	m.StepsLeft = b - 1
	Fn672(m, 0, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		q = k
		r = j
		s = k
		t = h
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	if g == 3032 {
		goto l
	}
	v = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
l:
	v = 3
	goto m
i:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = w
	*(*int32)(unsafe.Add(a, _consts[79])) = w
	x = *(*int32)(unsafe.Add(a, _consts[81]))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn72(m, x)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	Fn4936(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	goto c
j:
	z = 3
	goto k
}
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, r, e, s, t, c, l, n, o, f, g, d, u, h, v int32
	var p, w, x, q, y, z, A, B, i int32
	_ = y
	j = 0
	k = -1
	if l1 == j {
		i = k
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	m.StepsLeft = a - 1
	e = Fn5281(m, l0, 0, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		i = k
		goto b
	}
	t = m.G0
	c = t - 112
	m.G0 = c
	base.MemoryFill(m, c+12, int32(0), int32(100))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		goto d
	}
	o = l3
e:
	if l2 != 0 {
		goto f
	}
	f = 32
g:
	g = *(*int32)(unsafe.Add(b, _consts[82]))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn17670(m, g)
	b = m.M
	a = m.StepsLeft
	if uint32(d-61) < 4294967236 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = d
	u = base.I32_div_u_s(int32(60), d&255)
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = u
	h = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto i
	}
j:
	p = h + 1
	w = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if p < w {
		h = p
		goto h
	}
c:
	if f&1 != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(b, _consts[83]))
	if x != 0 {
		goto m
	}
	q = f
n:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = q
	m.StepsLeft = a - 1
	y = Fn5305(m, c+12, l1, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = a - 1
	A = Fn5273(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
b:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	o = n
	goto e
f:
	f = 33
	goto g
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)+104))
	base.MemoryCopy(m, c+36+v*h, g, d)
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	goto l
m:
	q = f | 4
	goto n
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, q, r, j, s, c, k, l, t, u, v, w, d, x, y int32
	var n, e, z, f, o, p, A, B, C, D, g int32
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8594649)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 32, 121, j, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
c:
	m.StepsLeft = a
	return -1
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k == 0 {
		goto g
	}
	if c == 0 {
		goto h
	}
i:
	l = 0
	m.StepsLeft = a - 1
	t = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, l3, l, l1, l2, 1, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
j:
	if d <= 0 {
		g = d
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(b, uint32(x)+32))
	n = y
k:
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
n:
	p = 0
	m.StepsLeft = a - 1
	A = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, l3, p, l1, l2, e, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
d:
	i = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if i != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return g
h:
	m.StepsLeft = a - 1
	v = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, l3, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto j
g:
	if c != 0 {
		goto i
	}
	n = i
	goto k
m:
	m.StepsLeft = a - 1
	C = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, l3, l1, l2, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto b
l:
	if f != 0 {
		goto n
	}
	g = e
	goto b
}
func Fn6356(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, j, v, c, w, d, o, p, i, q, k, x, r, s int32
	var y, e, l int32
	var f, n, g int64
	h = 0
	if l0 == h {
		l = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		l = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G0
	c = v - 128
	m.G0 = c
	if j != 0 {
		goto c
	}
d:
	m.G0 = c + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	l = 1
b:
	m.StepsLeft = b
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	d = h
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d << 2
	p = o + (c - -64)
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if 16 <= i {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i + 1
	if q == 0 {
		e = d
		g = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(q+i<<2)))
	if k == 0 {
		e = d
		g = f
		goto a
	}
	n = base.I64_extend_i32_s(i) | f&-16
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if d < x-1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6357(m, n, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	e = d
	g = n
a:
	if 0 <= e {
		d = e
		f = g
		goto e
	}
	goto d
f:
	e = d - 1
	g = int64(uint64(f) >> 4)
	goto a
g:
	r = d + 1
	s = r << 2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = k
	*(*int32)(unsafe.Add(a, uint32(c - -64 + s))) = 0
	e = r
	g = n << 4
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn6362(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, p, q, r, s, t, h, e, u, v, w, x int32
	var y, i, f, z, A, B, C, D, n, g, E, F, G, H, o, I int32
	var J, K int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if j != -1 {
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, I, 8986334, 0)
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
	m.StepsLeft = a
	return
c:
	c = 64
	k = j + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l+c-56)))
	if d != 0 {
		goto f
	}
	h = l
g:
	e = *(*int32)(unsafe.Add(b, uint32(h+c-40)))
	if e != 0 {
		goto h
	}
	i = h
i:
	f = *(*int32)(unsafe.Add(b, uint32(i+c-24)))
	if f != 0 {
		goto j
	}
	n = i
k:
	g = *(*int32)(unsafe.Add(b, uint32(n+c-8)))
	if g != 0 {
		goto l
	}
b:
	o = k - 1
	if o != 0 {
		c = c - -64
		k = o
		goto e
	}
	goto d
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+16))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(l0)))
		h = t
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+4))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = y
	goto i
j:
	z = *(*int32)(unsafe.Add(b, uint32(f)+16))
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = D
	goto k
l:
	E = *(*int32)(unsafe.Add(b, uint32(g)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, c, t, u, v, w, x, d, y, h, z, l, f int32
	var i, j, A, B, C, k, D, E, F, G, H, I, J, n, o, K int32
	var p, g int32
	e = 0
	m.StepsLeft = b - 1
	q = Fn11721(m, 13436740, 3102)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		g = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if s == 0 {
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn11706(m, 16, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 & -32769
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	d = Fn6207(m, x, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if J != 0 {
		n = c
		o = e
		goto c
	}
	p = 1
h:
	g = p
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn11710(m, n, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = o
	goto h
g:
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	if h == 0 {
		goto d
	}
	if h == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	l = z
j:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if l <= f {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	j = 0
	if base.B2i32(i == j)|base.B2i32(f < j) != 0 {
		k = j
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A <= f {
		k = 0
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	k = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, D, E, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	n = d
	o = 1
	goto c
i:
	l = -1
	goto j
}
func Fn6403(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var n, u, o, e, v, c, f, d, g, p, h, q, w, x, i, j int32
	var r, k, y, z, l, A, B, s, t int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(v+o<<2)))
	if uint32(e) <= uint32(c) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = e - c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - d
	g = 1
	p = (f - g) & 15
	if d&g == 0 {
		i = d
		j = p
		goto b
	}
	h = 1
	q = d - h
	if f&15 != h {
		i = q
		j = p - h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	i = q
	j = 15
b:
	if e == c+g {
		goto a
	}
	r = i
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto g
	}
	l = k - 1
h:
	if l != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	s = 15
j:
	t = r - 2
	if t != 0 {
		r = t
		k = s
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - 1
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	l = 15
	goto h
i:
	s = l - 1
	goto j
}
func Fn6470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, e, o, f, d, p, q, r, g, h, s, t, u, i int32
	var v, j, k, w, x, y, z, A int32
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn11707(m, 20, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l&8 | 1
	if l0 == c {
		goto e
	}
	e = 4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o&e != 0 {
		goto f
	}
	f = e
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p < d {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < g {
		goto j
	}
	i = g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11710(m, k, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if z&1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	f = 8
	goto g
h:
	m.StepsLeft = b - 1
	q = Fn6469(m, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	goto i
j:
	h = d << 2
	if h != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = u
	goto k
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, s, t, h)
	goto o
m:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6396(m, k, w<<2, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6538(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, h, e, o, i, p, q, r, s, t, u, v, w, x int32
	var y, z, A, j, B, k, C, l, D, E, F, f, d int32
	_ = s
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if l0 == g {
		d = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		d = h
		goto b
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == e {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn6216(m, c+12, 10713760, 1344, 4, 3119, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn11666(m, 64)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11721(m, 13436772, 3116)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 1 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8714426)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11704(m, 8, 786703, j, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q*24)+uint32(_consts[90])))
	d = r
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	if k == 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	m.StepsLeft = b - 1
	l = Fn6209(m, k, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		f = e
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = F
d:
	d = f
	goto b
}
func Fn6601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, c, s, d, t, u, v, h, w, x, y, z, i, g int32
	var j, A, k, B, l, C, n, D, o, E, p, F, q, G, e int64
	_ = y
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	d = Fn6590(m, f, f, s, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		g = f
		goto c
	}
	if 9 <= uint32(d) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	y = Fn6590(m, c+8, l1, x, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = 1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == i {
		e = j
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	k = A | j<<8
	if d == 2 {
		e = k
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	l = B | k<<8
	if d == 3 {
		e = l
		goto a
	}
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	n = C | l<<8
	if d == 4 {
		e = n
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	o = D | n<<8
	if d == 5 {
		e = o
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	p = E | o<<8
	if d == 6 {
		e = p
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	q = F | p<<8
	if d == 7 {
		e = q
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = G | q<<8
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	g = i
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8434252)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 223, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = f
	goto c
}
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, t, u, v, e, f, w, k, l, x, g, n, y, z int32
	var o, A, h, i, B, p, C, q, D, E, F, r, G, j int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < t {
		j = d
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn6472(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8717122)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 524291, r, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
d:
	if l1 == 0 {
		goto c
	}
	if l1 != 1 {
		goto e
	}
	i = d
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = (i - B) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = C + i<<2
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = D & p
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	j = 1
	goto b
e:
	e = d
	f = 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 31
	l = (e - w) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = x + f
	n = g - 4
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y & l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = (e - z + 1) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o & A
	h = e + 2
	if l1&-2 != h {
		e = h
		f = f + 8
		goto g
	}
	if l1&1 == 0 {
		goto c
	}
	i = h
	goto f
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, c, s, t, u, k, l, v, w, n, g, h, i, j, o int32
	var x, y, z, A, B, C, p, D, E, f, q, F, G, e int32
	d = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	if l2 == d {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn6303(m, l0, l3, 128)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	k = l2 - 1
	if k != 0 {
		goto d
	}
	l = 8986334
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	m.StepsLeft = a - 1
	v = Fn6312(m, l0, 8501798, c+16)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		e = d
		goto b
	}
	if l2 == 1 {
		goto c
	}
	n = 1
	g = n
	h = -1
	i = k
	j = l1 + n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 15
	x = base.I32_div_u_s(g, o)
	if h+x*o == 0 {
		goto g
	}
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	if i == 1 {
		goto i
	}
	p = 8848558
j:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	m.StepsLeft = a - 1
	D = Fn6312(m, l0, 8501798, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		e = d
		goto b
	}
	f = 1
	q = i - f
	if q != 0 {
		g = g + f
		h = h - f
		i = q
		j = j + f
		goto f
	}
c:
	m.StepsLeft = a - 1
	F = Fn6296(m, l0, 8986308, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = base.B2i32(0 < F)
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	l = 8848558
	goto e
g:
	m.StepsLeft = a - 1
	y = Fn6300(m, l0, 8986308)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn6303(m, l0, l3, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = d
		goto b
	}
	goto h
i:
	p = 8986334
	goto j
}
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, c, q, r, i, s, f, t, u, v, w, x, j, k, g int32
	var l, n, y, z, A, B, h, C, D, E, F, e, G, H, o int32
	_ = G
	d = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if l2 == d {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn6284(m, 12976932)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn7171(m, l0, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn6299(m, f, 115, 0, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		e = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
c:
	e = 1
b:
	m.StepsLeft = b - 1
	G = Fn6285(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = e
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8766576)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11704(m, 59, 786690, i, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		o = d
		goto f
	}
a:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		C = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = C
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = D
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(k) < uint32(l) {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k - l
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + B
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, j, y, n)
	goto h
}
func Fn7221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bE, bF, bG, c, bH, bI, d, bJ, ay, bK, bL, bM, az, bN, bO int32
	var bP, bQ, bR, s, aA, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1 int32
	var g, aB, aC, u, j, b2, k, aD, l, aE, aF, b3, aG, b4, aH, aI int32
	var n, v, b5, h, w, x, y, b6, aJ, b7, z, o, aK, aL, aM, A int32
	var aN, aO, B, C, aP, aQ, D, E, aR, F, G, aS, H, I, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, b8, J, a1, a2, K, a3, L, N, a4, O int32
	var P, a5, Q, R, a6, a7, S, b9, T, i, U, V, W, ca, a8, cb int32
	var X, p, a9, ba, bb, Y, bc, bd, Z, aa, be, bf, ab, ac, bg, ad int32
	var ae, bh, af, ag, bi, bj, bk, bl, bm, bn, bo, bp, cc, ah, bq, br int32
	var ai, bs, aj, ak, bt, al, am, bu, an, ao, bv, bw, ap, cd, e, bx int32
	var ce, by, aq, cf, q, ar, r, as, bz, at, bA, cg, ch, au, av, bB int32
	var aw, ci, cj, ax, ck, cl, bC, bD, cm int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bE != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9
	m.StepsLeft = b
	return 1
n:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	c = Fn6397(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bK <= 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = bM & 1
p:
	if az == 0 {
		goto q
	}
r:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if bP != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = 0
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bS != 1 {
		t = aA
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != 1 {
		t = aA
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = base.B2i32(bV == 0)
e:
	if t == 0 {
		goto s
	}
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW | 8
s:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bY = Fn6471(m, d, bX)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	b0 = Fn6448(m, d, 1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto t
	}
	aB = 0
u:
	if aB == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != 0 {
		goto w
	}
	j = 1
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != b2 {
		n = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD < k {
		n = j
		goto c
	}
	if aD <= k {
		goto y
	}
z:
	if u != 0 {
		goto A
	}
	aI = -1
B:
	n = aI
c:
	v = n
f:
	if 0 <= v {
		goto C
	}
D:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = x - 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if b6&4 != 0 {
		goto E
	}
	if x == 0 {
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b8+y<<2)))
	a1 = 0
	a2 = 16
	K = int32(uint32(J) >> (uint(a2) % 32))
	if K != 0 {
		goto G
	}
	a3 = a1
H:
	if K != 0 {
		goto I
	}
	L = J
J:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto K
	}
	a4 = 0
L:
	if N != 0 {
		goto M
	}
	O = L
N:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto O
	}
	a5 = 0
P:
	if P != 0 {
		goto Q
	}
	Q = O
R:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto S
	}
	a6 = 0
T:
	if R != 0 {
		goto U
	}
	a7 = Q
V:
	S = y<<5 | base.B2i32(J != a1) | a3 | a4 | a5 | a6 + base.B2i32(1 < uint32(a7))
g:
	if S <= 511 {
		goto W
	}
X:
	T = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = V - T
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ca&4 != 0 {
		goto Y
	}
	if V == 0 {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(cc+W<<2)))
	bq = 0
	br = 16
	ai = int32(uint32(ah) >> (uint(br) % 32))
	if ai != 0 {
		goto aa
	}
	bs = bq
ab:
	if ai != 0 {
		goto ac
	}
	aj = ah
ad:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto ae
	}
	bt = 0
af:
	if ak != 0 {
		goto ag
	}
	al = aj
ah:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto ai
	}
	bu = 0
aj:
	if am != 0 {
		goto ak
	}
	an = al
al:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto am
	}
	bv = 0
an:
	if ao != 0 {
		goto ao
	}
	bw = an
ap:
	ap = W<<5 | base.B2i32(ah != bq) | bs | bt | bu | bv + base.B2i32(1 < uint32(bw))
h:
	if ap < 10001 {
		e = T
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cd | 256
	e = T
b:
	if c != 0 {
		goto aq
	}
i:
	m.StepsLeft = b - 1
	Fn6401(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return e
l:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bF != 0 {
		goto n
	}
	goto m
a:
	m.StepsLeft = b
	return 0
o:
	az = 0
	goto p
q:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN | 1
	goto r
t:
	aB = g
	goto u
v:
	if g != 0 {
		goto ar
	}
	aC = base.B2i32(d != 0)
as:
	v = aC
	goto f
ar:
	aC = -1
	goto as
w:
	j = -1
	goto x
y:
	l = k<<2 - 4
	aE = k + 1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = aE - 1
	if aF <= 0 {
		goto au
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3+l)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(b4+l)))
	if uint32(aH) < uint32(aG) {
		n = j
		goto c
	}
	if uint32(aH) <= uint32(aG) {
		l = l - 4
		aE = aF
		goto at
	}
	goto z
au:
	v = 0
	goto f
A:
	aI = 1
	goto B
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b5 | 8
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aJ {
		goto av
	}
	aZ = w
aw:
	if x != 0 {
		goto ax
	}
	a0 = 0
ay:
	S = a0
	goto g
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	z = b7
	o = y
	aK = w
	aL = aJ
	aM = w
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto aA
	}
	A = -1
aB:
	aN = 0
	aO = 16
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	C = int32(uint32(B) >> (uint(aO) % 32))
	if C != 0 {
		goto aC
	}
	aP = aN
aD:
	aQ = 0
	if C != 0 {
		goto aE
	}
	D = B
aF:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto aG
	}
	aR = aQ
aH:
	if E != 0 {
		goto aI
	}
	F = D
aJ:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto aK
	}
	aS = 0
aL:
	if G != 0 {
		goto aM
	}
	H = F
aN:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto aO
	}
	aT = 0
aP:
	if I != 0 {
		goto aQ
	}
	aU = H
aR:
	if o != 0 {
		goto aS
	}
	aV = aP | base.B2i32(B != aQ) | aR | aS | aT + base.B2i32(1 < uint32(aU))
aT:
	aW = (A^-1)&32 + aK + aV
	aX = 1
	aY = aL - aX
	if aY != 0 {
		z = z + 4
		o = o - aX
		aK = aW
		aL = aY
		aM = A
		goto az
	}
	aZ = aW
	goto aw
aA:
	A = aM
	goto aB
aC:
	aP = aO
	goto aD
aE:
	D = C
	goto aF
aG:
	aR = 8
	goto aH
aI:
	F = E
	goto aJ
aK:
	aS = 4
	goto aL
aM:
	H = G
	goto aN
aO:
	aT = 2
	goto aP
aQ:
	aU = I
	goto aR
aS:
	aV = aN
	goto aT
ax:
	a0 = aZ
	goto ay
F:
	S = 0
	goto g
G:
	a3 = a2
	goto H
I:
	L = K
	goto J
K:
	a4 = 8
	goto L
M:
	O = N
	goto N
O:
	a5 = 4
	goto P
Q:
	Q = P
	goto R
S:
	a6 = 2
	goto T
U:
	a7 = R
	goto V
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b9 | 128
	goto X
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < a8 {
		goto aU
	}
	bo = U
aV:
	if V != 0 {
		goto aW
	}
	bp = 0
aX:
	ap = bp
	goto h
aU:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	X = cb
	p = W
	a9 = U
	ba = a8
	bb = U
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto aZ
	}
	Y = -1
a0:
	bc = 0
	bd = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(bd) % 32))
	if aa != 0 {
		goto a1
	}
	be = bc
a2:
	bf = 0
	if aa != 0 {
		goto a3
	}
	ab = Z
a4:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto a5
	}
	bg = bf
a6:
	if ac != 0 {
		goto a7
	}
	ad = ab
a8:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto a9
	}
	bh = 0
ba:
	if ae != 0 {
		goto bb
	}
	af = ad
bc:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto bd
	}
	bi = 0
be:
	if ag != 0 {
		goto bf
	}
	bj = af
bg:
	if p != 0 {
		goto bh
	}
	bk = be | base.B2i32(Z != bf) | bg | bh | bi + base.B2i32(1 < uint32(bj))
bi:
	bl = (Y^-1)&32 + a9 + bk
	bm = 1
	bn = ba - bm
	if bn != 0 {
		X = X + 4
		p = p - bm
		a9 = bl
		ba = bn
		bb = Y
		goto aY
	}
	bo = bl
	goto aV
aZ:
	Y = bb
	goto a0
a1:
	be = bd
	goto a2
a3:
	ab = aa
	goto a4
a5:
	bg = 8
	goto a6
a7:
	ad = ac
	goto a8
a9:
	bh = 4
	goto ba
bb:
	af = ae
	goto bc
bd:
	bi = 2
	goto be
bf:
	bj = ag
	goto bg
bh:
	bk = bc
	goto bi
aW:
	bp = bo
	goto aX
Z:
	ap = 0
	goto h
aa:
	bs = br
	goto ab
ac:
	aj = ai
	goto ad
ae:
	bt = 8
	goto af
ag:
	al = ak
	goto ah
ai:
	bu = 4
	goto aj
ak:
	an = am
	goto al
am:
	bv = 2
	goto an
ao:
	bw = ao
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bx != 0 {
		goto bj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(cf+by<<2)))
	if uint32(aq) <= uint32(q) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = aq - q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar - r
	as = 1
	bz = (ar - as) & 15
	if r&as == 0 {
		au = r
		av = bz
		goto k
	}
	at = 1
	bA = r - at
	if ar&15 != at {
		au = bA
		av = bz - at
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch
	au = bA
	av = 15
k:
	if aq == q+as {
		goto j
	}
	bB = au
	aw = av
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		goto bl
	}
	ax = aw - 1
bm:
	if ax != 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cl
	bC = 15
bo:
	bD = bB - 2
	if bD != 0 {
		bB = bD
		aw = bC
		goto bk
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	goto i
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bx - 1
	goto i
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cj
	ax = 15
	goto bm
bn:
	bC = ax - 1
	goto bo
}
func Fn7235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, t, b, u, v, d, w, g, x, k, y, l, h, z, n, A int32
	var o, i, p, B, C, q, D, r, e, s, j int32
	f = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = c - 1
	d = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d <= 0 {
		j = d
		goto a
	}
	if d != 1 {
		goto c
	}
	p = f
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	q = B & base.B2i32(C == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + D
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = d - r
	if e != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		j = e
		goto a
	}
	base.MemoryFill(m, l0+e, int32(0), s)
	j = e
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return j
b:
	m.StepsLeft = c
	return 0
c:
	g = f
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = l0 + g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 0
	h = x & base.B2i32(y == l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = h + z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	o = h & base.B2i32(A == l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + n
	i = g + 2
	if d&-2 != i {
		g = i
		goto h
	}
	if d&1 == 0 {
		goto e
	}
	p = i
	goto d
f:
	base.MemoryCopy(m, l0, l0+r, e)
	goto g
}
func Fn7414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, e, h, u, i, j, k, f, v, l, n, H, I, o, w, p int32
	var q, r, g, x, s, t, d, J, K, y, L, z, N, A, O, P int32
	var Q, R, S, T, B, C, U, D, V, E, W, F, X, Y, Z, c int32
	G = m.G0
	e = G - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	if base.B2i32(h == 0)|base.B2i32(h != u) != 0 {
		l = h
		n = u
		goto c
	}
	i = l2 + 1
	j = 8664887
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if f == 0 {
		l = f
		n = k
		goto c
	}
	v = 1
	if f == k {
		i = i + v
		j = j + v
		goto f
	}
	l = f
	n = k
c:
	if l-n == 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	if base.B2i32(o == 0)|base.B2i32(o != w) != 0 {
		s = o
		t = w
		goto d
	}
	p = l2 + 1
	q = 8614007
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if g == 0 {
		s = g
		t = r
		goto d
	}
	x = 1
	if g == r {
		p = p + x
		q = q + x
		goto h
	}
	s = g
	t = r
d:
	if s-t != 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, D, 8715586)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 125, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = D
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a - 1
	H = Fn6390(m, 4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = H
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	d = Fn6390(m, 4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	A = Fn6273(m, l2, e+12)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = A
	if A == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	c = d
	goto b
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, y, 8812329)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, z, z)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = y
	goto b
m:
	m.StepsLeft = a - 1
	Fn6388(m, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	goto b
e:
	X = *(*int32)(unsafe.Add(b, uint32(F)))
	m.StepsLeft = a - 1
	Y = Fn7415(m, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
n:
	F = C + 20
	goto e
o:
	F = B + 44
	goto e
j:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if R&1 != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if B != 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if C != 0 {
		goto n
	}
	goto k
p:
	m.StepsLeft = a - 1
	S = Fn6390(m, 4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto b
}
func Fn7520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, e, D, E, d int32
	f = m.G0
	c = f - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8986334
	m.StepsLeft = a - 1
	y = Fn6312(m, l2, 8944494, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	B = Fn7056(m, l2, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	D = Fn6296(m, l2, 8986308, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		d = e
		goto c
	}
b:
	d = 0
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8986334
	m.StepsLeft = a - 1
	h = Fn6312(m, l2, 8944158, c+32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn6798(m, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6296(m, l2, 8986308, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8986334
	m.StepsLeft = a - 1
	q = Fn6312(m, l2, 8944005, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = Fn7516(m, l2, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn6296(m, l2, 8986308, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto b
	}
	goto g
h:
	d = 1
	goto c
}
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, s, i, t, u, v, j, w, k, e, g, h, x, y int32
	var z, f, A, B, C, D, E, F, G, H, I, J, l, n, o, K int32
	var p, d int32
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8986334
	m.StepsLeft = a - 1
	r = Fn6312(m, l2, 8943737, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		goto d
	}
	i = 0
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	u = Fn6817(m, l2, t, i, 8520479)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		d = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(j)))
	k = w
f:
	if k <= 0 {
		d = 1
		goto a
	}
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		f = h
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	if x <= e {
		f = 0
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	z = *(*int32)(unsafe.Add(b, uint32(y+e<<2)))
	f = z
c:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8986334
	*(*int32)(unsafe.Add(b, uint32(c))) = l3 << 1
	m.StepsLeft = a - 1
	A = Fn6312(m, l2, 8501793, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A <= 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	D = Fn6515(m, l2, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D <= 0 {
		goto i
	}
	m.StepsLeft = a - 1
	F = Fn6300(m, l2, 8945085)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F <= 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	I = Fn7452(m, l2, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I <= 0 {
		d = 0
		goto a
	}
	l = 1
	n = e + l
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if o == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(b, uint32(o)))
	p = K
l:
	if n < p {
		e = n
		goto g
	}
	d = l
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	d = 0
	goto a
e:
	k = -1
	goto f
h:
	d = 0
	goto a
i:
	d = 0
	goto a
j:
	d = 0
	goto a
k:
	p = -1
	goto l
}
func Fn7534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, e, l, r, s, t, u, v, w, x, y, n, z, o, f int32
	var A, h, i, B, C, D, j, g, k, E, p, F, c int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	m.StepsLeft = b - 1
	l = Fn6540(m, e+4, 10809936, 68, 12, 3523)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		k = l
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn11721(m, 13436900, 3524)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[94]))
	if u == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8487414)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11704(m, 8, 786703, n, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
c:
	if l1 != 0 {
		goto g
	}
h:
	p = 1
	if l2 == 0 {
		c = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	c = p
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	if o == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn6228(m, o, e+4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f < 0 {
		g = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	i = 0
	if base.B2i32(h == i)|base.B2i32(f < i) != 0 {
		j = i
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B <= f {
		j = 0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+f<<2)))
	j = D
f:
	g = j
e:
	if l3 == 0 {
	}
	if g != 0 {
		k = g
		goto c
	}
	c = 0
	goto a
i:
	g = 0
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto h
}
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, C, p, q, e, h, i, D, E, F, j, r, G, s, t int32
	var H, u, k, I, v, w, f, l, n, J, K, L, o, x, N, y int32
	var z, O, A, B, P, Q, R, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g == 0 {
		goto d
	}
	if g == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(g)))
	p = C
i:
	if p <= 0 {
		goto d
	}
	q = 0
	e = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = 0
	if base.B2i32(h == i)|base.B2i32(e < i) != 0 {
		j = i
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(h)))
	if D <= e {
		j = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E+e<<2)))
	j = F
e:
	m.StepsLeft = a - 1
	r = Fn6538(m, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.B2i32(r == l0)|base.B2i32(base.B2i32(l2&16 == q)|base.B2i32(r != 910) == 0) != 0 {
		d = 2
		goto a
	}
	s = e + 1
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(b, uint32(t)))
	u = H
l:
	if s < u {
		e = s
		goto j
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k == 0 {
		goto c
	}
	if k == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(b, uint32(k)))
	v = I
n:
	if v <= 0 {
		goto o
	}
	w = 0
	f = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(f < n) != 0 {
		o = n
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	if J <= f {
		o = 0
		goto f
	}
	K = *(*int32)(unsafe.Add(b, uint32(l)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+f<<2)))
	o = L
f:
	m.StepsLeft = a - 1
	x = Fn6538(m, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if base.B2i32(x == l0)|base.B2i32(base.B2i32(l2&16 == w)|base.B2i32(x != 910) == 0) != 0 {
		d = 1
		goto a
	}
	y = f + 1
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	if z == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(b, uint32(z)))
	A = O
r:
	if y < A {
		f = y
		goto p
	}
	m.StepsLeft = a
	return 2
a:
	m.StepsLeft = a
	return d
c:
	B = 3
	if l2&8 == 0 {
		d = B
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn7886(m, l1, -1, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 1 {
		d = B
		goto a
	}
	if l2&4 == 0 {
		goto s
	}
g:
	d = 3
	goto a
h:
	p = -1
	goto i
b:
	m.StepsLeft = a
	return 0
k:
	u = -1
	goto l
m:
	v = -1
	goto n
o:
	m.StepsLeft = a
	return 2
q:
	A = -1
	goto r
s:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+133)))
	if R&32 != 0 {
		d = 1
		goto a
	}
	goto g
	goto g
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, f, x, p, g, i, j, y, z, A, h, B, q, C, D int32
	var k, d, r, E, s, l, F, t, n, G, o, H, u, v, I, J int32
	var K, L, N, O, P, c int32
	e = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	if l0 == e {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = x
g:
	if 0 < p {
		goto h
	}
i:
	l = 0
	if l2 == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	c = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
e:
	if l2 == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	c = e
	goto a
j:
	if l2 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	n = Fn7735(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
	o = 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if v != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, 0, f+12, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = O
	goto a
f:
	p = -1
	goto g
h:
	g = e
	i = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(g < j) != 0 {
		h = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= g {
		h = 0
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+g<<2)))
	h = A
c:
	if h == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	q = B
s:
	m.StepsLeft = b - 1
	C = Fn6538(m, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != l1 {
		goto t
	}
	if i == 0 {
		d = h
		goto d
	}
	k = 0
	if l2 == k {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -2
	c = k
	goto a
u:
	if d != 0 {
		goto j
	}
	goto i
d:
	r = g + 1
	if l0 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = E
w:
	if r < s {
		g = r
		i = d
		goto q
	}
	goto u
r:
	q = 0
	goto s
b:
	m.StepsLeft = b
	return 0
t:
	d = i
	goto d
v:
	s = -1
	goto w
k:
	if d == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = base.B2i32(0 < F)
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	goto l
x:
	t = 0
	goto y
m:
	c = 0
	goto a
n:
	o = d + 8
	goto o
p:
	m.StepsLeft = b - 1
	I = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn6630(m, 0, f+12, u, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K
	goto a
}
func Fn7939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, w, j, B, k, C, f, d, l, n, D, E, F, o, G int32
	var H, I, J, x, y, K, L, N, e, z, O, g, P, i, Q, R int32
	var S, T, U, V, W, p, q, A, r, s, X, Y, Z, t, aa, ab int32
	var ac, ad, u, v int32
	_ = ac
	h = 0
	c = l0 + 12
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	if w != 0 {
		k = w
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		k = j
		goto c
	}
	v = 0
d:
	m.StepsLeft = a
	return v
c:
	if k == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(b, uint32(k)))
	f = C
k:
	if 0 < f {
		goto l
	}
	y = h
m:
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	L = Fn6231(m, K, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		u = h
		goto e
	}
	e = y
n:
	m.StepsLeft = a - 1
	z = Fn6528(m, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6557(m, 12972536)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	m.StepsLeft = a - 1
	i = Fn6557(m, 12971236)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	S = Fn6231(m, R, i)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6623(m, i, l2, l3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = g
o:
	if p == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = 0
	if base.B2i32(r == s)|base.B2i32(e < s) != 0 {
		t = s
		goto g
	}
	X = *(*int32)(unsafe.Add(b, uint32(r)))
	if X <= e {
		t = 0
		goto g
	}
	Y = *(*int32)(unsafe.Add(b, uint32(r)+4))
	Z = *(*int32)(unsafe.Add(b, uint32(Y+e<<2)))
	t = Z
g:
	m.StepsLeft = a - 1
	Fn6852(m, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	ac = Fn6237(m, ab, e, p)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 1
e:
	v = u
	goto d
a:
	m.StepsLeft = a
	return 0
j:
	f = -1
	goto k
l:
	d = h
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(d < n) != 0 {
		o = n
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	if D <= d {
		o = 0
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(l)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E+d<<2)))
	o = F
h:
	m.StepsLeft = a - 1
	G = Fn7440(m, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn6538(m, G)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == l1 {
		e = d
		goto n
	}
	x = d + 1
	if f != x {
		d = x
		goto q
	}
	y = f
	goto m
b:
	p = 0
	goto o
f:
	m.StepsLeft = a - 1
	Fn6609(m, g, 12972536)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6582(m, i)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
p:
	if f != e {
		u = h
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(q)))
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = A - 1
i:
	v = 0
	goto d
}
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, l, n, o, e, p, c, q, f, r, s, g, t int32
	var h, u, v, w, x, y, z, A, B, C, D, E int32
	if l2 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn11707(m, 112, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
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
	Fn11703(m, 8986334, 0, 8409996)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 108, d, d)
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
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8409996)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786689, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = l0
	if l1 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if s&2 == 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	v = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		m.StepsLeft = a
		return c
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6468(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6468(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn11710(m, C, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	f = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = f
	if f == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = a - 1
	g = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, g, h, e, q, d, f, r, i, j, s, t, u, k, l int32
	var v, w, n, x int32
	var y, z, A, B, o, C, D int64
	p = m.G0
	b = p - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l3
	g = b + 32
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = 8685965
	h = b + 52
	if l4 != 0 {
		goto c
	}
	d = h
d:
	if l6 != 0 {
		goto e
	}
	i = d
f:
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = D
	m.StepsLeft = c - 1
	t = Fn6986(m, l0, l1, l2, b+32)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	l = base.B2i32(k < t)
	if l == k {
		goto g
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return l
c:
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8404677
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	d = b + 72
	goto d
e:
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8549413
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	i = d + 20
	goto f
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	Fn11702(m)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn11703(m, 8986334, 0, 8637441)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = c - 1
	Fn11704(m, 57, 164, n, n)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, c, g, h, f, d, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, i, E, j, F, G, H, I, k, J, K int32
	var L, N, l, O, P, n int32
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn17670(m, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn17670(m, l7)
	b = m.M
	a = m.StepsLeft
	f = g + (l2 + l4 + l9) + h + 11
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	m.StepsLeft = a - 1
	d = Fn11706(m, f, 8986334, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	n = e
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	q = Fn6662(m, c, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6668(m, c, base.I64_extend_i32_u(l2), 2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn6669(m, c, 10811056, 7)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn6669(m, c, l5, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn6669(m, c, l6, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn6669(m, c, l7, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn6669(m, c, l8, l9)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	i = c + 28
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(i))) = E
	j = 1
f:
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn6666(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8710137)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 106, k, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = e
h:
	m.StepsLeft = a - 1
	Fn6671(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = l
	goto d
g:
	K = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	L = Fn8054(m, l0, l1, l2, 2, l3, l4, d, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = L
	goto h
e:
	j = 0
	goto f
}
func Fn8112(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, e, i, j, k, u, v, w, x, l, y, n, z, o int32
	var A, p, B, C, q, g, D, E, F, G, h, H, I, J, r, s int32
	var K, t int32
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	e = l0 + 8
	i = d + -20
	j = d + -16
	k = d + -12
	if i != 0 {
		goto c
	}
d:
	if j != 0 {
		goto e
	}
f:
	if k != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	l = d + -40
	if l != 0 {
		goto i
	}
j:
	n = d + -52
	if n != 0 {
		goto k
	}
l:
	o = d + -56
	if o != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == -1 {
		h = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = 0
	if base.B2i32(C == q)|base.B2i32(p <= q) != 0 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -48
	m.StepsLeft = c - 1
	g = Fn6223(m, 1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		t = f
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	F = Fn6475(m, g, E)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		h = d + -32
		goto a
	}
	r = g
	s = 0
p:
	m.StepsLeft = c - 1
	Fn6468(m, r)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = s
o:
	m.G0 = b - -64
	m.StepsLeft = c
	return t
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	m.StepsLeft = c - 1
	H = Fn6552(m, d+-20, l1, 12999416)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = J
		s = H
		goto p
	}
b:
	m.StepsLeft = c
	return 0
}
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, S, C, D, E, F, G, T, H, U, I, J, K, c, h, L int32
	var i, j, k, d, N, l, n, o, O, p, q, r, e, P, s, t int32
	var u, Q, v, w, x, f, R, y, z, A, V, g int32
	m.StepsLeft = a - 1
	B = Fn8123(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if B <= 0 {
		g = B
		goto a
	}
	C = 1
	D = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	E = 0
	if base.B2i32(base.B2i32(l0 == C)&base.B2i32(D == 2) == E)&(base.B2i32(l0 != 8)|base.B2i32(D != C)) == E {
		goto g
	}
h:
	m.StepsLeft = a - 1
	H = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if H <= 0 {
		g = H
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(I == 2) == 0 {
		goto i
	}
j:
	K = 0
	c = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if base.B2i32(h == K)|base.B2i32(h != L) != 0 {
		l = h
		n = L
		goto c
	}
	i = c + 1
	j = 8821056
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if d == 0 {
		l = d
		n = k
		goto c
	}
	N = 1
	if d == k {
		i = i + N
		j = j + N
		goto k
	}
	l = d
	n = k
c:
	if l-n == 0 {
		A = K
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	if base.B2i32(o == 0)|base.B2i32(o != O) != 0 {
		s = o
		t = O
		goto e
	}
	p = c + 1
	q = 8775587
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if e == 0 {
		s = e
		t = r
		goto e
	}
	P = 1
	if e == r {
		p = p + P
		q = q + P
		goto l
	}
	s = e
	t = r
e:
	if s-t == 0 {
		A = 1
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	if base.B2i32(u == 0)|base.B2i32(u != Q) != 0 {
		y = u
		z = Q
		goto f
	}
	v = c + 1
	w = 8775675
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if f == 0 {
		y = f
		z = x
		goto f
	}
	R = 1
	if f == x {
		v = v + R
		w = w + R
		goto m
	}
	y = f
	z = x
f:
	if y-z != 0 {
		goto n
	}
	A = 2
d:
	if l0 != 2 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	g = 1
a:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
g:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if !(2 < uint32(F)) {
		G = *(*int32)(unsafe.Add(b, uint32(F<<3)+uint32(_consts[100])))
		*(*int32)(unsafe.Add(b, uint32(l2)+24)) = G
		m.StepsLeft = a - 1
		T = Fn17670(m, G)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l2)+20)) = T
		goto h
	}
	m.StepsLeft = a
	return 0
i:
	J = 1
	if base.B2i32(l0 != 2)|base.B2i32(I != J) != 0 {
		g = J
		goto a
	}
	goto j
n:
	m.StepsLeft = a
	return 0
o:
	V = *(*int32)(unsafe.Add(b, uint32(A<<3)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = V
	goto p
}
func Fn8256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, u, f, v, w, x, c, y, z, g, A, h, B, C, D int32
	var i, E, F, G, o, j, k, p, q, r, s, t, H, I, J, l int32
	var K, L, N, n, O int32
	_ = K
	e = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if u == e {
		goto e
	}
f:
	m.StepsLeft = a - 1
	c = Fn8643(m, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if z != 0 {
		goto h
	}
	h = e
i:
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = *(*int32)(unsafe.Add(b, uint32(d)+8))
	D = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	i = Fn7835(m, c, B, C, D, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6504(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < i {
		goto j
	}
	m.StepsLeft = a - 1
	Fn8644(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = i
b:
	m.StepsLeft = a
	return n
c:
	m.StepsLeft = a - 1
	Fn8644(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	f = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	if f == 0 {
		n = e
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn6475(m, f, 65537)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = e
		goto b
	}
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	g = Fn6503(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6506(m, g, 3216, l0)
	b = m.M
	a = m.StepsLeft
	h = g
	goto i
j:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(b, uint32(G)))
	if o != 912 {
		l = o
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	k = *(*int32)(unsafe.Add(b, uint32(j)+32))
	p = *(*int32)(unsafe.Add(b, uint32(j)+24))
	q = *(*int32)(unsafe.Add(b, uint32(j)+28))
	if p|q == 0 {
		goto k
	}
	r = q
l:
	if k != -2 {
		goto m
	}
	s = 0
n:
	m.StepsLeft = a - 1
	t = Fn8683(m, p, r, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = t
	if t == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	l = J
d:
	m.StepsLeft = a - 1
	K = Fn8198(m, l1, l, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
k:
	if k == -2 {
		l = 912
		goto d
	}
	r = 0
	goto l
m:
	s = k
	goto n
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, o, p, q, h, r, s, t, i, d, f, u, j, v int32
	var w, x, k, y, z, e int32
	var l, A, B int64
	n = m.G0
	c = n - 80
	m.G0 = c
	g = -1
	if l2 < 0 {
		e = g
		goto b
	}
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8605493)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, h, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 920 {
		goto c
	}
	if i != 28 {
		e = g
		goto b
	}
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8588906
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	A = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = B
	m.StepsLeft = b - 1
	j = Fn8385(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	switch j + 2 {
	case 0:
		goto g
	default:
		e = j
		goto b
	case 3:
		goto h
	}
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o&8 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn11710(m, l1, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 1
	goto b
g:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8588877)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = -2
	goto b
}
func Fn8284(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, as, J, at, au, av, k, aw, K, L, ax, c, ay, N, O, az int32
	var aA, j, n, o, p, aB, P, aC, q, l, Q, R, S, r, T, U int32
	var s, t, V, W, u, v, X, w, x, Y, y, z, Z, aa, ab, ac int32
	var ad, ae, af, ag, aD, A, ah, ai, B, aj, C, D, ak, E, F, al int32
	var G, H, am, an, I, aE, aF, ao, ap, aG, g, d, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aq, aP, ar, e, f, h, aQ, aR, aS, aT, aU int32
	var aV, aW int64
	i = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	J = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if J != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	k = Fn6397(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if K == 0 {
		goto h
	}
	c = K
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	N = l0 + 8
	O = 0
	m.StepsLeft = b - 1
	az = Fn7233(m, ay, N, O, O)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = o - 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aB&4 != 0 {
		goto k
	}
	if o == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(aD+p<<2)))
	ah = 0
	ai = 16
	B = int32(uint32(A) >> (uint(ai) % 32))
	if B != 0 {
		goto m
	}
	aj = ah
n:
	if B != 0 {
		goto o
	}
	C = A
p:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto q
	}
	ak = 0
r:
	if D != 0 {
		goto s
	}
	E = C
t:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto u
	}
	al = 0
v:
	if F != 0 {
		goto w
	}
	G = E
x:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto y
	}
	am = 0
z:
	if H != 0 {
		goto A
	}
	an = G
B:
	I = p<<5 | base.B2i32(A != ah) | aj | ak | al | am + base.B2i32(1 < uint32(an))
d:
	m.StepsLeft = b - 1
	aE = Fn7225(m, k, N, I, 80, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ao == 0 {
		goto C
	}
	g = ao
D:
	m.StepsLeft = b - 1
	d = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		e = g
		f = c
		h = i
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI&-4 | (aJ&1 | 4) | 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aM = Fn6883(m, g, aK, d, aL, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6466(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aM == 0 {
		e = g
		f = c
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	aq = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aP + aq
	e = g
	f = c
	h = aq
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aQ != e {
		goto E
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aS != f {
		goto G
	}
f:
	m.StepsLeft = b - 1
	Fn6401(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
g:
	m.StepsLeft = b - 1
	at = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		m.StepsLeft = b
		return at
	}
a:
	m.StepsLeft = b
	return 0
c:
	ar = 0
	e = ar
	f = ar
	h = i
	goto b
h:
	m.StepsLeft = b - 1
	L = Fn6223(m, 9)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	c = L
	goto i
j:
	e = 0
	f = c
	h = i
	goto b
e:
	e = 0
	f = c
	h = i
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < P {
		goto H
	}
	af = n
I:
	if o != 0 {
		goto J
	}
	ag = 0
K:
	I = ag
	goto d
H:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	q = aC
	l = p
	Q = n
	R = P
	S = n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto M
	}
	r = -1
N:
	T = 0
	U = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(U) % 32))
	if t != 0 {
		goto O
	}
	V = T
P:
	W = 0
	if t != 0 {
		goto Q
	}
	u = s
R:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto S
	}
	X = W
T:
	if v != 0 {
		goto U
	}
	w = u
V:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto W
	}
	Y = 0
X:
	if x != 0 {
		goto Y
	}
	y = w
Z:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto aa
	}
	Z = 0
ab:
	if z != 0 {
		goto ac
	}
	aa = y
ad:
	if l != 0 {
		goto ae
	}
	ab = V | base.B2i32(s != W) | X | Y | Z + base.B2i32(1 < uint32(aa))
af:
	ac = (r^-1)&32 + Q + ab
	ad = 1
	ae = R - ad
	if ae != 0 {
		q = q + 4
		l = l - ad
		Q = ac
		R = ae
		S = r
		goto L
	}
	af = ac
	goto I
M:
	r = S
	goto N
O:
	V = U
	goto P
Q:
	u = t
	goto R
S:
	X = 8
	goto T
U:
	w = v
	goto V
W:
	Y = 4
	goto X
Y:
	y = x
	goto Z
aa:
	Z = 2
	goto ab
ac:
	aa = z
	goto ad
ae:
	ab = T
	goto af
J:
	ag = af
	goto K
l:
	I = 0
	goto d
m:
	aj = ai
	goto n
o:
	C = B
	goto p
q:
	ak = 8
	goto r
s:
	E = D
	goto t
u:
	al = 4
	goto v
w:
	G = F
	goto x
y:
	am = 2
	goto z
A:
	an = H
	goto B
C:
	m.StepsLeft = b - 1
	ap = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ap == 0 {
		goto e
	}
	g = ap
	goto D
E:
	m.StepsLeft = b - 1
	Fn6468(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn6468(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, c, r, s, t, i, u, v, w, x, y, z, j, A, B int32
	var C, D, E, d, f, k, l, F, n, h, G, H, I, J, o, K int32
	var e int32
	var p, L, N int64
	_, _ = w, B
	g = 0
	q = m.G0
	c = q - 160
	m.G0 = c
	base.MemoryFill(m, c+32, g, int32(80))
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8710649)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return e
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == 0 {
		goto f
	}
	d = c + 112
	f = c + 32
	k = 80
	l = 0
	if base.B2i32(f == l)|k == l {
		goto g
	}
	n = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8426038
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(h))) = p
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = G
	L = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = N
	m.StepsLeft = b - 1
	H = Fn8383(m, l0, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	o = Fn7989(m, J, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = 1
	goto b
c:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if r&49648 != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	w = Fn6280(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8766705)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6281(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn8388(m, l0, -1, 49648, 13, 0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
g:
	m.StepsLeft = b - 1
	F = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	n = F
	goto h
}
func Fn8391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, q, r, j, s, t, u, h, v, w, x, y, z int32
	var A, B, C, D, E, f, d, g, F, k, i, G, H, I, e int32
	var l, J, K int64
	_, _, _ = t, w, y
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = m.G0
	c = o - 80
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8710503)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
e:
	if n == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	f = 8986334
h:
	d = c + 32
	g = 0
	if base.B2i32(f == g)|g == g {
		goto i
	}
	k = g
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8426038
	i = c + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = l
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = G
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = K
	m.StepsLeft = b - 1
	H = Fn8382(m, l0, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&49648 != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	t = Fn6280(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn8390(m, l0, -1, 49648, 1, l1, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == -2 {
		goto k
	}
	m.StepsLeft = b - 1
	y = Fn6283(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h <= 0 {
		e = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		e = 1
		goto b
	}
l:
	m.StepsLeft = b - 1
	B = Fn8388(m, l0, -1, 49648, 1, 0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto b
k:
	m.StepsLeft = b - 1
	w = Fn6281(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
g:
	m.StepsLeft = b - 1
	D = Fn8544(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto h
i:
	m.StepsLeft = b - 1
	F = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	k = F
	goto j
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, d, g, h, y, z, A, i, j, k, p, q, r, l, s int32
	var n, f, B, C, t, D, u, o, E, F, v, G, H, w, I, J int32
	var K, L, N, c int32
	e = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = e
		goto a
	}
	if 0 < l1 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn6821(m, d+12, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if 0 <= o {
		goto g
	}
c:
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
f:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != y {
		c = e
		goto a
	}
	if l1 == 22 {
		goto h
	}
	if l5 != h {
		c = e
		goto a
	}
	i = 0
	if l5 == i {
		n = i
		goto d
	}
	j = g
	k = l4
	p = l5
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q == r {
		goto j
	}
	n = q - r
d:
	f = base.B2i32(n == 0)
k:
	if base.B2i32(l6 == 0)|base.B2i32(f <= 0) != 0 {
		c = f
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn6266(m, B, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = t
	if t != 0 {
		goto l
	}
	u = -1
m:
	c = u
	goto a
h:
	m.StepsLeft = a - 1
	z = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, h, l4, l5, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		f = z
		goto k
	}
b:
	m.StepsLeft = a
	return 0
j:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto i
	}
	n = i
	goto d
l:
	u = f
	goto m
e:
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11710(m, L, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = v
	goto a
g:
	F = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, F, o, l4, l5, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.B2i32(l6 == 0)|base.B2i32(v <= 0) != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = Fn6266(m, H, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = w
	if w != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11710(m, J, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, i, c, j, u, d, v, k, w, x, y, l, n, f, o int32
	var p, z, A, h, q, r, s, B, C, t, D int32
	if l0 == 0 {
		goto e
	}
	if l1&255 == 0 {
		goto f
	}
	g = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == 0 {
		c = g
		goto b
	}
	e = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(5 <= uint32(i-9))&base.B2i32(i != 32) != 0 {
		c = e
		goto b
	}
	e = e + 1
	goto h
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8423689)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11704(m, 14, s, t, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	s = 115
	goto c
f:
	s = 524550
	goto c
i:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a - 1
	j = Fn17662(m, c, l1)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u == l1&255 {
		goto j
	}
	d = 0
k:
	if c != d {
		goto l
	}
m:
	k = 0
	m.StepsLeft = a - 1
	w = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, k, k, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
n:
	if 0 < h {
		goto o
	}
	r = h
p:
	goto i
q:
	if d != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	y = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	l = y + c
s:
	n = l - 1
	if l2 == 0 {
		p = n
		goto d
	}
	f = n
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(5 <= uint32(o-9))&base.B2i32(o != 32) != 0 {
		p = f
		goto d
	}
	f = f - 1
	goto t
j:
	d = j
	goto k
l:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		goto q
	}
	goto m
a:
	m.StepsLeft = a
	return 0
r:
	l = d
	goto s
d:
	m.StepsLeft = a - 1
	z = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, c, p-c+1, l4)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
	goto n
o:
	q = 1
	if d != 0 {
		g = d + q
		goto g
	}
	r = q
	goto p
}
func Fn8692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, h, o, i, p, q, e, r, f, s, t, j, u, k int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, l, I, J int32
	var K, L, N, d int32
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(b, uint32(h)+92))
	if o&61440 != 4096 {
		e = 5
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	if i == 0 {
		e = -1
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn6619(m, i, 13009892, c+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	e = 16
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	f = Fn8676(m, r, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f <= 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	m.StepsLeft = a - 1
	A = Fn6528(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	E = Fn7856(m, l0, A, e, C, D, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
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
	Fn11703(m, 8986334, 0, 8686107)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 524301, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6388(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11712(m, L, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	d = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, j, 8686107)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 524301, k, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6388(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = j
	goto b
f:
	d = 1
	goto b
}
func Fn8803(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, b, j, t, k, e, g, l, n, h, u, o, v, p, w int32
	var q, x, r, y, i int32
	var d int64
	f = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == f {
		goto c
	}
	k = l0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	if l1 == 0 {
		goto a
	}
	e = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = l1 + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == 0 {
		goto a
	}
	n = 8
	h = b + n + e
	u = l & 223
	*(*uint8)(unsafe.Add(a, uint32(h+n))) = uint8(u)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if o == 0 {
		goto a
	}
	v = o & 223
	*(*uint8)(unsafe.Add(a, uint32(h+9))) = uint8(v)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if p == 0 {
		goto a
	}
	w = p & 223
	*(*uint8)(unsafe.Add(a, uint32(h+10))) = uint8(w)
	q = e + 3
	if q != 63 {
		e = q
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = c - 1
	r = Fn6366(m, x, b+8)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	i = y
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	j = Fn8804(m, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	if j == 0 {
		i = f
		goto b
	}
	k = j
	goto d
g:
	m.StepsLeft = c
	return 0
f:
	i = 0
	goto b
}
func Fn9132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, p, b, g, h, i, e, d, j, q, r, s, t, u, v, w int32
	var x, y, k, l, n, o int32
	var z, A, B, C int64
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l4&7|base.B2i32(uint32(l4+2147483647) < 2147483663) == f {
		goto a
	}
	o = f
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return o
a:
	if l4 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
	g = 10822944
f:
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	h = 0
	i = 1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 0
	d = i
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e + l2 + 8
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	m.StepsLeft = c - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, b, b, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	s = r ^ d
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(s)
	if 256 <= uint32(d) {
		goto j
	}
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = B
	k = d + 1
	l = e + 8
	if uint32(l) < uint32(l4) {
		e = l
		d = k
		goto h
	}
	n = h + 1
	if n != 6 {
		h = n
		i = k
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = C
	o = l4 + 8
	goto b
c:
	base.MemoryCopy(m, l2+8, l3, l4)
	goto d
e:
	g = l1
	goto f
i:
	m.StepsLeft = c
	return 0
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	u = t ^ int32(uint32(d)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	w = v ^ int32(uint32(d)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	y = x ^ int32(uint32(d)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(y)
	goto k
}
func Fn9533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, c, z, d, A, e, B, n, k, o, C, f, D, E, F int32
	var G, p, h, q, r, s, t, H, i, u, l, j, v, I, J, w int32
	var K, L, x, N, O, P, Q int32
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11707(m, 20, 8986334, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn9529(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if B == -1 {
		i = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 0
	if n == k {
		f = k
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		f = k
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = C
d:
	if f == 0 {
		i = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	F = Fn8523(m, D, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = g
		goto c
	}
	p = 0
	h = base.B2i32(f == p)
	if h == p {
		goto f
	}
g:
	if h == 0 {
		goto h
	}
i:
	if h == 0 {
		goto j
	}
k:
	if h == 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = H
	i = 1
c:
	if i == 0 {
		goto e
	}
	u = 8
	l = c + u
	j = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v != 0 {
		goto n
	}
	w = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	x = 1
p:
	if x == 0 {
		goto e
	}
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	q = 4
	base.MemoryCopy(m, d+q, e+q, f)
	goto g
h:
	r = 36
	base.MemoryCopy(m, d+r, e+r, f)
	goto i
j:
	s = 68
	base.MemoryCopy(m, d+s, e+s, f)
	goto k
l:
	t = 100
	base.MemoryCopy(m, d+t, e+t, f)
	goto m
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn9530(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8843(m, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	I = Fn8504(m, v)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(j)+4))
		w = J
		goto o
	}
	x = 0
	goto p
}
func Fn9684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, f, e, d, g, K int32
	var L, h, N, O, i, P, Q int32
	var R, S int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11707(m, 80, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	o = Fn8853(m, l, n, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	s = Fn8853(m, q, r, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	w = Fn8853(m, u, v, c+32, c+48)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	A = Fn8853(m, y, z, c+36, c+52)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	E = Fn8853(m, C, D, c+40, c+56)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	I = Fn8853(m, G, H, c+44, c+60)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	f = 4
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	i = 1
g:
	if i != 0 {
		R = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = R
		S = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = S
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn9685(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	K = Fn8404(m, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = L
		goto f
	}
	i = 0
	goto g
}
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, u, v, j, w, x, r, y, z, A, l, h, n, e int32
	var o, s, p, B, C, D, E, F, G, q, H, I, J, K, i, L int32
	var N, t, k, O, P, d int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if base.B2i32(l3 == c)|base.B2i32(l4 == c) == c {
		goto d
	}
e:
	r = l0 + 20
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	z = Fn8621(m, f, r, y, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	l = l0 + 84
	n = l1
	o = l2
	p = l
	h = n
	e = o
	s = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	C = Fn8622(m, f, s, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(E) < uint32(e) {
		goto g
	}
	m.StepsLeft = a - 1
	J = Fn8623(m, f, l, 0, 64)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = c
		goto b
	}
	if e != 0 {
		goto h
	}
i:
	i = 0
	m.StepsLeft = a - 1
	L = Fn9730(m, l0, i, l3, l4, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	t = 1
	if l4 == 0 {
		d = t
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	O = Fn9730(m, l0, 1, l3, l4, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = t
		goto b
	}
c:
	d = 0
b:
	m.StepsLeft = a
	return d
d:
	g = 0
	m.StepsLeft = a - 1
	u = Fn9730(m, l0, g, l3, l4, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	w = Fn9730(m, l0, 1, l3, l4, j, j, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = c
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	F = Fn8623(m, f, h, 0, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	H = Fn8621(m, f, r, q, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		n = q + h
		o = e - q
		p = h
		h = n
		e = o
		s = p
		goto f
	}
	d = c
	goto b
h:
	base.MemoryCopy(m, h, l, e)
	goto i
}
func Fn9818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, B, C, f, h, i, j, k, l, n, o, p, q, r, s, t int32
	var g, u, v, w, x, y, z, A, d, e int32
	c = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(l2) {
		e = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		e = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(A) < uint32(l4) {
		goto c
	}
	d = l4
d:
	if base.B2i32(l1 == 0)|base.B2i32(d == 0) != 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, l1, z, d)
	e = d
a:
	m.StepsLeft = b
	return e
b:
	if l3 == 0 {
		e = c
		goto a
	}
	if l3 != 1 {
		goto e
	}
	u = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = v<<13 ^ v
	x = int32(uint32(w)>>17) ^ w
	y = x<<5 ^ x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*uint8)(unsafe.Add(a, uint32(l1+u))) = uint8(y)
g:
	m.StepsLeft = b
	return l3
e:
	f = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = 13
	j = h<<(uint(i)%32) ^ h
	k = 17
	l = int32(uint32(j)>>(uint(k)%32)) ^ j
	n = 5
	o = l<<(uint(n)%32) ^ l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	p = l1 + f
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = q<<(uint(i)%32) ^ q
	s = int32(uint32(r)>>(uint(k)%32)) ^ r
	t = s<<(uint(n)%32) ^ s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(t)
	g = f + 2
	if l3&-2 != g {
		f = g
		goto h
	}
	if l3&1 == 0 {
		goto g
	}
	u = g
	goto f
c:
	d = A
	goto d
}
func Fn9935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, r, i, d, s, t, u, v, w, x, y, z, A, e int32
	var B, j, k, C, l, D, n, E, F, G, H, o, I, J, f, g int32
	var K, L, p int32
	h = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if r != 0 {
		goto c
	}
	i = 8849222
d:
	m.StepsLeft = a - 1
	d = Fn8053(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if uint32(l3) < uint32(t) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn8057(m, 8814352, y, z, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		p = h
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	k = 8
	C = j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(C)
	l = c + 16
	D = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = c + 14
	m.StepsLeft = a - 1
	E = Fn8055(m, e, l, D, 10840612, n, 8603263, l2, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		g = 0
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+28))
	H = *(*int32)(unsafe.Add(b, uint32(d)+16))
	o = 0
	m.StepsLeft = a - 1
	I = Fn8056(m, e, l1, G, l, H, 10840612, n, 8603241, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = e
	g = base.B2i32(I != 0)
b:
	m.StepsLeft = a - 1
	Fn6378(m, c+16, 64)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6985(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = g
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return p
c:
	i = 8852085
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8644427)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	Fn11704(m, 57, 230, 8415423, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	g = h
	goto b
}
func Fn9963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, i, p, H, q, r, f, I, s, J, K, g, j, L, k int32
	var N, t, u, O, v, P, Q, w, R, x, l, y, S, z, A, h int32
	var T, U, V, W, B, X, C, n, D, Y, E, F, d, Z, aa, ab int32
	var ac, G, ad, ae, e int32
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	i = l1
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn17663(m, 8542079, p)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto k
	}
	q = i + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		i = q
		p = r
		goto j
	}
d:
	f = 0
l:
	if f == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	switch I {
	case 0:
		s = 8849158
		goto f
	case 1:
		goto m
	default:
	}
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483427)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return e
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto h
	}
	l = l1
	y = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	S = Fn17663(m, 8496297, y)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto o
	}
	z = l + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		l = z
		y = A
		goto n
	}
h:
	h = 0
p:
	if h != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C == 0 {
		goto i
	}
	n = l1
	D = C
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn17663(m, 8588951, D)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto t
	}
	E = n + 20
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	if F != 0 {
		n = E
		D = F
		goto s
	}
i:
	d = 0
u:
	if d == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11710(m, ab, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = G
	m.StepsLeft = a - 1
	ad = Fn6694(m, d, l0+16, G, l0+20)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		e = c
		goto b
	}
c:
	e = 1
	goto b
k:
	f = i
	goto l
f:
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if J != 4 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+8))
	g = K
	j = s
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	k = Fn6252(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	t = Fn6252(m, N)
	b = m.M
	a = m.StepsLeft
	if k != t {
		v = t
		goto w
	}
	u = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O != 0 {
		g = g + u
		j = j + u
		goto v
	}
	v = k
w:
	if k-v == 0 {
		goto e
	}
	goto g
m:
	s = 8852026
	goto f
a:
	m.StepsLeft = a
	return 0
o:
	h = l
	goto p
q:
	T = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if T != 4 {
		e = c
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, U, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	B = Fn6265(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = B
	if B == 0 {
		e = c
		goto b
	}
	goto r
t:
	d = n
	goto u
}
func Fn10046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, l, z, n, o, c, A, B, C, D, p, q, r, f int32
	var E, g, F, s, h, t, G, u, v, d, H, w, I, J, K, x int32
	var L, N, O, P, Q, R, i, S, T, y, U int32
	j = 0
	if base.B2i32(l1 == j)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8415061, l)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto h
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto g
	}
c:
	c = 0
i:
	if c != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	h = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn17663(m, 8496297, t)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto m
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto l
	}
d:
	d = 0
n:
	if d != 0 {
		goto o
	}
p:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	P = Fn8845(m, l0+16, l1, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8765846)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, y, y)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
h:
	c = e
	goto i
j:
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A != 5 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6396(m, B, C, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 1
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(q) <= uint32(p) {
		goto q
	}
	r = q
r:
	m.StepsLeft = a - 1
	f = Fn6393(m, r, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	if f == 0 {
		i = j
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	goto k
a:
	m.StepsLeft = a
	return 0
q:
	r = p
	goto r
s:
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	base.MemoryCopy(m, f, F, g)
	goto t
m:
	d = h
	goto n
o:
	H = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if H != 4 {
		goto f
	}
	w = 0
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11710(m, I, 8986334, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	x = Fn6265(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = x
	if x == 0 {
		i = w
		goto b
	}
	goto p
e:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = base.B2i32(R != 0)
	goto b
}
func Fn10123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var d, y, z, A, B, C, D, E, F, c, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, e, f, g int32
	if l4 != 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	E = Fn10143(m, y, z, 8762959, l0, 0, l1, B, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	c = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	N = Fn10143(m, G, H, 8762959, l0, c, l1, J, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		f = c
		g = c
		goto e
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn8196(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8196(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = 0
	f = e
	g = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b
	return g
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	o = Fn10143(m, h, i, 8415061, l0, 0, l3, k, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = Fn10143(m, q, r, 8415061, l0, 1, l3, t, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	m.StepsLeft = b
	return d
}
func Fn10132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, f, j, k, l, n, o, p, g, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	m.StepsLeft = a - 1
	c = Fn6268(m, l0, 28)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	e = Fn6265(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto b
	}
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == 0 {
		goto g
	}
	switch l1 & 3 {
	case 0:
		goto h
	default:
	case 3:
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
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8542502)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 57, 250, 8721233, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11710(m, v, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn8196(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8196(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11710(m, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a
	return c
i:
	m.StepsLeft = a - 1
	n = Fn8217(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = Fn8217(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if r == 0 {
		goto c
	}
	m.StepsLeft = a
	return c
h:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	m.StepsLeft = a
	return c
}
func Fn10631(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, g, d, l, n, e, o, p, h, q, i, r, s int32
	var t, u, v, w, x, y, z, A int32
	var B, C, D, E, F int64
	m.StepsLeft = b - 1
	c = Fn11707(m, 44, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto h
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if o == 0 {
		goto i
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	i = Fn6268(m, h, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	if i != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8644(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn8395(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8395(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11710(m, y, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = g + 1
	if base.B2i32(0 < g) == 0 {
		goto l
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n + 1
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = p + 1
	goto c
j:
	m.StepsLeft = b
	return c
k:
	m.StepsLeft = b
	return c
}
func Fn11175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, s, i, k, t, f, u, l, n, v, g, o, w, x, j int32
	var p, q, h, y, r, z, A, B, C, D, E, F, c, G int32
	var H, I, J, K, L, N int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = m.G0
	f = t - 16
	m.G0 = f
	if k == d {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = u
d:
	n = i - 1454
	if uint32(n) <= 2 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		c = d
		goto a
	}
	o = i - 1454
	if 2 < uint32(o) {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l1 != w+22 {
		c = d
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[103])))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	p = 8
	J = *(*int64)(unsafe.Add(a, uint32(e+p)))
	K = *(*int64)(unsafe.Add(a, uint32(j+p)))
	q = 14
	L = *(*int64)(unsafe.Add(a, uint32(e+q)))
	N = *(*int64)(unsafe.Add(a, uint32(j+q)))
	if H^I|(J^K)|(L^N) != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn10066(m, l, l2+4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	r = 22
	m.StepsLeft = b - 1
	z = Fn10072(m, e+r, l1-r, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8776142)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn11704(m, 57, 141, 8809597, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10067(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = d
a:
	m.G0 = f + 16
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
c:
	l = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[102])))
	g = v
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	c = h
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + l1
	goto i
}
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, s, i, k, t, f, u, l, n, v, g, o, w, x, j int32
	var p, q, h, y, r, z, A, B, C, D, E, F, c, G int32
	var H, I, J, K, L, N int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = m.G0
	f = t - 16
	m.G0 = f
	if k == d {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = u
d:
	n = i - 1457
	if uint32(n) <= 2 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		c = d
		goto a
	}
	o = i - 1457
	if 2 < uint32(o) {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if l1 != w+22 {
		c = d
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[105])))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	p = 8
	J = *(*int64)(unsafe.Add(a, uint32(e+p)))
	K = *(*int64)(unsafe.Add(a, uint32(j+p)))
	q = 14
	L = *(*int64)(unsafe.Add(a, uint32(e+q)))
	N = *(*int64)(unsafe.Add(a, uint32(j+q)))
	if H^I|(J^K)|(L^N) != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn10007(m, l, l2+4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	r = 22
	m.StepsLeft = b - 1
	z = Fn9984(m, h, e+r, l1-r)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8776165)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn11704(m, 57, 141, 8809597, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10009(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = d
a:
	m.G0 = f + 16
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
c:
	l = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[104])))
	g = v
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	c = h
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + l1
	goto i
}
func Fn11240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, e, c, d, bc, bd, W, X, s, Y, j, k, Z, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, aa int32
	var ab, t, ac, u, l, ad, ae, af, n, v, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, w, as, o, x, y, z, at, au, A, h int32
	var av, bw, bx, by, B, aw, ax, ay, bz, C, D, E, az, f, F, aA int32
	var G, bA, bB, bC, aB, bD, aC, aD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, aE, aF, H, aG, I, p, aH, aI int32
	var aJ, q, J, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, K int32
	var aW, r, L, N, O, aX, aY, P, i, aZ, bU, bV, bW, Q, a0, a1 int32
	var a2, bX, R, S, T, a3, g, U, a4, V, bY, bZ, b0, a5, b1, a6 int32
	var a7, b2, b3, a8, b4, b5, a9, ba int32
	bb = m.G0
	e = bb - 144
	m.G0 = e
	c = l0 + 20
	d = l0 + 12
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	W = bc
	X = bd
	s = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		Y = l1 + s
		j = *(*int32)(unsafe.Add(a, uint32(Y+4)))
		k = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = 159
		be = W&Z | 32
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(be)
		bf = X&Z | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bf)
		*(*int32)(unsafe.Add(a, uint32(e)+128)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+136)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+132)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+140)) = j
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bh)
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bj)
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bl)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bn)
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bp)
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(br)
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bt)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(bv)
		aa = *(*int32)(unsafe.Add(a, uint32(d)))
		ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
		t = 4
		ac = (aa ^ int32(uint32(ab)>>(uint(t)%32))) & 252645135
		u = ac<<(uint(t)%32) ^ ab
		l = 18
		ad = -859045888
		ae = (u<<(uint(l)%32) ^ u) & ad
		af = int32(uint32(ae)>>(uint(l)%32)) | ae ^ u
		n = 1
		v = ac ^ aa
		ag = (v<<(uint(l)%32) ^ v) & ad
		ah = int32(uint32(ag)>>(uint(l)%32)) | ag ^ v
		ai = 1431655765
		aj = (int32(uint32(af)>>(uint(n)%32)) ^ ah) & ai
		ak = aj ^ ah
		al = 8
		am = aj<<(uint(n)%32) ^ af
		an = (int32(uint32(ak)>>(uint(al)%32)) ^ am) & 16711935
		ao = an ^ am
		ap = an<<(uint(al)%32) ^ ak
		aq = (int32(uint32(ao)>>(uint(n)%32)) ^ ap) & ai
		ar = aq ^ ap
		w = aq<<(uint(n)%32) ^ ao
		as = 16
		o = e
		x = int32(uint32(ar)>>(uint(t)%32))&251658240 | w&65280 | w<<(uint(as)%32)&16711680 | int32(uint32(w)>>(uint(as)%32))&255
		y = ar
		z = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			at = 1
			au = at << (uint(z) % 32) & 33027
			if au != 0 {
				A = at
			} else {
				A = 2
			}
			h = int32(uint32(x) >> (uint(A) % 32))
			av = 10831520
			bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>5)&12+av+int32(uint32(h)>>6)&240)+1280))
			bx = *(*int32)(unsafe.Add(a, uint32(h&63<<2)+uint32(_consts[107])))
			by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>13)&252)+uint32(_consts[108])))
			if au != 0 {
				B = 27
			} else {
				B = 26
			}
			aw = int32(int64(h) | int64(x<<(uint(B)%32)))
			ax = 20
			ay = 192
			bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>19)&60+av+int32(uint32(aw)>>(uint(ax)%32))&ay)+1792))
			C = bw | bx | by | bz
			D = 16
			E = 2
			az = 268435455
			f = int32(uint32(y&az) >> (uint(A) % 32))
			F = 4
			aA = 12
			G = 10831520
			bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(F)%32))&aA+G+int32(uint32(f)>>5)&240)+256))
			bB = *(*int32)(unsafe.Add(a, uint32(f&63<<(uint(E)%32))+uint32(_consts[109])))
			bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>11)&60+G+int32(uint32(f)>>(uint(aA)%32))&ay)+512))
			aB = int32(int64(f) | int64(y<<(uint(B)%32)))
			bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>18)&F+G+int32(uint32(f)>>19)&24+int32(uint32(aB)>>(uint(ax)%32))&224)+768))
			aC = bA | bB | bC | bD
			*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotl(C<<(uint(D)%32), E) | aC&65535<<(uint(E)%32)
			*(*int32)(unsafe.Add(a, uint32(o+F))) = (C&67043328|int32(uint32(aC)>>(uint(D)%32)))<<6 | int32(uint32(C)>>26)
			aD = z + 1
			if aD != D {
				o = o + 8
				x = aw & az
				y = aB
				z = aD
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn9240(m, e+136, e, 1)
		a = m.M
		b = m.StepsLeft
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bH)
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bJ)
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bL)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bN)
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bP)
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bR)
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[106]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bT)
		aE = *(*int32)(unsafe.Add(a, uint32(c)))
		aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
		H = 4
		aG = (aE ^ int32(uint32(aF)>>(uint(H)%32))) & 252645135
		I = aG<<(uint(H)%32) ^ aF
		p = 18
		aH = -859045888
		aI = (I<<(uint(p)%32) ^ I) & aH
		aJ = int32(uint32(aI)>>(uint(p)%32)) | aI ^ I
		q = 1
		J = aG ^ aE
		aK = (J<<(uint(p)%32) ^ J) & aH
		aL = int32(uint32(aK)>>(uint(p)%32)) | aK ^ J
		aM = 1431655765
		aN = (int32(uint32(aJ)>>(uint(q)%32)) ^ aL) & aM
		aO = aN ^ aL
		aP = 8
		aQ = aN<<(uint(q)%32) ^ aJ
		aR = (int32(uint32(aO)>>(uint(aP)%32)) ^ aQ) & 16711935
		aS = aR ^ aQ
		aT = aR<<(uint(aP)%32) ^ aO
		aU = (int32(uint32(aS)>>(uint(q)%32)) ^ aT) & aM
		aV = aU ^ aT
		K = aU<<(uint(q)%32) ^ aS
		aW = 16
		r = e
		L = int32(uint32(aV)>>(uint(H)%32))&251658240 | K&65280 | K<<(uint(aW)%32)&16711680 | int32(uint32(K)>>(uint(aW)%32))&255
		N = aV
		O = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aX = 1
			aY = aX << (uint(O) % 32) & 33027
			if aY != 0 {
				P = aX
			} else {
				P = 2
			}
			i = int32(uint32(L) >> (uint(P) % 32))
			aZ = 10831520
			bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>5)&12+aZ+int32(uint32(i)>>6)&240)+1280))
			bV = *(*int32)(unsafe.Add(a, uint32(i&63<<2)+uint32(_consts[107])))
			bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>13)&252)+uint32(_consts[108])))
			if aY != 0 {
				Q = 27
			} else {
				Q = 26
			}
			a0 = int32(int64(i) | int64(L<<(uint(Q)%32)))
			a1 = 20
			a2 = 192
			bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>19)&60+aZ+int32(uint32(a0)>>(uint(a1)%32))&a2)+1792))
			R = bU | bV | bW | bX
			S = 16
			T = 2
			a3 = 268435455
			g = int32(uint32(N&a3) >> (uint(P) % 32))
			U = 4
			a4 = 12
			V = 10831520
			bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(U)%32))&a4+V+int32(uint32(g)>>5)&240)+256))
			bZ = *(*int32)(unsafe.Add(a, uint32(g&63<<(uint(T)%32))+uint32(_consts[109])))
			b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>11)&60+V+int32(uint32(g)>>(uint(a4)%32))&a2)+512))
			a5 = int32(int64(g) | int64(N<<(uint(Q)%32)))
			b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>18)&U+V+int32(uint32(g)>>19)&24+int32(uint32(a5)>>(uint(a1)%32))&224)+768))
			a6 = bY | bZ | b0 | b1
			*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_rotl(R<<(uint(S)%32), T) | a6&65535<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(r+U))) = (R&67043328|int32(uint32(a6)>>(uint(S)%32)))<<6 | int32(uint32(R)>>26)
			a7 = O + 1
			if a7 != S {
				r = r + 8
				L = a0 & a3
				N = a5
				O = a7
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn9240(m, e+128, e, 1)
		a = m.M
		b = m.StepsLeft
		b2 = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j ^ b2
		b3 = *(*int32)(unsafe.Add(a, uint32(e)+128))
		a8 = k ^ b3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8
		b4 = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j ^ b4
		b5 = *(*int32)(unsafe.Add(a, uint32(e)+136))
		a9 = k ^ b5
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
		ba = s + 8
		if uint32(ba) < uint32(l2) {
			W = a8
			X = a9
			s = ba
			continue
		}
		break
		break
	}
	m.G0 = e + 144
	m.StepsLeft = b
	return
}
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var aN, c, aO, q, K, L, V, r, s, W, X, Y, d, l, N, t int32
	var e, Z, O, aP, aQ, u, v, aa, ab, f, aR, aS, ac, j, ad, n int32
	var ae, w, af, ag, P, ah, x, y, aT, ai, aU, aj, aV, ak, aW, al int32
	var am, an, aX, aY, ao, z, ap, aq, Q, R, ar, A, B, as, at, au int32
	var g, o, S, C, h, av, T, aZ, a0, D, E, aw, ax, i, a1, a2 int32
	var ay, k, az, p, aA, F, aB, aC, U, aD, G, H, a3, aE, a4, aF int32
	var a5, aG, a6, aH, aI, aJ, a7, aK, a8, I, aL, aM, J int32
	var a9, ba, bb, bc int64
	aN = m.G0
	c = aN - 16
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = aO & 7
	if l6 != 0 {
		if l2 == 0 {
			J = q
		} else {
			K = l0
			L = l1
			V = l2
			r = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if r == 0 {
					a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
					s = c + 8
					W = *(*int32)(unsafe.Add(a, uint32(s)+4))
					X = 16
					Y = *(*int32)(unsafe.Add(a, uint32(s)))
					d = int32(uint32(W) >> (uint(X) % 32))
					l = W
					N = Y
					t = int32(uint32(Y) >> (uint(X) % 32))
					e = l3
					Z = 3
					O = 5
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
						aQ = *(*int32)(unsafe.Add(a, uint32(e)))
						u = -1
						v = 65535
						aa = (aQ + (t&(d^u) + N + d&l)) & v
						ab = 1
						f = aa<<(uint(ab)%32) | int32(uint32(aa)>>15)
						aR = *(*int32)(unsafe.Add(a, uint32(e+8)))
						aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
						ac = (aS + t + l&(f^u) + d&f) & v
						j = ac<<2 | int32(uint32(ac)>>14)
						ad = (aR + l + d&(j^u) + f&j) & v
						n = ad<<3 | int32(uint32(ad)>>13)
						ae = (aP + d + f&(n^u) + n&j) & v
						w = ae<<5 | int32(uint32(ae)>>11)
						af = e + 16
						ag = O - ab
						if ag != 0 {
							d = w
							l = n
							N = f
							t = j
							e = af
							O = ag
							continue
						}
						P = Z - 1
						if P != 0 {
							if P == 2 {
								ah = 6
							} else {
								ah = 5
							}
							x = 63
							y = 2
							aT = *(*int32)(unsafe.Add(a, uint32(l3+w&x<<(uint(y)%32))))
							ai = aT + f
							aU = *(*int32)(unsafe.Add(a, uint32(l3+ai&x<<(uint(y)%32))))
							aj = aU + j
							aV = *(*int32)(unsafe.Add(a, uint32(l3+aj&x<<(uint(y)%32))))
							ak = aV + n
							aW = *(*int32)(unsafe.Add(a, uint32(l3+ak&x<<(uint(y)%32))))
							d = aW + w
							l = ak
							N = ai
							t = aj
							e = af
							Z = P
							O = ah
							continue
						}
						break
						break
					}
					al = 65535
					am = 16
					*(*int32)(unsafe.Add(a, uint32(s)+4)) = n&al | w<<(uint(am)%32)
					*(*int32)(unsafe.Add(a, uint32(s))) = f&al | j<<(uint(am)%32)
					ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = ba
				} else {
				}
				an = l4 + r
				aX = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
				aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
				ao = aX ^ aY
				*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ao)
				*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
				z = 1
				ap = (r + z) & 7
				aq = V - z
				if aq != 0 {
					K = K + z
					L = L + z
					V = aq
					r = ap
					continue
				}
				break
				break
			}
			J = ap
		}
	} else {
		if l2 == 0 {
			J = q
		} else {
			Q = l0
			R = l1
			ar = l2
			A = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if A == 0 {
					bb = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
					B = c + 8
					as = *(*int32)(unsafe.Add(a, uint32(B)+4))
					at = 16
					au = *(*int32)(unsafe.Add(a, uint32(B)))
					g = int32(uint32(as) >> (uint(at) % 32))
					o = as
					S = au
					C = int32(uint32(au) >> (uint(at) % 32))
					h = l3
					av = 3
					T = 5
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
						a0 = *(*int32)(unsafe.Add(a, uint32(h)))
						D = -1
						E = 65535
						aw = (a0 + (C&(g^D) + S + g&o)) & E
						ax = 1
						i = aw<<(uint(ax)%32) | int32(uint32(aw)>>15)
						a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
						a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
						ay = (a2 + C + o&(i^D) + g&i) & E
						k = ay<<2 | int32(uint32(ay)>>14)
						az = (a1 + o + g&(k^D) + i&k) & E
						p = az<<3 | int32(uint32(az)>>13)
						aA = (aZ + g + i&(p^D) + p&k) & E
						F = aA<<5 | int32(uint32(aA)>>11)
						aB = h + 16
						aC = T - ax
						if aC != 0 {
							g = F
							o = p
							S = i
							C = k
							h = aB
							T = aC
							continue
						}
						U = av - 1
						if U != 0 {
							if U == 2 {
								aD = 6
							} else {
								aD = 5
							}
							G = 63
							H = 2
							a3 = *(*int32)(unsafe.Add(a, uint32(l3+F&G<<(uint(H)%32))))
							aE = a3 + i
							a4 = *(*int32)(unsafe.Add(a, uint32(l3+aE&G<<(uint(H)%32))))
							aF = a4 + k
							a5 = *(*int32)(unsafe.Add(a, uint32(l3+aF&G<<(uint(H)%32))))
							aG = a5 + p
							a6 = *(*int32)(unsafe.Add(a, uint32(l3+aG&G<<(uint(H)%32))))
							g = a6 + F
							o = aG
							S = aE
							C = aF
							h = aB
							av = U
							T = aD
							continue
						}
						break
						break
					}
					aH = 65535
					aI = 16
					*(*int32)(unsafe.Add(a, uint32(B)+4)) = p&aH | F<<(uint(aI)%32)
					*(*int32)(unsafe.Add(a, uint32(B))) = i&aH | k<<(uint(aI)%32)
					bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = bc
				} else {
				}
				aJ = l4 + A
				a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
				*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
				a8 = aK ^ a7
				*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a8)
				I = 1
				aL = (A + I) & 7
				aM = ar - I
				if aM != 0 {
					Q = Q + I
					R = R + I
					ar = aM
					A = aL
					continue
				}
				break
				break
			}
			J = aL
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = J
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn11399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, d, j, k, o, e, p, A, B, q, f, r, s, l int32
	var n, t, g, u, C, v, D, h, w, x, i int32
	var E, F, G, H int64
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = z & 7
	if l6 != 0 {
		if l2 == 0 {
			i = d
		} else {
			j = l0
			k = l1
			o = l2
			e = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if e == 0 {
					E = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
					m.StepsLeft = b - 1
					Fn9240(m, c+8, l3, 1)
					a = m.M
					b = m.StepsLeft
					F = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = F
				} else {
				}
				p = l4 + e
				A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				q = A ^ B
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(q)
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
				f = 1
				r = (e + f) & 7
				s = o - f
				if s != 0 {
					j = j + f
					k = k + f
					o = s
					e = r
					continue
				}
				break
				break
			}
			i = r
		}
	} else {
		if l2 == 0 {
			i = d
		} else {
			l = l0
			n = l1
			t = l2
			g = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 0 {
					G = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
					m.StepsLeft = b - 1
					Fn9240(m, c+8, l3, 1)
					a = m.M
					b = m.StepsLeft
					H = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = H
				} else {
				}
				u = l4 + g
				C = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
				D = v ^ C
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(D)
				h = 1
				w = (g + h) & 7
				x = t - h
				if x != 0 {
					l = l + h
					n = n + h
					t = x
					g = w
					continue
				}
				break
				break
			}
			i = w
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn11600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aK, b6, k, b7, b8, aL, b9, d, aM, w, aN, z, aO, A, ca int32
	var B, cb, aP, cc, cd, aQ, ce, cf, aR, cg, ch, R, S, T, aS, U int32
	var V, aT, aU, ci, cj, aV, W, aW, aX, aY, ck, cl, aZ, cm, X, a0 int32
	var i, C, D, E, a1, Y, a2, Z, a3, aa, ab, ac, a4, l, cn, x int32
	var ad, co, cp, a5, cq, cr, ae, cs, a6, ct, a7, a8, a9, F, ba, bb int32
	var bc, bd, G, q, be, bf, bg, bh, af, n, cu, ag, cv, cw, cx, cy int32
	var ah, ai, aj, ak, cz, bi, bj, bk, H, bl, bm, bn, bo, I, r, bp int32
	var bq, br, bs, al, f, cA, am, cB, cC, cD, cE, an, ao, ap, s, cF int32
	var cG, aq, cH, cI, cJ, bt, cK, bu, cL, bv, bw, cM, bx, h, e, by int32
	var bz, j, J, K, L, bA, ar, bB, as, bC, at, au, av, bD, o, cN int32
	var y, aw, cO, cP, bE, cQ, cR, ax, cS, bF, cT, bG, bH, bI, N, bJ int32
	var bK, bL, bM, O, t, bN, bO, bP, bQ, ay, p, cU, az, cV, cW, cX int32
	var cY, aA, aB, aC, aD, cZ, bR, bS, bT, P, bU, bV, bW, bX, Q, u int32
	var bY, bZ, b0, b1, aE, g, c0, aF, c1, c2, c3, c4, aG, aH, aI, v int32
	var c5, c6, aJ, c7, c8, c9, b2, da, b3, db, b4, b5 int32
	var dc, dd int64
	_ = cM
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		goto d
	}
	if l1 != 0 {
		goto k
	}
l:
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = c + 248
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
d:
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b - 1
	aK = Fn8541(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	k = base.I32_div_s(aK, int32(2))
	if aK <= 0 {
		goto m
	}
	d = k << 3
	if l3 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	cM = Fn8892(m, l1, d, c)
	a = m.M
	b = m.StepsLeft
	bx = 4193
o:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = bx
	h = l1 + k
	e = c + 248
	by = 0
	if base.B2i32(h == by)|base.B2i32(e == by) != 0 {
		goto b
	}
	if base.B2i32(d == 128)|base.B2i32(d == 256)|base.B2i32(d == 192) == 0 {
		goto e
	}
	if d == 128 {
		goto p
	}
	if d == 192 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 14
f:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 16711935
	J = 8
	K = 24
	L = base.I32_rotr(bz&j, J) | base.I32_rotr(bz, K)&j
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = base.I32_rotr(bA&j, J) | base.I32_rotr(bA, K)&j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = base.I32_rotr(bB&j, J) | base.I32_rotr(bB, K)&j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = base.I32_rotr(bC&j, J) | base.I32_rotr(bC, K)&j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	if d == 128 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = 16711935
	bJ = 8
	bK = 24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_rotr(bI&N, bJ) | base.I32_rotr(bI, bK)&N
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = base.I32_rotr(bL&N, bJ) | base.I32_rotr(bL, bK)&N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bM
	if d == 192 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	P = 16711935
	bU = 8
	bV = 24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = base.I32_rotr(bT&P, bU) | base.I32_rotr(bT, bV)&P
	bW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bX = base.I32_rotr(bW&P, bU) | base.I32_rotr(bW, bV)&P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX
	if d != 256 {
		goto b
	}
	Q = -192
	u = bX
	bY = ar
	bZ = as
	b0 = L
	b1 = at
	aE = 10818448
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = Q + e
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 1020
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>22)&aF)+uint32(_consts[110]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>14)&aF)+uint32(_consts[111]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>6)&aF)+uint32(_consts[112]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(u&255<<2)+uint32(_consts[113]))))
	aG = c0 ^ (c1 ^ (c2<<24 ^ b0 ^ c3<<16 ^ c4<<8))
	*(*int32)(unsafe.Add(a, uint32(g+224))) = aG
	aH = bY ^ aG
	*(*int32)(unsafe.Add(a, uint32(g+228))) = aH
	aI = aH ^ bZ
	*(*int32)(unsafe.Add(a, uint32(g+232))) = aI
	v = aI ^ b1
	*(*int32)(unsafe.Add(a, uint32(g+236))) = v
	if Q == 0 {
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v&255<<2)+uint32(_consts[110]))))
	c6 = *(*int32)(unsafe.Add(a, uint32(g+208)))
	aJ = 1020
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>22)&aJ)+uint32(_consts[111]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>14)&aJ)+uint32(_consts[112]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>6)&aJ)+uint32(_consts[113]))))
	b2 = c5 ^ (c6 ^ c7<<24 ^ c8<<16 ^ c9<<8)
	*(*int32)(unsafe.Add(a, uint32(g+240))) = b2
	da = *(*int32)(unsafe.Add(a, uint32(g+212)))
	b3 = da ^ b2
	*(*int32)(unsafe.Add(a, uint32(g+244))) = b3
	db = *(*int32)(unsafe.Add(a, uint32(g+216)))
	b4 = db ^ b3
	*(*int32)(unsafe.Add(a, uint32(g+248))) = b4
	b5 = u ^ b4
	*(*int32)(unsafe.Add(a, uint32(g+252))) = b5
	Q = Q + 32
	u = b5
	bY = aH
	bZ = aI
	b0 = aG
	b1 = v
	aE = aE + 4
	goto t
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401426)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 130, aL, aL)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	aM = l1 + k
	w = 0
	if k == w {
		goto u
	}
	aN = k & 3
	if 4 <= uint32(k) {
		goto v
	}
	T = w
	aS = w
w:
	U = l1 + T
	V = aM + T
	aT = aS
	aU = aN
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aV = ci ^ cj | aT
	W = 1
	aW = aU - W
	if aW != 0 {
		U = U + W
		V = V + W
		aT = aV
		aU = aW
		goto x
	}
	aX = aV
y:
	aY = aX & 255
z:
	if aY == 0 {
		goto A
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = X
	if base.B2i32(l1 == X)|base.B2i32(c == X) != 0 {
		goto c
	}
	if base.B2i32(d == 128)|base.B2i32(d == 256)|base.B2i32(d == 192) == 0 {
		goto g
	}
	if d == 128 {
		goto B
	}
	if d == 192 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 16711935
	C = 8
	D = 24
	E = base.I32_rotr(a0&i, C) | base.I32_rotr(a0, D)&i
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = base.I32_rotr(a1&i, C) | base.I32_rotr(a1, D)&i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = base.I32_rotr(a2&i, C) | base.I32_rotr(a2, D)&i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = base.I32_rotr(a3&i, C) | base.I32_rotr(a3, D)&i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if d == 128 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = 16711935
	ba = 8
	bb = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(a9&F, ba) | base.I32_rotr(a9, bb)&F
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = base.I32_rotr(bc&F, ba) | base.I32_rotr(bc, bb)&F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	if d == 192 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = 16711935
	bl = 8
	bm = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(bk&H, bl) | base.I32_rotr(bk, bm)&H
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bo = base.I32_rotr(bn&H, bl) | base.I32_rotr(bn, bm)&H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bo
	if d != 256 {
		goto c
	}
	I = -192
	r = bo
	bp = Y
	bq = Z
	br = E
	bs = aa
	al = 10818448
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = I + c
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1020
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>22)&am)+uint32(_consts[110]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>14)&am)+uint32(_consts[111]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&am)+uint32(_consts[112]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(r&255<<2)+uint32(_consts[113]))))
	an = cA ^ (cB ^ (cC<<24 ^ br ^ cD<<16 ^ cE<<8))
	*(*int32)(unsafe.Add(a, uint32(f+224))) = an
	ao = bp ^ an
	*(*int32)(unsafe.Add(a, uint32(f+228))) = ao
	ap = ao ^ bq
	*(*int32)(unsafe.Add(a, uint32(f+232))) = ap
	s = ap ^ bs
	*(*int32)(unsafe.Add(a, uint32(f+236))) = s
	if I == 0 {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(s&255<<2)+uint32(_consts[110]))))
	cG = *(*int32)(unsafe.Add(a, uint32(f+208)))
	aq = 1020
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>22)&aq)+uint32(_consts[111]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>14)&aq)+uint32(_consts[112]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&aq)+uint32(_consts[113]))))
	bt = cF ^ (cG ^ cH<<24 ^ cI<<16 ^ cJ<<8)
	*(*int32)(unsafe.Add(a, uint32(f+240))) = bt
	cK = *(*int32)(unsafe.Add(a, uint32(f+212)))
	bu = cK ^ bt
	*(*int32)(unsafe.Add(a, uint32(f+244))) = bu
	cL = *(*int32)(unsafe.Add(a, uint32(f+216)))
	bv = cL ^ bu
	*(*int32)(unsafe.Add(a, uint32(f+248))) = bv
	bw = r ^ bv
	*(*int32)(unsafe.Add(a, uint32(f+252))) = bw
	I = I + 32
	r = bw
	bp = ao
	bq = ap
	br = an
	bs = s
	al = al + 4
	goto F
u:
	aY = 0
	goto z
v:
	z = w
	aO = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l1 + z
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = aM + z
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aP = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A+aP))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(B+aP))))
	aQ = 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(A+aQ))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(B+aQ))))
	aR = 3
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(A+aR))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(B+aR))))
	R = aO | (ca ^ cb) | (cc ^ cd) | (ce ^ cf) | (cg ^ ch)
	S = z + 4
	if k&-4 != S {
		z = S
		aO = R
		goto G
	}
	if aN == 0 {
		aX = R
		goto y
	}
	T = S
	aS = R
	goto w
A:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401426)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 192, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	bx = 4192
	goto o
c:
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto h
i:
	goto c
D:
	ab = 10818448
	ac = -160
	a4 = E
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + ac
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = *(*int32)(unsafe.Add(a, uint32(l+172)))
	ad = 1020
	co = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>14)&ad)+uint32(_consts[111]))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>6)&ad)+uint32(_consts[112]))))
	a5 = 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(x&255<<2)+uint32(_consts[113]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>22)&ad)+uint32(_consts[110]))))
	ae = cn ^ (co<<24 ^ a4 ^ cp<<(uint(a5)%32) ^ cq<<8 ^ cr)
	*(*int32)(unsafe.Add(a, uint32(l+176))) = ae
	cs = *(*int32)(unsafe.Add(a, uint32(l+164)))
	a6 = cs ^ ae
	*(*int32)(unsafe.Add(a, uint32(l+180))) = a6
	ct = *(*int32)(unsafe.Add(a, uint32(l+168)))
	a7 = ct ^ a6
	*(*int32)(unsafe.Add(a, uint32(l+184))) = a7
	*(*int32)(unsafe.Add(a, uint32(l+188))) = x ^ a7
	a8 = ac + a5
	if a8 != 0 {
		ab = ab + 4
		ac = a8
		a4 = ae
		goto H
	}
	goto i
E:
	G = -168
	q = bd
	be = Y
	bf = Z
	bg = E
	bh = aa
	af = 10818448
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = G + c
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1020
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>22)&ag)+uint32(_consts[110]))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>14)&ag)+uint32(_consts[111]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&ag)+uint32(_consts[112]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[113]))))
	ah = cu ^ (cv ^ (cw<<24 ^ bg ^ cx<<16 ^ cy<<8))
	*(*int32)(unsafe.Add(a, uint32(n+192))) = ah
	ai = be ^ ah
	*(*int32)(unsafe.Add(a, uint32(n+196))) = ai
	aj = ai ^ bf
	*(*int32)(unsafe.Add(a, uint32(n+200))) = aj
	ak = aj ^ bh
	*(*int32)(unsafe.Add(a, uint32(n+204))) = ak
	if G == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n+184)))
	bi = cz ^ ak
	*(*int32)(unsafe.Add(a, uint32(n+208))) = bi
	bj = q ^ bi
	*(*int32)(unsafe.Add(a, uint32(n+212))) = bj
	G = G + 24
	q = bj
	be = ai
	bf = aj
	bg = ah
	bh = ak
	af = af + 4
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = 4192
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c
	goto l
b:
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 10
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 12
	goto f
j:
	goto b
r:
	au = 10818448
	av = -160
	bD = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = e + av
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	y = *(*int32)(unsafe.Add(a, uint32(o+172)))
	aw = 1020
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>14)&aw)+uint32(_consts[111]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>6)&aw)+uint32(_consts[112]))))
	bE = 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(y&255<<2)+uint32(_consts[113]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>22)&aw)+uint32(_consts[110]))))
	ax = cN ^ (cO<<24 ^ bD ^ cP<<(uint(bE)%32) ^ cQ<<8 ^ cR)
	*(*int32)(unsafe.Add(a, uint32(o+176))) = ax
	cS = *(*int32)(unsafe.Add(a, uint32(o+164)))
	bF = cS ^ ax
	*(*int32)(unsafe.Add(a, uint32(o+180))) = bF
	cT = *(*int32)(unsafe.Add(a, uint32(o+168)))
	bG = cT ^ bF
	*(*int32)(unsafe.Add(a, uint32(o+184))) = bG
	*(*int32)(unsafe.Add(a, uint32(o+188))) = y ^ bG
	bH = av + bE
	if bH != 0 {
		au = au + 4
		av = bH
		bD = ax
		goto J
	}
	goto j
s:
	O = -168
	t = bM
	bN = ar
	bO = as
	bP = L
	bQ = at
	ay = 10818448
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = O + e
	cU = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = 1020
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>22)&az)+uint32(_consts[110]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>14)&az)+uint32(_consts[111]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&az)+uint32(_consts[112]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(t&255<<2)+uint32(_consts[113]))))
	aA = cU ^ (cV ^ (cW<<24 ^ bP ^ cX<<16 ^ cY<<8))
	*(*int32)(unsafe.Add(a, uint32(p+192))) = aA
	aB = bN ^ aA
	*(*int32)(unsafe.Add(a, uint32(p+196))) = aB
	aC = aB ^ bO
	*(*int32)(unsafe.Add(a, uint32(p+200))) = aC
	aD = aC ^ bQ
	*(*int32)(unsafe.Add(a, uint32(p+204))) = aD
	if O == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+184)))
	bR = cZ ^ aD
	*(*int32)(unsafe.Add(a, uint32(p+208))) = bR
	bS = t ^ bR
	*(*int32)(unsafe.Add(a, uint32(p+212))) = bS
	O = O + 24
	t = bS
	bN = aB
	bO = aC
	bP = aA
	bQ = aD
	ay = ay + 4
	goto K
}
func Fn11781(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, d, s, t, g, u, v, w, e, h, x, i, y, z int32
	var o, A, j, B, C, k, D, E, p, F, l, G, H, q, I, J int32
	var K, L, n int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn6223(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		n = f
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if t == 7 {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn11776(m, l0, c+15, 5, 0, 8461965)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if E == 0 {
		goto f
	}
	l = k
g:
	m.StepsLeft = a - 1
	G = Fn6231(m, d, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto b
	}
	q = l
h:
	m.StepsLeft = a - 1
	Fn7772(m, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11780(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = f
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
b:
	n = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(g)+8))
	v = *(*int32)(unsafe.Add(b, uint32(g)+16))
	w = *(*int32)(unsafe.Add(b, uint32(g)+20))
	e = v
	h = w
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if x != 0 {
		goto j
	}
k:
	e = e + (u<<1&8 ^ 24)
	h = h - 1
	goto i
j:
	m.StepsLeft = a - 1
	i = Fn11776(m, e, c+15, 5, 1, 8461965)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if z == 0 {
		goto l
	}
	j = i
m:
	m.StepsLeft = a - 1
	B = Fn6231(m, d, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		q = j
		goto h
	}
	goto k
l:
	m.StepsLeft = a - 1
	o = Fn7773(m, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	j = o
	goto m
f:
	m.StepsLeft = a - 1
	p = Fn7773(m, k)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	l = p
	goto g
}
func Fn11882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, N, v, w, d, l, O, P, Q, n, x, o, R, y, S int32
	var T, U, z, A, B, V, C, D, h, p, W, X, Y, q, E, r int32
	var Z, F, aa, ab, ac, G, H, i, ad, I, ae, J, af, ag, K, ah int32
	var j, s, ai, aj, ak, f, t, al, u, am, an, L, ao, ap, k, g int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == e {
		g = e
		goto b
	}
	if c == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	v = N
j:
	w = -1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + 1
	if v <= d {
		g = e
		goto b
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(d < l) != 0 {
		n = l
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= d {
		n = 0
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P+d<<2)))
	n = Q
d:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = o - R
	if y != 0 {
		goto l
	}
	if o == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	U = Fn17657(m, S, T, o)
	a = m.M
	b = m.StepsLeft
	z = U
n:
	A = z
o:
	if A != 0 {
		w = d
		goto k
	}
	if d < 0 {
		goto p
	}
	B = d
q:
	if c == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	C = V
s:
	D = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = D + 1
	if h < C {
		goto u
	}
	m.StepsLeft = b - 1
	i = Fn7433(m, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i == 0 {
		g = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ae
w:
	if J != 1 {
		g = e
		goto b
	}
	if i == 0 {
		goto x
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if base.B2i32(s == j)|0 != 0 {
		f = j
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= j {
		f = 0
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	f = ak
e:
	if f == 0 {
		k = j
		goto c
	}
	if l2&-5 != 1 {
		goto y
	}
f:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8766829)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn11704(m, 11, 122, L, L)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = 0
c:
	g = k
b:
	m.StepsLeft = b
	return g
i:
	v = -1
	goto j
l:
	z = y
	goto n
m:
	A = 0
	goto o
p:
	B = -1
	goto q
r:
	C = -1
	goto s
u:
	p = 0
	if base.B2i32(c == p)|base.B2i32(h < p) != 0 {
		q = p
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= h {
		q = 0
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	q = Y
g:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = r - Z
	if F != 0 {
		goto z
	}
	if r == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = Fn17657(m, aa, ab, r)
	a = m.M
	b = m.StepsLeft
	G = ac
B:
	H = G
C:
	if H != 0 {
		D = h
		goto t
	}
	g = e
	goto b
z:
	G = F
	goto B
A:
	H = 0
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	J = -1
	goto w
x:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8657621)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = b - 1
	Fn11704(m, 11, 786690, K, K)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = 0
	goto c
D:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = ap
	goto c
y:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	switch t - 1 {
	case 0, 4:
		u = t
		goto h
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al != 0 {
		u = t
		goto h
	}
	u = 0
h:
	if u == l2 {
		goto D
	}
	goto f
	goto f
}
func Fn11925(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, k, x, y, l, z, A, n, B, C, D, o, g, p, E int32
	var h, q, F, e, i, j, G, H, I, f, J, r, s, K, L, N int32
	var O, P, Q, t, u, v, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn6538(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if k == 1059 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8498410)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11704(m, 46, 152, n, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	h = E
k:
	m.StepsLeft = b - 1
	q = Fn6221(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q == 0 {
		c = d
		goto b
	}
	if h <= 0 {
		c = 1
		goto b
	}
	e = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(e < j) != 0 {
		f = j
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G <= e {
		f = 0
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	f = I
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = s + 1
	if 0 < s {
		goto m
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6234(m, P, 3551)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return t
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if o == 0 {
		c = d
		goto b
	}
	g = o + 4
	goto c
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = C + 16
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if l == 0 {
		c = d
		goto b
	}
	g = l + 4
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	h = -1
	goto k
n:
	c = u
	goto b
e:
	u = 1
	v = e + u
	if h != v {
		e = v
		goto l
	}
	goto n
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	N = Fn6231(m, K, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn12023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, o, p, e, q, r, s, t, d int32
	var u, v, w, x, y, z, A, B, f, C int32
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	m.StepsLeft = b - 1
	j = Fn710(m, h, 8801450, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(p-8)))
	m.StepsLeft = b - 1
	q = Fn8205(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 28 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	d = Fn8192(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn8185(m, d, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn8214(m, d, s, t)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < x {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn11989(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
g:
	m.StepsLeft = b - 1
	Fn8196(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8618756, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	m.StepsLeft = b - 1
	A = Fn11787(m, e, d, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
}
func Fn12024(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, f, q, r, s, t, u, g, d, v, w int32
	var h, i, e, x, y, z, j, A, B, C int32
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8593928, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 3 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s < 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = 0
	m.StepsLeft = b - 1
	d = Fn11785(m, u, g, 8986334, g, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = 1
	i = 0
	m.StepsLeft = b - 1
	e = Fn11785(m, w, h, i, i, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	j = Fn11787(m, d, e, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8196(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8196(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn17415(m, f, 8192, 8403428, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	if r != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8890548, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	m.StepsLeft = b - 1
	Fn8196(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
}
func Fn12098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, d, c, D, h, i, j, q, r, s, k, t, E, F, G, H int32
	var e, f, I, u, J, K, g, v, L, N, O, w, x, l, n, o int32
	var y, z, A, p, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	d = C
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(D) <= uint32(c) {
		goto b
	}
	h = l0
	i = d + 2
	j = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != r {
		goto h
	}
	k = 1
	h = h + k
	i = i + k
	j = j - k
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	e = 1
	f = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)+136))
	u = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = J | K<<8
	if 32 <= uint32(g) {
		goto k
	}
	v = u << (uint(g) % 32)
l:
	*(*int32)(unsafe.Add(a, uint32(l5)+136)) = I | v
	L = *(*int32)(unsafe.Add(a, uint32(l5)+132))
	if uint32(L) < uint32(g) {
		goto m
	}
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(N) <= uint32(e+c) {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	w = f + O
	x = w + 2
	l = l0
	n = x
	o = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto p
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != z {
		goto q
	}
	p = 1
	l = l + p
	n = n + p
	o = o - p
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 153
	H = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = l0 - H
	m.StepsLeft = b
	return 0
r:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(c) < uint32(G) {
		goto i
	}
	goto b
c:
	if t == 0 {
		goto s
	}
t:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	d = d + F
	c = c + 1
	goto e
u:
	t = s
	goto c
g:
	t = 0
	goto c
h:
	if uint32(r) < uint32(q) {
		goto v
	}
	s = -1
w:
	goto u
v:
	s = 1
	goto w
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d+2))))
	if E == 0 {
		goto r
	}
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	m.StepsLeft = b
	return 1
k:
	v = u
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l5)+132)) = g
	goto n
a:
	goto x
d:
	if B != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if P == 0 {
		e = e + 1
		f = w
		goto j
	}
	goto a
y:
	B = A
	goto d
p:
	B = 0
	goto d
q:
	if uint32(z) < uint32(y) {
		goto z
	}
	A = -1
A:
	goto y
z:
	A = 1
	goto A
}
func Fn12117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, c, g, h, p, i, d, j, k, q, e int32
	if l1 == 0 {
		goto d
	}
	switch l0 {
	case 0, 9, 14:
		goto e
	case 1, 8, 13:
		goto f
	default:
		e = -34
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 15:
		goto o
	}
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	goto a
m:
	d = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l1 + d
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[116]))))
	if k != 0 {
		goto q
	}
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(q)
	e = d + 1
	goto b
c:
	m.StepsLeft = a
	return i + 1
l:
	o = *(*int32)(unsafe.Add(b, _consts[115]))
	c = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l1 + c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(o+c))))
	if h != 0 {
		goto s
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(p)
	i = c
	goto c
t:
	l = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	n = Fn17670(m, l)
	b = m.M
	a = m.StepsLeft
	i = n
	goto c
d:
	f = -34
	if 15 < uint32(l0) {
		e = f
		goto b
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		m.StepsLeft = a
		return 4
	}
	if l0 == 10 {
		goto t
	}
	if l0 != 11 {
		e = f
		goto b
	}
	m.StepsLeft = a
	return 17
o:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1088
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto a
j:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 250
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 2
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10000000
	goto a
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 2
	goto a
n:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 20000000
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10000000
	goto a
s:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(h)
	c = c + 1
	goto r
q:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	d = d + 1
	goto p
}
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, n, o, e, p, q, d, r, s, i, j, t, u, g int32
	var h, v, w, k, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = l - -8192
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn5001(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q & -513
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 8192
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1 + g + 16
	m.StepsLeft = b
	return 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if v&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if k != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4936(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	d = Fn4996(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = s + 1
	if i != 0 {
		goto f
	}
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		g = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u - 1
	g = d
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	j = 16
	base.MemoryCopy(m, d+j, c+j, i)
	goto g
}
func Fn12256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, j, u, v, k, l, w, x, y, z, f, n, o, h, p int32
	var c, A, B, C, D, i, E, F, G, q, r, H, I, s, J, K int32
	var L, N, O, d, P, Q, R, S, T, U, e int32
	_, _, _, _, _ = w, H, J, L, T
	t = m.G0
	g = t - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn12214(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn12216(m, j, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = -1
		goto b
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n&9 != 1 {
		goto i
	}
	o = f
j:
	if o != 0 {
		e = f
		goto b
	}
	h = g + 12
	p = -1
	c = *(*int32)(unsafe.Add(a, _consts[117]))
	if c == 0 {
		i = p
		goto f
	}
	switch int32(1) {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	default:
		i = p
	}
f:
	if i != 0 {
		e = f
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if E&16 != 0 {
		e = f
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	if G == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[120]))
	if q != 15 {
		goto p
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn1364(m, 8646045, 25, s, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	L = Fn1364(m, 8628088, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[117]))
	if d == O {
		goto g
	}
	switch int32(3) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
g:
	e = f
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
h:
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(l == 11)|base.B2i32(l&1 == 0) != 0 {
		e = k
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn1364(m, 8628088, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = k
	goto b
i:
	o = n & 2
	goto j
c:
	i = 0
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D | 8192
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C & -81
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 32
	goto c
e:
	m.StepsLeft = b - 1
	T = Fn12178(m, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = -1
	goto b
p:
	if q != 31 {
		goto e
	}
	r = 1
	m.StepsLeft = b - 1
	H = Fn1364(m, 8544010, 22, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto q
d:
	goto g
v:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S | 8192
	goto d
u:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R & -81
	goto d
t:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, 0)) = Q
	goto d
s:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, 0)) = P
	goto d
r:
	*(*int32)(unsafe.Add(a, 0)) = d + 32
	goto d
}
func Fn12277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, P, Q, R, v, w, S, o, e, x, T, y, p, q, U int32
	var z, A, c, V, B, W, C, r, X, D, f, g, E, h, i, F int32
	var Y, Z, aa, ab, ac, G, H, j, k, I, l, J, K, ad, ae, af int32
	var ag, L, N, s, n, ah, O, t, ai int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(u) < uint32(l1) {
		d = u
	} else {
		d = l1
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if P != 0 {
		Q = *(*int32)(unsafe.Add(b, _consts[121]))
		if Q == l0 {
			p = 1
		} else {
			R = *(*int32)(unsafe.Add(b, uint32(l0)))
			v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if uint32(d) < uint32(v) {
				w = d
			} else {
				w = v
			}
			S = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = S
			e = R + w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				x = base.B2i32(e == 0)
				if e == 0 {
					p = x
					break
				}
				T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
				if T != 0 {
					p = x
					break
				}
				y = 1
				o = o + y
				e = e - y
				continue
				break
			}
		}
		q = p ^ 1
	} else {
		q = 0
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		z = l1 + 1
	} else {
		z = 0
	}
	A = U + (z + q)
	m.StepsLeft = a - 1
	c = Fn4984(m, A&-8+24)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	B = c + 16
	if q != 0 {
		W = 45
		*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(W)
		C = c + 17
	} else {
		C = B
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = r + X
	f = C
	g = r
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		E = g + 4
		if uint32(D) < uint32(E) {
			break
		}
		aa = *(*int32)(unsafe.Add(b, uint32(g)))
		*(*int32)(unsafe.Add(b, uint32(f))) = aa ^ 808464432
		f = f + 4
		g = E
		continue
		break
	}
	h = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		i = f + h
		F = g + h
		if uint32(F) < uint32(D) {
			Y = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
			Z = Y ^ 48
			*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(Z)
			h = h + 1
			continue
		}
		break
		break
	}
	if l1 == 0 {
		t = i
	} else {
		ab = *(*int32)(unsafe.Add(b, uint32(l0)))
		ac = 46
		*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(ac)
		G = r + ab
		H = G + d
		j = i + 1
		k = G
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			I = k + 4
			if uint32(H) < uint32(I) {
				break
			}
			af = *(*int32)(unsafe.Add(b, uint32(k)))
			*(*int32)(unsafe.Add(b, uint32(j))) = af ^ 808464432
			j = j + 4
			k = I
			continue
			break
		}
		l = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			J = j + l
			K = k + l
			if uint32(K) < uint32(H) {
				ad = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
				ae = ad ^ 48
				*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(ae)
				l = l + 1
				continue
			}
			break
			break
		}
		ag = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		L = l1 - ag
		if uint32(L) <= uint32(l1) {
			N = L
		} else {
			N = 0
		}
		s = N
		n = J
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if s == 0 {
				t = n
				break
			}
			ah = 48
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(ah)
			O = 1
			s = s - O
			n = n + O
			continue
			break
		}
	}
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(ai)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t - B
	m.StepsLeft = a
	return c
}
func Fn12335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, y, z, h, A, B, o, c, d, p, e, q, C, D, E int32
	var r, s, f, i, F, j, G, H, g, k, t, u, I, l, J, n int32
	var v int32
	if l2 != 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	if l4 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, _consts[121]))
	J = *(*int32)(unsafe.Add(b, uint32(l)+12))
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = J + 1
	n = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return v
c:
	w = *(*int32)(unsafe.Add(b, uint32(l2-8)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	x = *(*int32)(unsafe.Add(b, uint32(l2-12)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	y = Fn12318(m, l0, l3, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return y
	}
b:
	m.StepsLeft = a
	return 0
e:
	if l4 == -2147483648 {
		goto f
	}
	r = l4 >> 31
	s = l4 ^ r - r
	f = 0
	i = s
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	j = Fn12261(m, f, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(j)+8))
	g = f
	k = s
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = int32(uint32(l4) >> 31)
	n = j
	goto a
f:
	m.StepsLeft = a - 1
	h = Fn12261(m, 10, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	o = 8852000
	c = B
	d = 8851990
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = d + 4
	if uint32(o) < uint32(p) {
		goto l
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = E ^ 808464432
	c = c + 4
	d = p
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = 1
	n = h
	goto a
l:
	e = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = d + e
	if !(uint32(q) < uint32(o)) {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	D = C ^ 48
	*(*uint8)(unsafe.Add(b, uint32(c+e))) = uint8(D)
	e = e + 1
	goto n
h:
	F = base.I32_div_u_s(i, int32(10))
	f = f + 1
	i = F
	goto g
j:
	t = 10
	u = base.I32_div_u_s(k, t)
	I = k - u*t
	*(*uint8)(unsafe.Add(b, uint32(g+(H-1)))) = uint8(I)
	g = g - 1
	k = u
	goto i
}
func Fn12642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, i, j, k, l, g, n, o, p, h, q, r, e, s int32
	var t, u int32
	c = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l2 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = 2
	if base.B2i32(uint32(d-9) < uint32(f))|base.B2i32(uint32(d-12) < uint32(f)) != 0 {
		goto c
	}
	switch d - 32 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto g
	default:
	}
	if d == 39 {
		goto h
	}
	if d != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8138
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, i, c, 21)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if k&16 == 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if n&1 != 0 {
		goto k
	}
	h = g
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto m
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
e:
	m.StepsLeft = b
	return c + 1
b:
	m.StepsLeft = b
	return l2
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8179
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8178
	goto e
c:
	c = c + 1
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8177
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn12706(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = p
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn12772(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, z, o, e, p, f, c, g, A, B, q, r, i, j, k int32
	var s, t, u, l, v, C, D, E, w, x, F, G, H, y, I, J int32
	var K, d int32
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(n)+100))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 37 {
		goto d
	}
	p = h
e:
	if 36 < uint32(e) {
		goto f
	}
	f = e*40 + 11030048
g:
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 264 {
		d = h
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	if g != A {
		goto c
	}
	if 17 <= uint32(g) {
		goto i
	}
	q = f
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	i = q
	j = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(k == s)|base.B2i32(k != t) == s {
		goto l
	}
	if base.B2i32(k == t) == 0 {
		goto c
	}
	if c != 216 {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	d = 0
a:
	m.StepsLeft = b
	return d
d:
	p = e
	goto e
f:
	f = p
	goto g
c:
	c = c + 24
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	q = B
	goto j
l:
	u = 1
	i = i + u
	j = j + u
	goto k
m:
	l = 1
	m.StepsLeft = b - 1
	v = Fn12522(m, o, r, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if v == 0 {
		d = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	m.StepsLeft = b - 1
	x = Fn12525(m, o, E, g+(w^-1))
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if x == 0 {
		d = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	m.StepsLeft = b - 1
	y = Fn12520(m, z, H, w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if y == 0 {
		d = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn12842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, l, i, f, n, o, p, q, r, j, s, t, u, v int32
	var w, x, y, z, g, A, B, e, C, D, k, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8269
		k = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
		E = *(*int32)(unsafe.Add(a, uint32(d)+20))
		m.StepsLeft = b
		return E
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e = Fn2350(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8269
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8269
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(i)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	j = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, n, p, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if t&4 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u|j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	x = Fn12844(m, l0, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
a:
	m.StepsLeft = b
	return 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		m.StepsLeft = b
		return A
	}
	m.StepsLeft = b
	return 0
}
func Fn12881(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var i, g, c, b, j, k, l, n, u, v, o, h, p, w, e, q int32
	var f, x, r, y, s, z, t int32
	i = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(g == i)|base.B2i32(l1 == g) == i {
		c = *(*int32)(unsafe.Add(a, uint32(g)+24))
		b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		k = 511
		l = 261632
		n = 133955584
		u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if u == j {
			h = c&k + b&k | (c&l + b&l | (c&n + b&n | b&-134217728))
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if v == 1 {
				h = b | c
			} else {
				if uint32(b) < uint32(c) {
					o = c
				} else {
					o = b
				}
				h = o
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	e = l1
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		q = *(*int32)(unsafe.Add(a, uint32(e)+16))
		if q != 0 {
			e = q
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if f != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(f)+24))
		r = x * 36
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		if y == 7 {
			s = r + 11199120
		} else {
			s = r + 11199824
		}
		z = *(*int32)(unsafe.Add(a, uint32(s)+16))
		t = z
	} else {
		t = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	m.StepsLeft = d
	return
}
func Fn12920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, c, n, f, o, p, q, g, r, s, t, h, u, d int32
	var i, v, w, j, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(e) < uint32(k) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l + e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch c - 21 {
	case 0:
		d = 22
		goto b
	case 1, 5:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 6:
		f = 8323
		goto c
	default:
	}
	if c != 2 {
		goto a
	}
f:
	d = 24
b:
	m.StepsLeft = b - 1
	i = Fn12968(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	if i != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = w + 1
a:
	m.StepsLeft = b
	return l1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = x - 1
	m.StepsLeft = b
	return l1
h:
	d = 26
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = t - 4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != c {
		goto a
	}
	j = h
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = q - 4
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 24 {
		goto a
	}
	j = g
	goto d
c:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	m.StepsLeft = b
	return l0 + 48
g:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n != 0 {
		goto k
	}
	f = 8326
	goto c
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = i
	m.StepsLeft = b
	return 0
}
func Fn12927(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	g := m.M
	var n, h, o, a, p, q, r, s, d, i, j, k, t, b, u, v int32
	var w, x, l, y, z, A, e, f int32
	n = 1
	h = *(*int32)(unsafe.Add(g, uint32(l0)))
	o = h + n
	a = int32(*(*uint8)(unsafe.Add(g, uint32(h))))
	if uint32(a) <= 223 {
		goto d
	}
	if uint32(a) <= 239 {
		goto e
	}
	if 244 < uint32(a) {
		goto b
	}
	if a == 244 {
		goto f
	}
	r = 191
g:
	if a == 240 {
		goto h
	}
	s = 128
i:
	d = 3
	i = r
	j = s
	k = 7
c:
	t = k & a
	b = o
	u = d
	v = i
	w = j
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = 2097151
	if uint32(l1) <= uint32(b) {
		e = x
		f = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if base.B2i32(uint32(l) < uint32(w))|base.B2i32(uint32(v) < uint32(l)) != 0 {
		e = x
		f = b
		goto a
	}
	y = l&63 | t<<6
	z = 1
	A = u - z
	if A != 0 {
		t = y
		b = b + z
		u = A
		v = 191
		w = 128
		goto j
	}
	e = y
	f = h + d + 1
a:
	*(*int32)(unsafe.Add(g, uint32(l0))) = f
	m.StepsLeft = c
	return e
b:
	e = 2097151
	f = o
	goto a
d:
	if uint32(a) < 194 {
		goto b
	}
	d = n
	i = 191
	j = 128
	k = 31
	goto c
e:
	if a == 237 {
		goto k
	}
	p = 191
l:
	if a == 224 {
		goto m
	}
	q = 128
n:
	d = 2
	i = p
	j = q
	k = 15
	goto c
k:
	p = 159
	goto l
m:
	q = 160
	goto n
f:
	r = 143
	goto g
h:
	s = 144
	goto i
}
func Fn12978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, h, r, s, d, t, i, u, f, k, e, v, j, w, l int32
	var g, n, x, o, y, z, A, p, B int32
	q = m.G0
	c = q - 192
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn12979(m, c+24, c, l2, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	p = 1
f:
	m.StepsLeft = a - 1
	Fn12981(m, c+24, c, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = c + 192
		m.StepsLeft = a
		return p
	}
a:
	m.StepsLeft = a
	return 0
e:
	s = m.G0
	d = s - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	i = Fn12817(m, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = f
	*(*uint8)(unsafe.Add(b, uint32(d)+44)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l3
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == f {
		goto b
	}
	e = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v == 1 {
		goto g
	}
h:
	g = e
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == l0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if n != 0 {
		e = n
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+20))
	g = x
	goto i
d:
	m.StepsLeft = a - 1
	Fn12816(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a - 1
	z = Fn12980(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto f
b:
	o = 0
	goto d
g:
	m.StepsLeft = a - 1
	j = Fn12818(m, c, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		e = l
		goto c
	}
	goto h
j:
	if j != 19 {
		o = j
		goto d
	}
	goto b
	goto b
}
func Fn12995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, g, y, aa, z, l, A, e, n, ab, B, ac, c, C, D, E int32
	var F, G, o, h, p, q, H, I, r, J, K, L, N, O, P, ad int32
	var Q, R, i, s, t, u, S, ae, T, f, v, af, U, ag, ah, ai int32
	var aj, ak, al, V, w, x, W, am, X, j, Y, k, an, ao, ap, aq int32
	var ar, d int32
	Z = m.G0
	g = Z - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y != 0 {
		goto i
	}
j:
	z = g + 12
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(z == l) != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if A == 58 {
		goto d
	}
	e = l
	n = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto f
	}
	if n != 58 {
		goto l
	}
	B = l2 + e + 1
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = e
	c = B
m:
	if c != 0 {
		goto n
	}
	V = 8480841
	if l2 == V {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	w = l2
	x = V
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W != am {
		goto r
	}
	X = 1
	if W != 0 {
		w = w + X
		x = x + X
		goto q
	}
	j = 1
e:
	if j == 0 {
		goto g
	}
	Y = l1 + 48
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(Y)))
	if k == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if an != 0 {
		Y = k
		goto s
	}
	d = k
b:
	m.G0 = g + 16
	m.StepsLeft = a
	return d
h:
	d = 0
	goto b
t:
	m.StepsLeft = a - 1
	aq = Fn13513(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
i:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y)+24)))
	if aa == 2 {
		goto t
	}
	goto j
g:
	m.StepsLeft = a - 1
	ao = Fn5475(m, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto b
d:
	c = 0
	goto m
f:
	goto d
l:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e+(l2+1)))))
	e = e + 1
	n = ab
	goto k
n:
	C = 8847709
	D = *(*int32)(unsafe.Add(b, uint32(g)+12))
	E = D + 1
	if E == 0 {
		goto u
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if F == 0 {
		goto v
	}
	G = 1
	o = l2 + G
	h = C
	p = E - G
	q = F
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 0
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(p == H)|(base.B2i32(q != I)|base.B2i32(I == H)) != 0 {
		L = h
		N = q
		goto x
	}
	r = 1
	J = h + r
	K = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if K != 0 {
		o = o + r
		h = J
		p = p - r
		q = K
		goto w
	}
	L = J
	N = 0
x:
	O = L
	P = N
y:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	Q = P - ad
z:
	if Q == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	v = Fn5027(m, l2, D)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn5471(m, l1, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v != 0 {
		goto B
	}
C:
	if U == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(b, uint32(U)+8))
	m.StepsLeft = a - 1
	ak = Fn5475(m, l1, c, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
u:
	Q = 0
	goto z
v:
	O = C
	P = 0
	goto y
A:
	R = l1 + 48
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(R)))
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if s == c {
		goto E
	}
	if s == 0 {
		goto F
	}
	if c == 0 {
		goto G
	}
	t = s
	u = c
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if S != ae {
		goto I
	}
	T = 1
	if S != 0 {
		t = t + T
		u = u + T
		goto H
	}
	f = 1
c:
	if f == 0 {
		R = i
		goto D
	}
	d = i
	goto b
E:
	f = 1
	goto c
F:
	f = 0
	goto c
G:
	f = 0
	goto c
I:
	f = 0
	goto c
a:
	m.StepsLeft = a
	return 0
B:
	ah = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[ah].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
o:
	j = 1
	goto e
p:
	j = 0
	goto e
r:
	j = 0
	goto e
}
func Fn13028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, o, g, p, q, e, h, r, s, t, u, v, w, i, j int32
	var x, f, y, z, k, l, n, A, B, C, D, E int32
	d = m.G0
	c = d + -64
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -12
	if l1 != 0 {
		goto d
	}
	g = 8762996
e:
	m.StepsLeft = b - 1
	p = Fn710(m, o, g, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if l1 != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	f = Fn5475(m, u, x, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if k != 0 {
		goto l
	}
c:
	n = 11203224
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	m.StepsLeft = b - 1
	Fn12408(m, 8, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	g = 8763212
	goto e
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	j = i
	goto i
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto n
	}
	goto h
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	D = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	Fn12992(m, f, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z != 16 {
		goto o
	}
	goto k
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		n = l
		goto m
	}
	goto c
	goto c
}
func Fn13455(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, n, P, g, e, Q, u, v, o, p, w, x, R, S, y, h int32
	var z, i, A, j, f, T, B, C, q, r, D, E, U, V, F, k int32
	var G, l, H, I, J, d, s, t, W, X, Y, Z, aa, c, K, ab int32
	var L, ac, ad, ae, af, ag, N, ah int32
	O = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn13477(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[128]))
	if g == e {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if Q&1 != 0 {
		goto g
	}
	y = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(h == e)
	if h == e {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto h
	}
	i = z
d:
	A = i
i:
	if A != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[129]))
	if j == f {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if T&1 != 0 {
		goto j
	}
	F = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(k == f)
	if k == f {
		l = G
		goto e
	}
	if k != 0 {
		F = k
		goto k
	}
	l = G
e:
	H = l
l:
	if H == 0 {
		goto a
	}
c:
	I = l0 - 16
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(J)))
	if d == 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	if t == s {
		c = s
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(t)+24)))
	if W != 2 {
		c = s
		goto f
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch X - 9 {
	case 0, 4:
		goto m
	default:
	}
	aa = *(*int32)(unsafe.Add(b, uint32(t)+12))
	c = aa
f:
	if c != 0 {
		goto n
	}
	K = 0
o:
	ab = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	L = Fn13478(m, K, d, ab, 1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if L != 0 {
		goto p
	}
	if c == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch af - 9 {
	case 0, 4:
		goto q
	default:
	}
a:
	N = n + 16
	m.StepsLeft = a - 1
	Fn4369(m, N, l0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		m.StepsLeft = a
		return N
	}
b:
	m.StepsLeft = a
	return 0
g:
	u = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if u == 0 {
		goto r
	}
	v = u + 1
	o = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = v - 1
	w = 0
	x = base.B2i32(p != w)
	if p == w {
		i = x
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+288))
	S = *(*int32)(unsafe.Add(b, uint32(R+o)))
	if S != e {
		v = p
		o = o + 4
		goto s
	}
	i = x
	goto d
r:
	A = 0
	goto i
j:
	B = *(*int32)(unsafe.Add(b, uint32(j)+272))
	if B == 0 {
		goto t
	}
	C = B + 1
	q = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = C - 1
	D = 0
	E = base.B2i32(r != D)
	if r == D {
		l = E
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(j)+288))
	V = *(*int32)(unsafe.Add(b, uint32(U+q)))
	if V != f {
		C = r
		q = q + 4
		goto u
	}
	l = E
	goto e
t:
	H = 0
	goto l
m:
	m.StepsLeft = a - 1
	Y = Fn12398(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = Y
	goto f
n:
	K = c + 8
	goto o
p:
	m.StepsLeft = a - 1
	Fn13479(m, I, d, n, L)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(ae)+12)) = c
	goto a
q:
	m.StepsLeft = a - 1
	Fn12401(m, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13475(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o int32
	d = m.G0
	a = d - 128
	m.G0 = a
	m.StepsLeft = c - 1
	Fn1398(m)
	b = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 8806524
	m.StepsLeft = c - 1
	Fn1401(m, 2, a+112)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 8849007
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8573464
	m.StepsLeft = c - 1
	Fn1401(m, 2, a+96)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 8868398
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8573309
	m.StepsLeft = c - 1
	Fn1401(m, 2, a+80)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8427532
	m.StepsLeft = c - 1
	Fn1401(m, 2, a - -64)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8427263
	m.StepsLeft = c - 1
	Fn1401(m, 2, a+48)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8427230
	m.StepsLeft = c - 1
	Fn1401(m, 2, a+32)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8427438
	m.StepsLeft = c - 1
	Fn1401(m, 2, a+16)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(a))) = 8427545
	m.StepsLeft = c - 1
	Fn1401(m, 2, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1400(m)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 128
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn13671(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var x, y, z, e, f, b, g, h, A, B, i, C, j, D, k, l int32
	var E, n, F, o, G, p, H, q, r, s, t, d, u, v, I, J int32
	var w int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if x != 16 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	e = y * z
	if e == 0 {
		goto a
	}
	f = e & 3
	if 4 <= uint32(e) {
		goto b
	}
	s = l1
c:
	t = f
	d = s
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = 1
	v = d + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	w = t - u
	if w != 0 {
		t = w
		d = d + 2
		goto d
	}
a:
	m.StepsLeft = c
	return
b:
	b = l1
	g = e & -4
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = b + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	i = b + 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = b + 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	k = 4
	l = b + k
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = b + 5
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	o = b + 6
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = b + 7
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(G)
	q = b + 8
	r = g - k
	if r != 0 {
		b = q
		g = r
		goto e
	}
	if f == 0 {
		goto a
	}
	s = q
	goto c
}
func Fn13682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, t, c, f, u, i, v, j, w, x, y, z, A, g, B int32
	var k, l, C, n, D, E, h, F, o, p, G, q, H, I, r, s int32
	var J, K int32
	e = l1
	d = l3
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn13645(m, l0, 8587717)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(e)
	f = 8
	u = int32(uint32(e) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(u)
	i = 16
	v = int32(uint32(e) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(v)
	j = 24
	w = int32(uint32(e) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	x = int32(uint32(d) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(x)
	y = int32(uint32(d) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(y)
	z = int32(uint32(d) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(z)
	m.StepsLeft = b - 1
	Fn13657(m, l0, c+4, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = e
	g = 0
	m.StepsLeft = b - 1
	B = Fn2093(m, g, g, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = B
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = 768
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if C&32 != 0 {
		goto f
	}
	n = base.B2i32(k&2048 == 0)
g:
	if n == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	E = Fn2093(m, D, c+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	h = 0
	if base.B2i32(l2 == h)|base.B2i32(d == h) == h {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	s = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	m.StepsLeft = b - 1
	Fn13657(m, l0, c+12, 4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	n = base.B2i32(k&l != l)
	goto g
i:
	m.StepsLeft = b - 1
	Fn13657(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto k
	}
	q = base.B2i32(o&2048 == 0)
l:
	if q == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	I = Fn2093(m, H, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
b:
	goto j
k:
	q = base.B2i32(o&p != p)
	goto l
}
func Fn13707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var w, c, e, k, f, l, x, y, z, i, n, o, j, g, d, h int32
	var A, B, C, p, q, D, E, F, r, s, G, H, I, t, u, J int32
	var K, L, v int32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	c = int32(uint32(w+7) >> 3)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(c) {
	} else {
		k = (e - c) & 3
		if k == 0 {
			o = c
			j = c + l1
		} else {
			f = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				l = f + (l1 + c)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(f+l1))))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				z = x + y
				*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
				i = f + 1
				if k != i {
					f = i
					continue
				}
				break
				break
			}
			n = i + c
			o = n
			j = n + l1
		}
		if 4294967292 < uint32(c-e) {
		} else {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = g + j
				h = g + (j - c)
				A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				C = A + B
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
				p = 1
				q = d + p
				D = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
				E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
				F = D + E
				*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(F)
				r = 2
				s = d + r
				G = int32(*(*uint8)(unsafe.Add(a, uint32(h+r))))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				I = G + H
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(I)
				t = 3
				u = d + t
				J = int32(*(*uint8)(unsafe.Add(a, uint32(h+t))))
				K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
				L = J + K
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(L)
				v = g + 4
				if e-o != v {
					g = v
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn13709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var L, h, i, r, s, j, d, N, O, P, t, u, k, v, l, w int32
	var Q, x, y, z, e, c, R, n, A, B, o, C, D, f, p, E int32
	var g, S, F, G, H, I, J, T, q, K int32
	_ = S
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	h = int32(uint32(L+7) >> 3)
	if h == 0 {
		v = l2
		l = l1
		w = l1
	} else {
		i = l1 + h
		r = l1 + 1
		if uint32(r) < uint32(i) {
			s = i
		} else {
			s = r
		}
		j = l2
		d = l1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			P = N + O
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
			t = 1
			u = j + t
			k = d + t
			if uint32(k) < uint32(i) {
				j = u
				d = k
				continue
			}
			break
			break
		}
		v = u
		l = k
		w = s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = l1 + Q
	if uint32(l) < uint32(x) {
		y = 0 - h
		z = x - w
		e = v
		c = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(y+e))))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			B = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
			o = B - n
			C = 31
			D = o >> (uint(C) % 32)
			f = o ^ D - D
			p = A - n
			E = p >> (uint(C) % 32)
			g = p ^ E - E
			S = base.B2i32(uint32(f) < uint32(g))
			if uint32(f) < uint32(g) {
				F = A
			} else {
				F = B
			}
			G = p + o
			H = G >> 31
			if uint32(f) < uint32(g) {
				I = f
			} else {
				I = g
			}
			if uint32(G^H-H) < uint32(I) {
				J = n
			} else {
				J = F
			}
			T = R + J
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
			q = 1
			K = z - q
			if K != 0 {
				z = K
				e = e + q
				c = c + q
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn13737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, f, g, p, h, i, q, j, r, s, d, t, u, v, w int32
	var k, l, x, e, y, z, A, B, C, D, E, F, n int32
	var G int64
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if f&4 != 0 {
		goto d
	}
e:
	g = b + 9
	m.StepsLeft = c - 1
	Fn13693(m, l0, g, 7)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if q&32 != 0 {
		goto f
	}
	j = base.B2i32(h&2048 == 0)
g:
	if j == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	s = Fn2093(m, r, g, 7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
h:
	d = 0
	m.StepsLeft = c - 1
	t = Fn13700(m, l0, d, d)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto i
	}
	n = d
j:
	m.G0 = b + 16
	m.StepsLeft = c
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = f | 8
	goto e
b:
	m.StepsLeft = c
	return 0
f:
	j = base.B2i32(h&i != i)
	goto g
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(b)+2)) = w
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+9)))
	l = 8
	x = k<<(uint(l)%32) | int32(uint32(k)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(x)
	e = 0
	if base.B2i32(b == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if y&2 != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((z-13)&255) < 244 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((A-32)&255) < 225 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 23 < uint32(B) {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 59 < uint32(C) {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32(D) < 61 {
		goto k
	}
a:
	m.StepsLeft = c - 1
	Fn13647(m, l0, 8641006)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	n = 3
	goto j
k:
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+100)) = G
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F | 512
	goto c
}
func Fn13741(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn13749(m, b, 0)
	a = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn13749(m, b, l1)
	a = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = c - 1
	Fn13764(m, b)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+764))
	m.StepsLeft = c - 1
	Fn13639(m, b, g)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+836))
	m.StepsLeft = c - 1
	Fn13639(m, b, i)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+820))
	m.StepsLeft = c - 1
	Fn13639(m, b, k)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+664))
	m.StepsLeft = c - 1
	Fn13639(m, b, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+668))
	m.StepsLeft = c - 1
	Fn13639(m, b, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+420))
	m.StepsLeft = c - 1
	Fn13639(m, b, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+580))
	m.StepsLeft = c - 1
	Fn13639(m, b, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	m.StepsLeft = c - 1
	Fn2100(m, b+232)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+620))
	m.StepsLeft = c - 1
	Fn13639(m, b, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+804))
	m.StepsLeft = c - 1
	Fn13639(m, b, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+728))
	m.StepsLeft = c - 1
	Fn13639(m, b, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+740))
	m.StepsLeft = c - 1
	Fn13639(m, b, C)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 0
	m.StepsLeft = c - 1
	Fn13638(m, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn13821(m *base.Module, l0 float64, l1 float64) float64 {
	if base.F64_lt(l0, float64(-2)) != 0 {
		goto a
	}
	if base.F64_lt(l0, float64(-1)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(l0, float64(1)) != 0 {
		goto d
	}
	if base.F64_lt(l0, float64(2)) != 0 {
		return base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, float64(-0.3888888657093048)), float64(2))), float64(-3.3333332538604736))), float64(1.7777777910232544))
	}
a:
	return float64(0)
b:
	return base.F64_sub(float64(1.7777777910232544), base.F64_mul(l0, base.F64_sub(float64(-3.3333332538604736), base.F64_mul(l0, base.F64_add(base.F64_mul(l0, float64(0.3888888657093048)), float64(2))))))
c:
	return base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(-1.1666666269302368)), float64(-2))), float64(0.8888888955116272))
d:
	return base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(1.1666666269302368)), float64(-2))), float64(0.8888888955116272))
}
func Fn13879(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, w, c, x, y, k, l, n, h, d, e, o, z, A, p, B int32
	var f, C, q, D, r, s, g, i, t, E, u, F, v, G int32
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if w != 0 {
		c = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if x <= c {
				break
			}
			y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
			k = 2
			l = *(*int32)(unsafe.Add(a, uint32(y+c<<(uint(k)%32))))
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			h = 0
			d = l
			e = l + n<<(uint(k)%32) - 4
			o = n
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h < o>>1 {
					z = *(*int32)(unsafe.Add(a, uint32(d)))
					A = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(d))) = A
					*(*int32)(unsafe.Add(a, uint32(e))) = z
					p = 4
					B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					h = h + 1
					d = d + p
					e = e - p
					o = B
					continue
				}
				break
				break
			}
			c = c + 1
			continue
			break
		}
	} else {
		f = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if C <= f {
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			D = *(*int32)(unsafe.Add(a, uint32(l0)))
			r = *(*int32)(unsafe.Add(a, uint32(D+f<<2)))
			s = q
			g = 0
			i = q - 1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g < s>>1 {
					t = g + r
					E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
					u = i + r
					F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
					*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(F)
					*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(E)
					v = 1
					G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					s = G
					g = g + v
					i = i - v
					continue
				}
				break
				break
			}
			f = f + 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn13885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, B, b, C, o, D, E, F, f, p, h, G, H, I, i, J int32
	var q, K, c, j, L, r, N, O, P, Q, s, k, t, u, v, w int32
	var x, g, y, R, S, T, U, V, z, l, W, A, e int32
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(uint32(C+7) >> 3)
	m.StepsLeft = d - 1
	D = Fn13635(m, b+12, o, l0)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != o {
		goto f
	}
	f = -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 11 < uint32(p) {
		e = f
		goto a
	}
	h = int32(1) << (uint(p) % 32)
	if h&514 == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = H - I
	if i < 0 {
		e = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J <= i {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if q == 0 {
		e = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(q+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
c:
	e = 1
a:
	m.G0 = b + 16
	m.StepsLeft = d
	return e
b:
	m.StepsLeft = d
	return 0
f:
	m.StepsLeft = d - 1
	Fn13568(m, 8968281, 0)
	a = m.M
	d = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = -1
	goto a
h:
	c = b + 12
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	r = b + 8
	if 2 <= uint32(j-15) {
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	t = 31
	u = base.I32_div_u_s(int32(uint32(k)>>2)&t*255, t)
	if L != 0 {
		goto j
	}
	x = u << 16
k:
	g = 31
	y = 255
	R = base.I32_div_u_s(int32(uint32(s|k<<8)>>5)&g*y, g)
	S = base.I32_div_u_s(s&g*y, g)
	l = x + R<<8 + S
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto c
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(A)
	e = A
	goto a
g:
	if h&1028 != 0 {
		goto h
	}
	if h&2056 == 0 {
		e = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G * 65793
	goto c
e:
	l = z
	goto d
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	z = T | (U<<8 | V<<16)
	goto e
i:
	if j == 24 {
		goto l
	}
	if j != 32 {
		z = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	l = N | ((O^-1)&254<<23 | P<<16 | Q<<8)
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	v = 0
	if v <= base.I32_extend8_s(k) {
		goto m
	}
	w = v
n:
	x = u<<16 + w
	goto k
m:
	w = 2130706432
	goto n
}
func Fn13916(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, e, G, t, H, f, c, I, J, g, K, u, v, p, q int32
	var w, x, L, N, y, h, z, i, A, O, r, B, s, P, C, D int32
	var Q, R, S, j, k, l, n, o, T, U, E, V, W int32
	d = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto f
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[132]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	r = c
h:
	B = 1
	if r != 0 {
		goto i
	}
	j = B
	k = 18
	l = f
	n = d
	o = 9
a:
	m.StepsLeft = b - 1
	Fn673(m, o, j, n, k, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(V-40)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133]))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = U
	goto e
f:
	t = 2
	m.StepsLeft = b - 1
	Fn672(m, t, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		j = 0
		k = d
		l = d
		n = d
		o = 1
		goto a
	}
d:
	m.StepsLeft = b
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = B
	k = 0
	l = f
	n = S + 16
	o = 3
	goto a
b:
	s = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto l
	}
	D = 2
	m.StepsLeft = b - 1
	Q = Fn697(m, s, e+12, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto k
	}
	j = D
	k = 0
	l = s
	n = d
	o = 9
	goto a
g:
	if c == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g == c {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto m
	}
	y = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == c)
	if h == c {
		i = z
		goto c
	}
	if h != 0 {
		y = h
		goto n
	}
	i = z
c:
	A = i
o:
	if A != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	r = O
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto p
	}
	v = u + 1
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = v - 1
	w = 0
	x = base.B2i32(q != w)
	if q == w {
		i = x
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+288))
	N = *(*int32)(unsafe.Add(a, uint32(L+p)))
	if N != c {
		v = q
		p = p + 4
		goto q
	}
	i = x
	goto c
p:
	A = 0
	goto o
l:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = C
	goto e
}
func Fn13921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, e, G, t, H, f, c, I, J, g, K, u, v, p, q int32
	var w, x, L, N, y, h, z, i, A, O, r, B, s, P, C, D int32
	var Q, R, S, j, k, l, n, o, T, U, E, V, W int32
	d = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto f
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[132]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	r = c
h:
	B = 1
	if r != 0 {
		goto i
	}
	j = B
	k = 18
	l = f
	n = d
	o = 9
a:
	m.StepsLeft = b - 1
	Fn673(m, o, j, n, k, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(V-40)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[134]))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = U
	goto e
f:
	t = 2
	m.StepsLeft = b - 1
	Fn672(m, t, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		j = 0
		k = d
		l = d
		n = d
		o = 1
		goto a
	}
d:
	m.StepsLeft = b
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = B
	k = 0
	l = f
	n = S + 16
	o = 3
	goto a
b:
	s = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto l
	}
	D = 2
	m.StepsLeft = b - 1
	Q = Fn697(m, s, e+12, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto k
	}
	j = D
	k = 0
	l = s
	n = d
	o = 9
	goto a
g:
	if c == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g == c {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto m
	}
	y = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == c)
	if h == c {
		i = z
		goto c
	}
	if h != 0 {
		y = h
		goto n
	}
	i = z
c:
	A = i
o:
	if A != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	r = O
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto p
	}
	v = u + 1
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = v - 1
	w = 0
	x = base.B2i32(q != w)
	if q == w {
		i = x
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+288))
	N = *(*int32)(unsafe.Add(a, uint32(L+p)))
	if N != c {
		v = q
		p = p + 4
		goto q
	}
	i = x
	goto c
p:
	A = 0
	goto o
l:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = C
	goto e
}
func Fn13989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, d, p, K, q, L, f, r, s, j, g, N, t, u, n int32
	var o, v, w, O, P, x, k, y, l, z, Q, R, A, B, C, S int32
	var T, U, h, i, V, W, X, Y, Z, aa, D, ab, c, E, ac, ad int32
	var ae, F, G, H, I, af int32
	e = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto f
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto g
	}
	A = r
h:
	if A&255 == 4 {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	S = Fn697(m, f, d+12, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if S == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = 0
	i = U
b:
	if h != 0 {
		goto k
	}
	switch i - 1 {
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
	default:
	}
	if i <= 0 {
		goto q
	}
	D = 13327732
r:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	c = ab
a:
	if l2 != 0 {
		goto s
	}
	E = 8
t:
	ac = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn673(m, F, H, I, 0, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	goto u
f:
	q = 1
	m.StepsLeft = b - 1
	Fn672(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		F = p
		G = e
		H = e
		I = 0
		goto e
	}
d:
	m.StepsLeft = b
	return
j:
	ad = *(*int32)(unsafe.Add(a, _consts[135]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	F = 7
	G = f
	H = C
	I = ae + 16
	goto e
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = *(*int32)(unsafe.Add(a, _consts[135]))
	if j == g {
		h = s
		i = e
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if N&1 != 0 {
		goto v
	}
	x = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(k == g)
	if k == g {
		l = y
		goto c
	}
	if k != 0 {
		x = k
		goto w
	}
	l = y
c:
	z = l
x:
	if z != 0 {
		goto y
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = R
	goto h
v:
	t = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if t == 0 {
		goto z
	}
	u = t + 1
	n = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = u - 1
	v = 0
	w = base.B2i32(o != v)
	if o == v {
		l = w
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+n)))
	if P != g {
		u = o
		n = n + 4
		goto A
	}
	l = w
	goto c
z:
	z = 0
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	h = Q
	i = e
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	h = 0
	i = B
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(h-8)))
	c = V
	goto a
p:
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	c = aa
	goto a
o:
	Z = *(*int32)(unsafe.Add(a, _consts[137]))
	c = Z
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, _consts[138]))
	c = Y
	goto a
m:
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	c = X
	goto a
l:
	W = *(*int32)(unsafe.Add(a, _consts[140]))
	c = W
	goto a
q:
	D = 13217012
	goto r
s:
	E = 12
	goto t
}
func Fn14021(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, s, G, e, c, H, I, f, J, t, u, o, p, v, w int32
	var K, L, x, g, y, h, z, N, q, A, O, B, C, D, P, Q int32
	var i, j, k, l, n, R, r, S, E, T int32
	d = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[132]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	q = c
h:
	A = 1
	if q != 0 {
		goto i
	}
	i = A
	j = 18
	k = e
	l = d
	n = 9
a:
	m.StepsLeft = b - 1
	Fn673(m, n, i, l, j, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(S-40)))
	T = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	if T != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
l:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = b - 1
	Fn672(m, s, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = b
	return
i:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = Q + 16
	n = 3
	goto a
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch O - 2 {
	case 0:
		goto l
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = b - 1
	D = Fn694(m, C, B)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if D == 2 {
		goto m
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if f == c {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto n
	}
	x = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto o
	}
	h = y
d:
	z = h
p:
	if z != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[132]))
	q = N
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if t == 0 {
		goto q
	}
	u = t + 1
	o = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+288))
	L = *(*int32)(unsafe.Add(a, uint32(K+o)))
	if L != c {
		u = p
		o = o + 4
		goto r
	}
	h = w
	goto d
q:
	z = 0
	goto p
m:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141]))) = r
	goto k
}
func Fn14060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, d, c, C, e, n, o, f, p, q, r, g, s, t, u int32
	var h, v, w, x, y, i, j, k, l, z, A, D int32
	B = m.G0
	b = B - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l4 != 0 {
		base.MemoryCopy(m, b+8+l3, l2, l4)
	} else {
	}
	d = 3
	c = l0 + l1<<(uint(d)%32)
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 1
	o = 572662306
	f = (int32(uint32(e)>>(uint(n)%32))^e)&o*d ^ e
	p = 2
	q = 202116108
	r = 5
	g = (int32(uint32(f)>>(uint(p)%32))^f)&q*r ^ f
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(g)>>(uint(s)%32))^g)&t*u ^ g
	v = 8
	w = 65280
	x = 257
	y = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = (int32(uint32(i)>>(uint(n)%32))^i)&o*d ^ i
	k = (int32(uint32(j)>>(uint(p)%32))^j)&q*r ^ j
	l = (int32(uint32(k)>>(uint(s)%32))^k)&t*u ^ k
	z = (int32(uint32(l)>>(uint(v)%32))^l)&w*x ^ l
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = C ^ (y&65535 | z<<(uint(A)%32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D ^ (z&-65536 | int32(uint32(y)>>(uint(A)%32)))
	return
}
func Fn14062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var D, d, e, f, l, a, b, g, n, o, p, q, r, s, t, u int32
	var h, v, w, x, i, y, z, A, B, C, j, k int32
	D = m.G0
	d = 16
	e = D - d
	f = 3
	l = l0 + l1<<(uint(f)%32)
	a = *(*int32)(unsafe.Add(c, uint32(l)+4))
	b = 8
	g = *(*int32)(unsafe.Add(c, uint32(l)))
	n = int32(uint32(g) >> (uint(d) % 32))
	o = 65280
	p = (int32(uint32(a)>>(uint(b)%32)) ^ n) & o
	q = p<<(uint(b)%32) ^ (a&-65536 | n)
	r = q ^ p
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(r)>>(uint(s)%32))^q)&t*u ^ r
	v = 2
	w = 202116108
	x = 5
	i = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	y = 1
	z = 572662306
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = (int32(uint32(i)>>(uint(y)%32))^i)&z*f ^ i
	A = (g ^ a<<(uint(b)%32)) & o
	B = g&65535 | a<<(uint(d)%32) ^ A<<(uint(b)%32)
	C = B ^ A
	j = (int32(uint32(C)>>(uint(s)%32))^B)&t*u ^ C
	k = (int32(uint32(j)>>(uint(v)%32))^j)&w*x ^ j
	*(*int32)(unsafe.Add(c, uint32(e)+8)) = (int32(uint32(k)>>(uint(y)%32))^k)&z*f ^ k
	if l4 != 0 {
		base.MemoryCopy(m, l2, e+8+l3, l4)
	} else {
	}
	return
}
func Fn14214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, d, l, b, n, o, p, q, r, s, t, u, f, g, h, i int32
	var j, k, v, y, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch d - 73 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	l = 2
	switch d - 81 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	switch d - 105 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	switch d - 113 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	b = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o & (b - 1)
	if p != 0 {
		goto f
	}
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + o
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(b) < uint32(r) {
		goto h
	}
	s = b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = e + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((u-48)&255) {
		goto j
	}
	g = n
	i = t
	k = u
	f = g
	h = i
	j = k
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 9 < uint32((j-48)&255) {
		w = f
		x = h
		goto e
	}
	v = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	g = f*10 + j - 48
	i = v
	k = y
	f = g
	h = i
	j = k
	goto k
a:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 8
	goto b
c:
	b = 4
	goto b
f:
	q = b - p
	goto g
h:
	s = r
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.StepsLeft = c
	return w
j:
	w = 1
	x = t
	goto e
}
func Fn14325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, f, g, h, d, e, q, r, s, t int32
	var u, v, w, x, y, j, z, A int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 2
	m.StepsLeft = c - 1
	o = Fn14281(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = l0
	g = l1
	h = i - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e) <= 1114111 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	m.StepsLeft = c - 1
	Fn14528(m, e, 9235, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	x = Fn14281(m, l2, b+12, b+8, h)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
f:
	j = 4
	f = f + j
	g = g - 1
	h = h - j
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(e)
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	r = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 4
	goto f
}
func Fn14326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, f, g, h, d, e, q, r, s, t int32
	var u, v, w, x, y, j, z, A int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 2
	m.StepsLeft = c - 1
	o = Fn14281(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = l0
	g = l1
	h = i - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e) <= 1114111 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	m.StepsLeft = c - 1
	Fn14528(m, e, 9236, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	x = Fn14281(m, l2, b+12, b+8, h)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
f:
	j = 4
	f = f + j
	g = g - 1
	h = h - j
	goto c
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	r = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 4
	goto f
}
func Fn14665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, n, d, G, H, h, o, I, p, J, e, k, i, K int32
	var q, r, s, t, j, u, v, L, w, N, f, x, y, O, P, Q int32
	var R, S, z, A, B, T, l, U, V, C, D, W, g int32
	_ = K
	E = m.G0
	c = E - 160
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = F
g:
	m.StepsLeft = b - 1
	d = Fn1571(m, n, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 0 {
		A = 0
		goto c
	}
	h = -1
	o = d + 16
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	p = Fn12086(m, o, h, 8, c+152, c+156, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		A = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+152))
	k = c + 16
	if 100 <= e {
		goto h
	}
	i = 0
	K = base.B2i32(e < i)
	if e < i {
		goto i
	}
	q = 1
j:
	if e < i {
		goto k
	}
	r = 11018197
l:
	s = q
	t = r
m:
	j = t
	u = s + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v <= 0 {
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn17670(m, j)
	a = m.M
	b = m.StepsLeft
	w = L + j + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if N != 0 {
		j = w
		u = v
		goto n
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	P = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8512511, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		g = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	z = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		D = h
		goto d
	}
	g = h
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return g
d:
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = D
	goto b
c:
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	if B != 0 {
		goto q
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = A
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		g = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		g = l
		goto b
	}
	D = l
	goto d
f:
	n = l1
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	s = e - 100
	t = 11011136
	goto m
i:
	q = i - e
	goto j
k:
	r = 11015680
	goto l
o:
	f = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if x == 0 {
		goto s
	}
	if f != 127 {
		goto t
	}
	y = 127
u:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(k+y))) = uint8(O)
	goto p
t:
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(x)
	f = f + 1
	goto r
s:
	y = f
	goto u
q:
	m.StepsLeft = b - 1
	Fn12082(m, B)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, W, i, X, A, Y, Z, aa, ab, ac, ad, ae, e int32
	var c, q, r, af, j, B, h, ag, s, t, C, D, f, k, ah, ai int32
	var E, g, l, aj, ak, al, F, am, G, an, H, I, n, ao, ap, u int32
	var J, aq, ar, v, w, as, K, x, L, o, p, at, N, au, av, O int32
	var y, P, z, Q, R, S int32
	_, _ = ad, aq
	T = m.G0
	d = T - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	m.StepsLeft = b - 1
	V = Fn710(m, U, 8795212, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(i-48)))
	if X == -1 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i-39))))
	if Z&1 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(i-16)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= 47 {
		goto m
	}
n:
	j = c + 16
	B = d + 28
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = base.B2i32(ag == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(j+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		g = h
		goto a
	}
	C = r - s
	D = 10
	if base.B2i32(D < C)|base.B2i32(C == D)&base.B2i32(51 <= t) != 0 {
		g = h
		goto a
	}
	f = t - 48
	k = s + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	if r == k {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	E = (ai - 48) & 255
	if 9 < uint32(E) {
		g = h
		goto a
	}
	f = f*10 + E
	k = k + 1
	goto o
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	A = 0
	m.StepsLeft = b - 1
	Fn4475(m, A, 8736447, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	ad = Fn528(m, ac, 0, 8900015, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto b
g:
	if R != 0 {
		goto q
	}
	S = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto s
	}
	v = J
t:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w+(as|v)<<2)))
	if K == -1 {
		goto h
	}
	x = K + w
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L == c {
		z = x
		goto i
	}
	o = x
	p = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(at != v) != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != au {
		goto j
	}
	m.StepsLeft = b - 1
	av = Fn17657(m, p+16, c+16, N)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		z = o
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O == -1 {
		goto h
	}
	y = O + w
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != c {
		o = y
		p = P
		goto u
	}
	z = y
i:
	Q = z
v:
	R = Q
	goto g
m:
	if q != 45 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((af-58)&255) < 246 {
		goto c
	}
	goto n
w:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = G + (an|l)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto e
	}
	n = I + G
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ao {
		goto z
	}
A:
	H = n + 12
	goto y
a:
	goto w
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 45 {
		goto B
	}
	if f < 0 {
		g = h
		goto a
	}
C:
	g = 1
	goto a
B:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - f
	goto C
D:
	R = u
	goto g
f:
	goto D
e:
	u = 0
	goto f
x:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(l) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = al + l<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if am != 0 {
		u = F
		goto f
	}
	goto e
z:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ap == 0 {
		u = n
		goto f
	}
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn4490(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ar
	goto t
h:
	Q = 0
	goto v
q:
	S = 3
	goto r
}
func Fn14837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, u, g, v, i, w, c, e, x, h, f, j, k int32
	var y, z, A, l, n, B, C, D, o, E, F, G, H, p, q int32
	_, _ = z, C
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	t = Fn710(m, s, 8602785, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g-48)))
	if v == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 1
	if uint32(e) < uint32(int32(uint32(c)>>(uint(e)%32))&e+c&e+int32(uint32(c)>>2)&e+int32(uint32(c)>>3)&e) {
		goto d
	}
	h = g - 40
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 1
	k = 0
	if base.B2i32(f&j == k)|c&j == k {
		goto e
	}
	l = 8
	n = 0
	if base.B2i32(f&l == n)|c&l == n {
		goto f
	}
	o = 256
	if base.B2i32(c&o == 0)|f&o != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g-16)))
	m.StepsLeft = b - 1
	Fn4571(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	p = G
	q = H
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = q&65535 | p&-65536
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = 0
	m.StepsLeft = b - 1
	Fn4475(m, i, 8736447, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8798360, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	z = Fn507(m, y, 8675872, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	C = Fn507(m, B, 8675822, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	p = f
	q = c
	goto h
}
func Fn15019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, n, g, h, o, i, e, j, v, w, f, c, x, k, p int32
	var y, z, A, B, C, D, q, E, F, G, H, l, I, r, s, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = n
	i = n
	j = 1
	g = h
	o = i
	e = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(e-1) < uint32(v) {
		goto d
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	t = s
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 0 {
		goto f
	}
	l = o
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 1
	h = l + (I<<(uint(r)%32)&8^24)*e
	i = l
	j = e + r
	g = h
	o = i
	e = j
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if p&65280 != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	A = Fn15009(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4635(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	if A == 0 {
		t = -1
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = H
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn4374(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	i = 13435352
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	o = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	c = o
	e = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - k) >> 4
	m.StepsLeft = b - 1
	D = Fn4390(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if j == s {
		goto e
	}
	f = j
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	g = v + 16
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x == g {
		goto g
	}
	h = g
h:
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = B + 16
b:
	c = c + (n<<1&8 ^ 24)
	e = e - 1
	goto c
e:
	m.StepsLeft = b - 1
	Fn4648(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		f = u
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4648(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	h = z
	goto h
}
func Fn15078(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, f, j, k, A, B, C, D, l, n, o, p int32
	var q, g, d, r, E, F, h, s, t, u, G, i, v, H, e, I int32
	var J int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	y = Fn710(m, x, 8602785, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= f {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	Fn683(m, B, 1, 8681021, 0)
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
	D = *(*int32)(unsafe.Add(a, uint32(j-12)))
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
	r = 0
	if base.B2i32(d == r)|base.B2i32(f <= g) == r {
		goto l
	}
	if d == 0 {
		goto m
	}
	h = d + 8
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&65280 == 0 {
		e = h
		goto c
	}
	if s&255 == 10 {
		goto n
	}
	i = h
o:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	e = i
c:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-24)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f < A {
		goto f
	}
	goto e
g:
	o = n
	goto h
i:
	p = 4
	goto j
l:
	q = d + o
	g = g + 1
	goto k
m:
	E = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	Fn683(m, E, 1, 8448430, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if G == 0 {
		e = u
		goto c
	}
	i = u
	goto o
}
func Fn15159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, f, o, p, g, q, h, r, s, c, t, i, u int32
	var d, v, j, w int32
	e = 3
	if l2&e == e {
		goto c
	}
	if l2&1 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	k = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn729(m, l0, 8768584, 4, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = l1 + 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn729(m, l0, 8391265, 8, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto h
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return
}
func Fn15235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, v, c, w, x, y, z, A, q, B, C, D, E, F, G, H int32
	var f, j, k, I, h, r, g, J, l, n, s, t, d, i, K, L int32
	var u, e, N, O, P, Q, R, S, o int32
	_, _, _ = F, O, Q
	p = 0
	v = m.G0
	c = v - 48
	m.G0 = c
	m.StepsLeft = a - 1
	w = Fn15237(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		o = p
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if y != 2 {
		goto f
	}
	q = 0
	m.StepsLeft = a - 1
	Fn15238(m, l0, c+24, q, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15238(m, l0, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	switch D - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	m.StepsLeft = a - 1
	Fn4670(m, c+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+24))
	j = int32(*(*int8)(unsafe.Add(b, uint32(f)+16)))
	if 57 < j {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j <= 47 {
		goto i
	}
j:
	h = f + 16
	r = c + 44
	g = 0
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	l = base.B2i32(J == 45)
	n = int32(*(*int8)(unsafe.Add(b, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		e = g
		goto b
	}
	s = k - l
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= n) != 0 {
		e = g
		goto b
	}
	d = n - 48
	i = l + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = d
	if k == i {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto b
	}
	d = d*10 + u
	i = i + 1
	goto k
d:
	m.G0 = c + 48
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
f:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn15285(m, z, l0, 8889116, 8894271)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = p
	goto d
e:
	m.StepsLeft = a - 1
	Fn4652(m, c+24)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 1
	goto d
g:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	F = Fn4558(m, l3, E, c+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
c:
	m.StepsLeft = a - 1
	Q = Fn4542(m, l3, f, c+8)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
i:
	if j != 45 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto c
	}
	goto j
m:
	if e == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	O = Fn4558(m, l3, N, c+8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
b:
	goto m
l:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 45 {
		goto n
	}
	if d < 0 {
		e = g
		goto b
	}
o:
	e = 1
	goto b
n:
	if d-1 < 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = 0 - d
	goto o
}
func Fn15343(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = r, t
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if e&4 != 0 {
		goto e
	}
	if l0 == 12117600 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
f:
	m.StepsLeft = c
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(f) <= uint32(b) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(g) <= uint32(b) {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(b) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = b
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	y = x & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(y)
	goto g
c:
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = c - 1
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if k == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn15327(m, d, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = b
	goto a
b:
	m.StepsLeft = c
	return
i:
	o = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = c - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 13453036
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = s - p
	t = 13453072
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = u - 1
	goto j
}
func Fn15371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, l, n, o, p, d, q, f, r, s, g, h, i, e, t, j int32
	var k, u, v, w, x, y, z, A int32
	if l1 != 0 {
		goto d
	}
	c = -336
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	if l != 0 {
		goto f
	}
g:
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	if n != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	if o != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	if p != 0 {
		goto l
	}
m:
	c = c + 48
	goto e
b:
	m.StepsLeft = b
	return A
a:
	A = 0
	goto b
d:
	d = -348
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(f == 0)|base.B2i32(f != r) != 0 {
		j = f
		k = r
		goto c
	}
	s = 1
	g = l1 + s
	h = q + s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	t = 1
	if e == i {
		g = g + t
		h = h + t
		goto o
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	if w == 0 {
		goto q
	}
	y = w
r:
	if l2 != 0 {
		goto s
	}
	z = y
t:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = z
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = n
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = o
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = p
	goto m
p:
	u = 12
	v = d + u
	if v != 0 {
		d = v
		goto n
	}
	A = u
	goto b
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = x
	y = x
	goto r
s:
	z = l2
	goto t
}
func Fn15423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, k, l, u, v, n, w, o, x, y, z, A, p, g int32
	var q, B, C, D, E, r, F, G, H, I, h, d int32
	var s, i, e, j, J int64
	_ = D
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == f {
		d = f
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if 252 < uint32((u-4)&255) {
		d = f
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	v = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	n = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, c+8)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = base.I64_extend32_s(s)
	e = i * base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	if n != 0 {
		d = n
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j == e {
		d = 0
		goto a
	}
	if e < j {
		goto c
	}
	if e < i+j {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	g = base.I32_wrap_i64(s)
	if g != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+40))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, q, 5, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, r, p, g, J-i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	h = H
g:
	if h != 0 {
		d = h
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int64) int32)(m, o, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = z
	goto g
e:
	base.MemoryFill(m, p, int32(0), g)
	goto f
}
func Fn15465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, g, o, h, p, q, i, j, r, s, k, e, t int32
	var u, v, w, x, y, d int32
	var z, A int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(n)
	if 2147483390 < uint32(l2) {
		d = 7
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+48)))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(f)+36)))
	if uint64(z*A) < uint64(base.I64_extend_i32_u(l2)+base.I64_extend_i32_u(l1)) {
		goto d
	}
	h = l2 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if h <= p {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn15385(m, l3, h, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 0 {
		d = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = s
f:
	m.StepsLeft = b - 1
	e = Fn15508(m, l0, l1, l2, k, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if w&144 == 0 {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn15442(m, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 88161
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555764
	g = 11
	m.StepsLeft = b - 1
	Fn15322(m, g, 8774127, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = g
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(q)
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	k = i
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(u+l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l2
	v = 16
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(v)
	d = 0
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if x == 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
func Fn15486(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, l, n, o, p, e, q, f, r, s, h, t, i, u, c, g int32
	var j, k, v, w int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(l) <= 239 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if e != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if f != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = s + 1
a:
	m.StepsLeft = d - 1
	h = Fn15498(m, b, 240)
	a = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto c
	}
h:
	m.StepsLeft = d
	return 0
c:
	base.MemoryFill(m, c+104, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto i
	}
j:
	j = b + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	k = 0
	m.StepsLeft = d - 1
	v = Fn15499(m, c, 8, k, 1, k)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = d
	return c
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u + 1
	c = i
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n == 0 {
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if p == 0 {
		goto a
	}
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o + 1
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = q
	i = e
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = r
	i = f
	goto d
b:
	m.StepsLeft = d
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 8
	goto j
}
func Fn15540(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var h, i, y, z, j, k, l, n, o, p, q, c, A, B, d, e int32
	var r, C, D, s, f, t, u, v, w, g, E, x int32
	h = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if i != 0 {
		goto d
	}
	k = l0 + 444
	l = l0 + 448
e:
	n = 13453428
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		f = n
		goto a
	}
	p = l
	q = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != -1458796171 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))))
	if e == r {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))))
	if C != D {
		goto b
	}
i:
	d = d + 1
	goto g
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	z = base.I32_rem_u_s(int32(-1458796171), y)
	j = i + z<<3
	k = j
	l = j + 4
	goto e
a:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = 20
	if t != 0 {
		goto j
	}
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto l
	}
c:
	m.StepsLeft = b
	return
m:
	f = n
	goto a
b:
	s = q - 1
	if s != 0 {
		p = c
		q = s
		goto f
	}
	goto m
h:
	if e != 0 {
		goto i
	}
	f = c
	goto a
j:
	v = t + h*u - u
	goto k
l:
	g = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+152)) = uint8(E)
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x != 0 {
		g = x
		goto n
	}
	goto c
	goto c
}
func Fn15555(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, d, q, h, r, f, c, s, i, t, e int32
	var g, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _ = l, y, A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15362(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn15556(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if o == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = d
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15557(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = e
g:
	if e != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	if u != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn15558(m, l0)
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
b:
	if f == 0 {
		goto c
	}
	c = f
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = p
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = e
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g
	goto i
j:
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 13453036
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = z - w
	A = 13453072
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = B - 1
	goto k
}
func Fn15576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, l, c, f, n, o, p, g, q, h, i, j int32
	_ = o
	d = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, e, 511)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g < 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(d)
	j = g
d:
	m.StepsLeft = a
	return j
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(d)
	l = m.G0
	c = l - 48
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn17512(m, e, c+44, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	if f == -1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	o = Fn17510(m, f, n, 0)
	b = m.M
	a = m.StepsLeft
f:
	m.G0 = c + 48
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, _consts[19])) = 44
	goto f
b:
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[19]))
	switch h - 2 {
	case 0, 4, 8, 18, 25, 44, 71:
		j = 5
		goto d
	default:
	case 61:
		i = 3
		goto g
	}
	i = 3850
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
	m.StepsLeft = a
	return i
}
func Fn15655(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bz, r, aC, bA, bB, aD, aE, bC, bD, aF, bE, bF, bG, bH, bI, bJ int32
	var aG, bK, aH, aI, v, H, aJ, I, aK, J, K, aL, w, aM, aN, L int32
	var N, O, aO, aP, c, P, x, g, k, aQ, bL, Q, R, l, h, y int32
	var bM, S, e, z, bN, T, U, V, aR, aS, aT, aU, s, W, aV, bO int32
	var bP, aW, n, aX, A, X, Y, Z, bQ, bR, aa, aY, aZ, ab, a0, a1 int32
	var B, ac, a2, ad, a3, ae, af, a4, C, a5, a6, ag, ah, ai, a7, a8 int32
	var d, aj, D, i, o, a9, bS, ak, al, p, j, E, bT, am, f, F int32
	var bU, an, ao, ap, ba, bb, bc, bd, t, aq, be, bV, bW, bf, q, bg int32
	var G, ar, as, at, bX, bY, au, bh, bi, av, bj, u int32
	var bk, aw, bl, ax, bm, ay, bn, bo, bp, bq, br, az, bs, aA, bt, aB int64
	var bu, bv, bw, bx, bZ, by int64
	bz = m.G0
	r = bz - 16
	m.G0 = r
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if aC&1024 == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(b, uint32(l0)))
	bB = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aD = bA + bB
	if aD <= 0 {
		goto r
	}
	aE = aD
s:
	m.StepsLeft = a - 1
	bC = Fn15385(m, l0, aE, 1)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto e
	}
	if bC != 0 {
		by = 0
		goto t
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aF != 0 {
		goto u
	}
v:
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = bG + bH
	bI = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	bJ = bI & 63999
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(bJ)
d:
	m.StepsLeft = a - 1
	aG = Fn15479(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	aH = aG & 2
	if aG <= 0 {
		goto w
	}
	a1 = 8
	if aH != 0 {
		u = a1
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ac = r + 8
	a2 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	a3 = 0
	br = 0
	ae = 1
	if ad == ae {
		goto x
	}
	af = 3 - ad
	a4 = a2 & -2
	if a4 <= af {
		ah = af
		ai = a3
		goto f
	}
	C = af
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(B+C))))
	a6 = base.B2i32(a5 != 0)
	if a5 != 0 {
		ah = C
		ai = a6
		goto f
	}
	ag = C + 2
	if ag < a4 {
		C = ag
		goto y
	}
	ah = ag
	ai = a6
f:
	a7 = 1
	a8 = ah ^ a7
	d = 2
	aj = ai
	D = B + ad&a7
z:
	i = B + a8
	if uint32(i) <= uint32(D) {
		p = D
		j = ae
		goto g
	}
	o = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[166]))))
	if bS&1 != 0 {
		goto B
	}
	switch a9 - 43 {
	case 0:
		goto C
	default:
		al = o
	case 2:
		goto D
	}
h:
	p = al
	j = ae
g:
	if uint32(i) <= uint32(p) {
		f = p
		goto i
	}
	E = p
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bT != 48 {
		f = E
		goto i
	}
	am = E + d
	if uint32(am) < uint32(i) {
		E = am
		goto E
	}
	f = am
i:
	if uint32(i) <= uint32(f) {
		goto F
	}
	F = 0
	az = br
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*int8)(unsafe.Add(b, uint32(F+f))))
	an = bU - 48
	if uint32(an) <= 9 {
		goto H
	}
	ap = F
	aA = az
I:
	ba = base.B2i32(uint32(an) < 10)
	if 0 <= aA {
		bb = ba
		bc = ap
		aB = aA
		goto j
	}
	if j != 0 {
		goto J
	}
	bt = int64(-9223372036854775807 - 1)
K:
	bd = ba
	t = ap
	bv = bt
L:
	*(*int64)(unsafe.Add(b, uint32(ac))) = bv
	if t|base.B2i32(p != f) == 0 {
		goto M
	}
	if bd|aj != 0 {
		q = aj
		goto b
	}
	aq = t + f
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = 1
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(bV)+uint32(_consts[166]))))
	if bW&be == 0 {
		q = be
		goto b
	}
	bf = aq + d
	if uint32(bf) < uint32(i) {
		aq = bf
		goto N
	}
	q = 0
b:
	bg = d * 19
	if uint32(t) < uint32(bg) {
		av = q
		goto k
	}
	if uint32(bg) < uint32(t) {
		goto O
	}
	G = 0
	ar = f
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[167]))))
	bX = base.B2i32(as != at)
	if bX == 0 {
		goto Q
	}
R:
	if as != at {
		goto S
	}
	bY = int32(*(*int8)(unsafe.Add(b, uint32(f+d*18))))
	au = bY - 56
T:
	if au < 0 {
		av = q
		goto k
	}
	if j != 0 {
		goto U
	}
	bw = int64(-9223372036854775807 - 1)
V:
	*(*int64)(unsafe.Add(b, uint32(ac))) = bw
	if j != 0 {
		goto W
	}
	bh = q
X:
	if au != 0 {
		goto Y
	}
	bi = bh
Z:
	av = bi
k:
	bj = av
aa:
	if bj != 0 {
		u = a1
		goto a
	}
ab:
	bZ = *(*int64)(unsafe.Add(b, uint32(r)+8))
	by = bZ
t:
	*(*int64)(unsafe.Add(b, uint32(l0))) = by
	u = 4
a:
	m.G0 = r + 16
	m.StepsLeft = a
	return u
r:
	if aC&16 == 0 {
		goto d
	}
	aE = 1
	goto s
e:
	m.StepsLeft = a
	return 0
u:
	bE = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	base.MemoryFill(m, bE+bF, int32(0), aF)
	goto v
w:
	aI = 8
	if aH != 0 {
		u = aI
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	H = r + 8
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	aK = 0
	bk = 0
	J = 1
	if I == J {
		goto ac
	}
	K = 3 - I
	aL = aJ & -2
	if aL <= K {
		N = K
		O = aK
		goto l
	}
	w = K
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(v+w))))
	aN = base.B2i32(aM != 0)
	if aM != 0 {
		N = w
		O = aN
		goto l
	}
	L = w + 2
	if L < aL {
		w = L
		goto ad
	}
	N = L
	O = aN
l:
	aO = 1
	aP = N ^ aO
	c = 2
	P = O
	x = v + I&aO
ae:
	g = v + aP
	if uint32(g) <= uint32(x) {
		l = x
		h = J
		goto m
	}
	k = x
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[166]))))
	if bL&1 != 0 {
		goto ag
	}
	switch aQ - 43 {
	case 0:
		goto ah
	default:
		R = k
	case 2:
		goto ai
	}
n:
	l = R
	h = J
m:
	if uint32(g) <= uint32(l) {
		e = l
		goto o
	}
	y = l
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bM != 48 {
		e = y
		goto o
	}
	S = y + c
	if uint32(S) < uint32(g) {
		y = S
		goto aj
	}
	e = S
o:
	if uint32(g) <= uint32(e) {
		goto ak
	}
	z = 0
	aw = bk
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*int8)(unsafe.Add(b, uint32(z+e))))
	T = bN - 48
	if uint32(T) <= 9 {
		goto am
	}
	V = z
	ax = aw
an:
	aR = base.B2i32(uint32(T) < 10)
	if 0 <= ax {
		aS = aR
		aT = V
		ay = ax
		goto p
	}
	if h != 0 {
		goto ao
	}
	bm = int64(-9223372036854775807 - 1)
ap:
	aU = aR
	s = V
	bo = bm
aq:
	*(*int64)(unsafe.Add(b, uint32(H))) = bo
	if s|base.B2i32(l != e) == 0 {
		goto ar
	}
	if aU|P != 0 {
		n = P
		goto c
	}
	W = s + e
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 1
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+uint32(_consts[166]))))
	if bP&aV == 0 {
		n = aV
		goto c
	}
	aW = W + c
	if uint32(aW) < uint32(g) {
		W = aW
		goto as
	}
	n = 0
c:
	aX = c * 19
	if uint32(s) < uint32(aX) {
		ab = n
		goto q
	}
	if uint32(aX) < uint32(s) {
		goto at
	}
	A = 0
	X = e
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[167]))))
	bQ = base.B2i32(Y != Z)
	if bQ == 0 {
		goto av
	}
aw:
	if Y != Z {
		goto ax
	}
	bR = int32(*(*int8)(unsafe.Add(b, uint32(e+c*18))))
	aa = bR - 56
ay:
	if aa < 0 {
		ab = n
		goto q
	}
	if h != 0 {
		goto az
	}
	bp = int64(-9223372036854775807 - 1)
aA:
	*(*int64)(unsafe.Add(b, uint32(H))) = bp
	if h != 0 {
		goto aB
	}
	aY = n
aC:
	if aa != 0 {
		goto aD
	}
	aZ = aY
aE:
	ab = aZ
q:
	a0 = ab
aF:
	if a0 <= 1 {
		goto ab
	}
	u = aI
	goto a
ac:
	aP = aJ
	c = 1
	P = aK
	x = v
	goto ae
ag:
	Q = k + c
	if uint32(Q) < uint32(g) {
		k = Q
		goto af
	}
	R = Q
	goto n
ah:
	R = k + c
	goto n
ai:
	l = k + c
	h = 0
	goto m
p:
	if h != 0 {
		goto aG
	}
	bn = 0 - ay
aH:
	aU = aS
	s = aT
	bo = bn
	goto aq
ak:
	aS = 1
	aT = 0
	ay = bk
	goto p
am:
	bl = base.I64_extend_i32_u(T) + aw*10
	U = z + c
	if uint32(e+U) < uint32(g) {
		z = U
		aw = bl
		goto al
	}
	V = U
	ax = bl
	goto an
ao:
	bm = 9223372036854775807
	goto ap
aG:
	bn = ay
	goto aH
ar:
	n = -1
	goto c
at:
	if h != 0 {
		goto aI
	}
	bq = int64(-9223372036854775807 - 1)
aJ:
	*(*int64)(unsafe.Add(b, uint32(H))) = bq
	a0 = 2
	goto aF
av:
	if uint32(A) < 17 {
		A = A + 1
		X = X + c
		goto au
	}
	goto aw
ax:
	aa = (base.I32_extend8_s(Y) - base.I32_extend8_s(Z)) * 10
	goto ay
az:
	bp = 9223372036854775807
	goto aA
aB:
	aY = 3
	goto aC
aD:
	aZ = 2
	goto aE
aI:
	bq = 9223372036854775807
	goto aJ
x:
	a8 = a2
	d = 1
	aj = a3
	D = B
	goto z
B:
	ak = o + d
	if uint32(ak) < uint32(i) {
		o = ak
		goto A
	}
	al = ak
	goto h
C:
	al = o + d
	goto h
D:
	p = o + d
	j = 0
	goto g
j:
	if j != 0 {
		goto aK
	}
	bu = 0 - aB
aL:
	bd = bb
	t = bc
	bv = bu
	goto L
F:
	bb = 1
	bc = 0
	aB = br
	goto j
H:
	bs = base.I64_extend_i32_u(an) + az*10
	ao = F + d
	if uint32(f+ao) < uint32(i) {
		F = ao
		az = bs
		goto G
	}
	ap = ao
	aA = bs
	goto I
J:
	bt = 9223372036854775807
	goto K
aK:
	bu = aB
	goto aL
M:
	q = -1
	goto b
O:
	if j != 0 {
		goto aM
	}
	bx = int64(-9223372036854775807 - 1)
aN:
	*(*int64)(unsafe.Add(b, uint32(ac))) = bx
	bj = 2
	goto aa
Q:
	if uint32(G) < 17 {
		G = G + 1
		ar = ar + d
		goto P
	}
	goto R
S:
	au = (base.I32_extend8_s(as) - base.I32_extend8_s(at)) * 10
	goto T
U:
	bw = 9223372036854775807
	goto V
W:
	bh = 3
	goto X
Y:
	bi = 2
	goto Z
aM:
	bx = 9223372036854775807
	goto aN
}
func Fn15753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, g, ao, ap, z, c, k, A, aq, l, ar, B, C, D, E, F int32
	var G, H, n, I, d, o, J, as, p, at, K, L, N, O, P, Q int32
	var R, q, au, h, av, S, r, T, U, s, t, u, V, W, X, v int32
	var Y, i, j, aw, Z, ax, ay, az, aA, aB, aC, aa, w int32
	var ab, x, ac, ad, ae, af, ag, aD, e, ah, y, ai, aj, ak, al, am int64
	var aE, f int64
	an = m.G0
	g = an - 16
	m.G0 = g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	z = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z & 255
	if z < 0 {
		goto g
	}
h:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	if 0 <= I {
		goto i
	}
	d = l4 + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	J = o & 255
	if 0 <= o {
		goto j
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= p {
		goto k
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ah = base.I64_extend_i32_u(K) & 255
	if 0 <= K {
		f = ah
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	y = 255
	ai = base.I64_extend_i32_u(L)&y ^ (base.I64_extend_i32_u(o)&y<<14 ^ base.I64_extend_i32_u(p)&y<<7 ^ ah<<21) ^ 270548992
	if 0 <= L {
		f = ai
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aj = base.I64_extend_i32_u(N)&255 ^ ai<<7 ^ 16384
	if 0 <= N {
		f = aj
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	ak = base.I64_extend_i32_u(O)&255 ^ aj<<7 ^ 16384
	if 0 <= O {
		f = ak
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	al = base.I64_extend_i32_u(P)&255 ^ ak<<7 ^ 16384
	if 0 <= P {
		f = al
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	am = base.I64_extend_i32_u(Q)&255 ^ al<<7 ^ 16384
	if 0 <= Q {
		f = am
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = aE | am<<8 ^ 32768
a:
	if 4294967296 <= uint64(f) {
		goto l
	}
	R = base.I32_wrap_i64(f)
m:
	q = R
c:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = q
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = au
n:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(av)+28))
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r < h {
		goto o
	}
	T = h
p:
	U = base.I32_div_s(T-13, int32(2))
	s = 0
	if U == s {
		i = s
		goto d
	}
	t = l2 + ao
	u = l4 + ap
	V = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if W == X {
		goto r
	}
	i = W - X
d:
	if i != 0 {
		goto s
	}
	j = r - h
t:
	if j == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC != 0 {
		goto v
	}
	aa = j
w:
	w = aa
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
g:
	c = l2 + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	A = k & 255
	if 0 <= k {
		goto x
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= l {
		goto y
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ab = base.I64_extend_i32_u(B) & 255
	if 0 <= B {
		e = ab
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	x = 255
	ac = base.I64_extend_i32_u(C)&x ^ (base.I64_extend_i32_u(k)&x<<14 ^ base.I64_extend_i32_u(l)&x<<7 ^ ab<<21) ^ 270548992
	if 0 <= C {
		e = ac
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	ad = base.I64_extend_i32_u(D)&255 ^ ac<<7 ^ 16384
	if 0 <= D {
		e = ad
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	ae = base.I64_extend_i32_u(E)&255 ^ ad<<7 ^ 16384
	if 0 <= E {
		e = ae
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	af = base.I64_extend_i32_u(F)&255 ^ ae<<7 ^ 16384
	if 0 <= F {
		e = af
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ag = base.I64_extend_i32_u(G)&255 ^ af<<7 ^ 16384
	if 0 <= G {
		e = ag
		goto b
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = aD | ag<<8 ^ 32768
b:
	if 4294967296 <= uint64(e) {
		goto z
	}
	H = base.I32_wrap_i64(e)
A:
	n = H
f:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = n
	goto h
x:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = aq&127<<7 | A
	goto f
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = l&255 | (A<<7&16256 | ar&127<<14)
	goto f
z:
	H = -1
	goto A
i:
	h = I & 255
	goto n
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = as&127<<7 | J
	goto c
k:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = p&255 | (J<<7&16256 | at&127<<14)
	goto c
l:
	R = -1
	goto m
o:
	T = r
	goto p
r:
	v = 1
	Y = V - v
	if Y != 0 {
		t = t + v
		u = u + v
		V = Y
		goto q
	}
	i = s
	goto d
s:
	j = i
	goto t
u:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if uint32(aw) < 2 {
		w = 0
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	az = Fn15676(m, l3, l2, Z, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto D
	}
	w = az
	goto e
B:
	m.StepsLeft = b - 1
	Fn15690(m, l5, l4, Z)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto C
	}
D:
	m.StepsLeft = b
	return 0
v:
	aa = 0 - j
	goto w
}
func Fn15756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, i, o, p, f, g, c, q, r, j, s, t, u, v, w int32
	var x, y, z, A, B, C, k, h, l, D, E, F, G, e int32
	_, _, _ = x, z, E
	n = m.G0
	d = n - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if i != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	c = Fn15333(m, base.I64_extend_i32_s(g))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	j = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, 0, c, 4126, d+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, _consts[147]))
	if t != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = k
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	o = m.T0[i].(func(*base.Module, int32) int32)(m, 202)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		e = 3338
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == h {
		e = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+40))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, 18, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = G
	goto b
e:
	k = 7
	goto k
f:
	base.MemoryFill(m, c, int32(0), g)
	goto g
i:
	u = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 13453036
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = y - v
	z = 13453072
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = A - 1
	goto j
}
func Fn15758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, z, A, k, c, B, C, D, E, d, e, l, n, f, F int32
	var o, p, g, q, r, s, t, G, H, I, J, h int32
	var u, K, v, w, x, i int64
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	if j != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if A != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l3
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = int64(*(*int32)(unsafe.Add(a, uint32(B)+192)))
	if K < u {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < 3 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = E
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = base.I64_extend_i32_s(e)
	w = base.I64_rem_s(l3, v)
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == l {
		goto h
	}
	p = n
	g = l
i:
	if base.B2i32(w == 0)|g != 0 {
		h = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = base.I32_wrap_i64(w)
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = e - r
	if x < i+base.I64_extend_i32_s(s) {
		goto j
	}
	t = s
k:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, p+r, t, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
c:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b - 1
	y = m.T0[j].(func(*base.Module, int32) int32)(m, 201)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = 266
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	f = Fn15333(m, v)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	if f != 0 {
		goto l
	}
	o = 7
m:
	p = f
	g = o
	goto i
l:
	o = 0
	goto m
j:
	t = base.I32_wrap_i64(x - i)
	goto k
}
func Fn15779(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g int64
	var h, i, j, k, l, n, e, o, p, c, q, r, s, t, u, v int32
	var w, x, y, z, d, A, B, C, D, E, F, G, H, I, J, f int32
	_, _, _, _, _ = o, u, w, E, G
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	i = Fn15375(m, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 100 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	l = Fn15379(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b - 1
	o = Fn15379(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	f = l
	goto c
d:
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	if q != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
h:
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13453036
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = v - s
	w = 13453072
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = x - 1
	goto i
f:
	A = *(*int32)(unsafe.Add(a, _consts[147]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
j:
	B = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13453036
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = F - C
	G = 13453072
	H = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = H - 1
	goto k
}
func Fn15909(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, o, b, f, d, p, q, i, j, k, r, l, s, t, u, n int32
	var g, v, w, x, y, z, e int32
	_ = t
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if l1 == h {
		e = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & -134254609
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+248))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = p + q
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10109
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if f&524288 != 0 {
		goto b
	}
	k = 10108
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if l < i {
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn15485(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n | f&134254608
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+248))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = v - w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x | n&32784
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < y {
		e = 1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e = base.B2i32(0 < z)
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = j
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn15384(m, d, 8906771, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = 1
		goto a
	}
e:
	m.StepsLeft = c
	return 0
}
func Fn16043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, x, i, d, o, p, y, e, f, g, z, A, B, j, k, q int32
	var r, l, s, t, C, u, v, w, h, D, E, n int32
	c = 0
	if l1 < c {
		n = l1
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x&32 == 0 {
		n = l1
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 == 0 {
		h = c
		goto b
	}
	if 4 <= uint32(l1) {
		goto c
	}
	q = c
	r = c
d:
	l = r*12 + i + 10
	s = q
	t = l1 & 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	u = 1
	v = int32(uint32(C^-1)>>5)&u + s
	w = t - u
	if w != 0 {
		l = l + 12
		s = v
		t = w
		goto e
	}
	h = v
b:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i+l1*12)+10)))
	if D&32 == 0 {
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+36)))
	n = E + (l1 - h)
a:
	m.StepsLeft = a
	return base.I32_extend16_s(n)
c:
	d = i + 46
	o = c
	p = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(d-36))))
	e = -1
	f = 5
	g = 1
	z = int32(*(*uint16)(unsafe.Add(b, uint32(d-24))))
	A = int32(*(*uint16)(unsafe.Add(b, uint32(d-12))))
	B = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	j = int32(uint32(y^e)>>(uint(f)%32))&g + o + int32(uint32(z^e)>>(uint(f)%32))&g + int32(uint32(A^e)>>(uint(f)%32))&g + int32(uint32(B^e)>>(uint(f)%32))&g
	k = p + 4
	if l1&32764 != k {
		d = d + 48
		o = j
		p = k
		goto g
	}
	if l1&3 == 0 {
		h = j
		goto b
	}
	q = j
	r = k
	goto d
f:
	m.StepsLeft = a
	return base.I32_extend16_s(h)
}
func Fn16072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, t, g, u, v, w, h, x, c, y, z, e, f, i, d int32
	var j, k, l, n, o, A, B, C, p, q, D, E int32
	_ = B
	r = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if r != 0 {
		goto c
	}
	if l8 != 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if v&2 != 0 {
		c = l1
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	h = Fn15520(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h != 0 {
		e = h
		goto d
	}
	c = l2
a:
	m.StepsLeft = a - 1
	y = Fn15520(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
d:
	m.StepsLeft = a - 1
	f = Fn15999(m, l2)
	b = m.M
	a = m.StepsLeft
	i = 65
	m.StepsLeft = a - 1
	d = Fn15999(m, l1)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(f < i)|base.B2i32(d < i) == 0 {
		goto h
	}
	if d < 65 {
		goto i
	}
	n = d
j:
	o = n | 64
k:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	B = Fn15896(m, A, l3, l5, l6, l4, e, -2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+108))
	if q <= 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)+104))
	E = (o | l7) & 255
	*(*uint16)(unsafe.Add(b, uint32(D+q*20-18))) = uint16(E)
c:
	m.StepsLeft = a
	return
e:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+5)))
	if s&2 != 0 {
		c = l2
		goto a
	}
	if l1 != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	g = Fn15520(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if g == 0 {
		c = l1
		goto a
	}
	e = g
	goto d
l:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if t&2 != 0 {
		c = l1
		goto a
	}
	goto m
b:
	m.StepsLeft = a
	return
f:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+5)))
	if w&2 != 0 {
		c = l2
		goto a
	}
	goto g
h:
	j = 67
	if 66 < uint32(d) {
		goto n
	}
	k = 65
o:
	if 66 < uint32(f) {
		goto p
	}
	l = k
q:
	o = l
	goto k
n:
	k = j
	goto o
p:
	l = j
	goto q
i:
	n = f
	goto j
}
func Fn16100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, h, t, u, v, w, c, i, x, j, y, k, e, z, l int32
	var A, n, o, f, B, p, C, q, r, D, E, F int32
	var g int64
	d = l2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if d <= s {
		goto a
	}
	g = base.I64_extend_i32_u(d) * 9
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn15333(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	c = v
d:
	if c == 0 {
		goto e
	}
	i = base.I32_wrap_i64(g)
	if i != 0 {
		goto f
	}
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	j = x << 2
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	k = 2
	e = c + d<<(uint(k)%32)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	l = z<<1 + k
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	n = 1
	o = d << (uint(n) % 32)
	f = e + o
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	p = B << (uint(n) % 32)
	if p != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	q = f + o
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if r != 0 {
		goto n
	}
o:
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = q
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+55)))
	F = E | 16
	*(*uint16)(unsafe.Add(a, uint32(l1)+55)) = uint16(F)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn15347(m, h, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto d
	}
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 7
f:
	base.MemoryFill(m, c, int32(0), i)
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, c, y, j)
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, e, A, l)
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, f, C, p)
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, q, D, r)
	goto o
}
func Fn16106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, e, c, s, t, u, v, w, x, y, j, z, h, k int32
	var l, n, A int32
	var o, p, i, B, q, r, C int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = o + base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	i = p << 2
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(u) <= uint32(c) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(v) <= uint32(c) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(c) < uint32(w) {
		goto a
	}
	B = int64(*(*uint16)(unsafe.Add(a, uint32(e)+318)))
	if uint64(i) <= uint64(B) {
		h = c
		k = g
		goto c
	}
a:
	m.StepsLeft = b - 1
	x = Fn15348(m, e, c, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	j = x
g:
	if j == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	h = j
	k = z
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	if k <= 0 {
		goto b
	}
	l = h + base.I32_wrap_i64(o)<<2
	n = f + 24
	q = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	r = q + 1
	C = int64(*(*int32)(unsafe.Add(a, uint32(f))))
	if r < C {
		l = l + 4
		n = n + 48
		q = r
		goto i
	}
b:
	m.StepsLeft = b
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b
	return 2
d:
	m.StepsLeft = b - 1
	s = Fn15347(m, e, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = s
		goto g
	}
f:
	m.StepsLeft = b
	return 0
e:
	if 129 <= uint64(i) {
		goto a
	}
	h = c
	k = g
	goto c
}
func Fn16125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, g, e, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, h int32
	_, _ = p, w
	i = m.G0
	c = i - 32
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	d = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&k != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != 44 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn16125(m, l0, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		d = h
		goto d
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	if g != 54 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 168 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10058
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10059
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(o)
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn16157(m, l0, f, e, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 168 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10058
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10059
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(v)
	m.StepsLeft = b - 1
	w = Fn15485(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16157(m, l0, e, f, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	p = Fn15485(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if r == 0 {
		goto c
	}
	goto g
b:
	m.StepsLeft = b
	return
}
func Fn16169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, e, r, j, s, t, u, k, c, l, v, f, w, x, y int32
	var z, d, A, g, h, n, B, C, o, p, D int32
	_ = x
	if l1 == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 176 {
		goto d
	}
	e = i
e:
	if e != 177 {
		goto f
	}
	j = l1
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u&16 != 0 {
		goto h
	}
	if l3 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = A + 8
	h = l2
	n = l3
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn15898(m, l0, B, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 1
	p = n - o
	if p != 0 {
		g = g + 16
		h = h + o
		n = p
		goto i
	}
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn15898(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	e = q
	goto e
f:
	if e != 139 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = r
	goto g
h:
	k = l3 - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = Fn16070(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if w <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = z + f*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	x = Fn15499(m, c, 81, l, l2, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn16170(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var g, h, s, t, u, i, v, w, b, x, j, k, f, c, l, y int32
	var z, n, A, o, B, C, d, D, p, q int32
	var r, E, F int64
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if g&4 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto b
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if r&E != 0 {
		goto a
	}
	u = g | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(u)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i < 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b = w + i*48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	j = x - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	if j&255 != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if k&4 != 0 {
		goto a
	}
	f = k
	c = b
	l = b + 10
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if h != 0 {
		goto e
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if F&r != 0 {
		goto a
	}
	if f&1024 != 0 {
		goto g
	}
	n = 4
h:
	A = n | f
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(A)
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d = C + o*48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	p = D - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(p)
	if p&255 != 0 {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if q&4 == 0 {
		f = q
		c = d
		l = d + 10
		goto d
	}
a:
	m.StepsLeft = e
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&1 == 0 {
		goto a
	}
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if z&1 == 0 {
		goto a
	}
	goto f
g:
	n = 512
	goto h
}
func Fn16187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, q, r, s, t, u, v, w, x, y, i, j, e, f, z int32
	var g, k, l, n, h, o, A, B, C, D, c int32
	d = 0
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if p <= q {
		goto e
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+22)))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if !(r <= s) {
		m.StepsLeft = b
		return 0
	}
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(u) <= uint32(t) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != w {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if y == 0 {
		goto c
	}
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if uint32(j) < uint32(i) {
		c = d
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if f-i <= e-j {
		c = d
		goto a
	}
	if e != 0 {
		goto f
	}
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if C&64 == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if D&64 == 0 {
		c = d
		goto a
	}
c:
	c = 1
a:
	m.StepsLeft = b
	return c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g - 1
	l = *(*int32)(unsafe.Add(a, uint32(z+k<<2)))
	if l != 0 {
		goto i
	}
d:
	if 1 < g {
		g = k
		goto h
	}
	goto g
i:
	n = f + 1
	h = f<<2 - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n - 1
	if o <= 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = *(*int32)(unsafe.Add(a, uint32(A+h)))
	if B != l {
		n = o
		h = h - 4
		goto j
	}
	goto d
	goto d
}
func Fn16291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, d, c, i, f, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _ = k, y, A
	g = m.G0
	e = g - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	m.StepsLeft = b - 1
	c = Fn15399(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15453(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn15388(m, j, c, -1, f, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
c:
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	if u != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15327(m, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
g:
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 13453036
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = z - w
	A = 13453072
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = B - 1
	goto h
}
func Fn16305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, g, f, r int64
	var k, s, t, u, v, c, d, h, w, x, l, e, y, z, A, B int32
	var n, C, D, E int32
	var i float64
	_, _ = B, D
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(k)+16)))
	if 0 <= s {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = v
e:
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	t = Fn15468(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if h&36 != 0 {
		goto i
	}
	if h&8 != 0 {
		goto j
	}
	if h&18 == 0 {
		g = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		g = j
		goto b
	}
	x = m.G0
	l = 16
	e = x - l
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	B = Fn15480(m, y, e+8, z, A)
	a = m.M
	b = m.StepsLeft
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + l
	f = q
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	if 0 < f {
		goto a
	}
k:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	D = Fn15388(m, C, 8534050, -1, n, -1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto h
	}
a:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = r + 1
	goto g
i:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	f = p
	goto c
l:
	f = base.I64_trunc_sat_f64_s(i)
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	goto k
j:
	i = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		g = int64(-9223372036854775807 - 1)
		goto b
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 9223372036854775807
	goto a
}
func Fn16468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, i, o, p, c, q, f, j, r, s, t, k, u, v, g int32
	var h, w, x, y, l, z, A, B, C, D, E, F, G, H, e int32
	_, _, _ = s, C, G
	n = m.G0
	d = n - 16
	m.G0 = d
	i = l1 + 24
	m.StepsLeft = b - 1
	Fn16622(m, i, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16619(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if j == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if r != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn3125(m, j, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	k = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = k
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	v = u | k
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(v)
	g = 0
	m.StepsLeft = b - 1
	h = Fn3027(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h
	if h == 0 {
		goto f
	}
	if c == 0 {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	z = Fn3135(m, h, c+16, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == l {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 16
	m.StepsLeft = b - 1
	C = Fn4450(m, l2, 0, 8932286, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	G = Fn4564(m, E+36, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = q
	goto e
f:
	m.StepsLeft = b - 1
	x = Fn4993(m, 8674044)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	e = -1
	goto b
}
func Fn16539(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, c, o, p, q, g, r, s, d, t, h, u, v, e, w int32
	var x, i, y, z, A, j, B, C, k, D, l, E int32
	_, _, _ = u, y, B
	f = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	p = Fn710(m, o, 8936908, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(g-s)))
	if d == 0 {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if e&128|base.B2i32(w != 1) == 0 {
		goto d
	}
	if e&32 != 0 {
		goto e
	}
	if e&64 != 0 {
		goto f
	}
	k = 1
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	l = Fn16521(m, d, k, D, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	h = 0
	m.StepsLeft = b - 1
	u = Fn528(m, t, h, 8453954, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, _consts[170]))
	i = 0
	m.StepsLeft = b - 1
	y = Fn528(m, x, i, 8398304, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, _consts[170]))
	j = 0
	m.StepsLeft = b - 1
	B = Fn528(m, A, j, 8571550, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	k = 2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
}
func Fn16562(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, f, q, r, d, e, s, g, t, u, v, w, x int32
	var h, y, z, i, A, B, j, C, D, k, E, F, G, H, I, l int32
	var J, K, L, N, O int32
	_, _, _, _ = t, y, H, K
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = f - r
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if v&128|base.B2i32(w != 1) == 0 {
		goto e
	}
	i = e + 208
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = base.B2i32(B != 0)
g:
	if j == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn16609(m, C+208)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+236)))
	F = E | 2
	*(*uint16)(unsafe.Add(a, uint32(k)+236)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	H = Fn16617(m, G, c+12)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[144]))
	g = 0
	m.StepsLeft = b - 1
	t = Fn528(m, s, g, 8453954, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, _consts[144]))
	h = 0
	m.StepsLeft = b - 1
	y = Fn528(m, x, h, 8397816, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	j = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	J = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	K = Fn528(m, J, 0, 8514042, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4936(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16753(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, i, s, t, j, u, v, w, k, f, x, g, l int32
	var n, y, h, c, d, z, o, A, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if e == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&12582912 == 4194304 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = k + 16
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = x
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto f
	}
	l = g - 1
	n = l + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 92 {
		g = l
		goto e
	}
	h = n
g:
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4475(m, j, 8454132, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[173]))
	if s == t {
		goto i
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
f:
	h = 0
	goto g
h:
	c = h - f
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
	o = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(A)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, o, f, c)
	goto m
}
func Fn16894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, g, q, r, h, s, i, t, u, v, w int32
	var j, e, x, y, z, A, B, C, D, E, F, k, f, G, H, I int32
	var J, K, L, N int32
	_, _ = C, L
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[173]))
	if q == r {
		goto b
	}
	goto h
i:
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(w)+36))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto j
	}
	k = j
k:
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn16692(m, G, f, 0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+352))
	m.StepsLeft = b - 1
	L = Fn4542(m, I, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t != 0 {
		goto i
	}
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn16692(m, x, e, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[67]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+348))
	m.StepsLeft = b - 1
	C = Fn4542(m, z, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = F
	goto k
}
func Fn16931(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, w, c, k, l, g, n, o int32
	var x, f, d, e, y, p, z, A, B int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	n = g - 1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4475(m, j, 8454132, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[173]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(z)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, p, f+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn16948(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, g, s, e, t, u, h, v, w, i, j, k int32
	var l, x, y, n, z, o, A, B, C, p, D, E, F int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-32)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto f
	}
	h = 1
	m.StepsLeft = b - 1
	v = Fn697(m, e, c+12, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	i = e
	j = 9
	k = h
g:
	l = 0
	m.StepsLeft = b - 1
	Fn673(m, j, k, l, l, i)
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
b:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch y {
	case 0, 3:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+184))
	A = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[174]))
	if d != B {
		goto h
	}
i:
	p = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn492(m, l1, p, D, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = l0
	F = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = A
	goto c
e:
	m.StepsLeft = b - 1
	Fn672(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		j = f
		k = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto b
d:
	n = 0
	m.StepsLeft = b - 1
	Fn4475(m, n, 8725306, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, _consts[11])) = C
	goto i
}
func Fn16968(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, l, n, e, g, o, h, p, q, r, s, d, i, t int32
	var j, u, v, w, x, y int32
	f = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	switch k - 1 {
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
	Fn4652(m, l0-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4365(m, l0)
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
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4936(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn16856(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn16699(m, c)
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
	h = o - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = h
	if h != 0 {
		goto d
	}
	if g&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4936(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn16698(m, c)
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
	Fn17682(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn17108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, h, n, f, g, o, i, p, d, q, r, s, j, t int32
	var u, v, k, w int32
	m.StepsLeft = b - 1
	e = Fn17670(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4984(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if e != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(n)
	if l5 != 0 {
		goto f
	}
	d = 0
g:
	m.StepsLeft = b - 1
	Fn17107(m, l0, l1, l2, l3, c, d, l6)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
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
	if d == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, h, l4, e)
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn17670(m, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4984(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	i = g + 16
	if f != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f+i))) = uint8(p)
	d = g
	goto g
h:
	base.MemoryCopy(m, i, l5, f)
	goto i
}
func Fn17118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, h, i, j, e, y, k, f, z, l, n, o, p, c int32
	var q, d, A, r, B, C, s, t, g, D, u, E int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = x - 72
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		goto d
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4475(m, e, 8716327, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e
f:
	m.StepsLeft = b - 1
	f = Fn17099(m, h, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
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
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		k = j
		goto f
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	n = Fn17670(m, l)
	a = m.M
	b = m.StepsLeft
	o = 0
	if o < n {
		goto i
	}
	p = o
j:
	c = p
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 2 <= uint32(c) {
		goto l
	}
	if c != 0 {
		goto m
	}
	s = 13432288
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto b
	}
	g = t
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D&64 != 0 {
		goto p
	}
	u = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
h:
	c = 0
	goto k
i:
	p = n
	goto j
l:
	m.StepsLeft = b - 1
	d = Fn4998(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto r
	}
s:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(B)
	g = d
	goto o
r:
	base.MemoryCopy(m, r, q, c)
	goto s
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	s = C<<2 + 13432352
	goto n
p:
	u = 6
	goto q
}
func Fn17179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, c, l, n, A, g, B, C, o, p, D, q, h, E, F int32
	var r, G, H, s, t, u, v, w, x, y, I, d, i, J, K, j int32
	var L, N, O, k, e, P, Q, R, S, T, U, V int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn690(m, g, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto e
	}
	s = g
	t = o
	u = 4
j:
	v = 9
	w = u
	x = s
	y = t
k:
	m.StepsLeft = b - 1
	Fn673(m, v, y, 0, w, x)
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
c:
	d = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if J == 8 {
		goto m
	}
	if i != 0 {
		k = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = O
	goto l
h:
	n = 1
	m.StepsLeft = b - 1
	Fn672(m, n, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		v = n
		w = 0
		x = f
		y = f
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	if l == 1 {
		goto c
	}
	h = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto p
	}
	r = 2
	m.StepsLeft = b - 1
	G = Fn697(m, h, c+12, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	s = h
	t = r
	u = 0
	goto j
i:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	q = C
	goto e
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto c
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if P&64 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	S = Fn715(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17180(m, l1, q, U, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	e = 0
	goto g
r:
	e = k
	goto g
d:
	goto r
m:
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = K
	goto d
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N != 0 {
		k = 0
		goto d
	}
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8786945, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, h, t, d, u, v, e, w, x, f int32
	var y, z, g, A, B, i, C, j, D, E, F, k, G, l, H, I int32
	n = m.G0
	c = n - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17226(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17226(m, l2, 0, r, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if t&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4969(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	base.MemoryCopy(m, d, v, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		f = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	f = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = 0
	m.StepsLeft = b - 1
	Fn3210(m, f, y, z, g, 3, c, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if B == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4936(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if F == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4936(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn17232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, h, t, d, u, v, e, w, x, f int32
	var y, z, g, A, B, i, C, j, D, E, F, k, G, l, H, I int32
	n = m.G0
	c = n - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17226(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17226(m, l2, 0, r, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if t&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4969(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	base.MemoryCopy(m, d, v, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		f = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	f = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	g = 0
	m.StepsLeft = b - 1
	Fn3210(m, f, y, z, g, 3, c, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if B == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4936(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if F == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4936(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn17280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, g, s, f, t, e, d, u, v int32
	var h, w, i, j, x, y int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8514062, c)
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
	if p == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	f = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4998(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if e != 0 {
		goto f
	}
g:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(w)
	i = d
	j = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, f)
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
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	v = *(*int32)(unsafe.Add(a, _consts[172]))
	i = v
	j = 6
	goto h
f:
	base.MemoryCopy(m, h, f, e)
	goto g
}
func Fn17519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, e, h, q, r, c, i, f, j, s, g, k int32
	var l, n, o, t int64
	p = m.G0
	d = p - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn17512(m, l0, d+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	h = -1
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	r = m.G0
	c = r - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn17503(m, e, 1, q, c+32)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto e
	}
	f = 0
	if l1 == f {
		g = f
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn17499(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if s == 3 {
		goto g
	}
	l = 2
h:
	if 4 <= uint32(l1) {
		goto i
	}
	n = 0
j:
	o = base.I64_extend_i32_u(l1<<5&64) | n
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if o&t == o {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 2
a:
	g = -1
b:
	m.G0 = c + 96
	k = g
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[19])) = 44
	k = h
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[19])) = i
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[19])) = j
	goto a
g:
	l = 16384
	goto h
i:
	n = l
	goto j
}
func Fn17859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, v, n, o, p, w, x, y int32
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
	if 0 <= i {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(j*12+l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d == 2097151 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
	goto f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
h:
	m.StepsLeft = c
	return 1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
	goto j
}
func Fn17864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, e, p, f, j, q, r, k, s, t, u, v, w, l int32
	var g, x, h, n, y, z, i int32
	_ = y
	d = 0
	o = m.G0
	c = o - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+588)) = d
	m.StepsLeft = a - 1
	e = Fn2778(m, l0, l1, d, l3, d, c+588, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn3062(m, l0, l3, l2, 2, 1, 66, 8506520, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+588))
	if l == 0 {
		i = d
		goto b
	}
	g = l
c:
	m.StepsLeft = a - 1
	Fn2677(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	if e == h {
		i = h
		goto b
	}
	n = h
e:
	m.StepsLeft = a - 1
	y = Fn3125(m, e, 3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = n
b:
	m.G0 = c + 592
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+588))
	j = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = j
	m.StepsLeft = a - 1
	Fn3143(m, e, l6, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = c - -64
	m.StepsLeft = a - 1
	s = Fn2779(m, e, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(s-300) <= 4294967195 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn2677(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 1
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn3062(m, l0, l3, l2, 2, 1, 19, 8507392, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = f
	goto c
g:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = k
	m.StepsLeft = a - 1
	Fn3062(m, l0, l3, l2, 2, 1, l5, l4, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	goto c
}
