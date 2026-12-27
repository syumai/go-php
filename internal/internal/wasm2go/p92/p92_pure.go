package p92

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p86"
	"unsafe"
)

func Fn227(m *base.Module, l0 int32) int32 {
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
	J = Fn227(m, I)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		i = s
		goto b
	}
	goto c
	goto c
}
func Fn249(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, r, c, F, s, t, u, f, g, h, i, G, H, v, w, j int32
	var k, I, J, x, d, K, y, z, A, l, n, o, p, L, N, B int32
	var C, q, D, O, e int32
	E = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[1]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[1]))))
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[1]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[1]))))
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
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4471(m, 64, 8464433, c)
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
	Fn4471(m, 64, 8788127, c+16)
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
func Fn514(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn798(m, j, s, u, 0, e)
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
	z = Fn4677(m, g)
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
	Fn671(m)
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
	q = Fn4723(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 13340052
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 13339928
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
func Fn516(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	m.StepsLeft = b - 1
	g = Fn798(m, j, s, u, 0, e)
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
	z = Fn4677(m, g)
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
	Fn671(m)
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
	q = Fn4723(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 13340052
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 13339928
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
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, f, g, h, i, b, j int32
	e = l0
	m.StepsLeft = c - 1
	d = Fn577(m, 16)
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
			b = 13433712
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
func Fn600(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3214(m, f, 0, c)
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
	Fn3223(m, f, c)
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
	Fn3222(m, c, 8436770, 0)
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
	Fn3222(m, c, 8636219, 0)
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
	Fn3222(m, c, 8636019, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = Fn5017(m, l0, f, 0)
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
	Fn607(m, l0, l1, l2, l3)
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
func Fn648(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, c, k, l, n, o, p, f, q, r, s, d, g int32
	var t int32
	_ = h
	e = 0
	*(*int32)(unsafe.Add(b, _consts[3])) = e
	h = 13433733
	i = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	j = 1
	*(*uint8)(unsafe.Add(b, _consts[4])) = uint8(j)
	m.StepsLeft = a - 1
	c = Fn4976(m, 32768)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, _consts[5])) = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 32768
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	l = Fn630(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	Fn603(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[5]))
	d = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn4936(m, d)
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
	*(*uint8)(unsafe.Add(b, _consts[4])) = uint8(i)
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	o = Fn649(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn661(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == 0 {
		goto b
	}
	o = 13340852
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	e = p + q*(g-1)
d:
	d = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	h = 0
	if base.B2i32(base.B2i32(d == 123)&base.B2i32(l0 != 125)|base.B2i32(d == 91)&base.B2i32(l0 != 93) == h)&(base.B2i32(l0 == 41)|base.B2i32(d != 40)) == h {
		goto e
	}
	t = 13340852
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = u - 1
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	l = Fn528(m, k, 0, 8922576, c)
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
	Fn664(m, d, r, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	f = -1
	goto a
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn4549(m, k, l1, l2, c+8)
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
	w = Fn4558(m, k, v, c+8)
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
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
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
	y = Fn4549(m, k, l1, l2, c+8)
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
	w = Fn4558(m, k, v, c+8)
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
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o int32
	var p, q int64
	m.StepsLeft = b - 1
	e = Fn3277(m, l0, l1, l2)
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
	Fn4652(m, l1)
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
	Fn4635(m, c)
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
	Fn4651(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3063(m, l0, k, 8, k, 19, 8726018, c)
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
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn852(m, p)
	b = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	m.StepsLeft = a - 1
	s = Fn852(m, r)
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
func Fn905(m *base.Module, l0 int32) int32 {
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
func Fn915(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn690(m, c, h)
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
	Fn673(m, k, l, 0, n, j)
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
	o = Fn913(m, d+16, w)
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
	Fn672(m, g, g)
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
func Fn963(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	o := m.M
	var a, b, e, l, c, f, g, h, d, i, j int64
	var k, n int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto a
	}
b:
	k = 9417168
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
		k = 9417104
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
func Fn992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, j, f, g, h, i, r, s, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	c = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn17670(m, l1)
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[10]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[10]))))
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
func Fn994(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn998(m, c, c+8)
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
	q = Fn4993(m, 8733957)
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
	f = Fn998(m, e, e+8)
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
	w = Fn4993(m, l1)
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
func Fn1031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, t, u, v, h, e, i, j, w, x, k, y, z, A, B int32
	var C, D, S, E, T, l, d, n, F, G, H, o, f, p, q, I int32
	var J, r, K, L, N, O, P, Q, U, R, V, s int32
	c = 9418608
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
	d = 9418608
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
func Fn1051(m *base.Module, l0 int32) int32 {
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
	d = Fn4992(m, s, c+s)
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
	e = 9438400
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
	Fn4936(m, d)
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
	h = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn17670(m, f)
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
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[10]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[10]))))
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
func Fn1056(m *base.Module, l0 int32) {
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
func Fn1082(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, f, n, d, o, p, g, q, h, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1080(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4369(m, c, l0)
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
	r = Fn983(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = r
	goto e
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn4422(m, l0, l1, l2, l3)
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
	d = 8428285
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
func Fn1149(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, c, i, q, j, k, r, s, d, h, e, t int32
	var u, v, w, l, x int32
	m.StepsLeft = a - 1
	f = Fn4390(m, l1)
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
	u = Fn4541(m, l0, e, d)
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
func Fn1150(m *base.Module, l0 int64) int32 {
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
		l = 8753165
	} else {
		l = 8753177
	}
	m.StepsLeft = b - 1
	s = Fn4452(m, 0, l, a)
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
func Fn1189(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	j = Fn711(m, g, e, 8602696, b)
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
	Fn1190(m, l, n)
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
func Fn1227(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn719(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t - 8
	m.StepsLeft = b - 1
	f = Fn977(m)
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
	Fn671(m)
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
	Fn1138(m, o)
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
	w = Fn4993(m, h)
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
func Fn1228(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn719(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = r - 8
	m.StepsLeft = b - 1
	f = Fn977(m)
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
	Fn671(m)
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
	u = Fn4993(m, h)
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
func Fn1348(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8762133, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[12]))
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if l == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn1350(m, d, l1)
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
	j = Fn4510(m)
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
	n = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a - 1
	Fn422(m, 1, 506, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn1429(m, l0)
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
	k = 8540907
	A = int32(*(*int8)(unsafe.Add(b, _consts[13])))
	m.StepsLeft = a - 1
	B = Fn17656(m, 8765306, A, 4)
	b = m.M
	a = m.StepsLeft
	if B == j {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	C = base.B2i32(c == 114)
	if c == 114 {
		goto e
	}
	s = 268435456
f:
	m.StepsLeft = a - 1
	D = Fn17661(m, k, 43)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto g
	}
	l = s
h:
	m.StepsLeft = a - 1
	E = Fn17661(m, k, 120)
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
	u = Fn17512(m, l0, p+12, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	v = -1
	if u == v {
		goto o
	}
	G = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	H = Fn17507(m, u, G, t|base.B2i32(c == 97))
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
	w = Fn17608(m, g, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		q = w
		goto c
	}
	m.StepsLeft = a - 1
	I = Fn17497(m, g)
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
	i = Fn1434(m, l0, h, h, h, h)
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
	e = Fn17670(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn4984(m, e&-8+24)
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
	Fn4936(m, i)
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
	*(*int32)(unsafe.Add(b, _consts[14])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[14])) = 44
	g = v
	goto p
r:
	m.StepsLeft = a - 1
	K = Fn17617(m, d)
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
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if h == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn4984(m, d)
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
	i = Fn4934(m, d)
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
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[17])) = c + 8
	m.StepsLeft = a - 1
	i = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn1437(m, l2, 0)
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
	*(*int32)(unsafe.Add(b, _consts[18])) = l0
	*(*int32)(unsafe.Add(b, _consts[19])) = l0
	*(*int32)(unsafe.Add(b, _consts[20])) = l0 + i
	d = 0
	goto c
d:
	*(*uint8)(unsafe.Add(b, _consts[16])) = uint8(g)
	m.StepsLeft = a - 1
	l = Fn1442(m)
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
	Fn1436(m)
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
func Fn1489(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn700(m, c, h)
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
	Fn673(m, k, i, 0, l, j)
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
	Fn672(m, f, f)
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
func Fn1524(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn1704(m, l0+d, 4)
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
	q = Fn4556(m, l1, c)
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
	i = Fn4556(m, l1, c)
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
	l = Fn4556(m, l1, c)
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
func Fn1549(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1550(m *base.Module, l0 int32, l1 int32) {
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
func Fn1752(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn289(m, f+16, 0)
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
	z = Fn289(m, k+16, 0)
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
func Fn2011(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4510(m)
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
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[21])))
	m.StepsLeft = a - 1
	n = Fn1998(m, e)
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
	Fn671(m)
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
	p = *(*int32)(unsafe.Add(b, _consts[22]))
	if uint32(e) <= 4 {
		goto g
	}
	g = 8546723
h:
	m.StepsLeft = a - 1
	f = Fn270(m, p, g)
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
	u = Fn4556(m, t, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[23])))
	g = q
	goto h
}
func Fn2014(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, f, n, o, p, q, g, r, c, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		m.StepsLeft = b - 1
		Fn671(m)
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	f = l - 2
	if f != -1 {
		if e&1 == 0 {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[25]))
			if n == 0 {
				c = d
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[26]))
				if o != f {
					c = d
				} else {
					p = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
					c = p
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[25]))
		g = 0
		if e&base.B2i32(q != g) == g {
			c = d
		} else {
			r = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
func Fn2026(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, l, o, 0, p, n)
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
	u = *(*int32)(unsafe.Add(b, _consts[28]))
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
	Fn672(m, j, 2)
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
	Fn679(m, 1, 8481214, 0)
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
	F = Fn4723(m, t, u)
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
	J = Fn2028(m, x, h)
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
	Fn2029(m, x, l0 - -64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2071(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2145(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[29]))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn17670(m, f)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(o+1) {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn17664(m, c, f)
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
	Fn671(m)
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
	h = Fn17666(m, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = 48
	g = 0
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[14])) = 68
	g = 0
	goto a
g:
	m.StepsLeft = a - 1
	d = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4984(m, d&-8+24)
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
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4960(m)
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
	r = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = s
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	k = Fn3212(m, j, c, d, e, e)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4652(m, d)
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
func Fn2214(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 9631088
	l = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn2263(m, l0, b, l2)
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
func Fn2258(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = 9631088
	y = *(*int32)(unsafe.Add(a, _consts[32]))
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
	i = Fn2241(m, f, n, d)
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
	Fn2238(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn2241(m, f, i+1, d)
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
	Fn2238(m, f, g+t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn2241(m, f, j+t, d)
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
	Fn2238(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn2241(m, f, k+1, d)
	a = m.M
	b = m.StepsLeft
	if G != d {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2238(m, f, g+3)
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
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, 9631088, I)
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
func Fn2282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	m.StepsLeft = b - 1
	Fn2221(m, l0, l1, 9631088)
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
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9631088, d)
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
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, 9631088, c)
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
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, 9631088, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2285(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn2235(m, l0, i, i+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	j = 13429192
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
	e = 8420934
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn507(m, t, e, 0)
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
	l = Fn2235(m, l0, g, g)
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
	r = Fn2286(m)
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
	d = 13429168
	e = 8548813
	goto c
f:
	d = j
	e = 8736055
	goto c
}
func Fn2288(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn17653(m, h, i, 10)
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
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2283(m, l0, l1)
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
	d = Fn4984(m, c&-8+24)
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
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2283(m, l0, l1)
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
	d = Fn4984(m, c&-8+24)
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
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2283(m, l0, l1)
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
	d = Fn4984(m, c&-8+24)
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
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4652(m, c)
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
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[34])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	m.StepsLeft = b - 1
	Fn3238(m, n+16, q+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2381(m *base.Module, l0 int32) int32 {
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
	b = 12859424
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
	b = 12793120
	c = -15486
	goto b
d:
	b = 12791232
	c = -328
	goto b
}
func Fn2402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2365(m, l1, e, h)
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
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 8986334
	e = 0
e:
	m.StepsLeft = b - 1
	Fn2591(m)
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
	z = Fn2604(m, c, c+e, k, y, 10557168, 32, 0)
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
	i = 8986334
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
	Fn2575(m, k, w)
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
	Fn2641(m, l2, 8668193)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 8986334
	e = 0
e:
	m.StepsLeft = b - 1
	Fn2591(m)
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
	z = Fn2604(m, c, c+e, k, y, 10557168, 32, 0)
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
	i = 8986334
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
	Fn2575(m, k, w)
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
	Fn2641(m, l2, 8705144)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn2702(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[35]))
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
	e = Fn271(m, n, d)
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
	Fn671(m)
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
func Fn2728(m *base.Module, l0 int32, l1 int32) {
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
		c = 8864077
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
	Fn671(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	d = Fn270(m, l, c)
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
	c = 8638624
	goto a
f:
	c = 8390645
	goto a
c:
	c = 8576195
	goto a
e:
	c = 8855096
	goto a
}
func Fn2896(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	i = *(*int32)(unsafe.Add(b, _consts[37]))
	if i != 0 {
		goto e
	}
	d = 13430700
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
	Fn737(m, l1, c)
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
	Fn671(m)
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
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn17633(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	r = Fn17634(m, q)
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
	Fn3062(m, 0, e, 8, 2, 1, 6, 8593220, 0)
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
	t = Fn17494(m, f, base.I64_extend_i32_s(l1), l2)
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
func Fn3040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, h, p, q, r, s, i, j, k, t, e, u, f, l int32
	var n, v, c int32
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = -1
	m.StepsLeft = a - 1
	p = Fn908(m, l0, 0, d+12, 8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		c = h
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	if i != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(g)+4))
	e = t
d:
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn17492(m, e)
	b = m.M
	a = m.StepsLeft
	c = v
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	if j < 0 {
		goto f
	}
	k = j
g:
	e = k
	goto d
f:
	*(*int32)(unsafe.Add(b, _consts[14])) = 8
	k = -1
	goto g
e:
	m.StepsLeft = a - 1
	u = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	b = m.M
	a = m.StepsLeft
	f = u & 65535
	if f != 0 {
		goto h
	}
	n = 0
i:
	c = n
	goto a
h:
	if f == 76 {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(b, _consts[14])) = l
	n = -1
	goto i
j:
	l = 8
	goto k
}
func Fn3134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3193(m *base.Module, l0 int32) int32 {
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
	return 8986334
b:
	k = 8986334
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
	p = *(*int32)(unsafe.Add(a, _consts[39]))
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
	j = 8986334
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
j:
	j = 8848438
	goto k
}
func Fn3251(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, d, j, k, e, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[40]))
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
		e = 8467164
		goto c
	}
	e = 8467116
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8514042, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[41])))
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
func Fn3276(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4985(m, c, h<<3+8)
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
	g = Fn4959(m)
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
func Fn3320(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4687(m, l0+i, l0+j, l0+k)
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
	Fn4651(m, r)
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
	Fn4651(m, w)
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
func Fn3365(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4651(m, r)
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
	Fn4651(m, w)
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
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4690(m, l0+i, l0+j, l0+k)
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
	Fn4651(m, r)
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
	Fn4651(m, w)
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
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn4700(m, e, e, l1)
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
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[42])))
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
	q = Fn3277(m, l0, c, int32(uint32(p)>>31))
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
	Fn4652(m, c)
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
	Fn4652(m, f)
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
func Fn3567(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3566(m, f, l, d, l1, l0)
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
	Fn4651(m, t)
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
func Fn3579(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 13434128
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
	Fn3577(m, l0+16, g, h, l1, l0)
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
	Fn4651(m, u)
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
func Fn3585(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, e, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 13434128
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
	Fn3569(m, k+l0, g, h, l1, l0)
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
	Fn4651(m, v)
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
func Fn3595(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn3594(m, l0, l1)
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
func Fn3601(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn3600(m, l0, l1)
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
func Fn3650(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4677(m, c)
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
	Fn4651(m, u)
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
func Fn3651(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4677(m, c)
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
	Fn3268(m, l0)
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
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3294(m, l0+4, k, d+12, l+n)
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
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3829(m, l0+i, l0+j, 2, l1, l0)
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
	Fn4651(m, p)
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
	Fn4651(m, u)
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
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4475(m, j, 8467458, j)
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
	Fn530(m, c)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	if q != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn3936(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4469(m, 8, 8700239, 0)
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
	c = Fn4960(m)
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
	Fn3937(m, l0, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3664(m, l0, l1)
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
func Fn3990(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn4017(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4651(m, C)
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
	s = *(*int32)(unsafe.Add(a, _consts[43]))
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
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	if v-1 == d {
		goto l
	}
m:
	goto i
j:
	m.StepsLeft = b - 1
	Fn4536(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	w = *(*int32)(unsafe.Add(a, _consts[43]))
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
	*(*int32)(unsafe.Add(a, _consts[44])) = e
	goto m
d:
	goto o
g:
	m.StepsLeft = b
	return 0
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4044(m, c, g, d, l1, l0)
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
	Fn3609(m, e, i, l1, l0)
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
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4677(m, d)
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
	Fn4936(m, c)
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
	j = *(*int32)(unsafe.Add(a, _consts[45]))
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
	o = *(*int32)(unsafe.Add(a, _consts[45]))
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
func Fn4070(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[46]))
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
	D = Fn17657(m, e+16, c+16, r)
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
	I = Fn380(m, j, v, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn4092(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4635(m, i)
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
	Fn4651(m, c)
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
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4652(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+72)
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
	h = Fn4106(m, l0, l1)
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
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4707(m, l0+i, l0+j, l0+k)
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
	Fn4651(m, r)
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
	Fn4651(m, w)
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
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn3298(m, l0, u)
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3298(m, l0, u)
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
func Fn4216(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3198(m, e)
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
	f = 8561069
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	m.StepsLeft = a - 1
	Fn4477(m, 8553813, d)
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
	Fn4936(m, c)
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
	f = 8706709
	goto d
e:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn4377(m, c)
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
func Fn4533(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4583(m *base.Module, l0 int32, l1 int32) {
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
func Fn4585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, d, n, e, o, p, q, f, r, s, g, h int32
	var t int32
	i = 13435352
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[49])) = j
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
		h = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		t = *(*int32)(unsafe.Add(a, _consts[49]))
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
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	if e == o {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	r = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = s + 16
	goto c
d:
	m.StepsLeft = b - 1
	Fn4648(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[49]))
		f = q
		goto e
	}
	m.StepsLeft = b
	return
}
func Fn4636(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, k, f, d, e, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[51]))
	if uint32(c) < 1073741824 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4469(m, 2, 8981314, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[53])) = uint8(i)
	j = 257
	*(*uint16)(unsafe.Add(b, _consts[54])) = uint16(j)
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, _consts[52]))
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
	l = Fn4991(m, k, e<<2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, _consts[51])) = e
		*(*int32)(unsafe.Add(b, _consts[52])) = l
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
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn4538(m, e)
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
	Fn4578(m, d, p, 303, 0)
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
	f = Fn4538(m, c)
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
func Fn4728(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, w, q, r, s, c, x, d, g, e, f, y, t, h int32
	var i, j, k, z, A, u, v, l, B, C int32
	n = *(*int32)(unsafe.Add(b, _consts[55]))
	if n != 0 {
		goto c
	}
	o = 30233424
	*(*int32)(unsafe.Add(b, _consts[55])) = o
	p = o
d:
	w = *(*int32)(unsafe.Add(b, uint32(p)))
	if w != 0 {
		goto e
	}
	B = 0
	*(*uint8)(unsafe.Add(b, _consts[56])) = uint8(B)
f:
	C = 1
	*(*uint8)(unsafe.Add(b, _consts[57])) = uint8(C)
a:
	m.StepsLeft = a
	return
c:
	p = n
	goto d
e:
	q = *(*int32)(unsafe.Add(b, _consts[55]))
	if q != 0 {
		goto g
	}
	r = 30233424
	*(*int32)(unsafe.Add(b, _consts[55])) = r
	s = r
h:
	m.StepsLeft = a - 1
	c = Fn17572(m, 14, s)
	b = m.M
	a = m.StepsLeft
	x = 1
	*(*uint16)(unsafe.Add(b, _consts[56])) = uint16(x)
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	g = 10623120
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
	f = Fn17670(m, e)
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
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[1]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[1]))))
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
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[1]))))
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
	e = Fn4984(m, l1+1)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[1]))))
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
func Fn4738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[1]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[1]))))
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
func Fn4765(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 13434420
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
	B = Fn17657(m, f+16, l0+16, r)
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
	Fn4471(m, g, 8906027, c+16)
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
	Fn4471(m, g, 8917021, c)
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
	l = 13433720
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
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4905(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn4782(m, e, 198, l0, e)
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
	n = *(*int32)(unsafe.Add(a, _consts[58]))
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
	t = Fn416(m, 13434048, c+12)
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
func Fn4911(m *base.Module, l0 int32) int32 {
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
	q = Fn4817(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	s = Fn4735(m, e, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	u = Fn4817(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	h = Fn17658(m, i, 92, w)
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
	d = Fn4984(m, f&-8+24)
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
	C = Fn4817(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(A)
	g = g + 1
	goto f
}
func Fn4913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, d, c, g, h, o, p, q, e, i, r, j, k int32
	l = *(*int32)(unsafe.Add(b, _consts[59]))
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
	q = *(*int32)(unsafe.Add(b, _consts[60]))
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
func Fn4979(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4933(m, 8722785)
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
	Fn4933(m, 8904535)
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
func Fn4980(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4933(m, 8722785)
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
	Fn4933(m, 8904535)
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
func Fn4981(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4933(m, 8722785)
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
	Fn4933(m, 8904535)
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
func Fn5143(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn17670(m, l1)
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
	l = Fn5135(m, l0, c)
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
func Fn5179(m *base.Module, l0 int32) int32 {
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
func Fn5182(m *base.Module, l0 int32) int32 {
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
	G = 8431190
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
	d = 12935008
	goto a
g:
	A = 8543946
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
	D = 8477778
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
	return 12934928
h:
	x = 8447472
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
	return 12934768
i:
	u = 8443540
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
	return 12934688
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
	return 12934848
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
func Fn5225(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, _consts[62]))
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
	h = *(*int32)(unsafe.Add(b, _consts[63]))
	if h == d {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[64]))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, _consts[64]))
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
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn5320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(a, _consts[62]))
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
	h = *(*int32)(unsafe.Add(a, _consts[62]))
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
	j = *(*int32)(unsafe.Add(a, _consts[65]))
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
func Fn5404(m *base.Module, l0 int32) {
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
func Fn5424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn5422(m, j, f, l2, l3)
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
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn5420(m, j, f, l2, l3)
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
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5474(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn5367(m, q, w, l1)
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
	t = Fn5367(m, s, y, l1)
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
func Fn5505(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, f, k, l, d, n, e int32
	var g int64
	_, _ = k, l
	m.StepsLeft = b - 1
	Fn6016(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[62]))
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
	k = 13436060
	l = 13436056
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	e = d ^ n
	*(*int32)(unsafe.Add(a, _consts[67])) = base.I32_rotl(e, int32(13))
	*(*int32)(unsafe.Add(a, _consts[66])) = e<<9 ^ base.I32_rotl(d, int32(26)) ^ e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (d*-957401248 | int32(uint32(d*-1640531525)>>27)) * 5
	goto c
}
func Fn5517(m *base.Module) {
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
	f = Fn17505(m, 13436240, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = f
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
	e = *(*int32)(unsafe.Add(b, _consts[14]))
	if e != 27 {
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn17505(m, 13436240, 8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = i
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
	q = Fn17498(m, 0, k, d+8)
	b = m.M
	a = m.StepsLeft
	r = *(*int64)(unsafe.Add(b, uint32(d)+8))
	s = base.I64_div_u_s(r, k)
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, _consts[68])) = base.I32_rotl(c+12, int32(24)) ^ 88867021
	*(*int32)(unsafe.Add(b, _consts[69])) = base.I32_wrap_i64(s) ^ 744192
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
	Fn5503(m, 8967846, c)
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
func Fn5548(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = 8595984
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
		C = 8702540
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
	at = Fn17663(m, ai, l1)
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
func Fn5662(m *base.Module, l0 int32) int32 {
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
	I = Fn6075(m, v, w)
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
	z = Fn5045(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if z < 0 {
		e = f
		goto a
	}
	A = z
i:
	m.StepsLeft = a - 1
	J = Fn6074(m, A, w)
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
	t = Fn5045(m, c, d+12)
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
	N = Fn5027(m, c, C)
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
	K = Fn5512(m, D, c, C)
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
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, j, k, v, L, w, h, l, n, x, N, y, e, z, o, p int32
	var A, O, B, i, q, r, C, P, D, f, c, Q, E, d, R, F int32
	var s, t, G, S, H, g, I, J, T, U, K, V, W int32
	u = 8624165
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
	z = 8584185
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
	c = Fn5687(m, 0, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	d = Fn5687(m, E, l5)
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
	T = *(*int32)(unsafe.Add(b, _consts[65]))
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
	V = *(*int32)(unsafe.Add(b, _consts[65]))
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
func Fn5732(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5792(m *base.Module, l0 int32) int32 {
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
	u = Fn5461(m, t)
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
func Fn5812(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[65]))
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
	n = *(*int32)(unsafe.Add(b, _consts[65]))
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
	t = *(*int32)(unsafe.Add(b, _consts[65]))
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
	p = *(*int32)(unsafe.Add(b, _consts[65]))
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
	r = *(*int32)(unsafe.Add(b, _consts[65]))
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
func Fn5873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = 8771741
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
	aj = Fn5994(m, l1, l2)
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
	k = 8925670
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
	bJ = Fn17663(m, a5, k)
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
	bR = Fn17663(m, bs, l1)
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
	bB = Fn17663(m, aG, l1)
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
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bS = Fn5031(m, l3, bR)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto u
	}
v:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	bV = Fn5125(m, bU)
	a = m.M
	b = m.StepsLeft
	if bV < 2 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3 != 0 {
		goto x
	}
	br = 8925670
y:
	m.StepsLeft = b - 1
	bs = Fn5118(m, bW, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		ae = 0
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	m.StepsLeft = b - 1
	bZ = Fn5118(m, bY, l2)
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
	k = 8925670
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
	bF = Fn17663(m, a0, k)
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
	bN = Fn17663(m, bn, l2)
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
	bx = Fn17663(m, aB, l2)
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
	bq = Fn5118(m, bT, l2)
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
func Fn5898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5826(m, l0, 8500828, 8615007)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
o:
	m.StepsLeft = b - 1
	y = Fn5895(m, l0)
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
	Fn5826(m, l0, 8500828, 8914950)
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
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn5477(m, l1, l2)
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
	c = Fn5512(m, O, j, -1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[65]))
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
	u = 8638543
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
	x = 8651226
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
	A = 8887008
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
	E = 8891281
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
	Y = Fn5031(m, X, l2)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto h
	}
	K = d
C:
	m.StepsLeft = a - 1
	Z = Fn5989(m, 15)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5849(m, l0, 1714, K, Z, L, c, L)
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
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, n, e, f, g, o, p, q, r int32
	h = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn5490(m, f, g, e, 17, 0)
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
func Fn5993(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[65]))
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
	j = *(*int32)(unsafe.Add(b, _consts[65]))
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
	h = *(*int32)(unsafe.Add(b, _consts[65]))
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
func Fn5995(m *base.Module, l0 int32) int32 {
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
	e = Fn5028(m, l0)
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
func Fn6011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6020(m *base.Module, l0 int32, l1 int32) {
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
		h = 8640408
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
	h = 8682433
n:
	a = h
a:
	d = 0
	*(*int32)(unsafe.Add(e, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(e, uint32(c))) = a
	m.StepsLeft = b - 1
	Fn6021(m, l0, 8, l1, f, d, d, d, d, 8958794, c)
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
	a = 8595692
	goto a
bo:
	a = 8399234
	goto a
bn:
	a = 8650079
	goto a
bm:
	a = 8650108
	goto a
bl:
	a = 8603279
	goto a
bk:
	a = 8730023
	goto a
bj:
	a = 8725098
	goto a
bi:
	a = 8450330
	goto a
bh:
	a = 8522360
	goto a
bg:
	a = 8596965
	goto a
bf:
	a = 8419980
	goto a
be:
	a = 8522438
	goto a
bd:
	a = 8522165
	goto a
bc:
	a = 8520994
	goto a
bb:
	a = 8391049
	goto a
ba:
	a = 8604296
	goto a
a9:
	a = 8420293
	goto a
a8:
	a = 8469667
	goto a
a7:
	a = 8604703
	goto a
a6:
	a = 8591417
	goto a
a5:
	a = 8680151
	goto a
a4:
	a = 8664503
	goto a
a3:
	a = 8719409
	goto a
a2:
	a = 8468811
	goto a
a1:
	a = 8566140
	goto a
a0:
	a = 8721941
	goto a
aZ:
	a = 8389915
	goto a
aY:
	a = 8393648
	goto a
aX:
	a = 8723291
	goto a
aW:
	a = 8701827
	goto a
aV:
	a = 8703234
	goto a
aU:
	a = 8677523
	goto a
aT:
	a = 8520654
	goto a
aS:
	a = 8393435
	goto a
aR:
	a = 8701851
	goto a
aQ:
	a = 8591344
	goto a
aP:
	a = 8619463
	goto a
aO:
	a = 8611311
	goto a
aN:
	a = 8485371
	goto a
aM:
	a = 8494929
	goto a
aL:
	a = 8393774
	goto a
aK:
	a = 8520291
	goto a
aJ:
	a = 8597924
	goto a
aI:
	a = 8468759
	goto a
aH:
	a = 8680428
	goto a
aG:
	a = 8468932
	goto a
aF:
	a = 8461642
	goto a
aE:
	a = 8521649
	goto a
aD:
	a = 8744567
	goto a
aC:
	a = 8491761
	goto a
aB:
	a = 8739727
	goto a
aA:
	a = 8392557
	goto a
az:
	a = 8682624
	goto a
ay:
	a = 8515870
	goto a
ax:
	a = 8677144
	goto a
aw:
	a = 8741210
	goto a
av:
	a = 8523411
	goto a
q:
	a = 8529190
	goto a
y:
	a = 8627724
	goto a
at:
	a = 8391080
	goto a
as:
	a = 8498015
	goto a
d:
	a = 8437697
	goto a
ar:
	a = 8744832
	goto a
af:
	a = 8627385
	goto a
aq:
	a = 8619562
	goto a
ap:
	a = 8572871
	goto a
ak:
	a = 8603896
	goto a
aj:
	a = 8745549
	goto a
m:
	a = 8437966
	goto a
l:
	a = 8389935
	goto a
ac:
	a = 8921323
	goto a
ad:
	a = 8670633
	goto a
z:
	a = 8936806
	goto a
A:
	a = 8925370
	goto a
ab:
	a = 8924347
	goto a
aa:
	a = 8707348
	goto a
S:
	a = 8725276
	goto a
v:
	a = 8924364
	goto a
ag:
	a = 8664913
	goto a
P:
	a = 8724814
	goto a
O:
	a = 8732529
	goto a
Q:
	a = 8731477
	goto a
ao:
	a = 8724446
	goto a
R:
	a = 8448604
	goto a
au:
	a = 8448744
	goto a
ah:
	a = 8724739
	goto a
Z:
	a = 8924334
	goto a
u:
	a = 8448683
	goto a
N:
	a = 8724893
	goto a
M:
	a = 8724931
	goto a
W:
	a = 8724776
	goto a
L:
	a = 8724853
	goto a
K:
	a = 8566438
	goto a
V:
	a = 8566398
	goto a
J:
	a = 8566356
	goto a
an:
	a = 8717449
	goto a
ai:
	a = 8732413
	goto a
I:
	a = 8566840
	goto a
H:
	a = 8656370
	goto a
U:
	a = 8671166
	goto a
G:
	a = 8669907
	goto a
ae:
	a = 8903013
	goto a
Y:
	a = 8621279
	goto a
X:
	a = 8621430
	goto a
T:
	a = 8434907
	goto a
F:
	a = 8724996
	goto a
E:
	a = 8724966
	goto a
C:
	a = 8488935
	goto a
D:
	a = 8725072
	goto a
al:
	a = 8448641
	goto a
B:
	a = 8725043
	goto a
am:
	a = 8543133
	goto a
x:
	a = 8924389
	goto a
w:
	a = 8670291
	goto a
t:
	a = 8617832
	goto a
s:
	a = 8617802
	goto a
r:
	a = 8437911
	goto a
j:
	a = 8521974
	goto a
p:
	a = 8641277
	goto a
o:
	a = 8640443
	goto a
bq:
	m.StepsLeft = b
	return
}
func Fn6128(m *base.Module, l0 int32, l1 int32) {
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
					Fn5509(m, e, 0)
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
func Fn6140(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6144(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6154(m *base.Module, l0 int32) {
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
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8636495
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8427086
	m.StepsLeft = a - 1
	Fn1401(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8868398
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8573379
	m.StepsLeft = a - 1
	Fn1401(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[70]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8573418
	m.StepsLeft = a - 1
	Fn1401(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(c))) = 8484287
	m.StepsLeft = a - 1
	Fn1401(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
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
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[62]))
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
	i = Fn5028(m, 8702540)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	m.StepsLeft = b - 1
	l = Fn5028(m, 8595984)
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
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn17415(m, 0, l0, 8756533, a+16)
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
	Fn17415(m, 0, 2, 8514042, a)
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
	Fn17415(m, 0, l0, 8756556, a+32)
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
func Fn6334(m *base.Module, l0 int32, l1 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var b, n, f, j, k, g, c, o, d int32
	var p, l, h, i int64
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		d = b
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(p) < uint64(l1) {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < 2 {
		c = f
		goto b
	}
	l = base.I64_extend_i32_u(j)
	k = f
	h = l
	i = l<<2 - 4
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(int64(uint64(l1)>>(uint(i)%64)))&15<<2)))
	if g == 0 {
		c = g
		goto b
	}
	if 2 < uint64(h) {
		k = g
		h = h - 1
		i = i - 4
		goto c
	}
	c = g
b:
	if c == 0 {
		d = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(l1)&15<<2)))
	d = o
a:
	m.StepsLeft = e
	return d
}
func Fn6367(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, k, c, l, n, o, h, d, p, e, q, i, j int32
	f = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = f
	m.StepsLeft = b - 1
	g = Fn11718(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	if g != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	h = o
	d = f
c:
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11720(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	i = base.B2i32(q != e)
	j = e
e:
	*(*int32)(unsafe.Add(a, _consts[73])) = base.B2i32(j != 0) & i
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn6203(m, 3096, 3097)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	h = c
	d = n
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3101
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3100
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3098
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3099
	goto g
d:
	i = 1
	j = d
	goto e
}
func Fn6376(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, e, j, k, l, n, o, c int32
	d = *(*int32)(unsafe.Add(a, _consts[71]))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[74])) = l0
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn6210(m, h, 3107)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	if l0 < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	goto c
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6205(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Fn6234(m, k, 3108)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	Fn11720(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	m.StepsLeft = b
	return
}
func Fn6486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, f, l, n, o, p, d, i, q, j, r, k, s, g int32
	e = 0
	if l1 < e {
		g = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = int32(uint32(l1) >> 5)
	if h <= c {
		goto c
	}
d:
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = r + c<<2
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = int32(int64(s) | int64(j<<(uint(l1)%32)))
	g = j
a:
	m.StepsLeft = b
	return g
c:
	f = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l <= c {
		goto e
	}
	d = h
f:
	if c < d {
		goto b
	}
	i = (f - d) << 2
	if i == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, q+d<<2, int32(0), i)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto d
e:
	m.StepsLeft = b - 1
	n = Fn6469(m, l0, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if n == 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = p
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, g, h, d, k, e, l, n, o, p, q, f int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto b
	}
	g = -1
	h = c + 12
	m.StepsLeft = a - 1
	d = Fn6551(m, h, 0, l2, g, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < d {
		goto d
	}
e:
	f = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	p = Fn6551(m, c+12, l1, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = p
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn11706(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	n = Fn6551(m, h, c+8, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	goto e
}
func Fn6594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, b, i, d, j, e, f, k, l, r, s int32
	var n, g, o, h, p int64
	q = m.G0
	b = q - 16
	m.G0 = b
	n = base.I64_extend_i32_s(l1)
	if 0 <= l1 {
		i = 8
		g = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = i - 1
			*(*uint8)(unsafe.Add(c, uint32(d+(b+8)))) = uint8(g)
			o = int64(uint64(g) >> 8)
			if o != 0 {
				i = d
				g = o
				continue
			}
			break
			break
		}
		f = d
		k = 2
	} else {
		j = 8
		h = 0 - n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = j - 1
			*(*uint8)(unsafe.Add(c, uint32(e+(b+8)))) = uint8(h)
			p = int64(uint64(h) >> 8)
			if base.B2i32(p == 0) == 0 {
				j = e
				h = p
				continue
			}
			break
			break
		}
		f = e
		k = 258
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = k
	l = 8
	m.StepsLeft = a - 1
	r = Fn6385(m, l0, b+l+f, l-f)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return r
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, c, s, t, d, k, e, l, f, u, n, o, g, h, v int32
	var p, w, q, x, y, z, i int32
	j = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	m.StepsLeft = a - 1
	s = Fn6693(m, l0, l1, c+12, j, 4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		i = j
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(k) <= uint32(d) {
		goto d
	}
	h = d
e:
	if uint32(k) <= uint32(h) {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(y+h))) = uint8(z)
	i = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		g = e
		goto c
	}
	l = d
	f = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if u == 0 {
		g = f
		goto c
	}
	n = 1
	o = l - n
	if o != 0 {
		l = o
		f = f + n
		goto g
	}
	g = d + e
c:
	h = g - e
	goto e
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, p, 8622669)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 128, q, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = p
	goto b
}
func Fn6763(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var f, g, b, h, i, j, k, l, n, r, o, s, t, p, c, q int32
	var e int32
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if f < 0 {
		e = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l1
	h = f
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = g + h&255<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if j&32 != 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if s&775 == 0 {
		goto f
	}
b:
	c = b + 1
c:
	q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= q {
		b = c
		h = q
		goto d
	}
	e = c
a:
	m.StepsLeft = d
	return e
e:
	k = b + 2
	l = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if l < 0 {
		c = k
		goto c
	}
	n = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g+l<<(uint(n)%32)))))
	if r&8 != 0 {
		goto g
	}
	o = k
h:
	c = o
	goto c
g:
	o = b + n
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if base.B2i32(t == p)|base.B2i32(j&4096 == p) != 0 {
		e = b
		goto a
	}
	goto b
	goto b
}
func Fn6821(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, e, i, j, k, g, l, n, o, d int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	f = -1
	if l1 == 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(30 < uint32(e))|int32(1)<<(uint(e)%32)&706998271 != 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	g = Fn6786(m, b+12, j, k, i|4096, 8192)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g < 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = o
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
}
func Fn6840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, e, o, f, p, q, r, g, s, t, u int32
	var v, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		f = c
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn8229(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8427674)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 524294, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	g = Fn8234(m, q, f, r, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g|c != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn8230(m, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = h
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
d:
	i = base.B2i32(g != 0)
	goto e
}
func Fn6860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, c, j, v, k, f, l, w, n, o, g, x, y, p, h int32
	var q, z, r, s, i, A, B, t, C, D, E, F, G, d int32
	e = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	j = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	v = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if v == e {
		goto e
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		goto c
	}
	f = l0
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn17663(m, 8602192, l)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto g
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto f
	}
c:
	g = 0
h:
	if g == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6674(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		d = e
		goto a
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto d
	}
	h = l0
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8566060, q)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	r = h + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		h = r
		q = s
		goto i
	}
d:
	i = 0
k:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6674(m, i, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(t))) = C
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = D
	E = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = F
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	d = 1
	goto a
g:
	g = f
	goto h
b:
	m.StepsLeft = a
	return 0
j:
	i = h
	goto k
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, k, l, n, f, o, p, q, r, s, t, u int32
	var v, w, g, c int32
	if l3 != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	l = Fn6471(m, k, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	f = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn6471(m, p, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = 0
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn6471(m, t, 12935240)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = 0
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = g
	c = g
b:
	m.StepsLeft = a
	return c
c:
	d = l2
	goto d
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8491181)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
}
func Fn6951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, fh, b0, fi, c, T, U, fj, fk, n, o, h, aZ, a0, b1, b2 int32
	var x, y, b3, b4, a1, b5, b6, a2, b7, b8, b9, ca, cb, a3, fl, cc int32
	var cd, a4, ce, a5, cf, cg, ch, ci, cj, V, ck, fm, W, cl, cm, a6 int32
	var a7, X, cn, co, fn, Y, cp, cq, fo, Z, cr, cs, ct, cu, z, cv int32
	var fp, aa, cw, a8, a9, ab, cx, cy, fq, ac, cz, cA, fr, ad, cB, cC int32
	var cD, A, ba, fs, bb, cE, ft, d, ae, af, fu, fv, p, q, i, bc int32
	var bd, cF, cG, B, C, cH, cI, be, cJ, cK, bf, cL, cM, cN, cO, cP int32
	var bg, fw, cQ, cR, bh, cS, bi, cT, cU, cV, cW, cX, ag, cY, fx, ah int32
	var cZ, c0, bj, bk, ai, c1, c2, fy, aj, c3, c4, fz, ak, c5, c6, c7 int32
	var c8, D, c9, fA, al, da, bl, bm, am, db, dc, fB, an, dd, de, fC int32
	var ao, df, dg, dh, E, bn, fD, bo, di, fE, e, ap, aq, fF, fG, r int32
	var s, j, bp, bq, dj, dk, F, G, dl, dm, br, dn, do, bs, dp, dq int32
	var dr, ds, dt, bt, fH, du, dv, bu, dw, bv, dx, dy, dz, dA, dB, ar int32
	var dC, fI, as, dD, dE, bw, bx, at, dF, dG, fJ, au, dH, dI, fK, av int32
	var dJ, dK, dL, dM, H, dN, fL, aw, dO, by, bz, ax, dP, dQ, fM, ay int32
	var dR, dS, fN, az, dT, dU, dV, I, bA, fO, bB, dW, fP, f, aA, aB int32
	var fQ, fR, t, u, k, bC, bD, dX, dY, J, K, dZ, d0, bE, d1, d2 int32
	var bF, d3, d4, d5, d6, d7, bG, fS, d8, d9, bH, ea, bI, eb, ec, ed int32
	var ee, ef, aC, eg, fT, aD, eh, ei, bJ, bK, aE, ej, ek, fU, aF, el int32
	var em, fV, aG, en, eo, ep, eq, L, er, fW, aH, es, bL, bM, aI, et int32
	var eu, fX, aJ, ev, ew, fY, aK, ex, ey, ez, N, bN, aL, fZ, eA, f0 int32
	var g, aM, aN, f1, f2, v, w, l, bO, bP, eB, eC, O, P, eD, eE int32
	var bQ, eF, eG, bR, eH, eI, eJ, eK, eL, bS, f3, eM, eN, bT, eO, bU int32
	var eP, eQ, eR, eS, eT, aO, eU, f4, aP, eV, eW, bV, bW, aQ, eX, eY int32
	var f5, aR, eZ, e0, f6, aS, e1, e2, e3, e4, Q, e5, f7, aT, e6, bX int32
	var bY, aU, e7, e8, f8, aV, e9, fa, f9, aW, fb, fc, fd, R, bZ, fe int32
	var S, ff, ga, fg, aX, gb, gc, gd, ge int32
	aY = 0
	fh = 12972616
	if l0 != 0 {
		goto r
	}
	b0 = aY
s:
	if b0 == 0 {
		goto t
	}
	fi = m.G0
	c = fi - 16
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if fj&4 == 0 {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		goto w
	}
	h = o
x:
	if h <= 0 {
		V = aY
		goto y
	}
	aZ = U
	a0 = T
	b1 = h
	b2 = aY
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	b3 = x ^ y
	b4 = 31
	a1 = (x - y ^ y | b3 ^ x) >> (uint(b4) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	b5 = -1
	b6 = a1 ^ b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	a2 = (y ^ (x ^ (y - x) | b3)) >> (uint(b4) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	b7 = a2 ^ b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	b8 = 1
	b9 = b7&(a1|b2&b6) | a2&b8
	ca = 4
	cb = b1 - b8
	if cb != 0 {
		aZ = aZ + ca
		a0 = a0 + ca
		b1 = cb
		b2 = b9
		goto z
	}
	V = b9
y:
	if n <= o {
		z = V
		goto h
	}
	ck = n - h
	if ck&1 != 0 {
		goto A
	}
	a6 = V
	a7 = h
B:
	if ck == 1 {
		z = a6
		goto h
	}
	X = U + a7<<2
	cn = n - a7
	co = a6
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	if fn != 0 {
		goto D
	}
	Y = -1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	cp = -1
	cq = Y ^ cp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	fo = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if fo != 0 {
		goto F
	}
	Z = cp
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	cr = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	cs = 1
	ct = cr&cs | Z&(cq&cs|co&Y)
	cu = cn - 2
	if cu != 0 {
		X = X + 8
		cn = cu
		co = ct
		goto C
	}
	z = ct
h:
	if o <= n {
		A = z
		goto a
	}
	cv = o - h
	if cv&1 != 0 {
		goto H
	}
	a8 = h
	a9 = z
I:
	if cv == 1 {
		A = a9
		goto a
	}
	ab = T + a8<<2
	cx = o - a8
	cy = a9
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fq != 0 {
		goto K
	}
	ac = -1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	cz = -1
	cA = ac ^ cz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	fr = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fr != 0 {
		goto M
	}
	ad = cz
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cB = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB
	cC = cB | ad&(cA|cy&ac)
	cD = cx - 2
	if cD != 0 {
		ab = ab + 8
		cx = cD
		cy = cC
		goto J
	}
	A = cC
a:
	ba = A
i:
	if ba == 0 {
		S = 3220
		goto b
	}
	fs = 12972636
	bb = 0
	if l0 != 0 {
		goto O
	}
	cE = bb
P:
	if cE == 0 {
		goto Q
	}
	ft = m.G0
	d = ft - 16
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, _consts[80]))
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fu&4 == 0 {
		goto R
	}
S:
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < q {
		goto T
	}
	i = q
U:
	if i <= 0 {
		ag = bb
		goto V
	}
	bc = af
	bd = ae
	cF = i
	cG = bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	C = *(*int32)(unsafe.Add(a, uint32(bd)))
	cH = B ^ C
	cI = 31
	be = (B - C ^ C | cH ^ B) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	cJ = -1
	cK = be ^ cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cK
	bf = (C ^ (B ^ (C - B) | cH)) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	cL = bf ^ cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cL
	cM = 1
	cN = cL&(be|cG&cK) | bf&cM
	cO = 4
	cP = cF - cM
	if cP != 0 {
		bc = bc + cO
		bd = bd + cO
		cF = cP
		cG = cN
		goto W
	}
	ag = cN
V:
	if p <= q {
		D = ag
		goto j
	}
	cY = p - i
	if cY&1 != 0 {
		goto X
	}
	bj = ag
	bk = i
Y:
	if cY == 1 {
		D = bj
		goto j
	}
	ai = af + bk<<2
	c1 = p - bk
	c2 = bj
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fy != 0 {
		goto aa
	}
	aj = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	c3 = -1
	c4 = aj ^ c3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c4
	fz = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if fz != 0 {
		goto ac
	}
	ak = c3
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	c5 = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c5
	c6 = 1
	c7 = c5&c6 | ak&(c4&c6|c2&aj)
	c8 = c1 - 2
	if c8 != 0 {
		ai = ai + 8
		c1 = c8
		c2 = c7
		goto Z
	}
	D = c7
j:
	if q <= p {
		E = D
		goto c
	}
	c9 = q - i
	if c9&1 != 0 {
		goto ae
	}
	bl = i
	bm = D
af:
	if c9 == 1 {
		E = bm
		goto c
	}
	am = ae + bl<<2
	db = q - bl
	dc = bm
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)))
	if fB != 0 {
		goto ah
	}
	an = -1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dd = -1
	de = an ^ dd
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	fC = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if fC != 0 {
		goto aj
	}
	ao = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	df = ao ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = df
	dg = df | ao&(de|dc&an)
	dh = db - 2
	if dh != 0 {
		am = am + 8
		db = dh
		dc = dg
		goto ag
	}
	E = dg
c:
	bn = E
k:
	if bn == 0 {
		S = 3221
		goto b
	}
	fD = 12972656
	bo = 0
	if l0 != 0 {
		goto al
	}
	di = bo
am:
	if di == 0 {
		goto an
	}
	fE = m.G0
	e = fE - 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, _consts[83]))
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if fF&4 == 0 {
		goto ao
	}
ap:
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < s {
		goto aq
	}
	j = s
ar:
	if j <= 0 {
		ar = bo
		goto as
	}
	bp = aq
	bq = ap
	dj = j
	dk = bo
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	dl = F ^ G
	dm = 31
	br = (F - G ^ G | dl ^ F) >> (uint(dm) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = br
	dn = -1
	do = br ^ dn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	bs = (G ^ (F ^ (G - F) | dl)) >> (uint(dm) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	dp = bs ^ dn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dp
	dq = 1
	dr = dp&(br|dk&do) | bs&dq
	ds = 4
	dt = dj - dq
	if dt != 0 {
		bp = bp + ds
		bq = bq + ds
		dj = dt
		dk = dr
		goto at
	}
	ar = dr
as:
	if r <= s {
		H = ar
		goto l
	}
	dC = r - j
	if dC&1 != 0 {
		goto au
	}
	bw = ar
	bx = j
av:
	if dC == 1 {
		H = bw
		goto l
	}
	at = aq + bx<<2
	dF = r - bx
	dG = bw
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if fJ != 0 {
		goto ax
	}
	au = -1
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	dH = -1
	dI = au ^ dH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dI
	fK = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if fK != 0 {
		goto az
	}
	av = dH
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	dJ = av ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dJ
	dK = 1
	dL = dJ&dK | av&(dI&dK|dG&au)
	dM = dF - 2
	if dM != 0 {
		at = at + 8
		dF = dM
		dG = dL
		goto aw
	}
	H = dL
l:
	if s <= r {
		I = H
		goto d
	}
	dN = s - j
	if dN&1 != 0 {
		goto aB
	}
	by = j
	bz = H
aC:
	if dN == 1 {
		I = bz
		goto d
	}
	ax = ap + by<<2
	dP = s - by
	dQ = bz
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fM != 0 {
		goto aE
	}
	ay = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	dR = -1
	dS = ay ^ dR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dS
	fN = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if fN != 0 {
		goto aG
	}
	az = dR
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	dT = az ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dT
	dU = dT | az&(dS|dQ&ay)
	dV = dP - 2
	if dV != 0 {
		ax = ax + 8
		dP = dV
		dQ = dU
		goto aD
	}
	I = dU
d:
	bA = I
m:
	if bA == 0 {
		S = 3222
		goto b
	}
	fO = 12972676
	bB = 0
	if l0 != 0 {
		goto aI
	}
	dW = bB
aJ:
	if dW == 0 {
		goto aK
	}
	fP = m.G0
	f = fP - 16
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if fQ&4 == 0 {
		goto aL
	}
aM:
	t = *(*int32)(unsafe.Add(a, _consts[88]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < u {
		goto aN
	}
	k = u
aO:
	if k <= 0 {
		aC = bB
		goto aP
	}
	bC = aB
	bD = aA
	dX = k
	dY = bB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bC)))
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	dZ = J ^ K
	d0 = 31
	bE = (J - K ^ K | dZ ^ J) >> (uint(d0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bE
	d1 = -1
	d2 = bE ^ d1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d2
	bF = (K ^ (J ^ (K - J) | dZ)) >> (uint(d0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bF
	d3 = bF ^ d1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d3
	d4 = 1
	d5 = d3&(bE|dY&d2) | bF&d4
	d6 = 4
	d7 = dX - d4
	if d7 != 0 {
		bC = bC + d6
		bD = bD + d6
		dX = d7
		dY = d5
		goto aQ
	}
	aC = d5
aP:
	if t <= u {
		L = aC
		goto n
	}
	eg = t - k
	if eg&1 != 0 {
		goto aR
	}
	bJ = aC
	bK = k
aS:
	if eg == 1 {
		L = bJ
		goto n
	}
	aE = aB + bK<<2
	ej = t - bK
	ek = bJ
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fU != 0 {
		goto aU
	}
	aF = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	el = -1
	em = aF ^ el
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = em
	fV = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if fV != 0 {
		goto aW
	}
	aG = el
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	en = aG ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = en
	eo = 1
	ep = en&eo | aG&(em&eo|ek&aF)
	eq = ej - 2
	if eq != 0 {
		aE = aE + 8
		ej = eq
		ek = ep
		goto aT
	}
	L = ep
n:
	if u <= t {
		N = L
		goto e
	}
	er = u - k
	if er&1 != 0 {
		goto aY
	}
	bL = k
	bM = L
aZ:
	if er == 1 {
		N = bM
		goto e
	}
	aI = aA + bL<<2
	et = u - bL
	eu = bM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fX != 0 {
		goto a1
	}
	aJ = -1
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	ev = -1
	ew = aJ ^ ev
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ew
	fY = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if fY != 0 {
		goto a3
	}
	aK = ev
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	ex = aK ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ex
	ey = ex | aK&(ew|eu&aJ)
	ez = et - 2
	if ez != 0 {
		aI = aI + 8
		et = ez
		eu = ey
		goto a0
	}
	N = ey
e:
	bN = N
o:
	if bN == 0 {
		S = 3223
		goto b
	}
	aL = 0
	fZ = 12972696
	if l0 != 0 {
		goto a5
	}
	eA = aL
a6:
	if eA == 0 {
		goto a7
	}
	f0 = m.G0
	g = f0 - 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, _consts[89]))
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if f1&4 == 0 {
		goto a8
	}
a9:
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v < w {
		goto ba
	}
	l = w
bb:
	if l <= 0 {
		aO = aL
		goto bc
	}
	bO = aN
	bP = aM
	eB = l
	eC = aL
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = *(*int32)(unsafe.Add(a, uint32(bP)))
	eD = O ^ P
	eE = 31
	bQ = (O - P ^ P | eD ^ O) >> (uint(eE) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bQ
	eF = -1
	eG = bQ ^ eF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eG
	bR = (P ^ (O ^ (P - O) | eD)) >> (uint(eE) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bR
	eH = bR ^ eF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eH
	eI = 1
	eJ = eH&(bQ|eC&eG) | bR&eI
	eK = 4
	eL = eB - eI
	if eL != 0 {
		bO = bO + eK
		bP = bP + eK
		eB = eL
		eC = eJ
		goto bd
	}
	aO = eJ
bc:
	if v <= w {
		Q = aO
		goto p
	}
	eU = v - l
	if eU&1 != 0 {
		goto be
	}
	bV = aO
	bW = l
bf:
	if eU == 1 {
		Q = bV
		goto p
	}
	aQ = aN + bW<<2
	eX = v - bW
	eY = bV
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f5 != 0 {
		goto bh
	}
	aR = -1
bi:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	eZ = -1
	e0 = aR ^ eZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e0
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if f6 != 0 {
		goto bj
	}
	aS = eZ
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	e1 = aS ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e1
	e2 = 1
	e3 = e1&e2 | aS&(e0&e2|eY&aR)
	e4 = eX - 2
	if e4 != 0 {
		aQ = aQ + 8
		eX = e4
		eY = e3
		goto bg
	}
	Q = e3
p:
	if w <= v {
		R = Q
		goto f
	}
	e5 = w - l
	if e5&1 != 0 {
		goto bl
	}
	bX = l
	bY = Q
bm:
	if e5 == 1 {
		R = bY
		goto f
	}
	aU = aM + bX<<2
	e7 = w - bX
	e8 = bY
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if f8 != 0 {
		goto bo
	}
	aV = -1
bp:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV
	e9 = -1
	fa = aV ^ e9
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	f9 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if f9 != 0 {
		goto bq
	}
	aW = e9
br:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aW
	fb = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fb
	fc = fb | aW&(fa|e8&aV)
	fd = e7 - 2
	if fd != 0 {
		aU = aU + 8
		e7 = fd
		e8 = fc
		goto bn
	}
	R = fc
f:
	bZ = R
q:
	if bZ != 0 {
		goto bs
	}
	fe = 3224
bt:
	S = fe
b:
	if S != 0 {
		goto bu
	}
	ff = 12973044
bv:
	if l3 == 0 {
		goto bw
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fg = ga
bx:
	m.StepsLeft = b - 1
	aX = Fn8015(m, fg, 0, ff)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto g
	}
	if aX != 0 {
		goto by
	}
bz:
	m.StepsLeft = b
	return 0
r:
	b0 = fh
	goto s
t:
	ba = base.B2i32(l0 == 0) - 0
	goto i
bA:
	a3 = *(*int32)(unsafe.Add(a, _consts[79]))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = a3 - fl
	if cc != 0 {
		A = cc
		goto a
	}
	cd = a3<<2 - 4
	a4 = cd + T
	ce = a3 + 1
	a5 = U + cd
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = ce - 1
	if cf <= 0 {
		goto bC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	ci = 4
	if ch == cg {
		a4 = a4 - ci
		ce = cf
		a5 = a5 - ci
		goto bB
	}
	if uint32(cg) < uint32(ch) {
		goto bD
	}
	cj = -1
bE:
	A = cj
	goto a
u:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fk&4 == 0 {
		goto bA
	}
	goto v
w:
	h = n
	goto x
bC:
	ba = 0
	goto i
bD:
	cj = 1
	goto bE
A:
	fm = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	if fm != 0 {
		goto bF
	}
	W = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	cl = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = 1
	a6 = cl&cm | W&V
	a7 = h + cm
	goto B
bF:
	W = 0
	goto bG
D:
	Y = 0
	goto E
F:
	Z = 0
	goto G
H:
	fp = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	if fp != 0 {
		goto bH
	}
	aa = -1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	cw = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	a8 = h + 1
	a9 = cw | aa&z
	goto I
bH:
	aa = 0
	goto bI
K:
	ac = 0
	goto L
M:
	ad = 0
	goto N
O:
	cE = fs
	goto P
Q:
	bn = base.B2i32(l0 == 0) - 0
	goto k
bJ:
	bg = *(*int32)(unsafe.Add(a, _consts[82]))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = bg - fw
	if cQ != 0 {
		E = cQ
		goto c
	}
	cR = bg<<2 - 4
	bh = cR + ae
	cS = bg + 1
	bi = af + cR
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS - 1
	if cT <= 0 {
		goto bL
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	cW = 4
	if cV == cU {
		bh = bh - cW
		cS = cT
		bi = bi - cW
		goto bK
	}
	if uint32(cU) < uint32(cV) {
		goto bM
	}
	cX = -1
bN:
	E = cX
	goto c
R:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fv&4 == 0 {
		goto bJ
	}
	goto S
T:
	i = p
	goto U
bL:
	bn = 0
	goto k
bM:
	cX = 1
	goto bN
X:
	fx = *(*int32)(unsafe.Add(a, uint32(af+i<<2)))
	if fx != 0 {
		goto bO
	}
	ah = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cZ = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	c0 = 1
	bj = cZ&c0 | ah&ag
	bk = i + c0
	goto Y
bO:
	ah = 0
	goto bP
aa:
	aj = 0
	goto ab
ac:
	ak = 0
	goto ad
ae:
	fA = *(*int32)(unsafe.Add(a, uint32(ae+i<<2)))
	if fA != 0 {
		goto bQ
	}
	al = -1
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	da = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = da
	bl = i + 1
	bm = da | al&D
	goto af
bQ:
	al = 0
	goto bR
ah:
	an = 0
	goto ai
aj:
	ao = 0
	goto ak
al:
	di = fD
	goto am
an:
	bA = base.B2i32(l0 == 0) - 0
	goto m
bS:
	bt = *(*int32)(unsafe.Add(a, _consts[85]))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = bt - fH
	if du != 0 {
		I = du
		goto d
	}
	dv = bt<<2 - 4
	bu = dv + ap
	dw = bt + 1
	bv = aq + dv
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = dw - 1
	if dx <= 0 {
		goto bU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	dz = *(*int32)(unsafe.Add(a, uint32(bv)))
	dA = 4
	if dz == dy {
		bu = bu - dA
		dw = dx
		bv = bv - dA
		goto bT
	}
	if uint32(dy) < uint32(dz) {
		goto bV
	}
	dB = -1
bW:
	I = dB
	goto d
ao:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fG&4 == 0 {
		goto bS
	}
	goto ap
aq:
	j = r
	goto ar
bU:
	bA = 0
	goto m
bV:
	dB = 1
	goto bW
au:
	fI = *(*int32)(unsafe.Add(a, uint32(aq+j<<2)))
	if fI != 0 {
		goto bX
	}
	as = -1
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	dD = as ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dD
	dE = 1
	bw = dD&dE | as&ar
	bx = j + dE
	goto av
bX:
	as = 0
	goto bY
ax:
	au = 0
	goto ay
az:
	av = 0
	goto aA
aB:
	fL = *(*int32)(unsafe.Add(a, uint32(ap+j<<2)))
	if fL != 0 {
		goto bZ
	}
	aw = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	dO = aw ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dO
	by = j + 1
	bz = dO | aw&H
	goto aC
bZ:
	aw = 0
	goto b0
aE:
	ay = 0
	goto aF
aG:
	az = 0
	goto aH
aI:
	dW = fO
	goto aJ
aK:
	bN = base.B2i32(l0 == 0) - 0
	goto o
b1:
	bG = *(*int32)(unsafe.Add(a, _consts[88]))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = bG - fS
	if d8 != 0 {
		N = d8
		goto e
	}
	d9 = bG<<2 - 4
	bH = d9 + aA
	ea = bG + 1
	bI = aB + d9
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = ea - 1
	if eb <= 0 {
		goto b3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	ed = *(*int32)(unsafe.Add(a, uint32(bI)))
	ee = 4
	if ed == ec {
		bH = bH - ee
		ea = eb
		bI = bI - ee
		goto b2
	}
	if uint32(ec) < uint32(ed) {
		goto b4
	}
	ef = -1
b5:
	N = ef
	goto e
aL:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fR&4 == 0 {
		goto b1
	}
	goto aM
aN:
	k = t
	goto aO
b3:
	bN = 0
	goto o
b4:
	ef = 1
	goto b5
aR:
	fT = *(*int32)(unsafe.Add(a, uint32(aB+k<<2)))
	if fT != 0 {
		goto b6
	}
	aD = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	eh = aD ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eh
	ei = 1
	bJ = eh&ei | aD&aC
	bK = k + ei
	goto aS
b6:
	aD = 0
	goto b7
aU:
	aF = 0
	goto aV
aW:
	aG = 0
	goto aX
aY:
	fW = *(*int32)(unsafe.Add(a, uint32(aA+k<<2)))
	if fW != 0 {
		goto b8
	}
	aH = -1
b9:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	es = aH ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = es
	bL = k + 1
	bM = es | aH&L
	goto aZ
b8:
	aH = 0
	goto b9
a1:
	aJ = 0
	goto a2
a3:
	aK = 0
	goto a4
a5:
	eA = fZ
	goto a6
a7:
	bZ = base.B2i32(l0 == 0) - 0
	goto q
ca:
	bS = *(*int32)(unsafe.Add(a, _consts[91]))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = bS - f3
	if eM != 0 {
		R = eM
		goto f
	}
	eN = bS<<2 - 4
	bT = eN + aM
	eO = bS + 1
	bU = aN + eN
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = eO - 1
	if eP <= 0 {
		goto cc
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	eR = *(*int32)(unsafe.Add(a, uint32(bU)))
	eS = 4
	if eR == eQ {
		bT = bT - eS
		eO = eP
		bU = bU - eS
		goto cb
	}
	if uint32(eQ) < uint32(eR) {
		goto cd
	}
	eT = -1
ce:
	R = eT
	goto f
a8:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f2&4 == 0 {
		goto ca
	}
	goto a9
ba:
	l = v
	goto bb
cc:
	bZ = 0
	goto q
cd:
	eT = 1
	goto ce
be:
	f4 = *(*int32)(unsafe.Add(a, uint32(aN+l<<2)))
	if f4 != 0 {
		goto cf
	}
	aP = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	eV = aP ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eV
	eW = 1
	bV = eV&eW | aP&aO
	bW = l + eW
	goto bf
cf:
	aP = 0
	goto cg
bh:
	aR = 0
	goto bi
bj:
	aS = 0
	goto bk
bl:
	f7 = *(*int32)(unsafe.Add(a, uint32(aM+l<<2)))
	if f7 != 0 {
		goto ch
	}
	aT = -1
ci:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aT
	e6 = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e6
	bX = l + 1
	bY = e6 | aT&Q
	goto bm
ch:
	aT = 0
	goto ci
bo:
	aV = 0
	goto bp
bq:
	aW = 0
	goto br
bs:
	fe = aL
	goto bt
bu:
	ff = 12972816
	goto bv
bw:
	fg = 0
	goto bx
g:
	m.StepsLeft = b
	return 0
by:
	m.StepsLeft = b - 1
	gc = Fn8028(m, aX, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto g
	}
	if gc != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn8016(m, aX)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto g
	}
	goto bz
cj:
	m.StepsLeft = b
	return aX
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, e, l, c, n, f int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(3 < uint32(l1))|l3 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11707(m, 36, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430636)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 40, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430636)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 40, 105, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = c
	goto e
}
func Fn7186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, v, w, p, x, h, y, i, q, z, e, f, d, j, k, A int32
	var B, C, c, D, r, E, l, s, F, G, t, g, u, n int32
	o = 0
	if l0 == o {
		goto f
	}
	h = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y == 0 {
		n = h
		goto b
	}
	i = 0
	if l0 == i {
		e = i
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 0 {
		e = i
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn6235(m, q)
	b = m.M
	a = m.StepsLeft
	e = z
c:
	if e == 0 {
		n = h
		goto b
	}
	f = h
	d = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = 0
	if base.B2i32(j == k)|base.B2i32(d < k) != 0 {
		c = k
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	if A <= d {
		c = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(j)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	c = C
d:
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	r = D
i:
	if c == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = E
k:
	if l == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+40))
	if s == 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	F = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
	t = 0
m:
	g = t
e:
	u = d + 1
	if e != u {
		f = g
		d = u
		goto g
	}
	n = g
b:
	m.StepsLeft = a
	return n
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483601)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 59, 786690, p, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
h:
	r = 0
	goto i
j:
	l = 0
	goto k
l:
	t = f
	goto m
}
func Fn7324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, e, k, l int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 84, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	h = g&254 | l2&1
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(h)
	if uint32(l1) <= 3 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = l1
	if l3 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn6265(m, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto g
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = i
	goto e
f:
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a
	return c
}
func Fn7397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, c, g, k, f, l, n, o, h, p, q, i, r, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn17653(m, l0, c+12, 10)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if l == 0 {
		goto c
	}
	if f != l0+l1 {
		d = e
		goto b
	}
c:
	if g < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn6547(m, l2, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = 1
		goto b
	}
	h = 524301
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8764957)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, h, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	h = 187
	goto e
}
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, e, n, o, i, j, c, p, h, q, k, d int32
	f = 0
	m.StepsLeft = b - 1
	g = Fn7489(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g == 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	switch n {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	j = 0
	m.StepsLeft = b - 1
	c = Fn6223(m, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		d = j
		goto a
	}
	switch l1 - 1 {
	case 0:
		h = 3490
		goto d
	case 1:
		goto g
	default:
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	d = c
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		d = i
		goto a
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto c
	}
	d = f
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != q {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto h
g:
	h = 3491
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto j
}
func Fn7607(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, c, d, l, n, o, p, q, r, e, s int32
	var t, u, v, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6219(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn6234(m, h, 3561)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < j {
		goto e
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6234(m, t, 3559)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11710(m, v, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = k
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn7772(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+4)))
	m.StepsLeft = a - 1
	Fn6234(m, o, 3562)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+8)))
	m.StepsLeft = a - 1
	Fn6241(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = d + 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e < s {
		c = c + 16
		d = e
		goto f
	}
	goto b
	goto b
}
func Fn7634(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l, n, o, p, q int32
	_ = e
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn7607(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn7649(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	m.StepsLeft = a - 1
	Fn6247(m, 5, l0, l0+124)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+124)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	Fn11710(m, o, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	e = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if g == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn7545(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, c, h, b, i, j, k, d, l, n, o, p, q, r, e int32
	var s, t int32
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn6390(m, 12)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn17670(m, l2)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn6385(m, b, l2, n)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8812747)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, e, e)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6388(m, b)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8812747)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 107, c, c)
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8812747)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, d, d)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return b
}
func Fn7792(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, k, f, g, l, n, o, h, i, p int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 32, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = 4096
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	e = Fn11706(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e == 0 {
		goto b
	}
	f = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	m.StepsLeft = a - 1
	g = Fn11706(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		h = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11710(m, n, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7849(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, p, q, r, s, t, c int32
	var u, e int32
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn8543(m, l0, 8884058)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 12994608
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn8543(m, l0, 8867562)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 12994616
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn8543(m, l0, 8859650)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 12994624
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn8543(m, l0, 8866550)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 12994632
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn8543(m, l0, 8876947)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 12994640
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8543(m, l0, 8867378)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 12994648
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8543(m, l0, 8859390)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = d
		goto c
	}
	c = 12994656
b:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	e = u
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, c, e, s, t, g, u, v, h, w, i, x, y, j, z int32
	var k, l, n, A, B, o, C, p, q, f int32
	var D, E int64
	d = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	e = c + 12
	if e == d {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	D = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	E = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
c:
	if l0 == 0 {
		f = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn8001(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g == 0 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h = Fn8001(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h == 0 {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto d
	}
	j = c + 12
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = z
f:
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto h
	}
	o = c + 12
	if o == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = C
j:
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	f = 1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	x = Fn6595(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto g
e:
	k = 20
	goto f
h:
	m.StepsLeft = b - 1
	A = Fn6595(m, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
	goto k
i:
	p = 1
	goto j
}
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, h, b, i, e, j, k, f, g int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	d = a & 2
	if l2 != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(c, uint32(l1)+136))
	f = 1
	g = int32(uint32(k)>>(uint(f)%32)) & f
d:
	return g
b:
	if d == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if h&4 == 0 {
		return 0
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	i = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	e = 4
h:
	if d|i != 0 {
		g = e
		goto d
	}
	if a&8 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if j&7 == 0 {
		goto a
	}
	return 5
f:
	return int32(uint32(a)>>4) & 1
g:
	e = 3
	goto h
a:
	return 0
c:
	return 1
}
func Fn8014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, d, k, l, n, o, p, q, f, r, s, t, u, v int32
	var w, g, x, y, h, z, A, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	d = c + 12
	if d != 0 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	f = Fn8013(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b - 1
	Fn8082(m, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = e
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = A
	goto h
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	t = Fn6969(m, c+4, d, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8850509)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 142, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = y
	goto g
}
func Fn8021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, k, l, f, g, n, o, h, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == c {
		goto d
	}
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
	Fn11703(m, 8986334, 0, 8397211)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 101, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8397211)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786689, e, e)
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
b:
	if l0 == l1 {
		goto f
	}
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
d:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(g == 0)|base.B2i32(f == g) != 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = a
	return 1
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, h, k, l, n, o, c, p, q, i, r int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if e == 0 {
		goto d
	}
	f = 101
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d != j {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h == 0 {
		goto c
	}
	if g != h {
		c = f
		goto b
	}
c:
	m.StepsLeft = a - 1
	k = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	n = Fn8035(m, l0, l1, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < n {
		goto f
	}
	c = 107
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8491230)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, c, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	c = 786689
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 1
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, s, C, D, E, i, F, c, t, G, d, H, I, J, K int32
	var L, N, O, P, Q, R, f, u, S, v, j, T, g, k, h, l int32
	var w, n, x, U, V, o, p, y, q, W, X, r, Y, Z, z, A int32
	var aa int32
	e = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if s != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E == 0 {
		goto h
	}
	if l3 != 0 {
		c = l3
		t = e
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn6400(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		c = i
		t = i
		goto c
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	C = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return C
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn6475(m, d, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	L = Fn6434(m, d, K, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Q = Fn6885(m, l1, l2, d, O, c, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = base.B2i32(Q != 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn6401(m, t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(T+v<<2)))
	if uint32(j) <= uint32(g) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = j - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - h
	l = 1
	w = (k - l) & 15
	if h&l == 0 {
		o = h
		p = w
		goto f
	}
	n = 1
	x = h - n
	if k&15 != n {
		o = x
		p = w - n
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	o = x
	p = 15
f:
	if j == g+l {
		goto e
	}
	y = o
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto l
	}
	r = q - 1
m:
	if r != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	z = 15
o:
	A = y - 2
	if A != 0 {
		y = A
		q = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u - 1
	goto d
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, k, a, f, g, l, n, o, h, i, j int32
	var d int64
	e = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = e
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	if l0 == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 6
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	m.StepsLeft = c - 1
	l = m.T0[g].(func(*base.Module, int32, int32) int32)(m, f, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+16))
	h = base.B2i32(o != -1)
d:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if i != 0 {
		j = i
		goto e
	}
a:
	j = l2
e:
	m.G0 = a + 48
	m.StepsLeft = c
	return j
b:
	m.StepsLeft = c
	return 0
c:
	h = 0
	goto d
}
func Fn8067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, n, g, o, h, p, i, q, d, r, j, c, s, t int32
	var u, v, e, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	h = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn6397(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	c = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(d == j)|(base.B2i32(i == j)|base.B2i32(c == 0)) != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6430(m, 0, c, f, i, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = h
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = base.B2i32(base.B2i32(v == 0) == 0)
b:
	m.StepsLeft = a - 1
	Fn6468(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6401(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8605334)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 220, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return l1 ^ 1
}
func Fn8131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, A, B, C, e, c, f, l, n, o, D, p, q, r, s, t int32
	var g, u, v, w, x, E, y, h, i, F, G, d, H, I, z, J int32
	var K, L, N, j int32
	m.StepsLeft = a - 1
	k = Fn8123(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k <= 0 {
		j = k
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if B != 2 {
		j = 0
		goto b
	}
	if l0 == 4 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
b:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	e = C
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	l = f & 255
	if base.B2i32(l == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = c
		goto f
	}
	n = 1
	switch l - 43 {
	case 0:
		o = n
		goto c
	default:
	case 2:
		goto g
	}
	p = c - 1
	q = f
	r = n
h:
	s = 0
	t = q - 48
	if uint32(t) <= 9 {
		goto i
	}
	h = s
j:
	if r != 0 {
		goto k
	}
	i = h
l:
	if uint32(i) <= 3 {
		goto m
	}
	d = 0
n:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = d
	if d == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	K = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = K
	goto e
c:
	D = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	p = c
	q = D
	r = o
	goto h
g:
	o = 0
	goto c
i:
	g = p + 1
	u = t
	v = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 10
	x = v*w - u
	E = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	y = E - 48
	if uint32(y) < uint32(w) {
		g = g + 1
		u = y
		v = x
		goto p
	}
	h = x
	goto j
k:
	i = 0 - h
	goto l
m:
	F = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[96])))
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	d = G
	goto n
o:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8657290)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 222, z, z)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 2 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 3 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 4 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 5 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 6 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 7 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 8 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 2 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 3 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 4 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 5 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 6 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 7 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8205(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7204(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6235(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 8 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8205(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6235(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6236(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, l, e, n, f, g, o, c, p, q, h, r, s, t, i int32
	var u, v, w, x, y, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	k = Fn8205(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 408 {
		goto c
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
	Fn11703(m, 8986334, 0, 8483269)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 224, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if w == 1 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn7205(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	if e == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if g == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+24))
	c = o
b:
	if 0 <= c {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483269)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 163, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = c
	m.StepsLeft = a - 1
	x = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
	goto f
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, e, o, i, p, j, q, f, g, r, h, k int32
	var l, s, t int64
	n = m.G0
	b = n - 80
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	k = 0
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return k
b:
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	m.StepsLeft = c - 1
	i = Fn8213(m, l0, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if i == 0 {
		goto e
	}
	j = b + 32
	if j == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = base.B2i32(q != -1)
g:
	g = 0
	if base.B2i32(l4 == g)|base.B2i32(f == g) != 0 {
		h = base.B2i32(f != g)
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	h = 1
a:
	k = i & h
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	h = 0
	goto a
f:
	f = 0
	goto g
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, e, l, n, o, f, p, q, g, r, h, s, t, i, u int32
	var v, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	l = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn8190(m, l, n, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(t)+96))
	if i != 0 {
		goto e
	}
	j = 1
f:
	d = j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	d = -1
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, 8605619)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 134, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = g
	goto b
e:
	m.StepsLeft = a - 1
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = u
	goto f
}
func Fn8280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, g, n, o, p, q, r, e, s, t, u int32
	var v, h, w, x, y, z, A, B, f int32
	_ = u
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(b, uint32(i)+24))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if j == c {
		goto d
	}
	if d == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	o = Fn7207(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
g:
	if e == 0 {
		f = c
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	u = Fn8198(m, l1, t, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	y = Fn8204(m, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn7237(m, y)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a - 1
	q = Fn7245(m, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto g
d:
	if d != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8584286)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 107, g, g)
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
h:
	m.StepsLeft = a - 1
	w = Fn8185(m, l1, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto b
	}
	goto c
	goto c
}
func Fn8375(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8377(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11710(m, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn8224(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11710(m, n, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn8196(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn8196(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn6468(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, v, j, k, e, h, w, x, y, d, l, z, n, i int32
	var A, o, p, q, r, B, C, D, E, s, F, t, f int32
	var G, H int64
	g = 0
	u = m.G0
	c = u - 224
	m.G0 = c
	if l0 == g {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	if l0 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = v
e:
	if j <= 0 {
		f = g
		goto a
	}
	k = c + 4
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(e < h) != 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= e {
		d = 0
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+e<<2)))
	d = y
b:
	if d == 0 {
		goto c
	}
	l = d + 4
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 256
	i = z & n
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i != A&n {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn6392(m, l, k)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto h
	}
	q = p
i:
	r = q
j:
	if r != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	D = Fn8423(m, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto k
	}
	if D == 0 {
		f = d
		goto a
	}
c:
	s = e + 1
	if l0 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
m:
	if s < t {
		e = s
		goto f
	}
	f = 0
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return f
d:
	j = -1
	goto e
g:
	if i != 0 {
		goto n
	}
	o = 1
o:
	r = o
	goto j
n:
	o = -1
	goto o
h:
	q = 0 - p
	goto i
k:
	m.StepsLeft = b
	return 0
l:
	t = -1
	goto m
}
func Fn8449(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, aH, V, aI, q, j, W, X, Y, r, Z, aa, s, t int32
	var ab, ac, u, v, ad, w, x, ae, y, z, af, ag, ah, ai, aj, ak int32
	var al, am, aJ, A, an, ao, B, ap, C, D, aq, E, F, ar, G, H int32
	var as, at, I, aK, aL, e, aM, aN, c, d, aO, aP, aQ, J, f, au int32
	var av, K, L, N, aR, aw, aS, O, g, ax, ay, P, Q, R, aT, az int32
	var aU, h, aA, i, aB, aV, aC, aD, k, aE, aF, aG, l, S, T, aW int32
	var U, aX, aY int32
	_, _, _ = aS, aU, aX
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = o - 1
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if aH&4 != 0 {
		goto g
	}
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(aJ+p<<2)))
	an = 0
	ao = 16
	B = int32(uint32(A) >> (uint(ao) % 32))
	if B != 0 {
		goto i
	}
	ap = an
j:
	if B != 0 {
		goto k
	}
	C = A
l:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto m
	}
	aq = 0
n:
	if D != 0 {
		goto o
	}
	E = C
p:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto q
	}
	ar = 0
r:
	if F != 0 {
		goto s
	}
	G = E
t:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto u
	}
	as = 0
v:
	if H != 0 {
		goto w
	}
	at = G
x:
	I = p<<5 | base.B2i32(A != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
b:
	if I <= 127 {
		goto y
	}
	m.StepsLeft = a - 1
	e = Fn6520(m, l0)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aN = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	c = aN + 3
	m.StepsLeft = a - 1
	d = Fn11706(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aQ == 45 {
		goto B
	}
	O = 8411907
	if 2 <= uint32(c) {
		goto C
	}
	if c == 0 {
		az = O
		goto D
	}
	Q = d
	R = O
c:
	aT = 0
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(aT)
	az = R
D:
	m.StepsLeft = a - 1
	aU = Fn17670(m, az)
	b = m.M
	a = m.StepsLeft
	h = e
E:
	aA = 0
	if c == aA {
		goto F
	}
	i = aA
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = d + i
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if aV == 0 {
		goto H
	}
	aC = i + 1
	if c != aC {
		i = aC
		goto G
	}
	U = h
d:
	m.StepsLeft = a - 1
	aX = Fn17670(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
g:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < V {
		goto I
	}
	al = n
J:
	if o != 0 {
		goto K
	}
	am = 0
L:
	I = am
	goto b
I:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = aI
	j = p
	W = n
	X = V
	Y = n
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto N
	}
	r = -1
O:
	Z = 0
	aa = 16
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = int32(uint32(s) >> (uint(aa) % 32))
	if t != 0 {
		goto P
	}
	ab = Z
Q:
	ac = 0
	if t != 0 {
		goto R
	}
	u = s
S:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto T
	}
	ad = ac
U:
	if v != 0 {
		goto V
	}
	w = u
W:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto X
	}
	ae = 0
Y:
	if x != 0 {
		goto Z
	}
	y = w
aa:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto ab
	}
	af = 0
ac:
	if z != 0 {
		goto ad
	}
	ag = y
ae:
	if j != 0 {
		goto af
	}
	ah = ab | base.B2i32(s != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ag:
	ai = (r^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		q = q + 4
		j = j - aj
		W = ai
		X = ak
		Y = r
		goto M
	}
	al = ai
	goto J
N:
	r = Y
	goto O
P:
	ab = aa
	goto Q
R:
	u = t
	goto S
T:
	ad = 8
	goto U
V:
	w = v
	goto W
X:
	ae = 4
	goto Y
Z:
	y = x
	goto aa
ab:
	af = 2
	goto ac
ad:
	ag = z
	goto ae
af:
	ah = Z
	goto ag
K:
	am = al
	goto L
h:
	I = 0
	goto b
i:
	ap = ao
	goto j
k:
	C = B
	goto l
m:
	aq = 8
	goto n
o:
	E = D
	goto p
q:
	ar = 4
	goto r
s:
	G = F
	goto t
u:
	as = 2
	goto v
w:
	at = H
	goto x
y:
	m.StepsLeft = a - 1
	aK = Fn6521(m, l0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		m.StepsLeft = a
		return aK
	}
a:
	m.StepsLeft = a
	return 0
z:
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
B:
	J = 8411850
	if 2 <= uint32(c) {
		goto ah
	}
	if c == 0 {
		aw = J
		goto ai
	}
	L = d
	N = J
e:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(aR)
	aw = N
ai:
	m.StepsLeft = a - 1
	aS = Fn17670(m, aw)
	b = m.M
	a = m.StepsLeft
	h = e + 1
	goto E
ah:
	f = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = d + f
	av = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[97]))))
	if av == 0 {
		goto ak
	}
	*(*uint8)(unsafe.Add(b, uint32(au))) = uint8(av)
	K = f + 1
	if c-1 != K {
		f = K
		goto aj
	}
	L = d + K
	N = f + 8411851
	goto e
ak:
	L = au
	N = J + f
	goto e
C:
	g = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = d + g
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[98]))))
	if ay == 0 {
		goto am
	}
	*(*uint8)(unsafe.Add(b, uint32(ax))) = uint8(ay)
	P = g + 1
	if c-1 != P {
		g = P
		goto al
	}
	Q = d + P
	R = g + 8411908
	goto c
am:
	Q = ax
	R = O + g
	goto c
F:
	U = h
	goto d
H:
	if i == c-1 {
		goto an
	}
	aD = d + i
	k = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = k + aD
	aF = h + k
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if aG == 0 {
		goto ap
	}
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(aG)
	l = k + 1
	if i^-1+c != l {
		k = l
		goto ao
	}
	S = h + l
	T = l + aD
f:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(aW)
	U = S
	goto d
an:
	S = h
	T = aB
	goto f
ap:
	S = aF
	T = aE
	goto f
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, d, l, n, o, p, q, e, c, f, g, h, r, s, t, i int32
	var u, j, v int32
	if l4&32768 == 0 {
		goto a
	}
	if uint32(l1) <= uint32(l3) {
		p = l0
		q = l1
		goto b
	}
	b = l0
	d = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	if base.B2i32(l == 0)|base.B2i32(l4&16 != 0)&base.B2i32(l == 46) != 0 {
		p = b
		q = d
		goto b
	}
	n = 1
	o = d - n
	if uint32(l3) < uint32(o) {
		b = b + n
		d = o
		goto e
	}
	e = l0 + (l1 - l3)
	c = l3
c:
	f = 0
	if c == f {
		j = f
		goto d
	}
	g = e
	h = l2
	r = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(k, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(k, uint32(h))))
	if s == t {
		goto g
	}
	j = s - t
d:
	v = base.B2i32(j == 0)
h:
	m.StepsLeft = a
	return v
a:
	if l1 != l3 {
		v = 0
		goto h
	}
	e = l0
	c = l1
	goto c
b:
	if l3 != q {
		goto a
	}
	e = p
	c = l3
	goto c
g:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto f
	}
	j = f
	goto d
}
func Fn8483(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, k, l, e, n, f, o, p, g, h, i, b int32
	d = 0
	m.StepsLeft = c - 1
	j = Fn11721(m, 13437000, 4002)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if j == 0 {
		b = d
	} else {
		l = *(*int32)(unsafe.Add(a, _consts[99]))
		if l == 0 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[100]))
			if e == 0 {
				b = d
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if base.B2i32(n == 1) == 0 {
					b = d
				} else {
					f = *(*int32)(unsafe.Add(a, _consts[101]))
					if f != 0 {
						b = f
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[100]))
						p = *(*int32)(unsafe.Add(a, uint32(o)))
						if base.B2i32(p == 1) == 0 {
							b = 0
						} else {
							g = *(*int32)(unsafe.Add(a, _consts[101]))
							if g == 0 {
								h = 12971944
								*(*int32)(unsafe.Add(a, _consts[101])) = h
								i = h
							} else {
								i = g
							}
							b = i
						}
					}
				}
			}
		}
	}
	m.StepsLeft = c
	return b
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, f, g, o, p, q, r, h, s, i, d, t, j, u, v int32
	var k, w, l, x, y, e int32
	m.StepsLeft = a - 1
	c = Fn8483(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 12971944) == f {
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn11516(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn8488(m, l0, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = i
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn6730(m, k, l1, l2, l3, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410396)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 36, 101, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	u = Fn11475(m, j, 1, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, f, g, o, p, q, r, h, s, i, d, t, j, u, v int32
	var k, w, l, x, y, e int32
	m.StepsLeft = a - 1
	c = Fn8483(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 12971944) == f {
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn11516(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn8493(m, l0, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = i
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn6730(m, k, l1, l2, l3, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410415)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 36, 101, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	u = Fn11475(m, j, 0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn8520(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, f, b, j, h, k, d, l, n, o, p, i int32
	var e int64
	g = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = j&-257 | 256
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == g {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if k != 0 {
		goto a
	}
	i = 1
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return i
a:
	d = f + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8628476
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	o = Fn6712(m, l, n, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = base.B2i32(o != 0)
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn8541(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, g, o, d, j, p, q, r, s, k, t, u, l int32
	var e int32
	var n int64
	h = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		e = h
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 0 < g {
		e = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if o == 0 {
		e = g
		goto a
	}
	d = f + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8583443
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	j = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	r = Fn6711(m, p, q, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		e = j
		goto a
	}
	k = l0 + 88
	m.StepsLeft = b - 1
	t = Fn6674(m, d, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		e = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	e = l
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn8563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, g, l, n, c, o, V, p, W, X, q, h, r, d, e, s int32
	var i, t, u, v, w, x, y, z, A, B, C, D, E, j, F, G int32
	var H, I, J, K, f, L, N, O, P, Q, R, S, T, k int32
	var Y int64
	if l2 == 0 {
		k = 1
	} else {
		U = *(*int32)(unsafe.Add(b, uint32(l0)+396))
		if U&-2 == 2 {
			k = 0
		} else {
			g = l0 + 200
			l = *(*int32)(unsafe.Add(b, uint32(l0)+376))
			n = g + l
			c = *(*int32)(unsafe.Add(b, uint32(l0)+368))
			o = c - l
			if o != 0 {
				base.MemoryFill(m, n, int32(0), o)
			} else {
			}
			V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+380)))
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(V)
			p = c + g - 1
			W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
			X = W | 128
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(X)
			if uint32(c) <= uint32(c) {
				q = int32(uint32(c) >> 3)
				h = g
				r = c
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if q != 0 {
						d = h
						e = l0
						s = q
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							Y = *(*int64)(unsafe.Add(b, uint32(e)))
							i = 4
							t = *(*int32)(unsafe.Add(b, uint32(d+i)))
							u = -1431655766
							v = 3
							w = -858993460
							x = 5
							y = -252645136
							z = t & u * v & w * x & y
							A = 17
							B = *(*int32)(unsafe.Add(b, uint32(d)))
							C = 16
							D = 1431655765
							E = B & D
							j = 1
							F = 858993459
							G = (int32(uint32(E)>>(uint(j)%32)) | E) & F
							H = 2
							I = 252645135
							J = (int32(uint32(G)>>(uint(H)%32)) | G) & I
							K = int32(uint32(J)>>(uint(i)%32)) | J
							f = 8
							L = t & D
							N = (int32(uint32(L)>>(uint(j)%32)) | L) & F
							O = (int32(uint32(N)>>(uint(H)%32)) | N) & I
							P = (int32(uint32(O)>>(uint(i)%32)) | O) & 16711935
							*(*int64)(unsafe.Add(b, uint32(e))) = Y ^ (base.I64_extend_i32_u(z*A&-16777216|int32(uint32(B&u*v&w*x&y*A&-16711936*257)>>(uint(C)%32))|z*4352&16711680)<<32 | base.I64_extend_i32_u(K&255|int32(uint32(K)>>(uint(f)%32))&65280|(int32(uint32(P)>>(uint(f)%32))|P)<<(uint(C)%32)))
							Q = d + f
							R = s - j
							if R != 0 {
								d = Q
								e = e + f
								s = R
								continue
							}
							break
							break
						}
						S = Q
					} else {
						S = h
					}
					m.StepsLeft = a - 1
					Fn8557(m, l0)
					b = m.M
					a = m.StepsLeft
					T = r - c
					if uint32(c) <= uint32(T) {
						h = S
						r = T
						continue
					}
					break
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+396)) = 2
			m.StepsLeft = a - 1
			Fn8559(m, l0, l1, l2, c, 0)
			b = m.M
			a = m.StepsLeft
			k = 1
		}
	}
	m.StepsLeft = a
	return k
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, h, i, j, s, t, u, f, c, v, w, k, e, l int32
	var x, y, z, n, A, o, B, p, C, g int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 <= d) != 0 {
		g = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		g = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = l1 - 1
	j = 0
	if base.B2i32(h == j)|base.B2i32(i < j) != 0 {
		f = j
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	if s <= i {
		f = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+i<<2)))
	f = u
c:
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn6218(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		g = d
		goto a
	}
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	k = w
g:
	if 0 < k {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn6219(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = base.B2i32(0 < k)
a:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
f:
	k = -1
	goto g
h:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(e < l) != 0 {
		n = l
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	if x <= e {
		n = 0
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	z = *(*int32)(unsafe.Add(b, uint32(y+e<<2)))
	n = z
d:
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, n, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = e + 1
	if c == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	p = B
l:
	if o < p {
		e = o
		goto j
	}
	goto i
k:
	p = -1
	goto l
}
func Fn8901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, d, e, h, o, i, p, j, k, f, l int32
	var q, r, s, t int64
	n = m.G0
	c = n - 16
	m.G0 = c
	if l2 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	g = c | 1
	d = l0
	e = l1
	h = l2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	j = i ^ p
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	s = *(*int64)(unsafe.Add(a, uint32(g)+7))
	*(*int64)(unsafe.Add(a, uint32(l4)+7)) = s
	t = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = t
	if l5 != 0 {
		goto e
	}
	k = i
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(k)
	f = 1
	l = h - f
	if l != 0 {
		d = d + f
		e = e + f
		h = l
		goto c
	}
	goto b
d:
	m.StepsLeft = b
	return
e:
	k = j
	goto f
}
func Fn8912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, o, p, v, f, g, h, i, j, k, c, l, q, n, w int32
	var x, r, y, z, s, e, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	if l3 != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
a:
	o = 1073741824
	if uint32(o) <= uint32(l3) {
		goto c
	}
	p = l3
d:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	g = l1
	i = l2
	k = l3
	l = p
	n = v
	f = g
	h = i
	j = k
	c = l
	q = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = q
	w = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	r = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn8901(m, h, f, j, w, l0+32, int32(uint32(x)>>(uint(r)%32))&r, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = s
	e = j - c
	if uint32(e) < uint32(c) {
		goto g
	}
	t = c
h:
	if e != 0 {
		g = f + c
		i = h + c
		k = e
		l = t
		n = s
		f = g
		h = i
		j = k
		c = l
		q = n
		goto e
	}
	goto b
c:
	p = o
	goto d
f:
	m.StepsLeft = a
	return 0
g:
	t = e
	goto h
}
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, P, aG, aH, e, Q, R, f, n, o, p, S, v, T, w int32
	var U, x, y, z, V, g, aI, l, A, aJ, aK, W, aL, aM, B, aN int32
	var X, aO, Y, Z, aa, q, ab, ac, ad, ae, r, i, af, ag, ah, ai int32
	var C, h, aP, D, aQ, aR, aS, aT, E, F, G, H, aU, aj, ak, al int32
	var s, am, an, ao, ap, aq, t, j, ar, as, at, au, I, d, aV, J int32
	var aW, aX, aY, aZ, K, L, N, k, a0, a1, O, a2, a3, a4, av, a5 int32
	var aw, a6, ax, ay, u, az, aA, aB, a7, aC, a8, a9, aD, ba, aE int32
	c = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = 1
	if uint32(P) < uint32(aF-P) {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aG&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn8892(m, l1, l2<<3, c)
	a = m.M
	b = m.StepsLeft
	aA = 4193
	aB = aH
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a7 == 2 {
		goto h
	}
	aC = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aC
	if aB < 0 {
		goto j
	}
	aE = 1
k:
	m.StepsLeft = b
	return aE
b:
	e = l2 << 3
	Q = 0
	if base.B2i32(l1 == Q)|base.B2i32(c == Q) != 0 {
		u = -1
		goto a
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto l
	}
	if e == 128 {
		goto m
	}
	if e == 192 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(R&f, n) | base.I32_rotr(R, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(S&f, n) | base.I32_rotr(S, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(T&f, n) | base.I32_rotr(T, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ab = 8
	ac = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(aa&q, ab) | base.I32_rotr(aa, ac)&q
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = base.I32_rotr(ad&q, ab) | base.I32_rotr(ad, ac)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	if e == 192 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	am = 8
	an = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(al&s, am) | base.I32_rotr(al, an)&s
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ap = base.I32_rotr(ao&s, am) | base.I32_rotr(ao, an)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	aq = 0
	if e != 256 {
		u = aq
		goto a
	}
	t = -192
	j = ap
	ar = v
	as = w
	at = p
	au = x
	I = 10818448
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[105]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[102]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[103]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[104]))))
	K = aV ^ (aW ^ (aX<<24 ^ at ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = ar ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ au
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		u = aq
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[105]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[102]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[103]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[104]))))
	av = a0 ^ (a1 ^ a2<<24 ^ a3<<16 ^ a4<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = av
	a5 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aw = a5 ^ av
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aw
	a6 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ax = a6 ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+248))) = ax
	ay = j ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+252))) = ay
	t = t + 32
	j = ay
	ar = L
	as = N
	at = K
	au = k
	I = I + 4
	goto q
d:
	aA = 4192
	aB = az
	goto g
a:
	az = u
	goto d
l:
	az = -2
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto c
e:
	u = 0
	goto a
o:
	y = 10818448
	z = -160
	V = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&A)+uint32(_consts[102]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&A)+uint32(_consts[103]))))
	W = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[104]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&A)+uint32(_consts[105]))))
	B = aI ^ (aJ<<24 ^ V ^ aK<<(uint(W)%32) ^ aL<<8 ^ aM)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aN = *(*int32)(unsafe.Add(a, uint32(g+164)))
	X = aN ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = X
	aO = *(*int32)(unsafe.Add(a, uint32(g+168)))
	Y = aO ^ X
	*(*int32)(unsafe.Add(a, uint32(g+184))) = Y
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ Y
	Z = z + W
	if Z != 0 {
		y = y + 4
		z = Z
		V = B
		goto r
	}
	goto e
p:
	r = -168
	i = ae
	af = v
	ag = w
	ah = p
	ai = x
	C = 10818448
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[105]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[102]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[103]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[104]))))
	E = aP ^ (aQ ^ (aR<<24 ^ ah ^ aS<<16 ^ aT<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = af ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ag
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ ai
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if r == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+184)))
	aj = aU ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = aj
	ak = i ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+212))) = ak
	r = r + 24
	i = ak
	af = F
	ag = G
	ah = E
	ai = H
	C = C + 4
	goto s
h:
	aC = 4194
	goto i
j:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8400762)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	aD = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 101, aD, aD)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba == 0 {
		aE = 0
		goto k
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, d, o, e, p, f, F, g, G, q, H, I int32
	var r, J, K, s, L, N, h, i, j, t, k, l, u, v, O, P int32
	var w, n, x, y, z, A int32
	var Q, R, S, T, U, V, W, X, Y, Z int64
	B = m.G0
	c = B - 16
	m.G0 = c
	if 4294967280 <= uint32(l2-17) {
		goto a
	}
	A = -1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
a:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q ^ (R ^ S)
	T = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T ^ (U ^ V)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, c, c, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = W ^ X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y ^ Z
	d = 0
	if l2 == d {
		goto d
	}
	o = l2 & 3
	if 4 <= uint32(l2) {
		goto e
	}
	j = d
	t = d
f:
	k = c + j
	l = l1 + j
	u = t
	v = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = O ^ P | u
	n = 1
	x = v - n
	if x != 0 {
		k = k + n
		l = l + n
		u = w
		v = x
		goto g
	}
	y = w
h:
	z = y & 255
i:
	A = z
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	z = 0
	goto i
e:
	e = d
	p = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = l1 + e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	r = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+r))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	s = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	h = p | (F ^ G) | (H ^ I) | (J ^ K) | (L ^ N)
	i = e + 4
	if l2&-4 != i {
		e = i
		p = h
		goto j
	}
	if o == 0 {
		y = h
		goto h
	}
	j = i
	t = h
	goto f
}
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, d int32
	var i, j, k, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 16
	m.G0 = b
	if 4294967280 <= uint32(l2-17) {
		goto a
	}
	d = -1
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
a:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = i ^ (j ^ k)
	l = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l ^ (n ^ o)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, b, b, f)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p ^ q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r ^ s
	if l2 != 0 {
		goto d
	}
e:
	d = 1
	goto b
c:
	m.StepsLeft = c
	return 0
d:
	base.MemoryCopy(m, l1, b, l2)
	goto e
}
func Fn9058(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, c, j, e, f, k, g, l, n, o, p, q, r, h, s int32
	var t, u int32
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == d {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6268(m, l0, 416)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = r
f:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11712(m, h, s, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	g = Fn6268(m, f, (k+15)&-16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		h = d
		goto f
	}
	goto d
e:
	m.StepsLeft = a
	return c
}
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var aQ, b, aR, x, c8, E, c9, F, aj, da, db, G, y, dc, dd, ak int32
	var de, df, z, dg, dh, al, di, dj, A, dk, dl, am, dm, dn, B, aS int32
	var H, aT, aU, an, aV, ao, aW, aX, aY, I, aZ, a0, a1, a2, a3, ap int32
	var a4, aq, ar, a5, J, l, e, do, n, o, dp, p, dq, q, dr, a6 int32
	var K, ds, dt, du, dv, a7, a8, L, dw, dx, dy, dz, a9, N, ba, O int32
	var dA, dB, dC, dD, bb, bc, P, dE, dF, dG, dH, bd, Q, dI, dJ, dK int32
	var dL, be, bf, v, R, dM, dN, dO, dP, bg, w, S, dQ, dR, dS, dT int32
	var bh, C, D, c, bi, d, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, r, bM, s, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, as, b0, b1, b2, b3, at, T, b4, b5, b6, b7, au, U int32
	var b8, b9, av, ca, cb, aw, cc, V, W, k, dU, X, f, dV, Y, dW int32
	var Z, dX, cd, ax, ce, aa, dY, dZ, d0, d1, cf, ay, ab, az, cg, ac int32
	var ch, g, ci, cj, ck, cl, ad, d2, d3, d4, d5, cm, ae, d6, d7, d8 int32
	var d9, cn, aA, aB, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, t int32
	var u, h, cz, i, cA, cB, cC, aC, cD, cE, cF, aD, cG, cH, cI, aE int32
	var cJ, cK, aF, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aG, cU, aH, cV int32
	var aI, cW, aJ, aK, af, aL, ag, aM, ah, aN, ai, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, aO, ea, eb, c6, ec, aP, ed, c7 int32
	aQ = 0
	b = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = l2 << 3
	if base.B2i32(l1 == aQ)|base.B2i32(b == aQ) != 0 {
		aO = -1
		goto a
	}
	if base.B2i32(x == 128)|base.B2i32(x == 256) == 0 {
		goto c
	}
d:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	E = 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = 24
	aj = c8<<(uint(E)%32) | c9<<(uint(F)%32)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	G = 8
	y = aj | (da | db<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = dc<<(uint(E)%32) | dd<<(uint(F)%32)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	z = ak | (de | df<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	al = dg<<(uint(E)%32) | dh<<(uint(F)%32)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = al | (di | dj<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = dk<<(uint(E)%32) | dl<<(uint(F)%32)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	B = am | (dm | dn<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if x != 128 {
		goto e
	}
	a4 = A
	aq = y
	ar = z
	a5 = B
f:
	J = aq ^ -1600231809
	l = 6
	e = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(l)%32))&e)+uint32(_consts[106])))
	n = 255
	o = 2
	dp = *(*int32)(unsafe.Add(a, uint32(J&n<<(uint(o)%32))+uint32(_consts[107])))
	p = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(p)%32))&e)+uint32(_consts[108])))
	q = 22
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(q)%32))&e)+uint32(_consts[109])))
	a6 = do ^ dp ^ dq ^ dr
	K = ar ^ 1003262091
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(l)%32))&e)+uint32(_consts[107])))
	dt = *(*int32)(unsafe.Add(a, uint32(K&n<<(uint(o)%32))+uint32(_consts[109])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32))&e)+uint32(_consts[106])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(q)%32))&e)+uint32(_consts[108])))
	a7 = a6 ^ (ds ^ dt ^ du ^ dv)
	a8 = a4 ^ a7
	L = a8 ^ -1233459112
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(l)%32))&e)+uint32(_consts[106])))
	dx = *(*int32)(unsafe.Add(a, uint32(L&n<<(uint(o)%32))+uint32(_consts[107])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(p)%32))&e)+uint32(_consts[108])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(q)%32))&e)+uint32(_consts[109])))
	a9 = dw ^ dx ^ dy ^ dz
	N = 24
	ba = base.I32_rotl(a6, N) ^ a5 ^ a7
	O = ba ^ 1286239154
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(l)%32))&e)+uint32(_consts[107])))
	dB = *(*int32)(unsafe.Add(a, uint32(O&n<<(uint(o)%32))+uint32(_consts[109])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(p)%32))&e)+uint32(_consts[106])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(q)%32))&e)+uint32(_consts[108])))
	bb = a9 ^ (dA ^ dB ^ dC ^ dD)
	bc = ar ^ (z ^ base.I32_rotl(a9, N)) ^ bb
	P = bc ^ -380665154
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32))&e)+uint32(_consts[107])))
	dF = *(*int32)(unsafe.Add(a, uint32(P&n<<(uint(o)%32))+uint32(_consts[109])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(p)%32))&e)+uint32(_consts[106])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(q)%32))&e)+uint32(_consts[108])))
	bd = aq ^ y ^ bb
	Q = bd ^ -957401297
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(l)%32))&e)+uint32(_consts[106])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q&n<<(uint(o)%32))+uint32(_consts[107])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&e)+uint32(_consts[108])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(q)%32))&e)+uint32(_consts[109])))
	be = dI ^ dJ ^ dK ^ dL
	bf = dE ^ dF ^ dG ^ dH ^ be
	v = a8 ^ A ^ bf
	R = v ^ 1426019237
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(l)%32))&e)+uint32(_consts[106])))
	dN = *(*int32)(unsafe.Add(a, uint32(R&n<<(uint(o)%32))+uint32(_consts[107])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&e)+uint32(_consts[108])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(q)%32))&e)+uint32(_consts[109])))
	bg = dM ^ dN ^ dO ^ dP
	w = B ^ base.I32_rotl(be, N) ^ ba ^ bf
	S = w ^ -237801700
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(l)%32))&e)+uint32(_consts[107])))
	dR = *(*int32)(unsafe.Add(a, uint32(S&n<<(uint(o)%32))+uint32(_consts[109])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(p)%32))&e)+uint32(_consts[106])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(q)%32))&e)+uint32(_consts[108])))
	bh = bg ^ (dQ ^ dR ^ dS ^ dT)
	C = base.I32_rotl(bg, N) ^ bc ^ bh
	D = bh ^ bd
	if x == 128 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = aw ^ D
	V = cc ^ 283453434
	W = 6
	k = 1020
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&k)+uint32(_consts[106])))
	X = 255
	f = 2
	dV = *(*int32)(unsafe.Add(a, uint32(V&X<<(uint(f)%32))+uint32(_consts[107])))
	Y = 14
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&k)+uint32(_consts[108])))
	Z = 22
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Z)%32))&k)+uint32(_consts[109])))
	cd = dU ^ dV ^ dW ^ dX
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = ax ^ C
	aa = ce ^ -563598051
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[107])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(f)%32))+uint32(_consts[109])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Y)%32))&k)+uint32(_consts[106])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&k)+uint32(_consts[108])))
	cf = cd ^ (dY ^ dZ ^ d0 ^ d1)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = cf ^ (ay ^ v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cg = 24
	ac = cf ^ (az ^ (w ^ base.I32_rotl(cd, cg)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ch = int32(uint32(ac) >> (uint(f) % 32))
	g = 30
	ci = ch | ab<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = int32(uint32(ci) >> (uint(f) % 32))
	ck = int32(uint32(ab) >> (uint(f) % 32))
	cl = cj | ck<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	ad = ab ^ -1336506174
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(W)%32))&k)+uint32(_consts[106])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad&X<<(uint(f)%32))+uint32(_consts[107])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&k)+uint32(_consts[108])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Z)%32))&k)+uint32(_consts[109])))
	cm = d2 ^ d3 ^ d4 ^ d5
	ae = ac ^ -1276722691
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(W)%32))&k)+uint32(_consts[107])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ae&X<<(uint(f)%32))+uint32(_consts[109])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Y)%32))&k)+uint32(_consts[106])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&k)+uint32(_consts[108])))
	cn = cm ^ (d6 ^ d7 ^ d8 ^ d9)
	aA = ce ^ base.I32_rotl(cm, cg) ^ cn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = cn ^ cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	co = int32(uint32(aB) >> (uint(f) % 32))
	cp = co | ac<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cp
	cq = aA<<(uint(g)%32) | ck
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = int32(uint32(aA) >> (uint(f) % 32))
	cs = cr | aB<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = int32(uint32(cs) >> (uint(f) % 32))
	cu = ct | co<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	cv = int32(uint32(cp) >> (uint(f) % 32))
	cw = cv | ch<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = int32(uint32(cq) >> (uint(f) % 32))
	cy = cx | cr<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	t = 19
	u = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cx<<(uint(t)%32) | int32(uint32(cl)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ct<<(uint(t)%32) | int32(uint32(cy)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv<<(uint(t)%32) | int32(uint32(cu)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cj<<(uint(t)%32) | int32(uint32(cw)>>(uint(u)%32))
	h = 15
	cz = ay << (uint(h) % 32)
	i = 17
	cA = int32(uint32(cz) >> (uint(i) % 32))
	cB = ax << (uint(h) % 32)
	cC = cB | int32(uint32(ay)>>(uint(i)%32))
	aC = cA | cC<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	cD = int32(uint32(cB) >> (uint(i) % 32))
	cE = aw << (uint(h) % 32)
	cF = cE | int32(uint32(ax)>>(uint(i)%32))
	aD = cD | cF<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	cG = int32(uint32(cE) >> (uint(i) % 32))
	cH = az << (uint(h) % 32)
	cI = cH | int32(uint32(aw)>>(uint(i)%32))
	aE = cG | cI<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	cJ = int32(uint32(cH) >> (uint(i) % 32))
	cK = cz | int32(uint32(az)>>(uint(i)%32))
	aF = cJ | cK<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG<<(uint(g)%32) | int32(uint32(aD)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ<<(uint(g)%32) | int32(uint32(aE)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA<<(uint(g)%32) | int32(uint32(aF)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cD<<(uint(g)%32) | int32(uint32(aC)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	cL = int32(uint32(C) >> (uint(i) % 32))
	cM = cL | D<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = int32(uint32(v) >> (uint(i) % 32))
	cO = cN | C<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	cP = int32(uint32(w) >> (uint(i) % 32))
	cQ = cP | v<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = int32(uint32(D) >> (uint(i) % 32))
	cS = cR | w<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	cT = int32(uint32(cO) >> (uint(f) % 32))
	aG = cT | cL<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cU = int32(uint32(cQ) >> (uint(f) % 32))
	aH = cU | cN<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cV = int32(uint32(cS) >> (uint(f) % 32))
	aI = cV | cP<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cW = int32(uint32(cM) >> (uint(f) % 32))
	aJ = cW | cR<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cU<<(uint(i)%32) | int32(uint32(aI)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cV<<(uint(i)%32) | int32(uint32(aJ)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW<<(uint(i)%32) | int32(uint32(aG)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cT<<(uint(i)%32) | int32(uint32(aH)>>(uint(h)%32))
	aK = z << (uint(u) % 32)
	af = aK | int32(uint32(al)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = af
	aL = y << (uint(u) % 32)
	ag = aL | int32(uint32(ak)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	aM = B << (uint(u) % 32)
	ah = aM | int32(uint32(aj)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	aN = A << (uint(u) % 32)
	ai = aN | int32(uint32(am)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag<<(uint(h)%32) | int32(uint32(aK)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah<<(uint(h)%32) | int32(uint32(aL)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai<<(uint(h)%32) | int32(uint32(aM)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af<<(uint(h)%32) | int32(uint32(aN)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	cX = af<<(uint(f)%32) | int32(uint32(aN)>>(uint(g)%32))
	cY = ag<<(uint(f)%32) | int32(uint32(aK)>>(uint(g)%32))
	cZ = 244
	c0 = ah<<(uint(f)%32) | int32(uint32(aL)>>(uint(g)%32))
	c1 = 240
	c2 = 248
	c3 = ai<<(uint(f)%32) | int32(uint32(aM)>>(uint(g)%32))
	c4 = 252
	c5 = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b+c1))) = c0
	*(*int32)(unsafe.Add(a, uint32(b+cZ))) = cY
	*(*int32)(unsafe.Add(a, uint32(b+c2))) = cX
	*(*int32)(unsafe.Add(a, uint32(b+c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c5
	aO = 0
a:
	if aO < 0 {
		goto i
	}
	if aR == 2 {
		goto j
	}
	aP = 0
k:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	c7 = 0
	if base.B2i32(ed&2 == c7)&base.B2i32(4294967293 < uint32(aR-3)) == c7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4510
	m.StepsLeft = j
	return 1
c:
	if x != 192 {
		aO = -2
		goto a
	}
	goto d
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = 16711935
	aT = 8
	aU = 24
	an = base.I32_rotr(aS&H, aT) | base.I32_rotr(aS, aU)&H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = base.I32_rotr(aV&H, aT) | base.I32_rotr(aV, aU)&H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if x == 192 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&I, aZ) | base.I32_rotr(aY, a0)&I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a3 = a1
	ap = base.I32_rotr(a2&I, aZ) | base.I32_rotr(a2, a0)&I
n:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	a4 = a3 ^ A
	aq = an ^ y
	ar = ao ^ z
	a5 = ap ^ B
	goto f
m:
	aW = -1
	aX = an ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	a3 = aX
	ap = ao ^ aW
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	c = 15
	bi = w << (uint(c) % 32)
	d = 17
	bj = bi | int32(uint32(D)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = v << (uint(c) % 32)
	bl = bk | int32(uint32(w)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = C << (uint(c) % 32)
	bn = bm | int32(uint32(v)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = D << (uint(c) % 32)
	bp = bo | int32(uint32(C)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = bj << (uint(c) % 32)
	br = bq | int32(uint32(bo)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = bl << (uint(c) % 32)
	bt = bs | int32(uint32(bi)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = bn << (uint(c) % 32)
	bv = bu | int32(uint32(bk)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = bp << (uint(c) % 32)
	bx = bw | int32(uint32(bm)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = bv << (uint(c) % 32)
	bz = by | int32(uint32(bs)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = bx << (uint(c) % 32)
	bB = bA | int32(uint32(bu)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = br << (uint(c) % 32)
	bD = (bC | int32(uint32(bw)>>(uint(d)%32))) << (uint(c) % 32)
	bE = bD | int32(uint32(bA)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = bt << (uint(c) % 32)
	bG = (bF | int32(uint32(bq)>>(uint(d)%32))) << (uint(c) % 32)
	bH = bG | int32(uint32(bC)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = bz << (uint(c) % 32)
	bJ = bI | int32(uint32(bF)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = bB << (uint(c) % 32)
	bL = bK | int32(uint32(by)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	r = 2
	bM = bL << (uint(r) % 32)
	s = 30
	bN = bM | int32(uint32(bI)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bN
	bO = bE << (uint(r) % 32)
	bP = bO | int32(uint32(bK)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = bH << (uint(r) % 32)
	bR = bQ | int32(uint32(bD)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR
	bS = bJ << (uint(r) % 32)
	bT = bS | int32(uint32(bG)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bN<<(uint(d)%32) | int32(uint32(bS)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bP<<(uint(d)%32) | int32(uint32(bM)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bR<<(uint(d)%32) | int32(uint32(bO)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT<<(uint(d)%32) | int32(uint32(bQ)>>(uint(c)%32))
	bU = int32(uint32(al) >> (uint(d) % 32))
	bV = bU | z<<(uint(c)%32)
	bW = int32(uint32(bV) >> (uint(r) % 32))
	bX = int32(uint32(am) >> (uint(d) % 32))
	bY = bX | A<<(uint(c)%32)
	bZ = int32(uint32(bY) >> (uint(r) % 32))
	as = bZ | bU<<(uint(s)%32)
	b0 = int32(uint32(as) >> (uint(c) % 32))
	b1 = bW<<(uint(d)%32) | b0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	b2 = int32(uint32(ak) >> (uint(d) % 32))
	b3 = b2 | y<<(uint(c)%32)
	at = int32(uint32(b3) >> (uint(r) % 32))
	T = bW | b2<<(uint(s)%32)
	b4 = int32(uint32(T) >> (uint(c) % 32))
	b5 = at<<(uint(d)%32) | b4
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = int32(uint32(aj) >> (uint(d) % 32))
	b7 = b6 | B<<(uint(c)%32)
	au = int32(uint32(b7) >> (uint(r) % 32))
	U = at | b6<<(uint(s)%32)
	b8 = int32(uint32(U) >> (uint(c) % 32))
	b9 = au<<(uint(d)%32) | b8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	av = au | bX<<(uint(s)%32)
	ca = int32(uint32(av) >> (uint(c) % 32))
	cb = ca | bZ<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at<<(uint(c)%32) | int32(uint32(T)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au<<(uint(c)%32) | int32(uint32(U)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	cX = b4<<(uint(d)%32) | int32(uint32(b1)>>(uint(c)%32))
	cY = b8<<(uint(d)%32) | int32(uint32(b5)>>(uint(c)%32))
	cZ = 180
	c0 = ca<<(uint(d)%32) | int32(uint32(b9)>>(uint(c)%32))
	c1 = 176
	c2 = 184
	c3 = b0<<(uint(d)%32) | int32(uint32(cb)>>(uint(c)%32))
	c4 = 188
	c5 = 3
	goto h
i:
	m.StepsLeft = j - 1
	Fn11702(m)
	a = m.M
	j = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	m.StepsLeft = j - 1
	Fn11703(m, 8986334, 0, 8400807)
	a = m.M
	j = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	c6 = 0
	m.StepsLeft = j - 1
	Fn11704(m, 57, 101, c6, c6)
	a = m.M
	j = m.StepsLeft
	ec = m.ExcPending
	if ec == 0 {
		m.StepsLeft = j
		return 0
	}
b:
	m.StepsLeft = j
	return 0
j:
	aP = 4511
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4509
	m.StepsLeft = j
	return 1
}
func Fn9555(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var e, b, c, f int32
	var g, h, i, j, k, l, n, o, p, q, r, s int64
	e = 0
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		b = l1 + e
		c = l0 + e
		g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(h)
		i = *(*int64)(unsafe.Add(a, uint32(c)))
		j = int64(uint64(i) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(j)
		k = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(k)
		l = *(*int64)(unsafe.Add(a, uint32(c)))
		n = int64(uint64(l) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(n)
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		p = int64(uint64(o) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(p)
		q = *(*int64)(unsafe.Add(a, uint32(c)))
		r = int64(uint64(q) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(r)
		s = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(s)
		f = e + 8
		if f != 64 {
			e = f
			continue
		}
		break
		break
	}
	m.StepsLeft = d
	return
}
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, g, c, l, h, i, n, o, p, q, r, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
e:
	f = 1
	if uint32(l2) <= uint32(f) {
		goto f
	}
	g = l2
g:
	m.StepsLeft = a - 1
	c = Fn11706(m, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c == 0 {
		d = 0
		goto b
	}
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l2
	h = l0 + 8
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 == 0 {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	q = Fn8627(m, o, l1, l2, i, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11712(m, e, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	g = f
	goto g
h:
	base.MemoryCopy(m, c, l1, l2)
	goto i
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n|base.B2i32(i == 0) != 0 {
		d = 1
		goto b
	}
	goto c
	goto c
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, n, o, f, p, g, q, r, h, s, i, t int32
	var u, v, w, x, y, c int32
	d = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	if d <= l1 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn6669(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = d
		goto a
	}
	c = 1
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
c:
	if 30 < uint32(l1) {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6667(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6669(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	f = e + 12
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(f))) = p
	g = 1
e:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6660(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		c = d
		goto a
	}
	h = e + 8
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(h))) = s
	i = 1
g:
	if i == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	u = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if t == u {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn6668(m, l0, base.I64_extend_i32_u(l1|160), 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = base.B2i32(v != 0)
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	g = 0
	goto e
f:
	i = 0
	goto g
}
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, k, c, e, f, l, n, o, p, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = 0
	f = base.B2i32(c == e)
	if f == e {
		goto c
	}
d:
	if f == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	l = Fn9730(m, l0, 0, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	g = 0
h:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444853)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 150, d, d)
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
c:
	base.MemoryFill(m, l0+20, int32(0), c)
	goto d
e:
	base.MemoryFill(m, l0+84, int32(1), c)
	goto f
g:
	if l2|l4|l6 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn9730(m, l0, 1, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
	goto h
i:
	m.StepsLeft = a
	return 1
}
func Fn9828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, d, a, g, e, h, i, j int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = f
c:
	if l1&7 != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return 0
b:
	d = 0
	goto c
d:
	m.StepsLeft = c - 1
	a = Fn11707(m, 76, 8986334, 0)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn9830(m, a, l2)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn11710(m, a, 8986334, 0)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return 0
f:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 962072676352
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = -4294967294
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = base.B2i32(l3 == 4096)
	goto g
h:
	m.StepsLeft = c
	return a
}
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, d, e, i, j, k, l, n int32
	var g, o, p int64
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8602192
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8566060
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+68))
	k = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return l
}
func Fn9843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, q, h, T, i, z, j, A, B, U, C, V int32
	var D, E, k, r, s, e, F, f, G, H, t, l, W, n, I, o int32
	var J, K, X, L, Y, N, O, p, u, g, P, Q, R, Z, aa, ab int32
	var ac, ad, ae, v, S int32
	if l2&3 == 0 {
		goto h
	}
	if l2&2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if base.B2i32(c == w)|base.B2i32(d == w) != 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
	x = 0
j:
	if x == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto l
	}
	h = 1
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != T {
		k = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z < i {
		k = h
		goto b
	}
	if z <= i {
		goto n
	}
o:
	if q != 0 {
		goto p
	}
	E = -1
q:
	k = E
b:
	r = k
e:
	g = base.B2i32(r == 0)
a:
	if l2&4 == 0 {
		goto r
	}
	P = l0 + 8
	Q = l1 + 8
	if g != 0 {
		goto s
	}
	S = 0
t:
	m.StepsLeft = b
	return S
h:
	g = 1
	goto a
d:
	s = 0
	if l2&1 == s {
		g = s
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if base.B2i32(e == F)|base.B2i32(f == F) != 0 {
		g = s
		goto a
	}
	if f != 0 {
		goto u
	}
	G = 0
v:
	if G == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto x
	}
	l = 1
y:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != W {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I < n {
		p = l
		goto c
	}
	if I <= n {
		goto z
	}
A:
	if t != 0 {
		goto B
	}
	O = -1
C:
	p = O
c:
	u = p
f:
	g = base.B2i32(u == 0)
	goto a
i:
	x = c
	goto j
k:
	if c != 0 {
		goto D
	}
	y = base.B2i32(d != 0)
E:
	r = y
	goto e
D:
	y = -1
	goto E
l:
	h = -1
	goto m
n:
	j = i<<2 - 4
	A = i + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B <= 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(V+j)))
	if uint32(D) < uint32(C) {
		k = h
		goto b
	}
	if uint32(D) <= uint32(C) {
		j = j - 4
		A = B
		goto F
	}
	goto o
G:
	r = 0
	goto e
p:
	E = 1
	goto q
u:
	G = e
	goto v
w:
	if e != 0 {
		goto H
	}
	H = base.B2i32(f != 0)
I:
	u = H
	goto f
H:
	H = -1
	goto I
x:
	l = -1
	goto y
z:
	o = n<<2 - 4
	J = n + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K <= 0 {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(X+o)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if uint32(N) < uint32(L) {
		p = l
		goto c
	}
	if uint32(N) <= uint32(L) {
		o = o - 4
		J = K
		goto J
	}
	goto A
K:
	u = 0
	goto f
B:
	O = 1
	goto C
r:
	m.StepsLeft = b
	return g
s:
	R = 0
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	ab = Fn6485(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		v = R
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m.StepsLeft = b - 1
	ae = Fn6485(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		v = R
		goto g
	}
	v = 1
g:
	S = base.B2i32(v != 0)
	goto t
}
func Fn9862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, d, e, i, j, k, l, n int32
	var g, o, p int64
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8602192
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8566060
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+56))
	k = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return l
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, q, h, T, i, z, j, A, B, U, C, V int32
	var D, E, k, r, s, e, F, f, G, H, t, l, W, n, I, o int32
	var J, K, X, L, Y, N, O, p, u, g, P, Q, R, Z, aa, ab int32
	var ac, ad, ae, v, S int32
	if l2&3 == 0 {
		goto h
	}
	if l2&2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if base.B2i32(c == w)|base.B2i32(d == w) != 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
	x = 0
j:
	if x == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto l
	}
	h = 1
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != T {
		k = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z < i {
		k = h
		goto b
	}
	if z <= i {
		goto n
	}
o:
	if q != 0 {
		goto p
	}
	E = -1
q:
	k = E
b:
	r = k
e:
	g = base.B2i32(r == 0)
a:
	if l2&4 == 0 {
		goto r
	}
	P = l0 + 8
	Q = l1 + 8
	if g != 0 {
		goto s
	}
	S = 0
t:
	m.StepsLeft = b
	return S
h:
	g = 1
	goto a
d:
	s = 0
	if l2&1 == s {
		g = s
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	F = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if base.B2i32(e == F)|base.B2i32(f == F) != 0 {
		g = s
		goto a
	}
	if f != 0 {
		goto u
	}
	G = 0
v:
	if G == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto x
	}
	l = 1
y:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != W {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I < n {
		p = l
		goto c
	}
	if I <= n {
		goto z
	}
A:
	if t != 0 {
		goto B
	}
	O = -1
C:
	p = O
c:
	u = p
f:
	g = base.B2i32(u == 0)
	goto a
i:
	x = c
	goto j
k:
	if c != 0 {
		goto D
	}
	y = base.B2i32(d != 0)
E:
	r = y
	goto e
D:
	y = -1
	goto E
l:
	h = -1
	goto m
n:
	j = i<<2 - 4
	A = i + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B <= 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(V+j)))
	if uint32(D) < uint32(C) {
		k = h
		goto b
	}
	if uint32(D) <= uint32(C) {
		j = j - 4
		A = B
		goto F
	}
	goto o
G:
	r = 0
	goto e
p:
	E = 1
	goto q
u:
	G = e
	goto v
w:
	if e != 0 {
		goto H
	}
	H = base.B2i32(f != 0)
I:
	u = H
	goto f
H:
	H = -1
	goto I
x:
	l = -1
	goto y
z:
	o = n<<2 - 4
	J = n + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K <= 0 {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(X+o)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if uint32(N) < uint32(L) {
		p = l
		goto c
	}
	if uint32(N) <= uint32(L) {
		o = o - 4
		J = K
		goto J
	}
	goto A
K:
	u = 0
	goto f
B:
	O = 1
	goto C
r:
	m.StepsLeft = b
	return g
s:
	R = 0
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	ab = Fn6485(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		v = R
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	m.StepsLeft = b - 1
	ae = Fn6485(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		v = R
		goto g
	}
	v = 1
g:
	S = base.B2i32(v != 0)
	goto t
}
func Fn9880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, d, e, i, j, k, l, n int32
	var g, o, p int64
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8602192
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8566060
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)+52))
	k = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = c - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 112
	m.StepsLeft = c
	return l
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, j, d, o, k, p, q, l, r, s, e, t, u, n, h int32
	var v, w, x, y, f, z, i int32
	var A, B, C, D int64
	c = 0
	g = l0 + 52
	j = 0
	if base.B2i32(l1&131 == j)|base.B2i32(l0 == j) != 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7024(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		i = c
		goto c
	}
	k = 1
	if l1&128 == 0 {
		e = k
		goto d
	}
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	q = *(*int32)(unsafe.Add(b, _consts[110]))
	A = *(*int64)(unsafe.Add(b, uint32(g)))
	B = *(*int64)(unsafe.Add(b, _consts[111]))
	C = *(*int64)(unsafe.Add(b, _consts[112]))
	D = *(*int64)(unsafe.Add(b, uint32(l0+60)))
	l = base.B2i32(base.I64_extend_i32_u(p^q)|(A^B|(C^D)) == 0)
f:
	if l != 0 {
		e = k
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn7862(m, g, d, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r != 0)
d:
	if l1&3 != 0 {
		goto g
	}
	n = e
h:
	if n == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7034(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, h, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6855(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = w
b:
	m.StepsLeft = a - 1
	Fn7025(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = f
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	l = 1
	goto f
g:
	if e == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7861(m, l0, d, 0, l1&1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = base.B2i32(t != 0)
	goto h
}
func Fn9914(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, c, j, f, g, h, k, b, l, i, n, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&135 == 0 {
		goto d
	}
	if l1&2 != 0 {
		goto e
	}
	h = 1
	if l1&h == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	b = base.B2i32(k != 0)
b:
	l = base.B2i32(l1&4 == 0)
	i = l & b
	if l1&4 == 0 {
		a = i
		goto a
	}
	if b != 0 {
		goto c
	}
	a = i
a:
	return a
d:
	return 1
c:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	a = base.B2i32(n != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	c = 0
	j = base.B2i32(l1&1 == c)
	f = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	g = j & base.B2i32(f != c)
	if l1&1 == c {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn9995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, d, f, h, e, g, p, q, r, i, j, s, t int32
	var u, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	n = Fn6657(m, l1, 128, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return 0
	}
	if n != 0 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = 1
			h = *(*int32)(unsafe.Add(b, uint32(c)+12))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = h + f
			e = l0 + d
			g = 4
			p = *(*int32)(unsafe.Add(b, uint32(e+g)))
			q = *(*int32)(unsafe.Add(b, uint32(e)))
			r = p<<(uint(g)%32) | q
			*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
			i = *(*int32)(unsafe.Add(b, uint32(c)+12))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = i + f
			j = 8
			s = *(*int32)(unsafe.Add(b, uint32(e+j)))
			t = *(*int32)(unsafe.Add(b, uint32(e+12)))
			u = s | t<<(uint(g)%32)
			*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
			if uint32(d+j) < 1016 {
				d = d + 16
				continue
			}
			break
			break
		}
		k = f
	} else {
		k = 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return k
}
func Fn10002(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	c := m.M
	var l, f, a, d, g, h, e, i, j int32
	var n, o, k int64
	l = m.G0
	f = l - 16
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		n = int64(*(*uint32)(unsafe.Add(c, uint32(l1+a))))
		o = int64(*(*uint32)(unsafe.Add(c, uint32(l0+a))))
		k = n * o
		d = base.I32_wrap_i64(int64(uint64(k*4236238847&4294967295*8380417+k) >> 32))
		g = d - 8380417
		h = -1
		e = g & (d ^ h) >> 31
		*(*int32)(unsafe.Add(c, uint32(f)+8)) = e
		i = e ^ h
		*(*int32)(unsafe.Add(c, uint32(f)+12)) = i
		*(*int32)(unsafe.Add(c, uint32(l2+a))) = g&i | d&e
		j = a + 4
		if j != 1024 {
			a = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn10054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, o, j, k, c, p, q, r, l, s, n, t, e, u int32
	var f, v, g int32
	if l0 == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto b
	}
	d = l1
	i = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn17663(m, 8415061, i)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	j = d + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		d = j
		i = k
		goto e
	}
b:
	c = 0
g:
	if c == 0 {
		g = 1
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p != 5 {
		goto h
	}
	n = 0
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn6393(m, t, 8986334, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	if e == 0 {
		g = n
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	g = 1
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 0
f:
	c = d
	goto g
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483487)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	base.MemoryCopy(m, e, v, f)
	goto j
}
func Fn10061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = f
c:
	m.StepsLeft = a - 1
	c = Fn11707(m, 28, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	h = Fn10054(m, c, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6396(m, q, r, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8843(m, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	k = Fn8845(m, c+16, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483486)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a
	return c
}
func Fn10071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c int32
	var f, g, h, i, j, k, l, n int64
	b = 0
	if l2 == b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		if d|base.B2i32(l1 != 64) != 0 {
			c = b
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l2)+48))
			if e != 0 {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2)+48)) = l2 + 88
				*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l2 + 56
				f = *(*int64)(unsafe.Add(a, uint32(l0)))
				*(*int64)(unsafe.Add(a, uint32(l2)+88)) = f
				g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				*(*int64)(unsafe.Add(a, uint32(l2)+96)) = g
				h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				*(*int64)(unsafe.Add(a, uint32(l2)+104)) = h
				i = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				*(*int64)(unsafe.Add(a, uint32(l2)+112)) = i
				j = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				*(*int64)(unsafe.Add(a, uint32(l2)+56)) = j
				k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				*(*int64)(unsafe.Add(a, uint32(l2)+64)) = k
				l = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				*(*int64)(unsafe.Add(a, uint32(l2)+72)) = l
				n = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				*(*int64)(unsafe.Add(a, uint32(l2)+80)) = n
				c = l2
			}
		}
	}
	return c
}
func Fn10105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, j, k, l, b, n, o, p, q, e, r, s, f, t, u int32
	var v, g, h, w int32
	var x, y, z, A, B, C, D, E int64
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&3 == 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	b = Fn10090(m, j, k, l)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o&3 == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	e = 0
	if b == e {
		f = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r|0 != 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 56
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	f = b
c:
	if f == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn10076(m, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6378(m, d, 64)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = t
g:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	if g == h {
		goto d
	}
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c
	return b
d:
	m.StepsLeft = c - 1
	Fn10067(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = c - 1
	p = Fn10076(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto g
}
func Fn10189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, h, R, w, x, y, i, j, k, z, A, B, l, C, n, S int32
	var T, d, c, D, e, E, f, U, g, V, F, W, X, G, Y, Z int32
	var H, aa, ab, o, p, q, I, r, s, J, K, ac, ad, L, t, N int32
	var O, P, u, Q int32
	v = 0
	if base.B2i32(l1 == v)|base.B2i32(l0 == v) != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if h != R {
		goto a
	}
	if l2&3 == 0 {
		u = 1
		goto c
	}
	if l2&2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+44))
	i = 0
	if y == i {
		n = i
		goto d
	}
	j = w
	k = x
	z = y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A == B {
		goto g
	}
	n = A - B
d:
	if n != 0 {
		goto a
	}
h:
	u = 1
c:
	Q = u
i:
	m.StepsLeft = b
	return Q
e:
	Q = 0
	goto i
a:
	u = 0
	goto c
b:
	if l2&1 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if T == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c = 0
	if d == c {
		goto j
	}
	D = d & 3
	if 4 <= uint32(d) {
		goto k
	}
	q = c
	I = c
l:
	r = l0 + q
	s = l1 + q
	J = I
	K = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = ac ^ ad | J
	t = 1
	N = K - t
	if N != 0 {
		r = r + t
		s = s + t
		J = L
		K = N
		goto m
	}
	O = L
n:
	P = O & 255
o:
	if P == 0 {
		goto h
	}
	goto a
g:
	l = 1
	C = z - l
	if C != 0 {
		j = j + l
		k = k + l
		z = C
		goto f
	}
	n = i
	goto d
j:
	P = 0
	goto o
k:
	e = c
	E = c
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + e
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = l1 + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	G = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+G))))
	H = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+H))))
	o = E | (U ^ V) | (W ^ X) | (Y ^ Z) | (aa ^ ab)
	p = e + 4
	if d&-4 != p {
		e = p
		E = o
		goto p
	}
	if D == 0 {
		O = o
		goto n
	}
	q = p
	I = o
	goto l
}
func Fn10276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, p, g, q, h, i, r, j, k, e, l, s, t, u int32
	var v, w, x, y, n, f int32
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	g = Fn7259(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if h != 0 {
		goto c
	}
	e = d
d:
	if l1 != 0 {
		goto e
	}
	n = g
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	f = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn8546(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	if j < i {
		goto g
	}
	k = j
h:
	e = k
	goto d
g:
	k = i
	goto h
e:
	if l5 != e {
		goto i
	}
	l = 0
j:
	if base.B2i32(uint32(l3) < uint32(g))|l != 0 {
		f = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	w = Fn7260(m, l4, l5, l1, c+12, s, t, l0+284, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		f = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = y
	goto f
i:
	l = e
	goto j
}
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, k, l, d, g, n, o, p, q, r, h, s, t, f int32
	var i, u, v int64
	e = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	if l0 == e {
		f = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if k == 0 {
		f = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&1 != 0 {
		f = e
		goto a
	}
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8654161
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = v
	m.StepsLeft = c - 1
	o = Fn10484(m, l0, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	h = 0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	t = s | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(t)
	f = h
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return f
b:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	q = Fn10485(m, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = q
	goto d
}
func Fn10558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, B, n, o, d, p, q, C, D, r, e, s, E int32
	var t, u, f, F, G, H, v, g, w, I, x, y, h, z, J, K int32
	var A, L, N, i int32
	j = 0
	if l0 == j {
		goto g
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	c = l1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn17663(m, 8715919, l)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto i
	}
	n = c + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		c = n
		l = o
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto d
	}
	e = l1
	s = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn17663(m, 8633726, s)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto n
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto m
	}
d:
	f = 0
o:
	if f == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	G = Fn6682(m, f, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
i:
	d = c
	goto j
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	if p != 0 {
		goto p
	}
	q = 0
q:
	m.StepsLeft = a - 1
	C = Fn6697(m, d, q, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		i = j
		goto b
	}
	goto l
p:
	q = l0 + 63
	goto q
a:
	m.StepsLeft = a
	return 0
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	g = l1
	w = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn17663(m, 8426038, w)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto s
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto r
	}
f:
	h = 0
t:
	if h != 0 {
		goto u
	}
v:
	i = 1
	goto b
n:
	f = e
	goto o
s:
	h = g
	goto t
u:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if z != 0 {
		goto w
	}
	A = l0 + 13
x:
	m.StepsLeft = a - 1
	L = Fn6695(m, h, A)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = 0
		goto b
	}
	goto v
w:
	m.StepsLeft = a - 1
	J = Fn8544(m, z)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = J
	goto x
}
func Fn10581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, p, e, h, q, d, r, i, s, f, j, t, u, v int32
	var k, l, w, n int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn11707(m, 16, 8986334, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = g
d:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = p
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	d = Fn8615(m, e, l2, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	i = Fn8618(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	if i == 0 {
		f = d
		goto b
	}
	k = d
	l = c
j:
	m.StepsLeft = a - 1
	Fn6726(m, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = l
	goto d
e:
	e = 0
	goto f
b:
	j = 0
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11710(m, t, 8986334, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = f
	l = j
	goto j
g:
	m.StepsLeft = a - 1
	h = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h == 0 {
		f = 0
		goto b
	}
	goto h
i:
	f = 0
	goto b
}
func Fn10626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, j, f, k, l, n, o, p, q, r, g, s, d int32
	c = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn10339(m, l1, l3, e+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+88)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8644(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	n = *(*int32)(unsafe.Add(b, uint32(l1)+92))
	if n&61440 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444990)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786691, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a - 1
	o = Fn10634(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn10662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if e == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	n = Fn10085(m, l1, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8645784)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 128, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	if l2 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 32
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(uint32(i) <= 31) {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 32
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8645784)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 57, 106, 8597501, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, k, f, l, g, n, o, h, p, q, r, i, s, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, f, 8536836)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	h = Fn6565(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= h {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536836)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524301, i, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn11059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, d, j, f, k, l, n, o, p, q, r, s, g, t int32
	var u, v, w, h int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	d = Fn6557(m, 12978564)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn6528(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	p = Fn7382(m, d, l, l3, l2, o, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	h = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8401256)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524299, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7375(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11710(m, v, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f, A int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn6538(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != q {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 0 {
	}
g:
	m.StepsLeft = b - 1
	y = Fn8120(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn7855(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn6538(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 408 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 1172 {
		f = d
		goto b
	}
	goto f
	goto g
}
func Fn11161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f, A int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn6538(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != q {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 0 {
	}
g:
	m.StepsLeft = b - 1
	y = Fn8108(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn7855(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn6538(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 408 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 1172 {
		f = d
		goto b
	}
	goto f
	goto g
}
func Fn11164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, i, A, B, f, C int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn6538(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p != s {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
h:
	m.StepsLeft = b - 1
	A = Fn8014(m, e, i, l2+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = b - 1
	Fn7855(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = Fn6538(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 408 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != 1172 {
		f = d
		goto b
	}
	goto f
g:
	i = 0
	goto h
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, i, A, B, f, C int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn6538(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p != s {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
h:
	m.StepsLeft = b - 1
	A = Fn8325(m, e, i, l2+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = b - 1
	Fn7855(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = Fn6538(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 408 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != 1172 {
		f = d
		goto b
	}
	goto f
g:
	i = 0
	goto h
}
func Fn11179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f, A int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn6538(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != q {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 0 {
	}
g:
	m.StepsLeft = b - 1
	y = Fn7868(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn7855(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn6538(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 408 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 1172 {
		f = d
		goto b
	}
	goto f
	goto g
}
func Fn11200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, c, l, d, n, o, p, q, r, e, s, h, t, i, u int32
	var j, v, w, x, f int32
	_ = q
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn8842(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn7794(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6285(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if o < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = u
e:
	m.StepsLeft = a - 1
	v = Fn11199(m, h, s, l3, l4, l5, l6, j, l0+4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = v
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	f = 1
	goto b
d:
	j = 0
	goto e
}
func Fn11271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn11266(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		g = l
	} else {
		n = l1
		o = l2
		g = l3
	}
	if g != 0 {
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn11266(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn11287(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		g = l
	} else {
		n = l1
		o = l2
		g = l3
	}
	if g != 0 {
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn11287(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn11305(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		g = l
	} else {
		n = l1
		o = l2
		g = l3
	}
	if g != 0 {
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn11305(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, q, i, r, b, j, k, l, n, o, g, s, p int32
	var t int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		goto c
	}
	n = l1
	o = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 1
c:
	d = l1
	e = l2
	f = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	i = 1
	m.StepsLeft = a - 1
	Fn11328(m, e, d, 1073741824, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = 1073741824
	j = d + b
	k = e + b
	l = f - b
	if f < b {
		d = j
		e = k
		f = l
		goto f
	}
	n = j
	o = k
	g = l
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	p = 1
	m.StepsLeft = a - 1
	Fn11328(m, o, n, g, h, l0+32, int32(uint32(s)>>(uint(p)%32))&p)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn11342(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		g = l
	} else {
		n = l1
		o = l2
		g = l3
	}
	if g != 0 {
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn11342(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn11400(m, e, d, 8, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
				d = j
				e = k
				f = l
				continue
			}
			break
			break
		}
		n = j
		o = k
		g = l
	} else {
		n = l1
		o = l2
		g = l3
	}
	if g != 0 {
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn11400(m, o, n, 8, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11436(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, j, k, l, n, o, p, q, r, f, g, s, t int32
	var u, v int32
	var h int64
	i = m.G0
	c = i - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l0 + 20
	m.StepsLeft = b - 1
	Fn8846(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11710(m, k, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn11712(m, n, o, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6378(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = r
d:
	g = 8884058
	m.StepsLeft = b - 1
	s = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8426038
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = h
	m.StepsLeft = b - 1
	t = Fn8849(m, e, c, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn8846(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11497(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, t, u, v, k, w, x, y, l, z, g, c, h, i, A int32
	var B, C, f, D, e, n, j, E, o, p, F, q, G, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn11516(m, s, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y == 1 {
		goto f
	}
g:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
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
	Fn11703(m, 8986334, 0, 8655888)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786691, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	g = z
i:
	if g <= 0 {
		goto b
	}
	c = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = 0
	if base.B2i32(h == i)|base.B2i32(c < i) != 0 {
		f = i
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if A <= c {
		f = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	f = C
c:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	if l0 == D {
		goto k
	}
	r = c + 1
	if g != r {
		c = r
		goto j
	}
b:
	goto g
h:
	g = -1
	goto i
k:
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = 0
	if base.B2i32(e == n)|base.B2i32(c < n) != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j <= c {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	o = E + c<<2
	if j-1 != c {
		goto l
	}
	q = c
m:
	*(*int32)(unsafe.Add(b, uint32(e))) = q
d:
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	p = (j + (c ^ -1)) << 2
	if p != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	q = F - 1
	goto m
n:
	base.MemoryCopy(m, o, o+4, p)
	goto o
}
func Fn11569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= e {
		goto c
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(d)+132))
	g = l0 + 48
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	Fn8902(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto d
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+132))
	m.StepsLeft = a - 1
	Fn8903(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, f, y, z, e, g, q, h, r, A, s, c, t, Q, R, S int32
	var B, C, T, U, d, V, i, u, v, D, j, E, W, X, F, k int32
	var G, H, w, x, I, l, J, Y, K, Z, n, L, N, o, aa, ab int32
	var p, O int32
	var ac, ad, ae, af int64
	P = m.G0
	f = P - 16
	m.G0 = f
	if l3 != 0 {
		goto c
	}
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
c:
	y = 1073741824
	if uint32(y) <= uint32(l3) {
		goto e
	}
	z = l3
f:
	e = l0 + 32
	q = l1
	r = l2
	s = l3
	t = z
	g = q
	h = r
	A = s
	c = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Q = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = S + 4
	C = f + 12
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	i = V & 7
	if T != 0 {
		goto h
	}
	if c == 0 {
		o = i
		goto a
	}
	w = h
	x = g
	I = c
	l = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto j
	}
k:
	J = e + l
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	Z = K ^ Y
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
	n = 1
	L = (l + n) & 7
	N = I - n
	if N != 0 {
		w = w + n
		x = x + n
		I = N
		l = L
		goto i
	}
	o = L
a:
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	m.G0 = d + 16
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	p = A - c
	if uint32(p) < uint32(c) {
		goto l
	}
	O = c
m:
	if p != 0 {
		q = g + c
		r = h + c
		s = p
		t = O
		g = q
		h = r
		A = s
		c = t
		goto g
	}
	goto d
e:
	z = y
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	if c == 0 {
		o = i
		goto a
	}
	u = h
	v = g
	D = c
	j = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
p:
	E = e + j
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = W ^ X
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	k = 1
	G = (j + k) & 7
	H = D - k
	if H != 0 {
		u = u + k
		v = v + k
		D = H
		j = G
		goto n
	}
	o = G
	goto a
o:
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	m.StepsLeft = b - 1
	Fn11343(m, d+8, B)
	a = m.M
	b = m.StepsLeft
	ad = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ad
	goto p
j:
	ae = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	m.StepsLeft = b - 1
	Fn11343(m, d+8, B)
	a = m.M
	b = m.StepsLeft
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto k
l:
	O = p
	goto m
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= e {
		goto c
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(d)+252))
	g = l0 + 48
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8902(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto d
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+252))
	m.StepsLeft = a - 1
	Fn8903(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 {
	case 0:
		goto c
	default:
		i = -1
	case 8:
		goto d
	}
e:
	return i
a:
	i = 1
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+500)) = h
	goto a
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f
	g = b
	h = f
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if e == 0 {
		goto a
	}
	if b+248 != e {
		goto h
	}
	g = c
	h = c + 248
	goto b
f:
	if b == d {
		*(*int32)(unsafe.Add(a, uint32(c)+496)) = c
		goto g
	}
	return 0
h:
	return 0
}
func Fn11614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, d, l, n, f, g, h, i, o, j, b, k, r, s, t, u int32
	var v, w, x, e, p int32
	q = m.G0
	d = q - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 1073741824
	if uint32(l) <= uint32(l3) {
		goto d
	}
	n = l3
e:
	g = l1
	i = l2
	j = l3
	k = n
	f = g
	h = i
	o = j
	b = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn8539(m, l0)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = r
	t = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8899(m, h, f, b, t, l0+32, d+12, u, 4435)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, w)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto g
	}
	p = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = p
		f = g
		h = i
		o = j
		b = k
		goto f
	}
	goto c
d:
	n = l
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	p = e
	goto h
}
func Fn11617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, d, l, n, f, g, h, i, o, j, b, k, s, t, u, p int32
	var v, w, x, y, z, e, q int32
	r = m.G0
	d = r - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 134217728
	if uint32(l) <= uint32(l3) {
		goto d
	}
	n = l3
e:
	g = l1
	i = l2
	j = l3
	k = n
	f = g
	h = i
	o = j
	b = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn8539(m, l0)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = s
	u = *(*int32)(unsafe.Add(c, uint32(l0)+96))
	if u&8192 != 0 {
		goto g
	}
	p = b << 3
h:
	v = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	w = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8900(m, h, f, p, v, l0+32, w, 4435)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, y)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto i
	}
	q = b
j:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = q
		f = g
		h = i
		o = j
		b = k
		goto f
	}
	goto c
d:
	n = l
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	p = b
	goto h
i:
	q = e
	goto j
}
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= e {
		goto c
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(d)+284))
	g = l0 + 48
	if k != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8902(m, l2, l1, l3, d, f, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto d
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+284))
	m.StepsLeft = a - 1
	Fn8903(m, l2, l1, l3, d, f, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	} else {
	}
	if l2 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
		o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	return 1
}
func Fn11745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, l, f, s, g, n, h, i, t, o, u, p, c, j, q int32
	var v, w, x, y, r, z, A, B, C, D, k int32
	if l1 != 1 {
		k = 0
		goto c
	}
	switch l3 - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn11742(m, l0, l2, l3, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = base.B2i32(C != 0)
c:
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	A = Fn11743(m, l0, l2, l5, l6)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(A != 0)
e:
	d = 8818448
	e = 0
	m.StepsLeft = a - 1
	Fn17513(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn17662(m, d, 61)
	b = m.M
	a = m.StepsLeft
	if d == l {
		goto f
	}
	f = l - d
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[113]))))
	if s != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[114]))
	if g == 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	if n == 0 {
		c = e
		goto b
	}
	h = n
	i = g + 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn17672(m, d, h, f)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	if p != 0 {
		h = p
		i = i + 4
		goto g
	}
	c = e
b:
	j = c
j:
	if j == 0 {
		goto k
	}
	q = j
l:
	m.StepsLeft = a - 1
	v = Fn11743(m, l0, q, l5, l6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		k = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410767)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 104, r, r)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	j = 0
	goto j
m:
	c = o + 1
	goto b
h:
	o = h + f
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if u == 61 {
		goto m
	}
	goto i
k:
	q = 8591737
	goto l
a:
	m.StepsLeft = a
	return 0
}
func Fn11804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, f, c, k, l, h, n, g, o, p, q, r, s, t, i int32
	var u, e int32
	_ = r
	d = 0
	j = m.G0
	f = j - 16
	m.G0 = f
	if l3 == d {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = Fn6549(m, k, 0, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if h < 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11706(m, h, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	r = Fn6549(m, p, f+12, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i - u
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn11883(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, f, g, o, h, c, i, j, p, q, r, s, t, u int32
	var k, v, w, l, x int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	e = n
d:
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == f {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	h = o
f:
	c = -56
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[115])))
	j = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[116])))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	q = Fn11884(m, i, j, 1, p, base.B2i32(f < e))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	t = Fn11884(m, i, j, 2, s, base.B2i32(0 < h))
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	k = c + 8
	if k != 0 {
		c = k
		goto g
	}
	m.StepsLeft = a
	return 1
c:
	e = -1
	goto d
e:
	h = -1
	goto f
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8490550)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 161, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, f, k, l, n, g, h, o, p, q, i, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn7402(m, l3, l0, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn7433(m, l3, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	n = Fn6235(m, l)
	b = m.M
	a = m.StepsLeft
	g = n
g:
	if l1&l2 == 0 {
		goto h
	}
	if l1&32 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn7402(m, l3, l0, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn7433(m, l3, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		c = d
		goto b
	}
e:
	if int32(uint32(l1)>>6)&base.B2i32(g != 1) != 0 {
		goto i
	}
	if g != 0 {
		goto c
	}
	c = d
b:
	m.StepsLeft = a
	return c
c:
	c = 1
	goto b
d:
	i = 0
	if base.B2i32(l1&l2 == i)|base.B2i32(l1&16 == i) != 0 {
		goto c
	}
	if l4 != 0 {
		c = d
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
}
func Fn11894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, h, i, e, j, k, l, c, n, o, p, q, r, s, f int32
	var t, d, u int32
	_ = n
	m.StepsLeft = a - 1
	b = Fn11917(m, l0, 0)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn11814(m, l1, b, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	n = Fn6299(m, b, 11, c, c)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn11918(m, l0, b)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601886)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 103, f, f)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
b:
	m.StepsLeft = a - 1
	Fn6310(m, b)
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601886)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 104, e, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	d = 0
	goto b
e:
	d = 1
	goto b
}
func Fn11898(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, d, f, j, k, l, n, o, p, q, r, e, s, t, g, h int32
	var u, v, w, b int32
	i = m.G0
	d = i - 16
	m.G0 = d
	f = 1
	m.StepsLeft = a - 1
	j = Fn8208(m, l0, 8811412)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn8208(m, l0, 8778300)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8208(m, l0, 8827249)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		b = -1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn8208(m, l0, 8824340)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		b = 1
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	s = Fn8208(m, l0, 8827205)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if g == 0 {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(g)+92))
	if h == 0 {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 8, 0, d+12)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		b = e
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	b = w
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn11933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aw, d, ax, ay, c, h, i, j, az, L, aA, k, g, N, O, P int32
	var l, Q, R, n, o, S, T, p, q, U, r, s, V, t, u, W int32
	var X, Y, Z, aa, ab, ac, ad, aB, v, ae, af, w, ag, x, y, ah int32
	var z, A, ai, B, C, aj, ak, D, E, e, aC, F, G, H, I, al int32
	var am, an, aD, ao, J, ap, K, f, aq, aE, aF, ar, as, at, au, av int32
	var aG, aH, aI, aJ, aK int32
	aw = m.G0
	d = aw - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	ax = Fn8219(m, l1, l2, d+12)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if 0 < ax {
		goto d
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c != 0 {
		goto f
	}
g:
	aJ = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn6468(m, aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto e
f:
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = i - 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if az&4 != 0 {
		goto h
	}
	if i == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(aB+j<<2)))
	ae = 0
	af = 16
	w = int32(uint32(v) >> (uint(af) % 32))
	if w != 0 {
		goto j
	}
	ag = ae
k:
	if w != 0 {
		goto l
	}
	x = v
m:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto n
	}
	ah = 0
o:
	if y != 0 {
		goto p
	}
	z = x
q:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto r
	}
	ai = 0
s:
	if A != 0 {
		goto t
	}
	B = z
u:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto v
	}
	aj = 0
w:
	if C != 0 {
		goto x
	}
	ak = B
y:
	D = j<<5 | base.B2i32(v != ae) | ag | ah | ai | aj + base.B2i32(1 < uint32(ak))
c:
	E = base.I32_div_s(D+7, int32(8))
	m.StepsLeft = a - 1
	e = Fn4984(m, E&-8+24)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = E
	F = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	G = e + 16
	m.StepsLeft = a - 1
	H = Fn6465(m, c)
	b = m.M
	a = m.StepsLeft
	I = base.I32_div_s(H+7, int32(8))
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if al == F {
		goto z
	}
	if uint32(H+14) < 15 {
		goto a
	}
	am = 1
	an = 0
	aD = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ao = 2
	J = an - aD<<(uint(ao)%32)
	ap = an
	K = I
	f = F
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 31
	aE = *(*int32)(unsafe.Add(b, uint32(c)))
	aF = *(*int32)(unsafe.Add(b, uint32(aE+f&-4)))
	ar = 255
	as = J >> (uint(aq) % 32) & int32(uint32(aF)>>(uint(f<<3)%32)) & ar
	at = as + ap
	*(*uint8)(unsafe.Add(b, uint32(K+(G-am)))) = uint8(at)
	au = 1
	av = K - au
	if av != 0 {
		J = J + au
		ap = base.B2i32(uint32(at&ar) < uint32(as))
		K = av
		f = int32(uint32(f+(am-al<<(uint(ao)%32)))>>(uint(aq)%32)) + f
		goto A
	}
a:
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(G+E))) = uint8(aG)
	m.StepsLeft = a - 1
	aH = Fn17670(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn726(m, l0, l3, aH, e)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto g
h:
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < L {
		goto B
	}
	ac = h
C:
	if i != 0 {
		goto D
	}
	ad = 0
E:
	D = ad
	goto c
B:
	aA = *(*int32)(unsafe.Add(b, uint32(c)))
	k = aA
	g = j
	N = h
	O = L
	P = h
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto G
	}
	l = -1
H:
	Q = 0
	R = 16
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	o = int32(uint32(n) >> (uint(R) % 32))
	if o != 0 {
		goto I
	}
	S = Q
J:
	T = 0
	if o != 0 {
		goto K
	}
	p = n
L:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto M
	}
	U = T
N:
	if q != 0 {
		goto O
	}
	r = p
P:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto Q
	}
	V = 0
R:
	if s != 0 {
		goto S
	}
	t = r
T:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto U
	}
	W = 0
V:
	if u != 0 {
		goto W
	}
	X = t
X:
	if g != 0 {
		goto Y
	}
	Y = S | base.B2i32(n != T) | U | V | W + base.B2i32(1 < uint32(X))
Z:
	Z = (l^-1)&32 + N + Y
	aa = 1
	ab = O - aa
	if ab != 0 {
		k = k + 4
		g = g - aa
		N = Z
		O = ab
		P = l
		goto F
	}
	ac = Z
	goto C
G:
	l = P
	goto H
I:
	S = R
	goto J
K:
	p = o
	goto L
M:
	U = 8
	goto N
O:
	r = q
	goto P
Q:
	V = 4
	goto R
S:
	t = s
	goto T
U:
	W = 2
	goto V
W:
	X = u
	goto X
Y:
	Y = Q
	goto Z
D:
	ad = ac
	goto E
i:
	D = 0
	goto c
j:
	ag = af
	goto k
l:
	x = w
	goto m
n:
	ah = 8
	goto o
p:
	z = y
	goto q
r:
	ai = 4
	goto s
t:
	B = A
	goto u
v:
	aj = 2
	goto w
x:
	ak = C
	goto y
z:
	if uint32(H+14) < 15 {
		goto a
	}
	if I == 0 {
		goto a
	}
	base.MemoryFill(m, G, int32(0), I)
	goto a
	goto a
}
func Fn11935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, f, j, k, g, d, l, h, e, n, o, p int32
	i = m.G0
	c = i - 80
	m.G0 = c
	f = c + 16
	m.StepsLeft = a - 1
	j = Fn8215(m, l1, l2, f, 64, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		goto b
	}
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn4984(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(h+e))) = uint8(n)
	m.StepsLeft = a - 1
	o = Fn17670(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn726(m, l0, l3, o, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	base.MemoryCopy(m, h, f, e)
	goto e
}
func Fn11949(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, c, p, q, j, r, e, s, f, d, t, k, u, l, g int32
	var v, w, x, y, z, A, n, B, h int32
	_, _ = w, z
	i = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, _consts[117]))
	q = *(*int32)(unsafe.Add(b, _consts[118]))
	m.StepsLeft = a - 1
	j = Fn11914(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		h = i
		goto b
	}
	e = c + 12
	if e != 0 {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	k = t
h:
	if d == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = u
j:
	m.StepsLeft = a - 1
	g = Fn7795(m, 13195932, l0, e, k, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn11910(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	f = s
	goto d
e:
	d = f + 8
	goto f
g:
	k = 0
	goto h
i:
	l = 0
	goto j
k:
	m.StepsLeft = a - 1
	w = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11912(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto l
m:
	h = n
	goto b
}
func Fn11950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, c, p, q, j, r, e, s, f, d, t, k, u, l, g int32
	var v, w, x, y, z, A, n, B, h int32
	_, _ = w, z
	i = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, _consts[117]))
	q = *(*int32)(unsafe.Add(b, _consts[118]))
	m.StepsLeft = a - 1
	j = Fn11914(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		h = i
		goto b
	}
	e = c + 12
	if e != 0 {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	k = t
h:
	if d == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = u
j:
	m.StepsLeft = a - 1
	g = Fn11817(m, l0, l1, 13195932, e, k, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn11910(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	f = s
	goto d
e:
	d = f + 8
	goto f
g:
	k = 0
	goto h
i:
	l = 0
	goto j
k:
	m.StepsLeft = a - 1
	w = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11912(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto l
m:
	h = n
	goto b
}
func Fn11986(m *base.Module, l0 int32) {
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
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8740780
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8427040
	m.StepsLeft = a - 1
	Fn1401(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8860217
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8573220
	m.StepsLeft = a - 1
	Fn1401(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8860217
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8573265
	m.StepsLeft = a - 1
	Fn1401(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 13441664
	*(*int32)(unsafe.Add(b, uint32(c))) = 8629274
	m.StepsLeft = a - 1
	Fn1401(m, 2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1454(m, l0)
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
func Fn12006(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, B, s, C, h, c, D, E, e, F, t, u, i, j, v int32
	var w, G, H, x, f, y, g, z, I, k, A, J, l, n, o, p int32
	var q, K int32
	d = 0
	r = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != r {
		goto d
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[119]))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 8 {
		goto e
	}
	k = c
f:
	A = 1
	if k == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = 3
	n = h
	o = A
	p = J + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn673(m, l, o, p, q, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	s = 1
	m.StepsLeft = a - 1
	Fn672(m, s, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		l = r
		n = d
		o = d
		p = d
		q = 0
		goto c
	}
h:
	m.StepsLeft = a
	return
e:
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	e = *(*int32)(unsafe.Add(b, uint32(E)+16))
	if e == c {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if F&1 != 0 {
		goto i
	}
	x = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto b
	}
	if f != 0 {
		x = f
		goto j
	}
	g = y
b:
	z = g
k:
	if z != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[119]))
	k = I
	goto f
i:
	t = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if t == 0 {
		goto l
	}
	u = t + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = u - 1
	v = 0
	w = base.B2i32(j != v)
	if j == v {
		g = w
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+288))
	H = *(*int32)(unsafe.Add(b, uint32(G+i)))
	if H != c {
		u = j
		i = i + 4
		goto m
	}
	g = w
	goto b
l:
	z = 0
	goto k
g:
	l = 9
	n = h
	o = A
	p = d
	q = 18
	goto c
}
func Fn12075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, j, h, c, i, k, d, e, f, l, n, o int32
	g = 0
	j = *(*int32)(unsafe.Add(b, _consts[120]))
	if g < j {
		goto a
	}
	h = g
b:
	c = g
	i = 10886048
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
	n = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[121])))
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
func Fn12087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn12153(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[122]))
	if uint32(f) <= 5 {
		goto b
	}
	e = 8521194
c:
	m.StepsLeft = a - 1
	c = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4984(m, c&-8+24)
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
	Fn671(m)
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
	j = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[123])))
	e = j
	goto c
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn12182(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = j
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = uint16(h)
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
func Fn12273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn12271(m, l0, l1, l2, 0)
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
	d = Fn12267(m, l0, l1)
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
	i = Fn12268(m, l0, l1)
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
	s = Fn12259(m, 1, h, 0)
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
	e = Fn12268(m, l1, l0)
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
func Fn12278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn12271(m, l0, l1, l2, 0)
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
	d = Fn12267(m, l0, l1)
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
	i = Fn12268(m, l0, l1)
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
	s = Fn12259(m, 1, h, 0)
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
	e = Fn12268(m, l1, l0)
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
func Fn12285(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn12376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn4962(m)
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
	g = Fn12377(m, l0, f, c)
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
	Fn4936(m, c)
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
func Fn12381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4984(m, l2&-8+24)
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
	k = Fn12377(m, l0, c, l3)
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
	Fn4936(m, c)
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
	f = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	g = Fn12377(m, l0, f, l3)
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
func Fn12409(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8514062, c)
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
	p = Fn17891(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn5425(m, 0, r)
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
	Fn6189(m, d, h, d)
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
	Fn12408(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn12408(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6193(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12418(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn697(m, d, c+12, i)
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
	Fn673(m, k, l, n, n, j)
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
	Fn12462(m, y, o, l1)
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
	Fn672(m, g, g)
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
func Fn12443(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn697(m, d, c+12, i)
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
	Fn673(m, k, l, n, n, j)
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
	Fn12437(m, x-72, l1, o)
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
	Fn672(m, g, g)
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
func Fn12457(m *base.Module, l0 int32, l1 int32) {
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
	Fn12438(m, c)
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
func Fn12495(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn12386(m, e, n)
	a = m.M
	b = m.StepsLeft
	f = o
e:
	if f != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn12386(m, g, p)
	a = m.M
	b = m.StepsLeft
	h = q
g:
	if h != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn12386(m, i, r)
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
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 8848558, 1)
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
func Fn12497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	e = Fn4962(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	f = 0
	m.StepsLeft = a - 1
	Fn4509(m, e, 8, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c + 28
	m.StepsLeft = a - 1
	Fn12498(m, d, 8595984, 0, 8702540, 36)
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
	o = Fn12499(m, c+12, d, l2, 0, c+24, l3-g, l4)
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
	Fn12500(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12572(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn12558(m, c, l1)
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
	x = Fn12546(m, c, l1)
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
	v = Fn12555(m, c, l1)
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
	t = Fn12544(m, c, l1)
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
	r = Fn12541(m, c, l1)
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
	p = Fn12539(m, c, l1)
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
	d = Fn12571(m, c, h, i)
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
	k = Fn12531(m, d, l1)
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
	n = Fn12532(m, d)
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
func Fn12633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[131]))))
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
	Fn12590(m, l, c, 28)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
i:
	m.StepsLeft = a - 1
	o = Fn12669(m, l0, d, l2)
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[131]))))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g | r
	goto g
}
func Fn12713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12735(m *base.Module, l0 int32) {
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
	w = Fn2344(m, v)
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
func Fn12737(m *base.Module, l0 int32) {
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
func Fn12871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, j, e, d, g, k, l, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	b = Fn2350(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8307
	m.StepsLeft = c
	return 0
}
func Fn13024(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn710(m, i, 8514062, b+16)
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
	s = Fn12995(m, e, p, q, r)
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
	Fn4475(m, 0, 8788935, b)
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
func Fn13046(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn5426(m, q, l2+16, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn13043(m, l1, i, f, j)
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
	Fn5401(m, j)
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
	Fn4475(m, 0, 8788935, c)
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
	Fn680(m, 2, 8619116, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13055(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn5447(m, e)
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
	c = Fn17670(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4984(m, c&-8+24)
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
	q = *(*int32)(unsafe.Add(b, _consts[65]))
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
	Fn12408(m, 11, 1)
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
	Fn12408(m, 11, 1)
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
func Fn13078(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = 13448976
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p
h:
	m.StepsLeft = b - 1
	q = Fn13079(m, l1, l2, i)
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
	l = Fn13068(m, f, c, l1, l2)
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
	Fn13077(m, w, l, c)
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
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	i = n
	goto h
f:
	h = 13449024
	goto g
a:
	m.StepsLeft = b
	return
i:
	f = 0
	goto d
}
func Fn13121(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
	Fn12408(m, 11, 1)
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
func Fn13151(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4475(m, 0, 8788935, c)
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
	Fn4475(m, 0, 8788935, c+16)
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
func Fn13250(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5159(m)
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
	w = Fn5174(m, l0, 8848558)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5170(m, g, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[65]))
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
	x = 8893968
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
	W = Fn17569(m, o)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	Y = Fn17569(m, X)
	b = m.M
	a = m.StepsLeft
	if W-Y == 0 {
		goto i
	}
	D = 8891289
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
	ab = Fn17569(m, u)
	b = m.M
	a = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	ad = Fn17569(m, ac)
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
	ae = Fn1424(m, h, l1)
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
	ag = Fn1426(m, h, l1)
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
	Fn5158(m, g)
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
	U = Fn17569(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	V = Fn17569(m, k)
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
	Z = Fn17569(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn17569(m, r)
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
func Fn13299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12419(m, c+8, l1)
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
	Fn12462(m, r, s, l3)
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
	Fn4475(m, e, 8788106, c)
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
	Fn13297(m, l3, p, l0)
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
	Fn4476(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn13305(m *base.Module, l0 int32) {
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
	Fn4568(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, e)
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
	Fn4568(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4981(m, c)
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
	Fn4568(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, h)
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
	Fn4568(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4981(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13307(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn17657(m, e+16, l1+16, w)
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
	o = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13302(m, o)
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
	P = Fn4544(m, O, l1, c)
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
	q = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b - 1
	Fn13302(m, q)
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
	s = Fn4510(m)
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
	E = Fn4490(m, l1)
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
func Fn13323(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn710(m, h, 8471891, a)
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
	p = Fn5547(m, d, n, o)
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
	Fn4475(m, e, 8418996, e)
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
func Fn13338(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn13338(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		i = q
		goto d
	}
	goto e
	goto e
}
func Fn13360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, _consts[134])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 3
c:
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	m.StepsLeft = c - 1
	L = Fn13364(m, l0, l1, l2, o, l3+96, K, l4, l5)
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
func Fn13411(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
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
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn13414(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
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
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn13415(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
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
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn13417(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12408(m, 11, 1)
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
	d = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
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
func Fn13418(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn17670(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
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
	Fn12408(m, 11, 1)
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
func Fn13441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	D = Fn17657(m, e+16, l1+16, s)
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
	J = Fn4404(m, l0, l1, l2, l3, l4)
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
	y = Fn4490(m, l1)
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
	w = 13434128
	goto q
}
func Fn13465(m *base.Module, l0 int32) int32 {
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
	c = Fn13469(m, n)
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
	t = Fn13482(m, f, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13479(m, h, e, c-16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4369(m, c, l0)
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
func Fn13530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[135])))
	if c != 0 {
		goto b
	}
c:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	if e != 0 {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(b, _consts[137])))
	if g != 0 {
		goto f
	}
g:
	i = int32(*(*uint8)(unsafe.Add(b, _consts[138])))
	if i != 0 {
		goto h
	}
i:
	k = int32(*(*uint8)(unsafe.Add(b, _consts[139])))
	if k != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4652(m, 13450584)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(b, _consts[135])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4652(m, 13450568)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[136])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4652(m, 13450600)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[137])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4652(m, 13450632)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[138])) = 0
	goto i
j:
	m.StepsLeft = a - 1
	Fn4652(m, 13450616)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[139])) = 0
	goto k
}
func Fn13801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, d, l, e, c, n, o, p, q, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140])))
	if l2 < f {
		b = l3
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141])))
	if g < l2 {
		b = l3
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142])))
	if l1 < h {
		b = l3
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	if i < l1 {
		b = l3
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	if d == l {
		goto b
	}
	c = l0 + d<<2
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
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
func Fn13817(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn13819(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn14165(m *base.Module, l0 int32, l1 int64) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 11296256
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
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = j - l1
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(g))) = k + l1
	c = c + 16
	goto e
}
func Fn14197(m *base.Module, l0 int32, l1 int32) {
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
	Fn14187(m, l1, 11298560, q-p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14187(m, l1, c+6, 10)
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
func Fn14238(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn710(m, s, 8389063, c)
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
	Fn678(m, 1, 4, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn678(m, 2, 4, e)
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
func Fn14281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5001(m, e, f, j, 17)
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
func Fn14358(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[148]))))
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
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[148]))))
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
func Fn14593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, f, n, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	c = Fn14536(m, 7, l1+16, h, l4, 11973904, 4, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	d = Fn14536(m, 7, l2+16, j, l4, 11973904, 4, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn14587(m, c, d, 11973904, l3, l0)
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
	Fn4936(m, c)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	if g&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn14654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	l = Fn14575(m, l1+16, k, c+12, c+8, 1, 0)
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
	o = 13451120
	p = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	Fn17682(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[150])) = f
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[149])) = q
	if l5 != 16 {
		d = g
		goto a
	}
	m.StepsLeft = a - 1
	Fn14557(m)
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
	i = 13451120
	j = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	Fn17682(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[149])) = 0
	d = 0
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn14669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[151]))
	k = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a - 1
	c = Fn14527(m, l2, l3, l5, l4, j, k, d+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	f = Fn4984(m, e+1)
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
	Fn4936(m, c)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn14740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4441(m, l0, l1, 2, 0)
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
	o = Fn14682(m, l0-56, n, c, l2)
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
	q = Fn4422(m, l0, l1, l2, l3)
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
func Fn14759(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3210(m, i, r, s, c, c, c, c, c)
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
func Fn14777(m *base.Module, l0 int32) int32 {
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
	v = Fn4677(m, e)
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn14838(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, e, 8736447, e)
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
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	p = Fn528(m, o, 0, 8900015, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14849(m *base.Module, l0 int32, l1 int32) {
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
	Fn14795(m, c, 1)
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
	s = Fn14789(m, c, 0)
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
	Fn671(m)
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
	Fn4475(m, g, 8736447, g)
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
	Fn14788(m, c)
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
	z = Fn14789(m, c, 0)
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
func Fn14861(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, g, 8736447, g)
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
func Fn14869(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4969(m)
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
	Fn3210(m, f, s, t, c, g, g, l, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4691(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c)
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
func Fn14881(m *base.Module, l0 int32) {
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
	Fn4652(m, l0+48)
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
	u = Fn4985(m, g, 40)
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
	Fn100(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4652(m, q+r*40+8)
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
func Fn14901(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn17670(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4984(m, c&-8+24)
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
	Fn671(m)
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
	Fn4475(m, f, 8716521, f)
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
func Fn14967(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn14957(m, f, d)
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
	Fn14956(m, d)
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
	Fn671(m)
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
	Fn4475(m, e, 8716521, e)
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
	s = Fn14957(m, f, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15015(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[154]))
	if i != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if k&4 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn15011(m, c+8, l0, l1)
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
	u = Fn4567(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
f:
	m.StepsLeft = a - 1
	Fn15013(m, c+8)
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
	Fn4475(m, e, 8723602, e)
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
	n = Fn4567(m, l0, l)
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
	r = Fn4564(m, l0, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto f
}
func Fn15065(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, g, i, d, j, k, e, l int32
	m.StepsLeft = c - 1
	b = Fn4959(m)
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
func Fn15068(m *base.Module, l0 int32, l1 int32) {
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
	Fn4936(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn15070(m *base.Module, l0 int32, l1 int32) {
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
	Fn4936(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn15075(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3210(m, e, l0, i, c, d, d, d, d)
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
	n = Fn4665(m, c, 0)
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
	Fn4652(m, c)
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
func Fn15076(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8602785, c)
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
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	q = Fn507(m, p, 8577269, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15089(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
func Fn15097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4966(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn99(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 12105856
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
	Fn4475(m, g, 8700082, g)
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
func Fn15098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, f, l, n, o, d, p, q, g, r, s int32
	var t int32
	var u int64
	h = 13435352
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[49])) = i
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
	g = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	m.StepsLeft = b - 1
	s = Fn4390(m, l0)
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
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	if f == l {
		goto f
	}
	d = f
g:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = q + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4648(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[49]))
		d = o
		goto g
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn15123(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn710(m, h, 8389265, c)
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
	d = Fn15124(m, k-16, l)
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
func Fn15133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn15137(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 13434128
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[156]))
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
	Fn3210(m, g, l0, d, l3, 1, h, i, i)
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
	j = 13434128
h:
	e = j
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn15124(m, l0-16, l1)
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
func Fn15173(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
func Fn15186(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3210(m, e, l0, i, c, d, d, d, d)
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
	n = Fn4665(m, c, 0)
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
	Fn4652(m, c)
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
func Fn15458(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, d, n, e, o, f, g, c, p, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if j != 0 {
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < l {
		goto b
	}
c:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(d)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = n + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if e == d {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15384(m, e, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	g = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if g == 0 {
		goto a
	}
	c = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p + 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if h != 0 {
		c = h
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn15463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, n, o, p, q, f, r, g, s, h, i, j, t int32
	var e int32
	m.StepsLeft = a - 1
	d = Fn15683(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+56))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c)+26)))
	p = *(*int32)(unsafe.Add(b, uint32(c)+64))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+70)))
	f = p + q<<1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = 8
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	h = *(*int32)(unsafe.Add(b, uint32(n+o&(r<<(uint(g)%32)|s))))
	i = 16711935
	m.StepsLeft = a - 1
	j = Fn15698(m, l0, base.I32_rotr(h&i, g)|base.I32_rotr(h, int32(24))&i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	e = j
c:
	m.StepsLeft = a
	return e
b:
	e = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if d == 16 {
		goto d
	}
	e = d
	goto c
	goto d
}
func Fn15468(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, h, i, e, j, k, l, n, f, d, o, p, q int32
	_ = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j < l1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	d = f
c:
	o = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if d == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c
	return q
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g&144 != 0 {
		goto g
	}
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	m.StepsLeft = c
	return e
g:
	m.StepsLeft = c - 1
	Fn15389(m, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	k = Fn15385(m, b, l1, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = n
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	base.MemoryFill(m, d, int32(0), l1)
	goto f
}
func Fn15487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, i, j, k, l, b, e, f, n, o, p, h, q int32
	g = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = l + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	f = d
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if o == 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c - 1
	j = Fn15499(m, l0, g, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = j
		goto b
	}
	m.StepsLeft = c
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = p + f*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l5
	q = 253
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(q)
	goto d
}
func Fn15502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d, j, k, l, n int32
	c = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = h + (i-1)*20
	if c < 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn15489(m, l0, d, l1, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	if c == -12 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15503(m, e, c, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
f:
	if c == -3 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	if c != -12 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n + 1
	goto a
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if j == 0 {
		goto f
	}
	goto d
g:
	l = 253
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b
	return
}
func Fn15519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, l, d, n, i, o, g, p, e, q, j, r, c, s, t int32
	var h int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if k&4 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if p&2 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	j = Fn15520(m, l0, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 0 {
		h = j
		goto d
	}
	c = e
a:
	m.StepsLeft = b - 1
	s = Fn15520(m, l0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = s
d:
	m.StepsLeft = b
	return h
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if l&2 != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	i = Fn15520(m, l0, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if i == 0 {
		c = d
		goto a
	}
	h = i
	goto d
h:
	c = f
	goto a
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if n&2 != 0 {
		c = d
		goto a
	}
	goto j
b:
	m.StepsLeft = b
	return 0
f:
	c = g
	goto a
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if q&2 != 0 {
		c = e
		goto a
	}
	goto c
	goto c
}
func Fn15531(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _, _ = k, r, t
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	d = Fn15352(m, 8418634, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn15388(m, j, d, -1, e, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[157]))
	if n != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
d:
	o = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 13453036
	s = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = s - p
	t = 13453072
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = u - 1
	goto e
}
func Fn15588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, l, n, h int32
	var o, f, i, p, e int64
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 36 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	if i <= f {
		goto c
	}
	if 0 <= f {
		e = i
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(d)+16))
	e = p
a:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l2))) = e
d:
	h = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	g = 12
	if l1 != g {
		h = g
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	l = Fn15352(m, 8905021, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = l
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	e = f
	goto a
}
func Fn15605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, b, h, i, c, j int32
	var d, k, f, l int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = g
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
		i = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
		c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if j == 0 {
			b = c
			continue
		}
		break
		break
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k + f
	l = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l + f
	m.StepsLeft = e
	return c
}
func Fn15652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, e, i, j, d, k, l, n int32
	f = m.G0
	b = f - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h == 0 {
		d = 8986334
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if e == 0 {
		d = 8945047
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 3
	m.StepsLeft = c - 1
	i = Fn15353(m, 100, b+32, 8945037, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = i
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = base.I32_div_s(l2-l3, int32(20))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn15322(m, l1, 8774152, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 144
		m.StepsLeft = c
		return
	}
b:
	m.StepsLeft = c
	return
}
func Fn15764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, b, o, p, f, c, q, r, d, g, h int32
	var s, i, j, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l1 != 0 {
		if l1 < 0 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+36))
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			s = base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10, base.I64_extend_i32_s(o+p))
			f = base.I32_wrap_i64(s)
		} else {
			f = l1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		i = 1000000000
		q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = *(*int32)(unsafe.Add(a, uint32(b)+32))
		j = base.I64_div_s(0-base.I64_extend_i32_s(c)<<10, base.I64_extend_i32_s(q+r))
		if i <= j {
			k = i
		} else {
			k = j
		}
		d = base.I32_wrap_i64(k)
	} else {
		d = c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g < d {
		h = d
	} else {
		h = g
	}
	return h
}
func Fn15893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, d, i, j, f, k, l, n, o int32
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
b:
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15505(m, n, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return l1
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l2
	if l4 == 0 {
		goto c
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(l4)))
	if g == e {
		f = e
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	m.StepsLeft = a - 1
	d = Fn15347(m, h, base.I64_extend_i32_u(c)+1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto d
	}
	if c != 0 {
		goto g
	}
h:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(j)
	f = d
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = f
	m.StepsLeft = a
	return l1
a:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, d, g, c)
	goto h
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15505(m, k, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, c, g, h, d, i, j, k, o, p, q, e, l int32
	_ = o
	f = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	if l1 == f {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g <= 0 {
		goto a
	}
	h = g
	d = l1 + 8
	i = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l0
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 10092
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 10093
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 10102
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if j != 0 {
		goto c
	}
	e = h
d:
	l = i + 1
	if l < e {
		h = e
		d = d + 16
		i = l
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	o = Fn15485(m, c+4, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l1)))
		e = q
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn16027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, j, b, f, k, g, l, n, c, o, p, h, q, r int32
	var i int64
	_ = q
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if f == e {
		c = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if k != 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < f {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+f<<4-8)))
	c = n
a:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if p == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10083
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if c == h {
		goto b
	}
	m.StepsLeft = d - 1
	q = Fn15485(m, b+4, c)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	m.StepsLeft = d
	return c
c:
	m.StepsLeft = d
	return 0
}
func Fn16036(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, h, i, j, k, l, n, o, p, d, e, q, r, s, t int32
	var u, v, g int32
	_, _ = n, u
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if c != 0 {
		goto c
	}
	f = 1
d:
	m.StepsLeft = a - 1
	Fn16034(m, l0, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	d = 0
	e = p<<2 + 12121584
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+83)))
	if r == 0 {
		goto g
	}
b:
	g = d + 40
	if c*40 != g {
		d = g
		e = e + 4
		goto f
	}
h:
	m.StepsLeft = a
	return
c:
	f = c
	goto d
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+83)))
	if j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	n = Fn15452(m, k, l, -1, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	u = Fn15452(m, s+d, t, -1, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16099(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, B, C, j, e, k, D, g, l, d, n, E, F, o, f int32
	var p, G, h, q, r, s int32
	var t, u, v, w, H, x, y, z, A int64
	c = l0
	t = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		i = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if i&131072 != 0 {
			e = 52
		} else {
			B = *(*int32)(unsafe.Add(b, uint32(c)+12))
			if B != 0 {
				e = 28
			} else {
				C = *(*int32)(unsafe.Add(b, uint32(c)+20))
				if C != 0 {
					j = 28
				} else {
					j = 12
				}
				e = j
			}
		}
		if i&2048 != 0 {
			g = e
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(c)+8))
			if k == 0 {
				g = e
			} else {
				m.StepsLeft = a - 1
				D = Fn17670(m, k)
				b = m.M
				a = m.StepsLeft
				g = D&1073741823 + e + 1
			}
		}
		u = base.I64_extend_i32_u((g + 7) & -8)
		l = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if l != 0 {
			d = l
			v = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(d)+4))
				if n&131072 != 0 {
					f = 52
				} else {
					E = *(*int32)(unsafe.Add(b, uint32(d)+12))
					if E != 0 {
						f = 28
					} else {
						F = *(*int32)(unsafe.Add(b, uint32(d)+20))
						if F != 0 {
							o = 28
						} else {
							o = 12
						}
						f = o
					}
				}
				if n&2048 != 0 {
					h = f
				} else {
					p = *(*int32)(unsafe.Add(b, uint32(d)+8))
					if p == 0 {
						h = f
					} else {
						m.StepsLeft = a - 1
						G = Fn17670(m, p)
						b = m.M
						a = m.StepsLeft
						h = G&1073741823 + f + 1
					}
				}
				w = base.I64_extend_i32_u((h + 7) & -8)
				q = *(*int32)(unsafe.Add(b, uint32(d)+12))
				if q != 0 {
					m.StepsLeft = a - 1
					H = Fn16099(m, q)
					b = m.M
					a = m.StepsLeft
					x = H + w
				} else {
					x = w
				}
				y = x + v
				r = *(*int32)(unsafe.Add(b, uint32(d)+16))
				if r != 0 {
					d = r
					v = y
					continue
				}
				break
				break
			}
			z = y + u
		} else {
			z = u
		}
		A = z + t
		s = *(*int32)(unsafe.Add(b, uint32(c)+16))
		if s != 0 {
			c = s
			t = A
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return A
}
func Fn16118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, l, i, c, f, j, n, o, p, q, r, s, d, k int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&128 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g | 128
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	c = e + 52
	f = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-36)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j)+29)))
	if n&64 == 0 {
		d = f
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-31))))
	if o&4 == 0 {
		d = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn16102(m, l, j, q, 64)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	d = s
b:
	k = i + 1
	if k < d {
		i = k
		c = c + 48
		f = d
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
}
func Fn16154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, d, j, e, f, k, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h - 168 {
	case 0, 11:
		b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if i <= b {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+b<<2+4)))
			if d <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
			}
		}
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&3 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		if k <= e {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f+e<<2+4)))
			if g <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
			}
		}
	}
	return 0
}
func Fn16155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, b, d, o, p, q, f, g int32
	var e, h, i, j, r int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l != n {
		goto a
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if b < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if o&96 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+b*12)+10)))
	if q&96 == 0 {
		goto b
	}
	e = -1
	h = int64(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if 63 < h {
		goto c
	}
	i = e<<(uint(h)%64) ^ e
d:
	j = i
e:
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | r
a:
	return 0
b:
	f = 63
	if uint32(f) <= uint32(b) {
		goto f
	}
	g = b
g:
	j = int64(1) << (uint(base.I64_extend_i32_u(g)) % 64)
	goto e
c:
	i = e
	goto d
f:
	g = f
	goto g
}
func Fn16221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, l, n, j, d, o, p, q, r, h, s, i, t int32
	var u, v, e int64
	var k float64
	_ = r
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&36 != 0 {
		goto d
	}
	if f&8 != 0 {
		goto e
	}
	g = 0
	if f&18 == g {
		h = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		h = g
		goto a
	}
	n = m.G0
	j = 16
	d = n - j
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	r = Fn15480(m, o, d+8, p, q)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + j
	e = v
b:
	if 40 < uint64(e) {
		goto f
	}
	h = base.I32_wrap_i64(e)
a:
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[162])))
	i = s
c:
	m.StepsLeft = b - 1
	Fn15451(m, l0, i, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = b
	return
f:
	i = 0
	goto c
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	e = u
	goto b
e:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_gt(base.F64_abs(k), float64(9.223372036854775e+18)) != 0 {
		i = 0
		goto c
	}
	e = base.I64_trunc_sat_f64_s(k)
	goto b
g:
	m.StepsLeft = b
	return
}
func Fn16267(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o, p, q, r, s int32
	var t, u int32
	_, _ = p, r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = i
d:
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15459(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	g = Fn15468(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 13453036
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = q - n
	r = 13453072
	s = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = s - 1
	goto f
}
func Fn16287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, h, d, c, l, g, e, n, f, i, o, p, q int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 118 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&128 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == l {
		goto b
	}
	g = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != l1 {
		g = e
		goto c
	}
	f = e
	i = g + 12
d:
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(i))) = o
		p = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 1
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	f = d
	i = h + 300
	goto d
}
func Fn16415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, d, k, e, l, f, g, h int32
	if 2 <= uint32(l1-4) {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn17670(m, 12115520)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(l)
	f = d
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	h = 1
f:
	m.StepsLeft = b
	return h
a:
	if l1 != 1005 {
		h = 0
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	f = j
	g = 4
	goto e
b:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, e, int32(12115520), c)
	goto d
}
func Fn16427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, l, e, f, n, o, p, q, r, g, s, t, u int32
	var v, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if j&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l) < uint32(e+l2) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	p = Fn15507(m, o, l1, l2, e, 10057)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = r + l2
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(s) <= uint32(g) {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = l2
g:
	m.StepsLeft = b
	return i
b:
	d = 0
	m.StepsLeft = b - 1
	Fn17415(m, d, 2, 8398720, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
c:
	f = 0
	m.StepsLeft = b - 1
	Fn17415(m, f, 2, 8825736, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	i = -1
	goto g
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	u = t | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = v
	goto f
}
func Fn16440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, n, r, o, c, s, t, u, v, w, f, g, h, x, y int32
	var z, A, B, C, D, E, i, j, p, e, F, d, G, H, I, k int32
	m.StepsLeft = b - 1
	l = Fn16435(m, l0, l2)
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
	H = Fn3144(m, l, d, 0)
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
	n = Fn16433(m, l0)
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
func Fn16462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn4987(m, l1, 2, 1)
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
	i = Fn4988(m, l1, 2, 1)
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
func Fn16507(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn710(m, h, 8593979, c)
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
	Fn16629(m)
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
func Fn16556(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn710(m, i, 8792529, b)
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
	Fn16552(m, f, s, t, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[153]))
	g = 0
	m.StepsLeft = c - 1
	q = Fn528(m, p, g, 8453954, g)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16570(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(b, _consts[153]))
	h = 0
	m.StepsLeft = a - 1
	v = Fn528(m, u, h, 8741013, h)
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
	Fn671(m)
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
	n = *(*int32)(unsafe.Add(b, _consts[153]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn528(m, n, e, 8454005, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, _consts[153]))
	g = 0
	m.StepsLeft = a - 1
	r = Fn528(m, q, g, 8823696, g)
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
func Fn16616(m *base.Module, l0 int32) {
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
	E = Fn3125(m, c, 3)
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
	w = Fn4567(m, v, c)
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
func Fn16620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1925(m, l1, f+16, j, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[40]))
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4652(m, l1)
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
func Fn16623(m *base.Module, l0 int32) {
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
	e = Fn4984(m, d&-8+24)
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
func Fn16664(m *base.Module, l0 int32, l1 int32) {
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
	Fn181(m, l1, f, e, e, e)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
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
func Fn16668(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16671(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16672(m *base.Module, l0 int32, l1 int32) {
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
	Fn16673(m, l0, l1, o, 0, f, g, h)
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
	d = *(*int32)(unsafe.Add(a, _consts[40]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = b - 1
	Fn4475(m, e, 8454132, e)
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
func Fn16684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, g, c, d, l, h, n int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	j = Fn719(m, l0, i)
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
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn16691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, f, d, l, n, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	i = Fn719(m, l2, h)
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
func Fn16703(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16705(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn16682(m, h)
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
	Fn16692(m, i, j, d, l1)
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(b, _consts[40]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = a - 1
	Fn4475(m, g, 8454132, g)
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
	Fn16691(m, j, d, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn16709(m *base.Module, l0 int32, l1 int32) {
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
	Fn16710(m, c+8, l1, 1)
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16727(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn16728(m, c+8)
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16728(m *base.Module, l0 int32) int32 {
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
	n = Fn4771(m, d+8)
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
		k = *(*int32)(unsafe.Add(a, _consts[0]))
		l = *(*int32)(unsafe.Add(a, uint32(k)+228))
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4960(m)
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
func Fn16730(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(b, _consts[40]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = a - 1
	Fn4475(m, g, 8454132, g)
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
func Fn16769(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, g, 8563453, g)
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
func Fn16770(m *base.Module, l0 int32, l1 int32) {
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
	Fn16710(m, c+8, l1, 1)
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16780(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16798(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16801(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16812(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn710(m, z, 8795212, d)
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
	L = Fn17657(m, f+16, c+16, t)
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
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	m.StepsLeft = b - 1
	Fn4475(m, o, 8454132, o)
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
	G = Fn4490(m, c)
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
func Fn16887(m *base.Module, l0 int32, l1 int32) {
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
	Fn16673(m, l0, l1, o, 0, d, 8, i)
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
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	i = q
	goto e
}
func Fn16957(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16959(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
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
func Fn16971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, d, e, o int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[173])))
	if f == 1 {
		goto c
	}
	h = 1
	*(*uint8)(unsafe.Add(b, _consts[173])) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn3207(m, 0, l0, l3, l1, l2)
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
	*(*uint8)(unsafe.Add(b, _consts[173])) = uint8(n)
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
	*(*uint8)(unsafe.Add(b, _consts[173])) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = c
	m.StepsLeft = a - 1
	Fn17415(m, c, 2, 8529869, c)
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
	Fn4652(m, l3)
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
	Fn4652(m, e)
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
func Fn16974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16971(m, 13454472, 1, b+16, b)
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
	Fn4652(m, b)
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
func Fn16978(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn17010(m)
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
	Fn16971(m, 13454536, d, d, e)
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
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	if q == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4652(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = d
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[175]))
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
	w = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	h = w
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4475(m, r, 8579770, c)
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
	h = 8596925
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = v + 16
	goto c
}
func Fn16980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = 13454488
g:
	m.StepsLeft = b - 1
	Fn16971(m, f, 2, c+16, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn16972(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c)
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
	f = 13454568
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn17026(m *base.Module, l0 int32, l1 int32) {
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
	Fn17415(m, 0, l0, 8514042, c+16)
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
	Fn17415(m, 0, l0, 8899355, c+32)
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
	Fn17415(m, 0, l0, 8898202, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17064(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4506(m, h, 8714182, 10)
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
	v = Fn4723(m, l, i)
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
	Fn4469(m, 2, 8889714, c+n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	y = Fn4506(m, h, 8715516, 10)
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
	A = Fn4723(m, r, o)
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
	Fn4469(m, 2, 8889829, c)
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
func Fn17067(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, i, j, e, d, f, s, t, k, l, n, g, u, o int32
	var h, v, p, w int32
	c = 0
	*(*uint16)(unsafe.Add(a, _consts[173])) = uint16(c)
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
	j = Fn326(m, 8530889, 20)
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
	n = Fn326(m, 8530838, 25)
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
	o = Fn17845(m, g, 13336848)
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
	t = Fn17659(m, e, s)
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
	Fn17025(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto n
	}
	m.StepsLeft = b
	return
}
func Fn17091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn4475(m, e, 8585420, e)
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
	Fn17024(m, 8436248)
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
	Fn17026(m, 2, 8635587)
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
	w = Fn17647(m, l1+16)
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
	r = Fn4701(m, l1+16, g, 8638543, g)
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
	t = Fn4701(m, l1+16, h, 8488266, h)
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
	v = Fn4701(m, l1+16, j, 8574873, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn17415(m, 8565779, 8192, 8727998, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn4475(m, e, 8585420, e)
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
	Fn17024(m, 8436248)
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
	Fn17026(m, 2, 8635587)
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
	w = Fn17647(m, l1+16)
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
	r = Fn4701(m, l1+16, g, 8638543, g)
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
	t = Fn4701(m, l1+16, h, 8488266, h)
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
	v = Fn4701(m, l1+16, j, 8574873, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn17415(m, 8565779, 8192, 8728422, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17129(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, h, 8735847, h)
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
func Fn17134(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
func Fn17171(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn17670(m, g)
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
	d = Fn4984(m, c&-8+24)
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
func Fn17218(m *base.Module, l0 int32, l1 int32) int32 {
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
		i = *(*int32)(unsafe.Add(a, _consts[127]))
		m.StepsLeft = b
		return i
	}
	c = e - l1
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn17224(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, t, d, g, u, v, w, l, x, n, y, o, p, h, z int32
	var A, c, q, r, B, e, s, f, C, D, E, F, G, i int32
	j = 0
	m.StepsLeft = b - 1
	k = Fn17221(m, l0)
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
	D = Fn4538(m, f)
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
func Fn17241(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+52, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 11032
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17243(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+72, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 11033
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17244(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+92, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 11034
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17245(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+112, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 11035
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17246(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+132, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 11036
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17247(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+152, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 11037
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17248(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+172, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = 11038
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17249(m *base.Module, l0 int32, l1 int32) {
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
	Fn17242(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17240(m, d+192, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 11039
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
	Fn709(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8621819, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17272(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4390(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4538(m, j)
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
	s = Fn17315(m, l0-f, r, d)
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
	u = Fn4542(m, g, q, d)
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
func Fn17273(m *base.Module) int32 {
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
	l = 13454920
	n = *(*int32)(unsafe.Add(a, _consts[202]))
	d = 44
	m.StepsLeft = b - 1
	o = Fn4506(m, n+d, 8583314, 4)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, _consts[203])) = q
	r = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	s = Fn4506(m, r+d, 8595984, 3)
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
	h = 13455072
	i = *(*int32)(unsafe.Add(a, _consts[200]))
	c = 1
	*(*int32)(unsafe.Add(a, _consts[200])) = i + c
	j = 13455164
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
func Fn17347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, g, l, h, i, n, o, c, p, e, q, r, j, s, t int32
	var u, f int32
	m.StepsLeft = a - 1
	d = Fn17346(m, l0)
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
	j = Fn5297(m, r, 8846388)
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
	Fn5328(m, t)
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
	g = Fn17336(m, l0, l1)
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
func Fn17361(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = Fn711(m, j, e, 8802259, c)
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
	Fn4475(m, g, 8453912, g)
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
func Fn17374(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn711(m, j, e, 8802259, c)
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
	s = Fn17346(m, f)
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
	Fn4475(m, g, 8453912, g)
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
func Fn17379(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn711(m, j, e, 8802259, c)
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
	s = Fn17334(m, f)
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
	Fn4475(m, g, 8453912, g)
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
func Fn17443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn1429(m, l1+16)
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
	e = 8617795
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
func Fn17453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	q = 8414271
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
	n = 8608946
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
	j = 8594732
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
	g = 8598367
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
func Fn17557(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, f, b, t, u, h, i, j, k, v, w, l, n, c, d, o int32
	var p, q, r, g int32
	s = m.G0
	f = s - 400
	m.G0 = f
	b = f + 10
	t = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[214])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(k)
	v = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = v
	w = *(*int32)(unsafe.Add(a, _consts[216]))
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
func Fn17580(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn17616(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, g, h, i, j, k, l, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	e = -1
	m.StepsLeft = a - 1
	g = Fn17615(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, 1)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		d = e
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	d = l
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn17747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, b, f, g, h, i, j, k, l, c, n int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l7)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, c, c)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l7)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, b, b)
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn10787(m, l0, l1, l2, l9, l10, 5990, 5991, l5, l6, 5992, 5993)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a - 1
	i = Fn10787(m, l0, l1, l2, l9, l8, 5990, 5991, l5, l6, 5992, 5994)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
}
func Fn17764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, g, o, h, p, d, i, q, j, f, r, s, t, u int32
	var v, e, w, x, k int32
	_ = u
	l = m.G0
	c = l - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	i = Fn6973(m, l2, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i <= 0 {
		e = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8842(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6296(m, f, j, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6285(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = s
b:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11710(m, w, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = e
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		k = g
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn17812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn17853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = Fn4510(m)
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
	Fn671(m)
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
	Fn737(m, l1, c)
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
func Fn17856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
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
func Fn17869(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3004(m, q, l2, l1)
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
	Fn673(m, f, h, 0, i, g)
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
	Fn672(m, k, k)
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
	w = Fn17670(m, d+p)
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
	n = Fn690(m, c, l)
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
