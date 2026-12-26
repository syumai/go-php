package p59

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p53"
	"unsafe"
)

func Fn82(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, d, h, i, j, k, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if e != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = a - 1
	d = Fn4953(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(d))) = 107374182401
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn4550(m, 12716304, f, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = c + 16
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a
	return l
d:
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8400721, 0)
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
	if e == 2147483647 {
		goto d
	}
	f = e
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn96(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, k, l, n, e, o, g, p, q, r, s int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn708(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn182(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, d, e, f, g, j, h, k, l, n int32
	m.StepsLeft = c - 1
	b = Fn4963(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	base.MemoryCopy(m, b, l0+48, int32(56))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = e & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 786433
	g = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if base.B2i32(e&67108864 == g)&base.B2i32(j == d) == g {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 67895297
	} else {
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 73
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	m.StepsLeft = c
	return b
}
func Fn226(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, k, u, v, l, w, x, y, e, f, p, q, z, A, d int32
	var B, n, C, D, o, E, F, G, g, h, r, s, H, I, J, i int32
	var j int32
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+196)))
	k = int32(uint32(t&16) >> 4)
	if k != 0 {
		j = k
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+132))
	switch u {
	case 0:
		j = k
		goto a
	case 1:
		goto e
	default:
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+136))
	w = *(*int32)(unsafe.Add(b, uint32(l)+8))
	x = *(*int32)(unsafe.Add(b, uint32(l)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l)+20))
	e = y
	f = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = base.B2i32(e != p)
	if e == p {
		j = q
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if z != 0 {
		goto g
	}
h:
	e = e - 1
	f = f + (w<<1&8 ^ 24)
	goto f
a:
	m.StepsLeft = a
	return j
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)+136))
	c = v
	goto d
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	d = A
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+196)))
	n = int32(uint32(B&16) >> 4)
	if n != 0 {
		i = n
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+132))
	switch C {
	case 0:
		i = n
		goto b
	case 1:
		goto j
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+136))
	E = *(*int32)(unsafe.Add(b, uint32(o)+8))
	F = *(*int32)(unsafe.Add(b, uint32(o)+16))
	G = *(*int32)(unsafe.Add(b, uint32(o)+20))
	g = G
	h = F
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	s = base.B2i32(g != r)
	if g == r {
		i = s
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if H != 0 {
		goto l
	}
c:
	g = g - 1
	h = h + (E<<1&8 ^ 24)
	goto k
m:
	if i != 0 {
		j = q
		goto a
	}
	goto h
b:
	goto m
j:
	D = *(*int32)(unsafe.Add(b, uint32(d)+136))
	d = D
	goto i
l:
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	J = Fn226(m, I)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		i = s
		goto b
	}
	goto c
	goto c
}
func Fn248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, c, d, w, e, x, y, f, g, h, z, o, i, j, k int32
	var p, q, r, l, s, n, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = v
	d = u << 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != y {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != z {
		goto a
	}
	o = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + o
	k = g + o
	p = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == r {
		goto f
	}
	n = q - r
c:
	if n == 0 {
		goto b
	}
a:
	t = 16
	c = c + t
	d = d - t
	goto d
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	goto g
f:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto e
	}
	n = i
	goto c
}
func Fn271(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, f, e, j, k, l, n, o, g, p int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 3 {
		goto a
	}
b:
	f = 12620808
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	f = e
	goto c
a:
	m.StepsLeft = b - 1
	Fn148(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return
f:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == g {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, _consts[5])) = l0
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto f
d:
	j = 12716220
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	goto h
}
func Fn349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, r, c, F, s, t, u, f, g, h, i, G, H, v, w, j int32
	var k, I, J, x, d, K, y, z, A, l, n, o, p, L, N, B int32
	var C, q, D, O, e int32
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(E)+264))
	c = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != F {
		goto a
	}
	s = 16
	t = l1 + s
	u = r + s
	if t == u {
		goto f
	}
	f = t
	g = u
	h = c
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto h
	}
	i = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))))
	if v == w {
		f = f + i
		g = g + i
		h = h - i
		goto g
	}
	j = v - w
c:
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if I&2 != 0 {
		D = k
		goto d
	}
	e = k
b:
	m.StepsLeft = b
	return e
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = O
	goto b
a:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(J)+260))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != K {
		e = l1
		goto b
	}
	y = 16
	z = l1 + y
	A = x + y
	if z == A {
		goto i
	}
	l = z
	n = A
	o = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto k
	}
	p = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))))
	if B == C {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = B - C
e:
	if q != 0 {
		e = l1
		goto b
	}
	D = l0
	goto d
f:
	j = 0
	goto c
h:
	j = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
i:
	q = 0
	goto e
k:
	q = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
}
func Fn355(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, w, j, k, x, l, n, d, o, y, c, z, p, g, A int32
	var q, B, h, C, D, r, i, E, s, F, t, G, f, H, I, u int32
	var J int64
	_ = H
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w&64 != 0 {
		goto e
	}
	l = l1
	n = l1 + 8
f:
	d = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o&4194304 != 0 {
		goto h
	}
	if o&16777216 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(z)+264))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != A {
		goto a
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn4695(m, c+q, g, p+q, g)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if C&2 != 0 {
		t = h
		goto d
	}
	f = h
b:
	m.StepsLeft = b - 1
	H = Fn391(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
c:
	u = d + 8
	if uint32(u) < uint32(n) {
		d = u
		goto g
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	l = k
	n = k + x<<3
	goto f
h:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	m.StepsLeft = b - 1
	Fn355(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto c
	}
i:
	m.StepsLeft = b
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = G
	goto b
a:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(D)+260))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != E {
		f = c
		goto b
	}
	s = 16
	m.StepsLeft = b - 1
	F = Fn4695(m, c+s, i, r+s, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		f = c
		goto b
	}
	t = l0
	goto d
}
func Fn366(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, h, i, s, j, t, u, c, v, w, x, k, y, l, z int32
	var n, o, e, A, B, f, C, g, D, p, E, F, G, H, I, q int32
	_ = G
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = i
	j = 0
	m.StepsLeft = b - 1
	Fn4504(m, i, j, 155, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	c = u
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v&4 != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = l + (z|l0)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto b
	}
	e = o + l
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == A {
		goto i
	}
j:
	n = e + 12
	goto h
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
e:
	c = h
	goto f
a:
	m.StepsLeft = b
	return 0
k:
	if f != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn4504(m, g, p, 156, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	G = Fn4550(m, F, l0, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I | 524288
	q = g
	goto d
c:
	goto k
b:
	f = 0
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) <= uint32(l0) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = x + l0<<4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if y != 0 {
		f = k
		goto c
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B == 0 {
		f = e
		goto c
	}
	goto j
l:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	q = C
	goto d
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, d, i, j, k, l, n, o int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if g&2 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8432612, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	e = l2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = j
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8623083, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == l1 {
		goto e
	}
	e = e + 4
	d = d + 1
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn452(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, g, q, r, s, h, d, e, i, t int32
	var f, u, v, w, x int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn709(m, k, 8647525, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+17)))
	if q&16 == 0 {
		goto e
	}
f:
	h = 12716208
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto i
	}
c:
	h = d + 32
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	r = Fn714(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	goto f
j:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn453(m, f, u, 0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn453(m, f, w, 1, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	goto j
h:
	f = 0
	goto d
i:
	i = *(*int32)(unsafe.Add(b, uint32(e)+12))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i|base.B2i32(t != 1) != 0 {
		f = i
		goto d
	}
	goto c
	goto c
}
func Fn470(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	h = *(*int32)(unsafe.Add(b, _consts[9]))
	d = n * 24
	e = h
	f = h + 20
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn734(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto g
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j, e, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if l0 != 0 {
		goto c
	}
	d = g
d:
	m.StepsLeft = c - 1
	h = Fn718(m, b+16, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn500(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return v
c:
	d = l0
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j&64 != 0 {
		goto h
	}
	e = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	m.StepsLeft = c - 1
	Fn784(m, d, k, n, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
h:
	e = 6
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+108))
	m.StepsLeft = c - 1
	Fn784(m, d, p, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn513(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn793(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4717(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 12621812
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 12621688
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn515(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	m.StepsLeft = b - 1
	g = Fn793(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4717(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 12621812
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 12621688
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, d, e, q, j, k, r, s, t, u, f, g, h int32
	var v, i, l, w int32
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	p = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(p)
	d = c + 22
	e = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[13]))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
		j = d + 1
		k = int32(uint32(e) >> 4)
		if k != 0 {
			d = j
			e = k
			continue
		}
		break
		break
	}
	r = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if s&64 == 0 {
		f = l1
	} else {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if t != 2 {
			f = l1
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
			f = u
		}
	}
	g = d + 2
	h = f
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		v = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[13]))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
		i = g + 1
		l = int32(uint32(h) >> 4)
		if l != 0 {
			g = i
			h = l
			continue
		}
		break
		break
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i - (c + 16)
	m.StepsLeft = b
	return c
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, f, g, h, i, b, j int32
	e = l0
	m.StepsLeft = c - 1
	d = Fn576(m, 16)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(e)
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
		if l2 == 0 {
			b = 12715472
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	m.StepsLeft = c
	return d
}
func Fn588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, e, h, f, o, i, p, g, q, j int32
	k = l0
	m.StepsLeft = a - 1
	c = Fn576(m, 32)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(k)
	n = 1536
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(n)
	d = -1
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 24 {
			h = *(*int32)(unsafe.Add(b, uint32(l1)))
			*(*int32)(unsafe.Add(b, uint32(l1))) = h + 4
			f = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(c+e+8))) = f
			if d != -1 {
				g = d
			} else {
				if f == 0 {
					g = -1
				} else {
					o = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
					if o&65534 == 64 {
						i = 20
					} else {
						i = 4
					}
					p = *(*int32)(unsafe.Add(b, uint32(f+i)))
					g = p
				}
			}
			d = g
			e = e + 4
			continue
		}
		break
		break
	}
	q = *(*int32)(unsafe.Add(b, _consts[14]))
	if d == -1 {
		j = q
	} else {
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a
	return c
}
func Fn599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, j, k, g, l, n, h, o, p, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	c = int32(uint32(i)>>2) | 512
	switch c&15 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	h = Fn3209(m, f, 0, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn3218(m, f, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
b:
	e = d
c:
	m.StepsLeft = a
	return e
e:
	if l1 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g != 0 {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn3217(m, c, 8414540, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = n
	goto c
d:
	if l1 != 0 {
		d = l1
		goto b
	}
	m.StepsLeft = a - 1
	Fn3217(m, c, 8533642, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn3217(m, c, 8533442, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, i, j, k, h, f, g, l int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if c&128 != 0 {
		goto c
	}
	if c == 3 {
		goto d
	}
	h = 8
	f = int32(uint32(c) >> (uint(h) % 32))
	g = l0 + h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, g, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = f - 1
	g = g + 4
	goto e
a:
	m.StepsLeft = a
	return
c:
	d = 0
	e = l0 + 12
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(i) <= uint32(d) {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, e, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = d + 1
		e = e + 4
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, g, c, d, h, e, q, f, r, s, i, t, j, k, l int32
	var n, u, v int32
	_ = r
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if o != 64 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if p != 6 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
	f = c
d:
	m.StepsLeft = b - 1
	r = Fn5011(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = i
	k = f
	l = t
e:
	if c != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn606(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = h + c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(q) {
		j = d
		k = e
		l = h
		goto e
	}
	f = e
	goto d
b:
	m.StepsLeft = b
	return
f:
	n = 16
	base.MemoryCopy(m, j+l+n, g+n, c)
	goto g
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, i, g, o, h, p, q, j, r, k, l, n, s int32
	var t, u, v int32
	_ = p
	c = 0
	d = l1 + 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == l5 {
		m.StepsLeft = a
		return
	}
	e = 0
	if base.B2i32(l2 == e)|base.B2i32(c == e) == e {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn606(m, l0, u, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + 2
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(o) {
		k = f
		l = g
		n = i
		goto f
	}
	h = g
g:
	m.StepsLeft = a - 1
	p = Fn5011(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = j
	l = h
	n = r
f:
	s = 8236
	*(*uint16)(unsafe.Add(b, uint32(k+n)+16)) = uint16(s)
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = l
	goto d
e:
	h = 2
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, o, d, f, i, g, p, h, q, r, j, s, k, l, n int32
	var t, u, v int32
	_ = q
	e = l1 + 12
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if !(uint32(c) < uint32(o)) {
		m.StepsLeft = a
		return
	}
	if c != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn619(m, l0, u, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 4
	c = c + 1
	goto b
c:
	m.StepsLeft = a - 1
	d = Fn10596(m, l3)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = a - 1
	q = Fn5011(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = h
	l = j
	n = s
g:
	if d != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = k
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + d
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(p) {
		k = g
		l = f
		n = i
		goto g
	}
	h = g
	goto f
a:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, l+n+16, l3, d)
	goto i
}
func Fn634(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l, n, o, p, q int32
	_, _, _, _, _ = g, i, k, n, p
	d = l0
	f = m.G0
	e = f - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(b, uint32(e)+15)) = uint8(d)
	c = *(*int32)(unsafe.Add(b, _consts[15]))
	switch d - 60 {
	case 0:
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if d == 9 {
		goto f
	}
	if d != 38 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8664658, 5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	p = m.T0[c].(func(*base.Module, int32, int32) int32)(m, e+15, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	n = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8724161, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	k = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8664622, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8664617, 4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn647(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, c, k, l, n, o, p, f, q, r, s, d, g int32
	var t int32
	_ = h
	e = 0
	*(*int32)(unsafe.Add(b, _consts[16])) = e
	h = 12715493
	i = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	j = 1
	*(*uint8)(unsafe.Add(b, _consts[17])) = uint8(j)
	m.StepsLeft = a - 1
	c = Fn4970(m, 32768)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, _consts[18])) = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 32768
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	l = Fn629(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = e
c:
	q = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	Fn602(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[18]))
	d = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*uint8)(unsafe.Add(b, _consts[17])) = uint8(i)
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	o = Fn648(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, g, p, q, e, d, h, r, s, t int32
	var u, f int32
	_, _, _ = l, o, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	if j == 0 {
		goto b
	}
	o = 12622612
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if g <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	e = p + q*(g-1)
d:
	d = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	h = 0
	if base.B2i32(base.B2i32(d == 123)&base.B2i32(l0 != 125)|base.B2i32(d == 91)&base.B2i32(l0 != 93) == h)&(base.B2i32(l0 == 41)|base.B2i32(d != 40)) == h {
		goto e
	}
	t = 12622612
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = u - 1
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	l = Fn527(m, k, 0, 8707041, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = -1
		goto a
	}
f:
	m.StepsLeft = b
	return 0
c:
	e = 0
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn663(m, d, r, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	f = -1
	goto a
}
func Fn668(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, e, b, g, h, i, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 10 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		e = d + 8
		b = f
	} else {
		e = l0
		b = c
	}
	if b == 0 {
		return 8510066
	}
	if b == 8 {
		g = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+16))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		return i + 16
	}
	j = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	return j
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn4544(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn4553(m, k, v, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = b
	return
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, k, l, h, s, n, f, t, i, j, o, p, d, g, u int32
	var v, q, e, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	if l3 != 0 {
		goto e
	}
	k = 2
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto g
	}
h:
	n = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	o = l2 - i
	p = 10
	if base.B2i32(p < o)|base.B2i32(o == p)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = d
	if l2 == g {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	q = (v - 48) & 255
	if 9 < uint32(q) {
		e = f
		goto a
	}
	d = d*10 + q
	g = g + 1
	goto i
e:
	k = 3
	goto f
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	z = Fn4544(m, l, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
g:
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((s-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	x = Fn4553(m, l, w, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto c
a:
	goto k
j:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u == 45 {
		goto l
	}
	if d < 0 {
		e = f
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0 - d
	goto m
d:
	m.StepsLeft = a
	return
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn4544(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn4553(m, k, v, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = b
	return
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, k, l, h, t, n, f, u, i, j, o, p, d, g int32
	var v, w, q, e, x, y, z, A, B int32
	_, _ = y, A
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s&64 != 0 {
		goto e
	}
	k = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto g
	}
h:
	n = c + 28
	f = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(u == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	o = l2 - i
	p = 10
	if base.B2i32(p < o)|base.B2i32(o == p)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	if l2 == g {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	q = (w - 48) & 255
	if 9 < uint32(q) {
		e = f
		goto a
	}
	d = d*10 + q
	g = g + 1
	goto i
e:
	k = 6
	goto f
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	A = Fn4544(m, l, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto c
g:
	if h != 45 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((t-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	y = Fn4553(m, l, x, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
a:
	goto k
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 45 {
		goto l
	}
	if d < 0 {
		e = f
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - d
	goto m
d:
	m.StepsLeft = b
	return
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, f, i, j, k, l, n, o, g, p int32
	_ = k
	m.StepsLeft = b - 1
	c = Fn4978(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l2 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, c, l3, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l1, l2)
	goto d
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, d, g, j, h, e, c, q, k, l, n, f, o, r, s int32
	var t, u, v, w int32
	_ = u
	p = *(*int32)(unsafe.Add(b, _consts[24]))
	if l2 != 0 {
		goto b
	}
	i = p
c:
	d = l0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	h = 0
	if base.B2i32(j == h)|base.B2i32(base.B2i32(l1 == -1)|base.B2i32(g < l1) == h) == h {
		goto e
	}
	m.StepsLeft = a
	return
b:
	i = l2
	goto c
e:
	m.StepsLeft = a - 1
	e = Fn10596(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	l = c + 16
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n + f
	if uint32(o) < uint32(n+e) {
		goto g
	}
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(l+e))) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn4559(m, i, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = d + 32
		g = g + 1
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(b, uint32(l+f))) = uint8(s)
	f = f + 1
	goto f
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o int32
	var p, q int64
	m.StepsLeft = b - 1
	e = Fn3272(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if h != 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, c, j, n, f, g, o, d, k, p, q, r, e, h int32
	i = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	j = l2 + 2
	base.MemoryFill(m, j, i, int32(108))
	n = 3
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(n)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == i {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		goto c
	}
	d = 108
d:
	if uint32(g) <= uint32(d) {
		e = g
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, k, 8, k, 19, 8583283, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = q
	h = r
a:
	if e != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = 0
	h = f
	goto a
c:
	d = 107
	goto d
e:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, j, h, e)
	goto g
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, p, q, r, s, t, l, n int32
	var o, u int32
	c = l1
	d = l2
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + e
	if d == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = d - 1
	if base.B2i32(g != 37)|base.B2i32(uint32(h) < 2) != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(i-48) < 10)|base.B2i32(uint32(i|32-97) < 6) == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 6) == 0 {
		goto a
	}
	k = c + 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	q = Fn847(m, p)
	b = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	m.StepsLeft = a - 1
	s = Fn847(m, r)
	b = m.M
	a = m.StepsLeft
	t = s + q<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(t)
	l = c + 2
	n = d - 3
d:
	o = 1
	c = l + o
	d = n
	e = e + o
	goto b
c:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
	m.StepsLeft = a
	return e
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(g)
	l = c
	n = h
	goto d
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, h, n, d, b, e, i, f, j, k, l, o int32
	g = l2 & 255
	m.StepsLeft = a - 1
	h = Fn4978(m, l1+1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = h
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(b) {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	if e == g {
		goto a
	}
	if e == 92 {
		goto e
	}
b:
	j = e
	k = b
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(j)
	l = 1
	d = d + l
	b = k + l
	goto d
c:
	m.StepsLeft = a
	return 0
g:
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(o)
	m.StepsLeft = a
	return h
a:
	goto g
e:
	i = b + 1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+i))))
	if base.B2i32(f == 92)|base.B2i32(f == g)&base.B2i32(l2 != 0) != 0 {
		j = f
		k = i
		goto f
	}
	goto b
	goto b
}
func Fn900(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, b, c, U, B, l, u, n, V, C, o, v, p, W, w, q int32
	var x, r, X, D, E, e, f, j, Y, s, y, Z, F, G, H, I int32
	var z, J, A, g, h, t, K, aa, L, N, i, O, ab, ac, ad, P int32
	var ae, Q, R, S, T int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b&3 == k)|base.B2i32(c == k) == k {
		goto e
	}
	e = b
	f = c
	j = base.B2i32(c != k)
b:
	if j == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(10 == Y)|base.B2i32(uint32(f) < 4) == 0 {
		goto f
	}
	J = e
	A = f
g:
	if A == 0 {
		goto c
	}
	g = J
	h = A
a:
	t = g
	K = h
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 10 == aa {
		goto i
	}
	L = 1
	N = K - L
	if N != 0 {
		t = t + L
		K = N
		goto h
	}
c:
	i = 0
j:
	if i != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < Q {
		T = 0
		goto l
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+b))) = uint8(R)
	S = R
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = b
l:
	m.StepsLeft = d
	return T
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U == 10 {
		goto n
	}
	B = 1
	l = c - B
	u = 0
	n = b + B
	if base.B2i32(n&3 == u)|base.B2i32(l == u) != 0 {
		e = n
		f = l
		j = base.B2i32(l != u)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V == 10 {
		g = n
		h = l
		goto a
	}
	C = 2
	o = c - C
	v = 0
	p = b + C
	if base.B2i32(p&3 == v)|base.B2i32(o == v) != 0 {
		e = p
		f = o
		j = base.B2i32(o != v)
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 10 {
		g = p
		h = o
		goto a
	}
	w = 3
	q = c - w
	x = 0
	r = b + w
	if base.B2i32(r&w == x)|base.B2i32(q == x) != 0 {
		e = r
		f = q
		j = base.B2i32(q != x)
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X == 10 {
		g = r
		h = q
		goto a
	}
	D = 4
	E = c - D
	e = b + D
	f = E
	j = base.B2i32(E != 0)
	goto b
n:
	g = b
	h = c
	goto a
f:
	s = e
	y = f
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	F = Z ^ 168430090
	G = -2139062144
	if (16843008-F|F)&G != G {
		g = s
		h = y
		goto a
	}
	H = 4
	I = s + H
	z = y - H
	if 3 < uint32(z) {
		s = I
		y = z
		goto o
	}
	J = I
	A = z
	goto g
i:
	i = t
	goto j
k:
	if i-b <= 0 {
		goto d
	}
	O = i - 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ab != 13 {
		goto d
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ac)
p:
	P = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = ae + (b - P)
	goto m
d:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ad)
	goto p
}
func Fn910(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, o, x, y, p int32
	e = 0
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	o = Fn908(m, d+16, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	y = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if y&64 != 0 {
		goto f
	}
	p = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	d = t
	goto b
f:
	p = 6
	goto g
}
func Fn917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g int32
	var h, b, e int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryFill(m, l1, int32(0), int32(144))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f&1 != 0 {
		c = 292
	} else {
		c = 438
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c | 32768
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = b
	e = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = 12
	return 0
}
func Fn952(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i int64
	var c, j, k, l, n, o int32
	d = 86400
	e = base.I64_div_s(l1, d)
	m.StepsLeft = b - 1
	Fn950(m, (l1-e*d)>>63+e, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	f = 86400
	g = base.I64_rem_s(l1, f)
	h = g>>63&f + g
	j = base.I32_wrap_i64(h)
	k = 60
	l = base.I32_rem_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(l)
	n = base.I32_div_u_s(j, int32(3600))
	i = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	o = base.I32_div_s(base.I32_wrap_i64(i*4294963696+h), k)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(o)
	m.StepsLeft = b
	return
}
func Fn958(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	o := m.M
	var a, b, e, l, c, f, g, h, d, i, j int64
	var k, n int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto a
	}
b:
	k = 9192832
c:
	l = int64(*(*int32)(unsafe.Add(o, uint32(k+base.I32_wrap_i64(l1)<<2))))
	c = 63
	f = a>>(uint(c)%64)&100 + a
	n = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	g = 7
	h = base.I64_rem_s(l+(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(n<<1))+6, g)
	d = h>>(uint(c)%64)&g + h
	if d == 0 {
		goto d
	}
	i = d
e:
	if l3 != 0 {
		goto f
	}
	j = d
g:
	return j
a:
	e = 0
	if base.B2i32(b == e)|base.B2i32(a != e) != 0 {
		k = 9192768
		goto c
	}
	goto b
d:
	i = 7
	goto e
f:
	j = i
	goto g
}
func Fn987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, j, f, g, h, i, r, s, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	c = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == l1 {
		goto a
	}
	if uint32(c) < uint32(d) {
		goto b
	}
	e = d
c:
	if 2 < uint32(e) {
		goto d
	}
	j = e
e:
	f = l0
	g = l1
	h = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto g
	}
	i = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[25]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[25]))))
	if k == l {
		f = f + i
		g = g + i
		h = h - i
		goto f
	}
	m.StepsLeft = a
	return k - l
a:
	m.StepsLeft = a
	return 0
b:
	e = c
	goto c
d:
	j = 2
	goto e
g:
	n = 2
	if uint32(n) < uint32(c) {
		goto h
	}
	o = c
i:
	p = 2
	if uint32(p) < uint32(d) {
		goto j
	}
	q = d
k:
	m.StepsLeft = a
	return o - q
h:
	o = n
	goto i
j:
	q = p
	goto k
}
func Fn989(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, o, p, q, r, h, s, e, i, f, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 16 {
		goto b
	}
	e = c
	i = g
c:
	if i <= 16 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn993(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	m.StepsLeft = b - 1
	q = Fn4987(m, 8589930)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		e = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	f = Fn993(m, e, e+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn4987(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = j - u
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v
	goto i
}
func Fn1026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, t, u, v, h, e, i, j, w, x, k, y, z, A, B int32
	var C, D, S, E, T, l, d, n, F, G, H, o, f, p, q, I int32
	var J, r, K, L, N, O, P, Q, U, R, V, s int32
	c = 9194272
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto b
	}
	l = -1
c:
	d = 9194272
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if n != 0 {
		goto e
	}
	s = -1
f:
	m.StepsLeft = a
	return base.B2i32(s < l) - base.B2i32(l < s)
g:
	c = c + 12
	goto a
b:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if t == 0 {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 0 {
		goto i
	}
	v = 1
	h = l0 + v
	e = g
	i = t - v
	j = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(i == w)|(base.B2i32(j != x)|base.B2i32(x == w)) != 0 {
		A = e
		B = j
		goto k
	}
	k = 1
	y = e + k
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if z != 0 {
		h = h + k
		e = y
		i = i - k
		j = z
		goto j
	}
	A = y
	B = 0
k:
	C = A
	D = B
l:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	E = D - S
m:
	if E != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(b, uint32(c+8)))
	l = T
	goto c
h:
	E = 0
	goto m
i:
	C = g
	D = 0
	goto l
n:
	d = d + 12
	goto d
e:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d+4))))
	if F == 0 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if G == 0 {
		goto p
	}
	H = 1
	o = l1 + H
	f = n
	p = F - H
	q = G
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(p == I)|(base.B2i32(q != J)|base.B2i32(J == I)) != 0 {
		N = f
		O = q
		goto r
	}
	r = 1
	K = f + r
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		o = o + r
		f = K
		p = p - r
		q = L
		goto q
	}
	N = K
	O = 0
r:
	P = N
	Q = O
s:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	R = Q - U
t:
	if R != 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(b, uint32(d+8)))
	s = V
	goto f
o:
	R = 0
	goto t
p:
	P = n
	Q = 0
	goto s
}
func Fn1046(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, x, r, s, d, y, e, g, f, h, i, t, j, k int32
	var l, n, z, A, u, v, o, B, w, C int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + p
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if uint32((x&223-65)&255) <= 25 {
		goto d
	}
	s = 1
	m.StepsLeft = a - 1
	d = Fn4986(m, s, c+s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	e = 9214064
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
d:
	r = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q + r
	c = c + r
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, d, p, c)
	goto f
h:
	m.StepsLeft = a - 1
	h = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	if d == f {
		goto i
	}
	if uint32(h) < uint32(i) {
		goto j
	}
	t = i
k:
	j = d
	k = f
	l = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto m
	}
	n = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[25]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[25]))))
	if u == v {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
	o = u - v
b:
	if o == 0 {
		goto n
	}
	w = g
o:
	e = e + 12
	g = w
	goto g
i:
	o = 0
	goto b
j:
	t = h
	goto k
m:
	o = h - i
	goto b
n:
	B = *(*int32)(unsafe.Add(b, uint32(e+8)))
	w = B
	goto o
}
func Fn1051(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1970
	} else {
	}
	c = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	} else {
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if d == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	} else {
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if e == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	} else {
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if f == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	} else {
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if g == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if h == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	} else {
	}
	return
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, j, k, l, n, h, o, f, i, d, p, q, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 16 {
		goto b
	}
	f = c
	i = g
c:
	if i <= 15 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn993(m, c+4, c+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966785
	m.StepsLeft = b - 1
	l = Fn4987(m, 8589984)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		o = *(*int32)(unsafe.Add(a, uint32(h)+12))
		f = h
		i = o
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn993(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(q)
	m.StepsLeft = b - 1
	r = Fn4987(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	goto e
}
func Fn1064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, j, c, k, l, n, o, p, q, r, s, f, t, g int32
	var u, v, d int32
	h = m.G0
	e = h - 16
	m.G0 = e
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto c
	default:
	}
	m.StepsLeft = a - 1
	p = Fn4439(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = p
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	r = Fn4385(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4533(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l0 - 8
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	if u == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1143(m, g, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = f
	goto a
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+228))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	c = Fn4388(m, l0, e+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		d = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	d = c
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, j, c, k, l, n, o, p, q, r, s, f, t, g int32
	var u, v, d int32
	h = m.G0
	e = h - 16
	m.G0 = e
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto c
	default:
	}
	m.StepsLeft = a - 1
	p = Fn4439(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = p
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	r = Fn4385(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4533(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l0 - 24
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u != 1 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1199(m, g, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = f
	goto a
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+228))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	c = Fn4388(m, l0, e+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		d = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	d = c
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1077(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, f, n, d, o, p, g, q, h, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1075(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 12
	l = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = l
	f = 7
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0-f))))
	*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if d != 0 {
		goto b
	}
c:
	g = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-g))))
	*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(q)
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c-4))) = d
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	goto g
d:
	m.StepsLeft = b - 1
	r = Fn978(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = r
	goto e
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, f, c, d, g, h, i, e, j, k, r, s, t, l, n int32
	var o int32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch p - 1 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	m.StepsLeft = a - 1
	s = Fn4417(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	o = s
g:
	m.StepsLeft = a
	return o
b:
	l = 0
	if l3 == l {
		o = l
		goto g
	}
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return n
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if r == 1937334628 {
		goto b
	}
	goto a
e:
	c = l1 + 16
	d = 8409665
	g = 6
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h == i {
		goto i
	}
	k = h - i
j:
	if k != 0 {
		goto a
	}
	goto b
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	f = q - 100
	if 21 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&2130485 != 0 {
		goto b
	}
	goto a
i:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto h
	}
	k = 0
	goto j
f:
	m.StepsLeft = a
	return 0
}
func Fn1144(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, c, i, q, j, k, r, s, d, h, e, t int32
	var u, v, w, l, x int32
	m.StepsLeft = a - 1
	f = Fn4385(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	p = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = o
	c = p
	i = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q&4 != 0 {
		goto f
	}
	j = c + 24
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r != 12 {
		d = c
		h = j
		e = k
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	d = s
	h = j
	e = k
c:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4536(m, l0, e, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if w == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = x + 1
a:
	g = g - 1
	c = h
	i = e
	goto d
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
f:
	d = c
	h = c + 16
	e = i
	goto c
}
func Fn1145(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var q, a, e, f, d, g, h, i, r, j, k, l, s, t int32
	var n, o, p int64
	q = m.G0
	a = q - 16
	m.G0 = a
	if l0 < 0 {
		e = 45
	} else {
		e = 43
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = e
	n = base.I64_rem_s(l0, int64(60))
	f = base.I32_wrap_i64(n)
	d = 31
	g = f >> (uint(d) % 32)
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = f ^ g - g
	o = 3600
	p = base.I64_div_s(l0, o)
	h = base.I32_wrap_i64(p)
	i = h >> (uint(d) % 32)
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = h ^ i - i
	r = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(l0-p*o)), int32(60))
	j = base.I32_extend16_s(r)
	k = j >> (uint(d) % 32)
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = j ^ k - k
	if n == 0 {
		l = 8602862
	} else {
		l = 8602874
	}
	m.StepsLeft = b - 1
	s = Fn4447(m, 0, l, a)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return s
}
func Fn1184(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, e, j, k, l, n, o, p, d, q int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	j = Fn710(m, g, e, 8513297, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1185(m, l, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, c, n, o, p, q, r, s, t, e, f, u, v, g int32
	var h, w, x, y, z, i, j, A int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = d - 32
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d-28)))
	m.StepsLeft = b - 1
	r = Fn718(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t - 8
	m.StepsLeft = b - 1
	f = Fn972(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, v, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1133(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	w = Fn4987(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = w
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = z
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = j
	goto g
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, n, o, p, q, r, d, f, s, t, g, h, u int32
	var v, w, x, i, j, y int32
	_ = p
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e - 20
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-28)))
	m.StepsLeft = b - 1
	p = Fn718(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = r - 8
	m.StepsLeft = b - 1
	f = Fn972(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, t, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = j
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
d:
	m.StepsLeft = b - 1
	u = Fn4987(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = u
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x
	goto e
}
func Fn1316(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, d, l, f, n, o, g, h, i, j int32
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	g = o
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	i = h
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	m.StepsLeft = b
	return j
a:
	i = 1
	j = -1
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto f
	}
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(n)
	g = d
	h = 262
	goto c
e:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, f, k, c)
	goto g
}
func Fn1337(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[27]))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn1316(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn1315(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[27]))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 16
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 8, 8693215, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 8, 8539711, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn1343(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, q, r int32
	_ = q
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8607212, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[27]))
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if l == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn1345(m, d, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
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
	goto b
d:
	m.StepsLeft = a - 1
	n = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a - 1
	Fn421(m, 1, 506, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, j, k, A, B, c, C, s, D, l, E, n, o, t, F int32
	var p, u, v, G, H, g, w, I, q, d, h, i, J, K, L, e int32
	var f, N, x, O, P, r int32
	_, _, _ = C, I, K
	m.StepsLeft = a - 1
	y = Fn1424(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		r = 0
		goto b
	}
	j = 0
	k = 8477598
	A = int32(*(*int8)(unsafe.Add(b, _consts[29])))
	m.StepsLeft = a - 1
	B = Fn10582(m, 8608688, A, 4)
	b = m.M
	a = m.StepsLeft
	if B == j {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	C = base.B2i32(c == 114)
	if c == 114 {
		goto e
	}
	s = 268435456
f:
	m.StepsLeft = a - 1
	D = Fn10587(m, k, 43)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto g
	}
	l = s
h:
	m.StepsLeft = a - 1
	E = Fn10587(m, k, 120)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto i
	}
	n = l
j:
	if c == 114 {
		goto k
	}
	o = n | 4096
l:
	if c == 119 {
		goto m
	}
	t = o
n:
	F = m.G0
	p = F - 16
	m.G0 = p
	m.StepsLeft = a - 1
	u = Fn10440(m, l0, p+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	v = -1
	if u == v {
		goto o
	}
	G = *(*int32)(unsafe.Add(b, _consts[31]))
	m.StepsLeft = a - 1
	H = Fn10436(m, u, G, t|base.B2i32(c == 97))
	b = m.M
	a = m.StepsLeft
	g = H
p:
	m.G0 = p + 16
	if g < 0 {
		q = j
		goto c
	}
	m.StepsLeft = a - 1
	w = Fn10536(m, g, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		q = w
		goto c
	}
	m.StepsLeft = a - 1
	I = Fn10426(m, g)
	b = m.M
	a = m.StepsLeft
	q = 0
c:
	d = q
q:
	if base.B2i32(l1 == j)|base.B2i32(d == 0) != 0 {
		r = d
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn1429(m, l0, h, h, h, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	e = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	x = f + 16
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(e+x))) = uint8(O)
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = d
b:
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, _consts[30])) = 28
	d = 0
	goto q
e:
	s = 67108864
	goto f
g:
	l = 335544320
	goto h
i:
	n = l | 16384
	goto j
k:
	o = n
	goto l
m:
	t = o | 32768
	goto n
o:
	*(*int32)(unsafe.Add(b, _consts[30])) = 44
	g = v
	goto p
r:
	m.StepsLeft = a - 1
	K = Fn10545(m, d)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
s:
	base.MemoryCopy(m, x, i, e)
	goto t
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, k, l, e, c, f, n, g int32
	if 3 <= uint32(l1-270) {
		goto a
	}
	g = 273 - l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	m.StepsLeft = b
	return
a:
	d = l3&-8 + 24
	h = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if h == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn4978(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	e = 22
	c = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	f = c + 16
	if l3 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(n)
	g = 262
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4928(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 150
		c = i
		goto e
	}
d:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, f, l2, l3)
	goto g
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, d, l, n, e, o, f int32
	g = l1
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, _consts[33])) = c + 8
	m.StepsLeft = a - 1
	i = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn1432(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
	d = -1
c:
	if d != -1 {
		goto d
	}
	f = -1
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, _consts[34])) = l0
	*(*int32)(unsafe.Add(b, _consts[35])) = l0
	*(*int32)(unsafe.Add(b, _consts[36])) = l0 + i
	d = 0
	goto c
d:
	*(*uint8)(unsafe.Add(b, _consts[32])) = uint8(g)
	m.StepsLeft = a - 1
	l = Fn1437(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	e = 0
g:
	m.StepsLeft = a - 1
	Fn1431(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = e
	goto e
f:
	e = -1
	goto g
}
func Fn1484(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, c, r, h, s, i, j, k, l, t, n int32
	var u, d, o float64
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn699(m, c, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		o = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn672(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	if uint64(base.I64_reinterpret_f64(o)&9223372036854775807) < 9218868437227405312 {
		goto f
	}
	n = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = n
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*float64)(unsafe.Add(b, uint32(c)))
	o = u
	goto b
f:
	n = 3
	goto g
}
func Fn1519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, k, l, n, e, o, p, f, q, r int32
	_, _, _ = i, l, q
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 8
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 2504 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1699(m, l0+d, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if p&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	q = Fn4551(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = d + 4
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	i = Fn4551(m, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	l = Fn4551(m, l1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = 6
	goto e
}
func Fn1533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b int32
	var d, r, c, h, i, e, j, k, l, n, o, p, f, s, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = 32
	h = 1132846948
	i = int64(uint64(d) >> (uint(c) % 64))
	e = 4294967295
	j = 2681009733
	k = d & e
	l = j * k
	n = int64(uint64(l)>>(uint(c)%64)) + j*i
	o = k*h + n&e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d*2549297995355413924 + r*4865540595714422341 + h*i + int64(uint64(n)>>(uint(c)%64)) + int64(uint64(o)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = l&e | o<<(uint(c)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	f = p + 1442695040888963407
	*(*int64)(unsafe.Add(a, uint32(l1))) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = s + base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(p))) + 6364136223846793005
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_rotr(g^f, int64(uint64(g)>>58))
	m.G0 = b + 16
	return
}
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, k, l, f, g, n, o, h, p, q, i, r, s int32
	var t, u int64
	_, _ = n, r
	j = m.G0
	c = j - 32
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	d = c + 24
	m.StepsLeft = b - 1
	e = Fn1699(m, d, 8)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto b
	}
	f = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	g = c + 8
	m.StepsLeft = b - 1
	n = Fn4551(m, l1, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	m.StepsLeft = b - 1
	h = Fn1699(m, d, 8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if q&64 != 0 {
		goto d
	}
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	r = Fn4551(m, l1, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
b:
	f = 6
	goto c
d:
	i = 6
	goto e
}
func Fn1536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, D, f, E, c, o, F, G, H, p, I, q, J, r, s, i int32
	var K, L, g, N, k, O, t, u, P, v, h, j, l, w, x, y int32
	var z, n, A, B, C, Q, e int32
	var R, S int64
	d = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E != 2 {
		e = d
		goto a
	}
	c = d
	o = f - 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 2 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F&4 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (J|c)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	i = s + q
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == K {
		goto i
	}
j:
	r = i + 12
	goto h
k:
	if g == 0 {
		e = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if N != 6 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 16 {
		e = d
		goto a
	}
	t = 1
	u = o + 8
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(P) >> (uint(t) % 32))
	h = 0
	j = k + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == v {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	w = l & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = z & 223
	A = n - 65 ^ (n - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 31
	Q = n + A>>(uint(C)%32)&217 - 16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(Q)
	h = h + 1
	j = j + 2
	goto l
d:
	goto k
b:
	g = 0
	goto d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(G) <= uint32(c) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		g = p
		goto d
	}
	goto b
i:
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if L == 0 {
		g = i
		goto d
	}
	goto j
m:
	if uint32(v) <= uint32(h) {
		c = c + t
		o = u
		goto e
	}
	e = d
	goto a
c:
	goto m
}
func Fn1544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, D, d, o, E, F, G, p, H, q, I, r, s, h, J, K int32
	var f, L, k, N, t, u, O, v, g, i, l, w, x, y, z, n int32
	var A, B, C, P, j, c int32
	var Q, R, S, T int64
	e = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D != 4 {
		c = e
		goto a
	}
	d = e
	o = l0 - 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 4 {
		goto f
	}
	j = 1
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		c = j
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if R != 0 {
		c = j
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		c = j
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		c = j
		goto a
	}
	c = 0
a:
	m.StepsLeft = b
	return c
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if E&4 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (I|d)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	h = s + q
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == J {
		goto i
	}
j:
	r = h + 12
	goto h
k:
	if f == 0 {
		c = e
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N != 16 {
		c = e
		goto a
	}
	t = 1
	u = o + 8
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(O) >> (uint(t) % 32))
	g = 0
	i = k + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == v {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	w = l & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = z & 223
	A = n - 65 ^ (n - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 31
	P = n + A>>(uint(C)%32)&217 - 16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(P)
	g = g + 1
	i = i + 2
	goto l
d:
	goto k
b:
	f = 0
	goto d
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(F) <= uint32(d) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = G + d<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if H != 0 {
		f = p
		goto d
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if K == 0 {
		f = h
		goto d
	}
	goto j
m:
	if uint32(v) <= uint32(g) {
		d = d + t
		o = u
		goto e
	}
	c = e
	goto a
c:
	goto m
}
func Fn1545(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, j, k, l, n, d, e, f, g, h, w, x, y, z, A, p int64
	var q, r, s, t, B, u, o, C, v int64
	var i int32
	c = 0
	j = c
	k = c
	l = c
	n = c
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 4 {
			d = 0
			e = j
			f = k
			g = l
			h = n
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if d == 64 {
					break
				}
				w = *(*int64)(unsafe.Add(a, uint32(l1+i<<3)))
				if base.B2i32(int64(uint64(w)>>(uint(d)%64))&1 == 0) == 0 {
					x = *(*int64)(unsafe.Add(a, uint32(l0)))
					y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
					z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
					A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
					p = A ^ e
					q = x ^ f
					r = y ^ g
					s = z ^ h
				} else {
					p = e
					q = f
					r = g
					s = h
				}
				t = *(*int64)(unsafe.Add(a, uint32(l0)))
				B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				u = t ^ B
				o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u ^ o
				C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				v = o ^ C
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(v, int64(45))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ o<<17
				*(*int64)(unsafe.Add(a, uint32(l0))) = t ^ v
				d = d + 1
				e = p
				f = q
				g = r
				h = s
				continue
				break
			}
			j = e
			k = f
			l = g
			n = h
			i = i + 1
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = b
	return
}
func Fn1670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, l, f, n, g, o int32
	var d int64
	if l2 < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l2 - 1
	d = base.I64_extend_i32_u(l2) - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[37]))
	if l != 0 {
		goto a
	}
	if base.I64_extend_i32_s(e) != d {
		goto d
	}
e:
	c = c - 1
	d = d - 1
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	f = l1 + c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = e + l1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(o)
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(n)
	goto e
}
func Fn1681(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, l, d, n, o, p, q, f, r int32
	var g, s, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e-12)))
	l = *(*int32)(unsafe.Add(b, uint32(e-16)))
	d = 0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[37]))
	if p != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(b, uint32(c)))
	h = s<<(uint(base.I64_extend_i32_u(d<<3))%64) | g
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = q + d
	if uint32(f) < 8 {
		d = f
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(h)>>11)), float64(1.1102230246251565e-16))
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, v, i, w, j, k, x, y, l, n, o, p, q int32
	var r, s int32
	var t, u, z, c, d float64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn288(m, f+16, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == 0 {
		goto c
	}
	k = j
	u = t
d:
	m.StepsLeft = b - 1
	z = Fn288(m, k+16, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = u
	d = z
e:
	if base.F64_lt(c, d) != 0 {
		goto f
	}
	l = 1
g:
	if base.F64_ne(c, d) != 0 {
		goto h
	}
	n = 0
i:
	o = n
j:
	p = e - o
	if p != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
l:
	m.StepsLeft = b
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = t
	d = base.F64_convert_i32_s(y)
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		k = h
		u = base.F64_convert_i32_s(g)
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v < g {
		goto m
	}
	i = -1
n:
	o = i
	goto j
m:
	i = 1
	goto n
a:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto g
h:
	n = l
	goto i
k:
	s = p
	goto l
}
func Fn1771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, u, f, g, j, v, h, w, k, l, n, x, i, o int32
	var y, c, d, p, z, A, q, B, C, D, E, F, G, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t == 7 {
		goto e
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	if g == f {
		i = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == 1 {
		n = j
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn3189(m, g)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 1 {
	case 0:
		n = h
		goto d
	case 1:
		goto f
	default:
		i = f
	}
c:
	o = i
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, 8584012, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(p) < 2 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p - 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = A
i:
	m.StepsLeft = b - 1
	B = Fn4533(m, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = u
	goto j
d:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = x + 16
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k != 0 {
		goto k
	}
	l = 8496529
l:
	o = l
	goto g
k:
	l = k + 16
	goto l
a:
	m.StepsLeft = b
	return 0
h:
	q = d
	goto i
}
func Fn1780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, i, j, b, c, f, k, g, l, d int32
	h = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	b = 0
	c = i
	f = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(e, uint32(c+8))))
	if k == 0 {
		d = b
		goto a
	}
	if b == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4702(m, b, c)
	e = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	if g <= 0 {
		d = b
		goto a
	}
f:
	d = c
a:
	b = d
	c = c + (h<<1&8 ^ 24)
	f = f - 1
	goto b
c:
	m.StepsLeft = a
	return b
d:
	m.StepsLeft = a
	return 0
e:
	if g < 0 {
		goto f
	}
	d = b
	goto a
}
func Fn1922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, q, r, h, i, j, s, k, l, n, o, t, c int32
	var u, p, v int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	if e == 0 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto a
	default:
	}
	h = 1
	i = l0 + 48
	m.StepsLeft = a - 1
	j = Fn693(m, i, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 2 {
		goto e
	}
	k = i
	l = 9
	n = 2
	o = h
f:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[39]))
	if c != 0 {
		goto g
	}
	p = 8
h:
	v = *(*int32)(unsafe.Add(b, uint32(u+p)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
e:
	c = base.B2i32(j != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn671(m, g, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = g
		l = f
		n = d
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	p = 140
	goto h
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, d, f, k, h, e, l, n, o, i, p, q, r int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g << 3
	f = g
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if !(uint32(f) < uint32(k)) {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h+d+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(d+i)))
	m.StepsLeft = b - 1
	q = Fn4536(m, l2, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = d + 8
	f = f + 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	i = h
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn2003(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, f, l, e, n, g, h, o, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = j
	f = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if q&1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+33)) = uint8(n)
	g = 0
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = g
	h = *(*int32)(unsafe.Add(b, uint32(e)+40))
	if h == g {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2004(m, h, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = d + (i<<1&8 ^ 24)
	f = f - 1
	goto c
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2006(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, o, p, q, g, f, r, s int32
	var t, u, v int32
	_ = u
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	d = -20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[40])))
	m.StepsLeft = a - 1
	n = Fn1993(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	d = d + 4
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, _consts[41]))
	if uint32(e) <= 4 {
		goto g
	}
	g = 8481039
h:
	m.StepsLeft = a - 1
	f = Fn269(m, p, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = s + 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	u = Fn4551(m, t, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[42])))
	g = q
	goto h
}
func Fn2009(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, f, n, o, p, q, g, r, c, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		m.StepsLeft = b - 1
		Fn670(m)
		a = m.M
		b = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	d = 0
	e = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	f = l - 2
	if f != -1 {
		if e&1 == 0 {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[44]))
			if n == 0 {
				c = d
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[45]))
				if o != f {
					c = d
				} else {
					p = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
					c = p
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[44]))
		g = 0
		if e&base.B2i32(q != g) == g {
			c = d
		} else {
			r = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
			c = r
		}
	}
	if c&1 != 0 {
		h = 3
	} else {
		h = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	m.StepsLeft = b
	return
}
func Fn2021(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, y, k, e, z, l, n, o, p, A, B, f, C, D, E int32
	var c, g, d, q, r, s, t, u, F, G, v, H, w, h, I, x int32
	var J, K, L, N int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 7 {
		goto f
	}
	l = 9
	n = e
	o = 1
	p = 6
g:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if B != 7 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	C = *(*int32)(unsafe.Add(b, uint32(f)+8))
	D = *(*int32)(unsafe.Add(b, uint32(f)+16))
	E = *(*int32)(unsafe.Add(b, uint32(f)+20))
	c = D
	g = E
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto i
	}
	q = 8
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+q))))
	if r != q {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	u = *(*int32)(unsafe.Add(b, _consts[47]))
	if t != u {
		goto k
	}
	v = s
l:
	H = *(*int32)(unsafe.Add(b, uint32(v-8)))
	w = int32(int64(d) | int64(int32(1)<<(uint(H-1)%32)))
m:
	c = c + (C<<1&8 ^ 24)
	g = g - 1
	d = w
	goto h
e:
	j = 1
	m.StepsLeft = a - 1
	Fn671(m, j, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		l = j
		n = k
		o = 0
		p = k
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8443300, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = 0
	goto c
i:
	h = d
	goto c
j:
	if r == 0 {
		w = d
		goto m
	}
	goto b
k:
	m.StepsLeft = a - 1
	F = Fn4717(m, t, u)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	v = G
	goto l
n:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = I - 56
	m.StepsLeft = a - 1
	J = Fn2023(m, x, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J|base.B2i32(i == 1) == 0 {
		goto o
	}
d:
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn2024(m, x, l0 - -64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, r, s, l, t, n, u, o, d, e, f, g, h, v int32
	var w, p, q, x, i int32
	j = 0
	k = 16
	m.StepsLeft = a - 1
	c = Fn2060(m, l0+k, l1+k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		i = j
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(s) <= 12 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != u {
		p = -1
		goto c
	}
	o = 16
	d = c + o
	e = l1 + o
	f = 0
	g = n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		p = f
		goto c
	}
	h = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	d = d + h
	e = e + h
	f = f | (v ^ w)
	g = g - h
	goto f
b:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l&64 != 0 {
		i = j
		goto b
	}
	if l&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto d
	}
	if q&128 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	i = base.B2i32(p == 0)
	goto b
c:
	goto h
i:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn2066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, h, i, j, k, d, l, e, n, f, a int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g != 60 {
		a = c
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
		if h != 36 {
			a = c
		} else {
			i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
			if i != 50 {
				a = c
			} else {
				j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
				if j != 121 {
					a = c
				} else {
					k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+19)))
					if k != 36 {
						a = c
					} else {
						d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
						if 9 < uint32((d-48)&255) {
							a = c
						} else {
							l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+21)))
							e = l - 48
							if 9 < uint32(e&255) {
								a = c
							} else {
								n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+22)))
								if n != 36 {
									a = c
								} else {
									f = e&255 + (d*10+32)&254
									*(*int32)(unsafe.Add(b, uint32(l1))) = f
									a = base.B2i32(uint32(f-4) < 28)
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn2134(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, u, e, v, w, l, x, f, g, n, y, h, z, o int32
	var p, q, A, i, r, B, s, C, j, D, d int32
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if u != 9 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if w != x {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+84)))
	if C&64 != 0 {
		d = s
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8589491, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8589491, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	if g == f {
		i = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 1 {
		q = n
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn3189(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 1 {
	case 0:
		q = h
		goto d
	case 1:
		goto g
	default:
		i = f
	}
c:
	r = i
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4472(m, 8588402, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = A + 16
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto i
	}
	p = 8496529
j:
	r = p
	goto h
i:
	p = o + 16
	goto j
}
func Fn2140(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, f, h, o, p, i, g, d, e, q, j, r int32
	k = m.G0
	c = k - 4096
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[49]))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(o+1) {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn10590(m, c, f)
	b = m.M
	a = m.StepsLeft
	i = p
f:
	g = i
a:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
b:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
h:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	h = Fn10592(m, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[30])) = 48
	g = 0
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[30])) = 68
	g = 0
	goto a
g:
	m.StepsLeft = a - 1
	d = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(d+j))) = uint8(r)
	goto b
i:
	base.MemoryCopy(m, j, c, d)
	goto j
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, e, j, k, l, n, o, f, p, q int32
	var r, s int64
	_ = k
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(e)
	r = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = s
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	k = Fn3207(m, j, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, e, k, l, c, n, g, h, i, o, j int32
	var p int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	j = 1
c:
	m.StepsLeft = b
	return j
a:
	d = 0
	e = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 9406752
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, k, 16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		d = c
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	g = 0
	if d == g {
		j = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	goto h
}
func Fn2212(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, k, l, n, o, p, q, f int32
	var r int64
	g = m.G0
	e = 16
	c = g - e
	m.G0 = c
	h = 9406752
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8686402
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8686401
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	f = 1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	f = 0
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	n = Fn2202(m, d, c+8, 9406752)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, 9406752, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, l, e, n, d, o, j, k, f int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == c {
		f = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		f = c
		goto a
	}
	if g != h {
		goto b
	}
c:
	f = 1
a:
	m.StepsLeft = a
	return f
b:
	i = h - g
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, i)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if e == 0 {
		f = c
		goto a
	}
	d = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != i {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int32)(unsafe.Add(b, uint32(l1))) = e + i
	goto c
d:
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(o+d))))
	if uint32((j-65)&255) < 26 {
		goto g
	}
	k = j
h:
	*(*uint8)(unsafe.Add(b, uint32(e+d))) = uint8(k)
	d = d + 1
	goto e
g:
	k = j | 32
	goto h
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, d int32
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
		d = b
	}
d:
	m.StepsLeft = a
	return d
e:
	d = 0
	goto d
b:
	m.StepsLeft = a
	return l2
c:
	m.StepsLeft = a - 1
	c = Fn2258(m, l0, b, l2)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn2253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, u, v, w, x, y, z, A, B, l, g, c, n, d, r int32
	var C, h, s, f, i, D, j, E, t, k, F, G, e, H, I, J int32
	var K, L, o int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = l1
	x = 9406752
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, x, 4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if g == 0 {
		o = p
		goto c
	}
	c = 1
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	r = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	if base.B2i32(g == r)|base.B2i32(n == r)|base.B2i32(uint32(d) <= uint32(n)) != 0 {
		e = c
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(s)
	f = h + 12
	m.StepsLeft = b - 1
	i = Fn2236(m, f, n, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == s)|base.B2i32(uint32(d) <= uint32(i)) != 0 {
		e = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2233(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn2236(m, f, i+1, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(uint32(d) <= uint32(j)) != 0 {
		e = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E != 46 {
		e = c
		goto a
	}
	t = 1
	m.StepsLeft = b - 1
	Fn2233(m, f, g+t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn2236(m, f, j+t, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(uint32(d) <= uint32(k)) != 0 {
		e = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2233(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn2236(m, f, k+1, d)
	a = m.M
	b = m.StepsLeft
	if G != d {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2233(m, f, g+3)
	a = m.M
	b = m.StepsLeft
	e = 0
a:
	m.G0 = h + 16
	if e == 0 {
		o = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, 9406752, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 0
	o = c
c:
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b
	return 0
}
func Fn2277(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	m.StepsLeft = b - 1
	Fn2216(m, l0, l1, 9406752)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9406752, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
b:
	if 64 <= uint32(l1) {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, 9406752, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e != k {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, 9406752, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, n, h, i, o, p, q, c, j, r, s, d, e, t int32
	var u, v, f int32
	_ = u
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = h + 16
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	p = Fn2230(m, l0, i, i+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	j = 12710952
	switch c {
	case 0:
		f = c
		goto b
	case 1:
		goto f
	default:
	}
	if c != 12 {
		goto g
	}
	d = j
	e = 8404931
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn506(m, t, e, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = -1
b:
	m.StepsLeft = a
	return f
d:
	g = 0
	m.StepsLeft = a - 1
	l = Fn2230(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	r = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = -1
		goto b
	}
	d = 12710928
	e = 8482273
	goto c
f:
	d = j
	e = 8591262
	goto c
}
func Fn2283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var n, c, d, b, o, g, e, h, i, j, p, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = l0
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < 2 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if o == 48 {
		goto c
	}
	if 11 < uint32(b) {
		l = -1
		goto d
	}
	e = b
e:
	if e != 0 {
		goto f
	}
g:
	h = c + 4
	i = 0
	*(*uint8)(unsafe.Add(f, uint32(h+e))) = uint8(i)
	m.StepsLeft = a - 1
	j = Fn10579(m, h, i, 10)
	f = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	if j < 0 {
		goto i
	}
	k = j
j:
	l = k
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
b:
	e = base.B2i32(l1 != 0)
	goto e
c:
	g = 1
	d = d + g
	b = b - g
	goto a
f:
	base.MemoryCopy(m, c+4, d, e)
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	k = -1
	goto j
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2278(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = 1
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if i == 0 {
		g = h
		goto b
	}
	c = i - f
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(n)
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	base.MemoryCopy(m, j, f, c)
	goto e
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2278(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = 1
	f = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if f == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if i == 0 {
		g = h
		goto b
	}
	c = i - f
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(n)
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	base.MemoryCopy(m, j, f, c)
	goto e
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2278(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = 1
	f = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if f == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if i == 0 {
		g = h
		goto b
	}
	c = i - f
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(n)
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	base.MemoryCopy(m, j, f, c)
	goto e
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n, o, p, q, r, s int32
	var t, u, v int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	f = *(*int32)(unsafe.Add(a, uint32(k+l2<<3+24)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	t = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, s, l3, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[54])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	m.StepsLeft = b - 1
	Fn3233(m, n+16, q+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var n, e, f, g, b, d, h, i, o, c, j, k int32
	if uint32(l1+4) < uint32(l2) {
		n = m.G0
		e = n - 16
		if l0 < 0 {
			f = 45
		} else {
			f = 43
		}
		*(*uint8)(unsafe.Add(l, uint32(l1))) = uint8(f)
		g = l0 >> 31
		b = l0 ^ g - g
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = 10
			i = base.I32_div_u_s(b, h)
			o = b - i*h | 48
			*(*uint8)(unsafe.Add(l, uint32(d+e+14))) = uint8(o)
			c = d - 1
			if 9 < uint32(b) {
				b = i
				d = c
				continue
			}
			break
			break
		}
		j = 0 - c
		if j != 0 {
			base.MemoryCopy(m, l1+1, c+e+15, j)
		} else {
		}
		k = 1 - c
	} else {
		k = 0
	}
	m.StepsLeft = a
	return k
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, d, b, c, e, i, j, h int32
	if l0 != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	j = 48
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(j)
	h = 1
c:
	m.StepsLeft = a
	return h
a:
	if l3 != 0 {
		goto d
	}
	g = 9408464
e:
	d = l0
	b = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	c = l0
	e = b + (l1 - 1)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		h = b
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(f, uint32(g+c&15))))
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(i)
	c = int32(uint32(c) >> 4)
	e = e - 1
	goto h
d:
	g = 9408496
	goto e
g:
	d = int32(uint32(d) >> 4)
	b = b + 1
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn2376(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 65510 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 40891 {
		goto c
	}
	if uint32(l0) < 57344 {
		a = 65535
		goto a
	}
	if l0 == 65510 {
		a = 65535
		goto a
	}
	b = 12411008
	c = -114688
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-164) < 942 {
		goto d
	}
	if uint32(l0) <= 7742 {
		a = 65535
		goto a
	}
	b = 12344704
	c = -15486
	goto b
d:
	b = 12342816
	c = -328
	goto b
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, f, g, h, d, e, i, j, x, y, k, z, l, n, A, o int32
	var B, C, c, p, q, D, E, r, F, s, t, G, u, H, I, J int32
	var v int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = w
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= 65535 {
		goto d
	}
	if uint32(g) < uint32(h+4) {
		goto a
	}
	e = int32(uint32(d-65536)>>10) | 55296
	if l1 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l+A))) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o+B))) = uint8(C)
f:
	c = d&1023 | 56320
g:
	if l1 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+G))) = uint8(c)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + t
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u+H))) = uint8(I)
i:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = J + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	f = v
	goto b
j:
	m.StepsLeft = b
	return 15
c:
	m.StepsLeft = b
	return 0
a:
	goto j
d:
	if uint32(h+2) <= uint32(g) {
		c = d
		goto g
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(k+z))) = uint8(e)
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p+D))) = uint8(E)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(c)
	goto i
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, k, h, i, j, e int32
	if uint32(l3) <= 127 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(c+2) {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn10694(m, l3, -127488, 12339280, 65511, 63744, 12268800, 55204, -16426, 12258656, 8212, -322, 12256752, 945, 161, 13277)
	a = m.M
	b = m.StepsLeft
	if d == 65535 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	f = 190
	g = base.I32_div_u_s(d&65535, f)
	k = g - 127
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	h = d - g*f + 65
	i = 2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(h)
	e = i
a:
	m.StepsLeft = b
	return base.I32_extend8_s(e)
b:
	h = l3
	i = 1
	goto e
c:
	e = 254
	goto a
d:
	e = 255
	goto a
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, e, i, j, k, f, g, l, h int32
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b) {
		h = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= i {
		goto d
	}
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = k | 63232
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l+g<<2))) = f
	goto c
a:
	m.StepsLeft = c
	return h
f:
	h = 15
	goto a
b:
	goto f
d:
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = j
	goto e
}
func Fn2555(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, c, j, f, d int32
	if l0 == 0 {
		goto b
	}
	if l0 == 0 {
		d = 3
		goto a
	}
	g = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(e)
	m.StepsLeft = b - 1
	c = Fn2322(m, 32768)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		d = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1024
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 32768
	d = f
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 3
c:
	m.StepsLeft = b
	return 0
}
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, h, e, o, f, p, q, i, j, k, r, l, s, t int32
	var g int32
	c = 0
	if l3 == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(d) {
		g = c
		goto a
	}
	h = l3 + d + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(o) < uint32(h) {
		goto c
	}
	i = e
	j = d
d:
	k = j + i
	if l3 != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = r + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l))) = uint8(t)
	g = k
a:
	m.StepsLeft = b
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
c:
	m.StepsLeft = b - 1
	f = Fn2360(m, l1, e, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	if f == 0 {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = f
	j = q
	goto d
g:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, k, l2, l3)
	goto f
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, l, g, n, o, d, e, h, i, c, p, q, r, s, f int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.I32_rem_u_s(k*(g*g)+l2, n)
	d = l0 + o<<4 + 16
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == e {
		f = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 == i {
		goto d
	}
	if uint32(l2) < uint32(i) {
		f = e
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d = l0 + s<<4
	goto c
f:
	m.StepsLeft = b
	return f
a:
	goto f
d:
	c = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto h
	}
b:
	if base.B2i32(uint32(l2) <= uint32(c)) == 0 {
		goto e
	}
	f = d
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[57]))))
	if p == r {
		c = c + 1
		goto g
	}
	goto b
	goto b
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, i, c, e, r, f, s, t, u, v, d, j, k, l int32
	var w, x, y, z, A, n, o, B, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto d
	}
	c = 8762000
	e = 0
e:
	m.StepsLeft = b - 1
	Fn2586(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch s {
	case 0, 5:
		d = f
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.B2i32(v == 7)
b:
	if d != 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	k = l0 + 32
	if e != 0 {
		goto i
	}
	l = j
j:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn2599(m, c, c+e, k, y, 10332832, 32, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
l:
	o = n
m:
	if o != 0 {
		goto n
	}
	p = 0
o:
	m.StepsLeft = b
	return p
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 8762000
q:
	c = i
	e = h
	goto e
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		d = f
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto c
	}
	d = f
	goto b
h:
	o = 0
	goto m
i:
	l = c
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn2636(m, l2, 8552053)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, i, c, e, r, f, s, t, u, v, d, j, k, l int32
	var w, x, y, z, A, n, o, B, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto d
	}
	c = 8762000
	e = 0
e:
	m.StepsLeft = b - 1
	Fn2586(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch s {
	case 0, 5:
		d = f
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.B2i32(v == 7)
b:
	if d != 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	k = l0 + 40
	if e != 0 {
		goto i
	}
	l = j
j:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn2599(m, c, c+e, k, y, 10332832, 32, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
l:
	o = n
m:
	if o != 0 {
		goto n
	}
	p = 0
o:
	m.StepsLeft = b
	return p
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 8762000
q:
	c = i
	e = h
	goto e
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		d = f
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto c
	}
	d = f
	goto b
h:
	o = 0
	goto m
i:
	l = c
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn2636(m, l2, 8570862)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn2697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, g, j, c, k, l, n, o, p, q, r, d, e, s, t int32
	var f int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	g = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-4)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		d = 1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p != 0 {
		d = 2
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r == 0 {
		goto c
	}
	d = 3
a:
	m.StepsLeft = b - 1
	e = Fn270(m, n, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = 776
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	d = 4
	goto a
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, j, k, c, l, d, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i-4)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch k - e {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		c = 8669518
		goto a
	case 3:
		goto e
	case 4:
		goto f
	default:
		f = e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	d = Fn269(m, l, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 776
	goto g
d:
	c = 8535520
	goto a
f:
	c = 8390376
	goto a
c:
	c = 8496527
	goto a
e:
	c = 8667532
	goto a
}
func Fn2726(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, r, c, s, t, g, h, u, i, j, k, l, v, n int32
	var w, o, p, q, x int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-3) <= 4294967293 {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto b
	}
	i = 9
	j = c
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = 1
	p = 0
	if e != o {
		goto f
	}
	q = p
g:
	m.StepsLeft = a - 1
	Fn2673(m, l0, l1, n, w-8, o, p, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		i = f
		j = d
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
f:
	q = l0 - -64
	goto g
}
func Fn2803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, k, e, l, g, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, h, E, F, i, c, d, G, H, I int32
	var J int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto c
	}
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch n - 1 {
	case 0:
		goto d
	case 1, 2:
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
	case 8:
		goto k
	default:
		i = 0
	}
l:
	c = i
a:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn671(m, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, e, e, e, e)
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
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	D = Fn94(m, C)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if D != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+192))
	i = F
	goto l
j:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c = B
	goto a
i:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+184))
	c = z
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+120))
	c = x
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+180))
	c = v
	goto a
f:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+176))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+172))
	c = r
	goto a
d:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	c = p
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(h)+188))
	c = E
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
}
func Fn2891(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, i, d, p, j, e, f, g, q, c, r, s, t int32
	var h int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	i = *(*int32)(unsafe.Add(b, _consts[62]))
	if i != 0 {
		goto e
	}
	d = 12712460
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+20))
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = p * 24
	f = j
	g = j + 20
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if r&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn734(m, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto g
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	d = i
	goto f
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = s + 1
	goto i
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, e, l, f, g, h, n, o, p, q, r, s, i int32
	var t int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if j&32 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 <= f {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	o = Fn10558(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	r = Fn10559(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = r
	i = o
d:
	m.StepsLeft = a
	return i
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if d != 0 {
		goto e
	}
	e = 0
f:
	m.StepsLeft = a - 1
	Fn3057(m, 0, e, 8, 2, 1, 6, 8507657, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = k
	goto f
a:
	m.StepsLeft = a
	return 0
c:
	g = -1
	m.StepsLeft = a - 1
	t = Fn10423(m, f, base.I64_extend_i32_s(l1), l2)
	b = m.M
	a = m.StepsLeft
	h = base.I32_wrap_i64(t)
	if h == g {
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	m.StepsLeft = a
	return 0
}
func Fn3108(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var n, a, c, e, i, o, B, p, q, r, s, t, u, C, v, j int32
	var w, x, y, z, D, E, f, g, F, k, h, l, A int32
	n = 0
	a = l0
	c = l1
	e = n
	i = n
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c == 0 {
		goto c
	}
	o = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if B == 0 {
		goto h
	}
	p = 0
	if a == p {
		g = p
		goto d
	}
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	r = base.I32_extend8_s(q)
	if 0 <= r {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, _consts[63]))
	if s != 0 {
		goto j
	}
	t = 29503808
	*(*int32)(unsafe.Add(b, _consts[63])) = t
	u = t
k:
	C = *(*int32)(unsafe.Add(b, uint32(u)))
	if C == 0 {
		f = 1
		goto b
	}
	v = q - 194
	if 50 < uint32(v) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[64])))
	w = 6
	if base.B2i32(j<<(uint(c*w-w)%32) < 0)&base.B2i32(uint32(c) <= 3) != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = int32(uint32(x) >> 3)
	if 7 < uint32(y-16|(y+j>>26)) {
		goto a
	}
	z = x - 128 | j<<6
	if 0 <= z {
		f = 2
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if 63 < uint32(D-128) {
		goto a
	}
	if 0 <= z<<6 {
		f = 3
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if 63 < uint32(E-128) {
		goto a
	}
	f = 4
b:
	g = f
d:
	switch g + 2 {
	case 0, 1:
		goto l
	case 2:
		goto c
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = F
	h = g
	l = e
e:
	a = a + h
	c = c - h
	e = k
	i = l
	goto g
m:
	switch e - 10 {
	case 0:
		goto n
	default:
		A = a
	case 3:
		goto f
	}
o:
	m.StepsLeft = d
	return A
c:
	goto m
h:
	k = 0
	h = o
	l = e
	goto e
l:
	k = e
	h = o
	l = i
	goto e
a:
	*(*int32)(unsafe.Add(b, _consts[30])) = 25
	f = -1
	goto b
i:
	g = base.B2i32(r != 0)
	goto d
j:
	u = s
	goto k
f:
	A = a - 1
	goto o
n:
	if i&255 != 13 {
		goto f
	}
	m.StepsLeft = d
	return a - 2
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, k, i, e, f, b, g, l, n, h, j, o int32
	m.StepsLeft = a - 1
	d = Fn4981(m, l1, 2, 24)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(d))) = 94489280513
	i = d + 16
	e = l0
	f = l1
	b = i
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 0 {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
			if g != 92 {
				if g != 0 {
					*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(g)
					h = b + 1
				} else {
					l = 12380
					*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(l)
					h = b + 2
				}
			} else {
				n = 23644
				*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(n)
				h = b + 2
			}
			j = 1
			e = e + j
			f = f - j
			b = h
			continue
		}
		break
		break
	}
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(o)
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = b - i
	m.StepsLeft = a
	return d
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, g, l, h, i, j, d, e, c int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(k)+32))
	if f != 0 {
		goto b
	}
c:
	switch l1 - 2 {
	case 0:
		goto d
	default:
		c = -2
	case 3:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if g != -2 {
		c = g
		goto a
	}
	goto c
f:
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if l2 == 0 {
		goto g
	}
	e = 0
	if d&2 == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d & -3
	c = e
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	*(*int32)(unsafe.Add(b, uint32(l0)+124)) = l2
	i = 2147483647
	if uint32(i) <= uint32(h) {
		goto h
	}
	j = h
i:
	m.StepsLeft = a
	return j
h:
	j = i
	goto i
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d | 2
	m.StepsLeft = a
	return 0
}
func Fn3188(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, d, n, g, o, p, q, r, c, s, h, i, e, j int32
	var t, k int32
	b = *(*int32)(unsafe.Add(a, _consts[38]))
	if b == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 1 {
		goto e
	}
	i = f
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l0 != 0 {
		goto g
	}
h:
	if e != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(e)+4))
		return t + 16
	}
a:
	return 8762000
b:
	k = 8762000
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return k
d:
	if l0 != 0 {
		goto b
	}
	goto a
i:
	if l0 == 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		c = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if o&252 != 204 {
		c = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	c = r
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = 1
	if uint32(h) < uint32((s-h)&255) {
		goto i
	}
	i = c
	goto f
g:
	if e != 0 {
		goto j
	}
	j = 8762000
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
j:
	j = 8665129
	goto k
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, f, g, j, k, l, n, o, p, h, q, r, s, e int32
	var t int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if int32(uint32(f)>>(uint(g)%32))&d != 0 {
		e = d
		goto a
	}
	if base.B2i32(f&29360128 == 0)|base.B2i32(g != 8) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	t = *(*int64)(unsafe.Add(b, uint32(l0+24)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	m.StepsLeft = a - 1
	n = Fn3238(m, j, c+8, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		e = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = p
d:
	m.StepsLeft = a - 1
	q = Fn3229(m, h, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3239(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	h = f
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn3246(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, d, j, k, e, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	if h == 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch d - 84 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	switch d - 93 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	if d == 27 {
		e = 8434383
		goto c
	}
	e = 8434335
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[66])))
	e = k
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return
}
func Fn3251(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, f, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn3248(m, i, 0, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l&-256 == 2147483392 {
		goto c
	}
	e = 8192
d:
	m.StepsLeft = a - 1
	Fn4464(m, e, 8619414, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = 16384
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn3271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, g, o, p, c, h, j, k, q, r, d, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto b
	}
	n = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return
b:
	i = 1
	if f&i == 0 {
		goto d
	}
	c = f & -2
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != j {
		d = c
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h << 1
	m.StepsLeft = b - 1
	k = Fn4979(m, c, h<<3+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	d = k
	e = r
a:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e + l
	*(*int32)(unsafe.Add(a, uint32(d+e<<2)+8)) = l1
	n = d | l
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
		d = g
		e = i
		goto a
	}
e:
	m.StepsLeft = b
	return
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4681(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4678(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4684(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p, q, r, s int32
	var t, u int32
	var v int64
	_, _ = i, l
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if d != 8 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h != 6 {
		goto b
	}
	e = l0 + 8
	m.StepsLeft = a - 1
	i = Fn4694(m, e, e, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	f = l0 + 8
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = Fn3272(m, l0, c, int32(uint32(p)>>31))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4647(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = t
	v = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	goto c
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int64
	_, _ = g, j
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	if d != 8 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4694(m, l1, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = Fn3237(m, l0, c, int32(uint32(n)>>31))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4647(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	t = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = t
	goto c
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, d, f, k, l int32
	var n int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		goto a
	}
	if l0 == l1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	d = e
	f = j + 1
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
		d = c
		f = 2
		goto c
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto e
}
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, e, k, l, f, n, g, o, p, q, h, r int32
	var s, t int64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 10 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = e
a:
	m.StepsLeft = b
	return l1 + 28
b:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4974(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn3562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, l, n, d, o, p, q, e, r, g, s, h int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 12 {
		goto c
	}
	f = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn3561(m, f, l, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, n, c, o, p, h, q, r, d, s, i, t int32
	var j, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3270(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 12715888
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn3572(m, l0+16, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p
	goto f
}
func Fn3580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, l, n, g, o, c, p, q, h, r, s, d, t, i int32
	var u, j, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3270(m, e, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 12715888
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn3564(m, k+l0, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
}
func Fn3590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f + 1
		if d < f {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			h = 1105199104
			i = 0
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn3589(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return q
}
func Fn3596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f - 1
		if f <= d {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			h = -1042284544
			i = 2097152
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn3595(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return q
}
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, c, k, l, n, o, p, q, r, d, s, f, t, g int32
	var u, v, w, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	o = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+q<<2))) = o
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = w
d:
	m.StepsLeft = b
	return h + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = n
	h = l1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, d, j, k, l, n, o, p, q, r, s, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	p = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+r<<2))) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s
e:
	m.StepsLeft = b
	return f + 28
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = d
	f = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto g
b:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, c, o, p, e, f, q, g, r, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3289(m, l0+4, k, d+12, l+n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = p
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		if g&65280 != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		} else {
		}
		h = l1 + 28
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn3828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, n, e, o, f, p, q, r, d, s, g, t int32
	var h, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3824(m, l0+i, l0+j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, c, k, l, d, n, o, f, p, q, g int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i + j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto a
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567094, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = q
		goto b
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, f, g, c, l, h, n, o, i, p, q, j, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e - 8 {
	case 0:
		c = d
		goto b
	default:
		i = e
	case 2:
		goto e
	}
f:
	if i == 0 {
		goto g
	}
c:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8434591, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn529(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g != 8 {
		i = g
		goto f
	}
	c = f + 8
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	goto i
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if q != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, c, i, j, f, k, g, l, n, o, p int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567139, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if k == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
b:
	m.StepsLeft = b - 1
	Fn3932(m, l0, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, f, o, p, c, q, g, r, h, s, t, u, d, v int32
	var i, w, j, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 6 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn3938(m, s, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	k = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8526454, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		k = c
		goto d
	}
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn3982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, f, g, d, h, l, i, n, o, p, q, r, j, s int32
	var t int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e + k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(h) <= uint32(g) {
		goto b
	}
	i = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+i*20)+11)))
	if o&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3978(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	m.StepsLeft = b
	return p
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b
	return l1 + 28
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if l&64 == 0 {
		goto a
	}
	i = h
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn3985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, e, d, k, l, n, f, o, p, g, q int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = h + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + j
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 10 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = d
a:
	m.StepsLeft = b
	return l1 + 28
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto a
c:
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn4012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, s, f, g, j, t, u, v, w, k, e, h, x int32
	var y, l, z, n, A, o, B, p, C, D, E, i int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 7 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		i = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		i = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = E
a:
	m.StepsLeft = b
	return i + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto h
	}
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n == 0 {
		goto f
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	f = s + d*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g-1) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if j == 255 {
		goto c
	}
	t = j - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(t)
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d != u {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	if v-1 == d {
		goto l
	}
m:
	goto i
j:
	m.StepsLeft = b - 1
	Fn4531(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	k = 12
	e = d
	h = w + d*k - k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		goto d
	}
	e = e - 1
	h = h - 12
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	goto m
d:
	goto o
g:
	m.StepsLeft = b
	return 0
}
func Fn4042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, k, l, d, n, o, e, p, q, r, f, s, h, i int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = k + l
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, g, 2, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4039(m, c, g, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 15 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b - 1
	Fn3604(m, e, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if s&33554431 != 0 {
		goto g
	}
	h = 0
h:
	i = h
	goto f
g:
	h = f
	goto h
}
func Fn4048(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, e, f, j, k, l, c, n, g, o, p, q, r, s, h int32
	var t, u int32
	_, _ = k, p
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4671(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, n, z, c, f, o, A, p, g, q, d, e, B, r int32
	var C, D, s, h, t, i, u, j, E, F, G, H, v, I, J, K int32
	var k, L, N, w, O, P int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(x+y)))
	if l == 0 {
		goto d
	}
	w = l
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O))) = w
	m.StepsLeft = b
	return l1 + 28
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
d:
	n = *(*int32)(unsafe.Add(a, _consts[70]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f+(o|A)<<2)))
	if p == -1 {
		goto a
	}
	g = p + f
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == c {
		i = g
		goto b
	}
	d = g
	e = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != C {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn10583(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		i = d
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == -1 {
		goto a
	}
	h = s + f
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != c {
		d = h
		e = t
		goto g
	}
	i = h
b:
	u = i
h:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E&8 == 0 {
		goto i
	}
	k = j
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = k
	w = k
	goto e
a:
	u = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if F == 1 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = b - 1
	I = Fn379(m, j, v, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	if K != 0 {
		goto f
	}
	k = I
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	v = H
	goto l
m:
	m.StepsLeft = b
	return 0
}
func Fn4087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, e, c, o, f, p, g, q, h, r, i, j, s, t int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	k = l1
c:
	m.StepsLeft = b
	return k + 28
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == e {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 26 {
		goto e
	}
	i = c
	j = g
f:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t
	goto c
d:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return 0
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = r
	goto f
}
func Fn4099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, g, o, c, p, h, q, r, s int32
	var t int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + i
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	f = k + e*28
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if l&6 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = l0 + n
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 28
a:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, d, l, e, n, o, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = l + d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn4101(m, l0, l1)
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
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + o
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto d
}
func Fn4142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4701(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, j, v, k, l, n, w, c, e, x, y, z, o, A, p int32
	var B, q, r, f, C, D, g, E, s, F, G, t, H, u, I, J int32
	var i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 4 {
		n = d
		goto d
	}
	if h == 10 {
		goto f
	}
	k = d
	l = h
g:
	if l == 4 {
		n = k
		goto d
	}
	m.StepsLeft = b
	return l1 + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (B|e)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto a
	}
	f = r + p
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == C {
		goto j
	}
k:
	q = f + 12
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto g
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	I = Fn3293(m, l0, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	i = I
	goto b
m:
	if g != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if H != 1 {
		i = t
		goto b
	}
	u = t
	goto e
c:
	goto m
a:
	g = 0
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(y) <= uint32(e) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = z + e<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A != 0 {
		g = o
		goto c
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		g = f
		goto c
	}
	goto k
n:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if F == 1 {
		u = s
		goto e
	}
	i = s
	goto b
l:
	m.StepsLeft = b
	return 0
}
func Fn4171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, h, j, w, k, l, n, x, c, e, y, z, A, o, B int32
	var p, C, q, r, f, D, E, g, F, s, G, H, t, I, u, J int32
	var K, i int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 4 {
		n = d
		goto d
	}
	if h == 10 {
		goto f
	}
	k = d
	l = h
g:
	if l == 4 {
		n = k
		goto d
	}
	m.StepsLeft = b
	return l1 + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (C|e)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto a
	}
	f = r + p
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == D {
		goto j
	}
k:
	q = f + 12
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = w
	goto g
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	J = Fn3293(m, l0, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	i = J
	goto b
m:
	if g != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if I != 1 {
		i = t
		goto b
	}
	u = t
	goto e
c:
	goto m
a:
	g = 0
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) <= uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = A + e<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B != 0 {
		g = o
		goto c
	}
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E == 0 {
		g = f
		goto c
	}
	goto k
n:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if G == 1 {
		u = s
		goto e
	}
	i = s
	goto b
l:
	m.StepsLeft = b
	return 0
}
func Fn4180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, c, q, r, g, s, t, e, u, v, k, l, w, n, h int32
	var x, y, z, A, o, f, B, C, i, j, D int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 8 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto e
	}
	n = c
	h = k
f:
	switch h {
	case 0:
		o = 8510066
		goto b
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	f = A
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4472(m, 8498046, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + C
	j = 0
c:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return D + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + r
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		i = g
		j = 6
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	i = g
	j = 262
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = w
	goto f
b:
	f = o
	goto a
h:
	o = 8535465
	goto b
g:
	f = 8542427
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = z + 16
	goto a
j:
	m.StepsLeft = b
	return 0
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, e, n, o, c, p, q, f, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584154, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = 262
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	r = *(*int32)(unsafe.Add(a, _consts[37]))
	if r == 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
e:
	m.StepsLeft = b
	return l1 + 28
a:
	d = 0
	m.StepsLeft = b - 1
	Fn4470(m, d, 8437167, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
		goto f
	}
b:
	m.StepsLeft = b
	return 0
c:
	f = 6
	goto d
}
func Fn4211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, d, c, j, k, f, l, g, n, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn3193(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	if k != 0 {
		goto c
	}
	f = 8489099
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	m.StepsLeft = a - 1
	Fn4472(m, 8483890, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
c:
	f = 8571824
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, j, s, t, k, l, u, v, w, x, d, y, z, A, n int32
	var h, o, B, C, e, i, D, p, E, q, r, f int32
	c = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = (l1 - c - 32) >> 4
	if g < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if s <= g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+184))
	k = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
	if k == 0 {
		h = c
		goto c
	}
	f = k
a:
	m.StepsLeft = b
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, uint32(o)+108))
	C = *(*int32)(unsafe.Add(a, uint32(o)+104))
	e = C
	i = B * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto i
	}
d:
	q = 24
	e = e + q
	i = i - q
	goto g
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+184))
	n = *(*int32)(unsafe.Add(a, uint32(A+(l1-d-32)>>2)))
	if n != 0 {
		f = n
		goto a
	}
	h = d
	goto c
b:
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u < l {
		f = l
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if v&64 != 0 {
		goto k
	}
	d = c
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if y&64 != 0 {
		c = d
		goto f
	}
	goto j
k:
	m.StepsLeft = b - 1
	w = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto l
m:
	f = r
	goto a
e:
	goto m
h:
	r = 0
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == l1-h {
		r = p
		goto e
	}
	goto d
	goto d
}
func Fn4411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, d, k, l, n, o, p int32
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586557, c+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8621133, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(d != 0)
a:
	m.StepsLeft = b
	return 0
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, b, j, k, l, f, n, g, h, o, p, q, e int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) <= uint32(l1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = o
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	p = Fn4988(m, 8762000, 0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	e = d
	goto a
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, d, f, k, l, n, o, g, c, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 == 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = d&-8 + 24
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4978(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = 22
	c = n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g | e&512
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(p)
	m.StepsLeft = b
	return c
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i - 1
	goto b
c:
	m.StepsLeft = b - 1
	k = Fn4928(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = 150
		c = k
		goto e
	}
d:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, l0+16, d)
	goto g
}
func Fn4528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, c, k, d, f, l, n, e, g, o, p, j, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(l1) < uint32(i) {
		goto c
	}
	c = l1
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k&4 != 0 {
		goto e
	}
	e = l1
	g = l1*24 + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == c {
		h = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+g))))
	if p != 0 {
		j = e
		goto b
	}
	e = e + 1
	g = g + 24
	goto f
c:
	c = i
	goto d
a:
	m.StepsLeft = a
	return h
b:
	h = j
	goto a
e:
	d = l1
	f = l1<<4 | 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == c {
		h = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+f))))
	if n != 0 {
		j = d
		goto b
	}
	d = d + 1
	f = f + 16
	goto g
}
func Fn4574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, p, y, q, f, r, c, d, z, g, A, h, i, j, s, t int32
	var u, k, v, l, w, n, x, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e+(p|y)<<2)))
	if q == -1 {
		goto a
	}
	f = q + e
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == l1 {
		o = f
		goto b
	}
	c = f
	d = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(z != p) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != A {
		goto c
	}
	h = 0
	if g == h {
		l = h
		goto d
	}
	i = d + 16
	j = l1 + 16
	s = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto g
	}
	l = t - u
d:
	if l == 0 {
		o = c
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == -1 {
		goto a
	}
	n = w + e
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != l1 {
		c = n
		d = x
		goto e
	}
	o = n
b:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
g:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto f
	}
	l = h
	goto d
}
func Fn4578(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, d, e, i, l, n, f, g, j, o, p, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k&4 != 0 {
		goto c
	}
	f = c
	g = c*24 - 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	j = f - 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+g))))
	if p == 0 {
		f = j
		g = g - 24
		goto d
	}
	h = j
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return
a:
	h = c
	goto b
c:
	d = c
	e = c<<4 - 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	i = d - 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+e))))
	if n == 0 {
		d = i
		e = e - 16
		goto e
	}
	h = i
	goto b
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, n, d, e, j, o, p, f, g, k, q, r, h, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(c) < uint32(i) {
		goto c
	}
	l = -1
d:
	m.StepsLeft = a
	return l
c:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if n&4 != 0 {
		goto e
	}
	f = c
	g = c*24 - 16
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	k = f - 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+g))))
	if r == 0 {
		f = k
		g = g - 24
		goto f
	}
	h = k
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	l = 0
	goto d
a:
	h = i
	goto b
e:
	d = c
	e = c<<4 - 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	j = d - 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	if p == 0 {
		d = j
		e = e - 16
		goto g
	}
	h = j
	goto b
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, d, n, e, o, p, q, f, r, s, g, h int32
	var t int32
	i = 12717112
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[74])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = l
	d = k * 24
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[73]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		t = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 4
		m.StepsLeft = b
		return
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if n != 0 {
		goto b
	}
c:
	g = 24
	c = c + g
	d = d - g
	goto a
b:
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	if e == o {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = s + 16
	goto c
d:
	m.StepsLeft = b - 1
	Fn4643(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[74]))
		f = q
		goto e
	}
	m.StepsLeft = b
	return
}
func Fn4631(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, k, f, d, e, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[76]))
	if uint32(c) < 1073741824 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8757080, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[78])) = uint8(i)
	j = 257
	*(*uint16)(unsafe.Add(b, _consts[79])) = uint16(j)
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, _consts[77]))
	f = 131072
	if uint32(c) < uint32(f) {
		goto c
	}
	d = c + f
d:
	if 1073741824 <= uint32(d) {
		goto e
	}
	e = d
f:
	m.StepsLeft = a - 1
	l = Fn4985(m, k, e<<2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, _consts[76])) = e
		*(*int32)(unsafe.Add(b, _consts[77])) = l
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	d = c << 1
	goto d
e:
	e = 1073741824
	goto f
}
func Fn4651(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, h, e, o, c, d, p, i, q, f, g int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 7 {
		goto b
	}
	h = 262
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	f = d
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn4533(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = l
		g = 775
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	f = e
	g = h
	goto a
e:
	base.MemoryCopy(m, i, e+16, c)
	goto f
}
func Fn4673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, f, j, k, l, n, g, o, d, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4573(m, d, p, 303, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == h {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(i) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4533(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n
	goto b
e:
	d = c
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn4687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, f, e, j, n, o, k, p, q, r, s, l, c int32
	g = 3
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if uint32(d) < uint32(g) {
		c = g
		goto a
	}
	if d == 3 {
		c = 2
		goto a
	}
	if d == 10 {
		goto d
	}
	e = l1
	j = d
e:
	if j != 8 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	k = *(*int32)(unsafe.Add(b, uint32(o)+92))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, 14, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == 0 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	r = Fn4685(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto g
	}
	l = 3
h:
	c = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
f:
	m.StepsLeft = a
	return 0
d:
	h = 3
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	if uint32(f) < uint32(h) {
		c = h
		goto a
	}
	if f == 3 {
		c = 2
		goto a
	}
	e = i + 8
	j = f
	goto e
c:
	m.StepsLeft = a
	return 0
g:
	l = 2
	goto h
}
func Fn4722(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, w, q, r, s, c, x, d, g, e, f, y, t, h int32
	var i, j, k, z, A, u, v, l, B, C int32
	n = *(*int32)(unsafe.Add(b, _consts[63]))
	if n != 0 {
		goto c
	}
	o = 29503808
	*(*int32)(unsafe.Add(b, _consts[63])) = o
	p = o
d:
	w = *(*int32)(unsafe.Add(b, uint32(p)))
	if w != 0 {
		goto e
	}
	B = 0
	*(*uint8)(unsafe.Add(b, _consts[80])) = uint8(B)
f:
	C = 1
	*(*uint8)(unsafe.Add(b, _consts[81])) = uint8(C)
a:
	m.StepsLeft = a
	return
c:
	p = n
	goto d
e:
	q = *(*int32)(unsafe.Add(b, _consts[63]))
	if q != 0 {
		goto g
	}
	r = 29503808
	*(*int32)(unsafe.Add(b, _consts[63])) = r
	s = r
h:
	m.StepsLeft = a - 1
	c = Fn10500(m, 14, s)
	b = m.M
	a = m.StepsLeft
	x = 1
	*(*uint16)(unsafe.Add(b, _consts[80])) = uint16(x)
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	g = 10398784
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(g)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	if c == e {
		goto j
	}
	y = base.B2i32(uint32(d) < uint32(f))
	if uint32(d) < uint32(f) {
		goto k
	}
	t = f
l:
	h = c
	i = e
	j = t
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto n
	}
	k = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[6]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[6]))))
	if u == v {
		h = h + k
		i = i + k
		j = j - k
		goto m
	}
	l = u - v
b:
	if l != 0 {
		g = g + 4
		goto i
	}
	goto f
g:
	s = q
	goto h
j:
	l = 0
	goto b
k:
	t = d
	goto l
n:
	l = base.B2i32(uint32(f) < uint32(d)) - y
	goto b
}
func Fn4728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, f, i, k, e, l, d, n, o, p, j int32
	g = 0
	h = l0 + l1
	c = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + c
	if uint32(h) <= uint32(f) {
		j = g
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[6]))))
	if i != k {
		goto c
	}
	c = c + 1
	goto b
a:
	m.StepsLeft = a
	return j
d:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(p)
	j = e
	goto a
c:
	m.StepsLeft = a - 1
	e = Fn4978(m, l1+1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
g:
	d = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(d) {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(b, uint32(e-l0+d))) = uint8(o)
	d = d + 1
	goto h
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l0, c)
	goto g
}
func Fn4732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, d, e, f, g, p, q, j, k, h, l, n, o int32
	if l0 == l2 {
		goto a
	}
	if uint32(l1) < uint32(l3) {
		goto b
	}
	c = l3
c:
	if uint32(l4) < uint32(c) {
		goto d
	}
	i = c
e:
	d = l0
	e = l2
	f = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto g
	}
	g = 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[6]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[6]))))
	if j == k {
		d = d + g
		e = e + g
		f = f - g
		goto f
	}
	m.StepsLeft = a
	return j - k
a:
	m.StepsLeft = a
	return 0
b:
	c = l1
	goto c
d:
	i = l4
	goto e
g:
	if uint32(l4) < uint32(l3) {
		goto h
	}
	h = l3
i:
	if uint32(l1) < uint32(h) {
		goto j
	}
	l = 1
k:
	if uint32(l4) < uint32(l1) {
		goto l
	}
	n = l1
m:
	if n != h {
		goto n
	}
	o = 0
o:
	m.StepsLeft = a
	return o
h:
	h = l4
	goto i
j:
	l = -1
	goto k
l:
	n = l4
	goto m
n:
	o = l
	goto o
}
func Fn4739(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, n, c, g, u, v, o, p, w, q, d, e, f, x, h, i int32
	var j, k, y, z, r, s, l int32
	t = m.G0
	n = 16
	c = t - n
	m.G0 = c
	g = l0 + n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn10584(m, g, 92, v)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 10398816
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if x == d {
		goto f
	}
g:
	e = e + 8
	goto e
c:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g + w - p
	goto d
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(f != 0)
a:
	goto h
f:
	if q == f {
		goto i
	}
	h = q
	i = f
	j = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	k = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))))
	if r == s {
		h = h + k
		i = i + k
		j = j - k
		goto j
	}
	l = r - s
b:
	if l == 0 {
		goto a
	}
	goto g
i:
	l = 0
	goto b
k:
	l = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
}
func Fn4741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, c int32
	var d int64
	_ = f
	b = 0
	e = 12715548
	base.MemoryCopy(m, l0, e, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(b)
	*(*int64)(unsafe.Add(a, _consts[83])) = -1
	*(*int64)(unsafe.Add(a, _consts[84])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[85])) = 64
	*(*uint16)(unsafe.Add(a, _consts[86])) = uint16(b)
	d = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = d
	*(*int64)(unsafe.Add(a, _consts[88])) = d
	*(*int32)(unsafe.Add(a, _consts[89])) = -1
	f = 12715552
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = l1
	if g != 0 {
		c = l0
	} else {
		c = b
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	return
}
func Fn4759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, g, l, n, h, o, y, p, i, q, e, f, z, r, A int32
	var B, s, j, t, k, u, d, C, D, v, E, F, w, G, H int32
	var I int64
	x = m.G0
	c = x - 32
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	g = 1
g:
	if l2 != 0 {
		goto h
	}
	l = 12716180
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(o|y)<<2)))
	if p == -1 {
		goto a
	}
	i = p + h
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == l0 {
		k = i
		goto b
	}
	e = i
	f = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(z != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != A {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn10583(m, f+16, l0+16, r)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		k = e
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s == -1 {
		goto a
	}
	j = s + h
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != l0 {
		e = j
		f = t
		goto j
	}
	k = j
b:
	u = k
k:
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 2 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if D == 0 {
		goto d
	}
	if l1 != 0 {
		goto l
	}
	v = d
m:
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	I = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	Fn4466(m, g, 8693086, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 64
	goto g
d:
	if l1 != 0 {
		goto n
	}
	w = d
o:
	G = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn4466(m, g, 8701653, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = 12715480
	goto i
a:
	u = 0
	goto k
l:
	v = l1
	goto m
e:
	m.StepsLeft = b
	return
n:
	w = l1
	goto o
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, l, n, o, p, g, b, h, i, j, d, k int32
	e = l1 + l3 + 2
	f = e&-8 + 24
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn4978(m, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 22
	b = o
c:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(b)+16)) = uint8(h)
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = g
	i = 1
	*(*int32)(unsafe.Add(c, uint32(b))) = i
	j = b + 17
	d = l1 + i
	if d != 0 {
		goto d
	}
e:
	k = l3 + 1
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	l = Fn4928(m, f)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = 150
		b = l
		goto c
	}
b:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, j, l0, d)
	goto e
f:
	base.MemoryCopy(m, d+j, l2, k)
	goto g
}
func Fn4774(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, f, j, k, l, g, h, n, o, p, q, r int32
	i = m.G0
	c = i - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&16785408 == 8192 {
		goto b
	}
c:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	if l0 != 0 {
		goto d
	}
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	if e&4096 != 0 {
		goto f
	}
	h = 62
g:
	m.StepsLeft = b - 1
	n = Fn4776(m, 0, h, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	p = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 201
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(r)
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f-10))))
	if j&2 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4775(m, 0, f-20, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = 4
	goto e
f:
	h = 111
	goto g
}
func Fn4777(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, i, j, g, k, h, d, l int32
	c = *(*int32)(unsafe.Add(a, _consts[92]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e + 1
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(e) < uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = f << 2
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	g = Fn4979(m, j, f*112)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	h = g
c:
	d = h + e*28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	m.StepsLeft = b
	return d
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	h = i
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn4884(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, f, e, j, d, k, l, n, o, p, g int32
	var q, r, s int64
	h = *(*int32)(unsafe.Add(a, _consts[93]))
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	c = h + l0*28
	f = 0
	e = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == e {
		*(*int32)(unsafe.Add(a, _consts[94])) = l0
		m.StepsLeft = b
		return f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if j != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+68))
	p = *(*int32)(unsafe.Add(a, uint32(c+16)))
	g = o + p*28
c:
	c = c + 28
	f = g
	e = e - 1
	goto a
b:
	m.StepsLeft = b - 1
	d = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
		q = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
		r = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(d))) = s
		g = d
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn4890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, f, g, e, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 173 {
		b = 1
	} else {
		b = 3
	}
	switch l2 - 1 {
	case 0:
		f = b + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
		return
	case 1:
		g = b<<1 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
		return
	case 2:
		e = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		i = h + b*3
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
		return
	case 3:
		j = b<<2 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(j)
		return
	case 4:
		k = b*5 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
		return
	default:
		d = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
		return
	}
}
func Fn4899(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, d, k, l, n, o, p, f, q, g, r, s int32
	var t, u int32
	_ = t
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[92]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn4776(m, e, 198, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if l != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+124))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = o + p<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
a:
	if l1 == 3 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	t = Fn415(m, 12715808, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s | 4
	goto d
}
func Fn4905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, e, s, t, u, v, i, w, h, j, x, f, d int32
	var y, k, l, n, g, o, z, A, B, C, D int32
	_, _ = u, C
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	m.StepsLeft = b - 1
	q = Fn4811(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	s = Fn4729(m, e, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	u = Fn4811(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	h = Fn10584(m, i, 92, w)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto b
	}
c:
	if h != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
b:
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i + x - j
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	l = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + g
	if uint32(o) < uint32(n+f) {
		goto g
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f))) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn4811(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(A)
	g = g + 1
	goto f
}
func Fn4907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, d, c, g, h, o, p, q, e, i, r, j, k int32
	l = *(*int32)(unsafe.Add(b, _consts[95]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 3 < uint32(d) {
		goto a
	}
	c = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if uint32(h) < uint32(d) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if uint32(d) < uint32(o) {
		goto b
	}
	if d != h {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, _consts[96]))
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = e + q
	if i == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	if g == r {
		goto c
	}
	e = e + 4
	goto i
d:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto d
b:
	c = c + 8
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p&16384 != 0 {
		goto b
	}
	goto h
e:
	if j != -1 {
		k = c
		goto d
	}
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	goto k
c:
	j = e >> 2
	goto e
j:
	j = -1
	goto e
	goto c
}
func Fn4973(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k ^ (l0 + 4 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	m.StepsLeft = b
	return
}
func Fn4974(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 32
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k ^ (l0 + 28 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b
	return
}
func Fn4975(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 48
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k ^ (l0 + 44 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	m.StepsLeft = b
	return
}
func Fn4976(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 160
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if l0 == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = k ^ (l0 + 156 ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	m.StepsLeft = b
	return
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var j, b, c, e, k, f, h, l, n, g, i, o, p int32
	j = m.G0
	b = j - 256
	m.G0 = b
	if l4&73728|base.B2i32(l2 <= l3) != 0 {
		goto a
	}
	c = l2 - l3
	e = 256
	k = base.B2i32(uint32(c) < uint32(e))
	if uint32(c) < uint32(e) {
		goto b
	}
	f = e
c:
	if f != 0 {
		goto d
	}
e:
	if k == 0 {
		goto f
	}
	i = c
g:
	o = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if o&32 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10560(m, b, i, l0)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
a:
	m.G0 = b + 256
	m.StepsLeft = a
	return
b:
	f = c
	goto c
d:
	base.MemoryFill(m, b, l1, f)
	goto e
f:
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if l&32 == 0 {
		goto j
	}
k:
	g = h - 256
	if 255 < uint32(g) {
		h = g
		goto i
	}
	i = g
	goto g
j:
	m.StepsLeft = a - 1
	Fn10560(m, b, 256, l0)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto k
	}
h:
	m.StepsLeft = a
	return
}
func Fn5137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, k, f, l, n, o, g, p, q, h, i, r, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if j&7 != 0 {
		goto c
	}
	if c == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(k-f) < uint32(c) {
		goto d
	}
	g = f
e:
	if c != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = q + c
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h
	i = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*uint8)(unsafe.Add(b, uint32(r+h))) = uint8(i)
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	l = Fn5129(m, l0, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if l < 0 {
		d = -1
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = o
	goto e
h:
	m.StepsLeft = a
	return 0
f:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, p+g, l1, c)
	goto g
}
func Fn5173(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, a, f, g, i, h, b, c int32
	e = 1
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if 9 < uint32((f-48)&255) {
		c = e
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 9 < uint32((g-48)&255) {
		b = a + 1
		goto a
	}
	if f == 48 {
		c = e
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	if 9 < uint32((i-48)&255) {
		b = a + 2
		goto a
	}
	switch f - 49 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
	}
b:
	return c
a:
	*(*int32)(unsafe.Add(d, uint32(l0))) = b
	c = 0
	goto b
d:
	h = a + 3
	if uint32(g) <= 52 {
		b = h
		goto a
	}
	if g != 53 {
		c = e
		goto b
	}
	b = h
	goto a
c:
	b = a + 3
	goto a
}
func Fn5176(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, J, u, j, k, v, K, w, e, x, l, n, y, L, z, f int32
	var A, o, p, B, N, C, g, D, q, r, E, O, F, h, G, s int32
	var t, H, P, I, i, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch J - 97 {
	case 0:
		goto g
	default:
		d = c
	case 6:
		goto h
	case 11:
		goto i
	case 16:
		goto j
	}
a:
	m.StepsLeft = a
	return d
j:
	G = 8410684
	if l0 == G {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	s = l0
	t = G
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if H != P {
		goto n
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto m
	}
	i = 1
b:
	if i == 0 {
		d = c
		goto a
	}
	d = 12486592
	goto a
g:
	A = 8479246
	if l0 == A {
		goto o
	}
	if l0 == 0 {
		goto p
	}
	o = l0
	p = A
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != N {
		goto r
	}
	C = 1
	if B != 0 {
		o = o + C
		p = p + C
		goto q
	}
	g = 1
c:
	if g != 0 {
		goto s
	}
	D = 8441307
	if l0 == D {
		goto t
	}
	if l0 == 0 {
		goto u
	}
	q = l0
	r = D
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if E != O {
		goto w
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto v
	}
	h = 1
d:
	if h == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 12486512
h:
	x = 8421492
	if l0 == x {
		goto x
	}
	if l0 == 0 {
		goto y
	}
	l = l0
	n = x
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y != L {
		goto A
	}
	z = 1
	if y != 0 {
		l = l + z
		n = n + z
		goto z
	}
	f = 1
e:
	if f == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 12486352
i:
	u = 8419865
	if l0 == u {
		goto B
	}
	if l0 == 0 {
		goto C
	}
	j = l0
	k = u
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if v != K {
		goto E
	}
	w = 1
	if v != 0 {
		j = j + w
		k = k + w
		goto D
	}
	e = 1
f:
	if e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 12486272
B:
	e = 1
	goto f
C:
	e = 0
	goto f
E:
	e = 0
	goto f
x:
	f = 1
	goto e
y:
	f = 0
	goto e
A:
	f = 0
	goto e
o:
	g = 1
	goto c
p:
	g = 0
	goto c
r:
	g = 0
	goto c
s:
	m.StepsLeft = a
	return 12486432
t:
	h = 1
	goto d
u:
	h = 0
	goto d
w:
	h = 0
	goto d
k:
	i = 1
	goto b
l:
	i = 0
	goto b
n:
	i = 0
	goto b
}
func Fn5219(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = c - 1
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 96)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
b:
	d = 0
	base.MemoryFill(m, a+16, d, int32(76))
	*(*int64)(unsafe.Add(b, uint32(a))) = 55834574848
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = 160
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a
	h = *(*int32)(unsafe.Add(b, _consts[98]))
	if h == d {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[99]))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = a
	goto c
d:
	m.StepsLeft = c
	return a
e:
	m.StepsLeft = c
	return a
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, e, k, l, f, n, o, d, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if h&2 != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
e:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return d >> 31 & d
f:
	m.StepsLeft = a - 1
	n = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
	goto a
c:
	if c != 0 {
		goto f
	}
	goto e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	e = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e|base.B2i32(l5 == 0) != 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l4)))
	if l != i {
		goto g
	}
	f = 0
h:
	d = f
	goto a
b:
	m.StepsLeft = a
	return 0
g:
	f = -2
	goto h
}
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, f, d, k, e, c, h, i, j int32
	_ = k
	if l3 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = base.B2i32(f < d)
	if f < d {
		goto b
	}
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	if 0 < e {
		goto d
	}
e:
	if f < d {
		goto f
	}
	j = d
g:
	m.StepsLeft = b
	return j
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	m.StepsLeft = b
	return g
b:
	e = f
	goto c
d:
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(c+l3))))
	if h < 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c+l1))) = uint8(h)
	i = c + 1
	if uint32(l3+i) < uint32(e+l3) {
		c = i
		goto h
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	m.StepsLeft = b
	return -2
f:
	j = -3
	goto g
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, c int32
	var t, u, v, w int32
	_, _, _, _, _, _ = d, g, j, p, r, v
	m.StepsLeft = a - 1
	d = Fn5260(m, l1, 11, 8722577)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn5291(m, l1, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn5260(m, l1, 8, 8722595)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l0 + 8
c:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5292(m, l1, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	v = Fn5260(m, l1, 3, 8753961)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn5260(m, l1, 8, 8723008)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5292(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn5260(m, l1, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = l0 + 8
	goto c
}
func Fn5314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	d = m.T0[h].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	if l0 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2885
h:
	e = c
	goto c
d:
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto h
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, i, j, l, k, n, f, h, o, p, g int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l3 < c) != 0 {
		g = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if uint32(-2-e) <= uint32(d) {
		g = c
		goto a
	}
	i = d + e + 2
	if uint32(i) <= uint32(l3) {
		goto c
	}
	j = 0
d:
	if j == 0 {
		goto e
	}
	f = l2
f:
	if e != 0 {
		goto g
	}
h:
	h = f + e
	o = 58
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(o)
	if d != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(h+d+1))) = uint8(p)
	g = f
a:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return l0
c:
	j = l2
	goto d
e:
	l = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	k = m.T0[l].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto k
	}
	if k == 0 {
		g = c
		goto a
	}
	f = k
	goto f
k:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, f, l1, e)
	goto h
i:
	base.MemoryCopy(m, h+1, l0, d)
	goto j
}
func Fn5383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, f, e, o, j, p, k, q, l, r, g, n, s, t int32
	var c int32
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	if l0 == h {
		c = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 58 {
		c = d
		goto a
	}
	f = i
	e = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		c = d
		goto a
	}
	if f != 58 {
		goto d
	}
	j = l0 + e
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn5021(m, l0, e-1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	if k == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5022(m, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		c = l
		goto a
	}
	g = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == g {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	c = g
a:
	m.StepsLeft = a
	return c
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	f = o
	e = e + 1
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn5398(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, j, k, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if e == 2 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if f != l0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
			}
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if l0 == h {
				i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
			} else {
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if j != l0 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	} else {
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	return
}
func Fn5401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, j, a, k, e, f, l, n, o, g, h, p, q, i int32
	d = 0
	j = *(*int32)(unsafe.Add(c, _consts[97]))
	m.StepsLeft = b - 1
	a = m.T0[j].(func(*base.Module, int32) int32)(m, 96)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	i = d
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
b:
	base.MemoryFill(m, a, int32(0), int32(96))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = 9
	if l0 != 0 {
		goto d
	}
	e = 8679787
e:
	m.StepsLeft = b - 1
	f = Fn5022(m, e)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(a)+56)) = f
	if f != 0 {
		goto f
	}
	g = d
	h = 12486676
g:
	p = *(*int32)(unsafe.Add(c, uint32(h)))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, a)
	c = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = g
	goto c
d:
	e = l0
	goto e
f:
	*(*int64)(unsafe.Add(c, uint32(a)+36)) = -1
	*(*int64)(unsafe.Add(c, uint32(a)+88)) = 137438953472
	*(*int32)(unsafe.Add(c, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = a
	n = *(*int32)(unsafe.Add(c, _consts[98]))
	if n == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(c, _consts[99]))
	if o == 0 {
		goto i
	}
	g = a
	h = 12717928
	goto g
h:
	m.StepsLeft = b
	return a
i:
	m.StepsLeft = b
	return a
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, i, f, j, b, k, l, g, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch base.I32_rotl(h-1, int32(31)) {
	case 0:
		goto c
	default:
		e = d
	case 4, 5, 6:
		f = l1
		goto b
	}
a:
	m.StepsLeft = c
	return e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	b = Fn5416(m, j, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if b == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
f:
	e = b
	goto a
c:
	if l1 != 0 {
		f = l1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = i
	goto b
d:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto f
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, i, f, j, b, k, l, g, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch base.I32_rotl(h-1, int32(31)) {
	case 0:
		goto c
	default:
		e = d
	case 4, 5, 6:
		f = l1
		goto b
	}
a:
	m.StepsLeft = c
	return e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	b = Fn5414(m, j, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if b == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
f:
	e = b
	goto a
c:
	if l1 != 0 {
		f = l1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = i
	goto b
d:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto f
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, f, t, n, g, c, h, i, j, o, u, p, d, q, e, v int32
	var r, s, k int32
	_ = v
	l = 0
	if l0 == l1 {
		goto d
	}
	f = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch t - 1 {
	case 0:
		goto f
	default:
	case 4, 16:
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(f)+20))
	v = base.B2i32(e != l1)
	if e != l1 {
		goto h
	}
	r = 0
i:
	if r != 0 {
		f = e
		goto e
	}
	if e != l1 {
		goto j
	}
	s = 1
k:
	m.StepsLeft = a
	return s
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return k
g:
	k = -1
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if n == 0 {
		goto c
	}
	g = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if l2|c == 0 {
		k = l
		goto b
	}
	h = 0
	if base.B2i32(l2 == h)|base.B2i32(c == h) == h {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q != 0 {
		g = q
		goto l
	}
	goto c
m:
	if c == l2 {
		goto o
	}
	if c == 0 {
		goto p
	}
	if l2 == 0 {
		goto q
	}
	i = c
	j = l2
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != u {
		goto s
	}
	p = 1
	if o != 0 {
		i = i + p
		j = j + p
		goto r
	}
	d = 1
a:
	if d != 0 {
		k = l
		goto b
	}
	goto n
o:
	d = 1
	goto a
p:
	d = 0
	goto a
q:
	d = 0
	goto a
s:
	d = 0
	goto a
h:
	r = e
	goto i
j:
	s = -1
	goto k
}
func Fn5468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, l, f, g, h, i, n, v, o, d, p, j, q, w, r int32
	var x, s, y, t, z, k, A, e int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u != 1 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if l != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j == 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)+44))
	if q == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn5361(m, q, w, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if r == 0 {
		goto g
	}
	k = r
h:
	A = *(*int32)(unsafe.Add(b, uint32(k)+48))
	if A != 0 {
		e = k
		goto a
	}
c:
	e = 0
a:
	m.StepsLeft = a
	return e
e:
	f = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g == l1 {
		goto j
	}
	if g == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	h = g
	i = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if n != v {
		goto n
	}
	o = 1
	if n != 0 {
		h = h + o
		i = i + o
		goto m
	}
	d = 1
b:
	if d != 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if p != 0 {
		f = p
		goto i
	}
	goto f
j:
	d = 1
	goto b
k:
	d = 0
	goto b
l:
	d = 0
	goto b
n:
	d = 0
	goto b
o:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a
	return 0
g:
	s = *(*int32)(unsafe.Add(b, uint32(j)+48))
	if s == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = Fn5361(m, s, y, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if t == 0 {
		goto c
	}
	k = t
	goto h
}
func Fn5499(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, f, k, l, d, n, e int32
	var g int64
	_, _ = k, l
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	k = 12717820
	l = 12717816
	d = *(*int32)(unsafe.Add(a, _consts[101]))
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	e = d ^ n
	*(*int32)(unsafe.Add(a, _consts[102])) = base.I32_rotl(e, int32(13))
	*(*int32)(unsafe.Add(a, _consts[101])) = e<<9 ^ base.I32_rotl(d, int32(26)) ^ e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (d*-957401248 | int32(uint32(d*-1640531525)>>27)) * 5
	goto c
}
func Fn5511(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, g, e, n, h, o, i, j, p, d, q int32
	var k, r, s int64
	_ = q
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn10434(m, 12718000, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[30])) = f
	g = -1
c:
	if g == 0 {
		goto a
	}
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, _consts[30]))
	if e != 27 {
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn10434(m, 12718000, 8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[30])) = i
	j = -1
g:
	if j != 0 {
		goto d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	g = 0
	goto c
h:
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
	k = 1000000000
	m.StepsLeft = a - 1
	q = Fn10427(m, 0, k, d+8)
	b = m.M
	a = m.StepsLeft
	r = *(*int64)(unsafe.Add(b, uint32(d)+8))
	s = base.I64_div_u_s(r, k)
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, _consts[103])) = base.I32_rotl(c+12, int32(24)) ^ 262930626
	*(*int32)(unsafe.Add(b, _consts[104])) = base.I32_wrap_i64(s) ^ 744192
	goto a
e:
	if e == 52 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	n = m.G0
	h = n - 16
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = c
	m.StepsLeft = a - 1
	Fn5497(m, 8745154, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = a
	return
f:
	j = 0
	goto g
}
func Fn5542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, k, l, E, al, F, i, am, G, j, H, I, an, J, n int32
	var o, p, K, ao, L, f, ap, q, N, g, d, O, P, Q, R, S int32
	var T, U, r, V, s, W, X, t, Y, Z, aa, ab, u, v, w, x int32
	var ac, ad, y, ae, af, ag, c, z, ah, aq, ai, ar, as, at, au, av int32
	var aj, A, B, ak, aw, e, C, ax, ay, az int32
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		C = h
		goto e
	}
	D = 8509289
	if l1 == D {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	k = l1
	l = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E != al {
		goto l
	}
	F = 1
	if E != 0 {
		k = k + F
		l = l + F
		goto k
	}
	i = 1
c:
	if i != 0 {
		C = 8568525
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if am == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if G <= 0 {
		goto f
	}
	j = 0
	H = G
	I = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = *(*int32)(unsafe.Add(a, uint32(an+j)))
	if J != 0 {
		goto n
	}
	q = H
o:
	N = I + 1
	if N < q {
		j = j + 4
		H = q
		I = N
		goto m
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = 0
	if base.B2i32(g == d)|base.B2i32(l1 == d) != 0 {
		e = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O == 0 {
		e = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = base.I32_rotl(P, int32(15))
	R = P ^ 15104
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if S != 0 {
		goto p
	}
	t = R
	Y = Q
q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = t * 81
	ab = 7
	u = 5
	v = base.I32_rotl(aa+base.I32_rotl(Y+t*9, ab)*u, ab) * u
	w = v ^ aa + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	ac = x ^ w + base.I32_rotl(x, u)
	ad = ac ^ x + base.I32_rotl(ac, int32(24))
	y = O - 1
	ae = ad & y
	af = Z + ae*20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		e = d
		goto a
	}
	c = af
	z = 0
	ah = ag
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != ad|-2147483648 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aq == 0)|base.B2i32(ai != l1) != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	at = Fn10589(m, ai, l1)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		goto h
	}
d:
	aj = z + (ae + 1)
	if aj&y != 0 {
		goto s
	}
	A = Z
t:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		e = d
		goto a
	}
	ak = z + 1
	if uint32(ak) <= uint32((aj-B)&y) {
		c = A
		z = ak
		ah = B
		goto r
	}
	e = d
a:
	C = e
e:
	m.StepsLeft = b
	return C
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+j)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b
	return az
i:
	i = 1
	goto c
j:
	i = 0
	goto c
l:
	i = 0
	goto c
n:
	n = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if n == l1 {
		goto v
	}
	if n == 0 {
		goto w
	}
	if l1 == 0 {
		goto x
	}
	o = n
	p = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != ao {
		goto z
	}
	L = 1
	if K != 0 {
		o = o + L
		p = p + L
		goto y
	}
	f = 1
b:
	if f != 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = ap
	goto o
v:
	f = 1
	goto b
w:
	f = 0
	goto b
x:
	f = 0
	goto b
z:
	f = 0
	goto b
p:
	T = S
	U = R
	r = l1 + 1
	V = Q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = (U + T&255) * 9
	W = base.I32_rotl(s+V, int32(7)) * 5
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		T = X
		U = s
		r = r + 1
		V = W
		goto A
	}
	t = s
	Y = W
	goto q
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = aw
	goto a
h:
	goto B
s:
	A = c + 20
	goto t
}
func Fn5656(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, g, G, n, o, p, q, r, h, H, d, s, t, u, v int32
	var w, I, i, f, j, x, y, z, A, J, k, e, B, C, D, K int32
	var L, N, O, E, F int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l
	g = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = G - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto d
	}
	r = 50000
	h = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	s = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if s < h {
		goto e
	}
	u = s & 255
	if h == u {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	v = u
f:
	w = 0
	m.StepsLeft = a - 1
	I = Fn6069(m, v, w)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(r) < uint32(i) {
		goto b
	}
	f = c + i
	j = r - i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= x {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	z = Fn5039(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if z < 0 {
		e = f
		goto a
	}
	A = z
i:
	m.StepsLeft = a - 1
	J = Fn6068(m, A, w)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(j) < uint32(k) {
		goto b
	}
	f = f + k
	j = j - k
	goto g
d:
	p = 1
	q = c + p
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	c = q
	g = g + p
	goto c
j:
	B = 0
	if base.B2i32(e == B)|base.B2i32(c == e) == B {
		goto k
	}
	F = 0
l:
	m.StepsLeft = a
	return F
a:
	m.G0 = d + 16
	goto j
e:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	t = Fn5039(m, c, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= t {
		v = t
		goto f
	}
	e = c
	goto a
b:
	e = 0
	goto a
h:
	y = x & 255
	if h == y {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	A = y
	goto i
k:
	C = e - g
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if D != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	N = Fn5021(m, c, C)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto n
	}
	E = N
o:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	F = E
	goto l
m:
	m.StepsLeft = a - 1
	K = Fn5506(m, D, c, C)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		E = K
		goto o
	}
n:
	m.StepsLeft = a
	return 0
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, j, k, v, L, w, h, l, n, x, N, y, e, z, o, p int32
	var A, O, B, i, q, r, C, P, D, f, c, Q, E, d, R, F int32
	var s, t, G, S, H, g, I, J, T, U, K, V, W int32
	u = 8526555
	if l1 == u {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	j = l1
	k = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if v != L {
		goto k
	}
	w = 1
	if v != 0 {
		j = j + w
		k = k + w
		goto j
	}
	h = 1
e:
	if h != 0 {
		goto l
	}
	z = 8502428
	if l1 == z {
		goto m
	}
	if l1 == 0 {
		goto n
	}
	o = l1
	p = z
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if A != O {
		goto p
	}
	B = 1
	if A != 0 {
		o = o + B
		p = p + B
		goto o
	}
	i = 1
f:
	if i == 0 {
		goto q
	}
	if l2 == l5 {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	if l5 == 0 {
		goto t
	}
	q = l2
	r = l5
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if C != P {
		goto v
	}
	D = 1
	if C != 0 {
		q = q + D
		r = r + D
		goto u
	}
	f = 1
a:
	if f != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	c = Fn5681(m, 0, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	d = Fn5681(m, E, l5)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	F = 0
	if base.B2i32(c == E)|base.B2i32(d == F) == F {
		goto x
	}
	I = -1
	if c == 0 {
		K = I
		goto y
	}
	J = I
z:
	T = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[T].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	K = J
y:
	if d != 0 {
		goto A
	}
g:
	m.StepsLeft = a
	return K
h:
	h = 1
	goto e
i:
	h = 0
	goto e
k:
	h = 0
	goto e
l:
	if l2 == l5 {
		goto B
	}
	if l2 == 0 {
		goto C
	}
	if l5 == 0 {
		goto D
	}
	l = l2
	n = l5
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if x != N {
		goto F
	}
	y = 1
	if x != 0 {
		l = l + y
		n = n + y
		goto E
	}
	e = 1
c:
	m.StepsLeft = a
	return e
B:
	e = 1
	goto c
C:
	e = 0
	goto c
D:
	e = 0
	goto c
F:
	e = 0
	goto c
m:
	i = 1
	goto f
n:
	i = 0
	goto f
p:
	i = 0
	goto f
q:
	m.StepsLeft = a
	return -1
r:
	f = 1
	goto a
s:
	f = 0
	goto a
t:
	f = 0
	goto a
v:
	f = 0
	goto a
w:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
x:
	if c == d {
		goto G
	}
	if c == 0 {
		goto H
	}
	if d == 0 {
		goto I
	}
	s = c
	t = d
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if G != S {
		goto K
	}
	H = 1
	if G != 0 {
		s = s + H
		t = t + H
		goto J
	}
	g = 1
d:
	J = base.B2i32(g != 0)
	goto z
G:
	g = 1
	goto d
H:
	g = 0
	goto d
I:
	g = 0
	goto d
K:
	g = 0
	goto d
A:
	V = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn5718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, g, d, i, j, k, h, l, b int32
	e = 0
	f = -1
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		b = f
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	if g == 0 {
		b = f
		goto a
	}
	d = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	switch i {
	case 0:
		goto d
	default:
	case 9, 10, 13, 32:
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn5050(m, g, 8403940, l0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 <= j {
		b = 1
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn5706(m, l0, 39, 8722565, h, h)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return b
d:
	b = 1
	goto a
e:
	d = d + 1
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn5726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, f, g, j, h, e, k, i, d int32
	if l1 != 0 {
		goto c
	}
d:
	d = 0
b:
	m.StepsLeft = a
	return d
c:
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if 20 < uint32(f) {
		d = b
		goto b
	}
	g = int32(1) << (uint(f) % 32)
	if g&1573248 != 0 {
		goto a
	}
	if g&24 == 0 {
		d = b
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+28)))
	if j&4 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if h == 0 {
		goto a
	}
	e = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	switch k {
	case 0:
		goto a
	default:
		d = b
		goto b
	case 9, 10, 13, 32:
		goto g
	}
h:
	goto d
a:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if i != 0 {
		b = i
		goto e
	}
	goto h
g:
	e = e + 1
	goto f
}
func Fn5767(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, f, k, l, c, n, d, o, g, p, e, q, r, h, s int32
	var t int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	switch i - 9 {
	case 0, 4:
		goto c
	default:
	case 6, 7, 8:
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	m.StepsLeft = a - 1
	c = Fn5448(m, l2, l, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+32))
	h = 0
	m.StepsLeft = a - 1
	Fn5313(m, l1, r, c, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5395(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	f = 0
	m.StepsLeft = a - 1
	Fn5313(m, l1, j, l2, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	if l0 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto g
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return
f:
	d = 0
	m.StepsLeft = a - 1
	Fn5484(m, d, d, d, 1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn6013(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5786(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, q, j, k, r, l, d, s, n, o, t, u int32
	var v, p, e int32
	f = 0
	if l0 == f {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if g != 0 {
		goto d
	}
	h = c
e:
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	switch i - 1 {
	case 0:
		goto f
	case 1, 17:
		e = 2
		goto a
	case 2:
		goto g
	case 3, 4, 5, 6, 7, 10, 11:
		goto h
	case 8, 12:
		goto i
	case 9, 13:
		goto j
	case 14, 15, 16, 18, 19:
		goto k
	default:
	}
c:
	e = -1
a:
	m.StepsLeft = a
	return e
k:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 10
i:
	m.StepsLeft = a
	return 9
h:
	m.StepsLeft = a
	return i
g:
	if c == 0 {
		goto b
	}
	k = 1
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if uint32(k) < uint32(r-3) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if l == 0 {
		n = k
		goto l
	}
	d = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	switch s {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto o
	}
b:
	n = 0
l:
	o = n
p:
	if o == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	u = Fn5455(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto r
	}
	if u != 0 {
		goto s
	}
	p = 13
t:
	m.StepsLeft = a
	return p
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if (q-2)&-3 != 0 {
		goto u
	}
	j = 15
v:
	m.StepsLeft = a
	return j
d:
	h = g
	goto e
u:
	j = 1
	goto v
n:
	o = 1
	goto p
o:
	d = d + 1
	goto m
q:
	m.StepsLeft = a
	return 3
r:
	m.StepsLeft = a
	return 0
s:
	p = 14
	goto t
}
func Fn5806(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, k, l, d, g, n, o, h, e, i, p, q, j, r, s int32
	var t, u int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto f
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if j != 0 {
		goto i
	}
c:
	t = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	e = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	p = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto j
	}
	goto h
i:
	r = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, l, g, n, c, o, p, q, h, r, s, d, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto c
	}
d:
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = a - 1
	g = Fn5036(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a - 1
	c = Fn5036(m, g, 8388869)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l2 == 0 {
		h = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn5036(m, c, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = d
g:
	m.StepsLeft = a
	return i
c:
	j = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	r = Fn5036(m, h, 8695286)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto f
e:
	if l2 != 0 {
		i = l2
		goto g
	}
	h = 0
	goto b
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, i, j, c, k, d, l, n, o, p, q, r, s, t int32
	var u, v, g int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5441(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	c = f
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	d = Fn5506(m, k, c, -1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	u = Fn5924(m, l0, l1, d, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
i:
	m.StepsLeft = a
	return g
b:
	g = -1
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, q, r, s, 16, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	goto h
}
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, t, u, ah, bv, ai, r, aj, bw, v, w, x, ak, bx, al, n int32
	var o, f, am, an, ao, ap, aq, ar, as, y, at, z, au, av, A, aw int32
	var ax, ay, az, B, C, D, E, aA, aB, F, aC, aD, aE, c, G, aF int32
	var by, aG, bz, bA, bB, bC, bD, aH, H, I, aI, bE, g, aJ, bF, aK int32
	var p, k, h, aL, aM, aN, aO, aP, aQ, aR, J, aS, K, aT, aU, L int32
	var aV, aW, aX, aY, N, O, P, Q, aZ, a0, R, a1, a2, a3, d, S int32
	var a4, bG, a5, bH, bI, bJ, bK, bL, a6, T, U, a7, bM, i, bN, q int32
	var j, a8, a9, ba, bb, bc, bd, be, V, bf, W, bg, bh, X, bi, bj int32
	var bk, bl, Y, Z, aa, ab, bm, bn, ac, bo, bp, bq, e, ad, br, bO int32
	var bs, bP, bQ, bR, bS, bT, bt, ae, af, bu, bU, l, s int32
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		goto j
	}
	ag = 8611803
	if l2 == ag {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	t = l2
	u = ag
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ah != bv {
		goto u
	}
	ai = 1
	if ah != 0 {
		t = t + ai
		u = u + ai
		goto t
	}
	r = 1
e:
	if r == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn5988(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto v
	}
	if aj|base.B2i32(l0 == 0) != 0 {
		s = aj
		goto f
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == v {
		goto x
	}
	if l2 == 0 {
		goto y
	}
	if v == 0 {
		goto z
	}
	w = l2
	x = v
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != bx {
		goto B
	}
	al = 1
	if ak != 0 {
		w = w + al
		x = x + al
		goto A
	}
	n = 1
d:
	if n != 0 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ == 0 {
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = bF
F:
	if aK < 2 {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto H
	}
	k = 8708092
I:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aL == 0 {
		i = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aN = base.I32_rotl(aM, int32(15))
	aO = aM ^ 15104
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aP != 0 {
		goto J
	}
	L = aO
	aV = aN
K:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = L * 81
	aY = 7
	N = 5
	O = base.I32_rotl(aX+base.I32_rotl(aV+L*9, aY)*N, aY) * N
	P = O ^ aX + base.I32_rotl(O, int32(14))
	Q = P ^ O + base.I32_rotl(P, int32(26))
	aZ = Q ^ P + base.I32_rotl(Q, N)
	a0 = aZ ^ Q + base.I32_rotl(aZ, int32(24))
	R = aL - 1
	a1 = a0 & R
	a2 = aW + a1*20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		i = h
		goto a
	}
	d = a2
	S = 0
	a4 = a3
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != a0|-2147483648 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bG == 0)|base.B2i32(a5 != k) != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bH != 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bI == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bJ = Fn10589(m, a5, k)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bK != 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bL == 0 {
		goto l
	}
g:
	a6 = S + (a1 + 1)
	if a6&R != 0 {
		goto M
	}
	T = aW
N:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		i = h
		goto a
	}
	a7 = S + 1
	if uint32(a7) <= uint32((a6-U)&R) {
		d = T
		S = a7
		a4 = U
		goto L
	}
	i = h
a:
	if i == 0 {
		s = 0
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a8 == 0 {
		l = j
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ba = base.I32_rotl(a9, int32(15))
	bb = a9 ^ 15104
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc != 0 {
		goto O
	}
	X = bb
	bi = ba
P:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = X * 81
	bl = 7
	Y = 5
	Z = base.I32_rotl(bk+base.I32_rotl(bi+X*9, bl)*Y, bl) * Y
	aa = Z ^ bk + base.I32_rotl(Z, int32(14))
	ab = aa ^ Z + base.I32_rotl(aa, int32(26))
	bm = ab ^ aa + base.I32_rotl(ab, Y)
	bn = bm ^ ab + base.I32_rotl(bm, int32(24))
	ac = a8 - 1
	bo = bn & ac
	bp = bj + bo*20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		l = j
		goto b
	}
	e = bp
	ad = 0
	br = bq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != bn|-2147483648 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bO == 0)|base.B2i32(bs != l1) != 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bP != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bQ == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bR = Fn10589(m, bs, l1)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bS != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bT == 0 {
		goto n
	}
h:
	bt = ad + (bo + 1)
	if bt&ac != 0 {
		goto R
	}
	ae = bj
S:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		l = j
		goto b
	}
	bu = ad + 1
	if uint32(bu) <= uint32((bt-af)&ac) {
		e = ae
		ad = bu
		br = af
		goto Q
	}
	l = j
b:
	s = l
f:
	m.StepsLeft = b
	return s
q:
	m.StepsLeft = b
	return 0
j:
	if l0 != 0 {
		goto w
	}
	m.StepsLeft = b
	return 0
r:
	r = 1
	goto e
s:
	r = 0
	goto e
u:
	r = 0
	goto e
v:
	m.StepsLeft = b
	return 0
x:
	n = 1
	goto d
y:
	n = 0
	goto d
z:
	n = 0
	goto d
B:
	n = 0
	goto d
C:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if am == 0 {
		g = f
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ao = base.I32_rotl(an, int32(15))
	ap = an ^ 15104
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aq != 0 {
		goto T
	}
	A = ap
	aw = ao
U:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = A * 81
	az = 7
	B = 5
	C = base.I32_rotl(ay+base.I32_rotl(aw+A*9, az)*B, az) * B
	D = C ^ ay + base.I32_rotl(C, int32(14))
	E = D ^ C + base.I32_rotl(D, int32(26))
	aA = E ^ D + base.I32_rotl(E, B)
	aB = aA ^ E + base.I32_rotl(aA, int32(24))
	F = am - 1
	aC = aB & F
	aD = ax + aC*20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		g = f
		goto c
	}
	c = aD
	G = 0
	aF = aE
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != aB|-2147483648 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(by == 0)|base.B2i32(aG != l1) != 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA == 0 {
		goto p
	}
o:
	m.StepsLeft = b - 1
	bB = Fn10589(m, aG, l1)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bD == 0 {
		goto p
	}
i:
	aH = G + (aC + 1)
	if aH&F != 0 {
		goto W
	}
	H = ax
X:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		g = f
		goto c
	}
	aI = G + 1
	if uint32(aI) <= uint32((aH-I)&F) {
		c = H
		G = aI
		aF = I
		goto V
	}
	g = f
c:
	if g != 0 {
		s = g
		goto f
	}
	goto D
T:
	ar = aq
	as = ap
	y = l1 + 1
	at = ao
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = (as + ar&255) * 9
	au = base.I32_rotl(z+at, int32(7)) * 5
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if av != 0 {
		ar = av
		as = z
		y = y + 1
		at = au
		goto Y
	}
	A = z
	aw = au
	goto U
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bE
	goto c
p:
	goto Z
W:
	H = c + 20
	goto X
E:
	aK = -1
	goto F
G:
	m.StepsLeft = b
	return 0
H:
	k = l2
	goto I
J:
	aQ = aP
	aR = aO
	J = k + 1
	aS = aN
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = (aR + aQ&255) * 9
	aT = base.I32_rotl(K+aS, int32(7)) * 5
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 0 {
		aQ = aU
		aR = K
		J = J + 1
		aS = aT
		goto aa
	}
	L = K
	aV = aT
	goto K
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bM
	goto a
l:
	goto ab
M:
	T = d + 20
	goto N
O:
	bd = bc
	be = bb
	V = l1 + 1
	bf = ba
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = (be + bd&255) * 9
	bg = base.I32_rotl(W+bf, int32(7)) * 5
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bh != 0 {
		bd = bh
		be = W
		V = V + 1
		bf = bg
		goto ac
	}
	X = W
	bi = bg
	goto P
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bU
	goto b
n:
	goto ad
R:
	ae = e + 20
	goto S
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, af, bt, ag, n, o, f, ah, ai, aj, ak, al, am, an int32
	var w, ao, x, ap, aq, y, ar, as, at, au, z, A, B, C, av, aw int32
	var D, ax, ay, az, c, E, aA, bu, aB, bv, bw, bx, by, bz, aC, F int32
	var G, aD, bA, g, aE, bB, aF, p, k, h, aG, aH, aI, aJ, aK, aL int32
	var aM, H, aN, I, aO, aP, J, aQ, aR, aS, aT, K, L, N, O, aU int32
	var aV, P, aW, aX, aY, d, Q, aZ, bC, a0, bD, bE, bF, bG, bH, a1 int32
	var R, S, a2, bI, i, bJ, q, j, a3, a4, a5, a6, a7, a8, a9, T int32
	var ba, U, bb, bc, V, bd, be, bf, bg, W, X, Y, Z, bh, bi, aa int32
	var bj, bk, bl, e, ab, bm, bK, bn, bL, bM, bN, bO, bP, bo, ac, ad int32
	var bp, bQ, l, bR, bS, bT, bq, bU, bV, bW, br, bs, bX, bY, bZ, ae int32
	var r, s int32
	switch l1 - 14 {
	case 0:
		goto q
	default:
		s = 0
	case 3:
		goto r
	}
e:
	m.StepsLeft = b
	return s
q:
	if l0 == 0 {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bS = Fn5025(m, l3, bR)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto u
	}
v:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	bV = Fn5119(m, bU)
	a = m.M
	b = m.StepsLeft
	if bV < 2 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3 != 0 {
		goto x
	}
	br = 8708092
y:
	m.StepsLeft = b - 1
	bs = Fn5112(m, bW, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		ae = 0
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	m.StepsLeft = b - 1
	bZ = Fn5112(m, bY, l2)
	a = m.M
	b = m.StepsLeft
	ae = bZ
j:
	r = ae
f:
	s = r
	goto e
r:
	if l0 == 0 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 == t {
		goto B
	}
	if l3 == 0 {
		goto C
	}
	if t == 0 {
		goto D
	}
	u = l3
	v = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if af != bt {
		goto F
	}
	ag = 1
	if af != 0 {
		u = u + ag
		v = v + ag
		goto E
	}
	n = 1
d:
	if n != 0 {
		goto G
	}
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE == 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = bB
J:
	if aF < 2 {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3 != 0 {
		goto L
	}
	k = 8708092
M:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aG == 0 {
		i = h
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aI = base.I32_rotl(aH, int32(15))
	aJ = aH ^ 15104
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aK != 0 {
		goto N
	}
	J = aJ
	aQ = aI
O:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = J * 81
	aT = 7
	K = 5
	L = base.I32_rotl(aS+base.I32_rotl(aQ+J*9, aT)*K, aT) * K
	N = L ^ aS + base.I32_rotl(L, int32(14))
	O = N ^ L + base.I32_rotl(N, int32(26))
	aU = O ^ N + base.I32_rotl(O, K)
	aV = aU ^ O + base.I32_rotl(aU, int32(24))
	P = aG - 1
	aW = aV & P
	aX = aR + aW*20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		i = h
		goto a
	}
	d = aX
	Q = 0
	aZ = aY
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != aV|-2147483648 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bC == 0)|base.B2i32(a0 != k) != 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD != 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bF = Fn10589(m, a0, k)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bH == 0 {
		goto l
	}
g:
	a1 = Q + (aW + 1)
	if a1&P != 0 {
		goto Q
	}
	R = aR
R:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		i = h
		goto a
	}
	a2 = Q + 1
	if uint32(a2) <= uint32((a1-S)&P) {
		d = R
		Q = a2
		aZ = S
		goto P
	}
	i = h
a:
	if i == 0 {
		s = 0
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l2 == j) != 0 {
		l = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a3 == 0 {
		l = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a5 = base.I32_rotl(a4, int32(15))
	a6 = a4 ^ 15104
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a7 != 0 {
		goto S
	}
	V = a6
	bd = a5
T:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = V * 81
	bg = 7
	W = 5
	X = base.I32_rotl(bf+base.I32_rotl(bd+V*9, bg)*W, bg) * W
	Y = X ^ bf + base.I32_rotl(X, int32(14))
	Z = Y ^ X + base.I32_rotl(Y, int32(26))
	bh = Z ^ Y + base.I32_rotl(Z, W)
	bi = bh ^ Z + base.I32_rotl(bh, int32(24))
	aa = a3 - 1
	bj = bi & aa
	bk = be + bj*20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		l = j
		goto b
	}
	e = bk
	ab = 0
	bm = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != bi|-2147483648 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bK == 0)|base.B2i32(bn != l2) != 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL != 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bM == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bN = Fn10589(m, bn, l2)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bO != 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bP == 0 {
		goto n
	}
h:
	bo = ab + (bj + 1)
	if bo&aa != 0 {
		goto V
	}
	ac = be
W:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		l = j
		goto b
	}
	bp = ab + 1
	if uint32(bp) <= uint32((bo-ad)&aa) {
		e = ac
		ab = bp
		bm = ad
		goto U
	}
	l = j
b:
	m.StepsLeft = b
	return l
z:
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b
	return 0
B:
	n = 1
	goto d
C:
	n = 0
	goto d
D:
	n = 0
	goto d
F:
	n = 0
	goto d
G:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l2 == f) != 0 {
		g = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ah == 0 {
		g = f
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = base.I32_rotl(ai, int32(15))
	ak = ai ^ 15104
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if al != 0 {
		goto X
	}
	y = ak
	ar = aj
Y:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = y * 81
	au = 7
	z = 5
	A = base.I32_rotl(at+base.I32_rotl(ar+y*9, au)*z, au) * z
	B = A ^ at + base.I32_rotl(A, int32(14))
	C = B ^ A + base.I32_rotl(B, int32(26))
	av = C ^ B + base.I32_rotl(C, z)
	aw = av ^ C + base.I32_rotl(av, int32(24))
	D = ah - 1
	ax = aw & D
	ay = as + ax*20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		g = f
		goto c
	}
	c = ay
	E = 0
	aA = az
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA != aw|-2147483648 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bu == 0)|base.B2i32(aB != l2) != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw == 0 {
		goto p
	}
o:
	m.StepsLeft = b - 1
	bx = Fn10589(m, aB, l2)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by != 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz == 0 {
		goto p
	}
i:
	aC = E + (ax + 1)
	if aC&D != 0 {
		goto aa
	}
	F = as
ab:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		g = f
		goto c
	}
	aD = E + 1
	if uint32(aD) <= uint32((aC-G)&D) {
		c = F
		E = aD
		aA = G
		goto Z
	}
	g = f
c:
	if g != 0 {
		s = g
		goto e
	}
	goto H
X:
	am = al
	an = ak
	w = l2 + 1
	ao = aj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = (an + am&255) * 9
	ap = base.I32_rotl(x+ao, int32(7)) * 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq != 0 {
		am = aq
		an = x
		w = w + 1
		ao = ap
		goto ac
	}
	y = x
	ar = ap
	goto Y
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bA
	goto c
p:
	goto ad
aa:
	F = c + 20
	goto ab
I:
	aF = -1
	goto J
K:
	m.StepsLeft = b
	return 0
L:
	k = l3
	goto M
N:
	aL = aK
	aM = aJ
	H = k + 1
	aN = aI
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = (aM + aL&255) * 9
	aO = base.I32_rotl(I+aN, int32(7)) * 5
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aP != 0 {
		aL = aP
		aM = I
		H = H + 1
		aN = aO
		goto ae
	}
	J = I
	aQ = aO
	goto O
af:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bI
	goto a
l:
	goto af
Q:
	R = d + 20
	goto R
S:
	a8 = a7
	a9 = a6
	T = l2 + 1
	ba = a5
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = (a9 + a8&255) * 9
	bb = base.I32_rotl(U+ba, int32(7)) * 5
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bc != 0 {
		a8 = bc
		a9 = U
		T = T + 1
		ba = bb
		goto ag
	}
	V = U
	bd = bb
	goto T
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bQ
	goto b
n:
	goto ah
V:
	ac = e + 20
	goto W
s:
	r = 0
	goto f
t:
	r = 0
	goto f
u:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	bq = Fn5112(m, bT, l2)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		ae = bq
		goto j
	}
	goto v
w:
	r = 0
	goto f
x:
	br = l3
	goto y
}
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, t, f, g, h, o, u, p, d, v, i, j, k, q, w int32
	var r, e, x, y, z, A, c, B, s int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if l != -1 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if f == l1 {
		goto h
	}
	if f == 0 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	g = f
	h = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != u {
		goto l
	}
	p = 1
	if o != 0 {
		g = g + p
		h = h + p
		goto k
	}
	d = 1
a:
	if d != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8454075, 8520442)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
o:
	m.StepsLeft = b - 1
	y = Fn5889(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y < 0 {
		goto p
	}
d:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if !(l < n) {
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = n - 1
	m.StepsLeft = b
	return
h:
	d = 1
	goto a
i:
	d = 0
	goto a
j:
	d = 0
	goto a
l:
	d = 0
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if i == l3 {
		goto q
	}
	if i == 0 {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	j = i
	k = l3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q != w {
		goto u
	}
	r = 1
	if q != 0 {
		j = j + r
		k = k + r
		goto t
	}
	e = 1
b:
	if e != 0 {
		goto o
	}
	goto n
q:
	e = 1
	goto b
r:
	e = 0
	goto b
s:
	e = 0
	goto b
u:
	e = 0
	goto b
c:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8454075, 8700080)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if B != 0 {
		goto e
	}
	s = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
e:
	goto d
	goto d
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, N, O, c, P, Q, R, t, u, k, l, v, S, w, e, x int32
	var n, o, y, T, z, f, A, p, q, B, U, C, g, D, E, r int32
	var s, F, V, G, h, H, I, d, W, X, Y, J, K, Z, aa, L int32
	var ab, i int32
	m.StepsLeft = a - 1
	j = Fn5471(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	c = Fn5506(m, O, j, -1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	t = 1
	u = 8535465
	if c == u {
		goto k
	}
	if c == 0 {
		goto l
	}
	k = c
	l = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v != S {
		goto n
	}
	w = 1
	if v != 0 {
		k = k + w
		l = l + w
		goto m
	}
	e = 1
c:
	if e != 0 {
		i = t
		goto d
	}
	x = 8542427
	if c == x {
		goto o
	}
	if c == 0 {
		goto p
	}
	n = c
	o = x
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if y != T {
		goto r
	}
	z = 1
	if y != 0 {
		n = n + z
		o = o + z
		goto q
	}
	f = 1
e:
	if f != 0 {
		goto s
	}
	A = 8678253
	if c == A {
		goto t
	}
	if c == 0 {
		goto u
	}
	p = c
	q = A
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != U {
		goto w
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto v
	}
	g = 1
f:
	if g != 0 {
		i = t
		goto d
	}
	D = 0
	E = 8680755
	if c == E {
		goto x
	}
	if c == 0 {
		goto y
	}
	r = c
	s = E
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if F != V {
		goto A
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto z
	}
	h = 1
g:
	if h != 0 {
		i = D
		goto d
	}
	H = 0
	if base.B2i32(l1 == H)|base.B2i32(l2 == H) != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if I == 0 {
		goto b
	}
	d = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if W != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Y = Fn5025(m, X, l2)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto h
	}
	K = d
C:
	m.StepsLeft = a - 1
	Z = Fn5983(m, 15)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5843(m, l0, 1714, K, Z, L, c, L)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = D
d:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
k:
	e = 1
	goto c
l:
	e = 0
	goto c
n:
	e = 0
	goto c
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	m.StepsLeft = a
	return 0
t:
	g = 1
	goto f
u:
	g = 0
	goto f
w:
	g = 0
	goto f
x:
	h = 1
	goto g
y:
	h = 0
	goto g
A:
	h = 0
	goto g
b:
	K = 0
	goto C
h:
	J = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if J != 0 {
		d = J
		goto B
	}
	goto b
	goto b
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, e, n, f, o, d, p, g, q, r int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	j = Fn5831(m, c+12, l2, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = n - 1000
	if uint32(f) <= 11 {
		goto c
	}
	d = 8466954
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5839(m, l0, l, l1, 2, e, d, 0, 8755739, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[105])))
	d = o
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5954(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, w, n, c, x, y, o, z, h, j, A, p, d, B, C int32
	var q, D, E, k, r, s, e, t, l, u, v, f int32
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		f = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		f = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == 0 {
		f = g
		goto a
	}
	c = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	o = y - 2
	if base.B2i32(o == 0)|base.B2i32(o == 12) != 0 {
		goto f
	}
	h = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		e = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A == 0 {
		e = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		e = h
		goto b
	}
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	q = C - 2
	if base.B2i32(q == 0)|base.B2i32(q == 12) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn5954(m, d)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(E == 0)
i:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 7 {
		goto j
	}
	if k == 0 {
		goto d
	}
	e = 0
b:
	t = e
k:
	l = base.B2i32(t == 0)
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 7 {
		goto m
	}
	if l == 0 {
		goto c
	}
	f = 0
a:
	m.StepsLeft = b
	return f
n:
	m.StepsLeft = b
	return base.B2i32(u != 7)
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = base.B2i32(z != 0)
	goto l
o:
	t = base.B2i32(r != 7)
	goto k
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = base.B2i32(D != 0)
	goto i
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		d = s
		goto g
	}
	goto o
j:
	if k == 0 {
		e = h
		goto b
	}
	goto d
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		c = v
		goto e
	}
	goto n
m:
	if l == 0 {
		f = g
		goto a
	}
	goto c
	goto c
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, n, e, f, g, o, p, q, r int32
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 24 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	if l1 != 0 {
		goto d
	}
	e = d
	f = d
	g = 0
e:
	m.StepsLeft = b - 1
	Fn5484(m, f, g, e, 17, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = n
	f = k
	g = l
	goto e
}
func Fn5987(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, e, j, k, f, l, n int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	switch g - 1 {
	case 0, 1, 2, 15, 16, 17, 18, 19, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45:
		goto a
	default:
	case 20, 27:
		goto g
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if f != 0 {
		c = f
		goto f
	}
	goto e
a:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
}
func Fn5989(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, l, e, n, h, o, d, f, i, p, j, k int32
	g = 0
	if l0 == g {
		goto a
	}
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	switch l {
	case 0:
		goto a
	default:
	case 9, 10, 13:
		goto d
	}
	c = c + 1
	goto c
b:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto b
d:
	m.StepsLeft = a - 1
	e = Fn5022(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	h = c + e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	d = h + 1
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(int32(1)<<(uint(f)%32)&9728 == i)|base.B2i32(13 < uint32(f)) == i {
		goto g
	}
h:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j != 0 {
		d = d + 1
		f = j
		goto f
	}
	k = e
	goto b
e:
	m.StepsLeft = a
	return 0
g:
	p = 32
	*(*uint8)(unsafe.Add(b, uint32(d-1))) = uint8(p)
	goto h
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var g, d, e, b, f, h, i, j, k, o, l, n int32
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if g != 0 {
		goto d
	}
	k = l1
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o == 0 {
		goto f
	}
b:
	if l2 != 0 {
		goto g
	}
	n = -1
h:
	m.StepsLeft = a
	return n
a:
	if l2 != 0 {
		goto i
	}
	l = 1
j:
	m.StepsLeft = a
	return l
d:
	d = l0 + 1
	e = l1
	b = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	switch f {
	case 0:
		goto a
	default:
	case 9, 10, 13:
		goto l
	}
	if uint32(b) < uint32(f) {
		goto b
	}
	if b == f {
		goto c
	}
	goto a
m:
	k = i
	goto e
c:
	h = 1
	i = e + h
	j = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if j != 0 {
		d = d + h
		e = i
		b = j
		goto k
	}
	goto m
l:
	if b == 32 {
		goto c
	}
	if uint32(b) <= 31 {
		goto b
	}
	goto a
f:
	m.StepsLeft = a
	return 0
i:
	l = -1
	goto j
g:
	n = 1
	goto h
}
func Fn6013(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, o, f, g, e, p, h, q, i, j, k, l, n, r, s int32
	d = 0
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	f = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if g != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if p == -554844497 {
		goto d
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	i = 0
	j = q
e:
	k = i
	l = j
	n = 4
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	m.StepsLeft = b - 1
	Fn5484(m, k, l, r, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	m.StepsLeft = b
	return
b:
	c = 0
	m.StepsLeft = b - 1
	Fn5484(m, c, c, c, 1, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
c:
	k = g
	l = d
	n = 500
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if h != 0 {
		i = h
		j = d
		goto e
	}
	goto a
	goto a
}
func Fn6014(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var i, c, j, g, f, h, a, d, k int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	switch l1 - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	case 19:
		f = 2
		goto c
	default:
	}
	if l1 != 1500 {
		goto b
	}
g:
	j = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	if j != 0 {
		goto h
	}
	g = 1
i:
	f = g
c:
	switch l1 - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		h = 8536861
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	case 33:
		goto A
	case 35, 36:
		goto B
	case 37:
		goto C
	case 38:
		goto D
	case 42:
		goto E
	case 43:
		goto F
	case 45:
		goto G
	case 47:
		goto H
	case 48:
		goto I
	case 49:
		goto J
	case 50:
		goto K
	case 51:
		goto L
	case 53:
		goto M
	case 54:
		goto N
	case 55:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 66:
		goto V
	case 68:
		goto W
	case 69:
		goto X
	case 70:
		goto Y
	case 72:
		goto Z
	case 73:
		goto aa
	case 74:
		goto ab
	case 77:
		goto ac
	case 78:
		goto ad
	case 79:
		goto ae
	case 80:
		goto af
	case 81:
		goto ag
	case 82:
		goto ah
	case 83:
		goto ai
	case 84:
		goto aj
	case 85:
		goto ak
	case 87:
		goto al
	case 88:
		goto am
	case 91:
		goto an
	case 94:
		goto ao
	case 95:
		goto ap
	case 109:
		goto aq
	case 113:
		goto ar
	case 114:
		goto d
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8:
		goto aD
	case 9:
		goto aE
	case 10:
		goto aF
	case 11:
		goto aG
	case 12:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15:
		goto d
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28:
		goto aW
	case 29:
		goto aX
	case 30:
		goto aY
	case 31:
		goto aZ
	case 32:
		goto a0
	case 33:
		goto a1
	case 34:
		goto a2
	case 35:
		goto a3
	case 36:
		goto a4
	case 37:
		goto a5
	case 38:
		goto a6
	case 39:
		goto a7
	case 40:
		goto a8
	case 41:
		goto a9
	case 42:
		goto ba
	case 43:
		goto bb
	case 44:
		goto bc
	case 45:
		goto bd
	case 46:
		goto be
	case 47:
		goto bf
	case 48:
		goto bg
	case 49:
		goto bh
	case 50:
		goto bi
	case 51:
		goto bj
	case 52:
		goto bk
	case 53:
		goto bl
	case 54:
		goto bm
	case 55:
		goto bn
	case 56:
		goto bo
	case 57:
		goto bp
	default:
	}
k:
	h = 8561202
n:
	a = h
a:
	d = 0
	*(*int32)(unsafe.Add(e, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(e, uint32(c))) = a
	m.StepsLeft = b - 1
	Fn6015(m, l0, 8, l1, f, d, d, d, d, 8736387, c)
	e = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto bq
	}
	goto f
b:
	f = 3
	goto c
h:
	g = 2
	goto i
bp:
	a = 8509094
	goto a
bo:
	a = 8395357
	goto a
bn:
	a = 8541695
	goto a
bm:
	a = 8541710
	goto a
bl:
	a = 8513568
	goto a
bk:
	a = 8587074
	goto a
bj:
	a = 8582616
	goto a
bi:
	a = 8423195
	goto a
bh:
	a = 8466188
	goto a
bg:
	a = 8510071
	goto a
bf:
	a = 8404284
	goto a
be:
	a = 8466202
	goto a
bd:
	a = 8466161
	goto a
bc:
	a = 8465729
	goto a
bb:
	a = 8390632
	goto a
ba:
	a = 8514525
	goto a
a9:
	a = 8404418
	goto a
a8:
	a = 8435876
	goto a
a7:
	a = 8514844
	goto a
a6:
	a = 8506699
	goto a
a5:
	a = 8560064
	goto a
a4:
	a = 8549817
	goto a
a3:
	a = 8578995
	goto a
a2:
	a = 8435398
	goto a
a1:
	a = 8491011
	goto a
a0:
	a = 8580056
	goto a
aZ:
	a = 8389756
	goto a
aY:
	a = 8392452
	goto a
aX:
	a = 8581155
	goto a
aW:
	a = 8568055
	goto a
aV:
	a = 8569219
	goto a
aU:
	a = 8558029
	goto a
aT:
	a = 8465648
	goto a
aS:
	a = 8392282
	goto a
aR:
	a = 8568079
	goto a
aQ:
	a = 8506626
	goto a
aP:
	a = 8523187
	goto a
aO:
	a = 8518534
	goto a
aN:
	a = 8444569
	goto a
aM:
	a = 8450232
	goto a
aL:
	a = 8392578
	goto a
aK:
	a = 8465629
	goto a
aJ:
	a = 8510521
	goto a
aI:
	a = 8435376
	goto a
aH:
	a = 8560187
	goto a
aG:
	a = 8435474
	goto a
aF:
	a = 8431040
	goto a
aE:
	a = 8465987
	goto a
aD:
	a = 8596379
	goto a
aC:
	a = 8448591
	goto a
aB:
	a = 8593569
	goto a
aA:
	a = 8391779
	goto a
az:
	a = 8561251
	goto a
ay:
	a = 8462345
	goto a
ax:
	a = 8557857
	goto a
aw:
	a = 8594437
	goto a
av:
	a = 8466413
	goto a
q:
	a = 8470357
	goto a
y:
	a = 8529055
	goto a
at:
	a = 8390663
	goto a
as:
	a = 8451822
	goto a
d:
	a = 8415225
	goto a
ar:
	a = 8596455
	goto a
af:
	a = 8528733
	goto a
aq:
	a = 8523205
	goto a
ap:
	a = 8494748
	goto a
ak:
	a = 8514176
	goto a
aj:
	a = 8596998
	goto a
m:
	a = 8415494
	goto a
l:
	a = 8389776
	goto a
ac:
	a = 8704950
	goto a
ad:
	a = 8553600
	goto a
z:
	a = 8718239
	goto a
A:
	a = 8707803
	goto a
ab:
	a = 8707440
	goto a
aa:
	a = 8572085
	goto a
S:
	a = 8582693
	goto a
v:
	a = 8707457
	goto a
ag:
	a = 8550141
	goto a
P:
	a = 8582332
	goto a
O:
	a = 8589205
	goto a
Q:
	a = 8588367
	goto a
ao:
	a = 8581964
	goto a
R:
	a = 8422340
	goto a
au:
	a = 8422480
	goto a
ah:
	a = 8582257
	goto a
Z:
	a = 8707427
	goto a
u:
	a = 8422419
	goto a
N:
	a = 8582411
	goto a
M:
	a = 8582449
	goto a
W:
	a = 8582294
	goto a
L:
	a = 8582371
	goto a
K:
	a = 8491178
	goto a
V:
	a = 8491138
	goto a
J:
	a = 8491096
	goto a
an:
	a = 8577371
	goto a
ai:
	a = 8589123
	goto a
I:
	a = 8491580
	goto a
H:
	a = 8544582
	goto a
U:
	a = 8553812
	goto a
G:
	a = 8553188
	goto a
ae:
	a = 8690984
	goto a
Y:
	a = 8524269
	goto a
X:
	a = 8524420
	goto a
T:
	a = 8412874
	goto a
F:
	a = 8582514
	goto a
E:
	a = 8582484
	goto a
C:
	a = 8447071
	goto a
D:
	a = 8582590
	goto a
al:
	a = 8422377
	goto a
B:
	a = 8582561
	goto a
am:
	a = 8478844
	goto a
x:
	a = 8707482
	goto a
w:
	a = 8553465
	goto a
t:
	a = 8522376
	goto a
s:
	a = 8522346
	goto a
r:
	a = 8415439
	goto a
j:
	a = 8466106
	goto a
p:
	a = 8537388
	goto a
o:
	a = 8536896
	goto a
bq:
	m.StepsLeft = b
	return
}
func Fn6018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var n, c, j, h, k, a, o, l, e, f, g, p, i, q int32
	n = m.G0
	c = n - 32
	m.G0 = c
	j = 3
	h = 1
	switch l1 - h {
	case 0:
		goto d
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		k = 8536861
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 22:
		goto p
	case 23:
		goto q
	case 24:
		goto r
	case 31:
		goto s
	case 32:
		goto t
	case 33:
		goto u
	case 35, 36:
		goto v
	case 37:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	case 43:
		goto z
	case 45:
		goto A
	case 47:
		goto B
	case 48:
		goto C
	case 49:
		goto D
	case 50:
		goto E
	case 51:
		goto F
	case 53:
		goto G
	case 54:
		goto H
	case 55:
		goto I
	case 56:
		goto J
	case 58:
		goto K
	case 59:
		goto L
	case 60:
		goto M
	case 61:
		goto N
	case 63:
		goto O
	case 66:
		goto P
	case 68:
		goto Q
	case 69:
		goto R
	case 70:
		goto S
	case 72:
		goto T
	case 73:
		goto U
	case 74:
		goto V
	case 77:
		goto W
	case 78:
		goto X
	case 79:
		goto Y
	case 80:
		goto Z
	case 81:
		goto aa
	case 82:
		goto ab
	case 83:
		goto ac
	case 84:
		goto ad
	case 85:
		goto ae
	case 87:
		goto af
	case 88:
		goto ag
	case 91:
		goto ah
	case 94:
		goto ai
	case 95:
		goto aj
	case 109:
		goto ak
	case 113:
		goto al
	case 114:
		goto b
	case 115:
		goto am
	case 116:
		goto an
	case 117:
		goto ao
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 13:
		goto aC
	case 14:
		goto aD
	case 15:
		goto b
	case 16:
		goto aE
	case 17:
		goto aF
	case 18:
		goto aG
	case 19:
		goto aH
	case 20:
		goto aI
	case 21:
		goto aJ
	case 22:
		goto aK
	case 23:
		goto aL
	case 24:
		goto aM
	case 25:
		goto aN
	case 26:
		goto aO
	case 27:
		goto aP
	case 28:
		goto aQ
	case 29:
		goto aR
	case 30:
		goto aS
	case 31:
		goto aT
	case 32:
		goto aU
	case 33:
		goto aV
	case 34:
		goto aW
	case 35:
		goto aX
	case 36:
		goto aY
	case 37:
		goto aZ
	case 38:
		goto a0
	case 39:
		goto a1
	case 40:
		goto a2
	case 41:
		goto a3
	case 42:
		goto a4
	case 43:
		goto a5
	case 44:
		goto a6
	case 45:
		goto a7
	case 46:
		goto a8
	case 47:
		goto a9
	case 48:
		goto ba
	case 49:
		goto bb
	case 50:
		goto bc
	case 51:
		goto bd
	case 52:
		goto be
	case 53:
		goto bf
	case 54:
		goto bg
	case 55:
		goto bh
	case 56:
		goto bi
	case 57:
		goto bj
	default:
	}
e:
	k = 8561202
h:
	a = k
a:
	if l0 == 0 {
		e = j
		f = h
		goto c
	}
	o = *(*int32)(unsafe.Add(d, uint32(l0)+32))
	if o == 0 {
		e = j
		f = h
		goto c
	}
	if l1 == 32 {
		goto bk
	}
	l = 3
bl:
	e = l
	f = 5
c:
	if l2 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(d, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(d, uint32(c)+16)) = a
	i = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, f, l1, e, l2, i, i, i, 8735623, c+16)
	d = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto bn
	}
bo:
	m.G0 = c + 32
	m.StepsLeft = b
	return
bj:
	a = 8509094
	goto a
bi:
	a = 8395357
	goto a
bh:
	a = 8541695
	goto a
bg:
	a = 8541710
	goto a
bf:
	a = 8513568
	goto a
be:
	a = 8587074
	goto a
bd:
	a = 8582616
	goto a
bc:
	a = 8423195
	goto a
bb:
	a = 8466188
	goto a
ba:
	a = 8510071
	goto a
a9:
	a = 8404284
	goto a
a8:
	a = 8466202
	goto a
a7:
	a = 8466161
	goto a
a6:
	a = 8465729
	goto a
a5:
	a = 8390632
	goto a
a4:
	a = 8514525
	goto a
a3:
	a = 8404418
	goto a
a2:
	a = 8435876
	goto a
a1:
	a = 8514844
	goto a
a0:
	a = 8506699
	goto a
aZ:
	a = 8560064
	goto a
aY:
	a = 8549817
	goto a
aX:
	a = 8578995
	goto a
aW:
	a = 8435398
	goto a
aV:
	a = 8491011
	goto a
aU:
	a = 8580056
	goto a
aT:
	a = 8389756
	goto a
aS:
	a = 8392452
	goto a
aR:
	a = 8581155
	goto a
aQ:
	a = 8568055
	goto a
aP:
	a = 8569219
	goto a
aO:
	a = 8558029
	goto a
aN:
	a = 8465648
	goto a
aM:
	a = 8392282
	goto a
aL:
	a = 8568079
	goto a
aK:
	a = 8506626
	goto a
aJ:
	a = 8523187
	goto a
aI:
	a = 8518534
	goto a
aH:
	a = 8444569
	goto a
aG:
	a = 8450232
	goto a
aF:
	a = 8392578
	goto a
aE:
	a = 8465629
	goto a
aD:
	a = 8510521
	goto a
aC:
	a = 8435376
	goto a
aB:
	a = 8560187
	goto a
aA:
	a = 8435474
	goto a
az:
	a = 8431040
	goto a
ay:
	a = 8465987
	goto a
ax:
	a = 8596379
	goto a
aw:
	a = 8448591
	goto a
av:
	a = 8593569
	goto a
au:
	a = 8391779
	goto a
at:
	a = 8561251
	goto a
as:
	a = 8462345
	goto a
ar:
	a = 8557857
	goto a
aq:
	a = 8594437
	goto a
ap:
	a = 8466413
	goto a
k:
	a = 8470357
	goto a
s:
	a = 8529055
	goto a
an:
	a = 8390663
	goto a
am:
	a = 8451822
	goto a
b:
	a = 8415225
	goto a
al:
	a = 8596455
	goto a
Z:
	a = 8528733
	goto a
ak:
	a = 8523205
	goto a
aj:
	a = 8494748
	goto a
ae:
	a = 8514176
	goto a
ad:
	a = 8596998
	goto a
g:
	a = 8415494
	goto a
f:
	a = 8389776
	goto a
W:
	a = 8704950
	goto a
X:
	a = 8553600
	goto a
t:
	a = 8718239
	goto a
u:
	a = 8707803
	goto a
V:
	a = 8707440
	goto a
U:
	a = 8572085
	goto a
M:
	a = 8582693
	goto a
p:
	a = 8707457
	goto a
aa:
	a = 8550141
	goto a
J:
	a = 8582332
	goto a
I:
	a = 8589205
	goto a
K:
	a = 8588367
	goto a
ai:
	a = 8581964
	goto a
L:
	a = 8422340
	goto a
ao:
	a = 8422480
	goto a
ab:
	a = 8582257
	goto a
T:
	a = 8707427
	goto a
o:
	a = 8422419
	goto a
H:
	a = 8582411
	goto a
G:
	a = 8582449
	goto a
Q:
	a = 8582294
	goto a
F:
	a = 8582371
	goto a
E:
	a = 8491178
	goto a
P:
	a = 8491138
	goto a
D:
	a = 8491096
	goto a
ah:
	a = 8577371
	goto a
ac:
	a = 8589123
	goto a
C:
	a = 8491580
	goto a
B:
	a = 8544582
	goto a
O:
	a = 8553812
	goto a
A:
	a = 8553188
	goto a
Y:
	a = 8690984
	goto a
S:
	a = 8524269
	goto a
R:
	a = 8524420
	goto a
N:
	a = 8412874
	goto a
z:
	a = 8582514
	goto a
y:
	a = 8582484
	goto a
w:
	a = 8447071
	goto a
x:
	a = 8582590
	goto a
af:
	a = 8422377
	goto a
v:
	a = 8582561
	goto a
ag:
	a = 8478844
	goto a
r:
	a = 8707482
	goto a
q:
	a = 8553465
	goto a
n:
	a = 8522376
	goto a
m:
	a = 8522346
	goto a
l:
	a = 8415439
	goto a
d:
	a = 8466106
	goto a
j:
	a = 8537388
	goto a
i:
	a = 8536896
	goto a
bk:
	l = 2
	goto bl
bm:
	*(*int32)(unsafe.Add(d, uint32(c))) = a
	g = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, f, l1, e, g, g, g, g, 8736387, c)
	d = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto bo
	}
bn:
	m.StepsLeft = b
	return
}
func Fn6122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, e, c, f, g, h int32
	if l0 == 0 {
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
			d = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
			if d != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(j)+72)) = 2855
			} else {
			}
			if l1&524288 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if e == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn5503(m, e, 0)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
		}
		m.StepsLeft = b
		return
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1 & c
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 133921791
	f = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & c
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l1)>>24)&g
	h = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
	m.StepsLeft = b
	return
}
func Fn6134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, j, b, e, f, g, i, c int32
	h = 0
	j = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if 9 < uint32((j-48)&255) {
		c = h
		goto a
	}
	b = l0 + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if e == 0 {
		goto c
	}
	if uint32((e-48)&255) < 10 {
		b = b + 1
		goto b
	}
	if 25 < uint32((e&223-65)&255) {
		c = h
		goto a
	}
c:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b
	f = b
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	i = base.B2i32(g == 0)
	if g == 0 {
		c = i
		goto a
	}
	if uint32((g&223-65)&255) < 26 {
		f = f + 1
		goto d
	}
	c = i
a:
	m.StepsLeft = a
	return c
}
func Fn6138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var d, c, f, g, a, h, i, j, e int32
	if l1 == 0 {
		goto c
	}
	d = l0
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	g = base.B2i32(c != f)
	if c == f {
		e = g
		goto a
	}
	a = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	h = a - 33
	if int32(1)<<(uint(h)%32)&13949 != 0 {
		goto e
	}
	i = 0
f:
	if i|base.B2i32(uint32(a-94) < 3) != 0 {
		goto b
	}
	switch a - 124 {
	case 0, 2:
		goto b
	default:
	}
	if uint32((a-48)&255) < 10 {
		goto b
	}
	if 25 < uint32((a&223-65)&255) {
		e = g
		goto a
	}
b:
	j = 1
	d = d + j
	c = c - j
	goto d
a:
	m.StepsLeft = b
	return e
c:
	e = 1
	goto a
e:
	i = base.B2i32(uint32(h) <= 13)
	goto f
}
func Fn6144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, h, n, f, o, p, q, r, c, s, i, t, u, v, j int32
	var w, g, k, x, y, z, d int32
	_ = y
	e = 0
	if l0 == e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn10604(m, l0, 8679189)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn5163(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p != 0 {
		goto e
	}
	c = 0
f:
	m.StepsLeft = a - 1
	Fn5152(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn6190(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto g
	}
c:
	m.StepsLeft = a - 1
	j = Fn6190(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		d = e
		goto b
	}
	g = j
g:
	m.StepsLeft = a - 1
	k = Fn5277(m, 3030, 3029, g, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn6168(m, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
d:
	h = 0
	m.StepsLeft = a - 1
	Fn10345(m, h, 2, 8448158, h)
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
e:
	m.StepsLeft = a - 1
	q = Fn5160(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto f
}
func Fn6148(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d + -64
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8533890
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8408695
	m.StepsLeft = a - 1
	Fn1396(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8670138
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8495037
	m.StepsLeft = a - 1
	Fn1396(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[106]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8495076
	m.StepsLeft = a - 1
	Fn1396(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(c))) = 8443751
	m.StepsLeft = a - 1
	Fn1396(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, l, n, o, p, q int32
	var d int64
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	if c == 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 18
	m.StepsLeft = b - 1
	i = Fn5022(m, 8568525)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	m.StepsLeft = b - 1
	l = Fn5022(m, 8509289)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
		goto d
	}
b:
	m.StepsLeft = b
	return
}
func Fn6158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, l, e, f, n, o, i, p, g, j, q, r, s, t, u int32
	var k, v, w, h int32
	d = 0
	if l0 == d {
		h = d
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		h = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if e == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = e
b:
	m.StepsLeft = b
	return h
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn5402(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto k
	}
	k = g
l:
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4563(m, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4975(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = u
	goto l
}
func Fn6163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, d, e, g, h, i int32
	f = m.G0
	a = f - 48
	m.G0 = a
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l1)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l2
	m.StepsLeft = b - 1
	Fn10345(m, 0, l0, 8604459, a+16)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(c, uint32(a))) = l2
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8461360, a)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
d:
	*(*int32)(unsafe.Add(c, uint32(a)+40)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+36)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = l2
	m.StepsLeft = b - 1
	Fn10345(m, 0, l0, 8604482, a+32)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, i, j, d, k, g, l, c, n int32
	_ = i
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 == h {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn6157(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	m.StepsLeft = b
	return
}
func Fn6214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, j, h, c, i, k, d, e, f, l, n, o int32
	g = 0
	j = *(*int32)(unsafe.Add(b, _consts[107]))
	if g < j {
		goto a
	}
	h = g
b:
	c = g
	i = 10469120
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != h {
		goto d
	}
	d = h
e:
	e = l0
	f = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < f {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[108])))
	o = n | e
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	m.StepsLeft = a
	return d + 1
a:
	h = j
	goto b
h:
	c = c + 1
	i = i + 4
	goto c
d:
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	if k < l0 {
		goto h
	}
	d = c
	goto e
g:
	l = e&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(l)
	e = int32(uint32(e) >> 6)
	f = f - 1
	goto f
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, d, c, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto b
	}
c:
	if l2 == 0 {
		goto d
	}
	if base.B2i32(b == 0)|base.B2i32(b != l3-16) != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 255 {
		goto a
	}
	d = l3
	c = b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 - j
	e = d
	f = c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 - (g + h)
	goto c
d:
	e = l3
	f = 0
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2147090432
	d = l3 + 16
	c = l3
	goto e
}
func Fn6292(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, f, j, e, c, d, k, g, l int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[109]))
	if uint32(f) <= 5 {
		goto b
	}
	e = 8465799
c:
	m.StepsLeft = a - 1
	c = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(l)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[110])))
	e = j
	goto c
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn6321(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, e, q, r, f, g, c, h, s, t, i int32
	var u, v, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k == l {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn6410(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		j = 0
	}
f:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn6406(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = o
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn6407(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = v
	j = i
	goto f
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto g
	}
	c = g
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	h = c
j:
	m.StepsLeft = a - 1
	s = Fn6398(m, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	e = Fn6407(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = r
	m.StepsLeft = a
	return e
g:
	c = f
	goto h
i:
	h = l2
	goto j
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, e, q, r, f, g, c, h, s, t, i int32
	var u, v, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k != l {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn6410(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		j = 0
	}
f:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn6406(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = o
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn6407(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = v
	j = i
	goto f
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto g
	}
	c = g
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	h = c
j:
	m.StepsLeft = a - 1
	s = Fn6398(m, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	e = Fn6407(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = base.B2i32(r == 0)
	m.StepsLeft = a
	return e
g:
	c = f
	goto h
i:
	h = l2
	goto j
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	o := m.M
	var c, b, e, p, d, f, g, h, i, j, k, l, n, q, v, r int32
	var s, t, u int32
	c = l1
	b = l2
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != 0 {
			p = 4
			if uint32(p) <= uint32(b) {
				d = p
			} else {
				d = b
			}
			if uint32(b) <= 3 {
				g = 0
				i = 1
				k = d
				n = c
				f = g
				h = i
				j = k
				l = n
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if j == 0 {
						u = f
						break
					}
					q = 1
					v = int32(*(*int8)(unsafe.Add(o, uint32(l))))
					g = h*v + f
					i = h * 10
					k = j - q
					n = l - q
					f = g
					h = i
					j = k
					l = n
					continue
					break
				}
			} else {
				r = *(*int32)(unsafe.Add(o, uint32(c-3)))
				s = 983055
				t = int32(uint32(r)>>8)&s + r&s*10
				u = t&255*100 + int32(uint32(t)>>16)
			}
			*(*int32)(unsafe.Add(o, uint32(l0+e<<2))) = u
			c = c - d
			b = b - d
			e = e + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, e, d, A, o, f, g, h, p, q, r, i, s, j int32
	var k, l, t, u, v, n, w, x, B, C, D, E int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, _consts[2]))
	e = *(*int32)(unsafe.Add(b, uint32(z)+92))
	if l1 == e {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if d == A {
		goto e
	}
f:
	if d != 5 {
		goto b
	}
	k = l1 + 16
	l = 8559478
	t = 5
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if u == v {
		goto h
	}
	x = u - v
i:
	if x != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(b, uint32(B)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8620316, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4418(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto j
e:
	o = 16
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = l1 + o
	h = e + o
	p = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == r {
		goto l
	}
	j = q - r
d:
	if j == 0 {
		goto a
	}
	goto f
l:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto k
	}
	j = f
	goto d
h:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto g
	}
	x = 0
	goto i
c:
	m.StepsLeft = a
	return
}
func Fn6496(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, 735, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 26) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn6499(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, c, o, f, p, g, h, i, d, j, k, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 1 {
		goto b
	}
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 6 {
		goto c
	}
	k = 0
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, 738, k, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == 127)|base.B2i32(uint32(j) < 32) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn6504(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, j, r, k, l, s int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 1 {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, 743, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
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
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(j-33) <= 93 {
		goto g
	}
	k = 1
h:
	if k == 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	r = Fn10485(m, j)
	b = m.M
	a = m.StepsLeft
	k = r
	goto h
}
func Fn6507(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, 746, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 6) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, j, e, f, g, k, l, n, h, o, p, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l3 != 0 {
		goto d
	}
e:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(f)
	m.StepsLeft = b - 1
	g = Fn6516(m, l0, f, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = p
f:
	m.StepsLeft = b
	return i
c:
	i = d
	goto f
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, e, l2, l3)
	goto e
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, j, k, l, n, o, e, p int32
	if l2 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn4978(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l2 != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn6516(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return k
c:
	f = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	g = Fn6516(m, l0, f, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, d, l1, l2)
	goto e
}
func Fn6549(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, g, p, q, r, h, s, t, u, d, e int32
	var i, v, f, w, x int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn709(m, k, 8461380, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = 0
	m.StepsLeft = a - 1
	p = Fn10729(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn5419(m, 0, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = u - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	f = v
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn6183(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6548(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6187(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6558(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, f, q, g, r, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x, y, z int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn696(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = d
	k = 9
	l = i
f:
	n = 0
	m.StepsLeft = a - 1
	Fn672(m, k, l, n, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x-16)))
	m.StepsLeft = a - 1
	Fn6602(m, y, o, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn6583(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, f, q, g, r, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x, y int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn696(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = d
	k = 9
	l = i
f:
	n = 0
	m.StepsLeft = a - 1
	Fn672(m, k, l, n, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6577(m, x-72, l1, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn6592(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, q, k, r, c, s, l, n, t, o, d, p, u, v, e int32
	var f, g, h, w, x, y int32
	i = 0
	j = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != j {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o == 0 {
		goto b
	}
	d = o
f:
	p = 16
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn10596(m, d+p)
	b = m.M
	a = m.StepsLeft
	if u == v {
		goto b
	}
	e = c
	f = 9
	g = 1
	h = p
c:
	m.StepsLeft = a - 1
	Fn672(m, f, g, 0, h, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	Fn4470(m, x, 8443070, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = 1
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		e = 0
		f = j
		g = i
		h = i
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	l = 1
	m.StepsLeft = a - 1
	n = Fn689(m, c, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto f
	}
	e = c
	f = 9
	g = l
	h = 16
	goto c
}
func Fn6597(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, g, z, c, G, A, H, o, h, I, p, i, J, K, q, j int32
	var L, N, k, O, P, Q, B, d, e, r, R, C, l, s, S, T int32
	var n, t, U, V, f, u, v, D, W, X, w, x, E, Y, Z, y int32
	var aa int32
	F = m.G0
	g = F - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = z - 72
	m.StepsLeft = a - 1
	Fn6578(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(z-24)))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if base.B2i32(A == H)&base.B2i32(A != -1) != 0 {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = o
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if I&4 != 0 {
		goto j
	}
	q = 8
	j = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		k = h
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L+q))))
	if N != 0 {
		goto l
	}
	q = q + 24
	j = j + 1
	goto k
i:
	m.StepsLeft = a
	return
c:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
	m.G0 = g + 16
	m.StepsLeft = a
	return
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(g)+12))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if O == P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = Q + 1
	B = g + 12
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(e) < uint32(d) {
		goto m
	}
	r = e
n:
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = R & 4
	if C != 0 {
		goto o
	}
	n = e
	t = e*24 + 8
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == r {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+t))))
	if V != 0 {
		f = n
		goto e
	}
	n = n + 1
	t = t + 24
	goto p
a:
	*(*int32)(unsafe.Add(b, uint32(g+12))) = k
	goto d
j:
	p = 8
	i = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		k = h
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J+p))))
	if K == 0 {
		p = p + 16
		i = i + 1
		goto q
	}
	k = i
	goto a
l:
	k = j
	goto a
f:
	goto d
m:
	r = d
	goto n
b:
	goto f
e:
	if uint32(d) <= uint32(f) {
		goto b
	}
	if C != 0 {
		goto r
	}
	w = f
	x = f*24 + 32
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == d-1 {
		goto g
	}
	E = w + 1
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+x))))
	if Z == 0 {
		w = E
		x = x + 24
		goto s
	}
	y = E
h:
	*(*int32)(unsafe.Add(b, uint32(B))) = y
	goto f
o:
	l = e
	s = e<<4 | 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == r {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+s))))
	if T != 0 {
		f = l
		goto e
	}
	l = l + 1
	s = s + 16
	goto t
g:
	y = d
	goto h
r:
	u = f
	v = f<<4 + 24
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == d-1 {
		goto g
	}
	D = u + 1
	W = *(*int32)(unsafe.Add(b, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+v))))
	if X == 0 {
		u = D
		v = v + 16
		goto u
	}
	y = D
	goto h
}
func Fn6619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, d, i, j, q, c, k, r, l, s, t, u, n, v, f int32
	var h, o, w, g, x, y int32
	_ = t
	e = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	c = q
b:
	k = 0
	if base.B2i32(c == k)|base.B2i32(l1 < k) != 0 {
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn6611(m, d+8, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if l == 0 {
		goto e
	}
	n = l
f:
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = n
	h = v
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 0
	if base.B2i32(f == o)|base.B2i32(h <= o) != 0 {
		g = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+24))
	f = w
	h = h - 1
	goto g
c:
	m.StepsLeft = a - 1
	Fn6606(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s == 5 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = u
	goto f
i:
	m.StepsLeft = a - 1
	t = Fn6550(m, c)
	b = m.M
	a = m.StepsLeft
	goto j
h:
	m.StepsLeft = a - 1
	Fn6612(m, l0, g, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, e, o, f, p, g, q, h, r, i, s, j, k, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[115]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn6525(m, e, n)
	a = m.M
	b = m.StepsLeft
	f = o
e:
	if f != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn6525(m, g, p)
	a = m.M
	b = m.StepsLeft
	h = q
g:
	if h != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[117]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn6525(m, i, r)
	a = m.M
	b = m.StepsLeft
	j = s
i:
	if j != 0 {
		goto a
	}
	k = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, t, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = k
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 8665135, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		c = k
		goto c
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
c:
	m.StepsLeft = b
	return c
d:
	f = 0
	goto e
f:
	h = 0
	goto g
h:
	j = 0
	goto i
b:
	m.StepsLeft = b
	return 0
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, k, f, l, d, n, g, o, p, h, q, i, r int32
	j = m.G0
	c = j - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn4956(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	f = 0
	m.StepsLeft = a - 1
	Fn4504(m, e, 8, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c + 28
	m.StepsLeft = a - 1
	Fn6638(m, d, 8509289, 0, 8568525, 36)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	o = Fn6639(m, c+12, d, l2, 0, c+24, l3-g, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+28))
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	i = q - 1
	*(*int32)(unsafe.Add(b, uint32(h))) = i
	if i == 0 {
		goto c
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6640(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6646(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var s, e, b, t, d, j, f, h, i, u, v, w, n, x, k, y int32
	var o, z, A, p, B, q, C, l, c, D, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	b = l0
g:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 0 {
		r = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	d = e + 12
	j = 0
	if base.B2i32(b == j)|base.B2i32(d == j) == j {
		goto h
	}
	if d == 0 {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
i:
	l = -1
f:
	c = l
c:
	if c < 0 {
		goto b
	}
	if uint32(c) <= 255 {
		goto j
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		goto d
	}
	if 1048575 < uint32(c-65536) {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = b + D
	goto g
e:
	m.G0 = e + 16
	m.StepsLeft = g
	return r
k:
	r = -1
	goto e
b:
	goto k
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = f & 255
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= f {
		goto l
	}
	if i < 2 {
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < u {
		goto a
	}
	if uint32(f) <= 4294967263 {
		goto m
	}
	if i == 2 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < w {
		goto a
	}
	if uint32(f) <= 4294967279 {
		goto n
	}
	if uint32(i) < 4 {
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = h<<18&1835008 | A&63<<12
	if uint32(p-1114112) < 4293918720 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	q = 63
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	c = B&q | C&q<<6 | p
	goto c
l:
	if i <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = h
	goto c
m:
	if uint32(f) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	c = h<<6&1984 | v&63
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	n = h << 12 & 61440
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	k = n | x&63<<6
	if uint32(k) < 2048 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	o = k | y&63
	if uint32(k) < 55296 {
		l = o
		goto f
	}
	if uint32(n) < 57344 {
		goto a
	}
	l = o
	goto f
j:
	if 31 < uint32(c) {
		goto d
	}
	if 13 < uint32(c) {
		goto b
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, u, v, j, w, x, d, g, k, l, y int32
	var z, f, A, B, C, D, n, h, c, o, E, F, G, i int32
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto e
	}
	s = 10612480
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[57]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[57]))))
	w = *(*int32)(unsafe.Add(a, _consts[118]))
	x = base.I32_rem_u_s(u*(j*j)+l2, w)
	d = x<<4 + 10612496
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == g {
		f = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 == l {
		goto g
	}
	if uint32(l2) < uint32(l) {
		f = g
		goto a
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d = s + z<<4
	goto f
b:
	m.StepsLeft = b
	return i
c:
	if h == 0 {
		i = e
		goto b
	}
	c = p
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if F == o {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c = G
	goto i
e:
	n = 0
j:
	h = n
	goto c
k:
	if f != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	C = Fn6659(m, r, B, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto m
	}
	n = C
	goto j
a:
	goto k
g:
	m.StepsLeft = b - 1
	y = Fn2579(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto h
	}
	f = d
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = A
	goto c
m:
	m.StepsLeft = b
	return 0
n:
	i = c
	goto b
d:
	goto n
}
func Fn6691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_ = k
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	switch g - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn6698(m, c, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = f
	goto d
j:
	m.StepsLeft = a - 1
	v = Fn6686(m, c, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
i:
	m.StepsLeft = a - 1
	t = Fn6695(m, c, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
h:
	m.StepsLeft = a - 1
	r = Fn6684(m, c, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
g:
	m.StepsLeft = a - 1
	p = Fn6681(m, c, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
f:
	m.StepsLeft = a - 1
	n = Fn6679(m, c, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
e:
	m.StepsLeft = a - 1
	d = Fn6670(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
b:
	e = 0
l:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	i = Fn6671(m, d, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		e = d
		goto l
	}
	m.StepsLeft = a - 1
	k = Fn6672(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, e int32
	if l0 == 0 {
		goto b
	}
	c = l0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	switch g - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	}
	m.StepsLeft = a - 1
	z = Fn6698(m, c, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
j:
	m.StepsLeft = a
	return e
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = f
	goto c
i:
	m.StepsLeft = a - 1
	x = Fn6686(m, c, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
h:
	m.StepsLeft = a - 1
	v = Fn6695(m, c, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
g:
	m.StepsLeft = a - 1
	t = Fn6684(m, c, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
f:
	m.StepsLeft = a - 1
	r = Fn6681(m, c, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
e:
	m.StepsLeft = a - 1
	p = Fn6679(m, c, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	d = Fn6711(m, c, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	k = Fn6671(m, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto j
	}
	m.StepsLeft = a - 1
	n = Fn6672(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
}
func Fn6713(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	switch f - 1 {
	case 0, 2, 7, 8, 9:
		goto c
	case 1:
		goto d
	case 3:
		goto e
	default:
		d = c
	case 6:
		goto f
	case 10:
		goto g
	}
b:
	m.StepsLeft = a
	return d
f:
	m.StepsLeft = a - 1
	w = Fn6682(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
g:
	m.StepsLeft = a - 1
	u = Fn6689(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
e:
	m.StepsLeft = a - 1
	s = Fn6688(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
d:
	m.StepsLeft = a - 1
	q = Fn6663(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 198 <= uint32(e) {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(e<<5+l<<2)+uint32(_consts[120])))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 2 {
		goto i
	}
	m.StepsLeft = a - 1
	j = Fn6672(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
i:
	m.StepsLeft = a - 1
	h = Fn6689(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var c, e, a, d, f, g, h, i, j int32
	c = l0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 4
	if uint32(l1) < uint32(e) {
		j = c
		goto b
	}
	a = *(*int32)(unsafe.Add(k, uint32(c)))
	d = 16843009
	f = -1
	g = a ^ l2*16843009
	h = ((a^640034342-d|(a^218959117-d|(a-d)))&(a^f) | (g-d)&(g^f)) & -2139062144
	if h == 0 {
		c = e
		goto a
	}
	i = 16843009
	j = e + int32(uint32((h-1)&i*i)>>24) - 5
b:
	m.StepsLeft = b
	return j
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[121])))
	if e != 255 {
		goto a
	}
	if c == 35 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
c:
	d = l1
d:
	m.StepsLeft = b
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 10639438
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3466
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + (g ^ -1)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h + (i ^ -1)
	m.StepsLeft = b - 1
	j = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j != 0 {
		d = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3467
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b
	return 0
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, g, d, h, o, i, v, w, x, p, c, y, z, A, e int32
	var j, q, r, k, s, B, t, u, C, f, D, E, F, G, H int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = l2 - l1
	g = l1
	d = l
	h = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		p = d
		goto b
	}
	i = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[57]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[57]))))
	if w == x {
		g = g + i
		d = d + i
		h = h - i
		goto d
	}
	c = 0
f:
	if c == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
i:
	m.StepsLeft = b
	return l2
b:
	c = p
	goto f
e:
	p = l + n
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, y, l1, 18)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3453
		m.StepsLeft = b
		return l1
	}
c:
	m.StepsLeft = b
	return 0
h:
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == e {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k == 1 {
		goto j
	}
	s = 0
k:
	if s == 0 {
		goto l
	}
	u = q
m:
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f = C
a:
	if f&-3 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	E = Fn6743(m, l0, 8647918, 6)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, G, l1, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3453
	m.StepsLeft = b
	return l1
j:
	s = q
	goto k
l:
	if k == 0 {
		f = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(B+k<<2-4)))
	if t == 0 {
		f = e
		goto a
	}
	u = t
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3476
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b
	return l1 + (c - D)
}
func Fn6807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, l, n, d, o, p, e, f, g, q, r int32
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto c
	}
	e = c
d:
	m.StepsLeft = a
	return e
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(f) <= 1114111 {
		goto f
	}
g:
	c = c + 1
	goto b
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[122]))))
	if i != 255 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 59 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6730(m, l, c, 28)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
i:
	m.StepsLeft = a - 1
	o = Fn6809(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto d
h:
	d = c + 1
	goto i
a:
	m.StepsLeft = a
	return 0
f:
	g = f << 4
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[122]))))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g | r
	goto g
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, n, c, f, d, o, p, e, i, j, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 1 - h
	f = n + h<<2 - 4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 == o {
		goto g
	}
a:
	c = c + 1
	f = f - 4
	goto e
b:
	m.StepsLeft = b
	return l
c:
	l = k
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	k = j
	goto c
f:
	e = 0
	if l2 == e {
		l = e
		goto b
	}
	i = e
	j = e
	goto d
h:
	if l2 == 0 {
		k = d
		goto c
	}
	i = 0 - c
	j = d
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 2 {
		goto h
	}
	goto a
	goto a
}
func Fn6873(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, q, r, e, f, n, s, t, u, g int32
	var o, p int32
	_ = u
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	c = base.B2i32(j == h)
	d = h
	k = i
	l = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	e = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	n = 0
	if base.B2i32(base.B2i32(f == 101)|base.B2i32(f == 189) == n)&base.B2i32(f != 181) == n {
		goto e
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	u = Fn2339(m, t)
	b = m.M
	a = m.StepsLeft
	g = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if p == g {
		e = g
		goto d
	}
	c = 0
	d = g
	k = o
	l = p
	goto a
c:
	q = *(*int32)(unsafe.Add(b, uint32(k)))
	r = *(*int32)(unsafe.Add(b, uint32(q+l<<2-4)))
	c = 1
	d = r
	goto a
f:
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if s == 2 {
		goto f
	}
	goto b
	goto b
}
func Fn6875(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, s, t, e, l, n, o, p, u, v int32
	var w, f, q, r int32
	_ = w
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	c = base.B2i32(i == g)
	j = h
	d = g
	k = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	e = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	n = l - 179
	if int32(1)<<(uint(n)%32)&165 != 0 {
		goto e
	}
	o = 0
f:
	p = 0
	if base.B2i32(o == p)&base.B2i32(l != 101) == p {
		goto g
	}
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	w = Fn2339(m, v)
	b = m.M
	a = m.StepsLeft
	f = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if r == f {
		e = f
		goto d
	}
	c = 0
	j = q
	d = f
	k = r
	goto a
c:
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	t = *(*int32)(unsafe.Add(b, uint32(s+k<<2-4)))
	c = 1
	d = t
	goto a
h:
	m.StepsLeft = a
	return
e:
	o = base.B2i32(uint32(n) <= 7)
	goto f
g:
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if u == 2 {
		goto h
	}
	goto b
	goto b
}
func Fn6877(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, c, d, e, n, r, s, f, g, o, t, p, h, i int32
	var q int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = base.B2i32(l == j)
	d = k
	e = j
	n = l
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto d
	}
	f = d
	g = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch o - 178 {
	case 0, 3:
		goto f
	case 1, 2:
		goto b
	default:
	}
	if o != 101 {
		goto b
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 2 {
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p - 1
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == h {
		f = i
		g = h
		goto e
	}
	c = 0
	d = i
	e = h
	n = q
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r+n<<2-4)))
	c = 1
	e = s
	goto a
g:
	m.StepsLeft = b
	return
	goto c
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, j, e, d, g, k, l, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	b = Fn2345(m, h)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	} else {
	}
	if b == 0 {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
		m.StepsLeft = c
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		k = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 3589
	m.StepsLeft = c
	return 0
}
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, i, s, t, u, v, w, A, d, j, B, C, D, x, E int32
	var F, G, e, f, y, k, l, g, n, o, H, I, p, q, J, K int32
	var L, c, N, O, z int32
	var P float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch h - 43 {
	case 0, 2:
		goto h
	default:
	}
	if 10 <= uint32((h-48)&255) {
		t = l2
		u = h
		goto d
	}
	j = 1
e:
	if j != 0 {
		goto i
	}
	x = l2 + 3
	if uint32(l3) < uint32(x) {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if E != 45 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if F != 62 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 17
	m.StepsLeft = b
	return x
b:
	j = d
	goto e
d:
	v = 0
	if u != 46 {
		d = v
		goto b
	}
	w = t + 1
	if uint32(l3) <= uint32(w) {
		d = v
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = base.B2i32(uint32((A-48)&255) < 10)
	goto b
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((s-48)&255) < 10 {
		d = r
		goto b
	}
	t = i
	u = s
	goto d
h:
	r = 1
	i = l2 + r
	if uint32(i) < uint32(l3) {
		goto j
	}
	j = 0
	goto e
i:
	m.StepsLeft = b - 1
	B = Fn7081(m, l0, l1, l2+1, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(D)
		P = *(*float64)(unsafe.Add(a, uint32(l1)+16))
		*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(P)
		m.StepsLeft = b
		return B
	}
k:
	m.StepsLeft = b
	return 0
c:
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	y = base.I32_extend8_s(f)
	if 0 <= y {
		goto l
	}
	m.StepsLeft = b - 1
	K = Fn7075(m, e+12, l3)
	a = m.M
	b = m.StepsLeft
	c = K
a:
	m.G0 = e + 16
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 45
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	m.StepsLeft = b
	return l2 + z
f:
	c = 0
	goto a
n:
	m.StepsLeft = b - 1
	L = Fn7089(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = L
	goto a
l:
	if f != 45 {
		goto o
	}
	k = l2 + 1
	if uint32(l3) <= uint32(k) {
		goto f
	}
	l = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = base.I32_extend8_s(g)
	if n < l {
		p = g
		q = l
		goto g
	}
	if n == 45 {
		goto p
	}
	o = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))))
	if H == o {
		c = o
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn7089(m, k, l3)
	a = m.M
	b = m.StepsLeft
	if I|base.B2i32(n == 0) != 0 {
		c = o
		goto a
	}
	p = g
	q = l
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[123]))))
	c = q | base.B2i32(J == 1)
	goto a
o:
	if f == 92 {
		goto n
	}
	p = f
	q = base.B2i32(y == 0)
	goto g
p:
	c = 1
	goto a
m:
	m.StepsLeft = b - 1
	N = Fn7088(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	m.StepsLeft = b
	return N
}
func Fn7164(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, d, e, f, l, n, o, p, q, r, s, t int32
	var g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	m.StepsLeft = c - 1
	j = Fn709(m, i, 8461380, b+16)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	s = Fn7135(m, e, p, q, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8623891, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	g = 3
	goto e
}
func Fn7173(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, h, c, o, p, q, r, f, i, s, e, t, u int32
	var g, v, j, w int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = h - 16
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto f
	}
	f = 0
	if c == f {
		e = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		e = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = s
c:
	m.StepsLeft = b - 1
	t = Fn7221(m, e, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = v + 1
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
d:
	m.StepsLeft = b - 1
	Fn5434(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, c, e, f, g, l, n, o, h, p, i, q, j, r, s int32
	var t, u int32
	k = m.G0
	d = 16
	c = k - d
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = e - d
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if h < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	q = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	j = Fn5420(m, q, l2+16, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn7183(m, l1, i, f, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(s-1) < 4294967294 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5395(m, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(e)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8523107, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, e, k, f, l, n, c, d, o, i, p, q, r int32
	g = 0
	if l0 == g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	e = j
b:
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn5441(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	base.MemoryCopy(m, i, f, c)
	goto f
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, i, q, r, e, j, s, c, d, t, k, u int32
	var f, l, v, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if o&255 == 2 {
		goto f
	}
	h = 12720360
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p
h:
	m.StepsLeft = b - 1
	q = Fn7219(m, l1, l2, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	e = 0
	if l0 == e {
		c = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	c = s
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = t + 1
	if k == 0 {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u
d:
	m.StepsLeft = b - 1
	l = Fn7208(m, f, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn7217(m, w, l, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	i = n
	goto h
f:
	h = 12720408
	goto g
a:
	m.StepsLeft = b
	return
i:
	f = 0
	goto d
}
func Fn7261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, l, e, n, i, g, c, d, o, j, k int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	e = l
a:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, j, g, c)
	goto f
}
func Fn7264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, c, k, l, f, n, d, e, o, i, p, q, r int32
	g = 0
	if l0 == g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	c = j
b:
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn5457(m, l, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	d = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, i, f, d)
	goto f
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if b != 0 {
		if l1 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
		if l2 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
			f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
			*(*int32)(unsafe.Add(a, uint32(l2)+28)) = f
		}
		c = b
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			if c == 0 {
				break
			}
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
			g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
			if c == g {
				break
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)+24))
			c = h
			continue
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	} else {
	}
	m.StepsLeft = d
	return b
}
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, e, i, j, k, f, g, l, n, o, p, q int32
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn7340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, k, e, l, g, c, d, n, i, j int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(j)
	m.StepsLeft = a
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn7345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, k, e, l, g, c, d, n, i, j int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(j)
	m.StepsLeft = a
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn7368(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r, s int32
	var t int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 24
	m.StepsLeft = a - 1
	j = Fn709(m, i, 8461380, c+16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	g = Fn5422(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7586(m, g, l1, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, O, w, P, Q, R, S, T, x, y, i, c, j, d, k, z int32
	var U, V, l, A, B, C, n, o, W, X, Y, D, E, p, e, q int32
	var f, r, F, Z, aa, s, G, H, I, t, u, ab, ac, ad, J, K int32
	var L, h, ae, af, ag, ah, N, v, ai int32
	m.StepsLeft = a - 1
	g = Fn5153(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn5168(m, l0, 8665135)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5164(m, g, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[R].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)))
	if T == 0 {
		h = l0
		goto b
	}
	x = 8683442
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y != 0 {
		goto g
	}
	C = x
h:
	n = C
	o = 0
c:
	m.StepsLeft = a - 1
	W = Fn10497(m, o)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	Y = Fn10497(m, X)
	b = m.M
	a = m.StepsLeft
	if W-Y == 0 {
		goto i
	}
	D = 8680763
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if E != 0 {
		goto j
	}
	I = D
k:
	t = I
	u = 0
d:
	m.StepsLeft = a - 1
	ab = Fn10497(m, u)
	b = m.M
	a = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	ad = Fn10497(m, ac)
	b = m.M
	a = m.StepsLeft
	J = ab - ad
	if J != 0 {
		goto l
	}
	K = 16
m:
	L = l0 + K
	if J != 0 {
		v = L
		goto e
	}
	h = L
b:
	m.StepsLeft = a - 1
	ae = Fn1419(m, h, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	ag = Fn1421(m, h, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto o
	}
	N = 0
p:
	v = N
e:
	m.StepsLeft = a - 1
	Fn5152(m, g)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return v
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	i = l0 + 1
	c = x
	j = 7
	d = y
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	z = 0
	if base.B2i32(k == z)|base.B2i32(j == z) != 0 {
		n = c
		o = d
		goto c
	}
	if d != k {
		goto r
	}
s:
	l = 1
	A = c + l
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B != 0 {
		i = i + l
		c = A
		j = j - l
		d = B
		goto q
	}
	C = A
	goto h
r:
	m.StepsLeft = a - 1
	U = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn10497(m, k)
	b = m.M
	a = m.StepsLeft
	if U != V {
		n = c
		o = d
		goto c
	}
	goto s
i:
	h = l0 + 7
	goto b
j:
	p = l0 + 1
	e = D
	q = 16
	f = E
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	F = 0
	if base.B2i32(r == F)|base.B2i32(q == F) != 0 {
		t = e
		u = f
		goto d
	}
	if f != r {
		goto u
	}
v:
	s = 1
	G = e + s
	H = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if H != 0 {
		p = p + s
		e = G
		q = q - s
		f = H
		goto t
	}
	I = G
	goto k
u:
	m.StepsLeft = a - 1
	Z = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn10497(m, r)
	b = m.M
	a = m.StepsLeft
	if Z != aa {
		t = e
		u = f
		goto d
	}
	goto v
l:
	K = 0
	goto m
n:
	v = l1
	goto e
o:
	N = l1
	goto p
}
func Fn7421(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, d, e, j, k, l, n, o, p, q int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	m.StepsLeft = c - 1
	h = Fn709(m, g, 8686645, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn7222(m, e, o, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8623891, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6559(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch k {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6602(m, r, s, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8623062, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn7437(m, l3, p, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = l3
	goto b
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	Fn4471(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn7445(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, c, l, n, d, f, o, h, p, q, i, r, s, g int32
	var t, u int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a - 1
	Fn4563(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = n
	f = l * 24
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4975(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if o != 0 {
		goto j
	}
k:
	i = 24
	d = d + i
	f = f - i
	goto h
j:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn4563(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	Fn4563(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4975(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, p, q, A, B, C, r, s, D, g, t, E, F, h, i int32
	var G, u, j, v, d, e, H, w, I, J, x, k, y, l, n, K int32
	var o, L, N, O, P, Q, f int32
	_, _ = E, P
	z = m.G0
	c = z - 16
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto g
	}
	g = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto i
	}
	h = t
j:
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = *(*int32)(unsafe.Add(a, uint32(i+(G|h)<<2)))
	if u == -1 {
		goto c
	}
	j = u + i
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == l1 {
		l = j
		goto d
	}
	d = j
	e = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(H != h) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != I {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn10583(m, e+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		l = d
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto c
	}
	k = x + i
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y != l1 {
		d = k
		e = y
		goto k
	}
	l = k
d:
	n = l
l:
	if n != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7442(m, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	P = Fn4539(m, O, l1, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = o
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b - 1
	Fn7442(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = C
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	s = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	g = s
	goto h
i:
	m.StepsLeft = b - 1
	E = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = F
	goto j
c:
	n = 0
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	f = K
	goto b
}
func Fn7463(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, h, i, j, k, d, e, l, n, o, p, q, f int32
	g = m.G0
	a = g - 32
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 16
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 20
	m.StepsLeft = c - 1
	i = Fn709(m, h, 8437583, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+20))
	o = *(*int32)(unsafe.Add(b, uint32(a)+16))
	m.StepsLeft = c - 1
	p = Fn5541(m, d, n, o)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 0
	m.StepsLeft = c - 1
	Fn4470(m, e, 8403800, e)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	f = 2
	goto e
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, l, n, s, e, t, u, v, c, f, w, x, o, p, y, g int32
	var z, A, B, d, h, C, q, i, j, k int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch r - 7 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		k = 0
	}
c:
	m.StepsLeft = b
	return k
a:
	k = 0
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = u
	f = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if w != 0 {
		goto i
	}
j:
	c = c + (t<<1&8 ^ 24)
	f = f - 1
	goto h
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if n == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s != l1 {
		goto a
	}
	m.StepsLeft = b
	return l - 16
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		i = 0
	}
d:
	j = i
m:
	if j != 0 {
		k = j
		goto c
	}
	goto j
b:
	i = 0
	goto d
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = A
	h = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if C != 0 {
		goto o
	}
e:
	d = d + (z<<1&8 ^ 24)
	h = h - 1
	goto n
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if p == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y != l1 {
		goto b
	}
	j = o - 16
	goto m
o:
	m.StepsLeft = b - 1
	q = Fn7478(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		i = q
		goto d
	}
	goto e
	goto e
}
func Fn7497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, g, h, b, i, e, f int32
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = l1
	c = l2 + 4192
	if l1 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if g == 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 10784332
a:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	i = base.B2i32(l1 == b)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	if l1 == b {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	if l1 == b {
		goto f
	}
	f = c
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	return
b:
	d = 44
	base.MemoryFill(m, l2+d, int32(0), d)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l1
	goto c
d:
	e = l0
	goto e
f:
	f = 0
	goto g
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, b, r, s, t, u, g, v, h, f, i, w, x, j, k int32
	var y, z, A, B, d, C, D, E, F, l, G, n, H, I, J, o int32
	var K, L, N, p int32
	_ = A
	q = m.G0
	e = q - 16
	m.G0 = e
	b = l3 + 32
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 8 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) < uint32(h+f) {
		goto a
	}
	i = f << 2
	if i != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + f
a:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if j != 0 {
		goto h
	}
i:
	d = l3 + 4
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 8 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto l
	}
b:
	p = 1
m:
	m.G0 = e + 16
	m.StepsLeft = c
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, w+h<<2, g, i)
	goto g
h:
	k = l3 + 4192
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	y = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3+4, e+12, k+j<<2)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto i
	}
n:
	m.StepsLeft = c
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(F) < uint32(l+3) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = G + l
	H = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 3
c:
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	m.StepsLeft = c - 1
	L = Fn7504(m, l0, l1, l2, o, l3+96, K, l4, l5)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	if L == 0 {
		p = 0
		goto m
	}
	goto b
	goto b
}
func Fn7551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, e, l, g, c, d, n, i, j, o int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	m.StepsLeft = b
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn7554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, e, l, g, c, d, n, i, j, o int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	m.StepsLeft = b
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn7555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, e, l, g, c, d, n, i, j, o int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	m.StepsLeft = b
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn7557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, c, l, n, g, d, e, o, i, j int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	c = k
a:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n == 3 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	d = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g != 0 {
		goto f
	}
	goto d
g:
	base.MemoryCopy(m, i, g, d)
	goto h
}
func Fn7558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, k, c, l, n, h, d, e, o, i, j int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	c = k
a:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n != 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	d = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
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
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, i, h, d)
	goto f
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, x, o, p, y, z, g, h, A, q, i, r, d, e, B int32
	var s, C, D, t, j, u, k, l, E, f, F, v, G, H, I, w int32
	var J, K int32
	_ = y
	n = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x != c {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		v = o
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto h
	}
	g = p
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h+(A|g)<<2)))
	if q == -1 {
		goto c
	}
	i = q + h
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r == l1 {
		k = i
		goto d
	}
	d = i
	e = r
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != g) != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != C {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn10583(m, e+16, l1+16, s)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		k = d
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == -1 {
		goto c
	}
	j = t + h
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u != l1 {
		d = j
		e = u
		goto j
	}
	k = j
d:
	l = k
k:
	if l != 0 {
		goto l
	}
	f = 0
m:
	if l3 != 0 {
		goto n
	}
o:
	if f == 0 {
		goto a
	}
	v = f
g:
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0-16, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	if H != 0 {
		goto p
	}
	w = l4
q:
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b - 1
	J = Fn4399(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	m.StepsLeft = b
	return J
h:
	m.StepsLeft = b - 1
	y = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = z
	goto i
c:
	l = 0
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	f = E
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	goto o
f:
	m.StepsLeft = b
	return 0
p:
	w = 12715888
	goto q
}
func Fn7605(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, n, c, o, i, d, p, j, e, k, l, q, f, r, s int32
	var t, u, v, w int32
	g = 0
	h = l0 - 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn7609(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = l0 - 24
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		f = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	f = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	t = Fn7622(m, f, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7619(m, h, e, c-16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c-24))) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p + 1
	goto e
}
func Fn7670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	h := m.M
	var c, d, f, a, g, e int32
	c = l0
	d = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.B2i32(uint32(l0+l1) <= uint32(c))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(h, uint32(l2))) = d
a:
	m.StepsLeft = b
	return f
d:
	a = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	g = a - 48
	if uint32(g&255) < 10 {
		e = g
		goto b
	}
	if uint32((a-97)&255) <= 5 {
		goto e
	}
	if 5 < uint32((a-65)&255) {
		goto a
	}
	e = a - 55
b:
	if 268435455 < uint32(d) {
		goto a
	}
	c = c + 1
	d = e&255 + d<<4
	goto c
e:
	e = a - 87
	goto b
}
func Fn7687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	if c != 0 {
		goto b
	}
c:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[128])))
	if e != 0 {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	if g != 0 {
		goto f
	}
g:
	i = int32(*(*uint8)(unsafe.Add(b, _consts[130])))
	if i != 0 {
		goto h
	}
i:
	k = int32(*(*uint8)(unsafe.Add(b, _consts[131])))
	if k != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4647(m, 12721968)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(b, _consts[127])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4647(m, 12721952)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[128])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4647(m, 12721984)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[129])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4647(m, 12722016)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[130])) = 0
	goto i
j:
	m.StepsLeft = a - 1
	Fn4647(m, 12722000)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[131])) = 0
	goto k
}
func Fn7700(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, v, w, l, d, n, o, f, p, q, g, h, i, e int32
	var r, j, k, x, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 8
	m.StepsLeft = a - 1
	v = Fn709(m, u, 8461380, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = -264
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = d + 12
	if n == 0 {
		s = 2
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[132])))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto a
	}
	q = 1
	g = o + q
	h = l + q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto a
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto g
	}
	j = e
	k = i
a:
	if j-k != 0 {
		d = n
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	s = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto d
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, i, s, j, t, u, e, v, w, k, d, l int32
	var n, o, x, f, y, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = b - 1
	v = Fn7840(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	p = e
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
b:
	g = c + 7
	m.StepsLeft = b - 1
	Fn7833(m, l0, g, 9)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if s&32 != 0 {
		goto f
	}
	j = base.B2i32(h&2048 == 0)
g:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	u = Fn2088(m, t, g, 9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = u
h:
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	j = base.B2i32(h&i != i)
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+7))
	d = 16711935
	l = 8
	n = 24
	o = *(*int32)(unsafe.Add(a, uint32(c)+11))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto i
	}
j:
	p = 3
	goto e
i:
	*(*uint8)(unsafe.Add(a, uint32(l1)+160)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = base.I32_rotr(o&d, l) | base.I32_rotr(o, n)&d
	*(*int32)(unsafe.Add(a, uint32(l1)+152)) = base.I32_rotr(k&d, l) | base.I32_rotr(k, n)&d
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y | 128
	goto j
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, f, i, j, k, l, n, o, g, p, q, c, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < e {
		goto c
	}
	g = d
d:
	if l2 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn7704(m, f, 2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn7915(m, l0, e<<1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = o
	goto d
b:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, p+g, l1, l2)
	goto f
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, h, e, b, i, j, f, k, d int32
	if l2 != 0 {
		goto b
	}
c:
	if l3 != 0 {
		goto d
	}
e:
	if l4 != 0 {
		goto f
	}
g:
	g = -6
	if l0 == 0 {
		d = g
		goto a
	}
	h = l0
	e = l1
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		d = g
		goto a
	}
	if e != 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
k:
	if l3 != 0 {
		goto l
	}
m:
	f = 0
	if l4 == f {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	d = f
a:
	m.StepsLeft = c
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto g
i:
	h = b + 12
	e = e - 1
	goto h
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto m
}
func Fn7941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, d, l, e, c, n, o, p, q, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if l2 < f {
		b = l3
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if g < l2 {
		b = l3
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	if l1 < h {
		b = l3
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	if i < l1 {
		b = l3
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if d == l {
		goto b
	}
	c = l0 + d<<2
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+1040))
	q = *(*int32)(unsafe.Add(a, uint32(c)+2064))
	b = n<<16 + o<<24 + p<<8 + q
a:
	return b
b:
	if l3 == -1 {
		goto c
	}
	e = l3
d:
	return e
c:
	e = 2130706432
	goto d
}
func Fn7957(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c float64
	b = base.F64_mul(l0, l0)
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1)) != 0 {
		return base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_mul(b, base.F64_sub(float64(2), l1))), base.F64_mul(b, base.F64_sub(float64(3), l1))), float64(1))
	}
	if base.F64_lt(a, float64(2)) != 0 {
		c = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, base.F64_mul(b, base.F64_neg(l1))), base.F64_mul(b, base.F64_mul(l1, float64(5)))), base.F64_mul(a, base.F64_mul(l1, float64(-8)))), base.F64_mul(l1, float64(4)))
	} else {
		c = float64(0)
	}
	return c
}
func Fn7959(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a float64
	b = float64(0)
	if base.F64_lt(l0, float64(-1)) != 0 {
		a = b
		goto a
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(1)) == 0 {
		a = b
		goto a
	}
	a = base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_add(base.F64_add(l0, l0), float64(-3)), float64(0.9200000166893005)))), float64(1))
a:
	return a
b:
	return base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_sub(float64(-3), base.F64_add(l0, l0)), float64(0.9200000166893005)))), float64(1))
}
func Fn7993(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, c, d, n, o, p, q, r, s int32
	var t, u int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[140]))))
	m.StepsLeft = a - 1
	Fn7765(m, e, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[140])))
	if g == 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[138])))
	m.StepsLeft = a - 1
	Fn7767(m, j, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[140])))
	if l != 0 {
		goto b
	}
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 1024 {
		goto b
	}
	d = l0 + c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d+16))))
	m.StepsLeft = a - 1
	Fn7765(m, n, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d+1040))))
	m.StepsLeft = a - 1
	Fn7765(m, p, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d+2064))))
	m.StepsLeft = a - 1
	Fn7765(m, r, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[139]))))
	m.StepsLeft = a - 1
	Fn7765(m, t, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = c + 4
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn7766(m, h, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return
}
func Fn8145(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, e, f, j, k, g, l, n, o int32
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(b, _consts[141]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	e = 2
	if uint32(e) <= uint32(d) {
		goto c
	}
	f = d
d:
	m.StepsLeft = a - 1
	j = Fn709(m, f, 8686494, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if 13 <= uint32(g) {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[142])))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	f = e
	goto d
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8433175, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8305(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var f, h, c, g int32
	var d, i, j, k, e int64
	f = 0
	if l0 == f {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if i == l1 {
		goto c
	}
d:
	c = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 192 {
		goto f
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != e)
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 1
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 10879296
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if h == 0 {
		goto g
	}
	goto d
f:
	g = c + (l0 - -64)
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = j - l1
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(g))) = k + l1
	c = c + 16
	goto e
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	e := m.StepsLeft
	a := m.M
	var w, c, d, j, k, l int32
	var f, x, y, g, n, z, A, h, b, o, p, i, q, r, s, t int64
	var u, B, v int64
	w = m.G0
	c = w - 16
	m.G0 = c
	f = l2
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if d != 64 {
			j = l1 + d
			k = 8
			x = *(*int64)(unsafe.Add(a, uint32(j+k)))
			l = l0 + d
			y = *(*int64)(unsafe.Add(a, uint32(l+k)))
			g = x ^ y
			n = 0
			z = *(*int64)(unsafe.Add(a, uint32(j)))
			A = *(*int64)(unsafe.Add(a, uint32(l)))
			h = z ^ A
			b = 32
			o = int64(uint64(h) >> (uint(b) % 64))
			p = int64(uint64(g) >> (uint(b) % 64))
			i = 4294967295
			q = h & i
			r = g & i
			s = q * r
			t = int64(uint64(s)>>(uint(b)%64)) + q*p
			u = r*o + t&i
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = g*n + n*h + o*p + int64(uint64(t)>>(uint(b)%64)) + int64(uint64(u)>>(uint(b)%64))
			*(*int64)(unsafe.Add(a, uint32(c))) = s&i | u<<(uint(b)%64)
			B = *(*int64)(unsafe.Add(a, uint32(c)+8))
			f = B ^ g*h + f
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	v = (int64(uint64(f)>>37) ^ f) * 1609587791953885689
	m.StepsLeft = e
	return int64(uint64(v)>>32) ^ v
}
func Fn8337(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, j, k, u, v, w, d, e, h, x, l, y, z, A, B int32
	var n, o, C, p, q, D, E, f, g, i, F, r, G, H, I, J int32
	var s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	k = 2
	u = int32(uint32(j) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	w = v<<3&56 | j<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(w)
	d = c + 8
	e = l1 + 32
	h = k
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto c
	}
	o = 118
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(uint32(C)>>3) & 127
	if uint32(p) < uint32(o) {
		goto d
	}
	q = 246
e:
	m.StepsLeft = b - 1
	Fn8327(m, l1, 10881600, q-p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8327(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = l0
	g = l1
	i = 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	l = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(z)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(B)
	n = 4
	d = d + n
	e = e + n
	h = h - l
	goto b
d:
	q = o
	goto e
a:
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	r = 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(J)
	s = 4
	f = f + s
	g = g + s
	i = i - r
	goto f
}
func Fn8369(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, d, e, o, f, g, p, q, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	k = Fn709(m, i, 8626562, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d-g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, e, f+g, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8403590, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8378(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, d, v, w, e, x, y, k, l, n, z, o int32
	var f, g, h, i, j, A, B, p, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	t = Fn709(m, s, 8389055, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 6 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != z {
		p = -1
		goto c
	}
	o = 16
	f = k + o
	g = l + o
	h = 0
	i = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		p = h
		goto c
	}
	j = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = f + j
	g = g + j
	h = h | (A ^ B)
	i = i - j
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
g:
	if p != 0 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto a
c:
	goto g
h:
	q = 2
	goto i
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	n := m.M
	var j, o, d, e, c, f, g, h, a, k, l, i int32
	j = 0
	o = *(*int32)(unsafe.Add(n, uint32(l0)))
	e = o - l2
	f = j
	h = j
	d = e
	c = f
	g = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if c != l1<<2 {
			a = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
			k = a - 48
			if uint32(k&255) <= 9 {
				i = k
			} else {
				if uint32((a-65)&255) <= 5 {
					i = a - 55
				} else {
					if 6 <= uint32((a-97)&255) {
						l = -1
					} else {
						l = a - 87
					}
					i = l
				}
			}
			e = d - 1
			f = c + 4
			h = int32(int64(i<<(uint(c)%32)) | int64(g))
			d = e
			c = f
			g = h
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return g
}
func Fn8421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, f, g, h, i, j, c, p, k, l, q, r, s, t int32
	var n int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d-o) < uint32(l3) {
		goto a
	}
	n = 0
b:
	m.StepsLeft = b
	return n
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 1
	g = d - e - 16
	h = int32(uint32(g) >> (uint(f) % 32))
	if uint32(l3) < uint32(h) {
		goto c
	}
	i = l3
d:
	j = i + g
	m.StepsLeft = b - 1
	c = Fn4995(m, e, f, j, 17)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	n = -1
	goto b
c:
	i = h
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	k = 16
	l = c + k
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + (q - r) - k
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b
	return 0
}
func Fn8447(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, n, o, p, q, r, s, t, u, e int32
	var f, v, w, x, c int32
	_ = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	d = -1
	switch h - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
c:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	w = m.T0[f].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = e
a:
	m.StepsLeft = b
	return c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 61, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p < 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, g, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t < 0 {
		c = d
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 61, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 0 <= k {
		goto c
	}
	c = d
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn8498(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, b, f, g, h int32
	if uint32(l0-10434) <= 281 {
		goto a
	}
	h = 0
b:
	return h
a:
	if base.B2i32(l0 != 10596)&base.B2i32(9 < uint32(l0-10598)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[146]))))
	if 57344 < uint32(b) {
		goto d
	}
	f = b
e:
	if 61440 < uint32(b) {
		goto f
	}
	g = f
g:
	h = g
	goto b
c:
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[146]))))
	if 57344 < uint32(a) {
		goto h
	}
	d = a
i:
	if 61440 < uint32(a) {
		goto j
	}
	e = d
k:
	*(*int32)(unsafe.Add(c, uint32(l1))) = e
	return 8419
h:
	d = a | 983040
	goto i
j:
	e = a | 65536
	goto k
d:
	f = b | 983040
	goto e
f:
	g = b | 65536
	goto g
}
func Fn8553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, s, t, e, c int32
	var u, v, w, x, f, y, z, A int32
	_, _, _, _, _ = i, n, r, w, z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d&65280 != 0 {
		goto d
	}
	e = d
e:
	if e&255 != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 27, g)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 40, k)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 66, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		e = t
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	z = m.T0[f].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8559(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, s, e, b, f, g, i, k, l, n, h, t, u, v, w, x int32
	var y, j, z, A, B, C, D, o, E, F, c, p, q, G, H, I int32
	var J, K, L, N, O, P, Q int32
	_, _, _ = G, K, P
	r = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b != 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
b:
	m.G0 = e + 16
	m.StepsLeft = d
	return 0
f:
	f = e + 15
	g = 0
	i = 1
	k = 92
	if base.B2i32(i|(base.B2i32(b == k)|base.B2i32(b == 39)|(base.B2i32(b == 34)|base.B2i32(uint32(k) < uint32(b-33)))) == g)|(base.B2i32(i|base.B2i32(25 < uint32(b&-33-65)) == g)|base.B2i32(i|base.B2i32(9 < uint32(b-48)) == g)) == g {
		goto h
	}
	c = b + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4556
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if p != 0 {
		goto i
	}
	q = l0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q
	m.StepsLeft = d - 1
	G = Fn8560(m, c, l1)
	a = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4557
	if l0|p != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 0, I)
	a = m.M
	d = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto b
h:
	if 1|base.B2i32(b != 32) == 0 {
		goto k
	}
	l = b - 65377
	n = base.B2i32(62 < uint32(l))
	if n|0 == 0 {
		goto l
	}
	if n|1 == 0 {
		goto m
	}
	o = base.B2i32(62 < uint32(l))
	if o|0 == 0 {
		goto n
	}
	if o|1 != 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))))
	c = F | 12288
	goto a
k:
	c = 12288
	goto a
o:
	c = b
	goto a
l:
	h = b - 65376
	if 62 < uint32(l0-65377) {
		goto d
	}
	if l0 == 65438 {
		goto p
	}
	if base.B2i32(l0 != 65439)|base.B2i32(4 < uint32(b-65418)) == 0 {
		w = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))))
		c = x + 12290
		goto a
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))))
	c = y | 12288
	goto a
p:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto q
	}
	if h != 19 {
		goto d
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	c = 12532
	goto a
q:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))))
	c = u + 12289
	goto a
m:
	j = b - 65376
	if 62 < uint32(l0-65377) {
		goto e
	}
	if l0 == 65438 {
		goto r
	}
	if base.B2i32(l0 != 65439)|base.B2i32(4 < uint32(b-65418)) == 0 {
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(B)
		C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[149]))))
		c = C + 12290
		goto a
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[149]))))
	c = D | 12288
	goto a
r:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) != 0 {
		goto e
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[149]))))
	c = A + 12289
	goto a
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))))
	c = E | 12288
	goto a
i:
	q = 0
	goto j
c:
	m.StepsLeft = d
	return 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 0, N)
	a = m.M
	d = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8563(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, j, k, l, e, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, g, z, A, B, c int32
	_ = A
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	f = h << 8
	if f == 0 {
		goto c
	}
	if f == 1280 {
		goto d
	}
	e = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 27, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 40, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		c = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 66, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		c = e
		goto b
	}
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == d {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	A = m.T0[g].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
b:
	m.StepsLeft = b
	return c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 15, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
}
func Fn8589(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, g, h, a int32
	b = l0 - 65
	if uint32(b&255) < 26 {
		a = b
		goto a
	}
	if uint32((l0-97)&255) <= 25 {
		goto c
	}
	if uint32((l0-48)&255) <= 9 {
		goto d
	}
	switch l0 - 43 {
	case 0:
		a = 62
		goto a
	default:
	case 2:
		goto e
	case 4:
		goto f
	}
	c = 253
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l0))%64)))&base.B2i32(uint32(l0) < 64) != 0 {
		a = c
		goto a
	}
	d = l0 - 33
	if int32(1)<<(uint(d)%32)&-1140850113 != 0 {
		goto g
	}
	e = 0
h:
	if e != 0 {
		goto b
	}
	f = l0 - 91
	if base.B2i32(uint32(f) <= 5)&base.B2i32(f != 1)|base.B2i32(uint32(l0-123) < 3) != 0 {
		goto b
	}
	g = 0
i:
	if g|base.B2i32(l0 == 0) != 0 {
		a = c
		goto a
	}
	if 0 <= base.I32_extend8_s(l0) {
		goto j
	}
	h = -1
k:
	a = h
a:
	return a & 255
c:
	a = l0 - 71
	goto a
d:
	a = l0 + 4
	goto a
e:
	a = 252
	goto a
f:
	a = 63
	goto a
b:
	g = 1
	goto i
g:
	e = base.B2i32(uint32(d) <= 31)
	goto h
j:
	h = -2
	goto k
}
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, d, e, h, i, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = f
	d = 0
	e = g
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(f+g) <= uint32(b) {
			break
		}
		h = l2 + d
		if uint32(l2+l3<<2) <= uint32(h) {
			break
		}
		i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		j = i & 255
		if i <= -97 {
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[151]))))
			if k != 0 {
				l = k
			} else {
				l = -1
			}
			n = l
		} else {
			n = j
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = n
		b = b + 1
		d = d + 4
		e = e - 1
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn8733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, f, n, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	c = Fn8676(m, 7, l1+16, h, l4, 11556944, 4, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	d = Fn8676(m, 7, l2+16, j, l4, 11556944, 4, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn8727(m, c, d, 11556944, l3, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	if f&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g&64 == 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	if g&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	i := m.M
	var c, j, e, f, a, g, h, d int32
	if l2 != 0 {
		goto a
	}
	e = l0
b:
	m.StepsLeft = b
	return e
c:
	if c != 0 {
		goto d
	}
e:
	f = l0 + l2
	a = l0 + c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(a) {
		goto g
	}
	g = a - l0
	h = f - a
	if g < h {
		goto h
	}
	d = h
i:
	if d != 0 {
		goto j
	}
k:
	a = a + d
	goto f
a:
	c = *(*int32)(unsafe.Add(i, uint32(l1)+12))
	if c != 1 {
		goto c
	}
	if l2 != 0 {
		goto l
	}
m:
	e = l0 + l2
	goto b
l:
	j = int32(*(*uint8)(unsafe.Add(i, uint32(l1)+16)))
	base.MemoryFill(m, l0, j, l2)
	goto m
d:
	base.MemoryCopy(m, l0, l1+16, c)
	goto e
g:
	m.StepsLeft = b
	return a
h:
	d = g
	goto i
j:
	base.MemoryCopy(m, a, l0, d)
	goto k
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, e, k, l, n, f, g, o, p, q, r, d int32
	_, _ = i, o
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	e = -1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	l = Fn8715(m, l1+16, k, c+12, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		d = e
		goto a
	}
	g = 0
	o = 12722504
	p = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a - 1
	Fn10608(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[153])) = f
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[152])) = q
	if l5 != 16 {
		d = g
		goto a
	}
	m.StepsLeft = a - 1
	Fn8697(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	i = 12722504
	j = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a - 1
	Fn10608(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[152])) = 0
	d = 0
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn8809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, e, f, n, o, g, h, p int32
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	k = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	c = Fn8667(m, l2, l3, l5, l4, j, k, d+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	f = Fn4978(m, e+1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = o + 1
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return l3
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, f, c+16, g)
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn8841(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, k, e, l, f, n, o, p, q, r, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn709(m, h, 8648265, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d-28))))
	if k != 0 {
		goto c
	}
	f = d - 56
	m.StepsLeft = a - 1
	n = Fn8817(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4533(m, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8836(m, l0+16, f, r, 0, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8581254, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8845(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, r, f, k, s, t, l, u, v, i, c, d, n, w, x int32
	var g, o, p, y, z, A, h, B, q int32
	j = 0
	m.StepsLeft = a - 1
	e = Fn8817(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if k&33554432 != 0 {
		goto e
	}
	if k&16777216 != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	l = base.B2i32(t == 8)
g:
	if l != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+24))
	q = B
i:
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	f = s - 56
	goto d
f:
	l = 1
	goto g
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	i = u
	c = j
	d = v
	n = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = c
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+20))
	g = x
	o = d + 24
l:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if p != 12 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if z == 0 {
		h = c
		goto a
	}
	if g == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if A == 0 {
		h = c
		goto a
	}
b:
	h = c + 1
a:
	i = i - 1
	c = h
	d = o
	n = g
	goto j
k:
	g = n
	o = d + 16
	goto l
m:
	if p != 0 {
		goto b
	}
	h = c
	goto a
}
func Fn8875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, d, j, k, l, n, o, f, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8845(m, l0-56)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn3205(m, e, l0, i, c, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch k {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn4660(m, c, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	g = -1
	goto d
f:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l
	goto g
}
func Fn8880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, e, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn4436(m, l0, l1, 2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if j != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&64 != 0 {
		goto f
	}
	e = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = Fn8822(m, l0-56, n, c, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn4417(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	e = 6
	goto g
}
func Fn8893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, u, d, v, w, x, y, z, l, A, e, c, B, n, o, j int32
	var k, p, q, C, D, r, f, s, g, t, E, F, G, H, I, h int32
	_, _ = w, G
	i = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(b, uint32(l1)+244))
	m.StepsLeft = a - 1
	w = Fn114(m, l2, l1, v, 8463701, 11, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[37]))
	if y != 0 {
		h = -1
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if z == 8 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = E
	F = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	G = Fn527(m, F, 0, 8557502, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	l = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(A)+16))
	c = *(*int32)(unsafe.Add(b, _consts[157]))
	if e == c {
		h = l
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&1 != 0 {
		goto f
	}
	r = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto g
	}
	g = s
c:
	t = g
h:
	if t != 0 {
		h = l
		goto b
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if n == 0 {
		goto i
	}
	o = n + 1
	j = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = o - 1
	p = 0
	q = base.B2i32(k != p)
	if k == p {
		g = q
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+288))
	D = *(*int32)(unsafe.Add(b, uint32(C+j)))
	if D != c {
		o = k
		j = j + 4
		goto j
	}
	g = q
	goto c
i:
	t = 0
	goto h
}
func Fn8899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, f, g, k, h, l, n, o, p, i, q, r, s, c int32
	var t, u int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return -1
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e * 40
	f = e + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f - 1
	if g < 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(k+d)))
	l = *(*int32)(unsafe.Add(b, uint32(h)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		d = d - 40
		f = g
		goto e
	}
	m.StepsLeft = a
	return 0
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if q != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	c = 0
	m.StepsLeft = a - 1
	Fn3205(m, i, r, s, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+20)) = uint8(u)
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8917(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, o, d, p, g, h, q, e, i, r, s, c, t int32
	var u, v, w, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(k+l*40)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	d = m.T0[o].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto c
	}
	e = d
	i = g
d:
	switch i - 6 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	v = Fn4671(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
g:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		j = c
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return c
f:
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+208))
	m.StepsLeft = b
	return s
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	e = h + 8
	i = q
	goto d
}
func Fn8937(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, p, q, r, s, e int32
	var t, u, v, w int32
	_ = k
	f = m.G0
	c = f - 16
	m.G0 = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn8929(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn8930(m, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	d = 0
	m.StepsLeft = a - 1
	k = Fn114(m, i, j, d, 8410669, 6, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[37]))
	if s != 0 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(b, uint32(e)+64))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	o = Fn4685(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[37]))
	if r == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn8942(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, j, f, k, l, n, d, o, p, q, r, s int32
	var t, u, v int32
	_, _ = o, t
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if j == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(e-120)))
	n = *(*int32)(unsafe.Add(b, uint32(e-104)))
	d = 0
	m.StepsLeft = a - 1
	o = Fn114(m, l, n, d, 8501437, 11, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = Fn719(m, l1, s, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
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
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8591515, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	_ = p
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if i == -1 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d-39))))
	if k&1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-16)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8591515, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	p = Fn527(m, o, 0, 8688618, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8989(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, g, l, c, n, h, e, o, p, q, r, s, t int32
	var u, f, v, w, x, y, z, A int32
	_, _ = s, z
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if k == -1 {
		goto e
	}
	c = d - 120
	m.StepsLeft = a - 1
	Fn8935(m, c, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = d - 96
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+64))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8929(m, c, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8591515, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8928(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if f == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+64))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn8929(m, c, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
}
func Fn9001(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if o == -1 {
		goto c
	}
	e = d - 40
	h = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8591515, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
	goto e
}
func Fn9004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, f, n, o, g, p, q, r, s, t, u int32
	var v, h, w, x, y, z, e int32
	_, _ = s, y
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	d = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 2
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	if n|base.B2i32(d == 0) != 0 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g != 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4551(m, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if q != 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn737(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	goto e
}
func Fn9009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, h, n, d, o, p, e, q, r, f, s, t, g int32
	var u, v, w, x, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if n&4 == 0 {
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, p, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		f = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	f = d
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = 0
	m.StepsLeft = b - 1
	Fn3205(m, f, s, t, c, g, g, l, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4685(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = c + 16
	if v != 0 {
		goto c
	}
	i = 2
d:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	i = 0
	goto d
}
func Fn9021(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, k, c, l, e, g, h, n, o, p, q, r, s, t, i int32
	var j, u, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = f - 88
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn4647(m, l0+48)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = f - 84
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if e <= 0 {
		goto e
	}
	h = g + e*40
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	if n != 0 {
		goto f
	}
	i = e
g:
	j = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	e = j
	goto d
e:
	m.StepsLeft = a - 1
	u = Fn4979(m, g, 40)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	goto c
f:
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn99(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4647(m, q+r*40+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(c)))
		i = t
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn9041(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, f, l, g, c, d, n, h, o int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e-4128)))
	if k == 0 {
		goto c
	}
	g = e - 4104
	m.StepsLeft = a - 1
	c = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(o)
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8576671, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, h, g, c)
	goto e
}
func Fn9107(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, f, d, l, n, o, p, q, r, s, t int32
	var g, u int32
	_ = s
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if j == 0 {
		goto e
	}
	f = l0 + 16
	d = c - 4168
	l = *(*int32)(unsafe.Add(b, uint32(c-4096)))
	if l != 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c-4104))))
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn9097(m, f, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn9096(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c-4144))))
	if r&2 != 0 {
		goto g
	}
c:
	g = c - 4088
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = u + 1
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8576671, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	s = Fn9097(m, f, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9119(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, e, f, l, n, o, p int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	m.StepsLeft = c - 1
	j = Fn709(m, i, 8389046, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn3066(m, e, n, 1, o, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn4470(m, f, 8576671, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, e, k, f, l, n, o, p, q, r, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8508370, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = d - 4128
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9096(m, d-4168)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	r = Fn3139(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8576671, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9123(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, e, l, f, n, o, p, d, q, g, r, h, s, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 4128
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9096(m, c-4168)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	d = Fn3132(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 10 {
		goto d
	}
	g = c - 4088
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = r + 1
e:
	h = *(*int32)(unsafe.Add(b, uint32(d&255<<2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if s&64 != 0 {
		goto f
	}
	i = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8576671, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if d != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	i = 6
	goto g
}
func Fn9154(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, l, v, n, o, w, p, q, r, s, x, h, c, y, z int32
	var A, B, t, d, C, i, e, D, E, j, f, F, G, g int32
	_ = z
	k = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != k {
		goto d
	}
	o = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 8 {
		goto e
	}
	p = o
	q = 9
	r = 1
	s = 18
f:
	m.StepsLeft = a - 1
	Fn672(m, q, r, 0, s, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = h + -64
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	z = Fn9155(m, c, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[37]))
	if B == 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	t = 0
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if C&4 != 0 {
		goto i
	}
	j = 8
	f = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == d {
		g = d
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F+j))))
	if G != 0 {
		goto c
	}
	j = j + 24
	f = f + 1
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(h-20))) = 0
	goto h
a:
	*(*int32)(unsafe.Add(b, uint32(h-16))) = g
	goto k
i:
	i = 8
	e = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == d {
		g = d
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D+i))))
	if E == 0 {
		i = i + 16
		e = e + 1
		goto l
	}
	g = e
	goto a
c:
	g = f
	goto a
	goto c
}
func Fn9155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, e, j, k, l, n, o, p, q, f, r, s, t, u int32
	var v, g, w, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[160]))
	if i != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if k&4 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn9151(m, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		d = -1
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	u = Fn4562(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
f:
	m.StepsLeft = a - 1
	Fn9153(m, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8581311, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	n = Fn4562(m, l0, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto b
e:
	m.StepsLeft = a - 1
	r = Fn4559(m, l0, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto f
}
func Fn9205(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, g, i, d, j, k, e, l int32
	m.StepsLeft = c - 1
	b = Fn4953(m)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if g&65280 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = k
	} else {
		e = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	m.StepsLeft = c
	return
}
func Fn9208(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, h, i, f, j, d, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - f
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == d {
		goto d
	}
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn4930(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn9210(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, h, i, f, j, d, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - f
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == d {
		goto d
	}
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn4930(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn9215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, d, j, k, l, n, o, f, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn3205(m, e, l0, i, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn4660(m, c, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l
	goto g
}
func Fn9216(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, f, g, d, h, p, q, r, i int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8513353, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = o - 12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f & 4
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(g == d)|base.B2i32((f^h)&2 == d) == d {
		goto c
	}
	i = h&3 | g
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	q = Fn506(m, p, 8496872, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9229(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, e, g, h, i, p, f, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-20)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
e:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto f
	}
	f = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	d = f
a:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 0 {
		goto e
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	f = i
	goto g
}
func Fn9237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, c, i, j, f, k, l, d, n, o int32
	if l2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn98(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 11688896
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	l = *(*int32)(unsafe.Add(a, uint32(e-16)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	d = *(*int32)(unsafe.Add(a, uint32(e-20)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	n = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n & 3
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return c
b:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8566982, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o + 1
	goto d
}
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, f, l, n, o, d, p, q, g, r, s int32
	var t int32
	var u int64
	h = 12717112
	i = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[74])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	e = j
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	m.StepsLeft = b - 1
	s = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.StepsLeft = b
	return s
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if k != 0 {
		goto d
	}
e:
	e = c + 4
	goto a
d:
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	l = *(*int32)(unsafe.Add(a, _consts[75]))
	if f == l {
		goto f
	}
	d = f
g:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = q + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4643(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[74]))
		d = o
		goto g
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn9263(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, e, o, f, p int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8389199, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn9264(m, k-16, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	goto a
}
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, f, o, g, p, h, i, q, r, j, s, t int32
	var e int32
	k = m.G0
	c = k - 16
	m.G0 = c
	if l2 != 3 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn9277(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 12715888
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[162]))
	if d == f {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+248))
	g = *(*int32)(unsafe.Add(b, uint32(o)))
	p = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if f == p {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	h = c
f:
	i = 0
	m.StepsLeft = a - 1
	Fn3205(m, g, l0, d, l3, 1, h, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	if r != 0 {
		goto g
	}
	j = 12715888
h:
	e = j
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn9264(m, l0-16, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto c
e:
	h = l1
	goto f
g:
	j = l3
	goto h
}
func Fn9313(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, f, o, c, g, h, i, p, e, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n-16)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 == 10 {
		goto d
	}
	e = c
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	d = e
a:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	e = i
	goto e
}
func Fn9326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, d, j, k, l, n, o, f, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn3205(m, e, l0, i, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn4660(m, c, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l
	goto g
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, n, r, o, c, s, t, u, v, w, f, g, h, x, y int32
	var z, A, B, C, D, E, i, j, p, e, F, d, G, H, I, k int32
	m.StepsLeft = b - 1
	l = Fn9365(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
	c = l0
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+106)))
	if s&8 != 0 {
		k = 0
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+107)))
	if t&1 != 0 {
		goto h
	}
	p = c + 56
i:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	switch l1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		d = 0
	}
b:
	if d < e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G+e < d {
		k = -1
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn3139(m, l, d, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = H
d:
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	n = Fn9363(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	o = l0
n:
	c = o
	goto g
m:
	o = n
	goto n
h:
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)+232))
	f = *(*int32)(unsafe.Add(a, uint32(u+w*12)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = f + g<<3
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		i = f
		j = g
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y != 0 {
		i = f
		j = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	B = *(*int32)(unsafe.Add(a, uint32(c)+88))
	C = *(*int32)(unsafe.Add(a, uint32(B)+232))
	D = *(*int32)(unsafe.Add(a, uint32(A+C*12)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+100))
	i = D
	j = E
e:
	p = i + j<<3 + 4
	goto i
j:
	d = e
	goto b
k:
	d = e
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	d = F + e
	goto b
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, g, d, e, c, n, o, p, q, f, r, s int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if h == 1 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4981(m, l1, 2, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = k
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	d = l0
	e = l1
	c = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c))) = uint8(u)
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b - 1
	i = Fn4982(m, l1, 2, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		g = i
		goto c
	}
b:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[165]))))
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[165]))))
	*(*uint8)(unsafe.Add(a, uint32(q+c+f))) = uint8(s)
	d = d + f
	e = e - f
	c = c + 2
	goto d
}
func Fn9437(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, e, l, n, o, p, d, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8508390, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9559(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 8192 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	d = n
b:
	if d&1 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto d
h:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	d = o | p
	goto b
e:
	if e != 4096 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	d = l
	goto b
f:
	f = 3
	goto g
}
func Fn9441(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn736(m, l1, 8668993, 3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8677813, 5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8667843, 7)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8673431, 7)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn4501(m, 12622680, 8508644, 7)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8634985, 7)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8667780, 14)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8673401, 14)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9486(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, e, l, n, f, o, p, g, q, r, s int32
	var t, u int32
	_ = q
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	m.StepsLeft = c - 1
	j = Fn709(m, i, 8626541, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = e - n
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn9482(m, f, s, t, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	g = 0
	m.StepsLeft = c - 1
	q = Fn527(m, p, g, 8424986, g)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9500(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, l, c, n, e, o, p, f, q, g, r, s, t int32
	var u, h, v, w int32
	_, _, _ = o, r, v
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	c = *(*int32)(unsafe.Add(b, uint32(d-l)))
	if c == 0 {
		goto c
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(c)+106)))
	if f&8 != 0 {
		goto d
	}
	if f&1 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, _consts[158]))
	h = 0
	m.StepsLeft = a - 1
	v = Fn527(m, u, h, 8594312, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, _consts[158]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn527(m, n, e, 8425037, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, _consts[158]))
	g = 0
	m.StepsLeft = a - 1
	r = Fn527(m, q, g, 8646895, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	m.StepsLeft = a
	return
}
func Fn9539(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, e, h, f, i, j, k, l int32
	var n int64
	g = m.G0
	d = g - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 0 {
		goto f
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	f = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
g:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn9546(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, p, q, h, r, i, s, j, k, g, t, u, f int32
	var l, n, v, w, x, y, z, A, B, C, D, E, F int32
	_, _ = w, E
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if e == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o&4 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = i + (s|c)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		goto b
	}
	g = k + i
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c == t {
		goto i
	}
j:
	j = g + 12
	goto h
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	E = Fn3120(m, c, 3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if c == A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c == B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if c == D {
		goto a
	}
	goto e
k:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l - n
	if n < l {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.StepsLeft = b - 1
	w = Fn4562(m, v, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if c == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c != z {
		goto e
	}
	goto a
c:
	goto k
b:
	f = 0
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(p) <= uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 0 {
		f = h
		goto c
	}
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if u == 0 {
		f = g
		goto c
	}
	goto j
f:
	m.StepsLeft = b
	return
}
func Fn9550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, e, f, j, k, l, n, c, o, g, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2 != 0 {
		goto a
	}
	d = 0
b:
	if d != 0 {
		goto c
	}
	e = h
d:
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if g&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = i
	goto b
c:
	e = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn1920(m, l1, f+16, j, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	goto g
}
func Fn9553(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, c, k, d, e, l, g, n, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	goto b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto g
	}
h:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(n)
	h = e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto d
e:
	h = c
	goto i
f:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, g, c+16, d)
	goto h
}
func Fn9594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, f, g, k, l, h, n, o, d, p, e, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if f == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if o != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = b - 1
	Fn180(m, l1, f, e, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if k == l {
		goto e
	}
	goto g
d:
	d = *(*int32)(unsafe.Add(a, uint32(c-32)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn9598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9601(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9602(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, e, l, f, n, g, o, p, q, h, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto c
	}
d:
	g = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 2 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b - 1
	Fn9603(m, l0, l1, o, 0, f, g, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
h:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto h
	}
	goto j
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&12582912 != 4194304 {
		g = 4
		goto e
	}
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = q
	goto g
}
func Fn9614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, g, c, d, l, h, n int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	j = Fn718(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e-16))) = l1
	*(*int64)(unsafe.Add(a, uint32(e-12))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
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
		goto b
	}
c:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	base.MemoryCopy(m, h, g, c)
	goto c
}
func Fn9621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, f, d, l, n, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	i = Fn718(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l0
	*(*int64)(unsafe.Add(a, uint32(c-12))) = 4294967296
	if l1 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c-32))) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l&64 != 0 {
		g = 6
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	m.StepsLeft = b
	return
}
func Fn9624(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, q, r, s, g, t, d, h, i, j, f int32
	var u, v, w, e, x int32
	_ = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-32)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g == 0 {
		goto f
	}
	f = g
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if u != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
a:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	q = Fn506(m, p, 8465161, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	e = c
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if h != 0 {
		d = h
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	f = d
	goto g
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = j
	goto j
}
func Fn9633(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9635(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, e, f, n, o, g, p, h, i, j, q, r, d, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	j = Fn9612(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if r != 0 {
		goto d
	}
	d = 0
e:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9622(m, i, j, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, _consts[37]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8425164, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[168]))
	if n == o {
		goto g
	}
	goto i
d:
	d = c - 32
	goto e
f:
	m.StepsLeft = a - 1
	Fn9621(m, j, d, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9639(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, g, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p&33554431 == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn9640(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	if l == n {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn9657(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, n, o, f, p, g, q, r, h int32
	var s int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if d == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	g = Fn9658(m, c+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	if n == o {
		goto a
	}
	goto h
e:
	h = 6
	goto f
}
func Fn9658(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, f, c, h, i, j, k, l, n, o, e int32
	var p, q int64
	g = m.G0
	d = g - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&2097152 != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	m.StepsLeft = b - 1
	n = Fn4765(m, d+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = n
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	if f&2 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, uint32(k)+228))
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(i)
		p = *(*int64)(unsafe.Add(a, _consts[171]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
		j = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(j)
		e = c
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn9660(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, f, n, o, g, p, d, h, q, i, e int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l-16)))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&2097152 != 0 {
		goto d
	}
	h = 2
	if d&31457279 == 0 {
		e = h
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q != 0 {
		e = h
		goto a
	}
	if d&32768 != 0 {
		goto e
	}
	i = 3
f:
	e = i
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
h:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, _consts[37]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8425164, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[168]))
	if n == o {
		goto g
	}
	goto j
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	i = 2
	goto f
}
func Fn9689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, f, n, o, g, p, h, q, r, i, s, t, j int32
	var d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if c == 0 {
		goto c
	}
	h = 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if q&32 == 0 {
		d = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-12)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if i == 0 {
		d = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == t {
		goto d
	}
	j = 2
e:
	d = j
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	if n == o {
		goto f
	}
	goto i
d:
	j = 3
	goto e
}
func Fn9699(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if o == 0 {
		goto c
	}
	e = d + 32
	h = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8490001, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
	goto e
}
func Fn9700(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, k, l, f, n, o, p int32
	var q int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o&33554431 == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	Fn9640(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if k == l {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn9710(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9742(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, B, C, l, n, D, E, o, F, p, c, q, G int32
	var H, g, h, I, r, i, s, e, f, J, t, K, L, u, j, v int32
	var k, w, x int32
	_ = G
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	A = Fn709(m, z, 8627875, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if l == 0 {
		goto f
	}
	p = l + 132
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto g
	}
	g = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if r == -1 {
		goto c
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto d
	}
	e = i
	f = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != K {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn10583(m, f+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto c
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		e = j
		f = v
		goto i
	}
	k = j
d:
	w = k
j:
	if w != 0 {
		goto k
	}
	x = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425164, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	E = *(*int32)(unsafe.Add(a, _consts[168]))
	if D == E {
		goto a
	}
	goto n
g:
	m.StepsLeft = b - 1
	G = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto h
c:
	w = 0
	goto j
k:
	x = 3
	goto l
}
func Fn9816(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, e, k, l, f, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if k == l {
		goto b
	}
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9817(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, f, g, k, l, h, n, c, o, d, p, q, i, r int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if f == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 2 {
		goto d
	}
	i = e
e:
	m.StepsLeft = b - 1
	Fn9603(m, l0, l1, o, 0, d, 8, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if k == l {
		goto f
	}
	goto h
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	i = q
	goto e
}
func Fn9818(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, e, f, l, n, g, o, d, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	if l == n {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn9640(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p&33554431 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn9879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, d, l, f, n, o, p, g, e, c, h, q, r, s int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(k-32)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+72))
	switch l {
	case 0, 3:
		goto a
	default:
	}
	o = *(*int32)(unsafe.Add(b, _consts[173]))
	if d != o {
		goto d
	}
	g = l0
e:
	e = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		e = c
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == 1 {
		e = c
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
a:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8582723, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(d)+180))
	g = p
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn9887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, l, f, n, d, o, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if k == l {
		goto a
	}
	goto b
	goto b
}
func Fn9889(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, d, e, o int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if f == 1 {
		goto c
	}
	h = 1
	*(*uint8)(unsafe.Add(b, _consts[174])) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn3202(m, 0, l0, l3, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 1
b:
	n = 0
	*(*uint8)(unsafe.Add(b, _consts[174])) = uint8(n)
e:
	d = l1
	e = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	c = 0
	*(*uint8)(unsafe.Add(b, _consts[174])) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = c
	m.StepsLeft = a - 1
	Fn10345(m, c, 2, 8470791, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4647(m, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 0
	goto b
g:
	m.StepsLeft = a - 1
	Fn4647(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = d - 1
	e = e + 16
	goto f
}
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, e, n, f, g, d, o, p, h, q, i int32
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	e = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	m.StepsLeft = c - 1
	Fn9901(m, 12724856, 1, b+16, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 0 {
		goto d
	}
	i = f
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
b:
	e = 6
	goto c
a:
	m.StepsLeft = c
	return 0
d:
	if g == 6 {
		goto f
	}
	h = f
g:
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = h
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	h = 0
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	goto i
}
func Fn9908(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, p, i, q, r, j, k, s, l, f, t, u int32
	var v, w, h, x, y, z, A, B, g int32
	n = m.G0
	c = n - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn9940(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	d = 0
	e = c + 16
	m.StepsLeft = b - 1
	Fn9901(m, 12724920, d, d, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if i == 0 {
		g = d
		goto b
	}
	if i != 6 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = z
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if q == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = d
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[114]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 10 {
		goto h
	}
	l = e
	f = j
i:
	if f == 0 {
		goto j
	}
	if f == 8 {
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	h = w
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4470(m, r, 8499190, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	f = s
	goto i
j:
	h = 8510066
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = v + 16
	goto c
}
func Fn9910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, k, e, l, f, n, o, p, q int32
	g = m.G0
	c = g - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if l != 0 {
		goto f
	}
	f = 12724872
g:
	m.StepsLeft = b - 1
	Fn9901(m, f, 2, c+16, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn9902(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return o
b:
	d = 6
	goto c
d:
	e = 6
	goto e
f:
	f = 12724952
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn9922(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, f, c, p, q, r, d, g, h, s, t, i, j, u int32
	var v, k, w, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = o
	f = 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn9940(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	r = m.G0
	d = r - 4240
	m.G0 = d
	g = 144
	base.MemoryFill(m, d, int32(0), g)
	h = d + g
	m.StepsLeft = a - 1
	s = Fn9919(m, h, q, c)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto g
	}
	j = -1
h:
	m.G0 = d + 4240
	if j != 0 {
		l = c
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	if f <= 0 {
		goto d
	}
i:
	f = f - 1
	goto e
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return l
j:
	l = 0
	goto b
d:
	goto j
a:
	m.StepsLeft = a
	return 0
f:
	if 0 < f {
		goto i
	}
	goto d
g:
	m.StepsLeft = a - 1
	t = Fn10449(m, h, d)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto k
	}
	i = 0
l:
	j = i
	goto h
k:
	i = -1
	goto l
}
func Fn9956(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	e = m.G0
	c = e - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[177]))
	if d != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
	if h == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn10345(m, 0, l0, 8461360, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = d
	f = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = f
	m.StepsLeft = a - 1
	Fn10345(m, 0, l0, 8688247, c+32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn10345(m, 0, l0, 8687366, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, h, t, i, j, d, e, k, u, l, v, w, n, x, y int32
	var o, p, f, g, q, z, r, A, B, C int32
	s = m.G0
	c = s - 32
	m.G0 = c
	h = l1 + 44
	m.StepsLeft = a - 1
	t = Fn4501(m, h, 8575475, 10)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[180]))
	j = -1
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j + 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if uint32(k) <= uint32(e) {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	l = *(*int32)(unsafe.Add(b, uint32(u+d)))
	if l == i {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn4717(m, l, i)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		j = e
		d = d + 4
		goto f
	}
b:
	if uint32(e) < uint32(k) {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	n = 16
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = w + n
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8679372, c+n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	y = Fn4501(m, h, 8576203, 10)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[181]))
	p = -1
	f = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = p + 1
	q = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if uint32(q) <= uint32(g) {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	r = *(*int32)(unsafe.Add(b, uint32(z+f)))
	if r == o {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn4717(m, r, o)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		p = g
		f = f + 4
		goto g
	}
e:
	if uint32(g) < uint32(q) {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = B + 16
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8679487, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn9997(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, i, j, e, d, f, s, t, k, l, n, g, u, o int32
	var h, v, p, w int32
	c = 0
	*(*uint16)(unsafe.Add(a, _consts[174])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[182])) = c
	*(*uint16)(unsafe.Add(a, _consts[183])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[184])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[185])) = c
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[186])) = uint8(q)
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[188])) = c
	*(*int64)(unsafe.Add(a, _consts[177])) = 0
	r = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[190])) = r
	i = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = i
	m.StepsLeft = b - 1
	j = Fn325(m, 8471629, 20)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto c
	}
	e = i
d:
	if e != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[192]))
	if l != 0 {
		h = l
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn325(m, 8471578, 25)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn10665(m, g, 12618608)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[192])) = o
	h = o
a:
	v = *(*int32)(unsafe.Add(a, _consts[191]))
	if h != 0 {
		goto j
	}
	p = 0
k:
	if p == 0 {
		goto l
	}
	if l0 != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	e = j + 16
	goto d
e:
	d = -128
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	if f != 0 {
		goto q
	}
r:
	d = d + 4
	goto o
s:
	*(*int32)(unsafe.Add(a, _consts[191])) = k
	goto f
b:
	goto s
p:
	k = 0
	goto b
q:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	t = Fn10585(m, e, s)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		k = f
		goto b
	}
	goto r
g:
	g = n + 16
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[192]))
	h = u
	goto a
j:
	p = v
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn9955(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto n
	}
	m.StepsLeft = b
	return
}
func Fn10013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[195])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8503201, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[194]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[196])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn330(m, l1, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if !(d < 0) {
		*(*int32)(unsafe.Add(b, uint32(l2+l3))) = d
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	Fn10345(m, 8391651, 2, 8679870, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn10014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[195])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8503201, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[194]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[196])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn330(m, l1, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if !(d <= 0) {
		*(*int32)(unsafe.Add(b, uint32(l2+l3))) = d
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	Fn10345(m, 8465296, 2, 8680657, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn10021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, n, o, p, q, f, g, r, s, d, h, t, u, i int32
	var j, v, w, c, x int32
	if l5 != 16 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[195])))
	if k&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8503201, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	n = *(*int32)(unsafe.Add(b, _consts[194]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[196])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 4 {
		goto i
	}
	d = f
j:
	if d == 3 {
		goto k
	}
	i = d
l:
	if i == 2 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	w = Fn10572(m, l1+16)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(w != 0)
e:
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(c)
	if c == 0 {
		goto o
	}
f:
	m.StepsLeft = a
	return 0
h:
	c = 0
	goto e
b:
	c = 1
	goto e
i:
	g = 4
	m.StepsLeft = a - 1
	r = Fn4695(m, l1+16, g, 8535465, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = s
	goto j
k:
	h = 3
	m.StepsLeft = a - 1
	t = Fn4695(m, l1+16, h, 8446402, h)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = u
	goto l
m:
	j = 2
	m.StepsLeft = a - 1
	v = Fn4695(m, l1+16, j, 8495766, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn10345(m, 8490734, 8192, 8585221, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, n, o, p, q, f, g, r, s, d, h, t, u, i int32
	var j, v, w, c, x int32
	if l5 != 16 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[195])))
	if k&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8503201, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	n = *(*int32)(unsafe.Add(b, _consts[194]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[196])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 4 {
		goto i
	}
	d = f
j:
	if d == 3 {
		goto k
	}
	i = d
l:
	if i == 2 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	w = Fn10572(m, l1+16)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(w != 0)
e:
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(c)
	if c != 0 {
		goto o
	}
f:
	m.StepsLeft = a
	return 0
h:
	c = 0
	goto e
b:
	c = 1
	goto e
i:
	g = 4
	m.StepsLeft = a - 1
	r = Fn4695(m, l1+16, g, 8535465, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = s
	goto j
k:
	h = 3
	m.StepsLeft = a - 1
	t = Fn4695(m, l1+16, h, 8446402, h)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = u
	goto l
m:
	j = 2
	m.StepsLeft = a - 1
	v = Fn4695(m, l1+16, j, 8495766, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn10345(m, 8490734, 8192, 8585645, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, g, p, h, q, d, i, j, k, r, e, l, s, c int32
	var t int32
	var u int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto c
	}
	d = f - 40
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i&65280 == 0 {
		c = d
		goto a
	}
	if i&255 == 10 {
		goto d
	}
	e = d
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	c = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8591054, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if r == 0 {
		c = k
		goto a
	}
	e = k
	goto e
}
func Fn10064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, g, o, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d-44)))
	if p == 3 {
		goto a
	}
	e = d - 40
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		c = e
		goto b
	}
	if h&255 == 10 {
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto b
	}
	f = j
	goto e
}
func Fn10089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 - 8
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn10055(m, l0-72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	k = Fn114(m, l0, j, e, 8411465, 5, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch n {
	case 0:
		g = -1
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn4660(m, c, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o
	goto f
}
func Fn10101(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, p, q, i, j, g, k, l, n, c, d, r, o, s, e int32
	f = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if p == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(q-72)))
	if i == 0 {
		e = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	l = 0
	if l < k {
		goto c
	}
	n = l
d:
	c = n
e:
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(s)
	e = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.StepsLeft = b
	return
b:
	c = 0
	goto e
c:
	n = k
	goto d
f:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, o, g, c)
	goto h
}
func Fn10148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, c, d, j, f, k int32
	if l1 == 0 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if g&64 != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
		}
		m.StepsLeft = b
		return l0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(l1) {
		i = *(*int32)(unsafe.Add(a, _consts[28]))
		m.StepsLeft = b
		return i
	}
	c = e - l1
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		base.MemoryCopy(m, f, l0+l1+16, c)
	} else {
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(k)
	m.StepsLeft = b
	return d
}
func Fn10154(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, t, d, g, u, v, w, l, x, n, y, o, p, h, z int32
	var A, c, q, r, B, e, s, f, C, D, E, F, G, i int32
	j = 0
	m.StepsLeft = b - 1
	k = Fn10151(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if k == 0 {
		i = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u&4 != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = n + (y|g)<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto b
	}
	h = p + n
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == z {
		goto h
	}
i:
	o = h + 12
	goto g
a:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b
	return 0
j:
	if c == 0 {
		i = j
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto k
	}
	e = c
	s = q
l:
	if s != 7 {
		i = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4533(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G - 1
e:
	i = e
	goto a
c:
	goto j
b:
	c = 0
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(v) <= uint32(g) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = w + g<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 0 {
		c = l
		goto c
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if A == 0 {
		c = h
		goto c
	}
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	e = r + 8
	s = B
	goto l
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, k, h, l, e, i, n, f, o, p, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	g = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k == 0 {
		d = g
		goto a
	}
	if l1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	i = Fn4502(m, e+44, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	d = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	h = 0
	m.StepsLeft = b - 1
	Fn679(m, l0, 8571540, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = h
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn679(m, l0, 8406087, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = f
	goto a
}
func Fn10171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+52, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 5841
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10173(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+72, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 5842
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+92, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 5843
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10175(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+112, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 5844
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+132, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 5845
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+152, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 5846
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+172, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = 5847
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn10172(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10170(m, d+192, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 5848
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8524668, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, d, j, k, g, l, n, o, c, e, p, q, r, s, t int32
	var u, v, h int32
	_ = u
	i = m.G0
	f = 16
	d = i - f
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	j = Fn4385(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4533(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[197]))
	o = *(*int32)(unsafe.Add(b, _consts[198]))
	c = o
	e = n * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto d
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+20)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	s = Fn10245(m, l0-f, r, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn4537(m, g, q, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 24
	c = c + h
	e = e - h
	goto c
}
func Fn10203(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, n, d, o, p, q, r, s, t, u int32
	var e, v, w, f int32
	_, _, _ = h, j, l
	g = *(*int32)(unsafe.Add(a, _consts[199]))
	if g != -1 {
		goto a
	}
b:
	l = 12725304
	n = *(*int32)(unsafe.Add(a, _consts[202]))
	d = 44
	m.StepsLeft = b - 1
	o = Fn4501(m, n+d, 8502116, 4)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, _consts[203])) = q
	r = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	s = Fn4501(m, r+d, 8509289, 3)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, _consts[204])) = u
	e = *(*int32)(unsafe.Add(a, _consts[205]))
	if e != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b
	return f
a:
	h = 12725456
	i = *(*int32)(unsafe.Add(a, _consts[200]))
	c = 1
	*(*int32)(unsafe.Add(a, _consts[200])) = i + c
	j = 12725548
	k = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[201])) = k + c
	goto b
c:
	m.StepsLeft = b - 1
	v = m.T0[e].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = v
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn10277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, g, l, h, i, n, o, c, p, e, q, r, j, s, t int32
	var u, f int32
	m.StepsLeft = a - 1
	d = Fn10276(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	h = d
e:
	if l0 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	c = o
h:
	if c == 0 {
		goto i
	}
	if c == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = p
k:
	if e == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if q != 6 {
		goto m
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn5291(m, r, 8663976)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j < 0 {
		f = -1
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5322(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = j + h
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn10266(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == -1 {
		f = -1
		goto b
	}
	h = g + d
	goto e
f:
	m.StepsLeft = a
	return -1
g:
	c = 0
	goto h
i:
	m.StepsLeft = a
	return -1
j:
	e = 0
	goto k
l:
	m.StepsLeft = a
	return -1
m:
	m.StepsLeft = a
	return -1
}
func Fn10291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, q, f, g, r, s, t int32
	var h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn710(m, j, e, 8633190, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = m.T0[l2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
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
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn10304(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, q, f, g, r, s, t int32
	var h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn710(m, j, e, 8633190, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn10276(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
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
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn10309(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, q, f, g, r, s, t int32
	var h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn710(m, j, e, 8633190, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn10264(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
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
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn10373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, i, j, f, k, l, t, u, v, n, o, w int32
	var p, q, r, s int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	n = l2 + l3
	if l1 != 0 {
		o = n
		goto b
	}
	q = n
	r = 0
d:
	*(*int32)(unsafe.Add(b, uint32(q))) = r
	s = 0
e:
	m.StepsLeft = a
	return s
b:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w != 0 {
		goto f
	}
	p = 0
g:
	q = o
	r = p
	goto d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 6 {
		goto h
	}
i:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[207]))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1424(m, l1+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	if u != 0 {
		s = -1
		goto e
	}
a:
	o = l2 + l3
	goto b
h:
	d = l1 + 16
	e = 8522339
	h = 6
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto l
	}
	l = i - j
m:
	if l == 0 {
		goto a
	}
	goto i
l:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto k
	}
	l = 0
	goto m
j:
	m.StepsLeft = a
	return 0
f:
	p = l1
	goto g
}
func Fn10383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, P, s, t, f, g, u, v, w, h, x, y, i, j, z, A int32
	var B, k, C, D, l, n, E, F, G, o, H, I, p, q, J, K int32
	var L, r, N, O, e, c int32
	d = -1
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch P - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, _consts[208])) = e
	c = 0
	goto a
f:
	p = t
	q = 8400937
	J = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if K == L {
		goto h
	}
	O = K - L
i:
	if O != 0 {
		c = d
		goto a
	}
	e = s
	goto b
d:
	l = l1 + 16
	n = 8517449
	E = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == G {
		goto k
	}
	I = F - G
l:
	if I != 0 {
		c = d
		goto a
	}
	e = 2
	goto b
e:
	i = l1 + 16
	j = 8508737
	z = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto n
	}
	D = A - B
o:
	if D != 0 {
		c = d
		goto a
	}
	e = 1
	goto b
c:
	s = 3
	t = l1 + 16
	f = t
	g = 8510893
	u = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v == w {
		goto q
	}
	y = v - w
r:
	if y != 0 {
		goto f
	}
	e = 0
	goto b
q:
	h = 1
	x = u - h
	if x != 0 {
		f = f + h
		g = g + h
		u = x
		goto p
	}
	y = 0
	goto r
n:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto m
	}
	D = 0
	goto o
k:
	o = 1
	H = E - o
	if H != 0 {
		l = l + o
		n = n + o
		E = H
		goto j
	}
	I = 0
	goto l
h:
	r = 1
	N = J - r
	if N != 0 {
		p = p + r
		q = q + r
		J = N
		goto g
	}
	O = 0
	goto i
}
func Fn10461(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ab, A, g, B, h, C, D, i, E, c, p, F, q, G, H int32
	var I, r, s, J, t, K, j, L, d, k, l, ac, u, N, n, v int32
	var O, P, w, o, x, y, Q, R, z, S, T, U, V, W, X, ad int32
	var Y, Z, ae, aa, e int32
	f = 0
	ab = *(*int32)(unsafe.Add(b, _consts[209]))
	if ab == -1 {
		goto g
	}
h:
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto i
	}
	if A != 61 {
		goto j
	}
	k = l0
d:
	if l0 == k {
		goto k
	}
	l = k - l0
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if ac != 0 {
		e = f
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[209]))
	if u == 0 {
		e = f
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(u)))
	if N == 0 {
		e = f
		goto c
	}
	n = N
	v = u + 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O == 0 {
		goto n
	}
	P = 1
	w = l0 + P
	o = n
	x = l - P
	y = O
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(x == Q)|(base.B2i32(y != R)|base.B2i32(R == Q)) != 0 {
		U = o
		V = y
		goto p
	}
	z = 1
	S = o + z
	T = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if T != 0 {
		w = w + z
		o = S
		x = x - z
		y = T
		goto o
	}
	U = S
	V = 0
p:
	W = U
	X = V
q:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	Y = X - ad
r:
	if Y == 0 {
		goto s
	}
e:
	aa = *(*int32)(unsafe.Add(b, uint32(v)))
	if aa != 0 {
		n = aa
		v = v + 4
		goto l
	}
	e = f
c:
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	Fn10442(m)
	b = m.M
	a = m.StepsLeft
	goto h
b:
	k = d
	goto d
a:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = c
		goto f
	}
	q = c
	G = p
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G ^ 1027423549
	I = -2139062144
	if (16843008-H|H)&I != I {
		t = q
		goto f
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	J = -2139062144
	if (16843008-s|s)&J == J {
		q = r
		G = s
		goto t
	}
	t = r
f:
	K = t - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		d = j
		goto b
	}
	if L != 61 {
		K = j
		goto u
	}
	d = j
	goto b
j:
	g = l0 + 1
	if g&3 == 0 {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(B == 0)|base.B2i32(B == 61) != 0 {
		d = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		goto w
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(C == 0)|base.B2i32(C == 61) != 0 {
		d = h
		goto b
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		goto x
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E == 61) != 0 {
		d = i
		goto b
	}
	c = l0 + 4
	goto a
i:
	k = l0
	goto d
v:
	c = g
	goto a
w:
	c = h
	goto a
x:
	c = i
	goto a
k:
	m.StepsLeft = a
	return 0
y:
	e = Z + 1
	goto c
m:
	Y = 0
	goto r
n:
	W = n
	X = 0
	goto q
s:
	Z = n + l
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ae == 61 {
		goto y
	}
	goto e
	goto e
}
func Fn10469(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	b = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[215])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	h = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = h
	i = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return 0
}
func Fn10483(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, f, b, t, u, h, i, j, k, v, w, l, n, c, d, o int32
	var p, q, r, g int32
	s = m.G0
	f = s - 400
	m.G0 = f
	b = f + 10
	t = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[215])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(k)
	v = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = v
	w = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+325)) = h
	l = 0
	if l1 == l {
		g = l
		goto a
	}
	n = 65
	if uint32(n) <= uint32(l1) {
		goto b
	}
	c = l1
c:
	d = 0
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+(f+75)))))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(o)
	if o == 0 {
		q = d
		goto e
	}
	p = d + 1
	if c != p {
		d = p
		goto d
	}
	q = c
e:
	if q != c {
		g = 0
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c-1))) = uint8(r)
	g = r
a:
	m.G0 = f + 400
	m.StepsLeft = e
	return g
b:
	c = n
	goto c
}
func Fn10508(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn10510(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, h, b, e, d, i, f, j, k, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = g
	e = h
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(g+h) <= uint32(b) {
			break
		}
		i = l2 + d
		if uint32(l2+l3<<2) <= uint32(i) {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if 160 <= uint32(f) {
			j = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+l4))))
			if j != 0 {
				k = j
			} else {
				k = -1
			}
			l = k
		} else {
			l = f
		}
		n = 1
		*(*int32)(unsafe.Add(a, uint32(i))) = l
		b = b + n
		e = e - n
		d = d + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn10639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, e, d, h, i, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = f
	e = g
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(f+g) <= uint32(b) {
			break
		}
		h = l2 + d
		if uint32(l2+l3<<2) <= uint32(h) {
			break
		}
		i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		j = i & 255
		if i < 0 {
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+l4))))
			if k != 0 {
				l = k
			} else {
				l = -1
			}
			n = l
		} else {
			n = j
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = n
		b = b + 1
		e = e - 1
		d = d + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn10691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = n * 24
	e = h
	f = h + 20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o != 0 {
		goto e
	}
f:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto d
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn734(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto h
}
func Fn10694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l3) < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= uint32(l14) {
		goto c
	}
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if uint32(l0) < uint32(l6) {
		goto d
	}
	if uint32(l0) < uint32(l4) {
		a = 65535
		goto a
	}
	if l0 == l3 {
		a = 65535
		goto a
	}
	b = l2
	c = l1
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-l13) < uint32(l12) {
		goto e
	}
	if uint32(l0) <= uint32(l9) {
		a = 65535
		goto a
	}
	b = l8
	c = l7
	goto b
e:
	b = l11
	c = l10
	goto b
d:
	b = l5
	c = -39936
	goto b
}
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, r, k, s, c, t, l, n, u, o, d, p, v, w, f int32
	var g, h, i, x, q, y int32
	e = 0
	j = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != j {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	q = 0
f:
	m.StepsLeft = a - 1
	Fn2999(m, q, l2, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn672(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = 1
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = j
		g = e
		h = e
		i = e
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	p = 16
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = Fn10596(m, d+p)
	b = m.M
	a = m.StepsLeft
	if v == w {
		q = d
		goto f
	}
	f = 9
	g = c
	h = 1
	i = p
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	n = Fn689(m, c, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	f = 9
	g = c
	h = l
	i = 16
	goto b
}
func Fn10728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, d, g, k, h, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
h:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn10729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, E, o, e, p, q, F, d, r, s, t, u, h, v, i, G int32
	var H, j, f, k, w, x, y, z, I, l, c, n, A, B, J, C int32
	var D int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		e = l0
		goto b
	}
	g = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = E - 9
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == 0) != 0 {
		e = g
		goto b
	}
	g = g + 1
	goto e
d:
	m.StepsLeft = a
	return -1
b:
	p = -1
	q = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	r = (q - l2&1) & 58
	s = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if s < q {
		goto f
	}
	u = s & 255
	if r == u {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	h = u
g:
	v = 2
	i = int32(uint32(l2)>>(uint(v)%32)) & 1
	if l2&v != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	H = Fn6069(m, h, i)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		c = e
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(p) < uint32(j) {
		goto c
	}
	f = e + j
	k = p - j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= w {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	y = Fn5039(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if y < 0 {
		c = f
		goto a
	}
	z = y
l:
	m.StepsLeft = a - 1
	I = Fn6068(m, z, i)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(k) < uint32(l) {
		goto c
	}
	f = f + l
	k = k - l
	goto j
m:
	if base.B2i32(c == 0)|base.B2i32(e == c) != 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	C = J
p:
	D = base.B2i32(C&255 != 0)
q:
	m.StepsLeft = a
	return D
a:
	m.G0 = d + 16
	goto m
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	t = Fn5039(m, e, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= t {
		h = t
		goto g
	}
	c = e
	goto a
h:
	m.StepsLeft = a - 1
	G = Fn6068(m, h, i)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto i
	}
	c = e
	goto a
c:
	c = 0
	goto a
k:
	x = w & 255
	if r == x {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	z = x
	goto l
n:
	D = 1
	goto q
o:
	n = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	B = A - 9
	if base.B2i32(23 < uint32(B))|base.B2i32(int32(1)<<(uint(B)%32)&8388627 == 0) != 0 {
		C = A
		goto p
	}
	n = n + 1
	goto r
}
