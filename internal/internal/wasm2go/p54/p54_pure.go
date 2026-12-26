package p54

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p48"
	"unsafe"
)

func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn4378(m, f)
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
	c = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn98(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8762108
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	n = Fn104(m, d, g, g, l)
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
	G = Fn4529(m, h, e)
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
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	c = 12717112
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
	Fn4643(m, c)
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
	Fn4643(m, c)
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
	Fn4643(m, c)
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
func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	j = Fn3281(m, l3, l4)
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
	Fn3205(m, g, l0, k, l5, l6, f+-32, l, l)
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
	Fn4466(m, 16, 8456775, c)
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
	i = Fn4500(m, d+44, l3, l4)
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
	Fn4466(m, 16, 8454875, f+-48)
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
func Fn138(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4978(m, h)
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
	l = Fn4501(m, f, 8423326, 9)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	o = Fn4501(m, f, 8429944, 12)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	p = 0
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	m.StepsLeft = b - 1
	q = Fn4501(m, f, 8421792, 9)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	m.StepsLeft = b - 1
	s = Fn4501(m, f, 8421941, 11)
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
	v = Fn4928(m, 16)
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
func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4466(m, 64, 8577329, 0)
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
	Fn4466(m, 64, 8577289, 0)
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
func Fn203(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, g, l, n, o, p, e, q, f, r, h, s, t, i int32
	var u, v, w, j, x, y int32
	_, _ = s, u
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if d == 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch o {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	i = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	u = Fn4550(m, i, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = w + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	y = x | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(y)
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4504(m, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	s = Fn4550(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = e
	i = e
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	j = 1
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn259(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, q, r, s, h, t, i, j, u, v, e, w, x int32
	var f, g, y, c, z, A, B, C, D, k, E, F, G, H, l int32
	_ = G
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(t+h)))
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	u = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = x
	g = w * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if z&64 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 11 {
		goto k
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	G = Fn4552(m, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	l = 24
	f = f + l
	g = g - l
	goto j
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	e = d + 132
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		e = j
		goto d
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	C = Fn3201(m, c, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	goto f
	goto f
}
func Fn360(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn4979(m, k, j)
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
	t = Fn4985(m, k, j)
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
	Fn367(m, l0, C)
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
func Fn404(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[8]))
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
	i = *(*int32)(unsafe.Add(a, _consts[9]))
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
	n = *(*int32)(unsafe.Add(a, _consts[10]))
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
func Fn444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, g, x, y, c, h, j, e, z, A, B, k int32
	var f, l, n, o, C, d, p, D, E, F, G, q, r, H, I, s int32
	var J int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	v = Fn4508(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = y
	h = x
	j = i
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B
	f = A
	l = e
	n = c + 24
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	if o == 10 {
		goto g
	}
	d = c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn4550(m, p, k, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = F
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto k
	}
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
a:
	c = n
	h = h - 1
	j = f
	e = l
	goto c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	k = e
	f = j
	l = e + 1
	n = c + 16
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	d = C + 8
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn4539(m, p, f, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = D
	goto j
k:
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn444(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn511(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, j, d, H, k, I, l, J, K, L, n, N int32
	var o, O, P, e, Q, p, f, R, q, S, r, T, U, s, V, W int32
	var X, t, g, Y, u, Z, v, aa, ab, ac, w, ad, x, ae, af, h int32
	var y, ag, z, i, ah, A, ai, B, aj, ak, C, al, am int32
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != d {
		goto d
	}
	l = d
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+112))
	m.StepsLeft = b - 1
	n = Fn793(m, l, J, L, 1, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 10 {
		goto f
	}
	e = o
g:
	if base.B2i32(e == 1)|base.B2i32(e == 6) == 0 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	if t != g {
		goto j
	}
	v = g
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	m.StepsLeft = b - 1
	w = Fn793(m, v, aa, ac, 1, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 10 {
		goto l
	}
	h = x
m:
	y = 1
	if y<<(uint(h)%32)&80|base.B2i32(h == y) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	if z != i {
		goto n
	}
	B = i
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn787(m, B, aj, C+16, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	H = Fn4717(m, j, d)
	a = m.M
	b = m.StepsLeft
	if H&1 != 0 {
		goto p
	}
	k = 12621812
q:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	goto e
p:
	k = 12621688
	goto q
f:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	e = P
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if p != f {
		goto r
	}
	r = f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(U)+112))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn787(m, r, T, s+16, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
r:
	m.StepsLeft = b - 1
	R = Fn4717(m, p, f)
	a = m.M
	b = m.StepsLeft
	if R&1 != 0 {
		goto t
	}
	q = 12621812
u:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto s
t:
	q = 12621688
	goto u
j:
	m.StepsLeft = b - 1
	Y = Fn4717(m, t, g)
	a = m.M
	b = m.StepsLeft
	if Y&1 != 0 {
		goto v
	}
	u = 12621812
w:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z
	goto k
v:
	u = 12621688
	goto w
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	h = af
	goto m
n:
	m.StepsLeft = b - 1
	ah = Fn4717(m, z, i)
	a = m.M
	b = m.StepsLeft
	if ah&1 != 0 {
		goto x
	}
	A = 12621812
y:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai
	goto o
x:
	A = 12621688
	goto y
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, e, J, k, ae, l, n, o, K, L, N, p, O, q int32
	var f, P, r, af, s, t, u, Q, R, S, v, T, w, g, U, x int32
	var ag, y, z, A, V, W, X, B, Y, C, h, Z, D, ah, E, F int32
	var G, aa, ab, ac, H, ad, I, c int32
	d = l2 + 16
	i = l1
	j = l0 + 12
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto b
	}
	P = 1
	if f == l2 {
		c = P
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	af = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if r != af {
		goto b
	}
	s = 0
	if r == s {
		w = s
		goto c
	}
	t = f + 16
	u = d
	Q = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if R == S {
		goto m
	}
	w = R - S
c:
	if w == 0 {
		c = P
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	U = 1
	if g == l2 {
		c = U
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if x != ag {
		goto d
	}
	y = 0
	if x == y {
		C = y
		goto e
	}
	z = g + 16
	A = d
	V = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if W == X {
		goto o
	}
	C = W - X
e:
	if C == 0 {
		c = U
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == 0 {
		goto f
	}
	Z = 1
	if h == l2 {
		c = Z
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if D != ah {
		goto f
	}
	E = 0
	if D == E {
		I = E
		goto g
	}
	F = h + 16
	G = d
	aa = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ab == ac {
		goto q
	}
	I = ab - ac
g:
	if I == 0 {
		c = Z
		goto a
	}
f:
	c = 0
a:
	m.StepsLeft = a
	return c
k:
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if e == 0 {
		goto h
	}
	J = 1
	if l2 == e {
		c = J
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if k != ae {
		goto h
	}
	l = 0
	if k == l {
		q = l
		goto i
	}
	n = e + 16
	o = d
	K = k
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L == N {
		goto s
	}
	q = L - N
i:
	if q == 0 {
		c = J
		goto a
	}
h:
	i = i - 1
	j = j + 4
	goto j
s:
	p = 1
	O = K - p
	if O != 0 {
		n = n + p
		o = o + p
		K = O
		goto r
	}
	q = l
	goto i
m:
	v = 1
	T = Q - v
	if T != 0 {
		t = t + v
		u = u + v
		Q = T
		goto l
	}
	w = s
	goto c
o:
	B = 1
	Y = V - B
	if Y != 0 {
		z = z + B
		A = A + B
		V = Y
		goto n
	}
	C = y
	goto e
q:
	H = 1
	ad = aa - H
	if ad != 0 {
		F = F + H
		G = G + H
		aa = ad
		goto p
	}
	I = E
	goto g
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, a, l int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn576(m, 24)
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
					a = 12715472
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
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, q, e, r, s, t, f, u, g, v, h, w, x, y, o int32
	var i, z, A, B, j, C, k, D, l, E, F, G, n, p, H, I int32
	_, _ = w, E
	c = l2 + 12
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(d) < uint32(q)) {
		m.StepsLeft = b
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r == 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(v) {
		o = f
		i = g
		goto e
	}
	h = g
f:
	m.StepsLeft = b - 1
	w = Fn5011(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = y
	i = h
e:
	z = 123
	*(*uint8)(unsafe.Add(a, uint32(o+i+15))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	m.StepsLeft = b - 1
	Fn606(m, l0, e, 0, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(D) {
		n = k
		p = j
		goto h
	}
	l = k
i:
	m.StepsLeft = b - 1
	E = Fn5011(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = l
	p = G
h:
	H = 125
	*(*uint8)(unsafe.Add(a, uint32(n+p+15))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
j:
	c = c + 4
	d = d + 1
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn620(m, l0, l1, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	h = 1
	goto f
g:
	l = 1
	goto i
}
func Fn628(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, g, r, h, s, i, t, u, v, p, j, w, x, k int32
	var y, l, z, A, n, B, e, C, D, E, o, f, F int32
	_, _ = t, C
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(q) {
		goto f
	}
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(o+f+15))) = uint8(g)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	d = d + 1
	goto e
b:
	m.StepsLeft = b - 1
	C = Fn5011(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = E
	f = e
	goto a
d:
	e = 1
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(B) {
		o = c
		f = n
		goto a
	}
	e = n
	goto b
g:
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		p = c
		j = h
		goto i
	}
	i = h
j:
	m.StepsLeft = b - 1
	t = Fn5011(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = v
	j = i
i:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(p+j+15))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) <= uint32(l) {
		e = l
		goto b
	}
	o = k
	f = l
	goto a
h:
	i = 1
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn3193(m, l1)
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
	f = Fn4446(m, 0, l3, l4)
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
	i = 8762000
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	if e != 0 {
		goto g
	}
	j = 8762000
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if e != 0 {
		goto i
	}
	k = 8762000
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4470(m, l0, 8622607, c)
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
	Fn4930(m, f)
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
	Fn4930(m, d)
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
	i = 8702443
	goto f
g:
	j = e
	goto h
i:
	k = 8708048
	goto j
k:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, e, h, j, k, l, n, f, g, o, p, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == i {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4464(m, l3, 8431898, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + 2
	if l0<<1+2 == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if int32(uint32(j)>>(uint(e)%32))&768 == 0 {
		e = h
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4464(m, l3, 8566778, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	Fn4464(m, l3, 8415294, d+-16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn4464(m, l3, 8432260, d+-32)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, f, k, d, g, h, i, l, n, o, p, q, r, s int32
	var t int32
	var u int64
	j = m.G0
	b = j - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&536870912 != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	m.StepsLeft = c - 1
	Fn4466(m, l2, 8614205, b+32)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = base.B2i32(l3 == 16384)
	goto d
e:
	if e&8192 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if d&131072 != 0 {
		goto b
	}
	g = 0
	if base.B2i32(l3 != 256)&base.B2i32(d&29392896 != g) == g {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	m.StepsLeft = c - 1
	o = Fn4765(m, b+24)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn4464(m, l2, 8589628, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	h = (l3 ^ 131071) & d
	if d&32768 != 0 {
		goto h
	}
	i = h
i:
	if i == 0 {
		goto b
	}
	goto g
h:
	i = h & 98303
	goto i
a:
	m.StepsLeft = c
	return
}
func Fn911(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, v, c, w, x, o, p, y, d, q, z, A, r, s int32
	var t, B, e, f, g, h, C, i, j, D, E, u int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn689(m, c, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto c
	}
	e = 9
	f = c
	g = 4
	h = o
d:
	m.StepsLeft = a - 1
	Fn672(m, e, h, 0, g, f)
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
	j = Fn909(m, d+16, z, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
i:
	i = base.B2i32(t != 0)
	goto b
e:
	i = 0
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	Fn671(m, n, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = n
		f = k
		g = 0
		h = k
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l == q {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch A - 2 {
	case 0:
		goto e
	case 1:
		i = q
		goto b
	default:
	}
	r = 2
	s = l0 - -64
	m.StepsLeft = a - 1
	t = Fn693(m, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 2 {
		goto i
	}
	e = 9
	f = s
	g = r
	h = 2
	goto d
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if E&64 != 0 {
		goto j
	}
	u = 262
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a
	return
j:
	u = 6
	goto k
}
func Fn940(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	Fn951(m, l1, e, c+120, c+128)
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
	ba = Fn939(m, K, k)
	a = m.M
	b = m.StepsLeft
	bb = int64(*(*int32)(unsafe.Add(a, uint32(K)+16)))
	bc = *(*int64)(unsafe.Add(a, uint32(h)+8))
	u = aB + ba + bb - bc
	L = *(*int32)(unsafe.Add(a, uint32(h)+36))
	m.StepsLeft = b - 1
	bd = Fn939(m, L, k)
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
	bn = Fn939(m, X, f)
	a = m.M
	b = m.StepsLeft
	bo = int64(*(*int32)(unsafe.Add(a, uint32(X)+16)))
	bp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aC + bn + bo - bp
	Y = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	bq = Fn939(m, Y, f)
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
	bA = Fn939(m, aj, l)
	a = m.M
	b = m.StepsLeft
	bB = int64(*(*int32)(unsafe.Add(a, uint32(aj)+16)))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	A = aE + bA + bB - bC
	ak = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	bD = Fn939(m, ak, l)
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
func Fn1019(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn696(m, g, c+12, 1)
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
	Fn679(m, q, 8680064, 0)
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
	Fn672(m, s, u, v, v, t)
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
	d = Fn1006(m, l1)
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
	N = Fn1007(m, d)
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
	Fn671(m, o, o)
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
	Fn1002(m, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, d, N, O, P, Q, R, S, T, U, t, u int32
	var V, W, X, v, w, x, y, g, z, A, h, i, j, e, B, k int32
	var l, C, Y, D, Z, E, n, F, G, o, p, q, f, H, r, s int32
	var aa, ab int64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 8 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if L == O {
		goto e
	}
a:
	m.StepsLeft = b - 1
	P = Fn4434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if R == 1 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn4470(m, T, 8434709, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
h:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(c-t)))
	V = *(*int32)(unsafe.Add(a, uint32(d-t)))
	if u != V {
		goto i
	}
	switch u - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	v = 16
	aa = *(*int64)(unsafe.Add(a, uint32(c-v)))
	ab = *(*int64)(unsafe.Add(a, uint32(d-v)))
	m.StepsLeft = b
	return base.B2i32(aa != ab)
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if S != 0 {
		goto h
	}
	goto g
i:
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn4470(m, W, 8434650, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	C = 16
	Y = *(*int32)(unsafe.Add(a, uint32(c-C)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d-C)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	G = 1
	o = D + G
	p = E + G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f == 0 {
		r = f
		s = q
		goto c
	}
	H = 1
	if f == q {
		o = o + H
		p = p + H
		goto l
	}
	r = f
	s = q
c:
	m.StepsLeft = b
	return base.B2i32(r-s != 0)
j:
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(c-w)))
	y = *(*int32)(unsafe.Add(a, uint32(d-w)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	A = 1
	h = x + A
	i = y + A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto d
	}
	B = 1
	if e == j {
		h = h + B
		i = i + B
		goto m
	}
	k = e
	l = j
d:
	m.StepsLeft = b
	return base.B2i32(k-l != 0)
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = Fn4767(m, l1, c+12, c+8, c+4)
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
	Fn785(m, z, l0, A, B, l2)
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
	Fn785(m, D, l0, l1+16, g, l2)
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
	e = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, e&-8+24)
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
	i = Fn3210(m, d)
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
	Fn4930(m, d)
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
	Fn785(m, i, l0, t, u, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1153(m *base.Module, l0 int32, l1 int32) {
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
	Fn721(m, l0, 8411389, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4508(m, n)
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
	Fn728(m, l0, 8445779, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn721(m, l0, 8411360, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn4508(m, y)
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
	Fn728(m, l0, 8438180, 6, c)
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
	Fn731(m, c, s, t)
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
	Fn731(m, c, D, E)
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
func Fn1206(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, j, k, g, l, n, o, d, p, q, r, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D int32
	var E, F float64
	h = m.G0
	f = 16
	c = h - f
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	l = Fn710(m, i, g, 8633190, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-20)))
	if s != 3 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = d - 16
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8564156, 12, v+104)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*float64)(unsafe.Add(a, uint32(x)+112))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8561952, 8, E)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*float64)(unsafe.Add(a, uint32(z)+120))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8561974, 9, F)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+128))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8432590, 8, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1133(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1230(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, i, w, j, x, d, y, z, k, l, A, n, o, p int32
	var q, B, e, C, f, r, s, D, t, g, E, F, u, G, H, I int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	i = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != i {
		goto d
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn689(m, d, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = 9
	o = d
	p = k
	q = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, n, p, 0, q, o)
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
b:
	C = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = e + 16
	r = *(*int32)(unsafe.Add(b, _consts[17]))
	if r != 0 {
		goto g
	}
	s = 9192484
h:
	D = m.G0
	t = 16
	g = D - t
	m.G0 = g
	m.StepsLeft = a - 1
	E = Fn942(m, g+12, f, s)
	b = m.M
	a = m.StepsLeft
	m.G0 = g + t
	if E == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, _consts[18]))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	H = Fn4988(m, f, C)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(b, _consts[18])) = H
	goto c
d:
	j = 1
	m.StepsLeft = a - 1
	Fn671(m, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	e = z
	goto b
g:
	s = r
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn10345(m, 0, 8, 8575812, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
j:
	m.StepsLeft = a - 1
	Fn4930(m, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[18])) = 0
	goto k
}
func Fn1278(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, c, h, i, A, d, B, C, j, k, D, l, e, E, n int32
	var o, F, G, p, q, r, s, t, u, v, H, I, f, w, x, J int32
	var K, y int32
	g = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn689(m, d, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = d
	q = j
	r = 4
f:
	s = 9
	t = r
	u = p
	v = q
g:
	m.StepsLeft = b - 1
	Fn672(m, s, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	w = 0
	m.StepsLeft = b - 1
	x = Fn1267(m, l, w, f, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	K = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if K&64 != 0 {
		goto i
	}
	y = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = I
	goto b
d:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = i
		t = 0
		u = g
		v = g
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	if h == 1 {
		goto l
	}
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	o = 2
	m.StepsLeft = b - 1
	F = Fn696(m, e, c+12, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	p = e
	q = o
	r = 0
	goto f
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = C
	goto c
l:
	f = 11
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	f = n
	goto b
i:
	y = 6
	goto j
}
func Fn1296(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, i, l, x, y, p, z, e, q, j, r, n, A, g, B, s int32
	var C, o, D, E, f, d, t, k, u, h, c, F, G, H, I, J int32
	var K, v, L int32
	_ = H
	w = m.G0
	i = w - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 0
	if l1 != 0 {
		goto e
	}
	l = 12712204
f:
	m.StepsLeft = a - 1
	Fn4566(m, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn4988(m, l0+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 8686470
	j = i + 12
	if e != 0 {
		n = e
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	if r != 0 {
		n = r
		goto d
	}
	f = 0
c:
	if f != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = i + 16
	m.StepsLeft = a
	return
e:
	l = 12712068
	goto f
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	A = Fn10603(m, n, q)
	b = m.M
	a = m.StepsLeft
	g = A + n
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	C = Fn10591(m, g, q)
	b = m.M
	a = m.StepsLeft
	o = C + g
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if D != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	f = g
	goto c
h:
	s = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = s
	f = s
	goto c
i:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(E)
	*(*int32)(unsafe.Add(b, uint32(j))) = o + 1
	f = g
	goto c
g:
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = d + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if k != 0 {
		goto k
	}
	h = 0
	if d == h {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4928(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	if d != 0 {
		goto l
	}
m:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn4549(m, l, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if J&64 != 0 {
		e = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	v = K - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	e = h
	goto b
k:
	if uint32(k-65) < 26 {
		goto n
	}
	u = k
o:
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(u)
	d = d + 1
	goto j
n:
	u = k | 32
	goto o
l:
	base.MemoryCopy(m, c+16, f, d)
	goto m
}
func Fn1320(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, A, e, g, U, V, W, X, c, B, Y, Z, n, o, aa, C int32
	var p, D, h, i, ab, E, ac, ad, F, q, G, r, s, H, ae, af int32
	var ag, ah, ai, d, I, aj, ak, t, u, al, J, v, K, j, k, am int32
	var L, an, ao, N, w, O, x, y, P, ap, aq, l, z, ar, Q, as int32
	var at, au, av, R, aw, ax, S, f int32
	_, _, _, _ = X, Y, ai, aj
	T = m.G0
	A = 16
	e = T - A
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	g = -1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if U&A == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn1307(m, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V|base.B2i32(l0 == 0) != 0 {
		f = g
		goto a
	}
	X = 12623600
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto k
	}
	n = B
l:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
	C = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if C == -1 {
		goto c
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == c {
		r = p
		goto d
	}
	h = p
	i = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ab != n) != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != ac {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn10583(m, i+16, c+16, E)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = h
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto c
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != c {
		h = q
		i = G
		goto m
	}
	r = q
d:
	s = r
n:
	if s != 0 {
		goto o
	}
p:
	ai = 12623644
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto q
	}
	t = I
r:
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	J = *(*int32)(unsafe.Add(a, uint32(u+(al|t)<<2)))
	if J == -1 {
		goto f
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == d {
		x = v
		goto g
	}
	j = v
	k = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(am != t) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != an {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn10583(m, k+16, d+16, L)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		x = j
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto f
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != d {
		j = w
		k = O
		goto s
	}
	x = w
g:
	y = x
t:
	if y == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = aq
	z = ap << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ar != 0 {
		goto v
	}
j:
	R = 16
	l = l + R
	z = z - R
	goto u
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Y = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = Z
	goto l
c:
	s = 0
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, H+16, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		f = g
		goto a
	}
	goto p
i:
	m.StepsLeft = b - 1
	aw = Fn415(m, 12623520, e+12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	*(*int32)(unsafe.Add(a, _consts[24])) = S
	f = 0
	goto a
q:
	m.StepsLeft = b - 1
	aj = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ak
	goto r
f:
	y = 0
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, Q+16, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		f = g
		goto a
	}
	goto j
	goto j
}
func Fn1333(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, c, h, f, r, i, s, t, u, g int32
	var j, v, w, x int32
	var e int64
	_ = s
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	if o == 0 {
		goto e
	}
	q = m.G0
	c = q - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	if f == 0 {
		g = h
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&16 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = c + 12
	m.StepsLeft = b - 1
	s = Fn1309(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1310(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn10345(m, 8508911, 8, 8539711, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 16
	m.StepsLeft = b - 1
	Fn10345(m, 8508911, 8, 8693215, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, G, d, c, h, H, i, j, I, v, w, k, e, l, f, n int32
	var x, J, K, o, y, z, A, p, q, L, N, O, B, r, P, C int32
	var s, Q, D, E, t, R, F, u int32
	var S int64
	g = *(*int32)(unsafe.Add(b, _consts[25]))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	G = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	d = g
	c = G
f:
	h = *(*int32)(unsafe.Add(b, _consts[26]))
	if h == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	H = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	i = h
	j = H
h:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		goto b
	}
	v = 8680757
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
	L = Fn10497(m, q)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	O = Fn10497(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		goto b
	}
	B = l0 + c + j
	*(*int32)(unsafe.Add(b, uint32(l1))) = B + 10
	m.StepsLeft = a - 1
	r = Fn4978(m, B+11)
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
	Q = int32(*(*uint16)(unsafe.Add(b, _consts[27])))
	*(*uint16)(unsafe.Add(b, uint32(s)+8)) = uint16(Q)
	S = *(*int64)(unsafe.Add(b, _consts[28]))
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
	d = 8509392
	c = 9
	goto f
g:
	i = 8666661
	j = 5
	goto h
a:
	m.StepsLeft = a
	return u
b:
	E = l0 + c
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a - 1
	t = Fn4978(m, E+1)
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
	J = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn10497(m, n)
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
func Fn1383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, D, E, h, F, G, p, H, e, g, I, i, j, q, r, s int32
	var k, t, u, l, n, v, w, x, o, y, z, A, B, J, c, K int32
	var L, C, N, d int32
	var O int64
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	if l0 == f {
		d = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if D != 7 {
		d = f
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn4501(m, E, 8562423, 15)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if F == 6 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn4671(m, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = p
	g = p
f:
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch I - 5 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	}
c:
	B = 0
	m.StepsLeft = a - 1
	Fn10345(m, B, 2, 8708304, B)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = -1
d:
	if e == 0 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if K&64 != 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	C = L - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = C
	if C != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = c
a:
	m.StepsLeft = a
	return d
h:
	l = g + 16
	n = 8424118
	v = 6
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if w == x {
		goto k
	}
	z = w - x
l:
	if z != 0 {
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	c = A
	goto d
g:
	i = g + 16
	j = 8422262
	q = 5
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r == s {
		goto n
	}
	u = r - s
o:
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	c = 0
	goto d
i:
	O = *(*int64)(unsafe.Add(b, uint32(g)+16))
	if O != 7311156825135870576 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	c = 0
	goto d
e:
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	e = f
	g = G
	goto f
b:
	m.StepsLeft = a
	return 0
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	u = 0
	goto o
k:
	o = 1
	y = v - o
	if y != 0 {
		l = l + o
		n = n + o
		v = y
		goto j
	}
	z = 0
	goto l
}
func Fn1394(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, f, h, e, i, g, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _, _, _, _, _ = l, q, t, v, y, A, C, F
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	k = *(*int32)(unsafe.Add(b, _consts[29]))
	if k == 0 {
		goto d
	}
e:
	f = 0
	if f < l0 {
		goto f
	}
	h = f
g:
	e = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != h {
		goto i
	}
	E = *(*int32)(unsafe.Add(b, _consts[29]))
	if E == 0 {
		goto j
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	l = Fn1306(m, 8664252, 14)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	h = l0
	goto g
i:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i + 4
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if g != 0 {
		goto k
	}
l:
	d = 8724185
m:
	p = *(*int32)(unsafe.Add(b, _consts[29]))
	if p == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	x = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn1306(m, d, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e < l0-1 {
		goto o
	}
	m.StepsLeft = a - 1
	C = Fn1306(m, 8761975, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = e + 1
	goto h
k:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if o != 0 {
		d = g
		goto m
	}
	goto l
n:
	m.StepsLeft = a - 1
	q = Fn1306(m, 8649076, 4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn1306(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1306(m, 8649081, 5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = a - 1
	A = Fn1306(m, 8723153, 4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = a - 1
	F = Fn1306(m, 8747041, 6)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1419(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	if c == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(C+1) {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn10590(m, c, h)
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
	E = Fn4987(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = E
	m.StepsLeft = b - 1
	G = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = G
	j = l0
d:
	m.StepsLeft = b - 1
	I = Fn1417(m, c+4104, j, 2)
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
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	k = P
e:
	m.G0 = c + 4112
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b - 1
	t = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = u
	j = l0
	goto d
g:
	m.StepsLeft = b - 1
	n = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if c == e {
		goto m
	}
	m.StepsLeft = b - 1
	A = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(A+1) {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn10590(m, c, f)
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
	o = Fn10592(m, f)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = o
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 48
	g = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[33])) = 68
	g = 0
	goto f
p:
	q = c
	goto q
h:
	m.StepsLeft = b - 1
	r = Fn10592(m, h)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		s = r
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 48
	i = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[33])) = 68
	i = 0
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	m.StepsLeft = b - 1
	Fn4930(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	w = 4095
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	Fn4930(m, v)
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
func Fn1478(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn699(m, r, I)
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
	Fn672(m, L, J, 0, N, K)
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
	aH = Fn10516(m, base.F64_add(b, float64(-1416.0996898839683)))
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
	Fn671(m, G, G)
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
	ay = Fn10515(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ay
b:
	q = base.F64_mul(base.F64_add(h, base.F64_div(float64(1), h)), float64(0.5))
	goto c
i:
	az = *(*float64)(unsafe.Add(a, _consts[34]))
	ag = *(*float64)(unsafe.Add(a, _consts[35]))
	ah = base.F64_add(base.F64_mul(b, az), ag)
	ai = base.F64_sub(ah, ag)
	aA = *(*float64)(unsafe.Add(a, _consts[36]))
	aB = *(*float64)(unsafe.Add(a, _consts[37]))
	k = base.F64_add(base.F64_mul(ai, aA), base.F64_add(base.F64_mul(ai, aB), b))
	x = base.F64_mul(k, k)
	aC = *(*float64)(unsafe.Add(a, _consts[38]))
	aD = *(*float64)(unsafe.Add(a, _consts[39]))
	aE = *(*float64)(unsafe.Add(a, _consts[40]))
	aF = *(*float64)(unsafe.Add(a, _consts[41]))
	D = base.I64_reinterpret_f64(ah)
	Q = base.I32_wrap_i64(D) << 4 & 2032
	aG = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	y = base.F64_add(base.F64_mul(base.F64_mul(x, x), base.F64_add(base.F64_mul(k, aC), aD)), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(aG, k)))
	aI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[43])))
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
	ax = Fn10514(m, 0)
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
func Fn1501(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, k, w, l, x, g, y, n, o, z, A, p, q, r, s int32
	var B, C, f, e, c, D, t, h, i, j, E, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	k = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != k {
		goto c
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 4 {
		goto d
	}
	o = 1
	m.StepsLeft = a - 1
	z = Fn696(m, g, d+12, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	p = o
	q = g
	r = 9
f:
	s = 0
	m.StepsLeft = a - 1
	Fn672(m, r, p, s, s, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	c = Fn4978(m, e&56+24)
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
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(t)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&j)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(E)
	u = int32(uint32(h) >> (uint(j) % 32))
	if u != 0 {
		h = u
		i = i - j
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = C
	goto b
c:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		p = 0
		q = 0
		r = k
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
	f = n
	goto b
h:
	e = 32 - base.I32_clz(f)
	goto i
}
func Fn1502(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn696(m, g, d+12, n)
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
	Fn672(m, q, o, r, r, p)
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
	c = Fn4978(m, e&120+24)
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
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&7)+uint32(_consts[44]))))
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
	Fn671(m, k, k)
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
func Fn1503(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn696(m, g, d+12, n)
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
	Fn672(m, q, o, r, r, p)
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
	c = Fn4978(m, e&8+24)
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[44]))))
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
	Fn671(m, k, k)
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
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, g, q, r, s, i, t, e, j, u, v, f, h int32
	var w, k, x, y, z, l, A, B, n, C int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if g&65280 != 0 {
		goto c
	}
	i = g
d:
	if i&255 == 6 {
		goto e
	}
	e = c + 16
	m.StepsLeft = b - 1
	j = Fn702(m, e, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		f = e
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = e
f:
	m.StepsLeft = b - 1
	Fn4647(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if w == 4 {
		goto h
	}
	m.StepsLeft = b - 1
	x = Fn697(m, l2, c+12, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = z
j:
	m.StepsLeft = b - 1
	Fn1617(m, l0, h, l, 1, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	if f != c+16 {
		goto g
	}
	n = f
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	i = s
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = t
	goto b
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn677(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
h:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = k
	goto j
}
func Fn1688(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn696(m, d, c+12, o)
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
	Fn672(m, g, e, 0, h, f)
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
	B = Fn1870(m, c, k, p, l1)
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
	q = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b - 1
	G = Fn4551(m, q, c+16)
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
	Fn671(m, i, i)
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
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4702(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l2
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l2
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l1
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4702(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l1
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l2
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l2
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1813(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, n, d, f, f, f)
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
	Fn677(m, o, 6, p)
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
	Fn671(m, l, -1)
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
	A = Fn4533(m, e)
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
	Fn4573(m, c, C, 303, 1)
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
func Fn1814(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, n, d, f, f, f)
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
	Fn677(m, o, 6, p)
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
	Fn671(m, l, -1)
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
	A = Fn4533(m, e)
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
	D = Fn1810(m, c, C)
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
func Fn1818(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, i, w, j, k, x, l, n, o, p, y, e, z, A, B int32
	var c, f, q, C, r, s, t, D, g, u, E, d, F int32
	var G int64
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto b
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto c
	}
	l = 6
	n = k
	o = 9
	p = 1
d:
	m.StepsLeft = b - 1
	Fn672(m, o, p, 0, l, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = A
	f = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto d
	}
e:
	m.StepsLeft = b
	return
i:
	c = c + (z<<1&8 ^ 24)
	f = f - 1
	goto f
g:
	q = c + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r&65280 == 0 {
		d = c
		goto a
	}
	if r&255 == 10 {
		goto j
	}
	g = c
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	d = g
a:
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if D == 0 {
		d = t
		goto a
	}
	g = t
	goto k
}
func Fn1900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, n, h, g, o, e, p, b, i, c, j, k, l, q, u, v int32
	var r, w, s, t int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if f == 45 {
		goto d
	}
	n = 2147483647
	if f != 43 {
		h = l0
		g = n
		goto a
	}
	h = l0 + 1
	g = n
a:
	o = h - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o + 1
	p = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if p == 48 {
		o = e
		goto e
	}
	i = 0
	j = 0
	l = p
	b = i
	c = j
	k = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((k-48)&255) <= 9 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	if 10 < b {
		goto b
	}
	if b == 10 {
		goto j
	}
	if uint32(c) <= uint32(g) {
		goto c
	}
b:
	r = 0
	m.StepsLeft = a - 1
	Fn10345(m, r, 2, 8560441, r)
	d = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	if f == 45 {
		goto l
	}
	s = 2147483647
m:
	m.StepsLeft = a
	return s
d:
	h = l0 + 1
	g = -2147483648
	goto a
g:
	q = 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b+e+q))))
	i = b + q
	j = c*10 + k - 48
	l = u
	b = i
	c = j
	k = l
	goto f
h:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b + e
	goto i
c:
	if f == 45 {
		goto n
	}
	t = c
o:
	m.StepsLeft = a
	return t
j:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if base.B2i32(uint32(g) < uint32(c))|base.B2i32(50 < uint32(v)) != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = a
	return 0
l:
	s = -2147483648
	goto m
n:
	t = 0 - c
	goto o
}
func Fn1926(m *base.Module, l0 int32, l1 int32) {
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
	Fn4563(m, h)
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
	Fn4930(m, i)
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
	Fn4930(m, c)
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
	Fn4930(m, d)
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
	Fn10608(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
i:
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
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
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
l:
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
}
func Fn1985(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, j, g, A, o, B, C, c, p, d, D, k, l, h, E, q int32
	var F, G, e, r, H, I, s, J, t, u, v, w, f, i, K, x int32
	var L, N, n, O, P, Q, R int32
	var y int64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if z&2 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	B = Fn4986(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
h:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p <= 0 {
		goto i
	}
	d = p
j:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	k = int32(uint32(D&2) >> 1)
	if k != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn4986(m, 1, 48)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
l:
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = I & 2
	if e == 0 {
		goto o
	}
	if s != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	L = Fn4986(m, d, 8)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = L
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return -1
g:
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = a - 1
	g = Fn10607(m, j)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g-4))))
	o = 0
	if base.B2i32(A&3 == o)|base.B2i32(j == o) != 0 {
		goto c
	}
	base.MemoryFill(m, g, int32(0), j)
c:
	c = g
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	d = 64
	goto j
k:
	l = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(48)))
	m.StepsLeft = a - 1
	h = Fn10607(m, l)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h-4))))
	q = 0
	if base.B2i32(E&3 == q)|base.B2i32(l == q) != 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), l)
d:
	e = h
	goto l
m:
	if d <= 0 {
		goto s
	}
	r = d
t:
	m.StepsLeft = a - 1
	Fn4504(m, e, r, 0, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(e)+44)) = uint8(k)
	goto n
s:
	r = 64
	goto t
o:
	if s != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
p:
	t = 8
	u = 0
	if d == u {
		f = u
		goto e
	}
	y = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(t)
	v = base.I32_wrap_i64(y)
	if uint32(d|t) < 65536 {
		f = v
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(y)>>32)) != 0 {
		goto v
	}
	w = v
w:
	f = w
e:
	m.StepsLeft = a - 1
	i = Fn10607(m, f)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i-4))))
	x = 0
	if base.B2i32(K&3 == x)|base.B2i32(f == x) != 0 {
		goto f
	}
	base.MemoryFill(m, i, int32(0), f)
f:
	n = i
	goto q
v:
	w = -1
	goto w
r:
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn1982(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if Q&2 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
y:
	goto b
x:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto y
}
func Fn2167(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4954(m)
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
	C = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	q = Fn3207(m, p, c, d+16, f, f)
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
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = -1
	if q == e {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if j != 7 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2168(m, z, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn4647(m, d+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = k
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 16
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 39, 8718718, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	goto c
e:
	if j != 0 {
		k = e
		goto f
	}
	g = e
	goto c
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	c := m.M
	var i, f, d, g, r, s, j, h, k, C, l, t, u, D, E, v int32
	var F, n, w, G, o, x, y, H, z, I, A, a, B, b, p, q int32
	i = l1 - l0
	f = 0
	d = l2
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = f + 2
	if uint32(i) <= uint32(g) {
		goto e
	}
	t = l0 + f
	u = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	if u != 37 {
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	E = int32(*(*int8)(unsafe.Add(c, uint32(t+1))))
	v = (E - 48) & 255
	if uint32(v) <= 54 {
		goto g
	}
	n = 0
h:
	w = (D - 48) & 255
	if uint32(w) <= 54 {
		goto i
	}
	o = 0
j:
	x = n<<4 + o
	y = x - 45
	if uint32(y) <= 81 {
		goto k
	}
	z = 0
l:
	if z != 0 {
		goto m
	}
	I = 37
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(I)
	switch n {
	case 0:
		A = 48
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	default:
	}
	A = 70
n:
	a = A
a:
	*(*uint8)(unsafe.Add(c, uint32(d)+1)) = uint8(a)
	switch o {
	case 0:
		B = 48
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	default:
	}
	B = 70
C:
	b = B
b:
	*(*uint8)(unsafe.Add(c, uint32(d)+2)) = uint8(b)
	p = g
	q = d + 3
c:
	f = p + 1
	d = q
	goto d
R:
	*(*int32)(unsafe.Add(c, uint32(l3))) = h
	m.StepsLeft = e
	return
e:
	r = i - f
	if uint32(r) <= uint32(i) {
		goto S
	}
	s = 0
T:
	j = l0 + f
	h = d
	k = s
U:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if k == 0 {
		goto R
	}
	C = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(C)
	l = 1
	j = j + l
	h = h + l
	k = k - l
	goto U
S:
	s = r
	goto T
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(u)
	p = f
	q = d + 1
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(v)+uint32(_consts[47]))))
	n = F
	goto h
i:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(w)+uint32(_consts[47]))))
	o = G
	goto j
k:
	H = *(*int32)(unsafe.Add(c, uint32(y<<2)+uint32(_consts[48])))
	z = H
	goto l
m:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(x)
	p = g
	q = d + 1
	goto c
B:
	a = 69
	goto a
A:
	a = 68
	goto a
z:
	a = 67
	goto a
y:
	a = 66
	goto a
x:
	a = 65
	goto a
w:
	a = 57
	goto a
v:
	a = 56
	goto a
u:
	a = 55
	goto a
t:
	a = 54
	goto a
s:
	a = 53
	goto a
r:
	a = 52
	goto a
q:
	a = 51
	goto a
p:
	a = 50
	goto a
o:
	a = 49
	goto a
Q:
	b = 69
	goto b
P:
	b = 68
	goto b
O:
	b = 67
	goto b
N:
	b = 66
	goto b
M:
	b = 65
	goto b
L:
	b = 57
	goto b
K:
	b = 56
	goto b
J:
	b = 55
	goto b
I:
	b = 54
	goto b
H:
	b = 53
	goto b
G:
	b = 52
	goto b
F:
	b = 51
	goto b
E:
	b = 50
	goto b
D:
	b = 49
	goto b
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn2251(m, l0, o, l2)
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
	Fn2246(m, l0)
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
	y = Fn2259(m, l0, c)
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
	u = Fn2259(m, l0, c)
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
	i = Fn2252(m, l0, c, l2)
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
func Fn2345(m *base.Module, l0 int32) int32 {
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
	E = Fn2328(m, b, g)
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
func Fn2351(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, b, d, u, e, v, w, f, g, h, x, n, o int32
	var i, y, p, q, j, z, r, k, s, t int64
	if base.B2i32(l0 == 0) == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return o
b:
	if l0 < 0 {
		goto e
	}
f:
	w = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+e))) = uint8(w)
	if uint32(l2) < uint32(b) {
		goto g
	}
	f = b
h:
	k = r
	g = l - f
	h = l1 + f - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		o = e
		goto a
	}
	s = 10
	t = base.I64_div_u_s(k, s)
	x = int32(*(*uint8)(unsafe.Add(c, uint32(base.I32_wrap_i64(k-t*s))+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(x)
	n = 1
	k = t
	g = g + n
	h = h - n
	goto i
d:
	u = 48
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(u)
	o = 1
	goto a
j:
	p = l0 >> 63
	q = l0 ^ p - p
	if uint32(b) <= uint32(l2) {
		goto k
	}
	j = q
	d = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == d {
		goto m
	}
	z = base.I64_div_u_s(j, int64(10))
	j = z
	d = d + 1
	goto l
c:
	l = base.I32_wrap_i64(int64(uint64(l0) >> 63))
	i = l0
	b = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto j
	}
	y = base.I64_div_s(i, int64(10))
	i = y
	b = b + 1
	goto n
k:
	r = q
	e = b
	goto b
m:
	r = j
	e = l2
	goto b
e:
	v = 45
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(v)
	goto f
g:
	f = l2
	goto h
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, l, f, n, o, p, q, v, r, s, t, c int32
	var d, u, g int32
	if uint32(l3) <= 128 {
		t = l3
		goto b
	}
	if uint32(l3-65377) <= 62 {
		goto d
	}
	h = 1
	if l3 == 165 {
		goto e
	}
	if l3 != 8722 {
		goto f
	}
	i = 65293
g:
	m.StepsLeft = b - 1
	j = Fn2372(m, i)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(j) {
		goto h
	}
	k = j
i:
	e = k & 65535
	if e == 65535 {
		goto j
	}
	l = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	n = e & 65535
	if uint32(n) < 5828 {
		goto l
	}
	o = 193
m:
	p = 188
	q = base.I32_div_u_s(n, p)
	v = o + q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	r = e - q*p
	if uint32(r&65535) < 63 {
		goto n
	}
	s = 65
o:
	c = l
	d = s + r
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d)
	g = c
c:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
b:
	c = 1
	d = t
	goto a
d:
	t = l3 - -64
	goto b
e:
	c = h
	d = 92
	goto a
f:
	if l3 != 8254 {
		i = l3
		goto g
	}
	c = h
	d = 126
	goto a
h:
	k = -1
	goto i
j:
	g = 255
	goto c
k:
	g = 254
	goto c
l:
	o = 129
	goto m
n:
	s = 64
	goto o
}
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, c, d, e, f, k, l, n, g, h, p, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = base.I32_extend8_s(d)
	if 0 <= e {
		goto e
	}
	if uint32((e+1)&255) < 130 {
		b = 2097151
		goto a
	}
	if l2 != c {
		f = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 3145727
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		b = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		b = 2097151
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - 1
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = o
	k = i
	goto b
e:
	return d
}
func Fn2562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn2549(m, h)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[51]))))
	j = v
	goto g
}
func Fn2566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, f, g, d, u, v, l, n, o, w, c, x, y, p int32
	var h, z, q, r, A, s, B, t, C, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[30])))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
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
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	s = A + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = s + 1
	B = 46
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(t)
	i = t
a:
	m.StepsLeft = b
	return i
d:
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	g = l1 + (j-f)<<(uint(e)%32) + 6
	if l2 == f {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn2323(m, f, g)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[30]))) = c + g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	p = c + (y - x)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = p
	h = p
	goto e
j:
	m.StepsLeft = b - 1
	d = Fn2322(m, g)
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
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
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
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	q = z + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = q
	r = q
	goto g
h:
	base.MemoryCopy(m, r, l0, l1)
	goto i
}
func Fn2598(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l0-160) <= 2096991 {
		goto a
	}
	b = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&b)+uint32(_consts[54]))))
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
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	j = Fn2597(m, l2, l3, e+1)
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
						y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
						*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(z)
						A = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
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
func Fn2640(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, A, j, e, c, B, p, q, k, l, r, s, C, D, t int32
	var f, u, g, v, E, F, w, x, h, G, n, H, I, J, d, o int32
	var K, L, y, N, O, P, Q, R int32
	_ = O
	z = m.G0
	i = z - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = *(*int32)(unsafe.Add(a, _consts[56]))
	if e != c {
		goto d
	}
	w = j
	x = c
e:
	m.StepsLeft = b - 1
	h = Fn794(m, x, w, 8438180, 6, 1, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	d = I
	o = J
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4647(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if B&1 != 0 {
		goto h
	}
	t = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto i
	}
	g = u
c:
	v = g
j:
	if v == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[56]))
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	w = F
	x = E
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto k
	}
	q = p + 1
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = q - 1
	r = 0
	s = base.B2i32(l != r)
	if l == r {
		g = s
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	D = *(*int32)(unsafe.Add(a, uint32(C+k)))
	if D != c {
		q = l
		k = k + 4
		goto l
	}
	g = s
	goto c
k:
	v = 0
	goto j
b:
	m.StepsLeft = b
	return
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if K != 0 {
		goto m
	}
n:
	d = d + (H<<1&8 ^ 24)
	o = o - 1
	goto f
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if L != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	O = Fn4551(m, l0, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	goto p
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2586(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	q = Fn2593(m, e, l2, l0, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[57]))
	s = *(*int32)(unsafe.Add(b, _consts[58]))
	if s == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn5007(m)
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
	d = Fn2624(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[58]))
	if u == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4647(m, c+16)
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
	Fn4647(m, c+16)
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
	j = 8762000
l:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if d != 0 {
		goto m
	}
	k = 8762000
n:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if d != 0 {
		goto o
	}
	l = 8762000
p:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	n = Fn527(m, v, 0, 8454391, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	Fn785(m, x, n, 8438180, 6, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
k:
	j = 8702574
	goto l
m:
	k = d
	goto n
o:
	l = 8702443
	goto p
j:
	m.StepsLeft = a - 1
	Fn4647(m, l3)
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
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3128(m, h)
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
	t = Fn3135(m, h, l1, 4096, c+12)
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
	d = Fn1590(m, l1, v, i, i)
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
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[52]))) = uint8(B)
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
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn4983(m, c, 1, d, 24)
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
	e = Fn4978(m, d&-8+24)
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
func Fn2913(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, n, l, 0, p, o)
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
	z = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	d = Fn84(m, y, 8469265, z)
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
	Fn671(m, i, i)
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
	Fn10345(m, t, 2, 8523380, t)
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
	C = Fn1388(m, d)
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
	Fn1389(m, d)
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
	Fn10345(m, r, 2, 8594554, r)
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
func Fn2915(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[13]))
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
	Fn672(m, d, g, 0, f, e)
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
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn3129(m, p, 1, h, 0)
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
	Fn3053(m, p)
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
	Fn671(m, j, j)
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
	s = Fn693(m, r, q)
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
	x = *(*int32)(unsafe.Add(b, _consts[60]))
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[61]))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == A {
		goto d
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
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
func Fn2921(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn672(m, n, p, 0, l, o)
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
	F = Fn3129(m, q, s, r, c+s)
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
	Fn3058(m, q, 8481123, 2, 1, 56, 8481083, 0)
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
	Fn671(m, f, f)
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
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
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
func Fn2932(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b int32
	var e, g, f int64
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(d)
	e = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = e
	base.MemoryFill(m, int32(12711260), d, int32(260))
	*(*int32)(unsafe.Add(a, _consts[64])) = d
	*(*int64)(unsafe.Add(a, _consts[65])) = e
	*(*int64)(unsafe.Add(a, _consts[66])) = e
	base.MemoryFill(m, int32(12711528), d, int32(48))
	*(*int32)(unsafe.Add(a, _consts[67])) = d
	*(*int64)(unsafe.Add(a, _consts[68])) = e
	*(*int64)(unsafe.Add(a, _consts[69])) = e
	g = -1
	*(*int64)(unsafe.Add(a, _consts[70])) = g
	*(*int32)(unsafe.Add(a, _consts[71])) = -1
	*(*int64)(unsafe.Add(a, _consts[72])) = g
	m.StepsLeft = c - 1
	Fn4504(m, 12711204, 1, 1142, d)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	f = 0
	*(*int64)(unsafe.Add(a, _consts[74])) = f
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int64)(unsafe.Add(a, _consts[76])) = f
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int64)(unsafe.Add(a, _consts[78])) = f
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int64)(unsafe.Add(a, _consts[81])) = f
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	m.StepsLeft = c
	return b
}
func Fn2940(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, f, w, j, k, x, y, l, n, o, p int32
	var z, A, g, q, r, B, C, d, e, D, s, E int32
	_ = B
	t = m.G0
	c = t - 48
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	x = Fn696(m, f, c+44, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	l = k
	n = f
	o = 9
f:
	p = 0
	m.StepsLeft = b - 1
	Fn672(m, o, l, p, p, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = base.I32_rotr(g, int32(24))&q | base.I32_rotr(g&q, int32(8))
	r = 40
	m.StepsLeft = b - 1
	B = Fn10472(m, 1, c+r, c, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(E)
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = A
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	g = j
	goto b
h:
	base.MemoryCopy(m, s, c, d)
	goto i
}
func Fn2998(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn693(m, s, r)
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
	Fn2994(m, n, o, l)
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
	Fn672(m, j, h, 0, i, g)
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
	Fn671(m, p, 2)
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
	I = Fn10596(m, f+y)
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
	w = Fn689(m, e, v)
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
func Fn3019(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = 12624336
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 12628432 <= uint32(e) {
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
	Fn670(m)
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
	n = Fn4505(m)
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
	Fn724(m, c, 8396400, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn723(m, c, 8467813, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn727(m, c, 8519015, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn721(m, c, 8449178, 7, w)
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
	B = Fn4544(m, y, z, A, c)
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
	Fn721(m, c, 8396400, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4930(m, c)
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
	Fn10608(m, h-24)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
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
	v = Fn10426(m, k)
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
	w = Fn10452(m, l+n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 12726168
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
	y = Fn10589(m, d+4, x+n)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		i = d
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	m.StepsLeft = b - 1
	Fn10608(m, d)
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
	Fn4930(m, f)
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
	t = Fn10545(m, j)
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
	s = 29503468
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = 52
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
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn3127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, g, d, j, k, l, n, o, e, p, q, f, r, h, s int32
	var t int32
	m.StepsLeft = b - 1
	c = Fn4990(m, l1&-8+24)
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
	d = Fn3126(m, l0, g, l1)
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
	e = Fn4983(m, c, 1, d, 24)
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
	Fn4930(m, c)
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
	f = Fn4978(m, d&2147483640+24)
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
func Fn3225(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, j, f, d, g, k, l, n, e, o, p, q, r, s, t, b int32
	var i, u int32
	_, _ = l, q
	h = *(*int32)(unsafe.Add(a, _consts[83]))
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(f-16) <= uint32(l0) {
		goto c
	}
	d = f
d:
	if d == 16384 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o-e != d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[89])) = p
	q = 12717312
	r = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = r - 1
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[84])) = l0 + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[87])) = u
	m.StepsLeft = c
	return i
c:
	d = (l0 + f + 15) & (0 - f)
	goto d
a:
	m.StepsLeft = c - 1
	s = Fn4978(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	b = s
	goto b
e:
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, _consts[86])) = k
	l = 12717320
	n = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = n - 1
	b = g
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn3267(m *base.Module, l0 int32) int32 {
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
	d = Fn4765(m, c+16)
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
	w = Fn4767(m, v, c+28, c+24, 0)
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
	Fn4472(m, 8624310, c)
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
	Fn4930(m, d)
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
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3283(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, e, c, v, w, h, x, y, i, g, j, z, k, d, l, n int32
	var o, p, q, r, s, t, u, A int32
	var B int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if v&1 == 0 {
		goto b
	}
c:
	h = f << 4
	x = *(*int32)(unsafe.Add(a, uint32(e)+44))
	y = *(*int32)(unsafe.Add(a, uint32(e)+60))
	i = x + y
	if c == i {
		goto d
	}
	d = l0 + h
	l = 0
	n = c - f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + (i-c)<<4
	p = 40
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = r
	s = 32
	B = *(*int64)(unsafe.Add(a, uint32(d+s)))
	*(*int64)(unsafe.Add(a, uint32(o+s))) = B
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	t = l | r
	u = n + 1
	if u != 0 {
		d = d - 16
		l = t
		n = u
		goto e
	}
	if t&65280 == 0 {
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A | 524288
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + c*28
	goto c
d:
	g = l0 + h + 41
	j = c - f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if z != 0 {
		goto f
	}
	k = j + 1
	if k != 0 {
		g = g - 16
		j = k
		goto g
	}
	goto a
	goto a
}
func Fn3298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3297(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3297(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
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
	v = Fn3297(m, l0, l1, d, c)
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
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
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
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3303(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3303(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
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
	v = Fn3303(m, l0, l1, d, c)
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
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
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
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3309(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn3308(m, l0, l1, d, c)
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
func Fn3310(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn3308(m, l0, l1, d, c)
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
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 12715888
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
	t = Fn4708(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3293(m, l0, p)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 12715888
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
	t = Fn4708(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t ^ 1
c:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3293(m, l0, p)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3520(m, g, k, l1, l0)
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
	Fn4646(m, I)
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
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[92])))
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
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3552(m, e, f, d+12)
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
	Fn4630(m, o)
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
	Fn4646(m, c)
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
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 12715888
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	c = l3
g:
	m.StepsLeft = b - 1
	d = Fn4702(m, e, c)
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
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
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
	B = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if B != 1 {
		l = j
		goto c
	}
	n = j
k:
	m.StepsLeft = b - 1
	D = Fn3293(m, l0, n)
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
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 12715888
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4668(m, d)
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
	Fn4646(m, w)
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
	Fn4560(m, k, j)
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
	Fn4930(m, c)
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
	Fn4646(m, L)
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
	k = 12716056
	goto j
i:
	m.StepsLeft = b - 1
	B = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, h, i, j, e, t, u, v, f, w, c, k, l int32
	var x, y, z, A, B, n, C, D, g, E, o, F, p, G, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 8 {
	case 0:
		j = d
		goto c
	default:
	case 2:
		goto f
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, G)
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
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l, k, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	f = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	c = f
	k = f
	goto e
h:
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
c:
	e = l0 + q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = u
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if i != 8 {
		goto h
	}
	j = h + 8
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn3783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3782(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3803(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3884(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3917(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3289(m, l0+4, o, e+12, p+q)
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
	d = Fn4954(m)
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
	Fn4464(m, 8, 8567094, k)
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
	Fn4646(m, v)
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
func Fn3929(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4426(m, c, E, f)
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
	Fn4470(m, 0, 8622442, e)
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
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3263(m, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 12715888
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
	E = Fn4660(m, f, 1)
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
	A = Fn4653(m, k+16, z, g, g, g, g, g)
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
func Fn3977(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3289(m, j, r, d+12, s+t)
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
	B = Fn3978(m, l0, l1, f, c)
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
func Fn3984(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3289(m, l0+4, p, e+12, q+r)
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
	Fn4646(m, w)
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
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4000(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4646(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[13]))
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if H != 1 {
		r = p
		goto d
	}
	s = p
j:
	m.StepsLeft = b - 1
	J = Fn3293(m, l0, s)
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
	j = Fn4575(m, 12620148, w)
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn4055(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3264(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
a:
	d = 0
d:
	H = *(*int32)(unsafe.Add(b, _consts[13]))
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
	K = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	if K != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = a - 1
	N = Fn3293(m, l0, y)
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
	L = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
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
func Fn4062(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g&65280 != 0 {
		goto d
	}
e:
	if g&255 != 11 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = Fn3201(m, b, q)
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
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4646(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	A = Fn403(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = C + 28
		goto f
	}
b:
	m.StepsLeft = c
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto h
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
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
	Fn4646(m, x)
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
	n = Fn4101(m, l0, l1)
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
func Fn4191(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4190(m, d, f, l0)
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
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[13]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3293(m, l0, o)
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
	s = Fn4189(m, r, f, l0)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn4192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, r, f, g, s, h, t, i, u, v, w, d, x, y int32
	var j, z, k, l, A, n, B, o, p, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4190(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	if x != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if A != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	C = Fn3293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	v = Fn4189(m, u, e, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if B == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4193(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4190(m, d, f, l0)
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
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[13]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3293(m, l0, o)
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
	s = Fn4189(m, r, f, l0)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4190(m, d, f, l0)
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
	Fn4646(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if E != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	G = Fn3293(m, l0, o)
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
	t = Fn4189(m, s, f, l0)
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn4198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, c, s, f, g, t, h, u, i, v, w, x, d, y int32
	var z, j, A, k, l, B, n, C, o, p, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4190(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if B != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	D = Fn3293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
b:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	w = Fn4189(m, v, e, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if C == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 12715888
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
	u = Fn4708(m, f, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	w = *(*int32)(unsafe.Add(a, _consts[13]))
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if z != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	B = Fn3293(m, l0, p)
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 12715888
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 12715888
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 12715888
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 12715888
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn4721(m, l1)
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
	q = Fn4353(m, l0, l3)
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
	Fn4719(m, l1)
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
	u = Fn3237(m, l0, l1, int32(uint32(t)>>31))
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
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn4647(m, l1)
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
func Fn4404(m *base.Module, l0 int32, l1 int32) {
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
	Fn4390(m)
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
	H = *(*int32)(unsafe.Add(a, _consts[93]))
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
	Fn4393(m, f, l0, l1)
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
	ae = Fn10583(m, i+16, l1+16, E)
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
	Z = Fn4485(m, l1)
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
	Fn4464(m, 8, 8605631, e)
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
	I = 12716208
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
	O = Fn4503(m, c+88, l1)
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
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, d, o, g, h, i, p, j, q, k, r int32
	var e, l int64
	n = m.G0
	c = n - 32
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l1)
	if uint64(e) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4466(m, j, 8688021, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(e)
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn4466(m, k, 8688021, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = e + base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(l) {
		goto c
	}
	f = base.I32_wrap_i64(l)
	m.StepsLeft = b - 1
	d = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if l1 != 0 {
		goto d
	}
e:
	h = l1 + g
	if l3 != 0 {
		goto f
	}
g:
	i = h + l3
	if l5 != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l5))) = uint8(p)
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, g, l0, l1)
	goto e
f:
	base.MemoryCopy(m, h, l2, l3)
	goto g
h:
	base.MemoryCopy(m, i, l4, l5)
	goto i
}
func Fn4518(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn4978(m, g)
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
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4519(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn4928(m, g)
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
	u = Fn4990(m, g)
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
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var g, h, c, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[94]))
	h = *(*int32)(unsafe.Add(b, _consts[95]))
	c = h
	d = g * 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			i = *(*int32)(unsafe.Add(b, uint32(c)))
			if i != l0 {
			} else {
				e = c + 4
				j = *(*int32)(unsafe.Add(b, uint32(e)))
				if j != l1 {
				} else {
					*(*int32)(unsafe.Add(b, uint32(e))) = l2
				}
			}
			f = 12
			c = c + f
			d = d - f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn4572(m *base.Module, l0 int32) int32 {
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
	c = Fn4508(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4514(m, c)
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
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, l, f, n, o, g, p, q, r, s, h, t, u int32
	var v, w, x, i, c int32
	j = m.G0
	d = j - 16
	m.G0 = d
	e = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k - 3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4, 6:
		c = e
		goto a
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, 19)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	c = 0 - (base.B2i32(v == -1) | base.B2i32(x != 0))
	goto a
c:
	c = 0
	goto a
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 58 <= n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	g = Fn4653(m, f+16, o, l1, l1, 1, 0, d+15)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if q != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8589459, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		c = e
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = e
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn4685(m, c)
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
	G = Fn4685(m, g)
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
func Fn4729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, n, c, o int32
	var p, q, f, r, x, y, z, A, B int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[96]))))
	if k == s {
		d = d + 1
		goto a
	}
	l = e&-8 + 24
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn4978(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	n = 22
	c = v
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	o = 16
	p = c + o
	q = d - o
	if q != 0 {
		goto h
	}
i:
	f = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(r) < uint32(i) {
		goto k
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	t = Fn4928(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 150
		c = t
		goto g
	}
f:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, p, h, q)
	goto i
k:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto j
c:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
	goto d
}
func Fn4754(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4752(m, l0, o)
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
		i = 8577859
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
	A = *(*int32)(unsafe.Add(b, _consts[97]))
	B = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(b, uint32(h))) = B
	m.StepsLeft = a - 1
	C = Fn527(m, A, 0, 8577780, h)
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
	x = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	y = Fn506(m, x, i, s)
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
	i = 8577859
	goto a
j:
	switch l0 {
	case 0:
	case 1:
		i = 8571424
		goto a
	default:
		d = f
		goto b
	case 3:
		goto e
	}
	i = 8389381
	goto a
}
func Fn4763(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[96]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[96]))))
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
	f = Fn10596(m, J)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[96]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[96]))))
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
	O = *(*int32)(unsafe.Add(a, _consts[12]))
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
	g = Fn4978(m, f&-8+24)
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
func Fn4796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, e, u, v, w, l, x, P, Q, R, f, n, y, S int32
	var z, T, U, V, i, A, B, W, C, X, D, g, Y, E, o, p int32
	var Z, F, aa, ab, q, G, j, ac, ad, H, h, r, s, ae, I, af int32
	var ag, t, J, ah, ai, K, aj, ak, L, al, k, c int32
	d = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N != 64 {
		c = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if O == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553276, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	c = 1
	goto a
e:
	k = 6
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+260))
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if u == l {
		goto i
	}
	f = u
	n = v
j:
	y = *(*int32)(unsafe.Add(a, uint32(n)+264))
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if S == f {
		goto k
	}
	i = f
	A = n
l:
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if W != i {
		goto m
	}
	C = 16
	m.StepsLeft = b - 1
	X = Fn4695(m, e+C, i, B+C, i)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto n
	}
	D = 3
o:
	g = D
d:
	m.StepsLeft = b - 1
	Fn4877(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	switch g - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		c = d
		goto a
	default:
	}
	m.StepsLeft = b - 1
	K = Fn4794(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ak&64 != 0 {
		goto r
	}
	L = 262
s:
	k = L
	goto b
i:
	x = 16
	m.StepsLeft = b - 1
	P = Fn4695(m, e+x, l, w+x, l)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[12]))
		R = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = R
		n = Q
		goto j
	}
	g = 1
	goto d
k:
	z = 16
	m.StepsLeft = b - 1
	T = Fn4695(m, e+z, f, y+z, f)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		U = *(*int32)(unsafe.Add(a, _consts[12]))
		V = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = V
		A = U
		goto l
	}
	g = 2
	goto d
m:
	g = 0
	goto d
n:
	D = 0
	goto o
c:
	m.StepsLeft = b
	return 0
q:
	H = *(*int32)(unsafe.Add(a, _consts[99]))
	if H == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if h == 0 {
		c = d
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s == r {
		t = r
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ae&64 != 0 {
		t = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	if I == 0 {
		goto t
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	t = base.B2i32(ag&2 == 0)
f:
	J = t
u:
	if J == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
	k = 262
	goto b
p:
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	if E == 0 {
		c = d
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == o {
		q = o
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if Z&64 != 0 {
		q = o
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[99]))
	if F == 0 {
		goto v
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	q = base.B2i32(ab&2 == 0)
g:
	G = q
w:
	if G == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	k = 262
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = base.B2i32(aa != 0)
	goto w
t:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	J = base.B2i32(af != 0)
	goto u
r:
	L = 6
	goto s
}
func Fn4819(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[100]))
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
	q = Fn4486(m, l0+16, C)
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
	*(*int32)(unsafe.Add(a, _consts[100])) = A
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	H = Fn4979(m, G, A<<2)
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
func Fn4939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, f, k, l, t, g, n, o, p, d, h, u, q int32
	var v, r, s, w, x, y, z, A, B, C int32
	i = 8
	if uint32(l1) <= uint32(i) {
		goto b
	}
	c = l1
c:
	if uint32(l1) <= 3072 {
		goto d
	}
	if uint32(l1) <= 2093056 {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn4942(m, l0, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
b:
	c = i
	goto c
f:
	m.StepsLeft = a - 1
	Fn4927(m, 8580814)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c - 1
	if uint32(l1) <= 64 {
		goto g
	}
	j = base.I32_clz(e)
	f = int32(uint32(e)>>(uint(29-j)%32)) - j<<2 + 104
h:
	k = f << 2
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[101])))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = l + t
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(g) < uint32(n) {
		goto i
	}
	o = g
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = o
	p = l0 + k + 20
	d = *(*int32)(unsafe.Add(b, uint32(p)))
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	w = Fn4940(m, l0, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
g:
	f = int32(uint32(e) >> 3)
	goto h
i:
	o = n
	goto j
k:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(p))) = h
	m.StepsLeft = a
	return d
l:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = d + l - 4
	v = *(*int32)(unsafe.Add(b, uint32(q)))
	r = u ^ (v ^ q)
	s = 16711935
	if h != base.I32_rotr(r&s, int32(8))|base.I32_rotr(r, int32(24))&s {
		goto f
	}
	goto m
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	y = Fn4941(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return y
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	h = g + f
	if h < 149 {
		c = e
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[102]))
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
	r = Fn5051(m, l0, l1, l3, 0)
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
	A = Fn5051(m, l0, c, l3, 1)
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
	C = *(*int32)(unsafe.Add(b, _consts[103]))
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
	y = Fn5052(m, l0, o, c, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = y
	goto j
}
func Fn5056(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, j, h, n, o, k, p, q, c, r, i, s, e, t, f int32
	var u int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d <= l {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	c = m.T0[q].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
		g = 0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c))) = 3
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(s+i<<2))) = c
		m.StepsLeft = b
		return c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = b - 1
	Fn5484(m, e, e, e, 14, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	if d <= 0 {
		goto f
	}
	if 536870911 < uint32(d) {
		goto e
	}
	j = 1
	h = int32(uint32(d+j)>>(uint(j)%32)) + d
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	k = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, h<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	goto c
f:
	h = 4
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn5066(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, t, d, k, u, v, w, x, y, e, l, n int32
	var z, A, o, p, B, C, q, r, D, E, F, f, s, G, H, I int32
	var J int32
	g = 0
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 5 {
		f = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto k
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = F
c:
	if f != 136 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	c = g
	i = h
	j = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if d != 0 {
		goto m
	}
	e = i
n:
	l = j + 1
	if l < e {
		c = c + 4
		i = e
		j = l
		goto l
	}
	goto h
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = y
	goto n
o:
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 5 {
		f = q
		goto c
	}
	goto d
	goto d
}
func Fn5157(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = Fn5158(m, l0, f)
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
	aa = Fn5158(m, l0, g)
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
	Y = Fn5158(m, l0, d)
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
	ab = Fn5158(m, l0, e)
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
	ad = *(*int32)(unsafe.Add(a, _consts[103]))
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
	aj = Fn5160(m, h, U)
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
	ah = Fn5021(m, h, U)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	u = ah
	goto F
}
func Fn5158(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5214(m *base.Module, l0 int32) {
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
func Fn5228(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, r, s, t, u, c, e, v, i, w, f, x int32
	var g, y, j, k, l, n, z, A, B, C, D int32
	_ = s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if o&8 != 0 {
		goto e
	}
	h = 10000000
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if p&64 != 0 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 1 < q-r {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = u
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = v - 45
	if i != 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if w != 62 {
		goto d
	}
	f = 2
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + e
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + f
	j = 8762000
	k = 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if n == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, A, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	m.StepsLeft = b
	return
e:
	h = 1000000000
	goto f
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	g = Fn5226(m, l0, 10451260, 1, 0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	j = g
	k = g
	goto i
g:
	if i != 17 {
		goto d
	}
	f = 1
	goto h
}
func Fn5264(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[102]))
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
	T = *(*int32)(unsafe.Add(a, _consts[103]))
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
	i = Fn5123(m, 6000)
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
		p = k + 10451296
		goto e
	}
	if l&385 != 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	if A == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, _consts[106]))
	if B <= 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	h = 0
	n = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, _consts[105]))
	f = *(*int32)(unsafe.Add(a, uint32(D+h)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn5028(m, C, E)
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
	I = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn5126(m, q)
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
	Fn5245(m, r)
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
	Fn5126(m, t)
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
	R = Fn5123(m, 6000)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = R
	goto v
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(e) {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5258(m, l1, 0)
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
	k = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(k) {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn5260(m, l0, k, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[103]))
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
	r = Fn5260(m, l0, q, c+16)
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
func Fn5406(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5406(m, l0, d, l2)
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
	I = Fn5137(m, l0, e)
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
	G = Fn5137(m, l0, e)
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
	w = Fn5112(m, v, k)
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
	z = Fn5112(m, y, k)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		g = z
		goto f
	}
c:
	m.StepsLeft = a - 1
	L = Fn5176(m, k)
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
	P = Fn5137(m, l0, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5419(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[102]))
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
	A = Fn5022(m, l1)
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
	Fn5395(m, c)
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
	i = Fn10596(m, g)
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
	y = Fn5021(m, g, h)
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
	w = Fn5021(m, g, h-1)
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
	o = Fn5112(m, n, d)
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
	r = Fn5112(m, q, d)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		f = r
		goto e
	}
b:
	m.StepsLeft = b - 1
	D = Fn5176(m, d)
	a = m.M
	b = m.StepsLeft
	f = D
e:
	if f != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	if F == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[109]))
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
func Fn5435(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5434(m, l0)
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
	y = Fn5423(m, l1, x)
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
func Fn5455(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, N, u, d, O, k, v, l, n, w, P, x, f, Q, g int32
	var y, o, p, z, R, A, h, B, S, C, T, U, V, W, X, c int32
	var D, q, r, E, Y, F, i, G, s, t, H, Z, I, j, aa, ab int32
	var J, K, ac, ad int32
	if l0 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L != 1 {
		goto a
	}
	e = l0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if N != 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+44))
	if u == 0 {
		goto c
	}
	d = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if O == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	v = 8569230
	if k == v {
		goto m
	}
	if k == 0 {
		goto n
	}
	l = k
	n = v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if w != P {
		goto p
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto o
	}
	f = 1
d:
	if f == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+36))
	g = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if g == 8568525 {
		goto i
	}
	y = 8568525
	if g == y {
		goto q
	}
	if g == 0 {
		goto r
	}
	o = g
	p = y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if z != R {
		goto t
	}
	A = 1
	if z != 0 {
		o = o + A
		p = p + A
		goto s
	}
	h = 1
e:
	if h != 0 {
		goto i
	}
h:
	B = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if B != 0 {
		d = B
		goto l
	}
c:
	J = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if J != 0 {
		e = J
		goto k
	}
a:
	m.StepsLeft = a
	return -1
j:
	ac = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = a
	return K
u:
	S = *(*int32)(unsafe.Add(b, uint32(d)+4))
	C = S - 2
	if C != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	T = Fn5441(m, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = T
w:
	if c == 0 {
		goto a
	}
	D = 8532755
	if c == D {
		goto x
	}
	if c == 0 {
		goto y
	}
	q = c
	r = D
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if E != Y {
		goto A
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto z
	}
	i = 1
f:
	if i != 0 {
		goto B
	}
	G = 8419624
	if c == G {
		goto C
	}
	if c == 0 {
		goto D
	}
	s = c
	t = G
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if H != Z {
		goto F
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto E
	}
	j = 1
g:
	if j != 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto c
i:
	goto u
m:
	f = 1
	goto d
n:
	f = 0
	goto d
p:
	f = 0
	goto d
q:
	h = 1
	goto e
r:
	h = 0
	goto e
t:
	h = 0
	goto e
H:
	V = *(*int32)(unsafe.Add(b, uint32(d)+48))
	m.StepsLeft = a - 1
	W = Fn5022(m, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = W
	goto w
v:
	if C == 14 {
		goto H
	}
	goto a
b:
	m.StepsLeft = a
	return 0
x:
	i = 1
	goto f
y:
	i = 0
	goto f
A:
	i = 0
	goto f
B:
	K = 1
	goto j
C:
	j = 1
	goto g
D:
	j = 0
	goto g
F:
	j = 0
	goto g
G:
	K = 0
	goto j
}
func Fn5523(m *base.Module, l0 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[103]))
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
	H = *(*int32)(unsafe.Add(a, _consts[103]))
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
	F = *(*int32)(unsafe.Add(a, _consts[103]))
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
	B = *(*int32)(unsafe.Add(a, _consts[103]))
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
	x = *(*int32)(unsafe.Add(a, _consts[103]))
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
	z = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn5525(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn5523(m, l1)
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
	Fn5484(m, p, 0, q, 12, d+136)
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
	Fn5484(m, x, 0, y, 12, e+136)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5609(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6010(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5486(m, l1+136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5546(m, l0, l1)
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
	Fn5607(m, c)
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
	J = *(*int32)(unsafe.Add(b, _consts[103]))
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
	*(*int32)(unsafe.Add(b, uint32(e))) = 8466237
	m.StepsLeft = a - 1
	Fn5521(m, c, 23, 8736387, e)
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
	G = *(*int32)(unsafe.Add(b, _consts[103]))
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
	Fn5523(m, l)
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
	Fn5526(m, n, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
h:
	m.StepsLeft = a - 1
	Fn5522(m, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5630(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, j, f, w, o, k, x, y, h, z, g, A, l, B, i, p int32
	var q, C, e, D, E, F, r, s, t, u, G, n, v, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = l1
d:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch A - 9 {
	case 0, 9:
		c = b
		goto a
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if l != 0 {
		goto e
	}
	q = g
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	e = C
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e == E {
		c = b
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F != e {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if s == 0 {
		e = r
		goto g
	}
	t = e
	u = s
i:
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if G == 9 {
		c = b
		goto a
	}
	n = u
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if v != 0 {
		n = v
		goto j
	}
	c = n
a:
	m.StepsLeft = d
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		c = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = w - 2
	if o != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = y
b:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	g = h
	goto d
k:
	if o != 16 {
		h = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x != 18 {
		h = k
		goto b
	}
	c = b
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B == 14 {
		goto l
	}
	i = g
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if p != 0 {
		t = i
		u = p
		goto i
	}
	q = i
	goto f
l:
	i = l
	goto m
h:
	m.StepsLeft = d
	return e
}
func Fn5663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, f, r, s, t, u, v, g int32
	var w, x, h, y, z, A, B, i, C, D, E, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn5454(m, l1, l2, 8562028, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	y = Fn5454(m, l1, l2, 0, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto h
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = E
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, o, e, p, 11, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	s = Fn5454(m, l1, l2, 8562060, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		d = h
		goto b
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, v, g, w, 11, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, B, i, C, 11, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5668(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, g, v, h, d, i, w, j, c, k, l, x, y, n, z int32
	var o, A, B, C, p, D, q, e, r, E, F, G, s, H, I, t int32
	var J, K, L, N int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if p != 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn5669(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5402(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	d = h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5670(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto n
	}
	goto i
j:
	c = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if n != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if o != 0 {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto o
	}
	goto k
p:
	x = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn5402(m, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn5668(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto u
l:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if 0 < D {
		goto v
	}
	t = p
w:
	J = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
v:
	q = 0
	e = q
	r = q
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(b, uint32(E+e)))
	m.StepsLeft = a - 1
	Fn5671(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = r + 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if s < H {
		e = e + 4
		r = s
		goto x
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	t = I
	goto w
}
func Fn5722(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[102]))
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
	x = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn5484(m, p, q, B, 19, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Fn5484(m, k, l, v, 19, 0)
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
func Fn5736(m *base.Module, l0 int32) int32 {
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
	A = 8610482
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
	I = 8537581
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
	L = 8679737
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
	c = Fn5470(m, l0, 8393859)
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
	P = Fn5168(m, c, 8648528)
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
	ai = *(*int32)(unsafe.Add(b, _consts[103]))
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
	d = Fn5470(m, j, 8393859)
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
	R = Fn5168(m, d, 8648528)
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
	E = 8679737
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
func Fn5800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, p, i, j, k, q, r, l, s, n, t, o, u, v, c int32
	var w, x, y, f, g, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	m.StepsLeft = b - 1
	c = Fn5724(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	if c == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x == 0 {
		goto j
	}
k:
	if c != 0 {
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	f = 8
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = g
	d = 0
b:
	m.StepsLeft = b
	return d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if h != 0 {
		goto m
	}
n:
	i = 124
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if k == j {
		f = i
		g = j
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if q == 0 {
		goto o
	}
p:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l
	f = i
	g = l
	goto d
m:
	m.StepsLeft = b - 1
	Fn5668(m, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn5725(m, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto p
f:
	m.StepsLeft = b - 1
	Fn5668(m, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if u == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto i
q:
	m.StepsLeft = b - 1
	Fn5725(m, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto r
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if y == 0 {
		goto c
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2971
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto c
}
func Fn5834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, g, r, h, s, d, t, u, v, w, i int32
	var x, j, y, e, z, A, l, B int32
	var k int64
	n = *(*int32)(unsafe.Add(a, _consts[102]))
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
	q = *(*int32)(unsafe.Add(a, _consts[102]))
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
	w = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn5484(m, f, f, f, 16, f)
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
	Fn5484(m, h, h, h, 16, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn5484(m, d, d, d, 16, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Fn5484(m, j, j, j, 16, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	m.StepsLeft = b - 1
	Fn5484(m, e, e, e, 16, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5816(m, c)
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
func Fn5866(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn5867(m, u, i, v)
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
	U = Fn5983(m, 45)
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
	Fn5868(m, l1, l0, x, 8548588, y, z, 1, 8487908)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn5866(m, c, l1)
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
	q = Fn5983(m, 45)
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
	C = Fn5025(m, f, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	F = Fn5119(m, E)
	a = m.M
	b = m.StepsLeft
	if F < 2 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if f != 0 {
		goto q
	}
	l = 8708092
r:
	m.StepsLeft = b - 1
	n = Fn5112(m, G, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		g = 0
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = Fn5112(m, I, e)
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
	Fn5868(m, l1, l0, o, 8478360, K, L, 14, o)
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
	k = Fn5112(m, D, e)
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
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, r, h, c, i, s, j, t, u, v, w, k, x, y int32
	var z, l, A, B, f, n, g, e, C, o, D, E, F, G int32
	_ = q
	p = m.G0
	d = p - 32
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	m.StepsLeft = a - 1
	q = Fn5831(m, d+28, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l7 == 0 {
		goto e
	}
	i = l7
f:
	s = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if l5 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn5036(m, t, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn5036(m, v, 8388869)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l4 == 0 {
		l = k
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn5036(m, k, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = y
h:
	n = f
	g = f
i:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d+16))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn5839(m, l0, l2, 3004, 2, e, e, e, 8754738, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if o != 0 {
		goto j
	}
k:
	if g != 0 {
		goto l
	}
d:
	m.G0 = d + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	switch l6 - 1 {
	case 0, 3:
		h = 8487532
		goto m
	case 1:
		goto n
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	default:
	}
	switch l6 - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
o:
	h = 8414850
m:
	c = h
a:
	i = c
	goto f
E:
	c = 8488396
	goto a
D:
	c = 8567403
	goto a
n:
	c = 8687351
	goto a
A:
	c = 8412006
	goto a
z:
	c = 8411982
	goto a
y:
	c = 8412033
	goto a
B:
	c = 8556792
	goto a
s:
	c = 8691244
	goto a
r:
	c = 8692077
	goto a
q:
	c = 8692054
	goto a
x:
	c = 8491537
	goto a
v:
	c = 8487219
	goto a
w:
	c = 8487196
	goto a
u:
	c = 8491558
	goto a
C:
	c = 8541725
	goto a
t:
	c = 8491517
	goto a
p:
	c = 8487246
	goto a
c:
	m.StepsLeft = a - 1
	A = Fn5036(m, l, 8695286)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = A
	goto h
g:
	j = 0
	if l4 != 0 {
		n = l4
		g = j
		goto i
	}
	l = j
	goto c
j:
	D = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	goto k
l:
	F = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, r, c, i, j, k, l, n, s, t, u, v, w, x int32
	var f, y, z, o, e, A, B, C, d, D, p int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	n = 3
	m.StepsLeft = b - 1
	s = Fn5888(m, c, n, l1, l2, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn5036(m, u, 8697718)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5036(m, w, 8756649)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z - 1 {
	case 0:
		goto h
	case 1:
		o = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if D != 0 {
		goto a
	}
	p = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, o, e, e, f, 8489409, e, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto i
h:
	o = 3069
	goto d
j:
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, r, c, i, j, k, l, n, s, t, u, v, w, x int32
	var f, y, z, o, e, A, B, C, d, D, p int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	n = 3
	m.StepsLeft = b - 1
	s = Fn5888(m, c, n, l1, l2, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn5036(m, u, 8697718)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5036(m, w, 8756649)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z - 1 {
	case 0:
		goto h
	case 1:
		o = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if D != 0 {
		goto a
	}
	p = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, o, e, e, f, 8489409, e, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto i
h:
	o = 3069
	goto d
j:
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, p, q, c, i, j, k, l, r, s, t, u, v, w, f int32
	var x, y, n, e, z, A, B, d, C, o int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	r = Fn5888(m, c, 4, l1, l2, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn5036(m, t, 8697718)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5036(m, v, 8756649)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y - 1 {
	case 0:
		goto h
	case 1:
		n = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if C != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5823(m, c, 2, n, e, e, f, 8489409, e, e, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto i
h:
	n = 3069
	goto d
j:
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[102]))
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
	p = Fn5861(m, o+48, 10, c)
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
	z = Fn5861(m, y+20, 10, c)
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
	Fn5484(m, C, D, E, 16, 0)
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
	Fn5484(m, i, j, k, 16, 0)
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
	Fn5484(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn6020(m *base.Module, l0 int32) int32 {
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
	j = Fn5287(m, f, 250)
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
	Fn6014(m, l0, F)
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
		q = 8536861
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
	q = 8561202
p:
	a = q
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 8746652
	*(*int32)(unsafe.Add(b, uint32(h))) = a
	if B != 0 {
		goto bs
	}
	r = 1
bt:
	i = 0
	m.StepsLeft = c - 1
	Fn6015(m, l0, r, 114, 3, 8746652, i, i, i, 8735623, h)
	b = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = -1
	goto b
br:
	a = 8509094
	goto a
bq:
	a = 8395357
	goto a
bp:
	a = 8541695
	goto a
bo:
	a = 8541710
	goto a
bn:
	a = 8513568
	goto a
bm:
	a = 8587074
	goto a
bl:
	a = 8582616
	goto a
bk:
	a = 8423195
	goto a
bj:
	a = 8466188
	goto a
bi:
	a = 8510071
	goto a
bh:
	a = 8404284
	goto a
bg:
	a = 8466202
	goto a
bf:
	a = 8466161
	goto a
be:
	a = 8465729
	goto a
bd:
	a = 8390632
	goto a
bc:
	a = 8514525
	goto a
bb:
	a = 8404418
	goto a
ba:
	a = 8435876
	goto a
a9:
	a = 8514844
	goto a
a8:
	a = 8506699
	goto a
a7:
	a = 8560064
	goto a
a6:
	a = 8549817
	goto a
a5:
	a = 8578995
	goto a
a4:
	a = 8435398
	goto a
a3:
	a = 8491011
	goto a
a2:
	a = 8580056
	goto a
a1:
	a = 8389756
	goto a
a0:
	a = 8392452
	goto a
aZ:
	a = 8581155
	goto a
aY:
	a = 8568055
	goto a
aX:
	a = 8569219
	goto a
aW:
	a = 8558029
	goto a
aV:
	a = 8465648
	goto a
aU:
	a = 8392282
	goto a
aT:
	a = 8568079
	goto a
aS:
	a = 8506626
	goto a
aR:
	a = 8523187
	goto a
aQ:
	a = 8518534
	goto a
aP:
	a = 8444569
	goto a
aO:
	a = 8450232
	goto a
aN:
	a = 8392578
	goto a
aM:
	a = 8465629
	goto a
aL:
	a = 8510521
	goto a
aK:
	a = 8435376
	goto a
aJ:
	a = 8560187
	goto a
aI:
	a = 8435474
	goto a
aH:
	a = 8431040
	goto a
aG:
	a = 8465987
	goto a
aF:
	a = 8596379
	goto a
aE:
	a = 8448591
	goto a
aD:
	a = 8593569
	goto a
aC:
	a = 8391779
	goto a
aB:
	a = 8561251
	goto a
aA:
	a = 8462345
	goto a
az:
	a = 8557857
	goto a
ay:
	a = 8594437
	goto a
ax:
	a = 8466413
	goto a
s:
	a = 8470357
	goto a
A:
	a = 8529055
	goto a
av:
	a = 8390663
	goto a
au:
	a = 8451822
	goto a
e:
	a = 8415225
	goto a
at:
	a = 8596455
	goto a
ah:
	a = 8528733
	goto a
as:
	a = 8523205
	goto a
ar:
	a = 8494748
	goto a
am:
	a = 8514176
	goto a
al:
	a = 8596998
	goto a
o:
	a = 8415494
	goto a
n:
	a = 8389776
	goto a
ae:
	a = 8704950
	goto a
af:
	a = 8553600
	goto a
B:
	a = 8718239
	goto a
C:
	a = 8707803
	goto a
ad:
	a = 8707440
	goto a
ac:
	a = 8572085
	goto a
U:
	a = 8582693
	goto a
x:
	a = 8707457
	goto a
ai:
	a = 8550141
	goto a
R:
	a = 8582332
	goto a
Q:
	a = 8589205
	goto a
S:
	a = 8588367
	goto a
aq:
	a = 8581964
	goto a
T:
	a = 8422340
	goto a
aw:
	a = 8422480
	goto a
aj:
	a = 8582257
	goto a
ab:
	a = 8707427
	goto a
w:
	a = 8422419
	goto a
P:
	a = 8582411
	goto a
O:
	a = 8582449
	goto a
Y:
	a = 8582294
	goto a
N:
	a = 8582371
	goto a
M:
	a = 8491178
	goto a
X:
	a = 8491138
	goto a
L:
	a = 8491096
	goto a
ap:
	a = 8577371
	goto a
ak:
	a = 8589123
	goto a
K:
	a = 8491580
	goto a
J:
	a = 8544582
	goto a
W:
	a = 8553812
	goto a
I:
	a = 8553188
	goto a
ag:
	a = 8690984
	goto a
aa:
	a = 8524269
	goto a
Z:
	a = 8524420
	goto a
V:
	a = 8412874
	goto a
H:
	a = 8582514
	goto a
G:
	a = 8582484
	goto a
E:
	a = 8447071
	goto a
F:
	a = 8582590
	goto a
an:
	a = 8422377
	goto a
D:
	a = 8582561
	goto a
ao:
	a = 8478844
	goto a
z:
	a = 8707482
	goto a
y:
	a = 8553465
	goto a
v:
	a = 8522376
	goto a
u:
	a = 8522346
	goto a
t:
	a = 8415439
	goto a
l:
	a = 8466106
	goto a
r:
	a = 8537388
	goto a
q:
	a = 8536896
	goto a
bs:
	r = 5
	goto bt
c:
	m.StepsLeft = c
	return 0
	goto d
}
func Fn6057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, d, e, c, s, t, f, n, o, p, i, u, v, j, w int32
	var x, y, g, q, k, z, h int32
	l = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if l0 == l {
		h = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e < c {
		goto c
	}
	if c <= 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if t&8 != 0 {
		goto e
	}
	f = 256
f:
	if uint32(f) <= uint32(c) {
		goto g
	}
	n = 1
	o = int32(uint32(c+n) >> (uint(n) % 32))
	if f-o < c {
		goto h
	}
	p = o + c
i:
	i = p
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	j = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, i<<2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = y
	q = j
l:
	*(*int32)(unsafe.Add(a, uint32(q+g<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	h = g
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	k = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, k, k, k, e, 8737334, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = -1
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = e
	q = s
	goto l
d:
	i = 10
	goto j
e:
	f = 2048
	goto f
h:
	p = f
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = -1
	goto a
}
func Fn6065(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn6066(m, l0, b+12, l1, d, d, b+8, n, d)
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
	Fn6018(m, l0, i, 8523162)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Fn6013(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
e:
	r = *(*int32)(unsafe.Add(a, _consts[102]))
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
func Fn6108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn6013(m, l0)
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
	p = *(*int32)(unsafe.Add(a, _consts[104]))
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
	s = *(*int32)(unsafe.Add(a, _consts[104]))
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
func Fn6195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn5275(m, l0, 0, r)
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
	g = *(*int32)(unsafe.Add(b, _consts[110]))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, g)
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
	x = *(*int32)(unsafe.Add(b, _consts[111]))
	if x != 0 {
		goto m
	}
	q = f
n:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = q
	m.StepsLeft = a - 1
	y = Fn5299(m, c+12, l1, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = a - 1
	A = Fn5267(m, e)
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
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn6256(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[113]))))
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
	o = *(*int32)(unsafe.Add(b, _consts[112]))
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
	l = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a - 1
	n = Fn10596(m, l)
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
func Fn6376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn4995(m, c, 1, f, 24)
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
	Fn4930(m, h)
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
	d = Fn4990(m, f&-8+24)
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
func Fn6395(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn6353(m)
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
	y = Fn6355(m, j, l1)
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
	c = *(*int32)(unsafe.Add(a, _consts[114]))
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	if G == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if q != 15 {
		goto p
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn1359(m, 8540575, 25, s, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	L = Fn1359(m, 8529250, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[114]))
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
	w = Fn1359(m, 8529250, 21, 1, 0)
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
	T = Fn6317(m, j)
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
	H = Fn1359(m, 8479297, 22, r, r)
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
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, y, h, i, j, k, U, V, z, A, l, W, B, C, D int32
	var n, o, p, q, X, Y, E, F, r, Z, aa, ab, c, ac, G, d int32
	var ad, H, ae, af, I, s, ag, J, ah, ai, aj, ak, K, al, L, am int32
	var e, an, N, O, t, P, Q, ao, f, u, R, S, ap, T, aq, ar int32
	var v, as, g int32
	if l1 == 0 {
		g = -1
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w == 3 {
		goto k
	}
	B = w
l:
	if B != 2 {
		goto d
	}
	C = l1 + 16
	D = 8495766
	if C == D {
		goto m
	}
	n = C
	o = D
	p = 2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto o
	}
	q = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[96]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[96]))))
	if E == F {
		n = n + q
		o = o + q
		p = p - q
		goto n
	}
	r = E - F
e:
	if r != 0 {
		goto d
	}
	c = 1
f:
	ac = m.G0
	G = 16
	d = ac - G
	m.G0 = d
	ad = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(ad)
	m.StepsLeft = a - 1
	H = Fn323(m, 8471134, 14, d+15)
	b = m.M
	a = m.StepsLeft
	ae = *(*int32)(unsafe.Add(b, _consts[118]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	m.G0 = d + G
	if H != 0 {
		goto p
	}
	I = ae
q:
	if af != 0 {
		goto r
	}
	s = 0
s:
	if s == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(s)+12))
	J = 0
	if base.B2i32(ag == J)|base.B2i32(c == J) != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 16, 8719577, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return g
d:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aa = Fn330(m, l1, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = aa
	goto f
k:
	x = l1 + 16
	y = 8531764
	if x == y {
		goto t
	}
	h = x
	i = y
	j = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto v
	}
	k = 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[96]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[96]))))
	if z == A {
		h = h + k
		i = i + k
		j = j - k
		goto u
	}
	l = z - A
h:
	if l == 0 {
		c = 0
		goto f
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	B = W
	goto l
t:
	l = 0
	goto h
v:
	l = 0
	goto h
m:
	r = 0
	goto e
o:
	r = 0
	goto e
b:
	m.StepsLeft = a
	return 0
g:
	ai = base.B2i32(l5 != 16)
	if l5 != 16 {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[119])))
	ak = *(*int32)(unsafe.Add(b, _consts[24]))
	if ak != 0 {
		goto w
	}
	K = 0
x:
	al = *(*int32)(unsafe.Add(b, _consts[114]))
	if al != 0 {
		goto y
	}
	L = 0
z:
	if (aj|K|L)&8 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 2, 8413576, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
p:
	I = H
	goto q
r:
	s = I
	goto s
i:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = c
	e = 0
	an = *(*int32)(unsafe.Add(b, _consts[120]))
	*(*int32)(unsafe.Add(b, _consts[116])) = an
	if ai|base.B2i32(c == e) != 0 {
		g = e
		goto a
	}
	N = 23
	O = 0
	m.StepsLeft = a - 1
	t = Fn1311(m)
	b = m.M
	a = m.StepsLeft
	if t == O {
		v = O
		goto c
	}
	P = 0
	if P < t {
		goto A
	}
	Q = P
B:
	ao = *(*int32)(unsafe.Add(b, _consts[121]))
	f = Q
	u = ao
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = base.B2i32(f != R)
	if f == R {
		v = S
		goto c
	}
	ap = *(*int32)(unsafe.Add(b, uint32(u)))
	T = *(*int32)(unsafe.Add(b, uint32(ap)))
	aq = *(*int32)(unsafe.Add(b, uint32(T)+12))
	if N == aq {
		goto D
	}
j:
	f = f - 1
	u = u + 4
	goto C
w:
	K = 16
	goto x
y:
	L = 32
	goto z
E:
	if v != 0 {
		g = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn6391(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	g = e
	goto a
c:
	goto E
A:
	Q = t
	goto B
D:
	m.StepsLeft = a - 1
	ar = Fn10583(m, T+16, 8493629, N)
	b = m.M
	a = m.StepsLeft
	if ar == 0 {
		v = S
		goto c
	}
	goto j
	goto j
}
func Fn6416(m *base.Module, l0 int32, l1 int32) int32 {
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
		Q = *(*int32)(unsafe.Add(b, _consts[122]))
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
	c = Fn4978(m, A&-8+24)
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
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, c, f, r, g, s, e, t, u, h, i, v, j, k, l int32
	var n, w, o, x, y, z, A, p, B, C, D, E, F int32
	d = 0
	q = m.G0
	c = q - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = d
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto d
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, e, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto b
	}
	j = e
	k = 9
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 272
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[123])) = c
	m.StepsLeft = a - 1
	x = Fn6456(m, c+268, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+268))
	m.StepsLeft = a - 1
	p = Fn6438(m, A, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = p
	m.StepsLeft = a - 1
	C = Fn6416(m, p, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
c:
	m.StepsLeft = a - 1
	Fn6401(m, c+268)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6401(m, c+264)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[123])) = 0
	goto g
d:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = d
		k = f
		l = d
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	o = u
	goto b
h:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8591459, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = *(*int32)(unsafe.Add(b, _consts[122]))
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
	y = Fn6457(m, l0, l3, l1)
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
	j = Fn6400(m, f, 0)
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
	h = Fn6400(m, 10, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	o = 8666443
	c = B
	d = 8666433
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
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, j, l, ao, g, u, ap, v, w, T, aq, U, V, W, x, y int32
	var ar, z, X, A, B, Y, as, C, n, d, at, au, e, D, av, aw int32
	var E, F, Z, ax, aa, ab, ac, G, H, ay, I, ad, o, f, c, az int32
	var p, aA, k, aB, aC, aD, ae, af, h, aE, aF, aG, aH, ag, aI, q int32
	var aJ, i, J, aK, K, L, ah, aL, ai, aj, ak, N, O, aM, P, al int32
	var Q, R, am, aN, S int32
	var r, s, t int64
	_ = aE
	an = m.G0
	j = an - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	ao = m.G0
	g = ao - 32
	r = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == 0 {
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ap != 0 {
		goto i
	}
	B = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = B + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if as == u {
		B = Y
		goto j
	}
	C = Y - 1
c:
	n = l
	d = C + l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at != 0 {
		goto l
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return
h:
	C = 0
	goto c
i:
	v = l + 1
	w = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = g + int32(uint32(w)>>3)&28
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(int64(aq) | int64(U<<(uint(w)%32)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V != 0 {
		v = v + U
		w = V
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W == 0 {
		A = l1
		goto d
	}
	x = l1
	y = W
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(y)>>3)&28)))
	if int32(uint32(ar)>>(uint(y)%32))&1 == 0 {
		A = x
		goto d
	}
	z = x + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != 0 {
		x = z
		y = X
		goto n
	}
	A = z
d:
	C = A - l1
	goto c
l:
	au = m.G0
	e = au - 32
	m.G0 = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	aw = Fn10588(m, d, base.I32_extend8_s(D))
	a = m.M
	b = m.StepsLeft
	o = aw
a:
	m.G0 = e + 32
	f = o - d
	m.StepsLeft = b - 1
	c = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	if f != 0 {
		goto q
	}
r:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(aA)
	if l2 != 0 {
		goto s
	}
	af = 262
t:
	h = f + d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	m.StepsLeft = b - 1
	aE = Fn4536(m, l0, c, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
e:
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	aJ = m.G0
	i = aJ - 32
	t = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J == 0 {
		goto u
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aK != 0 {
		goto v
	}
	R = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = R + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h+R))))
	if aN == J {
		R = am
		goto w
	}
	S = am - 1
f:
	n = q
	d = S + h
	goto k
x:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	E = n + 1
	F = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = e + int32(uint32(F)>>3)&28
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(ax) | int64(aa<<(uint(F)%32)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != 0 {
		E = E + aa
		F = ab
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac == 0 {
		o = d
		goto a
	}
	G = d
	H = ac
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(H)>>3)&28)))
	if int32(uint32(ay)>>(uint(H)%32))&1 != 0 {
		o = G
		goto a
	}
	I = G + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ad != 0 {
		G = I
		H = ad
		goto z
	}
	o = I
	goto a
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if av != 0 {
		goto x
	}
	goto p
b:
	m.StepsLeft = b
	return
q:
	base.MemoryCopy(m, p, d, f)
	goto r
s:
	k = p
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(p+f) {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		goto C
	}
	ae = 262
D:
	af = ae
	goto t
B:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aC)
	k = k + 1
	goto A
C:
	ae = 6
	goto D
u:
	S = 0
	goto f
v:
	K = q + 1
	L = J
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = i + int32(uint32(L)>>3)&28
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = int32(int64(aL) | int64(ai<<(uint(L)%32)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aj != 0 {
		K = K + ai
		L = aj
		goto E
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		Q = h
		goto g
	}
	N = h
	O = ak
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(O)>>3)&28)))
	if int32(uint32(aM)>>(uint(O)%32))&1 == 0 {
		Q = N
		goto g
	}
	P = N + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if al != 0 {
		N = P
		O = al
		goto F
	}
	Q = P
g:
	S = Q - h
	goto f
}
func Fn6600(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, u, v, j, f, k, w, e, l, n, g, o, x, p, q, r int32
	var y, d, z, s, t, A, B, C, D, E, h, F, G, H, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if v != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	if j == f {
		e = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		e = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	e = w
c:
	if e == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, 4))
	if q == 0 {
		goto a
	}
	r = q
i:
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	h = m.T0[E].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	if H != 1 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = h
e:
	m.StepsLeft = c
	return i
g:
	m.StepsLeft = c
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(o != x)|base.B2i32(o == -1) != 0 {
		r = g
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p < 0 {
		goto b
	}
	i = p
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = z - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	t = d + 16
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B&-1008 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4630(m, t)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
l:
	m.StepsLeft = c - 1
	Fn4369(m, t)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto f
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn6612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, g, h, f, i, r, c, s, j, k, t, l, n, u, d int32
	var v, o, p, w, x, y, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, 4))
	if l == 0 {
		goto c
	}
	n = l
f:
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = v - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	p = d + 16
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e - 16
	m.StepsLeft = b
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(i != r)|base.B2i32(i == -1) != 0 {
		n = f
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	k = c + 16
	if j != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4369(m, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4369(m, p)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, i, c, 21)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3461
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3460
	goto e
c:
	c = c + 1
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3459
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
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
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, n, i, o, p, q, r, c, s, t, u, v, w, d int32
	var x, y, z, j, A, B, e, C, D, k, E, F, G, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == t {
		k = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if u&16 == 0 {
		goto e
	}
	d = c
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if x&1 != 0 {
		goto g
	}
	j = d
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e != 0 {
		k = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b - 1
	F = Fn6743(m, l0, 8614261, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3463
	f = l1
	goto b
d:
	if g != 93 {
		goto i
	}
	h = 1
	m.StepsLeft = b - 1
	l = Fn6743(m, l0, l1, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	i = l1 + h
k:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
j:
	i = l2
	goto k
c:
	base.MemoryFill(m, k, int32(0), int32(48))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = w
	goto f
g:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = z
	goto h
}
func Fn6857(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, E, c, h, i, q, r, s, t, u, F, j, k, G, v, l int32
	var f, w, x, y, z, H, n, o, I, A, g, p, J, B, K, C int32
	var D, L, d int32
	e = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if i == e {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	r = i - 1
	s = *(*int32)(unsafe.Add(b, uint32(q+r<<2)))
	if s == 12719044 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	j = u<<2 + F - 4
	k = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(j)))
	if s != G {
		j = j - 4
		k = k - 1
		goto c
	}
	v = 1
e:
	if v != 0 {
		d = e
		goto a
	}
	l = i<<2 + q - 4
	f = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	w = l - 4
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x == 12719044 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	H = *(*int32)(unsafe.Add(b, uint32(y)))
	n = z<<2 + H - 4
	o = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	if x != I {
		n = n - 4
		o = o - 1
		goto g
	}
	A = 1
i:
	if A == 0 {
		l = w
		f = f - 1
		goto f
	}
b:
	base.MemoryFill(m, c, int32(0), int32(48))
	g = l
	p = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(J) <= uint32(p) {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	K = *(*int32)(unsafe.Add(b, uint32(B)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = K
	C = 2
	m.StepsLeft = a - 1
	D = Fn6907(m, l0, c, C)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	if D == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = D
	g = g + 4
	p = p + 1
	goto j
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
d:
	v = 0
	goto e
h:
	A = 0
	goto i
k:
	d = 0
	goto a
l:
	m.StepsLeft = a
	return 0
}
func Fn6866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, e, f, p, g, q, r, s, t, u, v int32
	var w, x, y, h, i, j, z, A, B, C, D, E, F int32
	_, _ = t, B
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch c - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if c == 161 {
		goto f
	}
	if c != 173 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = Fn2339(m, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)+136))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f
	if f != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = 3
	m.StepsLeft = b
	return 1
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	B = Fn2339(m, A)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	w = Fn2339(m, v)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	if j != 0 {
		goto c
	}
	goto a
d:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 28)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = Fn2339(m, s)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = u
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	g = Fn6913(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	if g == 0 {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto i
}
func Fn6912(m *base.Module, l0 int32) int32 {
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
	f = e*40 + 10613120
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
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	if g != A {
		goto c
	}
	if 17 <= uint32(g) {
		goto i
	}
	q = f
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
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
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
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
	v = Fn6662(m, o, r, g)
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
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	m.StepsLeft = b - 1
	x = Fn6665(m, o, E, g+(w^-1))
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
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	m.StepsLeft = b - 1
	y = Fn6660(m, z, H, w)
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
func Fn6982(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3551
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
	e = Fn2345(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3551
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3551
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
	x = Fn6984(m, l0, w)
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
func Fn7021(m *base.Module, l0 int32, l1 int32) {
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
			s = r + 10782192
		} else {
			s = r + 10782896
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
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, Y, e, b, Z, aa, ab, ac, ad, w, x, o, h, f, y, z int32
	var A, B, ae, af, C, p, D, ag, j, E, k, ah, F, ai, G, aj int32
	var H, ak, d, al, am, an, q, I, ao, r, ap, aq, ar, s, as, at int32
	var au, J, K, av, aw, L, ax, ay, az, N, t, i, g, O, P, Q int32
	var R, aA, aB, S, u, T, aC, l, U, n, aD, V, aE, W, aF, X int32
	_, _ = ac, am
	v = 0
	Y = m.G0
	e = Y - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(Z)+51)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aa == 27 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az == 14 {
		goto h
	}
i:
	N = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(t == N)|base.B2i32(l2 == t) == N {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	l = l2
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if U != 0 {
		l = U
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n != 0 {
		goto o
	}
	X = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
q:
	m.G0 = e + 32
	m.StepsLeft = c
	return 0
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 10782932
	m.StepsLeft = c - 1
	ac = Fn6990(m, ab, 8488718, e+16)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return 0
g:
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(o == x)|base.B2i32(l2 == o) == x {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	j = l2
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if E != 0 {
		j = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k != 0 {
		goto w
	}
	H = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = 10782932
	m.StepsLeft = c - 1
	am = Fn6990(m, al, 8701718, e)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	I = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if I != 0 {
		goto y
	}
z:
	if q != 0 {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == ap {
		goto C
	}
	s = r
D:
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d == as {
		goto E
	}
F:
	m.StepsLeft = c - 1
	Fn7038(m, d)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = J - 52
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(K) <= uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aw) <= uint32(K) {
		goto b
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(J-L))) = uint8(L)
b:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ax)
	goto q
r:
	h = *(*int32)(unsafe.Add(a, uint32(o)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = 511
	A = 261632
	B = 133955584
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == y {
		p = h&z + f&z | (h&A + f&A | (h&B + f&B | f&-134217728))
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 1 {
		p = f | h
		goto c
	}
	if uint32(f) < uint32(h) {
		goto G
	}
	C = f
H:
	p = C
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = p
	goto s
G:
	C = h
	goto H
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = D
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+24))
	F = ah * 36
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == 7 {
		goto I
	}
	G = F + 10782896
J:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = aj
	goto x
I:
	G = F + 10782192
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = q
	goto z
A:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = ao
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+48))
	s = ar
	goto D
E:
	at = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = at
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	goto i
j:
	i = *(*int32)(unsafe.Add(a, uint32(t)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = 511
	Q = 261632
	R = 133955584
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == O {
		u = i&P + g&P | (i&Q + g&Q | (i&R + g&R | g&-134217728))
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB == 1 {
		u = g | i
		goto d
	}
	if uint32(g) < uint32(i) {
		goto K
	}
	S = g
L:
	u = S
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	goto k
K:
	S = i
	goto L
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = T
	goto m
o:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	V = aD * 36
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if aE == 7 {
		goto M
	}
	W = V + 10782896
N:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	X = aF
	goto p
M:
	W = V + 10782192
	goto N
}
func Fn7060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		f = 3605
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
	i = Fn7108(m, l0, d)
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
	f = 3608
	goto c
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = i
	m.StepsLeft = b
	return 0
}
func Fn7067(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn7119(m, c+24, c, l2, l1)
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
	Fn7121(m, c+24, c, h)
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
	i = Fn6957(m, c, t)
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
	Fn6956(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a - 1
	z = Fn7120(m, o)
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
	j = Fn6958(m, c, e)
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
func Fn7135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = 8443007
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
	aq = Fn7653(m, l1, l2, l3)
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
	ao = Fn5469(m, l1, l2, 0)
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
	C = 8664812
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
	v = Fn5021(m, l2, D)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn5465(m, l1, v)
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
	ak = Fn5469(m, l1, c, aj)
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
	ah = *(*int32)(unsafe.Add(b, _consts[103]))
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
func Fn7168(m *base.Module, l0 int32, l1 int32) {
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
	g = 8608056
e:
	m.StepsLeft = b - 1
	p = Fn709(m, o, g, d+-48)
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
	f = Fn5469(m, u, x, j)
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
	n = 10786296
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 8, A)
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
	g = 8608272
	goto e
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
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
	Fn7132(m, f, C, D)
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
func Fn7241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, l, c, n, f, j, o, p, q, g, r, d, e, s, k int32
	var t, u, v int32
	h = 0
	if l0 == h {
		c = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		c = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	c = l
d:
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(f) <= 18 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	g = Fn5441(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	m.StepsLeft = b - 1
	Fn7648(m, c, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if o != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	if int32(1)<<(uint(f)%32)&412 != 0 {
		goto c
	}
	if f == 1 {
		goto j
	}
	if f == 18 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	d = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	base.MemoryCopy(m, k, g, d)
	goto l
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, i, j, u, k, g, v, l, n, w, o, x, c, y, z, A int32
	var d, B, e, C, p, D, E, F, G, q, H, h, r, I, s, J int32
	var K, f int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = t - 5
	if uint32(i) <= 13 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	k = base.B2i32(u == 0)
k:
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn6548(m, 7, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
d:
	m.StepsLeft = a
	return f
f:
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if y != z {
		e = c
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if A == 9 {
		goto g
	}
	d = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		e = c
		goto c
	}
	if d == l1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+20))
	d = B
	goto n
i:
	j = 1
	if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j != 0 {
		k = j
		goto k
	}
	goto j
l:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)+4))
	l = v - 5
	if uint32(l) <= 13 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(b, uint32(g)+32))
	o = base.B2i32(w == 0)
q:
	if o == 0 {
		goto f
	}
	goto m
o:
	n = 1
	if int32(base.Ui32(int32(16035))>>(uint(l)%32))&n != 0 {
		o = n
		goto q
	}
	goto p
a:
	m.StepsLeft = a
	return 0
r:
	if e == -1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if p == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if p == D {
		goto h
	}
	m.StepsLeft = a - 1
	Fn6548(m, 4, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	goto r
g:
	e = -1
	goto c
s:
	m.StepsLeft = a - 1
	Fn6548(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	if l3 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if F != 11 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if G != 0 {
		goto e
	}
	q = 0
	m.StepsLeft = a - 1
	Fn10345(m, q, 2, 8389794, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r == 2 {
		goto t
	}
	s = 1
	switch h - 9 {
	case 0, 4:
		goto u
	case 1, 2, 3:
		f = s
		goto d
	default:
	}
	if base.B2i32(r == 1)|base.B2i32(h != 2) != 0 {
		f = s
		goto d
	}
	m.StepsLeft = a - 1
	Fn6548(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	switch h - 3 {
	case 0, 2:
		f = 1
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn6548(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn6548(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, o, p, q, r, s, e, t, f, g, h, u int32
	var v, w, i, x, y, z, A, B, C, D, j int32
	_, _ = z, C
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8480821, d+-48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	r = Fn6160(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn3160(m, q, 8607238, 8, 0, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 3659
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	x = Fn7512(m, d+-40, g, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	C = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	j = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	z = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 2
	goto g
}
func Fn7595(m *base.Module, l0 int32) int32 {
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
	n = Fn7617(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[131]))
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
	f = *(*int32)(unsafe.Add(b, _consts[132]))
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
	L = Fn7618(m, K, d, ab, 1)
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
	Fn4364(m, N, l0)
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
	Y = Fn6538(m)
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
	Fn7619(m, I, d, n, L)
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
	Fn6541(m, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	m.StepsLeft = a - 1
	Fn4563(m, 12720656)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720608)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720708)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720512)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720560)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720364)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720412)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721560)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721608)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720460)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720756)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720808)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720868)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720916)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720964)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721012)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721060)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721108)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721160)
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721208)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721272)
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721320)
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721368)
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721416)
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721464)
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721512)
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721656)
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721704)
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721908)
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12721856)
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12720284)
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7615(m *base.Module, l0 int32) {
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
	Fn1393(m)
	b = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 8635347
	m.StepsLeft = c - 1
	Fn1396(m, 2, a+112)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 8665347
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8495110
	m.StepsLeft = c - 1
	Fn1396(m, 2, a+96)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 8670138
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8494967
	m.StepsLeft = c - 1
	Fn1396(m, 2, a+80)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8409141
	m.StepsLeft = c - 1
	Fn1396(m, 2, a - -64)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8408872
	m.StepsLeft = c - 1
	Fn1396(m, 2, a+48)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8408839
	m.StepsLeft = c - 1
	Fn1396(m, 2, a+32)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8409047
	m.StepsLeft = c - 1
	Fn1396(m, 2, a+16)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(a))) = 8409154
	m.StepsLeft = c - 1
	Fn1396(m, 2, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1395(m)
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
func Fn7621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, e, p, h, q, i, j, r, k, f, s, t, u, l int32
	var g int32
	var c float64
	n = m.G0
	d = n - 16
	m.G0 = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch o - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4660(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = t
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	g = 0
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = s
	goto g
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 58 <= p {
		goto h
	}
	h = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = 0
	m.StepsLeft = b - 1
	j = Fn4653(m, e+16, q, l1, d+8, h, i, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 5 {
		goto i
	}
	if j != 0 {
		goto b
	}
	g = h
	goto c
h:
	g = 1
	goto c
a:
	m.StepsLeft = b
	return 0
i:
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		f = 0
		goto d
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto k
	}
	k = -2147483648
l:
	f = k
	goto d
k:
	k = 2147483647
	goto l
}
func Fn7681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, h, i, d, e, j, l, f, s, n, o, p, k, q, r int32
	var t int32
	c = l0 + l1
	b = l0
	h = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(b) {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if uint32((i-58)&255) < 246 {
		goto b
	}
	d = 0
	e = (i - 48) & 255
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = b + d
	if d == c-1-b {
		goto e
	}
	l = 1
	f = d + l
	s = int32(*(*uint8)(unsafe.Add(g, uint32(j+l))))
	n = (s - 48) & 255
	if uint32(n) <= 9 {
		goto f
	}
	p = f
	k = b + f
g:
	if e|base.B2i32(1 < uint32(p)) != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(g, uint32(l2+h<<2))) = e
	r = h + 1
	if r == 4 {
		goto j
	}
	if uint32(c) <= uint32(j+1) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(g, uint32(k))))
	if t == 46 {
		b = j + 2
		h = r
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
e:
	p = c - b
	k = c
	goto g
f:
	o = e*10 + n
	if 255 < uint32(o) {
		goto a
	}
	if uint32(f) <= 2 {
		d = f
		e = o
		goto d
	}
	goto a
h:
	q = base.B2i32(i == 48)
	goto i
j:
	m.StepsLeft = a
	return base.B2i32(c == k)
}
func Fn7811(m *base.Module, l0 int32, l1 int32) {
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
func Fn7822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn7785(m, l0, 8505370)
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
	Fn7797(m, l0, c+4, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = e
	g = 0
	m.StepsLeft = b - 1
	B = Fn2088(m, g, g, g)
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
	E = Fn2088(m, D, c+8, 4)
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
	Fn7797(m, l0, c+12, 4)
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
	Fn7797(m, l0, l2, d)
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
	I = Fn2088(m, H, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
b:
	goto j
k:
	q = base.B2i32(o&p != p)
	goto l
}
func Fn7827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, c, g, v, w, x, y, e, z, h, i, A, j, B, C int32
	var f, k, D, l, E, n, o, F, p, G, H, q, r, s, t, I int32
	d = l2
	u = m.G0
	c = u - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	if 0 < d {
		goto e
	}
f:
	if l0 != 0 {
		goto g
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1716082789
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	g = 8
	v = int32(uint32(d) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(v)
	w = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(w)
	x = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(x)
	m.StepsLeft = b - 1
	Fn7797(m, l0, c+4, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1700284774
	e = 0
	m.StepsLeft = b - 1
	z = Fn2088(m, e, e, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = z
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if A&32 != 0 {
		goto h
	}
	j = base.B2i32(h&2048 == 0)
i:
	if j == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	C = Fn2088(m, B, c+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = C
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	goto d
a:
	m.StepsLeft = b
	return
h:
	j = base.B2i32(h&i != i)
	goto i
e:
	f = l1
	k = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(D)
	if l0 != 0 {
		goto l
	}
m:
	q = 1
	r = k - q
	if r != 0 {
		f = f + q
		k = r
		goto k
	}
	goto f
l:
	l = c + 3
	m.StepsLeft = b - 1
	Fn7797(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if F&32 != 0 {
		goto n
	}
	p = base.B2i32(n&2048 == 0)
o:
	if p == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	H = Fn2088(m, G, l, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = H
p:
	goto m
n:
	p = base.B2i32(n&o != o)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	s = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	t = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(s&t, int32(8)) | base.I32_rotr(s, int32(24))&t
	m.StepsLeft = b - 1
	Fn7797(m, l0, c+12, 4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, f, q, r, g, h, i, d, s, t, u, e, v, j, k int32
	var w, l, x, y, z, n, o, A, B, C int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 33
	f = 8
	m.StepsLeft = b - 1
	Fn7833(m, l0, c+f, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	g = r << 24
	if 0 <= g {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8560597)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn7791(m, l0, 8691832)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn7791(m, l0, 8691380)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = 16711935
	d = base.I32_rotr(h&i, int32(8)) | base.I32_rotr(h, int32(24))&i
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = 0
	m.StepsLeft = b - 1
	v = Fn2088(m, e, e, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if w&32 != 0 {
		goto e
	}
	l = base.B2i32(j&2048 == 0)
f:
	if l == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	y = Fn2088(m, x, c+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = y
g:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if z < 0 {
		goto d
	}
	n = d & -538968097
	if (n-1094795585|(d&-1061101376^1077952576)|(1515870810-n))&-522133280 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 65
	o = 16
	m.G0 = c + o
	m.StepsLeft = b
	return u<<(uint(o)%32) | s | t<<8 | g
e:
	l = base.B2i32(j&k != k)
	goto f
}
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn7849(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7833(m, l0, g, 7)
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
	s = Fn2088(m, r, g, 7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
h:
	d = 0
	m.StepsLeft = c - 1
	t = Fn7840(m, l0, d, d)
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
	Fn7787(m, l0, 8537204)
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
func Fn7961(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn8025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn7775(m, b+12, o, l0)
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
	Fn7708(m, 8745543, 0)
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
func Fn8056(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn672(m, o, j, n, k, l)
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
	Fn671(m, t, t)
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
	Q = Fn696(m, s, e+12, D)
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
	O = *(*int32)(unsafe.Add(a, _consts[133]))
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
func Fn8059(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, E, s, F, e, c, G, H, f, I, t, u, o, p, v, w int32
	var J, K, x, g, y, h, z, L, q, A, N, B, C, D, O, P int32
	var i, j, k, l, n, Q, r, R, S int32
	d = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[133]))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 8 {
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
	m.StepsLeft = a - 1
	Fn672(m, n, i, l, j, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	S = *(*int32)(unsafe.Add(b, uint32(R-40)))
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[135]))) = r
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
j:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = a
	return
i:
	P = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = P + 16
	n = 3
	goto a
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto j
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = a - 1
	D = Fn693(m, C, B)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if D == 2 {
		goto k
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	x = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto m
	}
	h = y
d:
	z = h
n:
	if z != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, _consts[133]))
	q = L
	goto h
l:
	t = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if t == 0 {
		goto o
	}
	u = t + 1
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+o)))
	if K != c {
		u = p
		o = o + 4
		goto p
	}
	h = w
	goto d
o:
	z = 0
	goto n
k:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
}
func Fn8060(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, E, s, F, e, c, G, H, f, I, t, u, o, p, v, w int32
	var J, K, x, g, y, h, z, L, q, A, N, B, C, D, O, P int32
	var i, j, k, l, n, Q, r, R, S int32
	d = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[133]))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 8 {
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
	m.StepsLeft = a - 1
	Fn672(m, n, i, l, j, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	S = *(*int32)(unsafe.Add(b, uint32(R-40)))
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[136]))) = r
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
j:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = a
	return
i:
	P = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = P + 16
	n = 3
	goto a
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto j
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = a - 1
	D = Fn693(m, C, B)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if D == 2 {
		goto k
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	x = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto m
	}
	h = y
d:
	z = h
n:
	if z != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, _consts[133]))
	q = L
	goto h
l:
	t = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if t == 0 {
		goto o
	}
	u = t + 1
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+o)))
	if K != c {
		u = p
		o = o + 4
		goto p
	}
	h = w
	goto d
o:
	z = 0
	goto n
k:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
}
func Fn8061(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn672(m, o, j, n, k, l)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[135]))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = U
	goto e
f:
	t = 2
	m.StepsLeft = b - 1
	Fn671(m, t, t)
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
	Q = Fn696(m, s, e+12, D)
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
	O = *(*int32)(unsafe.Add(a, _consts[133]))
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
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	S = Fn696(m, f, d+12, C)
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
	D = 12616612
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
	Fn672(m, F, H, I, 0, G)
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
	Fn671(m, q, q)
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
	ad = *(*int32)(unsafe.Add(a, _consts[137]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	F = 7
	G = f
	H = C
	I = ae + 16
	goto e
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = *(*int32)(unsafe.Add(a, _consts[137]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[138]))
	c = aa
	goto a
o:
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	c = Z
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, _consts[140]))
	c = Y
	goto a
m:
	X = *(*int32)(unsafe.Add(a, _consts[141]))
	c = X
	goto a
l:
	W = *(*int32)(unsafe.Add(a, _consts[142]))
	c = W
	goto a
q:
	D = 12505892
	goto r
s:
	E = 12
	goto t
}
func Fn8161(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn672(m, n, i, l, j, k)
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
	T = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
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
	Fn671(m, s, s)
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
	D = Fn693(m, C, B)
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
	N = *(*int32)(unsafe.Add(a, _consts[133]))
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
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144]))) = r
	goto k
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn8210(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, aM, aN, Y, aO, x, aP, y, z, aQ, A, aR, aS, Z, aT int32
	var aU, aa, aV, B, aW, C, c, e, f, D, E, i, l, ab, n, o int32
	var F, p, G, ac, ad, q, g, ae, af, ag, ah, ai, aj, H, ak, al int32
	var am, I, J, an, ao, ap, aq, ar, K, L, as, j, at, d, au, r int32
	var s, N, t, O, av, aw, u, h, ax, ay, az, aA, aB, aC, P, aD int32
	var aE, aF, Q, R, aG, aH, aI, aJ, aK, S, T, U, V, k, W, aL int32
	var v, aX int32
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	X = 1
	if w == 0 {
		z = X
	} else {
		aM = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aM != 0 {
			z = X
		} else {
			aN = *(*int32)(unsafe.Add(b, uint32(l1)+200))
			Y = int32(uint32(aN) >> 3)
			aO = *(*int32)(unsafe.Add(b, uint32(l1)+204))
			m.StepsLeft = a - 1
			Fn8199(m, l1, w, aO)
			b = m.M
			a = m.StepsLeft
			if 0 <= base.I32_extend8_s(w) {
				y = Y - 1
			} else {
				x = Y - 1
				aP = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				if x != aP {
					y = x
				} else {
					m.StepsLeft = a - 1
					Fn8204(m, l1)
					b = m.M
					a = m.StepsLeft
					y = x
				}
			}
			m.StepsLeft = a - 1
			Fn8199(m, l1, 128, y)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8204(m, l1)
			b = m.M
			a = m.StepsLeft
			*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			z = 0
		}
	}
	if z != 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		A = int32(uint32(aQ) >> 3)
		aR = *(*int32)(unsafe.Add(b, uint32(l1)+200))
		aS = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aS == 0 {
			Z = 1
			aT = *(*int32)(unsafe.Add(b, uint32(l1)+208))
			if aT != 0 {
			} else {
				aU = *(*int32)(unsafe.Add(b, uint32(l1)+200))
				aa = int32(uint32(aU) >> 3)
				aV = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				m.StepsLeft = a - 1
				Fn8199(m, l1, Z, aV)
				b = m.M
				a = m.StepsLeft
				if 0 <= base.I32_extend8_s(Z) {
					C = aa - 1
				} else {
					B = aa - 1
					aW = *(*int32)(unsafe.Add(b, uint32(l1)+204))
					if B != aW {
						C = B
					} else {
						m.StepsLeft = a - 1
						Fn8204(m, l1)
						b = m.M
						a = m.StepsLeft
						C = B
					}
				}
				m.StepsLeft = a - 1
				Fn8199(m, l1, 128, C)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn8204(m, l1)
				b = m.M
				a = m.StepsLeft
				*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			}
		} else {
		}
		c = int32(uint32(aR) >> 3)
		e = l0
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) < uint32(A) {
				D = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				E = A - f
				if base.B2i32(c != D)|base.B2i32(uint32(E) < uint32(c)) == 0 {
					i = e
					l = 0 - f
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if uint32(c) <= uint32(l+A) {
							m.StepsLeft = a - 1
							Fn8204(m, l1)
							b = m.M
							a = m.StepsLeft
							ab = int32(uint32(c) >> 3)
							n = l1
							o = i
							F = ab - 1
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= F {
									p = 4
									G = *(*int32)(unsafe.Add(b, uint32(n)))
									ac = 16
									ad = int32(uint32(G) >> (uint(ac) % 32))
									q = *(*int32)(unsafe.Add(b, uint32(n+p)))
									g = 8
									ae = 65280
									af = (ad ^ int32(uint32(q)>>(uint(g)%32))) & ae
									ag = af<<(uint(g)%32) ^ (q&-65536 | ad)
									ah = ag ^ af
									ai = 15728880
									aj = 17
									H = (int32(uint32(ah)>>(uint(p)%32))^ag)&ai*aj ^ ah
									ak = 2
									al = 202116108
									am = 5
									I = (int32(uint32(H)>>(uint(ak)%32))^H)&al*am ^ H
									J = 1
									an = 572662306
									ao = 3
									*(*int32)(unsafe.Add(b, uint32(o+p))) = (int32(uint32(I)>>(uint(J)%32))^I)&an*ao ^ I
									ap = (G ^ q<<(uint(g)%32)) & ae
									aq = G&65535 | q<<(uint(ac)%32) ^ ap<<(uint(g)%32)
									ar = aq ^ ap
									K = (int32(uint32(ar)>>(uint(p)%32))^aq)&ai*aj ^ ar
									L = (int32(uint32(K)>>(uint(ak)%32))^K)&al*am ^ K
									*(*int32)(unsafe.Add(b, uint32(o))) = (int32(uint32(L)>>(uint(J)%32))^L)&an*ao ^ L
									n = n + g
									o = o + g
									F = F - J
									continue
								}
								break
								break
							}
							m.StepsLeft = a - 1
							Fn8202(m, l1, ab, i+c&-8, 0, c&7)
							b = m.M
							a = m.StepsLeft
							i = i + c
							l = l - c
							continue
						}
						break
						break
					}
					e = i
					f = 0 - l
					continue
				}
				if D == c {
					m.StepsLeft = a - 1
					Fn8204(m, l1)
					b = m.M
					a = m.StepsLeft
					as = 0
					*(*int32)(unsafe.Add(b, uint32(l1)+204)) = as
					j = as
				} else {
					j = D
				}
				at = c - j
				if uint32(E) < uint32(at) {
					d = E
				} else {
					d = at
				}
				if j == 0 {
					au = int32(uint32(d) >> 3)
					r = l1
					s = e
					N = au - 1
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= N {
							t = 4
							O = *(*int32)(unsafe.Add(b, uint32(r)))
							av = 16
							aw = int32(uint32(O) >> (uint(av) % 32))
							u = *(*int32)(unsafe.Add(b, uint32(r+t)))
							h = 8
							ax = 65280
							ay = (aw ^ int32(uint32(u)>>(uint(h)%32))) & ax
							az = ay<<(uint(h)%32) ^ (u&-65536 | aw)
							aA = az ^ ay
							aB = 15728880
							aC = 17
							P = (int32(uint32(aA)>>(uint(t)%32))^az)&aB*aC ^ aA
							aD = 2
							aE = 202116108
							aF = 5
							Q = (int32(uint32(P)>>(uint(aD)%32))^P)&aE*aF ^ P
							R = 1
							aG = 572662306
							aH = 3
							*(*int32)(unsafe.Add(b, uint32(s+t))) = (int32(uint32(Q)>>(uint(R)%32))^Q)&aG*aH ^ Q
							aI = (O ^ u<<(uint(h)%32)) & ax
							aJ = O&65535 | u<<(uint(av)%32) ^ aI<<(uint(h)%32)
							aK = aJ ^ aI
							S = (int32(uint32(aK)>>(uint(t)%32))^aJ)&aB*aC ^ aK
							T = (int32(uint32(S)>>(uint(aD)%32))^S)&aE*aF ^ S
							*(*int32)(unsafe.Add(b, uint32(s))) = (int32(uint32(T)>>(uint(R)%32))^T)&aG*aH ^ T
							r = r + h
							s = s + h
							N = N - R
							continue
						}
						break
						break
					}
					m.StepsLeft = a - 1
					Fn8202(m, l1, au, e+d&-8, 0, d&7)
					b = m.M
					a = m.StepsLeft
				} else {
					U = e
					V = int32(uint32(j) >> 3)
					k = d
					W = j & 7
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if k == 0 {
							break
						}
						aL = 8 - W
						if uint32(aL) < uint32(k) {
							v = aL
						} else {
							v = k
						}
						m.StepsLeft = a - 1
						Fn8202(m, l1, V, U, W, v)
						b = m.M
						a = m.StepsLeft
						U = U + v
						V = V + 1
						k = k - v
						W = 0
						continue
						break
					}
				}
				aX = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				*(*int32)(unsafe.Add(b, uint32(l1)+204)) = aX + d
				e = e + d
				f = f + d
				continue
				continue
			}
			break
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, o, i, p, q, d, e, f, g, h, j, r, s, t int32
	var u, v, w, k, x, y int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = l1 << 2
	m.StepsLeft = c - 1
	p = Fn8421(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	d = l0
	e = l1
	f = i - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	m.StepsLeft = c - 1
	Fn8668(m, -1, 4507, l2)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	v = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
f:
	k = 4
	d = d + k
	e = e - 1
	f = f - k
	goto c
e:
	j = 16711935
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_rotr(h, int32(24))&j | base.I32_rotr(h&j, int32(8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 4
	goto f
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, e, f, g, h, d, j, q, r, s int32
	var t, u, v, w, x, y int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 1
	m.StepsLeft = c - 1
	o = Fn8421(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	e = l0
	f = l1
	g = i - 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d) <= 65535 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	m.StepsLeft = c - 1
	Fn8668(m, d, 4512, l2)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	v = Fn8421(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
f:
	e = e + 4
	f = f - 1
	g = g - 2
	goto c
e:
	j = 8
	q = d<<(uint(j)%32) | int32(uint32(d&65280)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 2
	goto f
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	o = Fn8421(m, l2, b+12, b+8, i)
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
	Fn8668(m, e, 4517, l2)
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
	x = Fn8421(m, l2, b+12, b+8, h)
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
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	o = Fn8421(m, l2, b+12, b+8, i)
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
	Fn8668(m, e, 4518, l2)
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
	x = Fn8421(m, l2, b+12, b+8, h)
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
func Fn8770(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, i, f, q, r, g, j, k, d, e, s, l, t int32
	var u, v, h, w, x int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	if i != 0 {
		h = i
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, f, 80, 4708, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 12617728
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	d = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	u = Fn4551(m, f, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = g + 4
	goto e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	x = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[145])) = f
	h = f
	goto b
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn1566(m, n, 3)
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
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	p = Fn6225(m, o, h, 8, c+152, c+156, I)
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
	r = 10601269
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
	L = Fn10596(m, j)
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
	Fn10345(m, 0, 2, 8460024, c)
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
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = D
	goto b
c:
	B = *(*int32)(unsafe.Add(a, _consts[147]))
	if B != 0 {
		goto q
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = A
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
	t = 10594208
	goto m
i:
	q = i - e
	goto j
k:
	r = 10598752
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
	Fn6221(m, B)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8974(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, w, p, x, y, z, A, B, C, D, E, F, G, H int32
	var q, f, k, l, I, h, r, g, J, n, o, s, t, d, i, K int32
	var L, u, e, N, O, P, Q, R int32
	_, _, _ = G, O, Q
	v = m.G0
	c = v - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if w == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	z = Fn709(m, y, 8627875, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if B&1 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k <= 47 {
		goto g
	}
h:
	h = f + 16
	r = c + 28
	g = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = base.B2i32(J == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		e = g
		goto a
	}
	s = l - n
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= o) != 0 {
		e = g
		goto a
	}
	d = o - 48
	i = n + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if l == i {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto a
	}
	d = d*10 + u
	i = i + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	p = 0
	m.StepsLeft = b - 1
	Fn4470(m, p, 8591515, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	G = Fn527(m, F, 0, 8688618, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto b
d:
	m.StepsLeft = b - 1
	Q = Fn4559(m, q, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
g:
	if k != 45 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto d
	}
	goto h
k:
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	O = Fn4562(m, q, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
a:
	goto k
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 45 {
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - d
	goto m
}
func Fn8975(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn709(m, U, 8627875, d+16)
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
	Fn4470(m, A, 8591515, A)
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
	ac = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	ad = Fn527(m, ac, 0, 8688618, d)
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
	av = Fn10583(m, p+16, c+16, N)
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
	aq = Fn4485(m, c)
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
func Fn8977(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn709(m, s, 8513353, d)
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
	Fn4566(m, E)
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
	Fn4470(m, i, 8591515, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8630488, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	z = Fn506(m, y, 8556896, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	C = Fn506(m, B, 8556846, 0)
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
func Fn9100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, d, g, q, h, r, e, i, c, s, t, j, u, k, v int32
	var l, w, x, y, z, A, B, C, f, D, E, n, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 4128
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	e = d - 4168
	i = d - 4096
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	w = Fn9101(m, e, l, l, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	m.StepsLeft = b - 1
	Fn9096(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8576671, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b - 1
	Fn9096(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = d - 4088
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	m.StepsLeft = b
	return
h:
	j = 6
	goto i
e:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	z = Fn3128(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9102(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
f:
	n = 6
	goto g
}
func Fn9159(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn9149(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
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
	Fn4630(m, c)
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
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	i = 12717112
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
	D = Fn4385(m, l0)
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
	Fn4643(m, i)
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
	Fn4643(m, i)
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
func Fn9218(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn709(m, x, 8513353, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	Fn682(m, B, 1, 8560551, 0)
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
	E = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	Fn682(m, E, 1, 8422192, 0)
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
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn4505(m)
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
	Fn728(m, l0, 8610482, 4, l1)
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
	Fn728(m, l0, 8390805, 8, g)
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
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9552(m, i, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9549(m, i)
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
	s = Fn3120(m, j, 3)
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
	h = Fn3022(m, g)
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
	z = Fn3130(m, h, c+16, l)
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
	C = Fn4445(m, l2, 0, 8714155, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	G = Fn4559(m, E+36, F)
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
	x = Fn4987(m, 8555487)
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
func Fn9469(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn709(m, o, 8718327, c)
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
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
	l = Fn9451(m, d, k, D, 0)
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
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	h = 0
	m.StepsLeft = b - 1
	u = Fn527(m, t, h, 8424986, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, _consts[152]))
	i = 0
	m.StepsLeft = b - 1
	y = Fn527(m, x, i, 8394880, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, _consts[152]))
	j = 0
	m.StepsLeft = b - 1
	B = Fn527(m, A, j, 8493911, j)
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
func Fn9492(m *base.Module, l0 int32, l1 int32) {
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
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
	Fn9539(m, C+208)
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
	H = Fn9547(m, G, c+12)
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
	Fn670(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	g = 0
	m.StepsLeft = b - 1
	t = Fn527(m, s, g, 8424986, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, _consts[148]))
	h = 0
	m.StepsLeft = b - 1
	y = Fn527(m, x, h, 8394456, h)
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
	J = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	K = Fn527(m, J, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4930(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, i, e, j, f, g, c, b, k int32
	var l, n, o, p, q, r, s int64
	d = 0
	base.MemoryFill(m, l2, d, int32(144))
	if l3 == d {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
		if h&8 == 0 {
			l = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
			*(*int64)(unsafe.Add(a, uint32(l2)+48)) = l
			i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			e = i&511 | 32768
			*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
			n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
			*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
			c = e
			b = l1 + 4
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			f = j&511 | 16384
			*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
			o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
			*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
			c = f
			b = l1 + 4
		}
	} else {
		g = 16895
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = g
		p = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+172)))
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = p
		c = g
		b = l0 + 172
	}
	q = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = r
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if k&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c & 65389
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 12
	if l3 == 0 {
		s = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = -1
	return
}
func Fn9541(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, g, l, n, o, d, p, q, r, h, s, c, t, u int32
	var v, i, w, e, x, y int32
	_, _ = j, l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn9539(m, l0+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	if q&256 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	j = Fn3120(m, f, 3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	l = Fn3120(m, g, 3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if u&256 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto j
m:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if x&1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn9683(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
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
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	if s == t {
		goto i
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
f:
	h = 0
	goto g
h:
	c = h - f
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
func Fn9783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, c, k, l, g, n, o, w int32
	var f, d, e, x, p, y, z, A int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[154]))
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
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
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
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(y)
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
func Fn9824(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == r {
		goto b
	}
	goto h
i:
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
	Fn9622(m, G, f, 0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+352))
	m.StepsLeft = b - 1
	L = Fn4537(m, I, K, c)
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
	Fn9622(m, x, e, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+348))
	m.StepsLeft = b - 1
	C = Fn4537(m, z, B, c)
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
func Fn9861(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[154]))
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
	e = Fn4978(m, d&-8+24)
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
func Fn9864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, g, q, r, h, s, t, u, v, w, e int32
	var f, i, x, y, z, A, j, B, k, C, D, E, F int32
	_, _ = C, E
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	e = 0
	f = 32
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(x) <= uint32(e) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	z = Fn234(m, c, i, e, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(B+f)))
	if k != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn4551(m, j, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
c:
	e = e + 1
	f = f + 24
	goto g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == r {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto a
h:
	m.StepsLeft = b - 1
	C = Fn4539(m, j, k, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, c, k, l, g, n, o, w int32
	var f, d, e, x, p, y, z, A int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+16))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[154]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = f - k ^ -1 + l
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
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
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(y)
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
func Fn9898(m *base.Module, l0 int32) {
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
	Fn4647(m, l0-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4360(m, l0)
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
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4930(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn9786(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn9629(m, c)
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
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn9628(m, c)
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
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn9919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, v, w, k, g, h, l, i, n, o, p, x, q, j, y, z int32
	var A, r, B, s, c, d, C, D, E, t, F, G, u, H, I, e int32
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(v) <= uint32(w) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(k-257) < 4294967040 {
		goto b
	}
	g = k
	h = l2 + 16
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	if g == l {
		p = l
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = 255
	if base.B2i32(base.B2i32(uint32((i&223-65)&n) < 26)|base.B2i32(uint32((i-48)&n) < 10) == 0)&base.B2i32(i&254 != 44) != 0 {
		goto b
	}
	o = 1
	g = g - o
	h = h + o
	goto d
a:
	m.StepsLeft = b
	return e
e:
	if p == -1 {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(q)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x+(j+y<<1)-4086) < 4294963199 {
		e = f
		goto a
	}
	if j != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = l0 + A
	B = 47
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(B)
	s = l2 + 16
	c = r + 6
	d = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < C {
		goto i
	}
	t = c - 5
	F = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(I)
	e = l0
	goto a
c:
	goto e
b:
	p = -1
	goto c
f:
	base.MemoryCopy(m, l0, q+16, j)
	goto g
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	E = 47
	*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(D)
	c = c + 2
	d = d + 1
	goto h
j:
	base.MemoryCopy(m, c, s, u)
	goto k
}
func Fn10038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, h, n, f, g, o, i, p, d, q, r, s, j, t int32
	var u, v, k, w int32
	m.StepsLeft = b - 1
	e = Fn10596(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4978(m, e&-8+24)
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
	Fn10037(m, l0, l1, l2, l3, c, d, l6)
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
	Fn4930(m, c)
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
	Fn4930(m, d)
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
	f = Fn10596(m, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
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
func Fn10048(m *base.Module, l0 int32, l1 int32) {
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
	Fn4470(m, e, 8576524, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e
f:
	m.StepsLeft = b - 1
	f = Fn10029(m, h, k)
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
	E = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
	n = Fn10596(m, l)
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
	s = 12714048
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
	d = Fn4992(m, c, 1, 24)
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
	s = C<<2 + 12714112
	goto n
p:
	u = 6
	goto q
}
func Fn10109(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn689(m, g, o)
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
	Fn672(m, v, y, 0, w, x)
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
	Fn671(m, n, 2)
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
	G = Fn696(m, h, c+12, r)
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
	S = Fn714(m, e)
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
	Fn10110(m, l1, q, U, e)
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
	Fn4470(m, 0, 8621901, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10156(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l2, 0, r, c+32)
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
	d = Fn4963(m)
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
	Fn3205(m, f, y, z, g, 3, c, g, g)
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
	Fn4930(m, D)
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
	Fn4930(m, H)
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
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10156(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l2, 0, r, c+32)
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
	d = Fn4963(m)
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
	Fn3205(m, f, y, z, g, 3, c, g, g)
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
	Fn4930(m, D)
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
	Fn4930(m, H)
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
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = Fn709(m, l, 8461380, c)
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
	e = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4992(m, e, 1, 24)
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
	x = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Fn684(m, 1)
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
	v = *(*int32)(unsafe.Add(a, _consts[118]))
	i = v
	j = 6
	goto h
f:
	base.MemoryCopy(m, h, f, e)
	goto g
}
func Fn10218(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, y, z, A, e, g, j, h, B, p, f, q, r, i int32
	var C, k, l, s, t, n, u, o, d, v int32
	_ = C
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	y = Fn709(m, x, 8513353, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != -1 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(A-16)))
	if e != 0 {
		goto g
	}
b:
	v = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = v
	goto f
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = -1
	if e == 0 {
		d = j
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if h == 0 {
		d = j
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if B != 1 {
		d = j
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(e)+68)) = p
	f = p
	q = h + 48
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = f + 1
	i = *(*int32)(unsafe.Add(b, uint32(q)))
	C = base.B2i32(g <= f)
	if g <= f {
		goto j
	}
	if i != 0 {
		f = r
		q = i
		goto i
	}
j:
	if i != 0 {
		o = i
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(h)+44))
	if l == k {
		d = k
		goto a
	}
	if g <= f {
		o = l
		goto c
	}
	s = l
	t = g - r + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if n == 0 {
		d = k
		goto a
	}
	u = t - 1
	if u != 0 {
		s = n
		t = u
		goto k
	}
	o = n
c:
	*(*int32)(unsafe.Add(b, uint32(e)+68)) = o
	d = 1
a:
	if d == 1 {
		v = 3
		goto h
	}
	goto b
	goto b
}
func Fn10258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, c, p, q, k, r, s, g, t, d, u, v, h, w, i int32
	var x, y, j, z, A, B, l, C, n, D, E, e int32
	_, _ = p, u
	o = m.G0
	f = o - 32
	m.G0 = f
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = s
e:
	if g == 0 {
		goto f
	}
	h = -1
	if g == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = w
h:
	if i == 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x != 16 {
		e = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn5291(m, y, 8664082)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j < 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto i
	}
	n = j
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5322(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = n
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8760816
	c = 0
	m.StepsLeft = b - 1
	p = Fn5494(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8461360, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	g = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8760488
	d = 0
	m.StepsLeft = b - 1
	u = Fn5494(m, d, d, d, t, d, 25, 1, 3, d, d, d, d, d, 8461360, f+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = -1
	goto a
g:
	i = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn5291(m, B, 8761975)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		e = h
		goto a
	}
	n = j + l
	goto j
}
func Fn10323(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, e, o, p, q, r, f, g, s, t, h, u int32
	var v, w, i, x, y, z, A, B, j int32
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn710(m, k, e, 8608268, d+-48)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = 0
	m.StepsLeft = b - 1
	u = Fn10729(m, t, h, h)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	A = Fn10281(m, f, y, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto g
	}
	j = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = b
	return
e:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8424944, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8553626
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if v == 8 {
		goto i
	}
	i = 2
j:
	m.StepsLeft = b - 1
	Fn679(m, i, 8500683, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
g:
	j = 2
	goto h
}
func Fn10327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, d, f, ac, E, ad, ae, af, ag, ah, F, G, p, g, q, h int32
	var r, H, ai, aj, s, I, J, K, t, u, ak, al, am, an, L, N int32
	var v, i, w, j, x, O, ao, ap, y, P, Q, R, z, A, aq, ar int32
	var as, at, e, au, av, aw, ax, k, c, S, B, C, T, U, ay, n int32
	var V, az, o, W, aA, aB, aC, X, Y, aD, aE, l, Z, aF, D, aG int32
	var aH, aa int32
	ab = m.G0
	d = ab - 4240
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn5153(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	aa = 0
j:
	m.G0 = d + 4240
	m.StepsLeft = a
	return aa
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	E = Fn5168(m, l0, 8665135)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5164(m, f, E)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32))(m, E)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(f)))
	if ah == 0 {
		e = l0
		goto d
	}
	F = 8683442
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G != 0 {
		goto k
	}
	K = F
l:
	t = K
	u = 0
e:
	m.StepsLeft = a - 1
	ak = Fn10497(m, u)
	b = m.M
	a = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	am = Fn10497(m, al)
	b = m.M
	a = m.StepsLeft
	if ak-am == 0 {
		goto m
	}
	L = 8680763
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if N != 0 {
		goto n
	}
	R = L
o:
	z = R
	A = 0
f:
	m.StepsLeft = a - 1
	aq = Fn10497(m, A)
	b = m.M
	a = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	as = Fn10497(m, ar)
	b = m.M
	a = m.StepsLeft
	if aq-as != 0 {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if at == 0 {
		goto b
	}
	e = l0 + 16
d:
	m.StepsLeft = a - 1
	au = Fn1419(m, e, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	k = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		goto s
	}
t:
	c = d + 144
	S = 0
	if k == S {
		goto u
	}
	B = c + k
	C = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = C + (B - 1)
	if uint32(T) < uint32(c) {
		goto w
	}
	U = C - 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if ay == 47 {
		C = U
		goto v
	}
	n = U
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = n + B
	if uint32(c) <= uint32(V) {
		goto y
	}
	aB = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aB)
	l = 1
c:
	if l == 0 {
		D = l1
		goto g
	}
	Z = 0
	base.MemoryFill(m, d, Z, int32(144))
	m.StepsLeft = a - 1
	aF = Fn10672(m, c, d, Z)
	b = m.M
	a = m.StepsLeft
	if aF != 0 {
		goto b
	}
	D = l1
g:
	m.StepsLeft = a - 1
	Fn5152(m, f)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aa = D
	goto j
b:
	m.StepsLeft = a - 1
	Fn5152(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
k:
	p = l0 + 1
	g = F
	q = 7
	h = G
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	H = 0
	if base.B2i32(r == H)|base.B2i32(q == H) != 0 {
		t = g
		u = h
		goto e
	}
	if h != r {
		goto A
	}
B:
	s = 1
	I = g + s
	J = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if J != 0 {
		p = p + s
		g = I
		q = q - s
		h = J
		goto z
	}
	K = I
	goto l
A:
	m.StepsLeft = a - 1
	ai = Fn10497(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn10497(m, r)
	b = m.M
	a = m.StepsLeft
	if ai != aj {
		t = g
		u = h
		goto e
	}
	goto B
m:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if an == 0 {
		goto b
	}
	e = l0 + 7
	goto d
n:
	v = l0 + 1
	i = L
	w = 16
	j = N
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	O = 0
	if base.B2i32(x == O)|base.B2i32(w == O) != 0 {
		z = i
		A = j
		goto f
	}
	if j != x {
		goto D
	}
E:
	y = 1
	P = i + y
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Q != 0 {
		v = v + y
		i = P
		w = w - y
		j = Q
		goto C
	}
	R = P
	goto o
D:
	m.StepsLeft = a - 1
	ao = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ap = Fn10497(m, x)
	b = m.M
	a = m.StepsLeft
	if ao != ap {
		z = i
		A = j
		goto f
	}
	goto E
p:
	D = l0
	goto g
q:
	m.StepsLeft = a - 1
	aw = Fn1421(m, e, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto r
s:
	base.MemoryCopy(m, d+144, e, k)
	goto t
u:
	l = 0
	goto c
w:
	aE = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aE)
	l = 1
	goto c
F:
	X = k + o
	Y = 1
	aD = 0
	*(*uint8)(unsafe.Add(b, uint32(c+X+Y))) = uint8(aD)
	l = X + Y
	goto c
G:
	aC = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aC)
	l = 1
	goto c
y:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if az != 47 {
		n = n - 1
		goto x
	}
	o = n
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = o + B
	if uint32(W) < uint32(c) {
		goto G
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aA != 47 {
		goto F
	}
	o = o - 1
	goto H
}
func Fn10328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, f, k, y, l, z, c, A, n, o, B, p, C, d, q int32
	var r, D, g, h, i, j, E, s, t, F, u, G, H, v, I, w int32
	var J, K int32
	e = 0
	x = m.G0
	f = x - 4112
	m.G0 = f
	k = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != k {
		goto e
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		d = p
		goto d
	}
	C = *(*int32)(unsafe.Add(b, 12))
	s = 0
	t = C
g:
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn10327(m, s+16, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn10252(m, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn10329(m, l0, l1, v, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = f + 4112
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn672(m, g, h, 0, j, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = k
		h = e
		i = e
		j = e
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	D = Fn10596(m, d+q)
	b = m.M
	a = m.StepsLeft
	if r == D {
		s = d
		t = r
		goto g
	}
	g = 9
	h = 1
	i = c
	j = q
	goto c
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, c, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto d
	}
	g = 9
	h = n
	i = c
	j = 16
	goto c
h:
	m.StepsLeft = a - 1
	Fn684(m, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8519287, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	w = 0
	m.StepsLeft = a - 1
	Fn4470(m, w, 8469339, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, e, k, l, g, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	l = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, k&4095)
	a = m.M
	c = m.StepsLeft
	g = l & 65535
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = g
	goto b
d:
	m.StepsLeft = c - 1
	f = Fn10428(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if base.B2i32(h&16386 == 0) == 0 {
		goto h
	}
	if base.B2i32(i == 0) == 0 {
		goto i
	}
	b = e | 134217728
	goto a
c:
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[33])) = f
	goto b
h:
	if base.B2i32(i == 0) != 0 {
		b = e | 67108864
		goto a
	}
	b = e | 335544320
	goto a
i:
	b = e | 268435456
	goto a
f:
	b = 0
	goto a
}
func Fn10447(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn10440(m, l0, d+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	h = -1
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	r = m.G0
	c = r - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn10432(m, e, 1, q, c+32)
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
	j = Fn10428(m, e, c+8)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 2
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 44
	k = h
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[33])) = i
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[33])) = j
	goto a
g:
	l = 16384
	goto h
i:
	n = l
	goto j
}
func Fn10549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, y, ad, g, j, ae, z, A, B, C, k, D, l, E int32
	var F, h, G, af, H, I, J, f, ag, K, L, N, ah, O, n, P int32
	var Q, ai, R, o, p, S, aj, q, T, U, ak, al, d, V, am, e int32
	var r, an, W, c, X, ao, s, t, ap, aq, ar, Y, Z, aa, as, ab int32
	var ac, at, au, i, av, u int32
	_, _, _, _ = ag, aq, as, av
	v = 8608688
	w = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	x = 4
	y = w & 255
	ad = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	if base.B2i32(y == ad)|0 == 0 {
		goto d
	}
	D = v
	l = x
e:
	if l == 0 {
		goto f
	}
	E = D
	F = l
g:
	h = E
	G = F
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if w&255 == af {
		goto i
	}
	H = 1
	I = G - H
	if I != 0 {
		h = h + H
		G = I
		goto h
	}
f:
	J = 0
j:
	if J == 0 {
		goto k
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ag = base.B2i32(f == 114)
	if f == 114 {
		goto l
	}
	K = 268435456
m:
	L = 43
	m.StepsLeft = a - 1
	N = Fn10588(m, l1, L)
	b = m.M
	a = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ah == L {
		goto n
	}
	O = 0
o:
	if O != 0 {
		goto p
	}
	n = K
q:
	P = 120
	m.StepsLeft = a - 1
	Q = Fn10588(m, l1, P)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ai == P {
		goto r
	}
	R = 0
s:
	if R != 0 {
		goto t
	}
	o = n
u:
	if f == 114 {
		goto v
	}
	p = o | 4096
w:
	if f == 119 {
		goto x
	}
	S = p
y:
	aj = m.G0
	q = aj - 16
	m.G0 = q
	m.StepsLeft = a - 1
	T = Fn10440(m, l0, q+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	U = -1
	if T == U {
		goto z
	}
	ak = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	al = Fn10436(m, T, ak, S|base.B2i32(f == 97))
	b = m.M
	a = m.StepsLeft
	d = al
A:
	m.G0 = q + 16
	if d < 0 {
		u = 0
		goto a
	}
	V = 0
	am = m.G0
	e = am - 32
	m.G0 = e
	r = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	an = Fn10582(m, 8608688, r, 4)
	b = m.M
	a = m.StepsLeft
	if an == V {
		goto B
	}
	W = 0
	m.StepsLeft = a - 1
	c = Fn10607(m, 1144)
	b = m.M
	a = m.StepsLeft
	if c == W {
		i = W
		goto b
	}
	X = 0
	base.MemoryFill(m, c, X, int32(112))
	m.StepsLeft = a - 1
	ao = Fn10587(m, l1, 43)
	b = m.M
	a = m.StepsLeft
	if ao == X {
		goto C
	}
	t = V
D:
	m.StepsLeft = a - 1
	ap = Fn10587(m, l1, 101)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		goto E
	}
	Y = r
F:
	if Y&255 == 97 {
		goto G
	}
	ac = t
H:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 120
	if ac&8 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	at = Fn10445(m, d)
	b = m.M
	a = m.StepsLeft
	if at == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 6085
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 6086
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 6087
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 6088
	m.StepsLeft = a - 1
	au = Fn10562(m, c)
	b = m.M
	a = m.StepsLeft
	i = au
b:
	m.G0 = e + 32
	if i != 0 {
		u = i
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn10426(m, d)
	b = m.M
	a = m.StepsLeft
	u = 0
a:
	m.StepsLeft = a
	return u
d:
	g = v
	j = x
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(g)))
	z = ae ^ y*16843009
	A = -2139062144
	if (16843008-z|z)&A != A {
		E = g
		F = j
		goto g
	}
	B = 4
	C = g + B
	k = j - B
	if 3 < uint32(k) {
		g = C
		j = k
		goto I
	}
	D = C
	l = k
	goto e
i:
	J = h
	goto j
k:
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
	m.StepsLeft = a
	return 0
l:
	K = 67108864
	goto m
n:
	O = N
	goto o
p:
	n = 335544320
	goto q
r:
	R = Q
	goto s
t:
	o = n | 16384
	goto u
v:
	p = o
	goto w
x:
	S = p | 32768
	goto y
z:
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	d = U
	goto A
B:
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
	i = 0
	goto b
C:
	if r == 114 {
		goto J
	}
	s = 4
K:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	goto D
J:
	s = 8
	goto K
E:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 1
	m.StepsLeft = a - 1
	aq = Fn10411(m, d, 2, e+16)
	b = m.M
	a = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	Y = ar
	goto F
G:
	Z = 0
	m.StepsLeft = a - 1
	aa = Fn10411(m, d, 3, Z)
	b = m.M
	a = m.StepsLeft
	if aa&1 == Z {
		goto L
	}
M:
	ab = t | 128
	*(*int32)(unsafe.Add(b, uint32(c))) = ab
	ac = ab
	goto H
L:
	*(*int32)(unsafe.Add(b, uint32(e))) = aa | 1
	m.StepsLeft = a - 1
	as = Fn10411(m, d, 4, e)
	b = m.M
	a = m.StepsLeft
	goto M
}
func Fn10561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, o, p, q, n, x, r, y, s, g, z, A, B, t, C int32
	var e, D, u, h, E, v, F, G, i, j, k, d, H, f, w, I int32
	l = 0
	c = l1 * l2
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = n + x
	r = 0
e:
	if r != 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = y
f:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(s-g) < uint32(c) {
		goto g
	}
	if c == 0 {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if C < t {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	e = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l0+c)-1))))
	if D == 10 {
		goto i
	}
	u = e - 1
	if c+u != 0 {
		e = u
		goto h
	}
	i = l0
	j = g
	k = 0
	d = c
b:
	if d != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = H + d
	f = d + k
a:
	if c == f {
		goto l
	}
	I = base.I32_div_u_s(f, l1)
	m.StepsLeft = b
	return I
c:
	s = o
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q | 32
	r = -1
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto a
	}
m:
	m.StepsLeft = b
	return 0
i:
	h = e + c
	E = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	v = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	if uint32(v) < uint32(h) {
		f = v
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = l0 + h
	j = G
	k = h
	d = 0 - e
	goto b
j:
	base.MemoryCopy(m, j, i, d)
	goto k
l:
	if l1 != 0 {
		goto n
	}
	w = 0
o:
	m.StepsLeft = b
	return w
n:
	w = l2
	goto o
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	e = Fn2773(m, l0, l1, d, l3, d, c+588, d, d)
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
	Fn3057(m, l0, l3, l2, 2, 1, 66, 8456594, c)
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
	Fn2672(m, g)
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
	y = Fn3120(m, e, 3)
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
	Fn3138(m, e, l6, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = c - -64
	m.StepsLeft = a - 1
	s = Fn2774(m, e, k)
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
	Fn2672(m, f)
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
	Fn3057(m, l0, l3, l2, 2, 1, 19, 8457267, c+16)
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
	Fn3057(m, l0, l3, l2, 2, 1, l5, l4, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	goto c
}
