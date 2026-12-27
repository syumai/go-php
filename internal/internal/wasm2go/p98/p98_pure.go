package p98

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p92"
	"unsafe"
)

func Fn97(m *base.Module, l0 int32) {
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
	Fn4665(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn709(m, c)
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
	Fn4665(m, e)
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
	Fn4966(m, c)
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
	Fn4404(m, d)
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
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, n, f, e, g, o, p, q, r, s, h, i int32
	_ = p
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn719(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5014(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+f))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	p = Fn115(m, g, o, e, 8637256, 11, e, 1, c, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if s != 0 {
		goto e
	}
	h = 0
f:
	i = h
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	i = -1
	goto g
c:
	base.MemoryCopy(m, f, l2, l3)
	goto d
e:
	h = -1
	goto f
}
func Fn128(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, q, g, r, s, c, t, h, i, j, u, f int32
	var k, v, d, w int32
	var x int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn129(m, l0+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn130(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+48))
	r = *(*int32)(unsafe.Add(a, uint32(g)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto c
	}
	if h&255 == 10 {
		goto e
	}
	f = c
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	d = f
c:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if u == 0 {
		d = j
		goto c
	}
	f = j
	goto f
}
func Fn148(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, q, r, d, s, e, t, i, u, j, k, l, f, n, g int32
	var v, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	e = s << 2
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t == 1 {
		goto d
	}
	i = 13594256
e:
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	j = u << 2
	k = *(*int32)(unsafe.Add(b, uint32(e+(d+j))))
	switch k {
	case 0, 2:
		goto a
	default:
	}
	l = 4
	f = e - l
	n = k
	g = j + e + d + l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	o = 4
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	if p != 0 {
		f = f - o
		n = p
		g = g + o
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, _consts[2]))
	r = *(*int32)(unsafe.Add(b, uint32(q+c)))
	d = r
	goto c
d:
	i = 13594260
	goto e
g:
	m.StepsLeft = a
	return
}
func Fn207(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, h, l, n, o, e, d, p, q, r, s, t int32
	var f int32
	_ = j
	g = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == g {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	j = Fn4597(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 2 {
		f = h
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	o = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = o
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4598(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = t
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f - 1
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	f = g
	goto b
a:
	m.StepsLeft = a
	return
g:
	e = e - 1
	d = d + (l<<1&8 ^ 24)
	goto d
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if p == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
	goto f
}
func Fn209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, e, l, f, g, n, o, p int32
	_ = k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if h&1 != 0 {
		goto c
	}
	k = 13689600
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	if l1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = 13689968
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4682(m, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = b - 1
	Fn4505(m, c, 8520949, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn530(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn4682(m, l0+112)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto f
}
func Fn225(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn199(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if g&64 == 0 {
		goto b
	}
	d = c - 48
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c-44)))
	if j&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4665(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4682(m, l0+56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, l0+72)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+96)))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if 2 <= uint32(q) {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn4395(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4404(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn4682(m, l0+88)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4598(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4966(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, k, f, g, h, l, n, i, o, p, q, r, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(j) <= uint32(l2) {
		d = -1
		goto a
	}
	e = l1 + l2*24
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	k = *(*int32)(unsafe.Add(a, uint32(e)+44))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if f&65280 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&15 != 8 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4686(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	i = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 11 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3236(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = -1
a:
	m.StepsLeft = b
	return d
d:
	h = g & 128
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn356(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(z)+264))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != A {
		goto a
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn4731(m, c+q, g, p+q, g)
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
	H = Fn392(m, l0, f, 1)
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
	Fn356(m, l0, e+8)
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
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(D)+260))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != E {
		f = c
		goto b
	}
	s = 16
	m.StepsLeft = b - 1
	F = Fn4731(m, c+s, i, r+s, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		f = c
		goto b
	}
	t = l0
	goto d
}
func Fn367(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = i
	j = 0
	m.StepsLeft = b - 1
	Fn4539(m, i, j, 155, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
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
	g = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn4539(m, g, p, 156, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	G = Fn4585(m, F, l0, d)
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
func Fn386(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, h, f, i, j, g, c, l, b, k, n int32
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 160 <= uint32(h-f) {
		goto a
	}
	i = 176
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = d - 1
	c = Fn5014(m, g)
	a = m.M
	d = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 176
	b = c + 16
e:
	base.MemoryCopy(m, b, l0, int32(156))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n & -129
	m.StepsLeft = d
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 160
	b = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = d
	return 0
}
func Fn469(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, r, g, s, d, t, u, h, i, v, j, k, l, n, w int32
	var c, o, x, y, z, A, B, C, p, q int32
	e = 0
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn690(m, d, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	j = d
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn673(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if x == 92 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn4537(m, o, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
g:
	if p != 0 {
		goto h
	}
	q = 2
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn672(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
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
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	c = u
	goto b
f:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn4535(m, o, c+17, y-1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto g
h:
	q = 3
	goto i
}
func Fn471(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[9]))
	h = *(*int32)(unsafe.Add(b, _consts[10]))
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
	Fn737(m, l1, c)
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
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto g
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	if l0 != 0 {
		goto c
	}
	d = g
d:
	m.StepsLeft = c - 1
	h = Fn719(m, b+16, d)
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
	Fn501(m, t)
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
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	m.StepsLeft = c - 1
	Fn789(m, d, k, n, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+108))
	m.StepsLeft = c - 1
	Fn789(m, d, p, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	m.StepsLeft = b - 1
	c = Fn798(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4753(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 13595204
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 13595080
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn518(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.StepsLeft = b - 1
	c = Fn798(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4753(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 13595204
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 13595080
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	m.StepsLeft = b - 1
	c = Fn798(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4753(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 13595204
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 13595080
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+104))
	m.StepsLeft = b - 1
	c = Fn798(m, j, v, x, 1, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4753(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 13595204
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 13595080
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, d, h, l, n, o, p, q, c, r, s, t, u, f int32
	var i, v, g int32
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return g
c:
	if i != 10 {
		g = f
		goto b
	}
	v = 10
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(v)
	g = f + 1
	goto b
d:
	d = 0
	h = 42
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == d {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, e+15, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(e)+15)))
	if o != 0 {
		goto g
	}
	c = -1
h:
	if base.B2i32(c == -1)|base.B2i32(c == 10) != 0 {
		f = d
		i = c
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(c)
	d = d + 1
	h = c
	goto e
f:
	f = l2
	i = h
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	c = q
	goto h
}
func Fn589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, e, h, f, o, i, p, g, q, j int32
	k = l0
	m.StepsLeft = a - 1
	c = Fn577(m, 32)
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
	q = *(*int32)(unsafe.Add(b, _consts[12]))
	if d == -1 {
		j = q
	} else {
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a
	return c
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn607(m, l0, u, l3, l4)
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
	p = Fn5047(m, l0, h, 0)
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
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn620(m, l0, u, l2)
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
	d = Fn18585(m, l3)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = a - 1
	q = Fn5047(m, l0, h, 0)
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
func Fn635(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[13]))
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
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8852314, 5)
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
	n = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8952311, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	k = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8852262, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8852257, 4)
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
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, f, d, h, i, j, k, e, l, n, o, p, q int32
	_, _ = l, p
	g = m.G0
	b = g - 304
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l0
	f = b + 48
	m.StepsLeft = a - 1
	d = Fn18554(m, f, 256, 8928625, b+32)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, _consts[12]))
	if i != l1 {
		goto c
	}
	e = d
d:
	if l2 != 0 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(c, _consts[14]))
	m.StepsLeft = a - 1
	p = Fn507(m, o, b+48, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 304
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	m.StepsLeft = a - 1
	j = Fn18554(m, d+f, 256-d, 8759217, b+16)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j + d
	goto d
e:
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	m.StepsLeft = a - 1
	l = Fn18554(m, b+48+e, 256-e, 8928546, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn713(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, f, i, j, g, b, l, d, n, o, p int32
	var k int64
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(h-f) {
		goto a
	}
	i = 32
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = c - 1
	b = Fn5014(m, g)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	d = b + 16
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = d
	m.StepsLeft = c
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	d = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = c
	return 0
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	A = Fn4579(m, l, l1, l2, c+8)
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
	y = Fn4588(m, l, x, c+8)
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
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, e, f, i, j, k, l, n, o int32
	var p int64
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e = h + l0*20
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(f&33554431 == d)|l4&f == d {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	m.StepsLeft = c - 1
	l = Fn4801(m, b+32)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn4499(m, l3, 8736771, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, p, f, q int32
	_, _ = g, l
	g = 13689604
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	m.StepsLeft = b - 1
	c = Fn5014(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, l4, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[15])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, f, p int32
	_ = g
	g = 13689604
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	m.StepsLeft = b - 1
	c = Fn5014(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l1, c, e)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[15])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, p, k, l, n, q, r, s, t, u, i int32
	var j, o, v int32
	c = l1
	d = l2
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + e
	if d == 0 {
		goto d
	}
	g = d - 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h == 43 {
		goto e
	}
	if base.B2i32(h != 37)|base.B2i32(uint32(g) < 2) != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 6) == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		goto a
	}
	n = c + 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	r = Fn852(m, q)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	m.StepsLeft = a - 1
	t = Fn852(m, s)
	b = m.M
	a = m.StepsLeft
	u = t + r<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
	i = c + 2
	j = d - 3
b:
	o = 1
	c = i + o
	d = j
	e = e + o
	goto c
d:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(v)
	m.StepsLeft = a
	return e
e:
	p = 32
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	i = c
	j = g
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(h)
	i = c
	j = g
	goto b
}
func Fn996(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, h, e, g, k, l int32
	var f, i, n int64
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 246 <= uint32((d-58)&255) {
		goto a
	}
	switch d - 43 {
	case 0, 2:
		goto a
	case 1:
		goto c
	default:
	}
	if d == 0 {
		goto d
	}
c:
	h = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	c = h
	goto b
a:
	e = c + 1
	g = d
	f = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	n = Fn997(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	m.StepsLeft = a
	return n * f
d:
	m.StepsLeft = a
	return -9999999
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if g == 45 {
		goto h
	}
	i = f
i:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	e = e + 1
	g = k
	f = i
	goto e
h:
	i = 0 - f
	goto i
g:
	m.StepsLeft = a
	return 0
}
func Fn997(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, g, h, l, i, f, n, j, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if 246 <= uint32((e-58)&255) {
		goto c
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return -9999999
e:
	m.StepsLeft = a - 1
	f = Fn5022(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	j = c - 1
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	q = Fn18567(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	c = 1
	g = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((g-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	h = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = c + 1
	g = l
	goto h
d:
	i = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	d = i
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, f, d, j)
	goto g
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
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
	e = Fn998(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966529
	m.StepsLeft = b - 1
	q = Fn5023(m, 8737436)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		f = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn998(m, f, f+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn5023(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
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
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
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
	e = Fn998(m, c+4, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966785
	m.StepsLeft = b - 1
	q = Fn5023(m, 8737490)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+12))
		f = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn998(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn5023(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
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
func Fn1052(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, g, r, s, t, u, v, d, A, e, f, h, i, w int32
	var j, k, l, n, B, C, x, y, o, z, D int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + p
	g = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = g - 32
	if int32(1)<<(uint(r)%32)&201388801 != 0 {
		goto e
	}
	s = 0
f:
	t = 0
	if s|(base.B2i32(g == t)|base.B2i32(g == 9)) == t {
		goto g
	}
	v = 1
	m.StepsLeft = a - 1
	d = Fn5022(m, v, c+v)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	e = 9444368
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	h = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	if d == f {
		goto l
	}
	if uint32(h) < uint32(i) {
		goto m
	}
	w = i
n:
	j = d
	k = f
	l = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto p
	}
	n = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[16]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[16]))))
	if x == y {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = x - y
b:
	if o == 0 {
		z = e
		goto c
	}
	e = e + 12
	goto j
e:
	s = base.B2i32(uint32(r) <= 27)
	goto f
g:
	u = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q + u
	c = c + u
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, d, p, c)
	goto i
q:
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
c:
	goto q
k:
	z = 0
	goto c
l:
	o = 0
	goto b
m:
	w = h
	goto n
p:
	o = h - i
	goto b
}
func Fn1075(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4474(m, l0, l1)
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
	r = Fn4420(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4568(m, r)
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
	Fn1204(m, g, f)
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
	c = Fn4423(m, l0, e+12)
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
func Fn1163(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, k, l, n, o, p, q, r, s, d, t int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if i == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn711(m, h, e, 8502651, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	q = Fn1164(m, n, o, p, 0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 776
	goto g
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, r, h, s, c, t, u, i, j, v, k, l, n, o, w int32
	var d, p, q, x, y, z, e, A int32
	f = 0
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn690(m, c, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	k = 9
	l = c
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn673(m, k, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	p = 16
	q = l0 + p
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn1164(m, q, d+p, x, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn672(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	d = u
	goto b
}
func Fn1176(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn711(m, g, e, 8805900, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1177(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn673(m, i, k, 0, h, j)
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
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, _consts[18]))
	m.StepsLeft = a - 1
	u = Fn719(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 24
	m.StepsLeft = a - 1
	x = Fn1201(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn4505(m, l, 8455870, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn672(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn1336(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, a, j, k, l, e, f, g, n, o, p, q, r, h int32
	d = 0
	i = m.G0
	a = i - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 112
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	m.StepsLeft = c - 1
	k = Fn710(m, j, 8598498, a)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if e < 0 {
		goto d
	}
	g = e
e:
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	p = Fn1328(m, n, g, o)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto c
d:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	g = f
	goto e
f:
	m.StepsLeft = c - 1
	Fn18325(m, 8597473, 8, 8536841, 0)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 2
	goto g
}
func Fn1342(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[19]))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn1321(m, l1)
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
	l = Fn1320(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 16
	m.StepsLeft = a - 1
	Fn18325(m, 8597473, 8, 8912187, c)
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
	Fn671(m)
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
	Fn18325(m, 8597473, 8, 8647172, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn1376(m *base.Module) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, f, o, p, q, d, r, s int32
	var g, t, h, e float64
	var i, j, k, l, u, v int64
	_ = r
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*float64)(unsafe.Add(a, _consts[20]))
	if base.F64_ne(g, float64(0)) != 0 {
		e = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	if f == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, 13597536)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, _consts[20]))
	e = t
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	q = m.G0
	d = q - 16
	m.G0 = d
	if b != 0 {
		goto d
	}
e:
	m.G0 = d + 16
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	h = base.F64_add(base.F64_div(base.F64_convert_i64_s(u), float64(1e+06)), base.F64_convert_i64_s(v))
	*(*float64)(unsafe.Add(a, _consts[20])) = h
	e = h
	goto a
c:
	m.StepsLeft = c
	return float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	r = Fn18408(m, 0, 1000, d+8)
	a = m.M
	c = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(s)
	goto e
}
func Fn1529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, e, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, f, y, z int32
	_, _, _ = k, q, y
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10629580
	m.StepsLeft = b - 1
	k = Fn4586(m, e, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	q = Fn4586(m, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-4)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(d-8)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	y = Fn507(m, f, 8742025, f)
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
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn1645(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, x, o, y, z, p int32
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
	if w == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn1646(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if z&64 != 0 {
		goto g
	}
	p = 262
h:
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	x = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
g:
	p = 6
	goto h
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	f := m.M
	var g, a, l, d, i, b, j, k, e, n, h int32
	g = *(*int32)(unsafe.Add(f, uint32(l0)+12))
	a = l0 + g + 16
	if l3 == 1 {
		if l1 == 0 {
			h = g
		} else {
			l = int32(*(*uint8)(unsafe.Add(f, uint32(l2))))
			base.MemoryFill(m, a, l, l1)
			h = g
		}
	} else {
		if uint32(l3) < uint32(l1) {
			d = l3
		} else {
			d = l1
		}
		if d != 0 {
			base.MemoryCopy(m, a, l2, d)
		} else {
		}
		i = l1 + a
		b = d + a
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if uint32(b) < uint32(i) {
				j = b - a
				k = i - b
				if j < k {
					e = j
				} else {
					e = k
				}
				if e != 0 {
					base.MemoryCopy(m, b, a, e)
				} else {
				}
				b = b + e
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(f, uint32(l0)+12))
		h = n
	}
	*(*int32)(unsafe.Add(f, uint32(l0)+12)) = l1 + h
	m.StepsLeft = c
	return
}
func Fn1691(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, e, o, f, g, p, h, i, j, k, q, r, s int32
	var t, u, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto c
	}
	h = 6
	i = 9
	j = g
	k = 1
d:
	m.StepsLeft = a - 1
	Fn673(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	t = Fn4568(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	w = *(*int64)(unsafe.Add(b, uint32(r-16)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = w
	m.StepsLeft = a - 1
	Fn1805(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn672(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[3]))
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
	h = Fn3224(m, g)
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
	Fn18325(m, 0, 8192, 8730268, e)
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
	B = Fn4568(m, q)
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
	l = 8578421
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
func Fn1849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, g, h, t, i, j, d, u, v, k, l, w, n, o, p int32
	var e, x, y, q, r, c int32
	m.StepsLeft = b - 1
	f = Fn4738(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
		i = h + 8
		j = t
	} else {
		i = l1
		j = g
	}
	if base.B2i32(j != 8)|base.B2i32(f != 1) != 0 {
		c = f
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		u = *(*int32)(unsafe.Add(a, uint32(d)+16))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
		if v&16 == 0 {
			c = 1
		} else {
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
			if k == 10 {
				l = *(*int32)(unsafe.Add(a, uint32(l0)))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
				n = l + 8
				o = w
			} else {
				n = l0
				o = k
			}
			p = -1
			if o != 8 {
				c = p
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(n)))
				x = *(*int32)(unsafe.Add(a, uint32(e)+16))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
				if y&16 == 0 {
					c = p
				} else {
					if uint32(e) < uint32(d) {
						q = -1
					} else {
						q = 1
					}
					if e != d {
						r = q
					} else {
						r = 0
					}
					c = r
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn1892(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, e, b, k, f, l, n, o, g, h, i int32
	var d int64
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	b = Fn5006(m, 4112)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if n != 0 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	g = b
	h = 1
e:
	*(*int32)(unsafe.Add(a, _consts[24])) = h
	i = g
d:
	m.StepsLeft = c
	return i
f:
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	g = o
	h = e + 1
	goto e
a:
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if e != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = c
	return 0
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, t, F, G, k, l, H, u, n, v, h, i, I, w, J int32
	var K, x, o, y, p, c, L, d, N, e, O, P, Q, R, z, S int32
	var q, r, T, A, B, j, U, V, C, W, s, X, D, Y, f int32
	_ = F
	E = m.G0
	g = E - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	k = t
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(H|k)<<2)))
	if u == -1 {
		goto b
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l2 {
		p = n
		goto c
	}
	h = n
	i = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(I != k) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if w != J {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn18572(m, i+16, l2+16, w)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		p = h
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto b
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l2 {
		h = o
		i = y
		goto i
	}
	p = o
c:
	c = p
j:
	if c == 0 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L != 12 {
		j = c
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 0 {
		j = d
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if O&64 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	z = *(*int32)(unsafe.Add(a, uint32(R+(d-e-32)>>2)))
	if z != 0 {
		r = z
		goto m
	}
	m.StepsLeft = b - 1
	S = Fn4405(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = S
n:
	if q == 0 {
		goto o
	}
	r = q
m:
	T = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if T&33554431 != 0 {
		A = r
		goto p
	}
o:
	A = 0
p:
	if A != 0 {
		goto q
	}
	B = -1
r:
	f = B
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
g:
	m.StepsLeft = b - 1
	F = Fn4520(m, l2)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = G
	goto h
b:
	c = 0
	goto j
k:
	f = -1
	goto a
e:
	m.StepsLeft = b - 1
	U = Fn4571(m, l0, l2, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U == 0 {
		goto s
	}
	s = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == s {
		f = s
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
	f = s
	goto a
l:
	m.StepsLeft = b - 1
	P = Fn4417(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = P
	goto n
q:
	B = 0
	goto r
f:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l3
	C = 0
	m.StepsLeft = b - 1
	Fn18325(m, C, 2, 8495842, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	f = C
	goto a
}
func Fn1927(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn694(m, i, h)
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
	Fn673(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[27]))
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
	Fn672(m, g, f)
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
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, l, g, n, c, f, o, p, q, h, i, r, s, t int32
	var j, u int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	m.StepsLeft = b - 1
	e = Fn4536(m, l0, 8478250, 16)
	a = m.M
	b = m.StepsLeft
	if e == d {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 6 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4707(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = g
	f = g
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	p = Fn5014(m, o+1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = h + 1
	if i != 0 {
		goto e
	}
f:
	if c == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	c = d
	f = l
	goto d
b:
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, r, f+16, i)
	goto f
}
func Fn1999(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 {
	case 0:
		a = l0
		goto b
	case 1, 3, 4, 5, 7:
		goto a
	case 2:
		goto c
	case 6:
		goto g
	case 8:
		goto d
	default:
	}
	switch l0 - 27 {
	case 0:
		goto h
	case 1:
		goto d
	case 2, 3, 4, 5:
		goto a
	case 6:
		goto e
	default:
	}
	switch l0 - 41 {
	case 0:
		goto e
	case 1, 2:
		goto a
	case 3:
		goto i
	default:
	}
	switch l0 - 48 {
	case 0:
		goto j
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if l0 == 20 {
		goto k
	}
	if l0 == 58 {
		goto f
	}
	if l0 == 63 {
		goto c
	}
	if l0 != 73 {
		goto a
	}
	return 6
b:
	return a
a:
	a = 1
	goto b
f:
	return 11
g:
	return 10
e:
	return 9
c:
	return 8
h:
	return 7
i:
	return 5
k:
	return 4
d:
	return 3
j:
	return 2
}
func Fn2159(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, k, c, d, l, n, o, h, e, f, i, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = g + j<<2
		d = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d != 0 {
				l = *(*int32)(unsafe.Add(b, uint32(c)))
				m.StepsLeft = a - 1
				Fn18598(m, l)
				b = m.M
				a = m.StepsLeft
				c = c + 4
				d = d - 1
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		m.StepsLeft = a - 1
		Fn18598(m, n)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		h = 0
		e = h
		f = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			p = *(*int32)(unsafe.Add(b, uint32(l0)))
			if uint32(p) <= uint32(f) {
				break
			}
			q = *(*int32)(unsafe.Add(b, uint32(e+i)))
			m.StepsLeft = a - 1
			Fn18598(m, q)
			b = m.M
			a = m.StepsLeft
			e = e + 4
			f = f + 1
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn18598(m, i)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2173(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, g, n, f, o, p, c, d, q, h, r, i int32
	j = m.G0
	e = j - 4112
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn2169(m, l0+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = e + 15
	m.StepsLeft = a - 1
	o = Fn3194(m, g, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	i = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = e + 4112
	m.StepsLeft = a
	return
c:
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
d:
	m.StepsLeft = a - 1
	c = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5014(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(r)
	i = 262
	goto e
f:
	base.MemoryCopy(m, h, f, c)
	goto g
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, f, k, l, n, o, p, q, r, e, s, t, u, v int32
	var w, g, d, x, h, y, z, A int32
	var B int64
	_, _, _ = n, q, u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if i != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, _consts[29]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.I64_extend_i32_u(j+l2) <= B {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn1357(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	n = Fn3174(m, l, 0, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn3165(m, p, l1, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn3174(m, e, t, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w
d:
	m.StepsLeft = b - 1
	d = Fn3161(m, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	if uint32(d+h) <= uint32(h) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + d
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	g = e
	goto d
e:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	z = y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(z)
	m.StepsLeft = b
	return d
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	Fn2283(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2283(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 1
d:
	m.StepsLeft = a - 1
	e = Fn2274(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	case 14, 30:
		goto d
	}
e:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l2
d:
	b = b + 1
	goto a
c:
	m.StepsLeft = a - 1
	c = Fn2293(m, l0, b, l2)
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
	d = 0
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	Fn2283(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2283(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 1
d:
	m.StepsLeft = a - 1
	e = Fn2274(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, s, t, u, v, w, e, p, x, y, z, j, g, A, h int32
	var B, f, C, k, D, q, r, l, n, o, E, F, c int32
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(base.B2i32(l1 == i) == base.B2i32(l2 != i)) != 0 {
		c = 2
		goto a
	}
	d = 0
	s = *(*int32)(unsafe.Add(b, _consts[30]))
	if s == d {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[31]))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[32]))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[33]))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[34]))
	e = base.B2i32(w != 0)
b:
	if e != 1 {
		c = 10
		goto a
	}
	if uint32(l1) < uint32(l2) {
		goto d
	}
	p = 0
e:
	if p == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z == 91 {
		goto g
	}
	f = 0
	C = m.G0
	k = C - 16
	m.G0 = k
	if base.B2i32(l1 == f)|base.B2i32(l2 == f) == f {
		goto h
	}
	q = f
i:
	m.G0 = k + 16
	if q != 0 {
		goto j
	}
	r = 3
k:
	l = l1
	n = l2
	o = r
c:
	m.StepsLeft = a - 1
	E = Fn2301(m, l0, o, l, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	c = E
a:
	m.StepsLeft = a
	return c
d:
	p = l1
	goto e
f:
	m.StepsLeft = a - 1
	x = Fn2301(m, l0, 3, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return x
	}
l:
	m.StepsLeft = a
	return 0
g:
	j = 1
	if l2-l1 < 2 {
		c = j
		goto a
	}
	g = l2 - 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A != 93 {
		c = j
		goto a
	}
	h = l1 + 1
	if uint32(g) <= uint32(h) {
		c = j
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B|32 == 118 {
		l = h
		n = g
		o = 2
		goto c
	}
	l = h
	n = g
	o = 1
	goto c
h:
	m.StepsLeft = a - 1
	D = Fn2270(m, k+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = base.B2i32(D == 0)
	goto i
j:
	r = f
	goto k
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, h, l, n, i, j, o, p, q, c, f, r, s, d, e, t int32
	var u, v, g int32
	_ = u
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = i + 16
	o = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	p = Fn2310(m, l0, j, j+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	f = 13684344
	switch c {
	case 0:
		g = c
		goto c
	case 1:
		goto f
	default:
	}
	switch c - 14 {
	case 0:
		goto g
	case 1:
		d = f
		e = 8428690
		goto b
	default:
	}
	m.StepsLeft = a - 1
	r = Fn2316(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		g = -1
		goto c
	}
	d = 13684320
	e = 8421580
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn507(m, t, e, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = -1
c:
	m.StepsLeft = a
	return g
d:
	h = 0
	m.StepsLeft = a - 1
	l = Fn2310(m, l0, h, h)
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
f:
	d = f
	e = 8739404
	goto b
g:
	d = f
	e = 8550925
	goto b
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, h, s, d, t, u, i, j, v, k, l, n int32
	var o, w, e, x, p, y int32
	f = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn690(m, d, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = 9
	l = d
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn673(m, k, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if x&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	m.StepsLeft = a - 1
	Fn2355(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn672(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	e = u
	goto b
g:
	p = 6
	goto h
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, d, l, n, e, b, h, i, j, o, f, p, q, g int32
	k = m.G0
	d = k - 16384
	m.G0 = d
	l = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	e = n
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(l) {
		goto e
	}
	if b == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, b>>2, l2)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
b:
	m.G0 = d + 16384
	m.StepsLeft = a
	return g
e:
	h = *(*int32)(unsafe.Add(c, uint32(e)))
	if h == 2097151 {
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b+d))) = h
	i = b + 4
	if b < 16380 {
		goto g
	}
	m.StepsLeft = a - 1
	j = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, int32(uint32(i)>>2), l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto b
	}
	f = 0
c:
	e = e + 8
	b = f
	goto d
g:
	f = i
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto b
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, f, d, k, g, h, c, l, n, i, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) <= uint32(e+l3<<3) {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 3
	h = l3 + (k-d)>>(uint(g)%32) + 1024
	m.StepsLeft = b - 1
	c = Fn2358(m, d, h<<(uint(g)%32))
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + h<<3
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - d + c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto b
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
e:
	if f != 0 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + i<<3
	goto f
g:
	i = (f - d) >> 3
	goto h
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, o, e, p, q, k, l, n, f, g, h, r, s, i int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(c) {
		goto a
	}
	j = l3 + c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if uint32(o) < uint32(j) {
		goto b
	}
	k = c
	l = d
c:
	n = k + l
	f = l3
	g = l2
	h = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+n))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + l3
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn2395(m, l1, d, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = q
	l = e
	goto c
f:
	m.StepsLeft = b
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(s)
	i = 1
	f = f - i
	g = g + i
	h = h + i
	goto d
}
func Fn2654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aO, h, c, ac, d, t, aP, u, aQ, aR, v, w, x, aS, ad, y int32
	var ae, aT, s, i, af, e, z, aU, A, aV, aW, B, C, D, aX, ag int32
	var ah, ai, aj, aY, j, E, k, ak, f, F, aZ, G, a0, a1, H, I int32
	var J, a2, al, am, an, ao, a3, l, n, ap, g, K, a4, L, a5, a6 int32
	var N, O, P, a7, aq, ar, as, at, a8, a9, ba int32
	var o, Q, bb, au, av, R, bc, aw, S, ax, ay, p, T, bd, az, aA int64
	var U, be, aB, V, aC, aD, q, W, bf, aE, aF, X, bg, aG, Y, aH int64
	var aI, r, Z, bh, aJ, aK, aa, bi, aL, ab, aM, aN int64
	aO = m.G0
	h = 128
	c = aO - h
	m.G0 = c
	o = base.I64_extend_i32_u(int32(uint32(l0) >> 24))
	if base.B2i32(o == 0) == 0 {
		goto h
	}
	aP = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aP)
	y = 1
i:
	ae = c + y
	aT = 46
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(aT)
	p = base.I64_extend_i32_u(int32(uint32(l0)>>16) & 255)
	s = ae + 1
	i = 127 - y
	if base.B2i32(p == 0) == 0 {
		goto j
	}
	if i != 0 {
		goto k
	}
	ai = 0
l:
	aj = ai + s
	aY = 46
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(aY)
	q = base.I64_extend_i32_u(int32(uint32(l0)>>8) & 255)
	j = aj + 1
	E = c + 128
	k = E - j
	if base.B2i32(q == 0) == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
	an = 0
o:
	ao = an + j
	a3 = 46
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(a3)
	r = base.I64_extend_i32_u(l0 & 255)
	l = ao + 1
	n = E - l
	if base.B2i32(r == 0) == 0 {
		goto p
	}
	if n != 0 {
		goto q
	}
	as = 0
r:
	at = as + l
	a8 = 0
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(a8)
	m.StepsLeft = a - 1
	a9 = Fn2684(m, c, at-c, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto s
	}
	m.G0 = E
	m.StepsLeft = a
	return a9
a:
	if o < 0 {
		goto t
	}
u:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(c+u))) = uint8(aR)
	if uint32(h) < uint32(d) {
		goto v
	}
	v = d
w:
	S = aw
	w = ac - v
	x = c + v - 1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		y = u
		goto i
	}
	ax = 10
	ay = base.I64_div_u_s(S, ax)
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(S-ay*ax))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(aS)
	ad = 1
	S = ay
	w = w + ad
	x = x - ad
	goto x
y:
	au = o >> 63
	av = o ^ au - au
	if uint32(d) <= uint32(h) {
		goto z
	}
	R = av
	t = h
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == t {
		goto B
	}
	bc = base.I64_div_u_s(R, int64(10))
	R = bc
	t = t + 1
	goto A
h:
	ac = base.I32_wrap_i64(int64(uint64(o) >> 63))
	Q = o
	d = ac
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto y
	}
	bb = base.I64_div_s(Q, int64(10))
	Q = bb
	d = d + 1
	goto C
z:
	aw = av
	u = d
	goto a
B:
	aw = R
	u = h
	goto a
t:
	aQ = 45
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aQ)
	goto u
v:
	v = h
	goto w
b:
	ai = ah
	goto l
c:
	if p < 0 {
		goto D
	}
E:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(s+A))) = uint8(aW)
	if uint32(i) < uint32(e) {
		goto F
	}
	B = e
G:
	V = aB
	C = af - B
	D = s + B - 1
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		ah = A
		goto b
	}
	aC = 10
	aD = base.I64_div_u_s(V, aC)
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(V-aD*aC))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aX)
	ag = 1
	V = aD
	C = C + ag
	D = D - ag
	goto H
k:
	aU = 48
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aU)
	ah = 1
	goto b
I:
	az = p >> 63
	aA = p ^ az - az
	if uint32(e) <= uint32(i) {
		goto J
	}
	U = aA
	z = i
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == z {
		goto L
	}
	be = base.I64_div_u_s(U, int64(10))
	U = be
	z = z + 1
	goto K
j:
	af = base.I32_wrap_i64(int64(uint64(p) >> 63))
	T = p
	e = af
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 0 {
		goto I
	}
	bd = base.I64_div_s(T, int64(10))
	T = bd
	e = e + 1
	goto M
J:
	aB = aA
	A = e
	goto c
L:
	aB = U
	A = i
	goto c
D:
	aV = 45
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aV)
	goto E
F:
	B = i
	goto G
d:
	an = am
	goto o
e:
	if q < 0 {
		goto N
	}
O:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(j+G))) = uint8(a1)
	if uint32(k) < uint32(f) {
		goto P
	}
	H = f
Q:
	Y = aG
	I = ak - H
	J = j + H - 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		am = G
		goto d
	}
	aH = 10
	aI = base.I64_div_u_s(Y, aH)
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(Y-aI*aH))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(a2)
	al = 1
	Y = aI
	I = I + al
	J = J - al
	goto R
n:
	aZ = 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aZ)
	am = 1
	goto d
S:
	aE = q >> 63
	aF = q ^ aE - aE
	if uint32(f) <= uint32(k) {
		goto T
	}
	X = aF
	F = k
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == F {
		goto V
	}
	bg = base.I64_div_u_s(X, int64(10))
	X = bg
	F = F + 1
	goto U
m:
	ak = base.I32_wrap_i64(int64(uint64(q) >> 63))
	W = q
	f = ak
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == 0 {
		goto S
	}
	bf = base.I64_div_s(W, int64(10))
	W = bf
	f = f + 1
	goto W
T:
	aG = aF
	G = f
	goto e
V:
	aG = X
	G = k
	goto e
N:
	a0 = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a0)
	goto O
P:
	H = k
	goto Q
f:
	as = ar
	goto r
g:
	if r < 0 {
		goto X
	}
Y:
	a6 = 0
	*(*uint8)(unsafe.Add(b, uint32(l+L))) = uint8(a6)
	if uint32(n) < uint32(g) {
		goto Z
	}
	N = g
aa:
	ab = aL
	O = ap - N
	P = l + N - 1
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		ar = L
		goto f
	}
	aM = 10
	aN = base.I64_div_u_s(ab, aM)
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(ab-aN*aM))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(a7)
	aq = 1
	ab = aN
	O = O + aq
	P = P - aq
	goto ab
q:
	a4 = 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a4)
	ar = 1
	goto f
ac:
	aJ = r >> 63
	aK = r ^ aJ - aJ
	if uint32(g) <= uint32(n) {
		goto ad
	}
	aa = aK
	K = n
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == K {
		goto af
	}
	bi = base.I64_div_u_s(aa, int64(10))
	aa = bi
	K = K + 1
	goto ae
p:
	ap = base.I32_wrap_i64(int64(uint64(r) >> 63))
	Z = r
	g = ap
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z == 0 {
		goto ac
	}
	bh = base.I64_div_s(Z, int64(10))
	Z = bh
	g = g + 1
	goto ag
ad:
	aL = aK
	L = g
	goto g
af:
	aL = aa
	L = n
	goto g
X:
	a5 = 45
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a5)
	goto Y
Z:
	N = n
	goto aa
s:
	m.StepsLeft = a
	return 0
}
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, e, n, f, o, g, p, q int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	j = Fn2634(m, l0, l0+l1, c+8, i, 13683952, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	g = 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn2605(m, c+8, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn5014(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto d
	}
e:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(o)
	g = e
	goto c
d:
	base.MemoryCopy(m, f, l, d)
	goto e
}
func Fn2681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, g, h, d, i, q, j, r, c, s, k, l, n, t, u int32
	var e, v, o int32
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p == 6 {
		goto c
	}
	d = 8993003
	i = 0
d:
	m.StepsLeft = a - 1
	Fn2621(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(j)
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if s != 0 {
		e = j
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = 0
	if d != 0 {
		goto e
	}
	k = c + 11
f:
	if d != 0 {
		goto g
	}
	l = 0
h:
	m.StepsLeft = a - 1
	n = Fn2629(m, l0, 0, k, l, 17, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 13683920 {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn2622(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 32
	if e != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = a
	return o
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto k
	}
	h = 8993003
l:
	d = h
	i = g
	goto d
k:
	h = f + 16
	goto l
a:
	m.StepsLeft = a
	return 0
e:
	k = d
	goto f
g:
	l = i
	goto h
i:
	m.StepsLeft = a - 1
	Fn2671(m, l2, 8615424)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
	goto j
}
func Fn2718(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, d, i, j, k, l, n, o, p, q, r, s, e, t int32
	var u, v, w, x, c, y int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-4)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	l = Fn271(m, k, 4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	r = Fn271(m, q, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn271(m, e, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
f:
	m.StepsLeft = b - 1
	u = Fn271(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
}
func Fn2763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, c, e, o, g, h, p, f, i, q, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c = d + 32
	e = n << 4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4393(m, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	g = 16
	c = c + g
	e = e - g
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	goto e
}
func Fn2871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, g, h, l, i, n, o, p, f, q, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = e + 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e+k))))
	if uint32((h-48)&255) < 10 {
		e = g
		goto c
	}
	if h != 36 {
		d = -1
		goto a
	}
	if g == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn2872(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i <= 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p + f
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q - f
	d = i - f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn4509(m, 8390809, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = -2
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn4509(m, 8758686, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = -2
	goto a
}
func Fn2936(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, p, k, q, d, e, f, g, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 2 {
		goto c
	}
	j = l0 + 48
	c = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != c {
		goto d
	}
	k = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto e
	}
	d = 2
	e = k
	f = c
	g = 6
b:
	m.StepsLeft = a - 1
	Fn673(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn2933(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2935(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto g
	}
h:
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn672(m, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = 1
	e = j
	f = c
	g = 14
	goto b
f:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8418129, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
}
func Fn2937(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, p, k, q, d, e, f, g, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 2 {
		goto c
	}
	j = l0 + 48
	c = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != c {
		goto d
	}
	k = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto e
	}
	d = 2
	e = k
	f = c
	g = 6
b:
	m.StepsLeft = a - 1
	Fn673(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn2933(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2938(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto g
	}
h:
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn672(m, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = 1
	e = j
	f = c
	g = 14
	goto b
f:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8418129, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
}
func Fn2940(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, k, l, n, e, o, g, p, q, r, s, t int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	Fn4665(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn709(m, c)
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
	Fn4665(m, e)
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4966(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4404(m, d)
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
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3010(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, f, o, g, h, p, i, q, r, j, s, c, k, l int32
	var t int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d-3) <= 4294967293 {
		goto d
	}
	f = l0 + 48
	if d == 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch o - 2 {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	g = l0 - -64
	m.StepsLeft = a - 1
	h = Fn694(m, g, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	default:
	case 2:
		c = h
		k = 9
		l = g
		goto c
	}
e:
	m.StepsLeft = a - 1
	i = Fn4483(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if r&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn673(m, k, c, 0, c, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	e = 1
	m.StepsLeft = a - 1
	Fn672(m, e, 2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = 0
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4486(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
f:
	j = 6
	goto g
}
func Fn3056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, l, s, n, e, o, p, t, q, r int32
	var f int32
	g = -1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch h - 114 {
	case 0:
		i = 1
		d = 0
		goto b
	case 1, 2, 3, 4:
		f = g
		goto c
	case 5:
		goto d
	case 6:
		goto e
	default:
	}
	switch h - 97 {
	case 0:
		goto f
	default:
		f = g
	case 2:
		goto g
	}
c:
	m.StepsLeft = a
	return f
b:
	if i != 0 {
		goto h
	}
	j = d | 268435456
i:
	k = 43
	m.StepsLeft = a - 1
	l = Fn18577(m, l0, k)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if s == k {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
	e = j
m:
	o = 110
	m.StepsLeft = a - 1
	p = Fn18577(m, l0, o)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if t == o {
		goto n
	}
	q = 0
o:
	if q != 0 {
		goto p
	}
	r = e
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	f = 0
	goto c
a:
	i = 0
	d = c
	goto b
g:
	c = 4096
	goto a
e:
	c = 20480
	goto a
f:
	c = 4097
	goto a
d:
	c = 36864
	goto a
h:
	j = 67108864
	goto i
j:
	n = l
	goto k
l:
	e = d | 335544320
	goto m
n:
	q = p
	goto o
p:
	r = e | 4
	goto q
}
func Fn3057(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, c, e, l, d, n, h, i, o, p, q, r, s, j, t int32
	var f int32
	_ = s
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	e = Fn18365(m, l0, 8547092, c+12, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == -1 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn3058(m, e, 8768804, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn18407(m, e)
	b = m.M
	a = m.StepsLeft
	j = 0
	m.StepsLeft = a - 1
	Fn18325(m, j, 2, 8595597, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 13187376
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	p = Fn5024(m, i+16, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = p
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 8
	f = d
	goto b
}
func Fn3143(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(b, _consts[40]))
	if s != 0 {
		goto j
	}
	t = 30490640
	*(*int32)(unsafe.Add(b, _consts[40])) = t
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
	j = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(b, _consts[39])) = 25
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
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, k, i, e, f, b, g, l, n, h, j, o int32
	m.StepsLeft = a - 1
	d = Fn5017(m, l1, 2, 24)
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
func Fn3233(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, k, d, l, n, o, p, i, f, q, j int32
	g = *(*int32)(unsafe.Add(a, _consts[42]))
	if g == -1 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b
	return j
c:
	h = 13689600
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto g
	}
h:
	h = c + 32
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if o != 149 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		f = i
		goto b
	}
a:
	f = d
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = q
	goto d
f:
	m.StepsLeft = b
	return 0
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 1 {
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+68))
	f = l
	goto b
}
func Fn3276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, d, x, e, y, z, l, A, n, o, B, p, C, c, D int32
	var q, r, i, j, s, t, E, F, u, f, v, g, w int32
	h = l0 + 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = base.B2i32(uint32(h+k<<3) <= uint32(d))
	if uint32(h+k<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&32 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn3251(m, e, 388)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if p == 0 {
		goto a
	}
	c = p
d:
	if c != l1 {
		goto g
	}
h:
	d = d + 8
	goto e
i:
	m.StepsLeft = a
	return x
a:
	goto i
f:
	z = *(*int32)(unsafe.Add(b, _consts[43]))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(l-1)>>2)) < uint32(z) {
		goto j
	}
k:
	m.StepsLeft = a - 1
	o = Fn3244(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if o != 0 {
		c = o
		goto d
	}
	goto a
j:
	A = *(*int32)(unsafe.Add(b, _consts[2]))
	n = *(*int32)(unsafe.Add(b, uint32(A+l)))
	if n != 0 {
		c = n
		goto d
	}
	goto k
c:
	m.StepsLeft = a
	return 0
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto l
	}
	u = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto m
	}
	g = v
b:
	w = g
n:
	if w == 0 {
		goto a
	}
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if q == 0 {
		goto o
	}
	r = q + 1
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		r = j
		i = i + 4
		goto p
	}
	g = t
	goto b
o:
	w = 0
	goto n
}
func Fn3286(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn3283(m, i, 0, c+12)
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
	Fn4499(m, e, 8788631, c)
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
	Fn4966(m, d)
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
	Fn18598(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn4990(m)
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
func Fn3593(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5010(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn3594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, c, o, p, q, g, h, i, r, f, j, s, d, t int32
	var k int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 == 10 {
		goto c
	}
	f = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	d = f
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	k = l1
e:
	m.StepsLeft = b
	return k + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	f = i
	goto d
}
func Fn3602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, f, g, h, p, q, i, r, d, s, t, u, e int32
	var v, j, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto c
	}
	f = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p == 0 {
		goto e
	}
	i = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3599(m, f, i, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn4681(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 56
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto d
e:
	m.StepsLeft = b - 1
	Fn3305(m, g, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = 13689280
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto h
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, d, p, q, e, r, f, s, g, t, u int32
	var v, w, h, x, i int32
	var y int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3324(m, l0+4, l, c+12, n+o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	i = l1 + 28
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4681(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto d
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4990(m)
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
	Fn4499(m, 8, 8703595, f)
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
func Fn3959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, e, s, t, d, u int32
	var f, v, g, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	e = 0
	m.StepsLeft = b - 1
	Fn4505(m, e, 8626493, e)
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
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4681(m, w)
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
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	p = Fn3251(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r))) = p
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = l
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, i, c, j, f, k, g, l, n, d, o, p, q, r, s int32
	var t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4499(m, 8, 8703640, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = d
b:
	m.StepsLeft = b - 1
	Fn3967(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3694(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return r
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4681(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3974(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3973(m, s, e)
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
	Fn4681(m, x)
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
	Fn4505(m, f, 8626726, f)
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
func Fn4022(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, h, i, r, g, j, s, d, t int32
	var k int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto b
	}
	if f&65280 == 0 {
		d = c
		goto a
	}
	if f&255 == 10 {
		goto c
	}
	g = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	d = g
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	k = l1
e:
	m.StepsLeft = b
	return k + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	g = i
	goto d
}
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, k, l, d, n, o, e, p, q, r, s, f, t, h int32
	var i, u, v, w int32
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
	Fn4064(m, c, g, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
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
	Fn3637(m, e, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 1
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t&33554431 != 0 {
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
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, e, f, k, l, n, c, o, g, p, q, r, s, t int32
	var u, v, h, w, x int32
	_, _ = l, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4707(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, e, k, f, l, g, n, d, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if i != 0 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = j & 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if e != 18 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if l != 1 {
		d = f
		goto a
	}
	h = f
d:
	m.StepsLeft = a - 1
	o = Fn3328(m, l0, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return d
f:
	if c == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if n == 1 {
		h = g
		goto d
	}
	d = g
	goto a
b:
	if e == 34 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+k)+8)) = c | 2
	m.StepsLeft = a
	return l1 + 28
c:
	m.StepsLeft = a
	return l1 + 56
g:
	m.StepsLeft = a
	return l1 + 56
e:
	m.StepsLeft = a
	return 0
}
func Fn4134(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4682(m, g)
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
	Fn4665(m, c)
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
	Fn4404(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, h, n, o, c, i, j, k, p, f, l, q, d, r, s int32
	var t int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n == 0 {
		goto b
	}
	c = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto a
	}
	if i&255 == 10 {
		goto d
	}
	f = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
	d = f
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = u
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[3])) = s
	m.StepsLeft = b - 1
	Fn199(m, e, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn3305(m, g, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 13689280
		goto c
	}
f:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if p == 0 {
		d = k
		goto a
	}
	f = k
	goto e
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, g, h, o, c, i, e, p, q, f, j, r, k, s, t int32
	var u, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto a
	}
	c = d
	i = g
b:
	if 2 <= uint32(i) {
		goto c
	}
	l = l1 + 28
d:
	m.StepsLeft = b
	return l
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	c = h + 8
	i = o
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + q
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if s != 1 {
		l = k
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn3328(m, l0, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	m.StepsLeft = b
	return t
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn4208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, o, p, E, q, r, s, F, t, c, u, G, H, g, h int32
	var I, v, i, w, e, f, J, x, K, L, y, j, z, k, l, N int32
	var A, O, P, B, Q, C, R, S, n int32
	_ = G
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch o - 6 {
	case 0:
		s = d
		goto a
	default:
		q = d
		r = o
	case 4:
		goto f
	}
g:
	if r == 6 {
		s = q
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
	g = u
i:
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if v == -1 {
		goto b
	}
	i = v + h
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w == c {
		k = i
		goto c
	}
	e = i
	f = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn18572(m, f+16, c+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == -1 {
		goto b
	}
	j = y + h
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if z != c {
		e = j
		f = z
		goto j
	}
	k = j
c:
	l = k
k:
	if l != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if Q != 1 {
		n = B
		goto e
	}
	C = B
m:
	m.StepsLeft = b - 1
	R = Fn3328(m, l0, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	n = R
e:
	m.StepsLeft = b
	return n
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = E
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn4520(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto i
b:
	l = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	A = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if O == 1 {
		C = A
		goto m
	}
	n = A
	goto e
n:
	m.StepsLeft = b
	return 0
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4499(m, 8192, 8730410, 0)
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4505(m, d, 8472700, d)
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
func Fn4234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, d, H, e, j, r, I, s, k, t, f, g, J, u int32
	var K, L, v, l, w, n, x, N, h, O, P, Q, y, R, z, S int32
	var A, B, i, T, U, o, p, V, C, W, X, D, Y, E, Z, aa int32
	var q int32
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch H - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = l1 + X
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if Y != 1 {
		q = D
		goto c
	}
	E = D
m:
	m.StepsLeft = b - 1
	Z = Fn3328(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	q = Z
c:
	m.StepsLeft = b
	return q
d:
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	C = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if W != 0 {
		E = C
		goto m
	}
	q = C
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&4 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = z + (S|h)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto a
	}
	i = B + z
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == T {
		goto q
	}
r:
	A = i + 12
	goto p
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	d = N + 8
	goto h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(r|I)<<2)))
	if s == -1 {
		goto e
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == e {
		n = k
		goto f
	}
	f = k
	g = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(J != r) != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != K {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn18572(m, g+16, e+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		n = f
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto e
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != e {
		f = l
		g = w
		goto s
	}
	n = l
f:
	x = n
t:
	p = x
	goto d
e:
	x = 0
	goto t
u:
	p = o
	goto d
b:
	goto u
a:
	o = 0
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(P) <= uint32(h) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = Q + h<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		o = y
		goto b
	}
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U == 0 {
		o = i
		goto b
	}
	goto r
n:
	m.StepsLeft = b
	return 0
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, w, e, x, y, n, z, o, A, B, C, D, i, c int32
	var E, p, q, j, k, r, s, F, G, t, f, u, g, v int32
	h = l1 + 4
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = base.B2i32(uint32(h+l<<3) <= uint32(d))
	if uint32(h+l<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if x&32 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn4385(m, e, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
f:
	if i == 0 {
		goto a
	}
	c = i
g:
	if c != l2 {
		goto h
	}
i:
	d = d + 8
	goto d
j:
	m.StepsLeft = a
	return w
a:
	goto j
e:
	y = *(*int32)(unsafe.Add(b, _consts[43]))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(n-1)>>2)) < uint32(y) {
		goto k
	}
l:
	m.StepsLeft = a - 1
	A = Fn3244(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	i = A
	goto f
k:
	z = *(*int32)(unsafe.Add(b, _consts[2]))
	o = *(*int32)(unsafe.Add(b, uint32(z+n)))
	if o != 0 {
		c = o
		goto g
	}
	goto l
c:
	m.StepsLeft = a
	return 0
h:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if E&1 != 0 {
		goto m
	}
	t = l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
b:
	v = g
o:
	if v == 0 {
		goto a
	}
	goto i
m:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if p == 0 {
		goto p
	}
	q = p + 1
	j = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		g = s
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	G = *(*int32)(unsafe.Add(b, uint32(F+j)))
	if G != c {
		q = k
		j = j + 4
		goto q
	}
	g = s
	goto b
p:
	v = 0
	goto o
}
func Fn4393(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, e, r, d, s, t, u, v, c, w, f int32
	var x, g, y, h, z, i, j, A int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if k == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+184))
	e = *(*int32)(unsafe.Add(a, uint32(q+(l1-l0-32)>>2)))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn4405(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s&33554431 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn3312(m, t+24, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if v == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	f = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 26 {
		goto g
	}
	i = c
	j = g
h:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4665(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	d = e
	goto e
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	m.StepsLeft = b
	return
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if y&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = z
	goto h
}
func Fn4530(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn5014(m, f)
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
	k = Fn4964(m, f)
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
func Fn4551(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, n, o, p, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&128 != 0 {
		goto b
	}
	if c == 8 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5014(m, c<<5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	g = 0 - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	d = c << 3
	h = f + d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = h
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn4964(m, c<<5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = j
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	e = Fn5002(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	n = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	m.StepsLeft = a
	return
e:
	base.MemoryFill(m, h+g<<2, int32(255), d)
	goto f
}
func Fn4609(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, h, r, i, s, j, k, e, t, u, f, v int32
	var g, d, l, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	_, _, _, _ = n, w, A, G
	n = 13690456
	c = int32(uint32(l0) >> 3)
	o = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	if o&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, _consts[46]))
	s = *(*int32)(unsafe.Add(b, _consts[47]))
	j = i + (s|c)<<2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == -1 {
		goto b
	}
	e = k + i
	t = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if c == t {
		goto h
	}
i:
	j = e + 12
	goto g
j:
	if f != 0 {
		goto k
	}
	g = 0
l:
	d = g & -4
	l = g & 3
	if l != 2 {
		goto m
	}
	m.StepsLeft = a - 1
	A = Fn4597(m, d, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if C == 0 {
		goto n
	}
d:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4632(m, l1&-4, l1&3, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	goto j
b:
	f = 0
	goto c
f:
	p = *(*int32)(unsafe.Add(b, _consts[48]))
	if uint32(p) <= uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[46]))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if r != 0 {
		f = h
		goto c
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if u == 0 {
		f = e
		goto c
	}
	goto i
k:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	g = v
	goto l
m:
	m.StepsLeft = a - 1
	w = Fn4597(m, 13690456, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = y & -129
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4632(m, d, l, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
n:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = D & -129
	m.StepsLeft = a - 1
	Fn4598(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5011(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn4597(m, 13690456, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4686(m *base.Module, l0 int32) {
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
	d = Fn5014(m, c&-8+24)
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
	l = Fn4568(m, k)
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
func Fn4702(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, g, h, l, n, e, c, o, i, p, q, r, j int32
	_ = l
	k = m.G0
	d = k - 1088
	m.G0 = d
	f = 1
	g = *(*int32)(unsafe.Add(b, _consts[49]))
	if uint32(g) <= uint32(f) {
		goto b
	}
	h = g
c:
	m.StepsLeft = a - 1
	l = Fn311(m, l0, h, 46, 69, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5014(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = c + 16
	if e != 0 {
		goto d
	}
e:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(p)
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	j = 534
g:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.G0 = d + 1088
	m.StepsLeft = a
	return c
b:
	h = f
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, i, d, e)
	goto e
f:
	m.StepsLeft = a - 1
	Fn4698(m, 6)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = r | 512
	goto g
}
func Fn4784(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, e, q, r, s int32
	m.StepsLeft = a - 1
	Fn4785(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn420(m, 13688840)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn420(m, 13689132)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn420(m, 13689200)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[6]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[50]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[51]))
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, _consts[52])) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4598(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	Fn5011(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[6])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4598(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	Fn5011(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[50])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4598(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	Fn5011(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[51])) = 0
	goto g
}
func Fn4810(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, f, j, k, l, g, h, n, o, p, q, r int32
	i = m.G0
	c = i - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[53]))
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
	n = Fn4812(m, 0, h, c+8, 0)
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
	p = Fn4813(m)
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
	Fn4811(m, 0, f-20, 1)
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
func Fn4890(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn4812(m, b, 137, l0, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn4911(m *base.Module, l0 int32) int32 {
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
	n = Fn4803(m, l0, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn18585(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5014(m, d&-8+24)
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
func Fn4920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, f, e, j, d, k, l, n, o, p, g int32
	var q, r, s int64
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	c = h + l0*28
	f = 0
	e = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == e {
		*(*int32)(unsafe.Add(a, _consts[55])) = l0
		m.StepsLeft = b
		return f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if j != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[53]))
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
	d = Fn4813(m)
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
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, g, y, z, h, A, i, n, B, o, C, d, p, q, r int32
	var D, s, t, E, f, F, j, G, H, u, I, J, e, v, k, K int32
	var w, L, N, O, P, l int32
	c = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if x != 256 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if y != 64 {
		d = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if z != 6 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if h == i {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != B {
		d = c
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	C = Fn18572(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(C == 0)
a:
	p = d
f:
	if p != 0 {
		goto g
	}
	f = 0
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if F != 256 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if G != 64 {
		e = f
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if H != 6 {
		e = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I != 7 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn18572(m, u+16, 8797371, 7)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(J == 0)
b:
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	L = Fn4852(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != -1 {
		l = c
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn4859(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = O
d:
	m.StepsLeft = b
	return l
e:
	p = 1
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	r = Fn4812(m, l0, 184, q, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
		goto i
	default:
	}
j:
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E | 131072
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b
	return 0
i:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	goto j
h:
	v = 0
	m.StepsLeft = b - 1
	k = Fn4812(m, l0, 200, v, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
	default:
		l = k
		goto d
	}
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	m.StepsLeft = b
	return k
}
func Fn4987(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 8)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = q ^ (r ^ (d + 4))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4988(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 16)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = q ^ (r ^ (d + 12))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4989(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 24)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = q ^ (r ^ (d + 20))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4990(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 32)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = q ^ (r ^ (d + 28))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4991(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 40)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = q ^ (r ^ (d + 36))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4992(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = q ^ (r ^ (d + 44))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4993(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 6)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 56)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	i = q ^ (r ^ (d + 52))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4994(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 7)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 64)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = q ^ (r ^ (d + 60))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4995(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 80
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 80)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i = q ^ (r ^ (d + 76))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4996(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 9)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 96)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = q ^ (r ^ (d + 92))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4997(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 10)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 112)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i = q ^ (r ^ (d + 108))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4998(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 128
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 11)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 128)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+124))
	i = q ^ (r ^ (d + 124))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4999(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 160
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 160)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+156))
	i = q ^ (r ^ (d + 156))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5000(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 192
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 13)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 192)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+188))
	i = q ^ (r ^ (d + 188))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5001(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 224
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 14)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 224)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+220))
	i = q ^ (r ^ (d + 220))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5002(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 15)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 256)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+252))
	i = q ^ (r ^ (d + 252))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5003(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 320
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 320)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+316))
	i = q ^ (r ^ (d + 316))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5004(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 384
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 17)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 384)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+380))
	i = q ^ (r ^ (d + 380))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5005(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 1024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4976(m, c, 23)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 1024)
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
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+1020))
	i = q ^ (r ^ (d + 1020))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5012(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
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
	Fn4963(m, 8910559)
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
func Fn5051(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, f, g, k, l, n, o, d, h, p, q, c, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(d^-1) < uint32(l1) {
		goto d
	}
	h = l1 + d
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h | 4095
	m.StepsLeft = a - 1
	p = Fn5016(m, e, h&-4096+4096, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4501(m, 1, 8413990, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	if uint32(l1) <= 255 {
		goto e
	}
	f = l1 | 4095
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	g = l1&-4096 + 4096
	if uint32(f) <= 2097150 {
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn5014(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 255
	m.StepsLeft = a - 1
	i = Fn5002(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = i
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	k = Fn5006(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn5067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, e, g, h, i, n, b, j, d, k, o, l int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn18585(m, l1)
	c = m.M
	a = m.StepsLeft
	if e <= 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = 0
	if h < e {
		goto d
	}
	i = h
e:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	b = l0
	j = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 != n {
		goto b
	}
	if b == l1 {
		goto g
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b+d))))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1+d))))
	if k != o {
		goto b
	}
	if d == i-1 {
		goto i
	}
	if k != 0 {
		d = d + 1
		goto h
	}
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l0
d:
	i = e
	goto e
b:
	l = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if l != 0 {
		b = b + 1
		j = l
		goto f
	}
	goto a
g:
	m.StepsLeft = a
	return b
i:
	m.StepsLeft = a
	return b
}
func Fn5329(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, P, d, u, f, g, h, Q, R, v, S, w, i, x, y, z int32
	var j, k, l, T, U, A, V, B, n, C, D, E, o, p, q, W int32
	var X, F, Y, G, r, H, I, s, J, Z, e, K, aa, ab, ac, ad int32
	var L, N, O, t int32
	c = 0
	P = m.G0
	d = P - 144
	m.G0 = d
	if l0 == c {
		t = c
		goto a
	}
	u = 8896977
	if base.B2i32(l0 == u)|0 != 0 {
		goto b
	}
	if l0 == 0 {
		goto g
	}
	f = l0
	g = u
	h = 16
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[56]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[56]))))
	w = R - S
	if w != 0 {
		x = w
		goto i
	}
	if h == 0 {
		goto b
	}
	i = 1
	if v != 0 {
		f = f + i
		g = g + i
		h = h - i
		goto h
	}
b:
	x = 0
i:
	y = x
j:
	if y == 0 {
		s = 16
		goto c
	}
	z = 8899695
	if base.B2i32(l0 == z)|0 != 0 {
		goto d
	}
	if l0 == 0 {
		goto k
	}
	j = l0
	k = z
	l = 7
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[56]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[56]))))
	B = U - V
	if B != 0 {
		C = B
		goto m
	}
	if l == 0 {
		goto d
	}
	n = 1
	if A != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
d:
	C = 0
m:
	D = C
n:
	if D == 0 {
		s = 7
		goto c
	}
	E = 8897237
	if base.B2i32(l0 == E)|0 != 0 {
		goto e
	}
	if l0 == 0 {
		goto o
	}
	o = l0
	p = E
	q = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[56]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[56]))))
	G = X - Y
	if G != 0 {
		H = G
		goto q
	}
	if q == 0 {
		goto e
	}
	r = 1
	if F != 0 {
		o = o + r
		p = p + r
		q = q - r
		goto p
	}
e:
	H = 0
q:
	I = H
r:
	if I != 0 {
		e = c
		goto s
	}
	s = 5
c:
	m.StepsLeft = a - 1
	J = Fn5196(m, s+l0, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if J == 0 {
		t = c
		goto a
	}
	e = J
s:
	if e != 0 {
		goto t
	}
	K = l0
u:
	m.StepsLeft = a - 1
	aa = Fn18774(m, K, d, 0)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	if ab&61440 == 16384 {
		goto v
	}
	L = 1
w:
	N = 0
	if N <= aa {
		goto x
	}
	O = N
y:
	t = O
a:
	m.G0 = d + 144
	m.StepsLeft = a
	return t
g:
	y = -1
	goto j
k:
	D = -1
	goto n
o:
	I = -1
	goto r
f:
	m.StepsLeft = a
	return 0
t:
	K = e
	goto u
v:
	L = 2
	goto w
x:
	O = L
	goto y
}
func Fn5412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, d, c, k, l, n, f, o, h, i, p, q, r, s, g int32
	_ = k
	e = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == e {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n&2 != 0 {
		goto d
	}
	h = e
	i = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	Fn5151(m, p, 2904, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if r&2 != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = s
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
b:
	g = 0
	goto a
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	k = Fn5366(m, l0, c, 521, 2, c, c, c, c, 8975521, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = c
		goto a
	}
f:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	h = f
	i = o
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = i
	goto h
}
func Fn5419(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn5057(m, l0, e-1)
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
	l = Fn5058(m, j)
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
	s = *(*int32)(unsafe.Add(b, _consts[57]))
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
func Fn5482(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, g, n, o, h, p, q, r, s int32
	var d int64
	i = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 18
	m.StepsLeft = a - 1
	e = Fn5058(m, 8705941)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	f = Fn5058(m, 8598245)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
}
func Fn5688(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, e, l, i, j, f, n, d, g, o, h, k int32
	if l0 == 0 {
		goto b
	}
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+16))
	l = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e == l {
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	i = e - 1
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	j = i
g:
	f = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if f <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+20))
	d = f - 1
	g = n + f<<3 - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(c, uint32(g)))
	if o <= j {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	h = 1
	if uint32(h) < uint32(d+h) {
		d = d - h
		g = g - 8
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	if k != 0 {
		b = k
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = -1
	goto e
f:
	j = 0
	goto g
}
func Fn5750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, f, c, k, l, t, n, g, u, o, e, v, w, x, y int32
	var p, z, h, i, q, A, B, C, D, r, s int32
	j = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f == j {
		goto c
	}
	if f != 0 {
		goto g
	}
h:
	e = 0
b:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e
	if e == 0 {
		goto c
	}
	if l1 == 0 {
		s = -1
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn5742(m, l0, 26, w, x, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return s
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto i
	}
j:
	s = 0
	goto d
g:
	c = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 20 < uint32(k) {
		e = c
		goto b
	}
	l = int32(1) << (uint(k) % 32)
	if l&1573248 != 0 {
		goto a
	}
	if l&24 == 0 {
		e = c
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if t&4 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if n == 0 {
		goto a
	}
	g = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch u {
	case 0:
		goto a
	default:
		e = c
		goto b
	case 9, 10, 13, 32:
		goto m
	}
n:
	goto h
a:
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		c = o
		goto k
	}
	goto n
m:
	g = g + 1
	goto l
e:
	m.StepsLeft = a
	return 0
i:
	z = *(*int32)(unsafe.Add(b, uint32(d)+28))
	h = z
	i = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	if q != 0 {
		goto p
	}
	r = i + 1
	if p != r {
		h = h + 4
		i = r
		goto o
	}
	goto j
p:
	if l1 != 0 {
		goto q
	}
f:
	m.StepsLeft = a
	return i ^ -1
q:
	A = *(*int32)(unsafe.Add(b, uint32(q)+8))
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	m.StepsLeft = a - 1
	Fn5742(m, l0, 27, A, C, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn5484(m, l2, l, 1)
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
	Fn5349(m, l1, r, c, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5431(m, c)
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
	Fn5349(m, l1, j, l2, f, f)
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
	Fn5520(m, e, e, e, 1, e)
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
	Fn5520(m, d, d, d, 1, d)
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
	Fn6049(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5824(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, l, i, n, j, o, k, p, e, q, r, s, t int32
	var c int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == 0 {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h != 0 {
		goto d
	}
	d = g
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch l - 1 {
	case 0, 1:
		goto f
	default:
	case 17:
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn5825(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return c
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = t
	goto a
g:
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if i != 0 {
		c = i
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	j = Fn5542(m, n, 8482406, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k != 0 {
		goto h
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5520(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
d:
	d = h
	goto e
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn6049(m, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, F, o, p, q, g, d, G, r, s, t, H, u, I, J int32
	var v, w, i, j, K, x, h, e, L, y, z, A, N, B, O, P int32
	var C, D, k, l, E, n int32
	if l1 != 0 {
		goto g
	}
h:
	n = 0
d:
	m.StepsLeft = b
	return n
g:
	f = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F - 6 {
	case 0, 1, 2:
		goto j
	default:
	case 11:
		goto k
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 0 {
		f = E
		goto i
	}
	goto h
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto l
	}
m:
	k = 0
e:
	l = k
n:
	if l != 0 {
		n = l
		goto d
	}
	goto a
k:
	if l0 == c {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o | 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto p
	}
q:
	i = 0
f:
	j = i
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K ^ 1
	if j == 0 {
		goto a
	}
	n = j
	goto d
o:
	m.StepsLeft = b
	return f
p:
	g = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	switch G - 6 {
	case 0, 1, 2:
		goto t
	default:
	case 11:
		goto u
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w != 0 {
		g = w
		goto s
	}
	goto q
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	v = Fn5908(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		i = v
		goto f
	}
	goto b
u:
	if l0 == d {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if r&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto b
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r | t
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = Fn5908(m, l0, H)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I ^ t
	if u == 0 {
		goto b
	}
	i = u
	goto f
v:
	j = g
	goto r
l:
	h = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	switch L - 6 {
	case 0, 1, 2:
		goto x
	default:
	case 11:
		goto y
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if D != 0 {
		h = D
		goto w
	}
	goto m
x:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	C = Fn5908(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		k = C
		goto e
	}
	goto c
y:
	if l0 == e {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if y&1 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y | A
	N = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = Fn5908(m, l0, N)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O ^ A
	if B == 0 {
		goto c
	}
	k = B
	goto e
z:
	l = h
	goto n
}
func Fn5917(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, g, k, l, n, e, o, f, p, q int32
	h = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 204)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, c+4, int32(0), int32(200))
	*(*int32)(unsafe.Add(b, uint32(c))) = 2
	m.StepsLeft = a - 1
	g = Fn5535(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = g
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = e
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	m.StepsLeft = a - 1
	Fn5520(m, d, d, d, 17, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5851(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn5520(m, f, f, f, 16, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = 0
	m.StepsLeft = a - 1
	Fn5851(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn5867(m, c+12, l2, i)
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
	d = 8526006
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5875(m, l0, l, l1, 2, e, d, 0, 8986362, c)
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
	o = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[59])))
	d = o
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[57]))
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
func Fn6054(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		k = 8643285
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
	k = 8685804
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
	Fn6051(m, l0, f, l1, e, l2, i, i, i, 8964517, c+16)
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
	a = 8597953
	goto a
bi:
	a = 8399813
	goto a
bh:
	a = 8652956
	goto a
bg:
	a = 8652985
	goto a
bf:
	a = 8605598
	goto a
be:
	a = 8733502
	goto a
bd:
	a = 8728577
	goto a
bc:
	a = 8451597
	goto a
bb:
	a = 8524299
	goto a
ba:
	a = 8599226
	goto a
a9:
	a = 8420737
	goto a
a8:
	a = 8524377
	goto a
a7:
	a = 8524104
	goto a
a6:
	a = 8522933
	goto a
a5:
	a = 8391520
	goto a
a4:
	a = 8606615
	goto a
a3:
	a = 8421076
	goto a
a2:
	a = 8471088
	goto a
a1:
	a = 8607022
	goto a
a0:
	a = 8593678
	goto a
aZ:
	a = 8683361
	goto a
aY:
	a = 8667499
	goto a
aX:
	a = 8722888
	goto a
aW:
	a = 8470213
	goto a
aV:
	a = 8568312
	goto a
aU:
	a = 8725420
	goto a
aT:
	a = 8390386
	goto a
aS:
	a = 8394152
	goto a
aR:
	a = 8726770
	goto a
aQ:
	a = 8705228
	goto a
aP:
	a = 8706635
	goto a
aO:
	a = 8680723
	goto a
aN:
	a = 8522593
	goto a
aM:
	a = 8393939
	goto a
aL:
	a = 8705252
	goto a
aK:
	a = 8593605
	goto a
aJ:
	a = 8622087
	goto a
aI:
	a = 8613651
	goto a
aH:
	a = 8486946
	goto a
aG:
	a = 8496680
	goto a
aF:
	a = 8394278
	goto a
aE:
	a = 8522230
	goto a
aD:
	a = 8600233
	goto a
aC:
	a = 8470161
	goto a
aB:
	a = 8683709
	goto a
aA:
	a = 8470334
	goto a
az:
	a = 8462963
	goto a
ay:
	a = 8523588
	goto a
ax:
	a = 8748090
	goto a
aw:
	a = 8493460
	goto a
av:
	a = 8743238
	goto a
au:
	a = 8393028
	goto a
at:
	a = 8685995
	goto a
as:
	a = 8517759
	goto a
ar:
	a = 8680344
	goto a
aq:
	a = 8744721
	goto a
ap:
	a = 8525350
	goto a
k:
	a = 8531188
	goto a
s:
	a = 8630440
	goto a
an:
	a = 8391551
	goto a
am:
	a = 8499766
	goto a
b:
	a = 8438878
	goto a
al:
	a = 8748355
	goto a
Z:
	a = 8630101
	goto a
ak:
	a = 8622186
	goto a
aj:
	a = 8575063
	goto a
ae:
	a = 8606215
	goto a
ad:
	a = 8749072
	goto a
g:
	a = 8439147
	goto a
f:
	a = 8390406
	goto a
W:
	a = 8927386
	goto a
X:
	a = 8673768
	goto a
t:
	a = 8943376
	goto a
u:
	a = 8931878
	goto a
V:
	a = 8930855
	goto a
U:
	a = 8710755
	goto a
M:
	a = 8728755
	goto a
p:
	a = 8930872
	goto a
aa:
	a = 8667909
	goto a
J:
	a = 8728293
	goto a
I:
	a = 8736008
	goto a
K:
	a = 8734956
	goto a
ai:
	a = 8727925
	goto a
L:
	a = 8449871
	goto a
ao:
	a = 8450011
	goto a
ab:
	a = 8728218
	goto a
T:
	a = 8930842
	goto a
o:
	a = 8449950
	goto a
H:
	a = 8728372
	goto a
G:
	a = 8728410
	goto a
Q:
	a = 8728255
	goto a
F:
	a = 8728332
	goto a
E:
	a = 8568610
	goto a
P:
	a = 8568570
	goto a
D:
	a = 8568528
	goto a
ah:
	a = 8720928
	goto a
ac:
	a = 8735892
	goto a
C:
	a = 8569012
	goto a
B:
	a = 8659284
	goto a
O:
	a = 8674301
	goto a
A:
	a = 8673042
	goto a
Y:
	a = 8909037
	goto a
S:
	a = 8623903
	goto a
R:
	a = 8624054
	goto a
N:
	a = 8436088
	goto a
z:
	a = 8728475
	goto a
y:
	a = 8728445
	goto a
w:
	a = 8490540
	goto a
x:
	a = 8728551
	goto a
af:
	a = 8449908
	goto a
v:
	a = 8728522
	goto a
ag:
	a = 8545180
	goto a
r:
	a = 8930897
	goto a
q:
	a = 8673426
	goto a
n:
	a = 8620369
	goto a
m:
	a = 8620339
	goto a
l:
	a = 8439092
	goto a
d:
	a = 8523913
	goto a
j:
	a = 8644154
	goto a
i:
	a = 8643320
	goto a
bk:
	l = 2
	goto bl
bm:
	*(*int32)(unsafe.Add(d, uint32(c))) = a
	g = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, f, l1, e, g, g, g, g, 8965463, c)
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
func Fn6064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var j, e, k, c, l, n, h, g, i, a, f, o int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn6063(m, k, l1)
	d = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	switch c - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto d
	case 19:
		g = 2
		goto e
	default:
	}
	if c == 0 {
		goto b
	}
	if c != 1500 {
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+104))
	if n != 0 {
		goto h
	}
	h = 1
i:
	g = h
e:
	switch c - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		i = 8643285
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
		goto f
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch c - 1500 {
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
		goto f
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
	i = 8685804
n:
	a = i
a:
	f = 0
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(d, uint32(e))) = a
	m.StepsLeft = b - 1
	Fn6051(m, l0, 8, c, g, f, f, f, f, 8965463, e)
	d = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	g = 3
	goto e
c:
	m.StepsLeft = b
	return
h:
	h = 2
	goto i
bp:
	a = 8597953
	goto a
bo:
	a = 8399813
	goto a
bn:
	a = 8652956
	goto a
bm:
	a = 8652985
	goto a
bl:
	a = 8605598
	goto a
bk:
	a = 8733502
	goto a
bj:
	a = 8728577
	goto a
bi:
	a = 8451597
	goto a
bh:
	a = 8524299
	goto a
bg:
	a = 8599226
	goto a
bf:
	a = 8420737
	goto a
be:
	a = 8524377
	goto a
bd:
	a = 8524104
	goto a
bc:
	a = 8522933
	goto a
bb:
	a = 8391520
	goto a
ba:
	a = 8606615
	goto a
a9:
	a = 8421076
	goto a
a8:
	a = 8471088
	goto a
a7:
	a = 8607022
	goto a
a6:
	a = 8593678
	goto a
a5:
	a = 8683361
	goto a
a4:
	a = 8667499
	goto a
a3:
	a = 8722888
	goto a
a2:
	a = 8470213
	goto a
a1:
	a = 8568312
	goto a
a0:
	a = 8725420
	goto a
aZ:
	a = 8390386
	goto a
aY:
	a = 8394152
	goto a
aX:
	a = 8726770
	goto a
aW:
	a = 8705228
	goto a
aV:
	a = 8706635
	goto a
aU:
	a = 8680723
	goto a
aT:
	a = 8522593
	goto a
aS:
	a = 8393939
	goto a
aR:
	a = 8705252
	goto a
aQ:
	a = 8593605
	goto a
aP:
	a = 8622087
	goto a
aO:
	a = 8613651
	goto a
aN:
	a = 8486946
	goto a
aM:
	a = 8496680
	goto a
aL:
	a = 8394278
	goto a
aK:
	a = 8522230
	goto a
aJ:
	a = 8600233
	goto a
aI:
	a = 8470161
	goto a
aH:
	a = 8683709
	goto a
aG:
	a = 8470334
	goto a
aF:
	a = 8462963
	goto a
aE:
	a = 8523588
	goto a
aD:
	a = 8748090
	goto a
aC:
	a = 8493460
	goto a
aB:
	a = 8743238
	goto a
aA:
	a = 8393028
	goto a
az:
	a = 8685995
	goto a
ay:
	a = 8517759
	goto a
ax:
	a = 8680344
	goto a
aw:
	a = 8744721
	goto a
av:
	a = 8525350
	goto a
q:
	a = 8531188
	goto a
y:
	a = 8630440
	goto a
at:
	a = 8391551
	goto a
as:
	a = 8499766
	goto a
f:
	a = 8438878
	goto a
ar:
	a = 8748355
	goto a
af:
	a = 8630101
	goto a
aq:
	a = 8622186
	goto a
ap:
	a = 8575063
	goto a
ak:
	a = 8606215
	goto a
aj:
	a = 8749072
	goto a
m:
	a = 8439147
	goto a
l:
	a = 8390406
	goto a
ac:
	a = 8927386
	goto a
ad:
	a = 8673768
	goto a
z:
	a = 8943376
	goto a
A:
	a = 8931878
	goto a
ab:
	a = 8930855
	goto a
aa:
	a = 8710755
	goto a
S:
	a = 8728755
	goto a
v:
	a = 8930872
	goto a
ag:
	a = 8667909
	goto a
P:
	a = 8728293
	goto a
O:
	a = 8736008
	goto a
Q:
	a = 8734956
	goto a
ao:
	a = 8727925
	goto a
R:
	a = 8449871
	goto a
au:
	a = 8450011
	goto a
ah:
	a = 8728218
	goto a
Z:
	a = 8930842
	goto a
u:
	a = 8449950
	goto a
N:
	a = 8728372
	goto a
M:
	a = 8728410
	goto a
W:
	a = 8728255
	goto a
L:
	a = 8728332
	goto a
K:
	a = 8568610
	goto a
V:
	a = 8568570
	goto a
J:
	a = 8568528
	goto a
an:
	a = 8720928
	goto a
ai:
	a = 8735892
	goto a
I:
	a = 8569012
	goto a
H:
	a = 8659284
	goto a
U:
	a = 8674301
	goto a
G:
	a = 8673042
	goto a
ae:
	a = 8909037
	goto a
Y:
	a = 8623903
	goto a
X:
	a = 8624054
	goto a
T:
	a = 8436088
	goto a
F:
	a = 8728475
	goto a
E:
	a = 8728445
	goto a
C:
	a = 8490540
	goto a
D:
	a = 8728551
	goto a
al:
	a = 8449908
	goto a
B:
	a = 8728522
	goto a
am:
	a = 8545180
	goto a
x:
	a = 8930897
	goto a
w:
	a = 8673426
	goto a
t:
	a = 8620369
	goto a
s:
	a = 8620339
	goto a
r:
	a = 8439092
	goto a
j:
	a = 8523913
	goto a
p:
	a = 8644154
	goto a
o:
	a = 8643320
	goto a
}
func Fn6161(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, c, f, l, g, h int32
	if l0 == 0 {
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			d = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
			j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = j&6889572 | l1&74000869
			if d != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(k)+72)) = 2862
			} else {
			}
			if l1&524288 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if e == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn5539(m, e, 0)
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
	f = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l&8087648 | l1&133921791
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l1)>>24)&g
	h = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
	m.StepsLeft = b
	return
}
func Fn6186(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, i, e, j, f, k, l, n, o int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if g == 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = d
	*(*int32)(unsafe.Add(a, _consts[66])) = d
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[68]))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn5521(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = 2908
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	goto d
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn72(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	Fn4966(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	goto h
}
func Fn6212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, g, r, s, t, h, d, i, e, u, v, w, x int32
	var y, z, j, k, f, l, n int32
	_ = x
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	s = Fn4543(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	h = *(*int32)(unsafe.Add(a, _consts[70]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = d
	if d != 0 {
		goto e
	}
	i = 0
f:
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6211(m, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn4586(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	j = z + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		goto i
	}
	l = 0
j:
	n = l
k:
	e = n
	goto g
e:
	i = d + 8
	goto f
h:
	n = 0
	goto k
i:
	l = f + 8
	goto j
}
func Fn6214(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, p, d, q, h, i, r, j, k, l, n, s, c, t int32
	var u, o int32
	_ = t
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	d = 1
	if e == 0 {
		c = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch q - 2 {
	case 0:
		goto d
	case 1:
		c = d
		goto a
	default:
	}
	h = l0 + 48
	m.StepsLeft = a - 1
	i = Fn694(m, h, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if i != 2 {
		goto e
	}
	j = h
	k = 9
	l = 2
	n = d
f:
	m.StepsLeft = a - 1
	Fn673(m, k, n, 0, l, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	t = 13691824
	u = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	*(*uint8)(unsafe.Add(b, _consts[72])) = uint8(c)
	if u != 0 {
		goto g
	}
	o = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	m.StepsLeft = a
	return
e:
	c = base.B2i32(i != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn672(m, g, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = g
		k = f
		l = 0
		n = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	o = 3
	goto h
}
func Fn6222(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o, p, q, r int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch c - 9 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		goto d
	default:
	}
	if c != 5 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6191(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto b
	}
f:
	m.StepsLeft = a - 1
	Fn6192(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	if c != 18 {
		goto g
	}
h:
	if c != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5389(m, d, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6189(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 1 {
		goto i
	}
e:
	m.StepsLeft = a - 1
	Fn6191(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn6191(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto j
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6189(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, f, k, l, n, o, p, g, q, r, s, e int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 == d {
		goto d
	}
	if 0 <= l1 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8450117)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn11734(m, 15, 524550, 8757061, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8450117)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	g = l1 << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(g+q))) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+g)))
	e = s
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 < l {
		goto f
	}
	goto b
	goto b
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, k, d, l, e, h, n, o, p, i, q, r, s, f, t int32
	var u, j, v int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		d = g
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c != 0 {
		d = c
		goto c
	}
	f = 524303
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770077)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, f, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 1
c:
	if d == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	e = l
g:
	if l1 < e {
		goto b
	}
	h = l1 - e + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	o = Fn6261(m, n, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	f = 524303
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	r = Fn6267(m, q, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == l2 {
		goto e
	}
	f = 524550
	goto d
f:
	e = -1
	goto g
i:
	i = h - 1
	if i != 0 {
		h = i
		goto h
	}
	goto b
	goto b
}
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, d, j, f, k, l, n, o, p, e int32
	g = m.G0
	b = g - 2080
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 2048
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 0
	m.StepsLeft = a - 1
	h = Fn6344(m, b+12, b+4, b+8, b+2076, b, l1, l2)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if h == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+2076))
	if d != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn6326(m, l0, b+16, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	m.G0 = b + 2080
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = -1
	goto b
d:
	m.StepsLeft = a - 1
	k = Fn6326(m, l0, d, f)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = k
	goto b
}
func Fn6372(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, l, f, g, n, h, o, i, j, p, q, d, r, s int32
	var t, u, v, w int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 24, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	e = Fn11737(m, 24, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	f = 0
	if e == f {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h == 0 {
		goto c
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	Fn6361(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11750(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11750(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
c:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j == i {
		d = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn6362(m, j, 3082, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = q
	goto b
}
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, b, j, k, l, n, e, o, f, p, g, q, r, h, s, t int32
	var d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = j
	m.StepsLeft = a - 1
	k = Fn6409(m, b+12, b+8, b+4, b, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if n == 6 {
		goto d
	}
	e = 116
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, f, 8787714)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, e, g, g)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
d:
	r = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	h = Fn6547(m, l0, b+12, r)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l1))) = t
	d = h
	goto b
a:
	m.StepsLeft = a
	return 0
c:
	e = 102
	goto e
f:
	d = 0
	goto b
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, j, k, l, e, n, o, p, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l3 != f {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(j) < uint32(l2) {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	if l3 != 4 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(o) <= uint32(l2) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(p+l2))) = uint8(q)
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603585)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 129, c, c)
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
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603585)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, d, l1, l2)
	goto f
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, i, d, f, g, e, k, l, n, o, h, p int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 36, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	i = 12288
	if uint32(i) <= uint32(l3) {
		goto d
	}
	d = l3
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	if l1 != 0 {
		goto f
	}
	f = 48
g:
	if uint32(f) < uint32(l2) {
		goto h
	}
	g = f
i:
	if uint32(g) < uint32(d) {
		goto j
	}
	e = d
k:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	n = Fn11737(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = n
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	d = i
	goto e
f:
	f = 16
	goto g
h:
	g = l2
	goto i
j:
	e = g
	goto k
l:
	m.StepsLeft = a - 1
	k = Fn6424(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = k
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a
	return c
}
func Fn6758(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, k, l, n, o, h, d, i, j, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e - f
	if f < e {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+28))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = i - j
	if j < i {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn11740(m, p, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn11491(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6832(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var s, t, u, B, v, b, f, j, C, k, D, w, E, x, c, F int32
	var g, l, n, G, H, I, o, J, K, y, p, L, N, O, q, P int32
	var e, r, Q, R, S, h, T, z, A, i int32
	s = 0
	if l0 == s {
		m.StepsLeft = d
		return 0
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == t {
		v = -1
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(u)))
		v = B
	}
	if base.B2i32(l1 < t)|base.B2i32(v <= l1) != 0 {
		i = s
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = 0
		if base.B2i32(b == f)|base.B2i32(l1 < f) != 0 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if j <= l1 {
				c = f
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b)+4))
				k = C + l1<<2
				D = *(*int32)(unsafe.Add(a, uint32(k)))
				if j-1 != l1 {
					w = (j + (l1 ^ -1)) << 2
					if w != 0 {
						base.MemoryCopy(m, k, k+4, w)
					} else {
					}
					E = *(*int32)(unsafe.Add(a, uint32(b)))
					x = E - 1
				} else {
					x = l1
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = x
				c = D
			}
		}
		if b == 0 {
			g = -1
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(b)))
			g = F
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		if l1 == g {
			i = c
		} else {
			if l1 != 0 {
				l = l1 - 1
				n = 0
				if base.B2i32(b == n)|base.B2i32(l < n) != 0 {
					o = n
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(b)))
					if G <= l {
						o = 0
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(b)+4))
						I = *(*int32)(unsafe.Add(a, uint32(H+l<<2)))
						o = I
					}
				}
				J = *(*int32)(unsafe.Add(a, uint32(o)+8))
				y = J + 1
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(c)+8))
				y = K
			}
			p = 0
			if base.B2i32(b == p)|base.B2i32(l1 < p) != 0 {
				q = p
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(b)))
				if L <= l1 {
					q = 0
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(b)+4))
					O = *(*int32)(unsafe.Add(a, uint32(N+l1<<2)))
					q = O
				}
			}
			P = *(*int32)(unsafe.Add(a, uint32(q)+8))
			if base.B2i32(P <= y)|base.B2i32(g <= l1) != 0 {
				i = c
			} else {
				e = l1
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					r = 0
					if base.B2i32(b == r)|base.B2i32(e < r) != 0 {
						h = r
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(b)))
						if Q <= e {
							h = 0
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(b)+4))
							S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
							h = S
						}
					}
					T = *(*int32)(unsafe.Add(a, uint32(h)+8))
					z = 1
					*(*int32)(unsafe.Add(a, uint32(h)+8)) = T - z
					A = e + z
					if g != A {
						e = A
						continue
					}
					break
					break
				}
				i = c
			}
		}
	}
	m.StepsLeft = d
	return i
}
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, n, o, g, p, q, r, s, t, u int32
	var v, w, h, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5389
	g = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+148))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c+8, 3223, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, e, 8427571)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l0 != 0 {
		goto e
	}
	h = 0
f:
	d = h
	goto c
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	v = Fn8265(m, t, u, l1, 5389, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = v
	goto f
}
func Fn6946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, i, D, c, s, E, f, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, t, T, e, u, U, v, j, V, g, k int32
	var h, l, w, n, x, W, X, o, p, y, q, Y, Z, r, aa, ab int32
	var z, A, ac int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if B == d {
		goto g
	}
	if l3 != 0 {
		c = l3
		s = d
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	i = Fn6429(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		c = i
		s = i
		goto c
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn6505(m, f, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	J = Fn6464(m, f, I, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	O = Fn6914(m, l1, l2, f, L, c, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(Q == 0) == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8415423)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 165, t, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn6431(m, s)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
h:
	e = 1
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = U - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(V+v<<2)))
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
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, v, w, j, x, c, y, k, h, d, z, e, l, f, n int32
	var o, A, p, B, q, r, g, i, C, D, s, E, F, G, H, I int32
	var J, K int32
	_ = y
	m.StepsLeft = a - 1
	t = Fn8067(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	y = 13188376
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h != 0 {
		goto f
	}
	d = 1
g:
	z = *(*int32)(unsafe.Add(b, _consts[73]))
	if h != z {
		g = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, _consts[74]))
	if l < e {
		g = d
		goto b
	}
	if l <= e {
		goto h
	}
i:
	if h != 0 {
		goto j
	}
	r = -1
k:
	g = r
b:
	i = g
c:
	if i != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
n:
	if l3 != 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8493009)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 106, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if c != 0 {
		goto q
	}
	k = 1
r:
	i = k
	goto c
q:
	k = -1
	goto r
f:
	d = -1
	goto g
h:
	f = e<<2 - 4
	n = e + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n - 1
	if o <= 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(A+f)))
	B = *(*int32)(unsafe.Add(b, _consts[75]))
	q = *(*int32)(unsafe.Add(b, uint32(B+f)))
	if uint32(q) < uint32(p) {
		g = d
		goto b
	}
	if uint32(q) <= uint32(p) {
		f = f - 4
		n = o
		goto s
	}
	goto i
t:
	i = 0
	goto c
j:
	r = 1
	goto k
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8493009)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, s, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
m:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	G = Fn6501(m, l2, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2)+12)) = 0
		goto n
	}
	m.StepsLeft = a
	return 0
o:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	J = Fn6501(m, l3, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		*(*int32)(unsafe.Add(b, uint32(l3)+12)) = 0
		goto p
	}
	m.StepsLeft = a
	return 0
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, e, h, H, c, u, I, v, J, i, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, w, d, x, X, y, j, Y int32
	var f, k, g, l, z, n, A, Z, aa, o, p, B, q, ab, ac, r int32
	var ad, ae, C, D, af, s int32
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != 0 {
		s = t
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn8067(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		s = t
		goto c
	}
	e = 0
	if l2 != 0 {
		c = l2
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn8066(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	P = Fn6501(m, O, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	S = Fn6501(m, R, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = Fn6505(m, U, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = e
		goto b
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w
	d = w
b:
	if c != 0 {
		goto h
	}
e:
	m.StepsLeft = b - 1
	Fn6431(m, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = d
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(Y+y<<2)))
	if uint32(j) <= uint32(f) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - g
	l = 1
	z = (k - l) & 15
	if g&l == 0 {
		o = g
		p = z
		goto g
	}
	n = 1
	A = g - n
	if k&15 != n {
		o = A
		p = z - n
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	o = A
	p = 15
g:
	if j == f+l {
		goto f
	}
	B = o
	q = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto k
	}
	r = q - 1
l:
	if r != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	C = 15
n:
	D = B - 2
	if D != 0 {
		B = D
		q = C
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x - 1
	goto e
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	r = 15
	goto l
m:
	C = r - 1
	goto n
}
func Fn6998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, e, l, n, o, p, q, r, s, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	d = Fn6660(m, g, c+12, l2, 13228888)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn6997(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if o == 1 {
		goto e
	}
f:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn6639(m, d, 13228888)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6639(m, 0, 13228888)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = g
	goto b
d:
	m.StepsLeft = a - 1
	Fn6639(m, d, 13228888)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = 1
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn8046(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	goto h
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 40, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8588024)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c+32))) = p
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 4
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn6261(m, h, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 < i {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, l, e, c, n, g, d, h, o int32
	var p, q int64
	if l0 == 0 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	e = l1
d:
	m.StepsLeft = b - 1
	c = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o | 512
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8633275)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11734(m, 32, 786690, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	l = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	e = l
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn7108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, k, g, l int32
	var n, o int64
	m.StepsLeft = a - 1
	c = Fn11737(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn11737(m, 16, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11737(m, 16, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto g
	}
	n = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = n
	o = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(e))) = o
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = -1
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 4294967297
	g = 1
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	goto f
g:
	m.StepsLeft = a - 1
	Fn6645(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, f, k, l, n, o, p, q, d, r, s, t, u, g int32
	var v, h, w, x, y, z, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	f = Fn7432(m, j, l1, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	p = Fn7463(m, o, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn7471(m, p, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8717830)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 122, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto c
f:
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	w = *(*int32)(unsafe.Add(b, uint32(h)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	y = Fn6660(m, 0, c+12, x, 13232748)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto c
e:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s == 16 {
		goto f
	}
	goto b
	goto b
}
func Fn7539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, U, f, e, V, W, n, g, X, o, p, q, r, Y, Z int32
	var s, aa, t, ab, u, h, ac, v, w, x, i, ad, y, ae, z, af int32
	var A, j, ag, B, C, D, E, F, ah, G, k, ai, H, I, J, K int32
	var aj, L, N, ak, O, l, al, P, Q, R, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	switch U {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aj)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = 256
	l = ak & O
	al = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if l != al&O {
		goto d
	}
	m.StepsLeft = b - 1
	Q = Fn6422(m, L, N)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto e
	}
	R = Q
f:
	S = R
g:
	T = S
h:
	m.StepsLeft = b
	return T
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 256
	k = ah & G
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if k != ai&G {
		goto j
	}
	m.StepsLeft = b - 1
	I = Fn6422(m, e, F)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto k
	}
	J = I
l:
	K = J
m:
	m.StepsLeft = b
	return K
b:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = 256
	h = ab & u
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if h != ac&u {
		goto n
	}
	m.StepsLeft = b - 1
	w = Fn6422(m, s, t)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto o
	}
	x = w
p:
	i = x
q:
	if i != 0 {
		T = i
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = 256
	j = af & A
	ag = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if j != ag&A {
		goto r
	}
	m.StepsLeft = b - 1
	C = Fn6422(m, y, z)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto s
	}
	D = C
t:
	E = D
u:
	m.StepsLeft = b
	return E
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = 256
	g = W & n
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != X&n {
		goto v
	}
	m.StepsLeft = b - 1
	p = Fn6422(m, e, f)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto w
	}
	q = p
x:
	r = q
y:
	m.StepsLeft = b
	return r
v:
	if g != 0 {
		goto z
	}
	o = 1
A:
	r = o
	goto y
z:
	o = -1
	goto A
w:
	q = 0 - p
	goto x
n:
	if h != 0 {
		goto B
	}
	v = 1
C:
	i = v
	goto q
B:
	v = -1
	goto C
o:
	x = 0 - w
	goto p
r:
	if j != 0 {
		goto D
	}
	B = 1
E:
	E = B
	goto u
D:
	B = -1
	goto E
s:
	D = 0 - C
	goto t
j:
	if k != 0 {
		goto F
	}
	H = 1
G:
	K = H
	goto m
F:
	H = -1
	goto G
k:
	J = 0 - I
	goto l
d:
	if l != 0 {
		goto H
	}
	P = 1
I:
	S = P
	goto g
H:
	P = -1
	goto I
e:
	R = 0 - Q
	goto f
}
func Fn7669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, j, k, l, n, o, p, q, f, r, s, t, g, u int32
	var v, h, w, x, y, d int32
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if k&e != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	if l&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 36
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = 0
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	f = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if f != 0 {
		goto e
	}
	g = 0
f:
	if g != 0 {
		goto g
	}
d:
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	s = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c+12, l2+4, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if v == 8 {
		d = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 23
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, h, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = h
		goto b
	}
	goto d
	goto d
}
func Fn7765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, p, l, f, q, g, n, r, s, o, t, u, h, v, i int32
	var j, w, x, y, k, c int32
	d = m.G0
	e = d + -64
	m.G0 = e
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = p
e:
	m.StepsLeft = b - 1
	f = Fn6568(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + -56
	if f < g {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	m.StepsLeft = b - 1
	n = Fn6570(m, d+-60, 13245104, 73, 4, 3686)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[76]))
	if o == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn6268(m, o)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	h = Fn6258(m, u, d+-56)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	j = 0
	if base.B2i32(i == j)|base.B2i32(h < j) != 0 {
		k = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w <= h {
		k = 0
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+h<<2)))
	k = y
c:
	c = k
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return c
d:
	l = 0
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	c = 0
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	c = s
	goto b
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, c, r, d, s, t, u, j, v, k, g, l, n, h int32
	var o, w, p, x, i int32
	_ = t
	e = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	m.StepsLeft = a - 1
	c = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c <= 0 {
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn11736(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = d
	m.StepsLeft = a - 1
	t = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, f+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6326(m, l1, d, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != j {
		goto d
	}
c:
	p = 1
e:
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = p
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	k = 0
	g = j
	l = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g <= 0 {
		p = e
		goto e
	}
	n = k + g
	h = l - g
	m.StepsLeft = a - 1
	o = Fn6326(m, l1, d+n, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != h {
		k = n
		g = o
		l = h
		goto f
	}
	goto c
	goto c
}
func Fn7863(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, w, f, c, x, n, o, d, y, z, g, h, A, B, C int32
	var e, p, q, i, D, r, E, F, s, t, j, u, v, G int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if l == k {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	f = w
f:
	if f <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6428(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = l0 + 32
	o = l0 + 36
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	h = 0
	if base.B2i32(g == h)|base.B2i32(d < h) != 0 {
		e = h
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(g)))
	if A <= d {
		e = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	e = C
d:
	p = e + 12
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if q == 0 {
		goto h
	}
	r = q
i:
	m.StepsLeft = a - 1
	E = Fn6452(m, r, z, y, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		j = c
		goto b
	}
	s = 1
	t = d + s
	if t != f {
		n = p
		o = e
		d = t
		goto g
	}
	u = s
	v = c
j:
	m.StepsLeft = a - 1
	Fn6431(m, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
b:
	u = 0
	v = j
	goto j
c:
	j = 0
	goto b
e:
	f = -1
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	i = Fn6253(m, 9)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = i
	if i == 0 {
		j = c
		goto b
	}
	r = i
	goto i
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, o, j, k, c, p, g, h, q, r, s, i, e, t int32
	var u, v, f int32
	l = m.G0
	d = l - 32
	m.G0 = d
	m.StepsLeft = a - 1
	n = Fn7917(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = -1
		goto b
	}
	if l1 == -1 {
		f = 1
		goto b
	}
	j = l1 - 1
	if 10 <= uint32(j) {
		goto f
	}
	e = j*28 + 13248080
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, e, l0, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
g:
	if 2147483637 < uint32(c) {
		e = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[77]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(c < h) != 0 {
		i = h
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q <= c {
		i = 0
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+c<<2)))
	i = s
d:
	e = i
	goto c
f:
	k = *(*int32)(unsafe.Add(b, _consts[77]))
	if k != 0 {
		goto h
	}
e:
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	m.StepsLeft = a - 1
	c = Fn6258(m, k, d+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= c {
		goto g
	}
	goto e
	goto e
}
func Fn7918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, x, y, l, n, z, o, h, A, p, q, r, s, c int32
	var B, t, f, i, C, D, E, g, F, u, G, v, w, H, I, J int32
	var e int32
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn6422(m, j, k)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto b
	}
	m.StepsLeft = b
	return 30
a:
	m.StepsLeft = b
	return e
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		e = d
		goto a
	}
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	t = B
g:
	if t <= 0 {
		e = d
		goto a
	}
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(f < i) != 0 {
		g = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C <= f {
		g = 0
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+f<<2)))
	g = E
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 4 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	I = Fn8453(m, w, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	if I == 0 {
		e = d
		goto a
	}
k:
	e = 31
	goto a
d:
	l = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = 256
	h = z & o
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if h != A&o {
		goto l
	}
	m.StepsLeft = b - 1
	q = Fn6422(m, l, n)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto m
	}
	r = q
n:
	s = r
o:
	if s != 0 {
		goto k
	}
	goto e
l:
	if h != 0 {
		goto p
	}
	p = 1
q:
	s = p
	goto o
p:
	p = -1
	goto q
m:
	r = 0 - q
	goto n
f:
	t = -1
	goto g
i:
	u = f + 1
	if c == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	v = G
s:
	if u < v {
		f = u
		goto h
	}
	e = d
	goto a
r:
	v = -1
	goto s
j:
	m.StepsLeft = b
	return 0
}
func Fn7951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, d, l, n, o, f, p, g, q, h, r, s, t int32
	var u, c int32
	e = -1
	m.StepsLeft = a - 1
	i = Fn7950(m, l0, 0, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = Fn11736(m, k, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if d == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn7950(m, l0, d, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f == 0 {
		goto c
	}
	if base.B2i32(l3 == 0)|base.B2i32(f == l3) != 0 {
		c = 1
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, g, 8761132)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn11742(m, s, t, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	c = g
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn8011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, k, p, q, g, r, h, i, s, t, u, d, l, v int32
	var j, w, n, x, e int32
	f = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	if l1 == f {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	if k != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	l = Fn6570(m, c+8, 13250992, 34, 24, 3790)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l == 0 {
		e = f
		goto a
	}
	j = l
f:
	if l2 != 0 {
		goto g
	}
h:
	n = 1
	if l3 == 0 {
		e = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	e = n
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn6268(m, k)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	g = Fn6258(m, q, c+8)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	i = 0
	if base.B2i32(h == i)|base.B2i32(g < i) != 0 {
		d = i
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s <= g {
		d = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
	d = u
c:
	if d != 0 {
		j = d
		goto f
	}
	goto e
b:
	m.StepsLeft = b
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto h
}
func Fn8026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, l, e, n, o, p, q, r, s int32
	m.StepsLeft = a - 1
	d = Fn6558(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn6587(m, 13251808)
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
	m.StepsLeft = a - 1
	Fn6639(m, c, 13251808)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	if l1 == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6548(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if l1 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6653(m, q, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6548(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6612(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a
	return c
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto e
g:
	m.StepsLeft = a - 1
	e = Fn6587(m, 13224372)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto j
	}
	goto h
i:
	m.StepsLeft = a
	return c
}
func Fn8030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, l, n, o, p, q, e, r, s int32
	var t, u, v int32
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8573(m, l1, 8889492)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6587(m, 13251808)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn6558(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i&8 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q == 0 {
		goto g
	}
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6548(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6653(m, u, 5, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
b:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6548(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6612(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	goto d
g:
	m.StepsLeft = a - 1
	e = Fn6587(m, 13224372)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn8042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, y, d, z, A, B, o, h, i, f, j, C, k, D, p, q int32
	var E, r, g, l, F, n, G, s, t, H, u, v, w, x, e int32
	c = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch z - 4 {
	case 0:
		goto d
	default:
		e = c
	case 2:
		goto e
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	e = 1
	goto a
c:
	f = i
	j = 8446880
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	k = Fn6282(m, C)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	p = Fn6282(m, D)
	b = m.M
	a = m.StepsLeft
	if k != p {
		r = p
		goto g
	}
	q = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if E != 0 {
		f = f + q
		j = j + q
		goto f
	}
	r = k
g:
	if k-r != 0 {
		goto h
	}
	v = 13251936
i:
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w < 0 {
		e = c
		goto a
	}
	x = w
	goto b
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	if h == 0 {
		e = c
		goto a
	}
	i = h
	goto c
e:
	m.StepsLeft = a - 1
	A = Fn6730(m, l0, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	if A == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o != 0 {
		i = o
		goto c
	}
	x = 1
	goto b
j:
	m.StepsLeft = a
	return 0
h:
	g = i
	l = 8637859
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	n = Fn6282(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	s = Fn6282(m, G)
	b = m.M
	a = m.StepsLeft
	if n != s {
		u = s
		goto l
	}
	t = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H != 0 {
		g = g + t
		l = l + t
		goto k
	}
	u = n
l:
	if n-u != 0 {
		e = c
		goto a
	}
	v = 13251944
	goto i
}
func Fn8046(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, k, l, c, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if h == 6 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	Fn6490(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6498(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6498(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11740(m, u, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn6902(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(n)+48))
	if e != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8050(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, l, n, e, o, c, p, f, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+44))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11737(m, 24, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414739)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786690, d, d)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414739)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	r = *(*int32)(unsafe.Add(b, uint32(f)+44))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn8112(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, i, g, j, h, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)))
	h = *(*int32)(unsafe.Add(b, uint32(j)+184))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn6277(m, 8, l0, l0+40)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8046(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn8047(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6496(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	Fn11740(m, t, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11742(m, l0, 60, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn8146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, c, k, e, l, v, n, o, f, p, g, q, w, r, s int32
	var h, i, x, y, z, A, B, t, C, D, E, F, G, H, I, j int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if l0 == d {
		j = d
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn18578(m, 8415747, l)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto g
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto f
	}
c:
	f = 0
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto d
	}
	g = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn18578(m, 8766569, q)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto j
	}
	r = g + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		g = r
		q = s
		goto i
	}
d:
	h = 0
k:
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(f == i) == i {
		goto l
	}
m:
	if h != 0 {
		goto n
	}
	t = 0
o:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	D = Fn7284(m, l0, t, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		j = 1
		goto b
	}
e:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6496(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6498(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
g:
	f = e
	goto h
j:
	h = g
	goto k
l:
	m.StepsLeft = a - 1
	x = Fn6719(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	goto m
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	z = Fn6719(m, h, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = B
	goto o
}
func Fn8221(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, d, e, o, p, f, q, g, h, i, r, j, s int32
	var t, u, v int32
	_ = l
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn6876(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if d == e {
		goto c
	}
	g = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn8828(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = f
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn8260(m, j, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn8254(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto j
}
func Fn8267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, d, n, e, o, p, q, f, r, s, g, h, t, u int32
	var v, w, i, x, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn8268(m, l0, 2, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == -1 {
		goto d
	}
	j = e
e:
	m.StepsLeft = a
	return j
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8738920)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 154, d, d)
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
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(b, uint32(q)+120))
	if f != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+120))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8738920)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 150, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = -2
	goto e
f:
	m.StepsLeft = a - 1
	r = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
}
func Fn8347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, j, c, k, g, l, n, o, p, q, r, s, t, u, i int32
	var e, v, h int32
	var w int64
	f = l4
	d = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(k)
	w = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = w
	if 255 < uint32(f) {
		h = d
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(base.B2i32(l2 != 0))
	m.StepsLeft = a - 1
	g = Fn8447(m, l0, 8861044, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		h = d
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn8436(m, l1, g, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8437(m, l1, c+16, 8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8437(m, l1, c+14, 2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn8437(m, l1, l3, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	i = 0
e:
	e = i
b:
	m.StepsLeft = a - 1
	Fn8425(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = e
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	i = -1
	goto e
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, h, k, aj, ak, al, am, an, ao, ap, b, aq, q, ar, as, l int32
	var i, n, at, r, au, s, t, d, av, e, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, aw, ax, o, j, p, ay, H, az, I int32
	var J, f, aA, g, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var aB, aC, aD, aE, aF, aG, X int32
	var Y, aH, Z, aI, aa, ab, ac, ad, aJ, ae, aK, af, ag, ah int64
	ai = m.G0
	h = ai - 384
	m.G0 = h
	k = h + 320
	m.StepsLeft = c - 1
	aj = Fn8346(m, l0, k, 57, l2, l3)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	X = 0
c:
	m.G0 = h + 384
	m.StepsLeft = c
	return base.B2i32(X == -1)
a:
	m.StepsLeft = c
	return 0
b:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+376)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+320)))
	an = am & 252
	*(*uint8)(unsafe.Add(a, uint32(h)+320)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+375)))
	ap = ao | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+375)) = uint8(ap)
	b = h + 256
	m.StepsLeft = c - 1
	Fn7342(m, b, k, 57)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = 0
	ar = m.G0
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q - as&1
	*(*int32)(unsafe.Add(a, uint32(ar-16)+12)) = l
	i = q
	Y = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = b + i
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	Z = base.I64_extend_i32_u(at&l) + (Y + aH)
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(Z)
	r = n + 4
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	aa = 32
	ab = base.I64_extend_i32_u(au&l) + (aI + int64(uint64(Z)>>(uint(aa)%64)))
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(ab)
	ac = int64(uint64(ab) >> (uint(aa) % 64))
	s = i + 8
	if s != 56 {
		i = s
		Y = ac
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 31
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t<<(uint(d)%32) | int32(uint32(av)>>(uint(e)%32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u<<(uint(d)%32) | int32(uint32(v)>>(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v<<(uint(d)%32) | int32(uint32(t)>>(uint(e)%32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w<<(uint(d)%32) | int32(uint32(u)>>(uint(e)%32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x<<(uint(d)%32) | int32(uint32(w)>>(uint(e)%32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y<<(uint(d)%32) | int32(uint32(x)>>(uint(e)%32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z<<(uint(d)%32) | int32(uint32(y)>>(uint(e)%32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A<<(uint(d)%32) | int32(uint32(z)>>(uint(e)%32))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B<<(uint(d)%32) | int32(uint32(A)>>(uint(e)%32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C<<(uint(d)%32) | int32(uint32(B)>>(uint(e)%32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D<<(uint(d)%32) | int32(uint32(C)>>(uint(e)%32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E<<(uint(d)%32) | int32(uint32(D)>>(uint(e)%32))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(ac)<<(uint(d)%32) | int32(uint32(F)>>(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F<<(uint(d)%32) | int32(uint32(E)>>(uint(e)%32))
	G = 0
	aw = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	o = G - ax&1
	*(*int32)(unsafe.Add(a, uint32(aw-16)+12)) = o
	j = G
	ad = 0
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = b + j
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	ae = base.I64_extend_i32_u(ay&o) + (ad + aJ)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(ae)
	H = p + 4
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	af = 32
	ag = base.I64_extend_i32_u(az&o) + (aK + int64(uint64(ae)>>(uint(af)%64)))
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(ag)
	ah = int64(uint64(ag) >> (uint(af) % 64))
	I = j + 8
	if I != 56 {
		j = I
		ad = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = 31
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J<<(uint(f)%32) | int32(uint32(aA)>>(uint(g)%32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K<<(uint(f)%32) | int32(uint32(L)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L<<(uint(f)%32) | int32(uint32(J)>>(uint(g)%32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N<<(uint(f)%32) | int32(uint32(K)>>(uint(g)%32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O<<(uint(f)%32) | int32(uint32(N)>>(uint(g)%32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P<<(uint(f)%32) | int32(uint32(O)>>(uint(g)%32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q<<(uint(f)%32) | int32(uint32(P)>>(uint(g)%32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R<<(uint(f)%32) | int32(uint32(Q)>>(uint(g)%32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S<<(uint(f)%32) | int32(uint32(R)>>(uint(g)%32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T<<(uint(f)%32) | int32(uint32(S)>>(uint(g)%32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U<<(uint(f)%32) | int32(uint32(T)>>(uint(g)%32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V<<(uint(f)%32) | int32(uint32(U)>>(uint(g)%32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(ah)<<(uint(f)%32) | int32(uint32(W)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W<<(uint(f)%32) | int32(uint32(V)>>(uint(g)%32))
	aB = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	Fn7345(m, h, aB, b)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7347(m, l1, h)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7341(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7348(m, h)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6408(m, k, 57)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	X = -1
	goto c
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, d, k, c, l, n, o, f, p, g, q, r, s, t int32
	var u, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch l2 - 1034 {
	case 0:
		goto d
	case 1:
		d = 1
		goto b
	default:
	}
	if l2 != 1087 {
		goto e
	}
d:
	if l2 != 1034 {
		goto f
	}
	e = 0
g:
	d = e
b:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn7354(m, j, d, 0, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	g = 1
	m.StepsLeft = a - 1
	q = Fn8352(m, c, l0, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn7355(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
j:
	m.StepsLeft = a
	return h
e:
	d = 3
	goto b
f:
	e = 2
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8590599)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 5, 524304, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	s = Fn8228(m, i, l2, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		h = g
		goto j
	}
	goto c
	goto c
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, e, n, o, p, q, f, r, s, c, t int32
	var u, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	m.StepsLeft = a - 1
	d = Fn8230(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 64
	g = 1
e:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8854231)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(o) <= 63 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+68))
	c = 0
	m.StepsLeft = a - 1
	t = Fn7307(m, l1, l3, l4, d+9, s, c, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		g = 0
		goto e
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8854231)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 100, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, e, n, o, p, q, f, r, s, t, d int32
	var u, v, w, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	m.StepsLeft = a - 1
	c = Fn8230(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 114
	g = 1
e:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8857097)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(o) <= 113 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+68))
	d = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	v = Fn8348(m, s, l1, l3, l4, c+9, t, d, d, d, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		g = 0
		goto e
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8857097)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 100, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, r, d, e, f, c, g, s, t, u, h, n, i, v, w, x int32
	var o, y, p, z, A, j, q, k int32
	l = 0
	if l1 == l {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = r
f:
	if d <= 0 {
		k = 1
		goto b
	}
	e = d - 1
	f = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2&2 != 0 {
		goto h
	}
	c = f
i:
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(c < g) != 0 {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= c {
		h = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+c<<2)))
	h = u
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		p = n
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	if i != 0 {
		p = i
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414366)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524303, o, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
e:
	d = -1
	goto f
j:
	k = 0
	goto b
h:
	c = e
	goto i
d:
	m.StepsLeft = a - 1
	z = Fn8460(m, p, h, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	j = 1
	q = e - j
	if q == -1 {
		k = j
		goto b
	}
	e = q
	f = f + j
	goto g
}
func Fn8525(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, d, e, f, g, h, i, j, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn11750(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 255 {
		goto d
	}
e:
	g = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(h) <= 255 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6758(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6758(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11740(m, r, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11740(m, t, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11740(m, v, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11740(m, x, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn11740(m, z, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn11740(m, B, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn11740(m, D, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, l0, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 257
	e = d << 3
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = f
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[85]))) = uint8(f)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 257
	i = h << 3
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = j
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))) = uint8(j)
	goto g
}
func Fn8649(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, e, n, o, p, q, r, s, t int32
	var f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn11736(m, 8, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	d = base.I32_wrap_i64(f)
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.StepsLeft = b - 1
	e = m.T0[l].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6756(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b
	return c
}
func Fn8716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, g, h, l, n, o, p, c, q, r, s, t, u, v int32
	var i, j, w, x, y, z, A, B, f int32
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 12
	g = d + 4
	if e != 0 {
		goto c
	}
d:
	if g != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn8707(m, 0, e, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		f = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	s = Fn7897(m, c, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn8674(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u & -61441
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == 6 {
		goto i
	}
	if i != 912 {
		goto j
	}
	j = 4096
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w | j
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	z = Fn8228(m, l0, y, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto b
	}
	goto h
i:
	j = 0
	goto k
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, o, e, p, f, q, j, r, g, s, k, t, l, u int32
	var n, v, w, x, y, d int32
	c = 0
	if l3 == c {
		f = c
		goto c
	}
	h = 58
	m.StepsLeft = a - 1
	i = Fn18577(m, l3, h)
	b = m.M
	a = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o == h {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	f = e - l3
c:
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	j = Fn8834(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn8838(m, j, l3, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(g == 0)|base.B2i32(8388607 < uint32(g)) != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	if uint32(k-256) < 4294967041 {
		d = c
		goto b
	}
	if l0 == 0 {
		goto g
	}
	n = l0
h:
	v = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	w = *(*int32)(unsafe.Add(b, uint32(l5)+36))
	m.StepsLeft = a - 1
	x = Fn6377(m, n, l2, k+g<<8, l4, l1, v, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a
	return d
d:
	e = i
	goto e
f:
	m.StepsLeft = a - 1
	p = Fn18585(m, l3)
	b = m.M
	a = m.StepsLeft
	f = p
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	t = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	l = Fn11546(m, t, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	n = l
	goto h
}
func Fn8864(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, e, i, j, b, f, k, g int32
	m.StepsLeft = c - 1
	d = Fn11737(m, 56, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	Fn11740(m, d, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
d:
	if b != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn6249(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
f:
	m.StepsLeft = c
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1049
	b = d
	goto d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	e = Fn6295(m, 8529597)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	if e != 0 {
		goto g
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4179
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4180
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4181
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4182
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4184
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4185
	g = b
	goto f
}
func Fn8892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, d, q, r, s, h, f, i, t, j, k, g, u, v, l int32
	var w, x, y, z, n, A, o, B, c int32
	p = m.G0
	e = p - 16
	m.G0 = e
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn8893(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto c
	}
	f = l1
	i = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn18578(m, 8585694, i)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto e
	}
c:
	g = 0
g:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6709(m, g, e+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8483643)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 103, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = n
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
d:
	c = 0
	goto a
f:
	g = f
	goto g
h:
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if l == w {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = l
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	y = x & 247
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(y)
	c = d
	goto a
}
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8929(m, h, f, j, w, l0+32, d+12, int32(uint32(x)>>(uint(r)%32))&r, y)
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
func Fn9268(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(r)
	return
}
func Fn9288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, g, k, t, l, n, h, f, o, u, c, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, d int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, p, av, q, aw, i int32
	m.StepsLeft = b - 1
	r = Fn8908(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t = Fn18578(m, 8401700, k)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto g
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto f
	}
c:
	h = 0
h:
	if h == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto d
	}
	o = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	v = Fn8517(m, u, c, f, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(N)
	if uint32(f) < 16 {
		i = o
		goto b
	}
	d = c + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ad)
	if uint32(f) < 24 {
		i = o
		goto b
	}
	e = c + 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(at)
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 0
g:
	h = g
	goto h
i:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, p, 8484483)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 121, q, q)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = p
	goto b
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, F, o, p, d, G, H, q, e, r, I, s, t, f int32
	var J, K, u, g, v, L, w, x, h, N, O, y, i, z, P, A int32
	var B, j, k, Q, R, S, C, T, D, U, E int32
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == 0 {
		goto c
	}
	c = l0
	n = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn18578(m, 8636258, n)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto h
	}
	o = c + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		c = o
		n = p
		goto g
	}
c:
	d = 0
i:
	if d != 0 {
		goto j
	}
k:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q == 0 {
		goto d
	}
	e = l0
	r = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn18578(m, 8637126, r)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto m
	}
	s = e + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		e = s
		r = t
		goto l
	}
d:
	f = 0
n:
	if f != 0 {
		goto o
	}
p:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u == 0 {
		goto e
	}
	g = l0
	v = u
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn18578(m, 8633769, v)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto r
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto q
	}
e:
	h = 0
s:
	if h != 0 {
		goto t
	}
u:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y == 0 {
		goto f
	}
	i = l0
	z = y
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn18578(m, 8436750, z)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto w
	}
	A = i + 20
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if B != 0 {
		i = A
		z = B
		goto v
	}
f:
	j = 0
x:
	if j == 0 {
		goto y
	}
	k = 1
	m.StepsLeft = a - 1
	Q = Fn6706(m, j, int32(uint32(l3)>>(uint(k)%32))&k)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		E = k
		goto z
	}
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, C, 8485248)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 104, D, D)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = C
z:
	m.StepsLeft = a
	return E
h:
	d = c
	goto i
j:
	m.StepsLeft = a - 1
	G = Fn6712(m, d, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	goto k
a:
	m.StepsLeft = a
	return 0
m:
	f = e
	goto n
o:
	m.StepsLeft = a - 1
	J = Fn6712(m, f, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	goto p
r:
	h = g
	goto s
t:
	m.StepsLeft = a - 1
	N = Fn6706(m, h, l3&1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	goto u
w:
	j = i
	goto x
y:
	m.StepsLeft = a
	return 1
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var l, b, e, f, n, o, i, j, k, p, q, g, h, r, s, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if 0 <= l2 {
		g = l1
		h = l2
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	n = Fn8539(m, e, f, b+12, l1, 2147483647)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = f
		goto b
	}
	i = 2147483647
	j = l1 + i
	k = l2 - i
	if 0 <= k {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn8539(m, e, 0, b+12, j, 2147483647)
	d = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = f
		goto b
	}
	g = l1 - 2
	h = 1
c:
	m.StepsLeft = a - 1
	r = Fn8539(m, e, 0, b+12, g, h)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return c
d:
	c = 1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	g = j
	h = k
	goto c
}
func Fn9715(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l0 + 4
	m.StepsLeft = b - 1
	Fn8876(m, c)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11742(m, f, g, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11742(m, i, j, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn11742(m, l, n, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn11742(m, p, q, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn11742(m, s, t, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn11742(m, v, w, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		base.MemoryFill(m, c, int32(0), int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, s, t, u, j, v, k, f, l, w, n, o, g int32
	var h, p, x, y, z, A, B, C, e, D, d int32
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	s = Fn9756(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = i
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u != 0 {
		d = 1
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto f
	}
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	f = l1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn18578(m, 8426843, l)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto i
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto h
	}
c:
	g = 0
j:
	if g != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	B = Fn9755(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	if D == 0 {
		d = e
		goto b
	}
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	v = *(*int32)(unsafe.Add(b, uint32(j)))
	if base.B2i32(v == 1) == 0 {
		d = 0
		goto b
	}
	goto g
i:
	g = f
	goto j
k:
	h = 0
	p = *(*int32)(unsafe.Add(b, uint32(r)))
	if p == h {
		e = h
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn8574(m, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6725(m, g, x)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = h
		goto e
	}
	goto d
	goto d
}
func Fn9872(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, d, k, f, g, h, l, b, n, i, j, o, p, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&7 == 0 {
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
	l = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	b = base.B2i32(l != 0)
b:
	n = base.B2i32(l1&4 == 0)
	i = n & b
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
	j = 0
	o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if o == j {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	a = base.B2i32(p != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	d = 0
	k = base.B2i32(l1&1 == d)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	g = k & base.B2i32(f != d)
	if l1&1 == d {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn9897(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, d, k, f, g, h, l, b, n, i, j, o, p, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&7 == 0 {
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
	l = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	b = base.B2i32(l != 0)
b:
	n = base.B2i32(l1&4 == 0)
	i = n & b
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
	j = 0
	o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if o == j {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	a = base.B2i32(p != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	d = 0
	k = base.B2i32(l1&1 == d)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+64))
	g = k & base.B2i32(f != d)
	if l1&1 == d {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, g, h, E, F, x, j, ae, k, G, l, H, I, af, J, ag int32
	var K, L, n, i, c, y, d, N, O, P, z, o, ah, p, Q, q int32
	var R, S, ai, T, aj, U, V, r, A, e, f, W, X, B, s, ak int32
	var t, Y, u, Z, aa, al, ab, am, ac, ad, v, C, D int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto i
	}
	E = w
j:
	if E == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x != 0 {
		goto l
	}
	j = 1
m:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x != ae {
		n = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G < k {
		n = j
		goto a
	}
	if G <= k {
		goto n
	}
o:
	if x != 0 {
		goto p
	}
	L = -1
q:
	n = L
a:
	i = n
e:
	if l2&3 == 0 {
		goto r
	}
	if l2&2 != 0 {
		goto s
	}
	if l2&1 != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
i:
	E = g
	goto j
k:
	if g != 0 {
		goto t
	}
	F = base.B2i32(h != 0)
u:
	i = F
	goto e
t:
	F = -1
	goto u
l:
	j = -1
	goto m
n:
	l = k<<2 - 4
	H = k + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H - 1
	if I <= 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(af+l)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(ag+l)))
	if uint32(K) < uint32(J) {
		n = j
		goto a
	}
	if uint32(K) <= uint32(J) {
		l = l - 4
		H = I
		goto v
	}
	goto o
w:
	i = 0
	goto e
p:
	L = 1
	goto q
r:
	m.StepsLeft = b
	return base.B2i32(i == 0)
b:
	m.StepsLeft = b
	return D
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto x
	}
	if e == 0 {
		goto y
	}
	if i != 0 {
		D = w
		goto b
	}
	if e != 0 {
		goto z
	}
	W = 0
A:
	if W == 0 {
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != 0 {
		goto C
	}
	s = 1
D:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != ak {
		v = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y < t {
		v = s
		goto c
	}
	if Y <= t {
		goto E
	}
F:
	if B != 0 {
		goto G
	}
	ad = -1
H:
	v = ad
c:
	C = v
g:
	D = base.B2i32(C == 0)
	goto b
I:
	if N|base.B2i32(l2&1 == 0) != 0 {
		D = w
		goto b
	}
	goto f
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = base.B2i32(c != y) & base.B2i32(d != y)
	if base.B2i32(N == y)|i != 0 {
		goto I
	}
	if d != 0 {
		goto J
	}
	O = 0
K:
	if O == 0 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto M
	}
	o = 1
N:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ah {
		r = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q < p {
		r = o
		goto d
	}
	if Q <= p {
		goto O
	}
P:
	if z != 0 {
		goto Q
	}
	V = -1
R:
	r = V
d:
	A = r
h:
	m.StepsLeft = b
	return base.B2i32(A == 0)
J:
	O = c
	goto K
L:
	if c != 0 {
		goto S
	}
	P = base.B2i32(d != 0)
T:
	A = P
	goto h
S:
	P = -1
	goto T
M:
	o = -1
	goto N
O:
	q = p<<2 - 4
	R = p + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R - 1
	if S <= 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(ai+q)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(aj+q)))
	if uint32(U) < uint32(T) {
		r = o
		goto d
	}
	if uint32(U) <= uint32(T) {
		q = q - 4
		R = S
		goto U
	}
	goto P
V:
	A = 0
	goto h
Q:
	V = 1
	goto R
x:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b
	return 0
z:
	W = f
	goto A
B:
	if f != 0 {
		goto W
	}
	X = base.B2i32(e != 0)
X:
	C = X
	goto g
W:
	X = -1
	goto X
C:
	s = -1
	goto D
E:
	u = t<<2 - 4
	Z = t + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = Z - 1
	if aa <= 0 {
		goto Z
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(al+u)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(am+u)))
	if uint32(ac) < uint32(ab) {
		v = s
		goto c
	}
	if uint32(ac) <= uint32(ab) {
		u = u - 4
		Z = aa
		goto Y
	}
	goto F
Z:
	C = 0
	goto g
G:
	ad = 1
	goto H
}
func Fn10058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, i, e, j, w, k, l, f, n, x, y, o, p, g, q int32
	var z, r, s, h, t, A, B, u, C, D, d int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto c
	}
	e = l1
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn18578(m, 8747262, j)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto i
	}
	k = e + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		e = k
		j = l
		goto h
	}
c:
	f = 0
j:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 8
	n = l0 + 40
	m.StepsLeft = a - 1
	x = Fn6724(m, f, c+12, 32, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = o
	d = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
g:
	d = 0
	goto b
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	g = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn18578(m, 8498048, q)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto l
	}
	r = g + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		g = r
		q = s
		goto k
	}
e:
	h = 0
m:
	if h != 0 {
		goto n
	}
f:
	d = 1
	goto b
i:
	f = e
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	h = g
	goto m
n:
	t = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11740(m, A, 8993003, t)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
	m.StepsLeft = a - 1
	C = Fn6722(m, h, l0+4, u)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = t
		goto b
	}
	goto f
	goto f
}
func Fn10227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, v, e, j, g, k, w, l, n, h, o, p, x, y, q, i int32
	var r, z, s, t, f, A, B, C, D, u, E, d int32
	c = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == c {
		d = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn18578(m, 8747262, k)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto h
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto g
	}
c:
	h = 0
i:
	if h == 0 {
		goto d
	}
	o = 12
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l0 + o
	p = l0 + 108
	m.StepsLeft = a - 1
	x = Fn6724(m, h, e+o, 96, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	d = c
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto e
	}
	i = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn18578(m, 8498048, r)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto k
	}
	s = i + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		i = s
		r = t
		goto j
	}
e:
	f = 0
l:
	if f != 0 {
		goto m
	}
f:
	d = 1
	goto a
h:
	h = g
	goto i
b:
	m.StepsLeft = a
	return 0
k:
	f = i
	goto l
m:
	A = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if A != 4 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11740(m, B, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	u = Fn6295(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = u
	if u == 0 {
		d = c
		goto a
	}
	goto f
	goto f
}
func Fn10310(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, g, p, q, r, s, h, i, j, t, k, l, f, n int32
	var u, v, w, e int32
	d = 0
	o = m.G0
	c = o - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if l0 == d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if g == 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8439(m, g, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+348))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if i != 0 {
		goto c
	}
	f = 0
d:
	if f != h {
		goto e
	}
	n = 0
f:
	if n != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	v = Fn7291(m, c+16, h, s, r, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	j = Fn8576(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = 0
	if k < j {
		goto g
	}
	l = k
h:
	f = l
	goto d
g:
	l = j
	goto h
e:
	n = f
	goto f
}
func Fn10312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, l, g, A, n, B, C, D, E, o, F, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn10304(m, l0, l2, 5527, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn10321(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(z)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn8430(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 284
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn6282(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6282(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	C = Fn8431(m, n, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	o = E
	goto g
}
func Fn10376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, f, k, l, n, g, o, h, p, q, r, s, t, i int32
	var u, v, e int32
	c = 0
	j = m.G0
	d = j - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		e = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k&16 == 0 {
		goto c
	}
	h = d + 16
	if l1 != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a - 1
	u = Fn10377(m, l0, l1, l2, l3, h, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = u
a:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8604106)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 237, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	p = Fn8439(m, f, h, d+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		e = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = r & 199
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(s)
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	i = t
	goto e
}
func Fn10386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, A, l, g, B, n, C, D, E, F, o, G, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn10374(m, l0, l2, 5589, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn10396(m, l0, l1, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = h
		goto b
	}
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	A = z & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(A)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn8430(m, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 32
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn6282(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6282(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	D = Fn8431(m, n, C, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 1
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	o = F
	goto g
}
func Fn10397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, g, e, k, l, n, o, p, q, r, f, s, h, t, i int32
	var u, c int32
	d = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch j - 3 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	case 3:
		goto g
	}
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, h, 8631174)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, f, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = h
	goto a
g:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if k == -1 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	q = Fn8573(m, p, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = d
		goto a
	}
j:
	f = 174
	goto c
f:
	switch l3 - 672 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l3 != 64 {
		goto n
	}
	g = 51
o:
	e = g
d:
	if e != -1 {
		c = d
		goto a
	}
	f = 170
	goto c
e:
	if l1|l3 != 0 {
		f = 168
		goto c
	}
	c = d
	goto a
m:
	e = 53
	goto d
l:
	e = 54
	goto d
k:
	e = 52
	goto d
n:
	g = -1
	goto o
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	n = Fn8573(m, l, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	goto i
b:
	m.StepsLeft = a
	return 0
}
func Fn10517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, l, g, A, n, B, C, D, E, o, F, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn10509(m, l0, l2, 5712, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn10526(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(z)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn8430(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 280
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn6282(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6282(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	C = Fn8431(m, n, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	o = E
	goto g
}
func Fn10869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, f, n, o, p, q, d, r, s, g, t int32
	var u, h int32
	m.StepsLeft = a - 1
	c = Fn6417(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = c + 8
	if l1 == 920 {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn8140(m, l0, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d <= 0 {
		goto e
	}
	h = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	*(*int32)(unsafe.Add(b, uint32(l4))) = h
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8485451)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	n = Fn8142(m, l0, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto d
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8485451)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, d, k, e, l, n, o, p, q, r, g, s, t, u int32
	var h, v, w, x, y, i int32
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	d = Fn6587(m, 13247800)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6558(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	q = Fn7886(m, d, n, l3, l2, p, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6408(m, g, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8551418)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524301, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7885(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11740(m, x, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = f
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	i = d
	goto d
}
func Fn11212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, c, p, d, q, i, r, s, j, t, e, u, k, l, n int32
	var f, v, w, g int32
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	m.StepsLeft = a - 1
	d = Fn7410(m, c+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if base.B2i32(i == 6)|base.B2i32(i == 912) == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn8230(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(e)+88))
	*(*int32)(unsafe.Add(b, uint32(e)+88)) = l + 1
	if k < l {
		goto e
	}
	n = k
f:
	f = n
c:
	m.StepsLeft = a - 1
	Fn8226(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	g = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435384)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 127, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	goto c
e:
	n = e
	goto f
}
func Fn11303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, g, aP, O, e, u, v, w, P, aQ, x, c, aR, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l, A int32
	var B, n, af, ag, C, h, i, D, aS, aT, aU, o, ah, ai, aj, aV int32
	var ak, aW, al, aX, aY, aZ, a0, p, am, an, ao, ap, aq, q, f, ar int32
	var a1, E, d, a2, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, F, G, aF, aG, aH, r, H, I, s, aI, aJ, J, j, k, K int32
	var a3, a4, a5, t, L, aK, aL, a6, aM, a7, aN, a8, a9, ba, bb, N int32
	var bc int32
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	O = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		u = l1
		v = l2
		w = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			P = g + 12
			aQ = m.G0
			x = 16
			c = aQ - x
			m.G0 = c
			aR = *(*int32)(unsafe.Add(a, uint32(P)))
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
			S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
			T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
			U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
			V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
			X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
			Y = 24
			Z = 8
			aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
			ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c))) = ab
			y = v
			z = u
			ac = 1073741824
			ad = aa
			ae = ab
			l = aR & 7
			A = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn11294(m, c, O)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(c)))
					n = 16711935
					af = 8
					ag = 24
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
					C = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
					h = C
					i = B
					D = A + 1
				} else {
					h = ad
					i = ae
					D = A
				}
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aU = aS ^ aT
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aU)
				o = 1
				ah = (l + o) & 7
				ai = ac - o
				if ai != 0 {
					y = y + o
					z = z + o
					ac = ai
					ad = h
					ae = i
					l = ah
					A = D
					continue
				}
				break
				break
			}
			if D == 0 {
			} else {
				*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
				*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
				aj = 8
				aV = int32(uint32(h) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aV)
				ak = 16
				aW = int32(uint32(h) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aW)
				al = 24
				aX = int32(uint32(h) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aX)
				aY = int32(uint32(i) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aY)
				aZ = int32(uint32(i) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aZ)
				a0 = int32(uint32(i) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a0)
			}
			*(*int32)(unsafe.Add(a, uint32(P))) = ah
			m.G0 = c + 16
			p = 1073741824
			am = u + p
			an = v + p
			ao = w - p
			if w < p {
				u = am
				v = an
				w = ao
				continue
			}
			break
			break
		}
		ap = am
		aq = an
		q = ao
	} else {
		ap = l1
		aq = l2
		q = l3
	}
	if q != 0 {
		f = l0 + 32
		ar = g + 12
		a1 = m.G0
		E = 16
		d = a1 - E
		m.G0 = d
		a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
		as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
		aA = 24
		aB = 8
		aC = as | (au<<(uint(E)%32) | av<<(uint(aA)%32) | at<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
		aD = aw | (ay<<(uint(E)%32) | az<<(uint(aA)%32) | ax<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d))) = aD
		aE = a2 & 7
		if q == 0 {
			N = aE
		} else {
			F = aq
			G = ap
			aF = q
			aG = aC
			aH = aD
			r = aE
			H = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if r == 0 {
					m.StepsLeft = b - 1
					Fn11294(m, d, O)
					a = m.M
					b = m.StepsLeft
					I = *(*int32)(unsafe.Add(a, uint32(d)))
					s = 16711935
					aI = 8
					aJ = 24
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(I&s, aI) | base.I32_rotr(I, aJ)&s
					J = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(J&s, aI) | base.I32_rotr(J, aJ)&s
					j = J
					k = I
					K = H + 1
				} else {
					j = aG
					k = aH
					K = H
				}
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				a5 = a3 ^ a4
				*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a5)
				t = 1
				L = (r + t) & 7
				aK = aF - t
				if aK != 0 {
					F = F + t
					G = G + t
					aF = aK
					aG = j
					aH = k
					r = L
					H = K
					continue
				}
				break
				break
			}
			if K == 0 {
				N = L
			} else {
				*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
				*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
				aL = 8
				a6 = int32(uint32(j) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(a6)
				aM = 16
				a7 = int32(uint32(j) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(a7)
				aN = 24
				a8 = int32(uint32(j) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a8)
				a9 = int32(uint32(k) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a9)
				ba = int32(uint32(k) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ba)
				bb = int32(uint32(k) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bb)
				N = L
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ar))) = N
		m.G0 = d + 16
	} else {
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bc
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn11304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, E, F, G, H, d, k, w, l, x, I, y, e, z, J int32
	var ah, K, ai, c, aj, n, A, B, L, o, N, f, i, p, O, P int32
	var Q, R, ak, al, S, q, T, U, C, D, V, r, W, g, j, s int32
	var X, Y, Z, aa, am, ab, an, t, ac, ad, u, v, ae, ao, af int32
	ag = m.G0
	h = ag - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		k = w
		l = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			ai = m.G0
			c = ai - 16
			m.G0 = c
			aj = *(*int32)(unsafe.Add(a, uint32(J)))
			n = aj & 7
			if int32(uint32(ah)>>(uint(K)%32))&K != 0 {
				if e == 0 {
					u = n
				} else {
					A = l
					B = k
					L = e
					o = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if o == 0 {
							N = *(*int32)(unsafe.Add(a, uint32(d)))
							f = 16711935
							i = 8
							p = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
							O = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
							m.StepsLeft = b - 1
							Fn11294(m, c+i, F)
							a = m.M
							b = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(P&f, i) | base.I32_rotr(P, p)&f
							Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, p)&f
						} else {
						}
						R = d + o
						ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
						al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
						S = ak ^ al
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
						*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
						q = 1
						T = (o + q) & 7
						U = L - q
						if U != 0 {
							A = A + q
							B = B + q
							L = U
							o = T
							continue
						}
						break
						break
					}
					u = T
				}
			} else {
				if e == 0 {
					u = n
				} else {
					C = l
					D = k
					V = e
					r = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if r == 0 {
							W = *(*int32)(unsafe.Add(a, uint32(d)))
							g = 16711935
							j = 8
							s = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
							X = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
							m.StepsLeft = b - 1
							Fn11294(m, c+j, F)
							a = m.M
							b = m.StepsLeft
							Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, s)&g
							Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, s)&g
						} else {
						}
						aa = d + r
						am = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
						*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
						an = ab ^ am
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
						t = 1
						ac = (r + t) & 7
						ad = V - t
						if ad != 0 {
							C = C + t
							D = D + t
							V = ad
							r = ac
							continue
						}
						break
						break
					}
					u = ac
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = u
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				ae = v
			} else {
				ae = e
			}
			if v != 0 {
				w = k + e
				x = l + e
				y = v
				z = ae
				k = w
				l = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		af = ao
	} else {
		af = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn11325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, g, aP, O, e, u, v, w, P, aQ, x, c, aR, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l, A int32
	var B, n, af, ag, C, h, i, D, aS, aT, aU, o, ah, ai, aj, aV int32
	var ak, aW, al, aX, aY, aZ, a0, p, am, an, ao, ap, aq, q, f, ar int32
	var a1, E, d, a2, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, F, G, aF, aG, aH, r, H, I, s, aI, aJ, J, j, k, K int32
	var a3, a4, a5, t, L, aK, aL, a6, aM, a7, aN, a8, a9, ba, bb, N int32
	var bc int32
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	O = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		u = l1
		v = l2
		w = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			P = g + 12
			aQ = m.G0
			x = 16
			c = aQ - x
			m.G0 = c
			aR = *(*int32)(unsafe.Add(a, uint32(P)))
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
			S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
			T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
			U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
			V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
			X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
			Y = 24
			Z = 8
			aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
			ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
			*(*int32)(unsafe.Add(a, uint32(c))) = ab
			y = v
			z = u
			ac = 1073741824
			ad = aa
			ae = ab
			l = aR & 7
			A = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn11315(m, c, O)
					a = m.M
					b = m.StepsLeft
					B = *(*int32)(unsafe.Add(a, uint32(c)))
					n = 16711935
					af = 8
					ag = 24
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
					C = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
					h = C
					i = B
					D = A + 1
				} else {
					h = ad
					i = ae
					D = A
				}
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aU = aS ^ aT
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aU)
				o = 1
				ah = (l + o) & 7
				ai = ac - o
				if ai != 0 {
					y = y + o
					z = z + o
					ac = ai
					ad = h
					ae = i
					l = ah
					A = D
					continue
				}
				break
				break
			}
			if D == 0 {
			} else {
				*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
				*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
				aj = 8
				aV = int32(uint32(h) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aV)
				ak = 16
				aW = int32(uint32(h) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aW)
				al = 24
				aX = int32(uint32(h) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aX)
				aY = int32(uint32(i) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aY)
				aZ = int32(uint32(i) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aZ)
				a0 = int32(uint32(i) >> (uint(al) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a0)
			}
			*(*int32)(unsafe.Add(a, uint32(P))) = ah
			m.G0 = c + 16
			p = 1073741824
			am = u + p
			an = v + p
			ao = w - p
			if w < p {
				u = am
				v = an
				w = ao
				continue
			}
			break
			break
		}
		ap = am
		aq = an
		q = ao
	} else {
		ap = l1
		aq = l2
		q = l3
	}
	if q != 0 {
		f = l0 + 32
		ar = g + 12
		a1 = m.G0
		E = 16
		d = a1 - E
		m.G0 = d
		a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
		as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
		aA = 24
		aB = 8
		aC = as | (au<<(uint(E)%32) | av<<(uint(aA)%32) | at<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
		aD = aw | (ay<<(uint(E)%32) | az<<(uint(aA)%32) | ax<<(uint(aB)%32))
		*(*int32)(unsafe.Add(a, uint32(d))) = aD
		aE = a2 & 7
		if q == 0 {
			N = aE
		} else {
			F = aq
			G = ap
			aF = q
			aG = aC
			aH = aD
			r = aE
			H = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if r == 0 {
					m.StepsLeft = b - 1
					Fn11315(m, d, O)
					a = m.M
					b = m.StepsLeft
					I = *(*int32)(unsafe.Add(a, uint32(d)))
					s = 16711935
					aI = 8
					aJ = 24
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(I&s, aI) | base.I32_rotr(I, aJ)&s
					J = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(J&s, aI) | base.I32_rotr(J, aJ)&s
					j = J
					k = I
					K = H + 1
				} else {
					j = aG
					k = aH
					K = H
				}
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				a5 = a3 ^ a4
				*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a5)
				t = 1
				L = (r + t) & 7
				aK = aF - t
				if aK != 0 {
					F = F + t
					G = G + t
					aF = aK
					aG = j
					aH = k
					r = L
					H = K
					continue
				}
				break
				break
			}
			if K == 0 {
				N = L
			} else {
				*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
				*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
				aL = 8
				a6 = int32(uint32(j) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(a6)
				aM = 16
				a7 = int32(uint32(j) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(a7)
				aN = 24
				a8 = int32(uint32(j) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a8)
				a9 = int32(uint32(k) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a9)
				ba = int32(uint32(k) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ba)
				bb = int32(uint32(k) >> (uint(aN) % 32))
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bb)
				N = L
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ar))) = N
		m.G0 = d + 16
	} else {
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bc
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, E, F, G, H, d, k, w, l, x, I, y, e, z, J int32
	var ah, K, ai, c, aj, n, A, B, L, o, N, f, i, p, O, P int32
	var Q, R, ak, al, S, q, T, U, C, D, V, r, W, g, j, s int32
	var X, Y, Z, aa, am, ab, an, t, ac, ad, u, v, ae, ao, af int32
	ag = m.G0
	h = ag - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		k = w
		l = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			ai = m.G0
			c = ai - 16
			m.G0 = c
			aj = *(*int32)(unsafe.Add(a, uint32(J)))
			n = aj & 7
			if int32(uint32(ah)>>(uint(K)%32))&K != 0 {
				if e == 0 {
					u = n
				} else {
					A = l
					B = k
					L = e
					o = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if o == 0 {
							N = *(*int32)(unsafe.Add(a, uint32(d)))
							f = 16711935
							i = 8
							p = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
							O = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
							m.StepsLeft = b - 1
							Fn11315(m, c+i, F)
							a = m.M
							b = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(P&f, i) | base.I32_rotr(P, p)&f
							Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, p)&f
						} else {
						}
						R = d + o
						ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
						al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
						S = ak ^ al
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
						*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
						q = 1
						T = (o + q) & 7
						U = L - q
						if U != 0 {
							A = A + q
							B = B + q
							L = U
							o = T
							continue
						}
						break
						break
					}
					u = T
				}
			} else {
				if e == 0 {
					u = n
				} else {
					C = l
					D = k
					V = e
					r = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if r == 0 {
							W = *(*int32)(unsafe.Add(a, uint32(d)))
							g = 16711935
							j = 8
							s = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
							X = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
							m.StepsLeft = b - 1
							Fn11315(m, c+j, F)
							a = m.M
							b = m.StepsLeft
							Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, s)&g
							Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, s)&g
						} else {
						}
						aa = d + r
						am = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
						*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
						an = ab ^ am
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
						t = 1
						ac = (r + t) & 7
						ad = V - t
						if ad != 0 {
							C = C + t
							D = D + t
							V = ad
							r = ac
							continue
						}
						break
						break
					}
					u = ac
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = u
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				ae = v
			} else {
				ae = e
			}
			if v != 0 {
				w = k + e
				x = l + e
				y = v
				z = ae
				k = w
				l = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		af = ao
	} else {
		af = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dk, o, b, ax, c, p, ay, az, d, aA, dl, aB, aC, aD, aE, q int32
	var aF, aG, r, dm, aH, aI, s, aJ, aK, t, aL, aM, u, aN, aO, v int32
	var aP, aQ, aR, w, aS, aT, e, aU, dn, aV, aW, aX, x, aY, aZ, y int32
	var do, a0, a1, z, a2, a3, A, a4, a5, B, a6, a7, C, a8, a9, ba int32
	var D, bb, bc, f, bd, dp, be, bf, bg, E, bh, bi, F, dq, bj, bk int32
	var G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, bt, K, bu, bv int32
	var g, bw, dr, bx, by, bz, L, bA, bB, N, ds, bC, bD, O, bE, bF int32
	var P, bG, bH, Q, bI, bJ, R, bK, bL, bM, S, bN, bO, h, bP, dt int32
	var bQ, bR, bS, T, bT, bU, U, du, bV, bW, V, bX, bY, W, bZ, b0 int32
	var X, b1, b2, Y, b3, b4, b5, Z, b6, b7, i, b8, dv, b9, ca, cb int32
	var aa, cc, cd, ab, dw, ce, cf, ac, cg, ch, ad, ci, cj, ae, ck, cl int32
	var af, cm, cn, co, ag, cp, cq, j, cr, dx, cs, ct, cu, ah, cv, cw int32
	var ai, dy, cx, cy, aj, cz, cA, ak, cB, cC, al, cD, cE, am, cF, cG int32
	var cH, an, cI, cJ, k, cK, dz, cL, cM, cN, ao, cO, cP, ap, dA, cQ int32
	var cR, aq, cS, cT, ar, cU, cV, as, cW, cX, at, cY, cZ, c0, au, c1 int32
	var c2, l, c3, c4, c5, av, c6, c7, c8, dB, dC, c9, da, aw, db, dc int32
	var dd, de, df, dg, n, dh, di, dj int32
	dk = m.G0
	o = 16
	b = dk - o
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 16711935
	p = 8
	ay = 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_rotr(ax&c, p) | base.I32_rotr(ax, ay)&c
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_rotr(az&c, p) | base.I32_rotr(az, ay)&c
	d = b + p
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(uint32(aD) >> (uint(o) % 32))
	q = aC * aE
	if q != 0 {
		aF = 16
		aG = q&65535 - int32(uint32(q)>>(uint(aF)%32))
		r = aG - int32(uint32(aG)>>(uint(aF)%32))
	} else {
		r = 1 - (aE + aC)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = dm + int32(uint32(aA)>>(uint(o)%32))
	aI = (r ^ aH) & 65535
	s = aB * aI
	if s != 0 {
		aJ = 16
		aK = s&65535 - int32(uint32(s)>>(uint(aJ)%32))
		t = aK - int32(uint32(aK)>>(uint(aJ)%32))
	} else {
		t = 1 - (aI + aB)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aM = aA & 65535
	u = aL * aM
	if u != 0 {
		aN = 16
		aO = u&65535 - int32(uint32(u)>>(uint(aN)%32))
		v = aO - int32(uint32(aO)>>(uint(aN)%32))
	} else {
		v = 1 - (aL + aM)
	}
	aP = aD + dl
	aQ = (t + (v ^ aP)) & 65535
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	w = aQ * aR
	if w != 0 {
		aS = 16
		aT = w&65535 - int32(uint32(w)>>(uint(aS)%32))
		e = aT - int32(uint32(aT)>>(uint(aS)%32))
	} else {
		e = 1 - (aR + aQ)
	}
	aU = e + t
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aW = (e ^ r) & 65535
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = aW * aX
	if x != 0 {
		aY = 16
		aZ = x&65535 - int32(uint32(x)>>(uint(aY)%32))
		y = aZ - int32(uint32(aZ)>>(uint(aY)%32))
	} else {
		y = 1 - (aX + aW)
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a0 = do + (aP ^ aU)
	a1 = (y ^ a0) & 65535
	z = aV * a1
	if z != 0 {
		a2 = 16
		a3 = z&65535 - int32(uint32(z)>>(uint(a2)%32))
		A = a3 - int32(uint32(a3)>>(uint(a2)%32))
	} else {
		A = 1 - (a1 + aV)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	a5 = (v ^ aU) & 65535
	B = a4 * a5
	if B != 0 {
		a6 = 16
		a7 = B&65535 - int32(uint32(B)>>(uint(a6)%32))
		C = a7 - int32(uint32(a7)>>(uint(a6)%32))
	} else {
		C = 1 - (a4 + a5)
	}
	a8 = dn + (e ^ aH)
	a9 = (A + (C ^ a8)) & 65535
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	D = a9 * ba
	if D != 0 {
		bb = 16
		bc = D&65535 - int32(uint32(D)>>(uint(bb)%32))
		f = bc - int32(uint32(bc)>>(uint(bb)%32))
	} else {
		f = 1 - (ba + a9)
	}
	bd = f + A
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	bf = (f ^ y) & 65535
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	E = bf * bg
	if E != 0 {
		bh = 16
		bi = E&65535 - int32(uint32(E)>>(uint(bh)%32))
		F = bi - int32(uint32(bi)>>(uint(bh)%32))
	} else {
		F = 1 - (bg + bf)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	bj = dq + (a8 ^ bd)
	bk = (F ^ bj) & 65535
	G = be * bk
	if G != 0 {
		bl = 16
		bm = G&65535 - int32(uint32(G)>>(uint(bl)%32))
		H = bm - int32(uint32(bm)>>(uint(bl)%32))
	} else {
		H = 1 - (bk + be)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	bo = (C ^ bd) & 65535
	I = bn * bo
	if I != 0 {
		bp = 16
		bq = I&65535 - int32(uint32(I)>>(uint(bp)%32))
		J = bq - int32(uint32(bq)>>(uint(bp)%32))
	} else {
		J = 1 - (bn + bo)
	}
	br = dp + (f ^ a0)
	bs = (H + (J ^ br)) & 65535
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	K = bs * bt
	if K != 0 {
		bu = 16
		bv = K&65535 - int32(uint32(K)>>(uint(bu)%32))
		g = bv - int32(uint32(bv)>>(uint(bu)%32))
	} else {
		g = 1 - (bt + bs)
	}
	bw = g + H
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	by = (g ^ F) & 65535
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	L = by * bz
	if L != 0 {
		bA = 16
		bB = L&65535 - int32(uint32(L)>>(uint(bA)%32))
		N = bB - int32(uint32(bB)>>(uint(bA)%32))
	} else {
		N = 1 - (bz + by)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	bC = ds + (br ^ bw)
	bD = (N ^ bC) & 65535
	O = bx * bD
	if O != 0 {
		bE = 16
		bF = O&65535 - int32(uint32(O)>>(uint(bE)%32))
		P = bF - int32(uint32(bF)>>(uint(bE)%32))
	} else {
		P = 1 - (bD + bx)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bH = (J ^ bw) & 65535
	Q = bG * bH
	if Q != 0 {
		bI = 16
		bJ = Q&65535 - int32(uint32(Q)>>(uint(bI)%32))
		R = bJ - int32(uint32(bJ)>>(uint(bI)%32))
	} else {
		R = 1 - (bG + bH)
	}
	bK = dr + (g ^ bj)
	bL = (P + (R ^ bK)) & 65535
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	S = bL * bM
	if S != 0 {
		bN = 16
		bO = S&65535 - int32(uint32(S)>>(uint(bN)%32))
		h = bO - int32(uint32(bO)>>(uint(bN)%32))
	} else {
		h = 1 - (bM + bL)
	}
	bP = h + P
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bR = (h ^ N) & 65535
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	T = bR * bS
	if T != 0 {
		bT = 16
		bU = T&65535 - int32(uint32(T)>>(uint(bT)%32))
		U = bU - int32(uint32(bU)>>(uint(bT)%32))
	} else {
		U = 1 - (bS + bR)
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bV = du + (bK ^ bP)
	bW = (U ^ bV) & 65535
	V = bQ * bW
	if V != 0 {
		bX = 16
		bY = V&65535 - int32(uint32(V)>>(uint(bX)%32))
		W = bY - int32(uint32(bY)>>(uint(bX)%32))
	} else {
		W = 1 - (bW + bQ)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	b0 = (R ^ bP) & 65535
	X = bZ * b0
	if X != 0 {
		b1 = 16
		b2 = X&65535 - int32(uint32(X)>>(uint(b1)%32))
		Y = b2 - int32(uint32(b2)>>(uint(b1)%32))
	} else {
		Y = 1 - (bZ + b0)
	}
	b3 = dt + (h ^ bC)
	b4 = (W + (Y ^ b3)) & 65535
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	Z = b4 * b5
	if Z != 0 {
		b6 = 16
		b7 = Z&65535 - int32(uint32(Z)>>(uint(b6)%32))
		i = b7 - int32(uint32(b7)>>(uint(b6)%32))
	} else {
		i = 1 - (b5 + b4)
	}
	b8 = i + W
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	ca = (i ^ U) & 65535
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aa = ca * cb
	if aa != 0 {
		cc = 16
		cd = aa&65535 - int32(uint32(aa)>>(uint(cc)%32))
		ab = cd - int32(uint32(cd)>>(uint(cc)%32))
	} else {
		ab = 1 - (cb + ca)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	ce = dw + (b3 ^ b8)
	cf = (ab ^ ce) & 65535
	ac = b9 * cf
	if ac != 0 {
		cg = 16
		ch = ac&65535 - int32(uint32(ac)>>(uint(cg)%32))
		ad = ch - int32(uint32(ch)>>(uint(cg)%32))
	} else {
		ad = 1 - (cf + b9)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	cj = (Y ^ b8) & 65535
	ae = ci * cj
	if ae != 0 {
		ck = 16
		cl = ae&65535 - int32(uint32(ae)>>(uint(ck)%32))
		af = cl - int32(uint32(cl)>>(uint(ck)%32))
	} else {
		af = 1 - (ci + cj)
	}
	cm = dv + (i ^ bV)
	cn = (ad + (af ^ cm)) & 65535
	co = *(*int32)(unsafe.Add(a, uint32(l2)+140))
	ag = cn * co
	if ag != 0 {
		cp = 16
		cq = ag&65535 - int32(uint32(ag)>>(uint(cp)%32))
		j = cq - int32(uint32(cq)>>(uint(cp)%32))
	} else {
		j = 1 - (co + cn)
	}
	cr = j + ad
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	ct = (j ^ ab) & 65535
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	ah = ct * cu
	if ah != 0 {
		cv = 16
		cw = ah&65535 - int32(uint32(ah)>>(uint(cv)%32))
		ai = cw - int32(uint32(cw)>>(uint(cv)%32))
	} else {
		ai = 1 - (cu + ct)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	cx = dy + (cm ^ cr)
	cy = (ai ^ cx) & 65535
	aj = cs * cy
	if aj != 0 {
		cz = 16
		cA = aj&65535 - int32(uint32(aj)>>(uint(cz)%32))
		ak = cA - int32(uint32(cA)>>(uint(cz)%32))
	} else {
		ak = 1 - (cy + cs)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+156))
	cC = (af ^ cr) & 65535
	al = cB * cC
	if al != 0 {
		cD = 16
		cE = al&65535 - int32(uint32(al)>>(uint(cD)%32))
		am = cE - int32(uint32(cE)>>(uint(cD)%32))
	} else {
		am = 1 - (cB + cC)
	}
	cF = dx + (j ^ ce)
	cG = (ak + (am ^ cF)) & 65535
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	an = cG * cH
	if an != 0 {
		cI = 16
		cJ = an&65535 - int32(uint32(an)>>(uint(cI)%32))
		k = cJ - int32(uint32(cJ)>>(uint(cI)%32))
	} else {
		k = 1 - (cH + cG)
	}
	cK = k + ak
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+172))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	cM = (k ^ ai) & 65535
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+168))
	ao = cM * cN
	if ao != 0 {
		cO = 16
		cP = ao&65535 - int32(uint32(ao)>>(uint(cO)%32))
		ap = cP - int32(uint32(cP)>>(uint(cO)%32))
	} else {
		ap = 1 - (cN + cM)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	cQ = dA + (cF ^ cK)
	cR = (ap ^ cQ) & 65535
	aq = cL * cR
	if aq != 0 {
		cS = 16
		cT = aq&65535 - int32(uint32(aq)>>(uint(cS)%32))
		ar = cT - int32(uint32(cT)>>(uint(cS)%32))
	} else {
		ar = 1 - (cR + cL)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	cV = (am ^ cK) & 65535
	as = cU * cV
	if as != 0 {
		cW = 16
		cX = as&65535 - int32(uint32(as)>>(uint(cW)%32))
		at = cX - int32(uint32(cX)>>(uint(cW)%32))
	} else {
		at = 1 - (cU + cV)
	}
	cY = dz + (k ^ cx)
	cZ = (ar + (at ^ cY)) & 65535
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	au = cZ * c0
	if au != 0 {
		c1 = 16
		c2 = au&65535 - int32(uint32(au)>>(uint(c1)%32))
		l = c2 - int32(uint32(c2)>>(uint(c1)%32))
	} else {
		l = 1 - (c0 + cZ)
	}
	c3 = l + ar
	c4 = (l ^ ap) & 65535
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+192))
	av = c4 * c5
	if av != 0 {
		c6 = 16
		c7 = av&65535 - int32(uint32(av)>>(uint(c6)%32))
		c8 = c7 - int32(uint32(c7)>>(uint(c6)%32))
	} else {
		c8 = 1 - (c5 + c4)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+196))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	da = (at ^ c3) & 65535
	aw = c9 * da
	if aw != 0 {
		db = 16
		dc = aw&65535 - int32(uint32(aw)>>(uint(db)%32))
		dd = dc - int32(uint32(dc)>>(uint(db)%32))
	} else {
		dd = 1 - (da + c9)
	}
	de = 65535
	df = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dd&de | (dB+(l^cQ))<<(uint(df)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = (dC+(c3^cY))&de | c8<<(uint(df)%32)
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 16711935
	dh = 8
	di = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(dg&n, dh) | base.I32_rotr(dg, di)&n
	dj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(dj&n, dh) | base.I32_rotr(dj, di)&n
	m.G0 = b + 16
	return
}
func Fn11342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, g, aS, O, e, v, w, x, P, aT, c, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, y, z, ae, l, af, ag, A int32
	var B, n, ah, ai, C, h, i, D, aU, aV, aW, o, E, aj, ak, aX int32
	var al, aY, am, aZ, a0, a1, a2, F, p, an, ao, ap, aq, ar, q, f int32
	var as, a3, d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, G, H, aI, r, aJ, aK, I, J, s, aL, aM, K, j, k int32
	var L, a4, a5, a6, t, N, aN, aO, a7, aP, a8, aQ, a9, ba, bb, bc int32
	var u, bd int32
	aR = m.G0
	g = aR - 16
	m.G0 = g
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	O = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		v = l1
		w = l2
		x = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			P = g + 12
			aT = m.G0
			c = aT - 16
			m.G0 = c
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			if Q < 0 {
				F = -1
			} else {
				R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(R)
				S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
				*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(S)
				T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
				*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(T)
				U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
				*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(U)
				V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
				*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(V)
				W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
				*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(W)
				X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
				*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(X)
				Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
				Z = 16
				aa = 24
				ab = 8
				ac = R | (T<<(uint(Z)%32) | U<<(uint(aa)%32) | S<<(uint(ab)%32))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
				ad = V | (X<<(uint(Z)%32) | Y<<(uint(aa)%32) | W<<(uint(ab)%32))
				*(*int32)(unsafe.Add(a, uint32(c))) = ad
				y = w
				z = v
				ae = 1073741824
				l = Q & 7
				af = ac
				ag = ad
				A = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if l == 0 {
						m.StepsLeft = b - 1
						Fn11336(m, c, O)
						a = m.M
						b = m.StepsLeft
						B = *(*int32)(unsafe.Add(a, uint32(c)))
						n = 16711935
						ah = 8
						ai = 24
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, ah) | base.I32_rotr(B, ai)&n
						C = *(*int32)(unsafe.Add(a, uint32(c)+4))
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, ah) | base.I32_rotr(C, ai)&n
						h = C
						i = B
						D = A + 1
					} else {
						h = af
						i = ag
						D = A
					}
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
					aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
					aW = aU ^ aV
					*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aW)
					o = 1
					E = (l + o) & 7
					aj = ae - o
					if aj != 0 {
						y = y + o
						z = z + o
						ae = aj
						l = E
						af = h
						ag = i
						A = D
						continue
					}
					break
					break
				}
				if D == 0 {
					F = E
				} else {
					*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
					*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
					ak = 8
					aX = int32(uint32(h) >> (uint(ak) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aX)
					al = 16
					aY = int32(uint32(h) >> (uint(al) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aY)
					am = 24
					aZ = int32(uint32(h) >> (uint(am) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aZ)
					a0 = int32(uint32(i) >> (uint(ak) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a0)
					a1 = int32(uint32(i) >> (uint(al) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a1)
					a2 = int32(uint32(i) >> (uint(am) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a2)
					F = E
				}
			}
			*(*int32)(unsafe.Add(a, uint32(P))) = F
			m.G0 = c + 16
			p = 1073741824
			an = v + p
			ao = w + p
			ap = x - p
			if x < p {
				v = an
				w = ao
				x = ap
				continue
			}
			break
			break
		}
		aq = an
		ar = ao
		q = ap
	} else {
		aq = l1
		ar = l2
		q = l3
	}
	if q != 0 {
		f = l0 + 32
		as = g + 12
		a3 = m.G0
		d = a3 - 16
		m.G0 = d
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		if at < 0 {
			u = -1
		} else {
			au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
			*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(au)
			av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
			*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(av)
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
			*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aw)
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
			*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ax)
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
			*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ay)
			az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
			*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(az)
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
			*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aA)
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aB)
			aC = 16
			aD = 24
			aE = 8
			aF = au | (aw<<(uint(aC)%32) | ax<<(uint(aD)%32) | av<<(uint(aE)%32))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
			aG = ay | (aA<<(uint(aC)%32) | aB<<(uint(aD)%32) | az<<(uint(aE)%32))
			*(*int32)(unsafe.Add(a, uint32(d))) = aG
			aH = at & 7
			if q == 0 {
				u = aH
			} else {
				G = ar
				H = aq
				aI = q
				r = aH
				aJ = aF
				aK = aG
				I = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if r == 0 {
						m.StepsLeft = b - 1
						Fn11336(m, d, O)
						a = m.M
						b = m.StepsLeft
						J = *(*int32)(unsafe.Add(a, uint32(d)))
						s = 16711935
						aL = 8
						aM = 24
						*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aL) | base.I32_rotr(J, aM)&s
						K = *(*int32)(unsafe.Add(a, uint32(d)+4))
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aL) | base.I32_rotr(K, aM)&s
						j = K
						k = J
						L = I + 1
					} else {
						j = aJ
						k = aK
						L = I
					}
					a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
					a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
					a6 = a4 ^ a5
					*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a6)
					t = 1
					N = (r + t) & 7
					aN = aI - t
					if aN != 0 {
						G = G + t
						H = H + t
						aI = aN
						r = N
						aJ = j
						aK = k
						I = L
						continue
					}
					break
					break
				}
				if L == 0 {
					u = N
				} else {
					*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
					*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
					aO = 8
					a7 = int32(uint32(j) >> (uint(aO) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(a7)
					aP = 16
					a8 = int32(uint32(j) >> (uint(aP) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(a8)
					aQ = 24
					a9 = int32(uint32(j) >> (uint(aQ) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a9)
					ba = int32(uint32(k) >> (uint(aO) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ba)
					bb = int32(uint32(k) >> (uint(aP) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bb)
					bc = int32(uint32(k) >> (uint(aQ) % 32))
					*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bc)
					u = N
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(as))) = u
		m.G0 = d + 16
	} else {
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bd
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn11343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, h, E, F, G, H, d, l, w, n, x, I, y, e, z, J int32
	var ai, K, aj, c, L, o, A, B, N, p, O, f, i, q, P, Q int32
	var R, S, ak, al, T, r, U, V, C, D, W, s, X, g, j, t int32
	var Y, Z, aa, ab, am, ac, an, u, ad, ae, k, v, af, ao, ag int32
	ah = m.G0
	h = ah - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		l = w
		n = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			aj = m.G0
			c = aj - 16
			m.G0 = c
			L = *(*int32)(unsafe.Add(a, uint32(J)))
			if L < 0 {
				k = -1
			} else {
				o = L & 7
				if int32(uint32(ai)>>(uint(K)%32))&K != 0 {
					if e == 0 {
						k = o
					} else {
						A = n
						B = l
						N = e
						p = o
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if p == 0 {
								O = *(*int32)(unsafe.Add(a, uint32(d)))
								f = 16711935
								i = 8
								q = 24
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, q)&f
								P = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(P&f, i) | base.I32_rotr(P, q)&f
								m.StepsLeft = b - 1
								Fn11336(m, c+i, F)
								a = m.M
								b = m.StepsLeft
								Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
								*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, q)&f
								R = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(R&f, i) | base.I32_rotr(R, q)&f
							} else {
							}
							S = d + p
							ak = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
							al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
							T = ak ^ al
							*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(T)
							*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
							r = 1
							U = (p + r) & 7
							V = N - r
							if V != 0 {
								A = A + r
								B = B + r
								N = V
								p = U
								continue
							}
							break
							break
						}
						k = U
					}
				} else {
					if e == 0 {
						k = o
					} else {
						C = n
						D = l
						W = e
						s = o
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if s == 0 {
								X = *(*int32)(unsafe.Add(a, uint32(d)))
								g = 16711935
								j = 8
								t = 24
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, t)&g
								Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, t)&g
								m.StepsLeft = b - 1
								Fn11336(m, c+j, F)
								a = m.M
								b = m.StepsLeft
								Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
								*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, t)&g
								aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(aa&g, j) | base.I32_rotr(aa, t)&g
							} else {
							}
							ab = d + s
							am = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
							ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
							*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
							an = ac ^ am
							*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
							u = 1
							ad = (s + u) & 7
							ae = W - u
							if ae != 0 {
								C = C + u
								D = D + u
								W = ae
								s = ad
								continue
							}
							break
							break
						}
						k = ad
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = k
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				af = v
			} else {
				af = e
			}
			if v != 0 {
				w = l + e
				x = n + e
				y = v
				z = af
				l = w
				n = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		ag = ao
	} else {
		ag = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ag
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn11365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var p, b, q, i, e, f, g, r, d, j, k, l, n, o, h, s int32
	var t int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(c, uint32(l0)+108))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = q
	i = l0 + 128
	if 1073741824 <= uint32(l3) {
		goto c
	}
	n = l1
	o = l2
	h = l3
d:
	if h != 0 {
		goto e
	}
a:
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l0)+108)) = t
	m.G0 = b + 16
	m.StepsLeft = a
	return 1
c:
	e = l1
	f = l2
	g = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11360(m, f, e, 1073741824, i, l0+32, b+12)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = 1073741824
	j = e + d
	k = f + d
	l = g - d
	if g < d {
		e = j
		f = k
		g = l
		goto f
	}
	n = j
	o = k
	h = l
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11360(m, o, n, h, i, l0+32, b+12)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var t, d, l, n, o, f, g, h, i, p, j, b, k, u, q, v int32
	var e, r, w, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(c, uint32(l0)+108))
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = l
	if l3 != 0 {
		goto a
	}
	s = l
b:
	*(*int32)(unsafe.Add(c, uint32(l0)+108)) = s
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
a:
	n = 1073741824
	if uint32(n) <= uint32(l3) {
		goto c
	}
	o = l3
d:
	g = l1
	i = l2
	j = l3
	k = o
	f = g
	h = i
	p = j
	b = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	q = 1
	m.StepsLeft = a - 1
	Fn11361(m, h, f, b, l0+128, l0+32, d+12, int32(uint32(u)>>(uint(q)%32))&q)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	e = p - b
	if uint32(e) < uint32(b) {
		goto g
	}
	r = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = r
		f = g
		h = i
		p = j
		b = k
		goto e
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	s = w
	goto b
c:
	o = n
	goto d
f:
	m.StepsLeft = a
	return 0
g:
	r = e
	goto h
}
func Fn11381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, g, aD, H, e, o, p, q, I, aE, r, c, aF, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X, Y int32
	var Z, aa, v, w, x, aG, aH, aI, i, ab, ac, j, ad, ae, af, ag int32
	var ah, k, f, ai, aJ, y, d, aK, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, z, A, aw, l, B, ax, ay, az, aA, C, D int32
	var E, aL, aM, aN, n, F, aB, G, aO int32
	aC = m.G0
	g = aC - 16
	m.G0 = g
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aD
	H = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		o = l1
		p = l2
		q = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			I = g + 12
			aE = m.G0
			r = 16
			c = aE - r
			m.G0 = c
			aF = *(*int32)(unsafe.Add(a, uint32(I)))
			J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
			S = 8
			T = 24
			U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
			V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c))) = V
			s = p
			t = o
			W = 1073741824
			h = aF & 7
			u = 0
			X = U
			Y = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					m.StepsLeft = b - 1
					Fn11373(m, c, H)
					a = m.M
					b = m.StepsLeft
					Z = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
					aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
					v = u + 1
					w = aa
					x = Z
				} else {
					v = u
					w = X
					x = Y
				}
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aI = aG ^ aH
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aI)
				i = 1
				ab = (h + i) & 7
				ac = W - i
				if ac != 0 {
					s = s + i
					t = t + i
					W = ac
					h = ab
					u = v
					X = w
					Y = x
					continue
				}
				break
				break
			}
			if v == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
				*(*int32)(unsafe.Add(a, uint32(e))) = x
			}
			*(*int32)(unsafe.Add(a, uint32(I))) = ab
			m.G0 = c + 16
			j = 1073741824
			ad = o + j
			ae = p + j
			af = q - j
			if q < j {
				o = ad
				p = ae
				q = af
				continue
			}
			break
			break
		}
		ag = ad
		ah = ae
		k = af
	} else {
		ag = l1
		ah = l2
		k = l3
	}
	if k != 0 {
		f = l0 + 32
		ai = g + 12
		aJ = m.G0
		y = 16
		d = aJ - y
		m.G0 = d
		aK = *(*int32)(unsafe.Add(a, uint32(ai)))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
		ar = 8
		as = 24
		at = am | al<<(uint(ar)%32) | ak<<(uint(y)%32) | aj<<(uint(as)%32)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
		au = aq | ap<<(uint(ar)%32) | ao<<(uint(y)%32) | an<<(uint(as)%32)
		*(*int32)(unsafe.Add(a, uint32(d))) = au
		av = aK & 7
		if k == 0 {
			G = av
		} else {
			z = ah
			A = ag
			aw = k
			l = av
			B = 0
			ax = at
			ay = au
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn11373(m, d, H)
					a = m.M
					b = m.StepsLeft
					az = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
					aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
					C = B + 1
					D = aA
					E = az
				} else {
					C = B
					D = ax
					E = ay
				}
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				aN = aL ^ aM
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aN)
				n = 1
				F = (l + n) & 7
				aB = aw - n
				if aB != 0 {
					z = z + n
					A = A + n
					aw = aB
					l = F
					B = C
					ax = D
					ay = E
					continue
				}
				break
				break
			}
			if C == 0 {
				G = F
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				G = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ai))) = G
		m.G0 = d + 16
	} else {
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aO
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn11382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, y, z, A, B, e, g, q, h, r, C, s, c, t, D int32
	var T, E, U, d, V, i, u, v, F, j, G, W, X, H, k, I int32
	var J, w, x, K, l, L, Y, N, Z, n, O, P, o, p, Q, aa int32
	var R int32
	var ab, ac, ad, ae int64
	S = m.G0
	f = S - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if l3 != 0 {
		z = l0 + 128
		A = 1073741824
		if uint32(A) <= uint32(l3) {
			B = A
		} else {
			B = l3
		}
		e = l0 + 32
		q = l1
		r = l2
		s = l3
		t = B
		g = q
		h = r
		C = s
		c = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = f + 12
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			E = 1
			U = m.G0
			d = U - 16
			m.G0 = d
			V = *(*int32)(unsafe.Add(a, uint32(D)))
			i = V & 7
			if int32(uint32(T)>>(uint(E)%32))&E != 0 {
				if c == 0 {
					o = i
				} else {
					u = h
					v = g
					F = c
					j = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if j == 0 {
							ab = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
							m.StepsLeft = b - 1
							Fn11373(m, d+8, z)
							a = m.M
							b = m.StepsLeft
							ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ac
						} else {
						}
						G = e + j
						W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
						X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						H = W ^ X
						*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
						k = 1
						I = (j + k) & 7
						J = F - k
						if J != 0 {
							u = u + k
							v = v + k
							F = J
							j = I
							continue
						}
						break
						break
					}
					o = I
				}
			} else {
				if c == 0 {
					o = i
				} else {
					w = h
					x = g
					K = c
					l = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if l == 0 {
							ad = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
							m.StepsLeft = b - 1
							Fn11373(m, d+8, z)
							a = m.M
							b = m.StepsLeft
							ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ae
						} else {
						}
						L = e + l
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
						N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
						*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
						Z = N ^ Y
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
						n = 1
						O = (l + n) & 7
						P = K - n
						if P != 0 {
							w = w + n
							x = x + n
							K = P
							l = O
							continue
						}
						break
						break
					}
					o = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = o
			m.G0 = d + 16
			p = C - c
			if uint32(p) < uint32(c) {
				Q = p
			} else {
				Q = c
			}
			if p != 0 {
				q = g + c
				r = h + c
				s = p
				t = Q
				g = q
				h = r
				C = s
				c = t
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
		R = aa
	} else {
		R = y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
}
func Fn11435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, g, aF, H, e, o, p, q, I, aG, r, c, aH, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X, Y int32
	var Z, aa, ab, v, w, x, aI, aJ, aK, i, ac, ad, j, ae, af, ag int32
	var ah, ai, k, f, aj, aL, y, d, aM, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, z, A, ax, l, B, ay, az, aA, aB, aC int32
	var C, D, E, aN, aO, aP, n, F, aD, G, aQ int32
	aE = m.G0
	g = aE - 16
	m.G0 = g
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	H = l0 + 128
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		o = l1
		p = l2
		q = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			I = g + 12
			aG = m.G0
			r = 16
			c = aG - r
			m.G0 = c
			aH = *(*int32)(unsafe.Add(a, uint32(I)))
			J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
			S = 8
			T = 24
			U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
			V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(c))) = V
			s = p
			t = o
			W = 1073741824
			h = aH & 7
			u = 0
			X = U
			Y = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					Z = 1
					m.StepsLeft = b - 1
					Fn9270(m, c, H, Z)
					a = m.M
					b = m.StepsLeft
					aa = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
					ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
					v = u + Z
					w = ab
					x = aa
				} else {
					v = u
					w = X
					x = Y
				}
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aK = aI ^ aJ
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aK)
				i = 1
				ac = (h + i) & 7
				ad = W - i
				if ad != 0 {
					s = s + i
					t = t + i
					W = ad
					h = ac
					u = v
					X = w
					Y = x
					continue
				}
				break
				break
			}
			if v == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
				*(*int32)(unsafe.Add(a, uint32(e))) = x
			}
			*(*int32)(unsafe.Add(a, uint32(I))) = ac
			m.G0 = c + 16
			j = 1073741824
			ae = o + j
			af = p + j
			ag = q - j
			if q < j {
				o = ae
				p = af
				q = ag
				continue
			}
			break
			break
		}
		ah = ae
		ai = af
		k = ag
	} else {
		ah = l1
		ai = l2
		k = l3
	}
	if k != 0 {
		f = l0 + 32
		aj = g + 12
		aL = m.G0
		y = 16
		d = aL - y
		m.G0 = d
		aM = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
		as = 8
		at = 24
		au = an | am<<(uint(as)%32) | al<<(uint(y)%32) | ak<<(uint(at)%32)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
		av = ar | aq<<(uint(as)%32) | ap<<(uint(y)%32) | ao<<(uint(at)%32)
		*(*int32)(unsafe.Add(a, uint32(d))) = av
		aw = aM & 7
		if k == 0 {
			G = aw
		} else {
			z = ai
			A = ah
			ax = k
			l = aw
			B = 0
			ay = au
			az = av
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					aA = 1
					m.StepsLeft = b - 1
					Fn9270(m, d, H, aA)
					a = m.M
					b = m.StepsLeft
					aB = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
					aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
					C = B + aA
					D = aC
					E = aB
				} else {
					C = B
					D = ay
					E = az
				}
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				aP = aN ^ aO
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aP)
				n = 1
				F = (l + n) & 7
				aD = ax - n
				if aD != 0 {
					z = z + n
					A = A + n
					ax = aD
					l = F
					B = C
					ay = D
					az = E
					continue
				}
				break
				break
			}
			if C == 0 {
				G = F
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				G = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(aj))) = G
		m.G0 = d + 16
	} else {
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aQ
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn11436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, y, z, A, B, e, g, q, h, r, C, s, c, t, D int32
	var T, E, U, d, V, i, u, v, F, j, G, W, X, H, k, I int32
	var J, w, x, K, l, L, Y, N, Z, n, O, P, o, p, Q, aa int32
	var R int32
	var ab, ac, ad, ae int64
	S = m.G0
	f = S - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if l3 != 0 {
		z = l0 + 128
		A = 1073741824
		if uint32(A) <= uint32(l3) {
			B = A
		} else {
			B = l3
		}
		e = l0 + 32
		q = l1
		r = l2
		s = l3
		t = B
		g = q
		h = r
		C = s
		c = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = f + 12
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			E = 1
			U = m.G0
			d = U - 16
			m.G0 = d
			V = *(*int32)(unsafe.Add(a, uint32(D)))
			i = V & 7
			if int32(uint32(T)>>(uint(E)%32))&E != 0 {
				if c == 0 {
					o = i
				} else {
					u = h
					v = g
					F = c
					j = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if j == 0 {
							ab = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
							m.StepsLeft = b - 1
							Fn9270(m, d+8, z, 1)
							a = m.M
							b = m.StepsLeft
							ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ac
						} else {
						}
						G = e + j
						W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
						X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						H = W ^ X
						*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
						k = 1
						I = (j + k) & 7
						J = F - k
						if J != 0 {
							u = u + k
							v = v + k
							F = J
							j = I
							continue
						}
						break
						break
					}
					o = I
				}
			} else {
				if c == 0 {
					o = i
				} else {
					w = h
					x = g
					K = c
					l = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if l == 0 {
							ad = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
							m.StepsLeft = b - 1
							Fn9270(m, d+8, z, 1)
							a = m.M
							b = m.StepsLeft
							ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ae
						} else {
						}
						L = e + l
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
						N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
						*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
						Z = N ^ Y
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
						n = 1
						O = (l + n) & 7
						P = K - n
						if P != 0 {
							w = w + n
							x = x + n
							K = P
							l = O
							continue
						}
						break
						break
					}
					o = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = o
			m.G0 = d + 16
			p = C - c
			if uint32(p) < uint32(c) {
				Q = p
			} else {
				Q = c
			}
			if p != 0 {
				q = g + c
				r = h + c
				s = p
				t = Q
				g = q
				h = r
				C = s
				c = t
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
		R = aa
	} else {
		R = y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
}
func Fn11464(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, q, r, s, t, f, e, d, g, u int32
	var v, h, w, x, i, y, z, A, B, C, D, E, F int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn11463(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	o = Fn8883(m, l, n, c+12, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn8883(m, q, r, c+4, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	f = 20
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g != 0 {
		goto d
	}
	h = 0
e:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = h
	w = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = w
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(e))) = x
	i = 1
f:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn8876(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11740(m, z, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11742(m, B, C, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 32)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	u = Fn8434(m, g)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(b, uint32(d)+4))
		h = v
		goto e
	}
	i = 0
	goto f
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, f, g, s, t, u, v, d, h, w, e, x int32
	var y, z, i, j, k, A, B, l, C, D, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	c = Fn8526(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if base.B2i32(r != 0) == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != 0 {
		goto d
	}
	d = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if h == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = 0
	m.StepsLeft = b - 1
	x = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, w, l1, l2, l3, l4, e, e, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x
	j = z
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if k != 0 {
		goto h
	}
c:
	l = i
i:
	n = l
j:
	m.StepsLeft = b
	return n
b:
	m.StepsLeft = b - 1
	C = Fn11484(m, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		n = C
		goto j
	}
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	t = m.T0[g].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		l = 0
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = v
	goto e
f:
	i = 0
	j = d
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11543(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, p, q, f, r, g, c, s, h, i, t, e, u, v, w int32
	var x, y, z, A, B, C, j, k, l, n, D int32
	d = 0
	if l0 == d {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn11751(m, 13694556, 7405)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[87]))
	if q == 0 {
		c = d
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[88]))
	if uint32(f) <= 255 {
		goto d
	}
	g = 0
e:
	c = g
c:
	s = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
	if s&1 != 0 {
		goto f
	}
	h = c
g:
	if c != 0 {
		goto h
	}
	i = h
i:
	if l0 == i {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if t != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11556(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11541(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6270(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11750(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	j = l0 + 112
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(k) <= 255 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[84])))
	g = r
	goto e
f:
	h = 13694388
	goto g
h:
	i = c
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn11546(m, l0, 18)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
o:
	goto k
n:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	w = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto o
l:
	*(*int32)(unsafe.Add(b, uint32(j))) = 257
	l = k << 3
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[84]))) = n
	*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[85]))) = uint8(n)
	goto m
}
func Fn11560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, e, f, c, p, q, j, k, l, n, o, g, r, s int32
	var t int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(b, uint32(h)+128))
	if i == 0 {
		if 1073741824 <= uint32(l3) {
			d = l1
			e = l2
			f = l3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = 1073741824
				p = *(*int32)(unsafe.Add(b, uint32(l0)+100))
				q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
				m.StepsLeft = a - 1
				Fn9274(m, e, d, c, p, l0+32, q)
				b = m.M
				a = m.StepsLeft
				j = d + c
				k = e + c
				l = f - c
				if f < c {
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
			r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn9274(m, o, n, g, r, l0+32, s)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, h, l0+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn11578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, p, j, k, l, n, o, h, i, q int32
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			c = 1073741824
			g = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn11423(m, e, d, c, g, l0+32, g+128, g+136, p)
			b = m.M
			a = m.StepsLeft
			j = d + c
			k = e + c
			l = f - c
			if f < c {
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
		h = l
	} else {
		n = l1
		o = l2
		h = l3
	}
	if h != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		m.StepsLeft = a - 1
		Fn11423(m, o, n, h, i, l0+32, i+128, i+136, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, k, l, h, n, i, j, o, p, q, r, e int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(b, uint32(d)+496))
	if base.B2i32(f == c)|base.B2i32(uint32(l3) < 16)|(base.B2i32(l2 == c)|base.B2i32(l1 == c)) != 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+500))
	if g == 0 {
		e = c
		goto b
	}
	if 16777217 <= uint32(l3) {
		goto d
	}
	i = l0 + 32
	j = *(*int32)(unsafe.Add(b, uint32(d)+512))
	if j != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	q = Fn8998(m, d+496, i, l2, l1, l3, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = c
		goto b
	}
c:
	e = 1
b:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535081)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 191, h, h)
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
	m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, f, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	o := m.StepsLeft
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	a := m.M
	var b, bG, bH, D, aE, bI, bJ, Q, aF, R, aG, ar, bK, L, z, S int32
	var t, bL, U, V, u, bM, W, bN, X, bO, Y, bP, aH, bQ, aI, aJ int32
	var as, bR, A, bS, Z, bT, bU, bV, bW, aK, aL, bX, aM, aN, at, bY int32
	var B, bZ, aa, b0, b1, b2, b3, aO, aP, au, b4, aQ, aR, av, b5, C int32
	var b6, ab, b7, b8, b9, ca, aS, aw, aT, aU, aV, aW, aX, aY, ax, ay int32
	var az, cb, aZ, a0, ac, a1, a2, a3, a4, a5, a6, ad, a7, a8, a9, aA int32
	var e, f, aB, g, d, h, i, j, k, l, n, cc, ae, E, c, cd int32
	var F, ce, G, cf, H, I, cg, ba, ch, af, ci, cj, ck, cl, bb, bc int32
	var cm, ag, cn, co, cp, cq, bd, be, N, O, bf, cr, ah, cs, ct, cu int32
	var cv, bg, bh, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, q, r, s int32
	var cw, ai, cx, cy, cz, cA, br, cB, aj, cC, cD, cE, cF, bs, cG, ak int32
	var cH, cI, cJ, cK, bt, bu, bv, bw, cL, al, cM, cN, cO, cP, bx, by int32
	var aC, bz, bA, v, bB, w, am, bC, x, y, J, K, an, ao, ap, aq int32
	var T, P, cQ, cR, bD, cS, cT, cU, bE, cV, cW, bF int32
	var aD int64
	_ = cb
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		goto c
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 == 0 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bF = 15 - cW
	if bF != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
c:
	m.StepsLeft = o
	return 1
e:
	m.StepsLeft = o - 1
	bG = Fn8571(m, l0)
	a = m.M
	o = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	D = bG << 3
	aE = 0
	bI = base.I32_div_s(D+256, int32(32))
	if base.B2i32(l1 == aE)|base.B2i32(b == aE) != 0 {
		T = -1
		goto b
	}
	if base.B2i32(D == 128)|base.B2i32(D == 256) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	Q = 16
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	R = 24
	aG = bJ<<(uint(Q)%32) | aF<<(uint(R)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = 8
	z = aG | (ar | bK<<(uint(L)%32))
	S = 2
	t = int32(uint32(D-128) >> (uint(S) % 32))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	U = z ^ bL
	V = 14
	u = 1020
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&u)+uint32(_consts[91])))
	W = 22
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(W)%32))&u)+uint32(_consts[92])))
	X = 6
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&u)+uint32(_consts[93])))
	Y = 255
	bP = *(*int32)(unsafe.Add(a, uint32(U&Y<<(uint(S)%32))+uint32(_consts[94])))
	aH = bM ^ bN ^ bO ^ bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aJ = bQ<<(uint(Q)%32) | aI<<(uint(R)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = aJ | (as | bR<<(uint(L)%32))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	Z = A ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&u)+uint32(_consts[91])))
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&u)+uint32(_consts[92])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(X)%32))&u)+uint32(_consts[93])))
	bW = *(*int32)(unsafe.Add(a, uint32(Z&Y<<(uint(S)%32))+uint32(_consts[94])))
	aK = bT ^ bU ^ bV ^ bW
	aL = aH ^ aK
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aN = bX<<(uint(Q)%32) | aM<<(uint(R)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	B = aN | (at | bY<<(uint(L)%32))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	aa = B ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&u)+uint32(_consts[91])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&u)+uint32(_consts[92])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&u)+uint32(_consts[93])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa&Y<<(uint(S)%32))+uint32(_consts[94])))
	aO = b0 ^ b1 ^ b2 ^ b3
	aP = aL ^ aO
	au = 16711935
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aR = b4<<(uint(Q)%32) | aQ<<(uint(R)%32)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	C = aR | (av | b5<<(uint(L)%32))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	ab = C ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(V)%32))&u)+uint32(_consts[91])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(W)%32))&u)+uint32(_consts[92])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(X)%32))&u)+uint32(_consts[93])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab&Y<<(uint(S)%32))+uint32(_consts[94])))
	aS = b7 ^ b8 ^ b9 ^ ca ^ aK
	aw = aS ^ aO
	aT = base.I32_rotl(aL^aw, Q)
	aU = aP<<(uint(L)%32)&-16711936 | int32(uint32(aP)>>(uint(L)%32))&au ^ aT
	aV = aU ^ aw
	aW = aH ^ aS
	aX = base.I32_rotr(aW&au, L) | base.I32_rotr(aW, R)&au
	aY = aT ^ aX
	ax = aV ^ aY
	ay = aX ^ aU
	az = 0
	cb = base.B2i32(uint32(D) < 129)
	if uint32(D) < 129 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = 16711935
	a1 = 8
	a2 = 24
	a3 = base.I32_rotr(a0&ac, a1) | base.I32_rotr(a0, a2)&ac
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = base.I32_rotr(a4&ac, a1) | base.I32_rotr(a4, a2)&ac
	if uint32(D) < 193 {
		aA = a5
		e = ay
		f = ax
		aB = a3
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = 16711935
	a7 = 8
	a8 = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = a5
	e = ay ^ (base.I32_rotr(a6&ad, a7) | base.I32_rotr(a6, a8)&ad)
	f = base.I32_rotr(a9&ad, a7) | base.I32_rotr(a9, a8)&ad ^ ax
	aB = a3
d:
	g = 31
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ A
	h = 29
	i = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ z
	j = 13
	k = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ z
	l = aA ^ aV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b))) = e<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ B
	n = aB ^ aw ^ aY
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ C
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	ae = cc ^ e
	E = 14
	c = 1020
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[94])))
	F = 22
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[93])))
	G = 6
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(G)%32))&c)+uint32(_consts[92])))
	H = 255
	I = 2
	cg = *(*int32)(unsafe.Add(a, uint32(ae&H<<(uint(I)%32))+uint32(_consts[91])))
	ba = cd ^ ce ^ cf ^ cg
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	af = ch ^ f
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[94])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[93])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[92])))
	cl = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[91])))
	bb = ci ^ cj ^ ck ^ cl
	bc = ba ^ bb
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	ag = cm ^ l
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[94])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[93])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[92])))
	cq = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[91])))
	bd = cn ^ co ^ cp ^ cq
	be = bc ^ bd
	N = 16711935
	O = 8
	bf = 24
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	ah = cr ^ n
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[94])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[93])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[92])))
	cv = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[91])))
	bg = cs ^ ct ^ cu ^ cv ^ bb
	bh = bd ^ bg
	bi = bc ^ bh
	bj = base.I32_rotr(be&N, O) | base.I32_rotr(be, bf)&N ^ bi
	bk = 16
	bl = base.I32_rotl(bh, bk)
	bm = bj ^ bl
	p = bm ^ B
	bn = ba ^ bg
	bo = -16711936
	bp = bn<<(uint(O)%32)&bo | int32(uint32(bn)>>(uint(O)%32))&N
	bq = bp ^ bi
	q = bq ^ (bl ^ C)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ e
	r = bj ^ z ^ bp
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ l
	s = A ^ bm ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q<<(uint(h)%32) | int32(uint32(s)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q<<(uint(d)%32) | int32(uint32(s)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q<<(uint(j)%32) | int32(uint32(s)>>(uint(k)%32)) ^ f
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	ai = r ^ cw
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[91])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[92])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[93])))
	cA = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[94])))
	br = cx ^ cy ^ cz ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	aj = s ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[91])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[92])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[93])))
	cF = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[94])))
	bs = cC ^ cD ^ cE ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	ak = q ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[91])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[92])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[93])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[94])))
	bt = bs ^ (cH ^ cI ^ cJ ^ cK)
	bu = br ^ bt
	bv = base.I32_rotr(bu&N, O) | base.I32_rotr(bu, bf)&N
	bw = br ^ bs
	cL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	al = p ^ cL
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(E)%32))&c)+uint32(_consts[91])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(F)%32))&c)+uint32(_consts[92])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(G)%32))&c)+uint32(_consts[93])))
	cP = *(*int32)(unsafe.Add(a, uint32(al&H<<(uint(I)%32))+uint32(_consts[94])))
	bx = cM ^ cN ^ cO ^ cP
	by = bw ^ bx
	aC = bt ^ bx
	bz = base.I32_rotl(bw^aC, bk)
	bA = by<<(uint(O)%32)&bo | int32(uint32(by)>>(uint(O)%32))&N ^ bz
	v = bv ^ e ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (at<<(uint(h)%32) | int32(uint32(C)>>(uint(i)%32)))
	bB = bz ^ bv
	w = bB ^ (n ^ aC)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (as<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	am = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (A<<(uint(d)%32) | int32(uint32(aF)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (B<<(uint(d)%32) | int32(uint32(aQ)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (A<<(uint(j)%32) | int32(uint32(aG)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (B<<(uint(j)%32) | int32(uint32(aR)>>(uint(k)%32)))
	bC = aC ^ bA
	x = bC ^ (f ^ bB)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (ar<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	y = l ^ bC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y ^ (av<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (C<<(uint(d)%32) | int32(uint32(aI)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y ^ (z<<(uint(d)%32) | int32(uint32(aM)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (C<<(uint(j)%32) | int32(uint32(aJ)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y ^ (z<<(uint(j)%32) | int32(uint32(aN)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y<<(uint(h)%32) | int32(uint32(w)>>(uint(i)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v<<(uint(h)%32) | int32(uint32(y)>>(uint(i)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x<<(uint(h)%32) | int32(uint32(v)>>(uint(i)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w<<(uint(h)%32) | int32(uint32(x)>>(uint(i)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x<<(uint(d)%32) | int32(uint32(v)>>(uint(g)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w<<(uint(d)%32) | int32(uint32(x)>>(uint(g)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y<<(uint(d)%32) | int32(uint32(w)>>(uint(g)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v<<(uint(d)%32) | int32(uint32(y)>>(uint(g)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x<<(uint(j)%32) | int32(uint32(v)>>(uint(k)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w<<(uint(j)%32) | int32(uint32(x)>>(uint(k)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y<<(uint(j)%32) | int32(uint32(w)>>(uint(k)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v<<(uint(j)%32) | int32(uint32(y)>>(uint(k)%32)) ^ p
	if uint32(D) < 129 {
		T = az
		goto b
	}
	J = 31
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v<<(uint(J)%32) | int32(uint32(y)>>(uint(K)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x<<(uint(J)%32) | int32(uint32(v)>>(uint(K)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w<<(uint(J)%32) | int32(uint32(x)>>(uint(K)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y<<(uint(J)%32) | int32(uint32(w)>>(uint(K)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r<<(uint(J)%32) | int32(uint32(p)>>(uint(K)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s<<(uint(J)%32) | int32(uint32(r)>>(uint(K)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q<<(uint(J)%32) | int32(uint32(s)>>(uint(K)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p<<(uint(J)%32) | int32(uint32(q)>>(uint(K)%32)) ^ l
	if uint32(D) < 193 {
		T = az
		goto b
	}
	an = 19
	ao = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e<<(uint(an)%32) | int32(uint32(l)>>(uint(ao)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f<<(uint(an)%32) | int32(uint32(e)>>(uint(ao)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(an)%32) | int32(uint32(f)>>(uint(ao)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(an)%32) | int32(uint32(n)>>(uint(ao)%32)) ^ B
	ap = 31
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (ar<<(uint(ap)%32) | int32(uint32(B)>>(uint(aq)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (as<<(uint(ap)%32) | int32(uint32(z)>>(uint(aq)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (av<<(uint(ap)%32) | int32(uint32(A)>>(uint(aq)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y ^ (at<<(uint(ap)%32) | int32(uint32(C)>>(uint(aq)%32)))
	T = az
b:
	P = b + 312
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = aD
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = 4441
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = aD
	bD = 56
	cS = (cR-1)&7 | (cQ<<2+bD)&bD
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cS)
	if T < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	goto f
a:
	m.StepsLeft = o
	return 0
i:
	if D != 192 {
		T = -2
		goto b
	}
	goto j
k:
	aZ = 0
	aA = aZ
	e = ay
	f = ax
	aB = aZ
	goto d
l:
	m.StepsLeft = o - 1
	Fn11732(m)
	a = m.M
	o = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = o - 1
	Fn11733(m, 8993003, 0, 8402105)
	a = m.M
	o = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = o - 1
	Fn11734(m, 6, 176, bE, bE)
	a = m.M
	o = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = o
	return 0
g:
	base.MemoryCopy(m, l0+32, l2, bF)
	goto h
}
func Fn11697(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, k, l, c, n, o, p, f, q, r, g, s, t int32
	var h int32
	m.StepsLeft = a - 1
	d = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[106])) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[107])) = e
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn11751(m, 13694564, 7406)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	n = *(*int32)(unsafe.Add(b, _consts[108]))
	if base.B2i32(k != c)&base.B2i32(n != c) == c {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn11550(m, 13694624)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[109])) = uint8(f)
	h = f
c:
	*(*int32)(unsafe.Add(b, _consts[110])) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	Fn11750(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, _consts[106])) = g
	s = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	Fn11750(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[107])) = 0
	h = g
	goto c
}
func Fn11699(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, h, i, d, b, o, j, p, q, k, e, l, n int32
	_ = p
	f = *(*int32)(unsafe.Add(a, _consts[111]))
	if f == 0 {
		goto b
	}
	h = f
c:
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	if i == 32 {
		goto d
	}
	k = h
	e = i
e:
	*(*int32)(unsafe.Add(a, _consts[112])) = e + 1
	l = k + e<<2
	*(*int32)(unsafe.Add(a, uint32(l+132))) = 7576
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 11949
	n = 0
f:
	*(*int32)(unsafe.Add(a, _consts[113])) = base.B2i32(n == 0)
	m.StepsLeft = c
	return
b:
	g = 30490376
	*(*int32)(unsafe.Add(a, _consts[111])) = g
	h = g
	goto c
d:
	d = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = c - 1
	b = Fn18597(m, d)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	j = 0
	if base.B2i32(o&3 == j)|base.B2i32(d == j) != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	if b == 0 {
		n = -1
		goto f
	}
	p = 30490368
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	k = b
	e = 0
	goto e
}
func Fn11738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, l, n, o, i, p, f, q, j, r, c, k int32
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	d = l0 - -64
	h = *(*int32)(unsafe.Add(b, _consts[114]))
	if h != 7380 {
		goto c
	}
	if d == 0 {
		c = g
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[115])))
	if n == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	i = Fn18597(m, d)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		c = i
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786688, j, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = f
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c != 0 {
		goto g
	}
	k = 0
h:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	if e == 0 {
		goto f
	}
	c = e
	goto a
b:
	m.StepsLeft = a
	return 0
d:
	o = 1
	*(*uint8)(unsafe.Add(b, _consts[115])) = uint8(o)
	goto e
g:
	k = (c + 63) & -64
	goto h
}
func Fn11792(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, X, y, aU, z, Y, A, B, aV, Z, aW, aa, j, c, aX int32
	var o, p, ab, C, aY, D, ac, E, F, aZ, ad, a0, ae, k, d, a1 int32
	var a2, a3, af, ag, ah, G, ai, aj, ak, H, al, I, am, J, an, ao int32
	var f, h, q, ap, aq, ar, K, as, at, L, r, au, N, s, t, O int32
	var av, aw, ax, ay, a4, a5, a6, az, a7, a8, a9, ba, aA, aB, aC, P int32
	var aD, aE, aF, Q, aG, R, aH, S, aI, aJ, g, i, u, aK, aL, aM int32
	var T, aN, aO, U, v, aP, V, w, x, W, aQ, aR, aS, aT, l int32
	e = 0
	n = 8823444
	m.StepsLeft = b - 1
	Fn18423(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn18577(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == X {
		goto j
	}
	y = X - n
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[116]))))
	if aU != 0 {
		j = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	if z == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y == 0 {
		j = e
		goto d
	}
	A = Y
	B = z + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aV = Fn18587(m, n, A, y)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa != 0 {
		A = aa
		B = B + 4
		goto k
	}
	j = e
d:
	c = j
n:
	if c != 0 {
		goto o
	}
p:
	o = 8822016
	p = 0
	m.StepsLeft = b - 1
	Fn18423(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn18577(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == ab {
		goto q
	}
	C = ab - o
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[118]))))
	if aY != 0 {
		k = p
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	if D == 0 {
		k = p
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == 0 {
		k = p
		goto e
	}
	E = ac
	F = D + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aZ = Fn18587(m, o, E, C)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae != 0 {
		E = ae
		F = F + 4
		goto r
	}
	k = p
e:
	d = k
u:
	if d == 0 {
		l = e
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		l = e
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(a2+6) {
		l = e
		goto a
	}
	if (d^l0)&3 != 0 {
		goto v
	}
	if d&3 == 0 {
		f = d
		h = l0
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	if af == 0 {
		goto b
	}
	ag = 1
	ah = l0 + ag
	G = d + ag
	if G&3 == 0 {
		goto w
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto b
	}
	aj = 2
	ak = l0 + aj
	H = d + aj
	if H&3 == 0 {
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	if al == 0 {
		goto b
	}
	I = 3
	am = l0 + I
	J = d + I
	if J&I == 0 {
		goto y
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto b
	}
	ao = 4
	f = d + ao
	h = l0 + ao
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = -2139062144
	if (16843008-q|q)&ap != ap {
		N = f
		s = q
		t = h
		goto h
	}
	aq = f
	ar = q
	K = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	as = 4
	at = K + as
	L = aq + as
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	au = -2139062144
	if (16843008-r|r)&au == au {
		aq = L
		ar = r
		K = at
		goto z
	}
	N = L
	s = r
	t = at
h:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	if s&255 == 0 {
		goto b
	}
	O = N + 1
	av = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay != 0 {
		O = O + aw
		av = ax
		goto A
	}
b:
	m.StepsLeft = b - 1
	a4 = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = 47
	*(*uint16)(unsafe.Add(a, uint32(a4+l0))) = uint16(a5)
	m.StepsLeft = b - 1
	a6 = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	az = a6 + l0
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(az))) = a8
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l
B:
	m.StepsLeft = b - 1
	a9 = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(a9+1) {
		l = e
		goto a
	}
	if (c^l0)&3 != 0 {
		goto C
	}
	if c&3 == 0 {
		g = c
		i = l0
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	if aA == 0 {
		goto c
	}
	aB = 1
	aC = l0 + aB
	P = c + aB
	if P&3 == 0 {
		goto D
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD == 0 {
		goto c
	}
	aE = 2
	aF = l0 + aE
	Q = c + aE
	if Q&3 == 0 {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	if aG == 0 {
		goto c
	}
	R = 3
	aH = l0 + R
	S = c + R
	if S&R == 0 {
		goto F
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	if aI == 0 {
		goto c
	}
	aJ = 4
	g = c + aJ
	i = l0 + aJ
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = -2139062144
	if (16843008-u|u)&aK != aK {
		V = g
		w = u
		x = i
		goto i
	}
	aL = g
	aM = u
	T = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	aN = 4
	aO = T + aN
	U = aL + aN
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = -2139062144
	if (16843008-v|v)&aP == aP {
		aL = U
		aM = v
		T = aO
		goto G
	}
	V = U
	w = v
	x = aO
i:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(w)
	if w&255 == 0 {
		goto c
	}
	W = V + 1
	aQ = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT != 0 {
		W = W + aR
		aQ = aS
		goto H
	}
c:
	l = l0
	goto a
j:
	c = 0
	goto n
I:
	j = Z + 1
	goto d
l:
	Z = A + y
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aW == 61 {
		goto I
	}
	goto m
o:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX != 0 {
		goto B
	}
	goto p
q:
	d = 0
	goto u
J:
	k = ad + 1
	goto e
s:
	ad = E + C
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0 == 61 {
		goto J
	}
	goto t
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = d
	s = a3
	t = l0
	goto h
w:
	f = G
	h = ah
	goto f
x:
	f = H
	h = ak
	goto f
y:
	f = J
	h = am
	goto f
C:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = c
	w = ba
	x = l0
	goto i
D:
	g = P
	i = aC
	goto g
E:
	g = Q
	i = aF
	goto g
F:
	g = S
	i = aH
	goto g
}
func Fn11806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, e, o, p, q, r, s, d, t, u, f, v, c int32
	var g, w, h, x, i, y int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 8 {
		goto d
	}
	e = 0
e:
	if e != 0 {
		goto f
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn4704(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, _consts[121]))
	e = base.B2i32(l == n)
	goto e
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p-8)))
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b - 1
	g = Fn11803(m, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return g
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&64 != 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	c = d
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn11822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, d, i, e, j int32
	var f int64
	if l1 == 0 {
		b = 0
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		b = g & 983047
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	if base.B2i32(1 < uint32(b-6))&base.B2i32(2 <= uint32(b-65539)) == c {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 9
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 73014444048
		h = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(base.B2i32(b == 65539))
		d = base.B2i32(b == 7)
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(base.B2i32(b == 65540))
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
		return
	}
	if l1 == 0 {
		e = 0
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = i
	}
	if e == 1018 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 9
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 73014444048
		j = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	} else {
	}
	return
}
func Fn11916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, k, d, l, n, o, f, p, q, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	switch l {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		c = 0
	}
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8719168)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, 181, e, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
j:
	if l1 != 0 {
		goto k
	}
l:
	f = 1
	if l2 == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	c = f
	goto a
i:
	c = 1
	goto a
h:
	c = 1
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto l
}
func Fn11950(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, d, r, s int32
	var t int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn6568(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c <= 204 {
		goto d
	}
	if c == 205 {
		goto e
	}
	if c == 786 {
		goto b
	}
	if c != 1059 {
		goto c
	}
b:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(b, uint32(s)+12))
	m.StepsLeft = a
	return t
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8660061)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 152, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a
	return o
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a
	return l
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a
	return j
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	switch c - 22 {
	case 0:
		goto h
	case 1:
		goto b
	default:
		goto c
	case 3:
		goto g
	case 4:
		goto f
	}
}
func Fn11982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ag, n, ah, f, c, ai, H, d, h, I, aj, s, i, J, ak int32
	var g, j, t, o, u, K, p, L, al, v, N, am, w, O, P, an int32
	var x, Q, ao, y, z, R, ap, S, aq, ar, T, A, e, k, U, V int32
	var W, as, B, X, at, C, Y, Z, au, D, aa, av, E, ab, ac, ad int32
	var ae, F, aw, ax, ay, l, q, az, aA, af, aB, aC, aD, aE, aF, G int32
	r = 0
	ag = m.G0
	n = ag - 16
	m.G0 = n
	if l1 <= r {
		goto i
	}
	f = l1
j:
	m.StepsLeft = b - 1
	c = Fn11736(m, f+1, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		G = r
		goto d
	}
	H = 0
	if f <= 0 {
		goto k
	}
	d = f
	h = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if I < 0 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[122]))))
	if aj != 224 {
		goto e
	}
	s = 1
	if s < d {
		d = d - s
		h = h + s
		goto l
	}
	q = 0
f:
	if q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	m.StepsLeft = b - 1
	aD = Fn6660(m, 0, n+12, q, 13246856)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = aD
d:
	m.G0 = n + 16
	m.StepsLeft = b
	return G
i:
	m.StepsLeft = b - 1
	ah = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	f = ah
	goto j
a:
	m.StepsLeft = b
	return 0
b:
	q = l
	goto f
c:
	t = -1
	if g&3 != 0 {
		l = t
		goto b
	}
	if g == 0 {
		goto n
	}
	if 5 <= g {
		goto o
	}
	e = c
	k = j
	U = 3
p:
	V = 255
	W = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= W {
		goto q
	}
	B = V
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= X {
		goto s
	}
	C = V
t:
	Y = 255
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= Z {
		goto u
	}
	D = Y
v:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if 0 <= aa {
		goto w
	}
	E = Y
x:
	if base.I32_extend8_s(B|C|D|E) < 0 {
		l = t
		goto b
	}
	ab = 255
	ac = C&ab<<12 | B&ab<<18
	ad = D << 6 & 16320
	ae = ac | ad
	F = int32(uint32(ac) >> 16)
	switch int32(-1) {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	ax = E | ad
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	ay = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ay)
g:
	l = U - H
	goto b
k:
	g = f
	j = l0
	goto c
e:
	if uint32(d) < 4 {
		goto A
	}
	i = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+f-1+i))))
	if J < 0 {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[122]))))
	if ak&236 != 224 {
		goto h
	}
	if 4 < d+i {
		i = i - 1
		goto B
	}
	l = -1
	goto b
A:
	g = d
	j = h
	goto c
C:
	g = d + i
	j = h
	goto c
h:
	goto C
n:
	q = 0
	goto f
o:
	o = 0
	u = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 255
	p = j + u
	L = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= L {
		goto E
	}
	v = K
F:
	N = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if 0 <= N {
		goto G
	}
	w = K
H:
	O = 255
	P = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	if 0 <= P {
		goto I
	}
	x = O
J:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p+3))))
	if 0 <= Q {
		goto K
	}
	y = O
L:
	if base.I32_extend8_s(v|w|x|y) < 0 {
		l = t
		goto b
	}
	z = o + c
	R = x << 6
	ap = y | R
	*(*uint8)(unsafe.Add(a, uint32(z+2))) = uint8(ap)
	S = w << 12
	aq = int32(uint32(S|R&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(aq)
	ar = int32(uint32(S&983040|v<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ar)
	T = o + 3
	A = u + 4
	if A < g-4 {
		o = T
		u = A
		goto D
	}
	e = T + c
	k = j + A
	U = o + 6
	goto p
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[122]))))
	v = al
	goto F
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[122]))))
	w = am
	goto H
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[122]))))
	x = an
	goto J
K:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[122]))))
	y = ao
	goto L
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[122]))))
	B = as
	goto r
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[122]))))
	C = at
	goto t
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[122]))))
	D = au
	goto v
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[122]))))
	E = av
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	aw = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aw)
	goto g
z:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	goto g
m:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8700001)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 118, af, af)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = r
	goto d
}
func Fn12087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, d, e, k, l, n, f, o, p, g, h, q, r, s int32
	var i, t, u, v, w, A, x, B, j int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch z - 6 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	v = -1
	if l5 == 8 {
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l5 == 16 {
		goto f
	}
	w = 1
g:
	m.StepsLeft = a - 1
	Fn18325(m, 0, w, 8711433, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	j = v
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
c:
	B = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, _consts[123])) = B
	j = 0
	goto b
d:
	g = l1 + 16
	h = 8590500
	q = 6
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if r == s {
		goto j
	}
	u = r - s
k:
	if u != 0 {
		goto a
	}
	x = 13701736
	goto c
e:
	d = l1 + 16
	e = 8444405
	k = 7
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if l == n {
		goto m
	}
	p = l - n
n:
	if p != 0 {
		goto a
	}
	x = 13701732
	goto c
m:
	f = 1
	o = k - f
	if o != 0 {
		d = d + f
		e = e + f
		k = o
		goto l
	}
	p = 0
	goto n
j:
	i = 1
	t = q - i
	if t != 0 {
		g = g + i
		h = h + i
		q = t
		goto i
	}
	u = 0
	goto k
f:
	w = 2
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn12167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, l, i, b, n, g, j, e, o, k, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if h == c {
		f = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(h != 123) | base.B2i32(l != 36)
	if i != 0 {
		goto b
	}
	b = d + 1
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = (n - 48) & 255
	if 9 < uint32(g) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((j-48)&255) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g*10 + j - 48
	e = b + 3
e:
	if i != 0 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 125 {
		f = c
		goto a
	}
	k = e + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = 1
a:
	return f
b:
	b = d
	goto c
d:
	e = b + 2
	goto e
f:
	k = e
	goto g
}
func Fn12190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, k, e, g, l, n, h, o, p, q, r, f int32
	i = *(*int32)(unsafe.Add(b, _consts[124]))
	j = *(*int32)(unsafe.Add(b, _consts[125]))
	c = j
	d = i * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	Fn12092(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[126])) = 0
	m.StepsLeft = a - 1
	Fn4682(m, 13702328)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, 13702344)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, _consts[127])) = f
	*(*int32)(unsafe.Add(b, _consts[128])) = f
	m.StepsLeft = a
	return f
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	Fn12191(m, g, l+1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
b:
	h = 24
	c = c + h
	d = d - h
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn12202(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	if b == 16 {
		goto a
	}
	if b < 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	h = q - 8
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = h
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = uint16(f)
	h = f
	goto c
}
func Fn12244(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, d, s, t, e int32
	var u, f int32
	g = *(*int32)(unsafe.Add(b, _consts[132]))
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if h != 1 {
		f = 0
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[134])))
	if i != 7 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a - 1
	c = Fn4536(m, o, 8817823, 20)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p != 6 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r + 16
	m.StepsLeft = a - 1
	s = Fn18593(m, d, 8546075)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	t = Fn18593(m, d, 8648940)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto a
	}
	e = 15
i:
	*(*int32)(unsafe.Add(b, _consts[132])) = e
a:
	u = *(*int32)(unsafe.Add(b, _consts[132]))
	f = u
c:
	m.StepsLeft = a
	return f
d:
	j = *(*int32)(unsafe.Add(b, _consts[5]))
	k = *(*int32)(unsafe.Add(b, uint32(j)+292))
	m.StepsLeft = a - 1
	l = Fn4805(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4700(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto g
h:
	e = 31
	goto i
}
func Fn12337(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = *(*int32)(unsafe.Add(b, _consts[5]))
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
	l = 8682460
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
	Fn4505(m, 0, 8789533, c)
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
	Fn4453(m, l0, l1, l2)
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
func Fn12383(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, f, o, g, h, p, q, i, r, d, s, t int32
	var j, u, v, w, x int32
	_ = w
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = e - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+92))
	m.StepsLeft = b - 1
	w = Fn4572(m, f, v, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(e-8)))
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	i = Fn12307(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	d = i
	goto d
e:
	j = 6
	goto f
}
func Fn12385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, c, u, k, l, g, h, n, o, v, w, p, e, q int32
	var f, r, x, s, y, t, z, A, B, C int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i == 8 {
		goto b
	}
	t = i
c:
	switch t&255 - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn697(m, l0, l3, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	m.StepsLeft = a
	return B - 1
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return -1
f:
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = A
	m.StepsLeft = a
	return 0
e:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)+16))
	c = *(*int32)(unsafe.Add(b, _consts[136]))
	if d != c {
		goto h
	}
	s = j
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return 0
j:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	t = y
	goto c
h:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if u&1 != 0 {
		goto k
	}
	p = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = base.B2i32(e == c)
	if e == c {
		f = q
		goto a
	}
	if e != 0 {
		p = e
		goto l
	}
	f = q
a:
	r = f
m:
	if r == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = x
	goto i
k:
	k = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if k == 0 {
		goto n
	}
	l = k + 1
	g = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l - 1
	n = 0
	o = base.B2i32(h != n)
	if h == n {
		f = o
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != c {
		l = h
		g = g + 4
		goto o
	}
	f = o
	goto a
n:
	r = 0
	goto m
g:
	m.StepsLeft = a
	return 0
}
func Fn12389(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	j = 0
	m.StepsLeft = a - 1
	Fn12388(m, f, l1, 743, j, j)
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
	Fn672(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn673(m, 1, c, c, c, c)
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
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((p|32-97)&255) < 26 {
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
func Fn12467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, S, T, H, h, U, s, i, V, W, t, j, X, Y, k int32
	var u, I, d, e, v, Z, J, l, w, aa, ab, n, x, ac, ad, f int32
	var y, z, K, ae, af, A, B, L, ag, ah, C, ai, D, g, E, aj int32
	var N, o, F, ak, al, p, G, am, an, q, ao, O, P, ap, r, aq int32
	var ar, Q int32
	_ = ai
	R = m.G0
	c = R - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn12468(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto l
	}
	if l2 < 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(T) <= uint32(l2) {
		goto e
	}
	H = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if U&4 != 0 {
		goto m
	}
	t = 8
	j = H
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		k = h
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+t))))
	if Y != 0 {
		goto o
	}
	t = t + 24
	j = j + 1
	goto n
l:
	m.StepsLeft = a
	return
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto f
p:
	u = l2
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < u {
		goto r
	}
	ai = 0
	D = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if uint32(g) < uint32(D) {
		goto s
	}
	E = g
t:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	N = aj & 4
	if N != 0 {
		goto u
	}
	p = g
	G = g*24 + 8
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == E {
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+G))))
	if an != 0 {
		q = p
		goto g
	}
	p = p + 1
	G = G + 24
	goto v
a:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = k
	goto p
m:
	s = 8
	i = H
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		k = h
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+s))))
	if W == 0 {
		s = s + 16
		i = i + 1
		goto w
	}
	k = i
	goto a
o:
	k = j
	goto a
r:
	I = c + 12
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(e) < uint32(d) {
		goto x
	}
	v = e
y:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	J = Z & 4
	if J != 0 {
		goto z
	}
	n = e
	x = e*24 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == v {
		goto c
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+x))))
	if ad != 0 {
		f = n
		goto h
	}
	n = n + 1
	x = x + 24
	goto A
i:
	u = u - 1
	goto q
x:
	v = d
	goto y
c:
	goto i
h:
	if uint32(d) <= uint32(f) {
		goto c
	}
	if J != 0 {
		goto B
	}
	A = f
	B = f*24 + 32
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == d-1 {
		goto j
	}
	L = A + 1
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag+B))))
	if ah == 0 {
		A = L
		B = B + 24
		goto C
	}
	C = L
k:
	*(*int32)(unsafe.Add(b, uint32(I))) = C
	goto i
z:
	l = e
	w = e<<4 | 8
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == v {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa+w))))
	if ab != 0 {
		f = l
		goto h
	}
	l = l + 1
	w = w + 16
	goto D
j:
	C = d
	goto k
B:
	y = f
	z = f<<4 + 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == d-1 {
		goto j
	}
	K = y + 1
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+z))))
	if af == 0 {
		y = K
		z = z + 16
		goto E
	}
	C = K
	goto k
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(r)+4)))
	if aq&64 != 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(r))) = ar + 1
	Q = 262
G:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = Q
	goto f
s:
	E = D
	goto t
b:
	goto d
g:
	if uint32(D) <= uint32(q) {
		goto b
	}
	if N != 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	O = ao + q*24
	P = *(*int32)(unsafe.Add(b, uint32(O)+20))
	if P != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(b, uint32(O)+16))
	*(*int32)(unsafe.Add(b, 0)) = ap
J:
	goto d
u:
	o = g
	F = g<<4 | 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == E {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+F))))
	if al != 0 {
		q = o
		goto g
	}
	o = o + 1
	F = F + 16
	goto K
H:
	*(*int32)(unsafe.Add(b, 0)) = q
	goto J
I:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = P
	goto d
F:
	Q = 6
	goto G
}
func Fn12475(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, j, k, q, r, s, f, t, g, h, u int32
	var i, v, l, w, x int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if o&8 != 0 {
		goto c
	}
	j = l0 + 48
	if d != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = a - 1
	q = Fn12476(m, k, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = s - 72
	m.StepsLeft = a - 1
	Fn12468(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	h = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	v = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if v&64 != 0 {
		goto h
	}
	l = 262
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	w = Fn4571(m, f, i, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = g - 1
	h = h + 16
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn673(m, 10, d, e, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	k = j
	goto e
g:
	m.StepsLeft = a - 1
	Fn12477(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	l = 6
	goto i
}
func Fn12482(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn18585(m, d+p)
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
	Fn673(m, f, g, 0, h, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	Fn4505(m, x, 8482527, 0)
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
	Fn672(m, k, k)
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
	n = Fn690(m, c, l)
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
func Fn12504(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, v, d, w, o, g, x, p, q, y, r, c, e, z int32
	var A, h, B, s, i, t, j, k, C, u int32
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == f {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		d = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	d = v
b:
	if d == 0 {
		u = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch w - 9 {
	case 0, 4:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	r = y
g:
	c = r
	e = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		u = e
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn12505(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	h = z + e
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B == 1 {
		goto h
	}
i:
	i = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if t != 0 {
		c = t
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if d == j {
		goto k
	}
	if j != 0 {
		i = j
		goto j
	}
	k = 0
	m.StepsLeft = a - 1
	Fn4505(m, k, 8902563, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	c = k
	e = h
	goto a
c:
	m.StepsLeft = a
	return u
f:
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto e
	}
	g = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if x == 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if p != 0 {
		g = p
		goto l
	}
e:
	q = 0
n:
	r = q
	goto g
m:
	q = g
	goto n
d:
	m.StepsLeft = a
	return 0
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s != 0 {
		c = s
		e = h
		goto a
	}
	goto i
k:
	c = 0
	e = h
	goto a
}
func Fn12536(m *base.Module, l0 int32) int32 {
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
func Fn12547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, d, q, e, c, f, r, g, s, t, u, h int32
	var v, i, w, x, j, y, z int32
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = base.I32_rem_u_s(l, o)
	d = p << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d+q)))
	if e != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn12548(m, l0, x, l2, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, uint32(z+d))) = j
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 17 <= uint32(f) {
		goto f
	}
	g = c
g:
	if l3 != f {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, g, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
c:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	i = Fn12548(m, l0, v, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	m.StepsLeft = a
	return i
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	g = r
	goto g
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		c = h
		goto e
	}
	goto c
	goto c
}
func Fn12556(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, e, j, k, l, n, d, f, g int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	j = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	goto h
}
func Fn12677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 11064062
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8190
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
	j = Fn12633(m, l0, l1, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8191
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b
	return 0
}
func Fn12812(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, g, h, d, e, p, q, a, i, j, k, l, n, o int32
	f = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(c, uint32(g)+8))
	d = f
	e = f
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == h {
			break
		}
		p = *(*int32)(unsafe.Add(c, uint32(g)))
		q = *(*int32)(unsafe.Add(c, uint32(p+e)))
		a = *(*int32)(unsafe.Add(c, uint32(q)+4))
		i = a - 142
		if int32(1)<<(uint(i)%32)&61451 != 0 {
			j = base.B2i32(uint32(i) <= 15)
		} else {
			j = 0
		}
		if j != 0 {
			break
		}
		k = a - 179
		if int32(1)<<(uint(k)%32)&1251 != 0 {
			l = base.B2i32(uint32(k) <= 10)
		} else {
			l = 0
		}
		if l != 0 {
			break
		}
		n = a - 31
		if int32(1)<<(uint(n)%32)&4202497 != 0 {
			o = base.B2i32(uint32(n) <= 22)
		} else {
			o = 0
		}
		if base.B2i32(a == 101)|base.B2i32(a == 113)|o != 0 {
			break
		}
		d = d + 1
		e = e + 4
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(d) < uint32(h))
}
func Fn12816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, d, j, e, c, f, u, v, k, w, g, h, i, l, n int32
	var o, x, p, y, z, q, A, B, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(b, uint32(s)+96))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != 37 {
		goto d
	}
	j = 0
e:
	if 36 < uint32(d) {
		goto f
	}
	e = d*40 + 11037744
g:
	c = -696
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	u = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[139])))
	if f != u {
		goto b
	}
	if 17 <= uint32(f) {
		goto i
	}
	k = e
j:
	w = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[140])))
	g = k
	h = w
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	l = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(i == l)|base.B2i32(i != n) == l {
		goto l
	}
	if base.B2i32(i == n) == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[141])))
	m.StepsLeft = a - 1
	p = Fn12552(m, t, x, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if p != 0 {
		goto m
	}
	q = 1
n:
	if q != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	A = Fn12802(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	r = A
p:
	m.StepsLeft = a
	return r
d:
	j = d
	goto e
f:
	e = j
	goto g
a:
	q = 0
	goto n
m:
	z = *(*int32)(unsafe.Add(b, uint32(p)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = z
	goto a
b:
	c = c + 12
	goto h
i:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	k = v
	goto j
l:
	o = 1
	g = g + o
	h = h + o
	goto k
c:
	m.StepsLeft = a
	return 0
o:
	r = 1
	goto p
}
func Fn12854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, f, o, g, p, q, r, s, t int32
	var d, u, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(e)+20))
		if k == 0 {
			m.StepsLeft = b
			return 0
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = l
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b
		return n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8270
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
		g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
		p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		m.StepsLeft = b
		return p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	d = Fn12847(m, l0, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b
	return d
}
func Fn12921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, f, n, h, o, i, j, p, c, q, r, k, e, l, s int32
	var t, u, v, w, x, y, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto b
	}
	j = f&133955584 + 262144 | f&-133955585
c:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn12927(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn12884(m, l1, c+8, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
b:
	if f&133955584 != 0 {
		goto d
	}
	h = 262144
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o != 1 {
		goto h
	}
	i = f | h
i:
	j = i
	goto c
h:
	i = h
	goto i
a:
	m.StepsLeft = b
	return 0
e:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = c
	goto k
}
func Fn12946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, e, f, l, n, g, b, h, o, d, i int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(e+52) {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8327
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8328
	i = h
c:
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c - 1
	f = Fn12953(m, l0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	if f != 0 {
		i = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = n
	goto b
d:
	m.StepsLeft = c
	return 0
}
func Fn12997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, i, e, n, f, o, g, c, h, p int32
	j = l4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = k + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) <= uint32(d) {
		goto b
	}
	c = d
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	h = c
d:
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	h = 0
	goto d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = d - i
	n = base.I32_div_s(e, int32(12))
	if 4294966271 < uint32(n) {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn2358(m, i, e+12288)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	g = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + 12288
	c = g
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	goto f
}
func Fn13015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn5507(m, e, l2)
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
	c = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5014(m, c&-8+24)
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
	q = *(*int32)(unsafe.Add(b, _consts[57]))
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
	Fn12438(m, 11, 1)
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, i, f, c)
	goto f
}
func Fn13019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, k, l, n, o, c, e, p, h, i, q, r, d, s, t int32
	var f, u int32
	_ = l
	g = l0 - -64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j == 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	l = Fn719(m, g, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = o - 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q + h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	m.StepsLeft = b - 1
	Fn4539(m, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12462(m, c, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn13032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, n, o, p, g, q, r, h, s int32
	var t, u, v int32
	_ = u
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	k = Fn710(m, j, 8515951, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	h = Fn13025(m, e, g, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	u = Fn13031(m, g, h, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, d, j, k, z, A, f, l, B, C, g, n int32
	var D, E, o, p, q, F, e, h, i, G, H, I, J, r, s, t int32
	var u, K, L, N, O, P int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	x = Fn710(m, w, 8796324, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 11 {
		goto f
	}
	f = j
g:
	if f == 10 {
		goto h
	}
	g = f
i:
	if g == 9 {
		goto j
	}
	o = g
k:
	p = -1
	if o != 8 {
		h = p
		goto d
	}
	q = 8
	m.StepsLeft = b - 1
	F = Fn4731(m, d+16, q, 8713044, q)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		h = p
		goto d
	}
	e = 4
c:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = e
	h = 0
d:
	if h != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn13076(m, l0, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = 11
	m.StepsLeft = b - 1
	z = Fn4731(m, d+16, k, 8577885, k)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = 1
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = A
	goto g
h:
	l = 10
	m.StepsLeft = b - 1
	B = Fn4731(m, d+16, l, 8577874, l)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		e = 2
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = C
	goto i
j:
	n = 9
	m.StepsLeft = b - 1
	D = Fn4731(m, d+16, n, 8713341, n)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		e = 3
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = E
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if G == 0 {
		goto m
	}
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(i-r)))
	if s != 0 {
		goto n
	}
e:
	u = 11210920
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto o
	}
	goto e
	goto e
}
func Fn13116(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, k, l, g, n, h, o, p, q, r, s, t int32
	var u int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto f
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = i << 2
	if f != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
h:
	base.MemoryFill(m, e, int32(0), f)
	goto i
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = n << 2
	if h != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
}
func Fn13154(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn5493(m, l, c)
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
	Fn12438(m, 11, 1)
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
	d = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5014(m, d&-8+24)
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
	q = *(*int32)(unsafe.Add(b, _consts[57]))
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
func Fn13157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, n, c, o, e, p, h, q, i, r, f, j, k, l, s int32
	var t, u, v, w, x, y int32
	_ = w
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	c = n
b:
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+8))
	h = p + 1
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = h
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q == 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(i)+12))
	f = i + 16
	j = r
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = 0
	if base.B2i32(11 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&2054 == l) == l {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5494(m, c, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
f:
	f = 8993003
	j = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn13536(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	u = Fn5456(m, t, f, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5468(m, c, u)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13180(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, C, s, D, t, d, c, E, F, e, G, u, v, i, j int32
	var w, x, H, I, y, f, z, g, A, J, k, B, K, l, n, o int32
	var p, q, L, N int32
	h = 0
	r = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != r {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[143]))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	k = c
g:
	B = 1
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = B
	n = 3
	o = d
	p = K + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn673(m, n, l, p, q, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn13181(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = a
	return
e:
	s = 1
	m.StepsLeft = a - 1
	Fn672(m, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		l = t
		n = r
		o = h
		p = h
		q = t
		goto c
	}
d:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(F)+16))
	if e == c {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if G&1 != 0 {
		goto i
	}
	y = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(f == c)
	if f == c {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto j
	}
	g = z
b:
	A = g
k:
	if A != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[143]))
	k = J
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if u == 0 {
		goto l
	}
	v = u + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		g = x
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+288))
	I = *(*int32)(unsafe.Add(b, uint32(H+i)))
	if I != c {
		v = j
		i = i + 4
		goto m
	}
	g = x
	goto b
l:
	A = 0
	goto k
h:
	l = B
	n = 9
	o = d
	p = h
	q = 18
	goto c
}
func Fn13258(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn710(m, i, 8515951, c+16)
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
	g = Fn5458(m, p, q)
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
	Fn13476(m, g, l1, e)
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
	Fn4505(m, 0, 8793108, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13290(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn710(m, i, 8596240, c+16)
	a = m.M
	b = m.StepsLeft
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
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn13291(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto d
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
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
}
func Fn13293(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn710(m, i, 8596240, c+16)
	a = m.M
	b = m.StepsLeft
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
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn13291(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn12438(m, 13, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, e, k, l, n, c, o, f, p, q, r, s int32
	var t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4422(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v
c:
	h = 13690504
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[145])) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	if e == k {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	o = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = o + 16
	f = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (p - f) >> 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4678(m, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[145]))
		c = n
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn4420(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn13373(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, l, e, f, n, o, p, q int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	m.StepsLeft = c - 1
	i = Fn710(m, h, 8799480, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if n != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn12493(m, d, o, p, l1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn13482(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _, _ = j, y, A
	m.StepsLeft = a - 1
	Fn4395(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 - 16
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch g - 9 {
	case 0, 4:
		goto d
	default:
	case 3:
		goto e
	}
	m.StepsLeft = a - 1
	Fn6223(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	y = Fn6193(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6194(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	h = Fn6193(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6194(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+52))
	q = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+56))
	t = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, e, h, i, j int32
	var d int64
	_ = i
	f = m.G0
	a = f - 256
	m.G0 = a
	base.MemoryFill(m, a+32, int32(0), int32(224))
	m.StepsLeft = c - 1
	Fn13546(m, l0, l1)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+62)) = uint8(e)
	h = 257
	*(*uint16)(unsafe.Add(b, uint32(a)+38)) = uint16(h)
	*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(e)
	*(*uint8)(unsafe.Add(b, uint32(a)+34)) = uint8(e)
	d = 72340172838076673
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	if l1&32 != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	i = Fn13547(m, l0, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 256
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
b:
	base.MemoryFill(m, a+127, int32(1), int32(129))
	goto c
}
func Fn13554(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, d, n, g, h, i, o, p, e, c, j, q, k, r, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	d = Fn5014(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = 16
	i = d + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = g
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(p) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e+(f+h)))))
	q = *(*int32)(unsafe.Add(a, uint32(l1+j<<2)))
	if q != 0 {
		goto d
	}
	k = c
e:
	e = e + 1
	c = k
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	k = c + 1
	goto e
}
func Fn13568(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, p, d, j, F, q, c, r, G, H, I, J, s, t, u, K int32
	var e, k, L, v, w, x, y, l, z, n, f, g, h, A, N, B int32
	var C, D, O, E, o int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = l0 + 16
	d = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = d - p
	F = base.B2i32(uint32(i) <= uint32(j))
	if uint32(i) <= uint32(j) {
		goto a
	}
	q = 1
	c = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	r = 255
	if base.B2i32(uint32((c-48)&r) < 10)|base.B2i32(uint32((c|32-97)&r) < 26) != 0 {
		o = q
		goto c
	}
	G = 8853482
	H = int32(*(*uint8)(unsafe.Add(b, _consts[147])))
	if H == c&255 {
		goto e
	}
	I = 8853483
	J = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
	if J == c&255 {
		f = I
		g = 16
		goto b
	}
	s = 15
	t = 8853484
	u = c & 255
	K = int32(*(*uint8)(unsafe.Add(b, _consts[149])))
	if base.B2i32(u == K)|0 == 0 {
		goto f
	}
	z = t
	n = s
g:
	if n == 0 {
		goto h
	}
	f = z
	g = n
b:
	h = f
	A = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if c&255 == N {
		goto j
	}
	B = 1
	C = A - B
	if C != 0 {
		h = h + B
		A = C
		goto i
	}
h:
	D = 0
k:
	if D != 0 {
		o = q
		goto c
	}
	if base.B2i32(c != 37)|base.B2i32(uint32(i-3) < uint32(j)) != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 9 < uint32((O-48)&255) {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 6) == 0 {
		goto a
	}
	o = 3
c:
	d = d + o
	goto d
l:
	m.StepsLeft = a
	return F
a:
	goto l
e:
	f = G
	g = 17
	goto b
f:
	e = t
	k = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	v = L ^ u*16843009
	w = -2139062144
	if (16843008-v|v)&w != w {
		f = e
		g = k
		goto b
	}
	x = 4
	y = e + x
	l = k - x
	if 3 < uint32(l) {
		e = y
		k = l
		goto m
	}
	z = y
	n = l
	goto g
j:
	D = h
	goto k
}
func Fn13674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, y, g, h, i, c, z, j, k, F, G, H, I, J, K, L int32
	var N, l, A, n, o, p, d, B, q, r, O, s, C, t, u, v int32
	var e, D, w, x, P, E int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if base.B2i32(f == 0)|base.B2i32(f != y) != 0 {
		j = f
		k = y
		goto a
	}
	g = l1 + 1
	h = 8474629
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c == 0 {
		j = c
		k = i
		goto a
	}
	z = 1
	if c == i {
		g = g + z
		h = h + z
		goto e
	}
	j = c
	k = i
a:
	if j-k == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if base.B2i32(l == 0)|base.B2i32(l != A) != 0 {
		q = l
		r = A
		goto b
	}
	n = l1 + 1
	o = 8668509
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d == 0 {
		q = d
		r = p
		goto b
	}
	B = 1
	if d == p {
		n = n + B
		o = o + B
		goto g
	}
	q = d
	r = p
b:
	if q-r == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if base.B2i32(s == 0)|base.B2i32(s != C) != 0 {
		w = s
		x = C
		goto c
	}
	t = l1 + 1
	u = 8628440
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if e == 0 {
		w = e
		x = v
		goto c
	}
	D = 1
	if e == v {
		t = t + D
		u = u + D
		goto i
	}
	w = e
	x = v
c:
	if w-x != 0 {
		E = 12
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(P)
d:
	E = 0
j:
	m.StepsLeft = b
	return E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = N
	goto d
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	goto d
}
func Fn13676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, d, h, t, c, i, j, u, v, w, k, l, n, o, p int32
	var q, r, e, f int32
	g = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	h = 85
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(c+1) {
		e = h
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	l = c
	n = k + c
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	p = 8
	q = l
	r = o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + 2
	e = 0
	f = r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return f & 65535
c:
	q = c
	r = 0
	goto e
b:
	j = d + 14
	m.StepsLeft = b - 1
	u = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, j, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	if u != 2 {
		e = h
		f = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = w
	n = j
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn13695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, e, i, r, c, j, k, s, t, u, l, n, d, v, w int32
	var x, o, p, f, g int32
	h = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	i = 85
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(c+2) {
		f = i
		g = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto c
	}
	n = c
	d = l + c
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = n
	p = v | (w<<8 | x<<16)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 3
	f = 0
	g = p
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.G0 = e + 16
	m.StepsLeft = b
	return g
c:
	o = c
	p = 0
	goto e
b:
	k = e + 13
	m.StepsLeft = b - 1
	s = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, k, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 3 {
		f = i
		g = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = u
	d = k
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn13751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o int64
	var e, b, f, p, q, g, h, i, j, k, r, c, d, l int32
	_ = r
	*(*int32)(unsafe.Add(a, uint32(l0)+2756)) = l1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+564))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = b & -3
	if f != 1 {
		goto a
	}
b:
	g = e | 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = g
	h = 2
	i = base.B2i32(b&-2 == h)
	j = i | h
	if b == 4 {
		goto d
	}
	k = i
e:
	r = base.B2i32(b == 2)
	if b == 2 {
		goto f
	}
	c = k
g:
	if f == 1 {
		goto h
	}
	d = c | 4
i:
	if b == 2 {
		goto j
	}
	l = d
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+2752)) = l
	return 0
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if q&1 == 0 {
		g = e
		goto c
	}
	goto b
d:
	k = j
	goto e
f:
	c = j
	goto g
h:
	d = c
	goto i
j:
	l = d | 8
	goto k
}
func Fn13825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, h, n, i, j, d, o, k, g, p, q, r, s, t int32
	var e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if h != 0 {
		goto c
	}
	j = c + 12
	m.StepsLeft = b - 1
	d = Fn13602(m, f, 96, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	g = 0
	m.StepsLeft = b - 1
	p = Fn13607(m, f, 4, g, l1, g, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn13604(m, f, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n != l1 {
		goto d
	}
	i = 0
e:
	e = i
	goto b
d:
	i = 8
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn13831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, f, c, s, t, d, g, h, i, j, u, v int32
	var w, k, l, n, x, y int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if e == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if p == 0 {
		goto b
	}
	c = e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g != 0 {
		goto e
	}
	k = l1
	l = 0
f:
	m.StepsLeft = b - 1
	n = Fn13787(m, l0, d, l, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if n == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	q = Fn13786(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
		c = f
		goto c
	}
g:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b
	return t
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l1) < uint32(h) {
		goto h
	}
	i = h - 1
i:
	j = i << 2
	u = *(*int32)(unsafe.Add(a, uint32(g+j)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v+j)))
	k = u
	l = w
	goto f
h:
	i = l1
	goto i
}
func Fn13832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, f, c, s, t, d, g, h, i, j, u, v int32
	var w, k, l, n, x, y int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if e == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if p == 0 {
		goto b
	}
	c = e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g != 0 {
		goto e
	}
	k = l1
	l = 0
f:
	m.StepsLeft = b - 1
	n = Fn13787(m, l0, d, l, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if n == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	q = Fn13786(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
		*(*int32)(unsafe.Add(a, uint32(f)+48)) = q
		c = f
		goto c
	}
g:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b
	return t
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l1) < uint32(h) {
		goto h
	}
	i = h - 1
i:
	j = i << 2
	u = *(*int32)(unsafe.Add(a, uint32(g+j)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v+j)))
	k = u
	l = w
	goto f
h:
	i = l1
	goto i
}
func Fn13848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, s, t, f, c, u, d, g int32
	var v, h, i, w, j, k, l, n, x, o, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = int64(*(*int32)(unsafe.Add(a, uint32(q+l1<<2))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if e == 0 {
		h = int64(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
		if h == 0 {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			d = r
		} else {
			i = int64(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
			if i == 0 {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+216))
				d = s
			} else {
				w = int64(*(*int32)(unsafe.Add(a, uint32(l0)+212)))
				j = w * i
				k = 63
				l = -8192
				n = 14
				x = int64(*(*int32)(unsafe.Add(a, uint32(l0)+216)))
				o = x * h
				t = m.G0
				f = 16
				c = t - f
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(o+o>>(uint(k)%64)-l) >> (uint(n) % 64)))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(j+j>>(uint(k)%64)-l) >> (uint(n) % 64)))
				m.StepsLeft = b - 1
				u = Fn13699(m, c+8)
				a = m.M
				b = m.StepsLeft
				m.G0 = c + f
				d = u
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
		g = d
	} else {
		g = e
	}
	p = base.I64_extend_i32_s(g) * v
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(p+p>>63+32768) >> 16))
}
func Fn13868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, j, x, k, l, y, n, z, A, o, p, B, q, C, D int32
	var e, f, g, r, s, t, h, u, i, E, v, c int32
	_ = z
	w = m.G0
	d = w - 16
	m.G0 = d
	m.StepsLeft = a - 1
	j = Fn13677(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
	k = d + 12
	m.StepsLeft = a - 1
	l = Fn13676(m, l0, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n != 0 {
		c = n
		goto b
	}
	if uint32((l+32767)&65535) < 2 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	p = Fn13677(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto b
	}
f:
	m.StepsLeft = a - 1
	q = Fn13685(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	e = 0
	if l2 == e {
		i = e
		goto c
	}
	f = D
	g = l1
	r = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s == t {
		goto h
	}
	i = s - t
c:
	m.StepsLeft = a - 1
	Fn13687(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	v = 0
j:
	c = v
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	z = Fn13696(m, l0, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o != 0 {
		c = o
		goto b
	}
	if l == 32769 {
		goto f
	}
	goto e
h:
	h = 1
	u = r - h
	if u != 0 {
		f = f + h
		g = g + h
		r = u
		goto g
	}
	i = e
	goto c
i:
	v = 2
	goto j
}
func Fn13879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var l, g, n, o, d, p, h, e, q, r, b, s, t, f, u, v int32
	var w, i, j, k int32
	_ = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if n == 0 {
		k = l
		goto a
	}
	o = 16
	d = l1<<(uint(o)%32) | l2
	p = *(*int32)(unsafe.Add(a, uint32(g)+36))
	h = p + n<<4 - o
	e = p
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = 4
	r = base.I32_div_s((h-e)>>(uint(q)%32), int32(2))
	b = e + r<<(uint(q)%32)
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = s<<16 | t
	if d == f {
		goto e
	}
	w = base.B2i32(uint32(f) < uint32(d))
	if uint32(f) < uint32(d) {
		goto f
	}
	i = e
g:
	if uint32(f) < uint32(d) {
		goto h
	}
	j = b - 16
i:
	if uint32(i) <= uint32(j) {
		h = j
		e = i
		goto d
	}
	k = l
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k
	goto c
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = v
	goto a
f:
	i = b + 16
	goto g
h:
	j = h
	goto i
}
func Fn13927(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, h, l, i, j, n, o, f, g, p, q, r, s, t int32
	var u, v, d int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == e {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+28))
	i = l0 + 36
	m.StepsLeft = c - 1
	j = Fn13938(m, i, l1, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j != 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	g = Fn13649(m, l, f+1, b+4)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn13686(m, u, b+12)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = g
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
c:
	if f != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(s)
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, g, r, f)
	goto f
}
func Fn14043(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, f, l, n, o, g, p, q, r, e, h, i, s, t int32
	var u, v, w, x, j, y int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+504))
	l = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn13630(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e
	h = e
	i = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+156))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn13605(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	w = *(*int32)(unsafe.Add(a, uint32(v)+156))
	m.StepsLeft = b - 1
	Fn13604(m, l, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = y
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+84))
	e = o
	goto d
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	h = q
	i = g
	goto e
}
func Fn14089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, g, i, j, e, k, l, n, d, o, p, q, r, s, t int32
	var u, v, w, f int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if uint32(l1) <= 255 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn13697(m, l0, 11270832, c+11)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	d = 128
	o = n - d
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	q = p - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	s = r - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	u = t - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	w = v - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(w)
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	if l1&4 != 0 {
		goto d
	}
	g = 11270800
e:
	m.StepsLeft = b - 1
	i = Fn13697(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = i
	goto b
d:
	g = 11270768
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn14108(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, i, p, j, e, q, k, f, g, r, l, h, n, s, c, o int32
	d = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = base.B2i32(i == 45)
	j = l0 + p
	e = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e&248)>>3))+uint32(_consts[153]))))
	if int32(uint32(q)>>(uint(e&7)%32))&1 == d {
		c = d
		goto a
	}
	k = e
	f = j + 1
	g = d
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3274 < base.I32_extend16_s(g) {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[154]))))
	l = r + g*10
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	n = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h&248)>>3))+uint32(_consts[153]))))
	if int32(uint32(s)>>(uint(h&7)%32))&n != 0 {
		k = h
		f = f + n
		g = l
		goto b
	}
	c = l
a:
	if i == 45 {
		goto d
	}
	o = c
e:
	m.StepsLeft = b
	return base.I32_extend16_s(o)
c:
	c = 32767
	goto a
d:
	o = 0 - c
	goto e
}
func Fn14116(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, f, d, g, p, q, h, i, e, j, r, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn13607(m, n, 1, o, f, d, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		if base.B2i32(d == 0)|base.B2i32(g == d) != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if h <= 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				e = i
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					j = *(*int32)(unsafe.Add(a, uint32(e)))
					if j != 0 {
						r = *(*int32)(unsafe.Add(a, uint32(l0)))
						*(*int32)(unsafe.Add(a, uint32(e))) = r + (j - d)
					} else {
					}
					k = e + 4
					if uint32(k) < uint32(i+h<<2) {
						e = k
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn14121(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	d := m.M
	var e, b, j, c, i, k, f, g, h int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	if uint32(l1) <= uint32(e) {
		h = e
		goto b
	}
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	switch j {
	case 0, 9, 10, 12, 13, 32:
		f = b
		goto a
	default:
		h = b
	case 37:
		goto d
	}
b:
	*(*int32)(unsafe.Add(d, uint32(l0))) = h
	m.StepsLeft = a
	return
e:
	h = g
	goto b
a:
	g = f + 1
	if uint32(g) < uint32(l1) {
		b = g
		goto c
	}
	goto e
d:
	c = b + 1
	i = 37
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch i - 10 {
	case 0, 3:
		goto g
	default:
	}
	if l1 != c {
		goto h
	}
	f = l1
	goto a
g:
	f = c - 1
	goto a
h:
	k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	c = c + 1
	i = k
	goto f
}
func Fn14160(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var i, d, g, h, e, f, j, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < i {
		goto b
	}
	d = 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= uint32(g) {
		b = d
		goto a
	}
	e = g
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch j - 9 {
	case 0, 23:
		goto d
	case 1, 4:
		goto e
	default:
	case 17:
		b = d
		goto a
	case 50:
		goto f
	}
b:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto b
f:
	b = 1
	goto a
e:
	b = 2
	goto a
d:
	if f != h {
		e = f
		goto c
	}
	b = d
	goto a
}
func Fn14161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, r, f, k, l, g, h, s, c, t, n, o, u, d, p, q int32
	var v, e, i int32
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j < r {
		goto d
	}
	f = 3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) <= uint32(k) {
		c = f
		goto a
	}
	g = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch s - 9 {
	case 0, 23:
		goto g
	case 1, 4:
		goto h
	default:
	case 17:
		c = f
		goto a
	case 50:
		goto i
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < t {
		i = j
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 3
	if uint32(u) <= uint32(d) {
		e = p
		goto b
	}
	q = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch v - 9 {
	case 0, 23:
		i = o
		goto c
	case 1, 4:
		goto e
	default:
		d = q
		goto j
	case 17:
		e = p
		goto b
	case 50:
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto d
i:
	c = 1
	goto a
h:
	c = 2
	goto a
g:
	if h != l {
		g = h
		goto f
	}
	c = f
	goto a
c:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	i = o
	goto c
k:
	e = 1
	goto b
e:
	e = 2
	goto b
	goto e
}
func Fn14173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, q, c, r, y, z, A, f, B, s, C, g, h, d, D, E int32
	var i, t, u, j, k, l, e, v, n, o, w, p int32
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = x
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = q + 1
	if 255 < uint32(c) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(y+c<<1))))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	f = m.T0[A].(func(*base.Module, int32) int32)(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if s != 0 {
		goto g
	}
a:
	p = 0
h:
	if p == 0 {
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return p
e:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return r
f:
	m.StepsLeft = a
	return 0
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = 0
	h = C
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if D != E {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(i == 0)|base.B2i32(i != t) != 0 {
		n = i
		o = t
		goto c
	}
	u = 1
	j = d + u
	k = f + u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if e == 0 {
		n = e
		o = l
		goto c
	}
	v = 1
	if e == l {
		j = j + v
		k = k + v
		goto j
	}
	n = e
	o = l
c:
	if n-o == 0 {
		p = g
		goto h
	}
b:
	w = g + 1
	if s != w {
		g = w
		h = h + 4
		goto i
	}
	goto a
	goto a
}
func Fn14203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, e, g, q, r, s, t, h, u, v, i, w, x int32
	var j, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	i = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i != 0 {
		n = i
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = h
	k = x
d:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f + k
	n = l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
a:
	g = l1 << 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+428))
	r = *(*int32)(unsafe.Add(a, uint32(d)+432))
	s = *(*int32)(unsafe.Add(a, uint32(r+g)))
	j = g + q
	k = s
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn14266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, n, o, p, g, h, q, r, d, s, t, e, i, c int32
	var u, v, w, x, j int32
	f = l0 + 10
	k = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	if uint32(k) < uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	g = 8
	h = o | p<<(uint(g)%32)
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	d = q | r<<(uint(g)%32)
	if base.B2i32(uint32(l0+h) <= uint32(n))&base.B2i32(uint32(d<<1+10) <= uint32(h)) == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+172))
	e = 0
	if base.B2i32(t == e)|base.B2i32(d == e) == e {
		goto g
	}
h:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn13621(m, l1, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn13621(m, l1, 8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	i = d
	c = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+180))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(u) <= uint32(v|w<<8) {
		goto j
	}
b:
	j = i - 1
	if j != 0 {
		i = j
		c = c + 2
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	Fn13621(m, l1, 16)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, f, n, o, g, p, c, q, d, r, h, i, s, j, t int32
	var k int32
	e = l0 + 528
	l = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	f = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1668112752, l1, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	k = f
c:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
b:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	m.StepsLeft = a - 1
	g = Fn13684(m, l1, o, l0+524)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	c = l0 + 536
	q = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	d = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1145913680, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+536))
	m.StepsLeft = a - 1
	j = Fn13684(m, l1, s, l0+532)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	k = j
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = a
	return g
e:
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if d&255 != 142 {
		goto g
	}
	i = h
h:
	m.StepsLeft = a
	return i
g:
	i = d
	goto h
f:
	m.StepsLeft = a
	return 0
}
func Fn14414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, d, i, j, k, l, f, e, n, o, h, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l3 >> (uint(g) % 32)
	c = l2 >> (uint(g) % 32)
	if c < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d < c {
		goto c
	}
	if base.B2i32(b < 0)|base.B2i32(d < b) != 0 {
		f = d
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i+l1>>3-b*j))))
	if k<<(uint(l1&7)%32)&128 == 0 {
		f = d
		e = c
		goto a
	}
b:
	return
a:
	if f < e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = n + l1>>3 - e*o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = p | int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(q)
	goto b
c:
	if b < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = l
	e = b
	goto a
}
func Fn14462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, j, f, g, h, a, d, k, l, n, o, p, i int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[155])))
	if j == e {
		goto b
	}
	i = l2<<8 + l1<<16 + l3 + l4<<24
c:
	m.StepsLeft = c
	return i
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = 0
	if g < f {
		goto d
	}
	h = g
e:
	a = l0 + 6200
	d = e
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == h {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(a-3112)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a-6184)))
	if l != l1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a-5160)))
	if n != l2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a-4136)))
	if o != l3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)))
	if p == l4 {
		i = d
		goto c
	}
a:
	a = a + 4
	d = d + 1
	goto f
d:
	h = f
	goto e
g:
	m.StepsLeft = c
	return -1
}
func Fn14556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, v, L, N, d, j, O, P, Q, w, g, p, x, k int32
	var R, S, y, T, U, h, q, z, l, V, W, A, X, Y, i, B int32
	var n, Z, aa, C, ab, D, ac, f, r, ad, ae, e, s, E, t, F int32
	var G, u, o, af, H, ag, I, ah, ai, aj, ak, al, am int32
	J = m.G0
	c = J - 224
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	v = K & 32768
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if L&16 != 0 {
		goto f
	}
	if v != 0 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	Fn14552(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn14558(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn14555(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	if v == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if N == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto j
	}
	w = j
	g = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	p = int32(uint32(d) >> 16)
	x = p & 255
	if base.B2i32(uint32(x-123) < 4294967238)|base.B2i32(uint32(x-91) < 6) == 0 {
		goto l
	}
	k = c + g
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(S)
	y = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&y)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(U)
	h = g + 4
m:
	q = int32(uint32(d) >> 8)
	z = q & 255
	if base.B2i32(uint32(z-123) < 4294967238)|base.B2i32(uint32(z-91) < 6) == 0 {
		goto n
	}
	l = h + c
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(W)
	A = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q&A)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&A)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(Y)
	i = h + 4
o:
	B = d & 255
	if base.B2i32(uint32(B-123) < 4294967238)|base.B2i32(uint32(B-91) < 6) == 0 {
		goto p
	}
	n = i + c
	Z = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	aa = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aa)
	C = 15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d&C)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(ab)
	D = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(D)%32))&C)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ac)
	f = i + D
q:
	r = f + c
	if l1 == 0 {
		goto r
	}
	ae = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ae)
	e = -195
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if E == 0 {
		goto t
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if F == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if G == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(G)
	u = e + 3
	if u != 0 {
		e = u
		goto s
	}
	o = u + f + 197
c:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(af)
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if H == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if I != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn14555(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(Q)
	w = 91
	g = 4
	goto k
l:
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(p)
	h = g + 1
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(q)
	i = h + 1
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(d)
	f = i + 1
	goto q
r:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ad)
	goto w
t:
	o = e + f + 197
	goto c
v:
	o = e + f + 199
	goto c
u:
	o = e + f + 198
	goto c
a:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aj != 0 {
		goto h
	}
	goto d
	goto d
}
func Fn14642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, h, i, o, j, p, q, d, r, s, k, t, f int32
	var u, v, w, e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		goto d
	}
e:
	d = 0
	m.StepsLeft = b - 1
	r = Fn14607(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = d
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if 4 <= uint32(k) {
		goto f
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
	if v&128 != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 45455
	e = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	g = c + 15
	m.StepsLeft = b - 1
	Fn14600(m, l0, g, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto j
	}
	j = base.B2i32(h&2048 == 0)
k:
	if j == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	q = Fn2123(m, p, g, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
l:
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	j = base.B2i32(h&i != i)
	goto k
f:
	m.StepsLeft = b - 1
	Fn14562(m, l0, 8718554)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u | 2048
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if w != 0 {
		e = 3
		goto b
	}
	goto c
	goto c
}
func Fn14715(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, e, f, j, g, k, l, n, h, i, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(l1, base.F64_add(base.F64_convert_i32_s(f), float64(-2))) == b {
		c = b
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if base.F64_le(l1, base.F64_add(base.F64_convert_i32_s(f+j-1), float64(2))) == 0 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if base.F64_ge(l2, base.F64_add(base.F64_convert_i32_s(g), float64(-2))) == 0 {
				c = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if base.F64_le(l2, base.F64_add(base.F64_convert_i32_s(g+k-1), float64(2))) == 0 {
					c = b
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l0)))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					m.StepsLeft = d - 1
					h = Fn14713(m, l, l1, l2, n, e)
					a = m.M
					d = m.StepsLeft
					i = 2130706432
					if h&i == i {
						c = b
					} else {
						*(*int32)(unsafe.Add(a, uint32(l3))) = h
						c = 1
					}
				}
			}
		}
	}
	m.StepsLeft = d
	return c
}
func Fn14868(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, C, s, D, t, h, c, E, F, d, G, u, v, i, j int32
	var w, x, H, I, y, e, z, f, A, J, k, B, K, l, n, o int32
	var p, q, L int32
	g = 0
	r = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != r {
		goto d
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[157]))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 8 {
		goto e
	}
	k = c
f:
	B = 1
	if k == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = B
	n = 3
	o = h
	p = K + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn673(m, n, l, p, q, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	s = 1
	m.StepsLeft = a - 1
	Fn672(m, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		l = t
		n = r
		o = g
		p = g
		q = t
		goto c
	}
h:
	m.StepsLeft = a
	return
e:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(F)+16))
	if d == c {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if G&1 != 0 {
		goto i
	}
	y = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(e == c)
	if e == c {
		f = z
		goto b
	}
	if e != 0 {
		y = e
		goto j
	}
	f = z
b:
	A = f
k:
	if A != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[157]))
	k = J
	goto f
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if u == 0 {
		goto l
	}
	v = u + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		f = x
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+288))
	I = *(*int32)(unsafe.Add(b, uint32(H+i)))
	if I != c {
		v = j
		i = i + 4
		goto m
	}
	f = x
	goto b
l:
	A = 0
	goto k
g:
	l = B
	n = 9
	o = h
	p = g
	q = 18
	goto c
}
func Fn15140(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	k = Fn710(m, i, 8796787, c)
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
	Fn679(m, 1, 8419530, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15144(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, f int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn710(m, h, 8806630, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if s != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4505(m, f, 8616257, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	m.StepsLeft = b - 1
	Fn679(m, 1, 8419530, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15146(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, c, e, n, o, p, d, q, r, s, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	k = *(*int32)(unsafe.Add(b, _consts[159]))
	l = *(*int32)(unsafe.Add(b, _consts[160]))
	c = l
	e = k * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+44)))
	if p&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn737(m, l1, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 24
	c = c + f
	e = e - f
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	goto g
}
func Fn15324(m *base.Module, l0 int32) int32 {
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
func Fn15330(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 9947
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if p != 0 {
		goto i
	}
	q = l0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q
	m.StepsLeft = d - 1
	G = Fn15331(m, c, l1)
	a = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 9948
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))))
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
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
		c = x + 12290
		goto a
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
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
		C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))))
		c = C + 12290
		goto a
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))))
	c = D | 12288
	goto a
r:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) != 0 {
		goto e
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))))
	c = A + 12289
	goto a
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))))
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
func Fn15334(m *base.Module, l0 int32) int32 {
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
func Fn15360(m *base.Module, l0 int32) int32 {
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
func Fn15454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, n, u, v, w, o, i, p, f, x, y, d, e, q, j int32
	var z, A, r, B, C, g, h, s, k, D, E, l, F int32
	t = m.G0
	c = t - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+260)) = l2
	n = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+268, c+264, c, 64, c+260)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	o = v + 1
	i = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o - 1
	if p == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(b, uint32(i)))
	x = int32(*(*uint16)(unsafe.Add(b, _consts[165])))
	y = int32(*(*uint16)(unsafe.Add(b, _consts[166])))
	d = x - 1
	e = y
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < e {
		goto c
	}
	q = int32(uint32(d+e) >> 1)
	j = q & 2147483646
	z = *(*int32)(unsafe.Add(b, uint32(q<<2|4)+uint32(_consts[167])))
	if uint32(z) < uint32(f) {
		goto k
	}
	A = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[167])))
	if uint32(A) <= uint32(f) {
		goto c
	}
	d = j - 2
	goto b
j:
	F = *(*int32)(unsafe.Add(b, uint32(c)+264))
	n = F
	goto f
a:
	m.G0 = c + 272
	m.StepsLeft = a
	return l
g:
	l = 0
	goto a
h:
	m.StepsLeft = a
	return 0
l:
	l = r
	goto a
m:
	if e <= d {
		l = r
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(b, _consts[168])))
	C = int32(*(*uint16)(unsafe.Add(b, _consts[165])))
	g = B - 1
	h = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto e
	}
	s = int32(uint32(g+h) >> 1)
	k = s & 2147483646
	D = *(*int32)(unsafe.Add(b, uint32(s<<2|4)+uint32(_consts[167])))
	if uint32(D) < uint32(f) {
		goto n
	}
	E = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[167])))
	if uint32(E) <= uint32(f) {
		goto e
	}
	g = k - 2
	goto d
o:
	r = base.B2i32(e <= d)
	goto m
c:
	goto o
k:
	e = j + 2
	goto b
p:
	if h <= g {
		o = p
		i = i + 4
		goto i
	}
	goto l
e:
	goto p
n:
	h = k + 2
	goto d
}
func Fn15475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, j, k, e, d, f, g, l, n, h, o, p, q, r, s int32
	var t, B, u, v, C, w, D, E, x, F, y, z, G, H, i int32
	_ = G
	A = m.G0
	c = A - 16
	m.G0 = c
	if l1 != 4 {
		goto a
	}
	j = 8471448
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k == 0 {
		goto d
	}
	e = l0 + 1
	d = j
	f = 3
	g = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(f == l)|(base.B2i32(g != n)|base.B2i32(n == l)) != 0 {
		q = d
		r = g
		goto f
	}
	h = 1
	o = d + h
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if p != 0 {
		e = e + h
		d = o
		f = f - h
		g = p
		goto e
	}
	q = o
	r = 0
f:
	s = q
	t = r
g:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t-B != 0 {
		goto a
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn5044(m, u, 4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = 12099968
	y = v
	z = u
h:
	G = 13708328
	H = *(*int32)(unsafe.Add(b, _consts[169]))
	m.StepsLeft = a - 1
	Fn18598(m, H)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[170])) = z
	*(*int32)(unsafe.Add(b, _consts[169])) = y
	i = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	w = -1
	m.StepsLeft = a - 1
	D = Fn15486(m, l0, l1, c+12, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		i = w
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if x == 0 {
		i = w
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = F
	z = x
	goto h
d:
	s = j
	t = 0
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn15478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, e, h, p, D, E, q, r, s, i, f, F, t, d, j int32
	var g, u, v, G, H, w, x, y, k, l, z, A, B, C, n int32
	o = 0
	if l2 != -1 {
		goto g
	}
	d = l0
	j = 0
	g = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u == 0 {
		n = g
		goto a
	}
	if j == 0 {
		goto i
	}
	A = j
	B = g
j:
	C = 1
	d = d + C
	j = A - C
	g = B
	goto h
a:
	m.StepsLeft = b
	return n
b:
	n = 0
	goto a
g:
	c = l0
	e = l2
	h = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		n = h
		goto a
	}
	if l3 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if p != 0 {
		goto l
	}
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if r&q != 0 {
		i = q
		goto d
	}
	s = 4
	if r&s != 0 {
		i = s
		goto d
	}
c:
	i = 1
d:
	f = i
m:
	if uint32(e) < uint32(f) {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F == l1&255 {
		goto n
	}
	t = h
o:
	c = c + f
	e = e - f
	h = t
	goto k
l:
	if c == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+D))))
	f = E
	goto m
n:
	t = c
	goto o
i:
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v != 0 {
		goto p
	}
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if x&w != 0 {
		k = w
		goto f
	}
	y = 4
	if x&y != 0 {
		k = y
		goto f
	}
e:
	k = 1
f:
	l = k
q:
	if l == 0 {
		goto b
	}
	if l1&255 == u {
		goto r
	}
	z = g
s:
	A = l
	B = z
	goto j
p:
	if d == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v+G))))
	l = H
	goto q
r:
	z = d
	goto s
}
func Fn15517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, s, b, n, o, d, t, p, u, e, f, g, h, i, j, k int32
	var q, v, w, r, x int32
	l = 0
	s = m.G0
	b = s - 528
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0 + 16
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l
	o = n
	d = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto e
	}
	m.G0 = b + 528
	m.StepsLeft = a
	return d
f:
	x = *(*int32)(unsafe.Add(c, uint32(b)+8))
	o = x
	d = g
	goto d
e:
	t = *(*int32)(unsafe.Add(c, uint32(l1)+32))
	m.StepsLeft = a - 1
	p = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	e = p
	f = b + 12 + p<<2
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(c, uint32(f)))
	if uint32(h) < 4352 {
		goto a
	}
	i = 126
	j = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(j) {
		goto a
	}
	k = int32(uint32(i+j) >> 1)
	q = k << 3
	v = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[171])))
	if uint32(h) < uint32(v) {
		i = k
		goto b
	}
	w = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[172])))
	if uint32(h) <= uint32(w) {
		goto i
	}
	j = k + 1
	goto b
g:
	m.StepsLeft = a
	return 0
c:
	e = e - 1
	f = f - 4
	g = r + g
	goto h
a:
	r = 1
	goto c
i:
	r = 2
	goto c
}
func Fn15616(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, r, f, k, s, t, l, u, v, i, c, d, n, w, x int32
	var g, o, p, y, z, A, h, B, q int32
	j = 0
	m.StepsLeft = a - 1
	e = Fn15588(m, l0)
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
func Fn15664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn115(m, l2, l1, v, 8519660, 11, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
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
	F = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	G = Fn528(m, F, 0, 8679946, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, l0)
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
	c = *(*int32)(unsafe.Add(b, _consts[174]))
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
func Fn15677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, d, j, k, l, s, e, n, t int32
	var c, u int32
	var v int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = g + r*40
	d = i + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&65280 == 0 {
		c = d
		goto a
	}
	if j&255 == 10 {
		goto d
	}
	e = d
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	c = e
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8739926, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		c = l
		goto a
	}
	e = l
	goto e
}
func Fn15686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, f, d, g, o, h, p, e, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn710(m, k, 8799523, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = j - 8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto g
}
func Fn15714(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, f, l, n, o, e, p, q, r, g, s int32
	var t, u, v, w, x, y int32
	_, _ = p, v
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if k == -1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d-120)))
	o = *(*int32)(unsafe.Add(b, uint32(d-104)))
	e = 0
	m.StepsLeft = a - 1
	p = Fn115(m, n, o, e, 8584846, 11, c, e, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r == 0 {
		goto b
	}
	g = c + 16
	m.StepsLeft = a - 1
	Fn773(m, d-40, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	v = Fn720(m, l1, u, 2, c, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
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
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8739926, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15764(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, p, q, r, g, s, e, t int32
	var u, h, v, w, x int32
	_, _ = q, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 48
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	g = d - 40
	s = *(*int32)(unsafe.Add(a, _consts[177]))
	e = 0
	m.StepsLeft = b - 1
	t = Fn720(m, g, s, e, e, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[177]))
	v = *(*int32)(unsafe.Add(a, uint32(h)+256))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-24))) = w
b:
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
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	q = Fn528(m, p, 0, 8704479, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15775(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = Fn4586(m, x, d)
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn740(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c)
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
func Fn15902(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, k, f, l, g, h, n, o, p, c, q, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if k == 0 {
		goto c
	}
	g = d - 4096
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	c = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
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
	f = 0
	m.StepsLeft = b - 1
	Fn4505(m, f, 8720000, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	n = Fn15868(m, e, d-4168)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	c = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn15917(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, e, l, n, g, o, p, q, r, f, h, d, i, s, j int32
	var t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k + 1
	e = c - -64
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15803(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l&4096 == 0 {
		goto e
	}
	g = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 46 {
		f = g
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if p == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if q != 46 {
		f = g
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	f = base.B2i32(r == 0)
c:
	h = f
g:
	if h != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = 1
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto i
l:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	m.StepsLeft = b - 1
	Fn4682(m, l0+72)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto k
}
func Fn15982(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, e, g, h, i, t, f, j int32
	var u, d, v int32
	var w int64
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-24)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	r = Fn507(m, q, 8655774, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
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
e:
	m.StepsLeft = b
	return
f:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = f
a:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto f
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto a
	}
	f = i
	goto h
}
func Fn15983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, e, g, h, i, t, f, j int32
	var u, d, v int32
	var w int64
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-24)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	r = Fn507(m, q, 8655774, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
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
e:
	m.StepsLeft = b
	return
f:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = f
a:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto f
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto a
	}
	f = i
	goto h
}
func Fn16223(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, f, k, g, l, c, n, o, h, p, q, r, s int32
	var t int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if i&64 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	f = j - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4966(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if g != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4598(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn156(m, d, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4966(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn16227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, f, l, n, o, d, p, q, g, h, r, i, s int32
	var t, u int32
	var v int64
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	e = 13690504
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[145])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if k != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (s - i) >> 4
	m.StepsLeft = b - 1
	t = Fn4420(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	l = *(*int32)(unsafe.Add(a, _consts[146]))
	if f == l {
		goto e
	}
	d = f
f:
	v = *(*int64)(unsafe.Add(a, uint32(c)+72))
	p = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = q + 16
	goto d
e:
	m.StepsLeft = b - 1
	Fn4678(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[145]))
		d = o
		goto f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn16444(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, f, g, i, j, k, l, n, d int32
	h = m.G0
	c = h - 32
	m.G0 = c
	e = 7
	if l0 == 0 {
		d = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch f - 109 {
	case 0, 9:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto d
	default:
	}
	if f == 186 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8718554
	g = 21
	m.StepsLeft = b - 1
	Fn16233(m, g, 8529037, c+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(c))) = 8652203
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8777808, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = g
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if k != 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = l & n
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn16447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, h, f, c, i, j, r, k, d, l, s, t, n, o, p, g int32
	var q int32
	if l2 != 0 {
		goto b
	}
	if l4 != 0 {
		goto c
	}
	p = 0
d:
	g = p
e:
	if g != 0 {
		goto f
	}
	q = l1 - l3
g:
	m.StepsLeft = a
	return q
b:
	if l4 == 0 {
		goto h
	}
	if l1 < l3 {
		goto i
	}
	e = l3
j:
	if 0 < e {
		goto k
	}
l:
	m.StepsLeft = a
	return l1 - l3
h:
	m.StepsLeft = a
	return 1
a:
	g = n - o
	goto e
m:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[179]))))
	n = 0
	o = t
	goto a
i:
	e = l1
	goto j
k:
	h = e + 1
	f = l2
	c = l4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if i == 0 {
		goto m
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[179]))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[179]))))
	if j != k {
		n = j
		o = k
		goto a
	}
	d = 1
	l = h - d
	if uint32(d) < uint32(l) {
		h = l
		f = f + d
		c = c + d
		goto n
	}
	goto l
c:
	p = -1
	goto d
f:
	q = g
	goto g
}
func Fn16462(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	v := m.M
	var i, j, k, c, l, n, o, p, d, u, q int32
	var e, r, b, f, s, g, t, h int64
	if 8 <= uint64(l0) {
		goto b
	}
	if uint64(l0) < 2 {
		q = 0
		goto c
	}
	g = l0
	o = 40
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = g << 1
	p = o - 10
	if uint64(g) < 4 {
		g = t
		o = p
		goto d
	}
	h = t
	d = p
a:
	u = int32(*(*uint16)(unsafe.Add(v, uint32(base.I32_wrap_i64(h)&7<<1)+uint32(_consts[180]))))
	q = d + u - 10
c:
	m.StepsLeft = a
	return base.I32_extend16_s(q)
b:
	i = 40
	if 256 <= uint64(l0) {
		goto e
	}
	b = l0
	c = i
f:
	if uint64(b) < 16 {
		h = b
		d = c
		goto a
	}
	f = b
	l = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int64(uint64(f) >> 1)
	n = l + 10
	if 31 < uint64(f) {
		f = s
		l = n
		goto g
	}
	h = s
	d = n
	goto a
e:
	e = l0
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int64(uint64(e) >> 4)
	k = j + 40
	if 4095 < uint64(e) {
		e = r
		j = k
		goto h
	}
	b = r
	c = k
	goto f
}
func Fn16476(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, f, k, l, g, n, o, p, q, r, s, t, d, h int32
	var i int32
	j = m.G0
	b = j - 48
	m.G0 = b
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if uint32(e) < uint32(k) {
		d = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if l != 0 {
		d = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	n = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(n + g)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	p = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, 12, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = base.B2i32(t != 2)
a:
	h = d
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.G0 = b + 48
	m.StepsLeft = c
	return i
b:
	m.StepsLeft = c
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	h = 0
	i = 3594
	goto d
}
func Fn16496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < l1 {
		goto b
	}
c:
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < 2 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if d&4 != 0 {
		return 8
	}
d:
	switch l1 - 1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 1 < h {
		goto g
	}
	if c != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto c
f:
	if c != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if !(0 < e) {
		f = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = f + 1
		goto a
	}
	return 5
h:
	return 5
g:
	return 5
}
func Fn16602(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, j, k, c int64
	var b, l, n, i, f, o, p, q, r, s, d, t int32
	var g float64
	_ = r
	h = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&36 != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = j
		d = b
	} else {
		if b&8 != 0 {
			g = *(*float64)(unsafe.Add(a, uint32(l0)))
			if base.F64_lt(g, float64(-9.223372036854775e+18)) != 0 {
				c = int64(-9223372036854775807 - 1)
				d = b
			} else {
				if base.F64_gt(g, float64(9.223372036854775e+18)) != 0 {
					c = 9223372036854775807
					d = b
				} else {
					c = base.I64_trunc_sat_f64_s(g)
					d = b
				}
			}
		} else {
			if b&18 == 0 {
				c = h
				d = b
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if l == 0 {
					c = h
					d = b
				} else {
					n = m.G0
					i = 16
					f = n - i
					m.G0 = f
					*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
					o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
					m.StepsLeft = e - 1
					r = Fn16391(m, o, f+8, p, q)
					a = m.M
					e = m.StepsLeft
					k = *(*int64)(unsafe.Add(a, uint32(f)+8))
					m.G0 = f + i
					s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
					c = k
					d = s
				}
			}
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	t = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	m.StepsLeft = e
	return
}
func Fn16991(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, D, i, E, j, r, s, t, u, k, e, d, l, F int32
	var n, G, o, v, w, x, y, p, f, z, A, B, C, q int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 1 < uint32((g-43)&255) {
		q = l0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((h-43)&255) {
		k = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn16991(m, D)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn16991(m, E)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if r&268435457 != 268435456 {
		goto d
	}
e:
	if h == 44 {
		goto f
	}
	t = j
g:
	e = t
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 1 < uint32((l-43)&255) {
		p = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	n = Fn16991(m, F)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o = Fn16991(m, G)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if v&268435457 != 268435456 {
		goto i
	}
j:
	if l == 44 {
		goto k
	}
	x = o
l:
	f = x
m:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&268435457 != 268435456 {
		goto n
	}
o:
	if g == 44 {
		goto p
	}
	B = f
q:
	m.StepsLeft = b
	return B
a:
	m.StepsLeft = b
	return q
b:
	e = k
	goto h
r:
	if base.B2i32(r&536870913 != 536870912)&base.B2i32(s&268435457 != 268435456) != 0 {
		k = c
		goto b
	}
	if h == 44 {
		goto s
	}
	u = i
t:
	k = u
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&536870913 != 536870912 {
		goto r
	}
	goto e
f:
	t = i
	goto g
s:
	u = j
	goto t
u:
	if base.B2i32(z&536870913 != 536870912)&base.B2i32(A&268435457 != 268435456) != 0 {
		q = l0
		goto a
	}
	if g == 44 {
		goto v
	}
	C = e
w:
	q = C
	goto a
c:
	f = p
	goto m
x:
	if base.B2i32(v&536870913 != 536870912)&base.B2i32(w&268435457 != 268435456) != 0 {
		p = d
		goto c
	}
	if l == 44 {
		goto y
	}
	y = n
z:
	p = y
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w&536870913 != 536870912 {
		goto x
	}
	goto j
k:
	x = n
	goto l
y:
	y = o
	goto z
n:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&536870913 != 536870912 {
		goto u
	}
	goto o
p:
	B = e
	goto q
v:
	C = f
	goto w
}
func Fn17039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, l, n, g, h, i, j, o, p, q, r, k int32
	_ = o
	d = l2
	if l1 == 0 {
		goto a
	}
	e = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&532480 == 0 {
		goto e
	}
	if f&524288 != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g != 114 {
		j = g
		goto b
	}
	h = c + 12
g:
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		c = i
		goto d
	}
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(d)
	m.StepsLeft = a
	return
h:
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(d)
	if d != j {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17039(m, l0, q, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if k != 0 {
		e = k
		goto c
	}
	goto a
b:
	goto h
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = l
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = n + 8
	goto g
i:
	m.StepsLeft = a - 1
	o = Fn17040(m, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
}
func Fn17193(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var k, l, b, n, o, h, d, i, p, g, e, q, f, j, r, s int32
	var t int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if l&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n != o {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if d == 0 {
		goto a
	}
	i = l1 + 44
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == p {
		goto b
	}
	g = d
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != i {
		g = e
		goto c
	}
	if b == 0 {
		goto a
	}
	f = e
	j = g + 12
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
b:
	f = d
	j = h + 300
	goto d
}
func Fn17254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, n, o, p, f, q, r, s, g int32
	var t, u, v, w, x int32
	_, _ = r, u
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c = Fn17244(m, l0, h, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	d = Fn17244(m, l0, j, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn16739(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	e = 0
	m.StepsLeft = a - 1
	l = Fn17255(m, c, e, d, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	u = Fn16299(m, t, 8806922, -1, g, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn16739(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
i:
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	r = Fn16299(m, q, 8547397, -1, f, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn16364(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn17245(m, l0, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, f, g, h, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _, _, _, _ = l, o, q, s, u
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if base.B2i32(l0 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if f == 0 {
		goto b
	}
	g = l2 + 16
	m.StepsLeft = a - 1
	h = Fn17359(m, l0, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 0
	k = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	l = Fn17410(m, l0, h, 8598348, d, g, k, l1, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1735166787606
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8712872
	m.StepsLeft = a - 1
	o = Fn1365(m, 0, c+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn1369(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn1311(m, 8947632, 81)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1311(m, 8836274, 31)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn17413(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	_ = p
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	m.StepsLeft = c - 1
	h = Fn710(m, g, 8944889, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	l = Fn17547(m, j, k, b+36)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = c - 1
	p = Fn528(m, o, 0, 8515931, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn4966(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17414(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, e, f, p, q, r, s int32
	var t int32
	_ = q
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	m.StepsLeft = c - 1
	i = Fn710(m, h, 8605089, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn17539(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	n = Fn17545(m, l, b+40)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = c - 1
	q = Fn528(m, p, 0, 8515931, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn4966(m, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 2
	goto d
}
func Fn17436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, l, n, e, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(f-n)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn528(m, o, g, 8455263, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	goto e
f:
	base.MemoryCopy(m, i, h, c)
	goto g
}
func Fn17439(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, l, n, f, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(e-n)))
	if f == 0 {
		goto c
	}
	h = f + 20
	m.StepsLeft = b - 1
	c = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn528(m, o, g, 8455263, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn17477(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, l, e, c, g, d, n, o, h, p, q, r, s int32
	var t int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = f - l
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	if g&32 != 0 {
		goto e
	}
	if g&256 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn17520(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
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
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto g
}
func Fn17498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, h, F, c, G, q, r, d, s, S, H, i, t, T, U, j int32
	var u, V, W, k, X, I, J, Y, v, e, f, w, Z, K, l, x int32
	var aa, ab, n, y, ac, ad, g, z, A, L, ae, af, B, C, N, ag int32
	var ah, D, E, ai, O, P, Q, o, aj, p int32
	R = m.G0
	h = R - 16
	m.G0 = h
	if l2 != 4097 {
		p = -1
		goto a
	}
	F = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = h + 8
	q = c + 32
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(d) < uint32(r) {
		goto j
	}
	s = d
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = S & 4
	if H != 0 {
		goto l
	}
	j = d
	u = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+u))))
	if W != 0 {
		k = j
		goto e
	}
	j = j + 1
	u = u + 24
	goto m
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
c:
	if v == 3 {
		p = F
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(f) < uint32(e) {
		goto n
	}
	w = f
o:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = Z & 4
	if K != 0 {
		goto p
	}
	n = f
	y = f*24 + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+y))))
	if ad != 0 {
		g = n
		goto f
	}
	n = n + 1
	y = y + 24
	goto q
j:
	s = r
	goto k
b:
	v = 3
	goto c
e:
	if uint32(r) <= uint32(k) {
		goto b
	}
	if H != 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = X + k*24
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
t:
	v = 2
	goto c
l:
	i = d
	t = d<<4 | 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+t))))
	if U != 0 {
		k = i
		goto e
	}
	i = i + 1
	t = t + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	v = 1
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 4095 < uint32(ai) {
		p = F
		goto a
	}
	O = 4097
	base.MemoryFill(m, l1, int32(0), O)
	P = 4095
	Q = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(P) <= uint32(Q) {
		goto v
	}
	o = Q
w:
	if o != 0 {
		goto x
	}
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+o))) = uint8(aj)
	p = O
	goto a
n:
	w = e
	goto o
d:
	goto g
f:
	if uint32(e) <= uint32(g) {
		goto d
	}
	if K != 0 {
		goto z
	}
	B = g
	C = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == e-1 {
		goto h
	}
	N = B + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+C))))
	if ah == 0 {
		B = N
		C = C + 24
		goto A
	}
	D = N
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	goto g
p:
	l = f
	x = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == w {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+x))))
	if ab != 0 {
		g = l
		goto f
	}
	l = l + 1
	x = x + 16
	goto B
h:
	D = e
	goto i
z:
	z = g
	A = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == e-1 {
		goto h
	}
	L = z + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+A))))
	if af == 0 {
		z = L
		A = A + 16
		goto C
	}
	D = L
	goto i
v:
	o = P
	goto w
x:
	base.MemoryCopy(m, l1, E+16, o)
	goto y
}
func Fn17508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, l, d, n, o, p, q, r, s, t, u, v, w int32
	var x, f, g, y, z, A, B, C, h, D, E, i, F int32
	_ = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if j != 0 {
		goto b
	}
	d = e
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if n&4 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	t = Fn3174(m, q, r+s, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = w - x
	if uint32(l2) < uint32(f) {
		goto e
	}
	g = f
f:
	m.StepsLeft = b - 1
	y = Fn3161(m, v, l1, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+104))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = B - C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == E {
		goto g
	}
	i = 0
h:
	F = D&65527 | i
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(F)
	m.StepsLeft = b
	return y
b:
	m.StepsLeft = b - 1
	k = Fn17343(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	p = o | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(p)
	m.StepsLeft = b
	return -1
e:
	g = l2
	goto f
g:
	i = 8
	goto h
}
func Fn17511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, k, l, n, g, e, o, p, d, i, q, r, s, t, u int32
	var v, w, j, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if k != 0 {
		goto c
	}
	g = f
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		d = 0
	}
a:
	i = -1
	if d < e {
		h = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q+e < d {
		h = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	s = Fn3174(m, r, d, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = v - w
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	h = s
b:
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	l = Fn17343(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = l
		goto d
	}
h:
	m.StepsLeft = b
	return 0
e:
	d = l1 + e
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p + (l1 + e)
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = o + (l1 + e)
	goto a
}
func Fn17584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, l, n, o, f, g, d, p, q, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	j = Fn719(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l5 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = o + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	f = 8
	*(*int32)(unsafe.Add(a, uint32(e-f))) = f
	*(*int32)(unsafe.Add(a, uint32(e-16))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = 6
	goto d
}
func Fn17596(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, f, g, n, o, p, e, q, r int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn710(m, i, 8806630, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	f = d - 32
	g = d - 12
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 2
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(d-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	r = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto d
e:
	m.StepsLeft = b - 1
	Fn4682(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, p, g, q, r int32
	var s int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 != 0 {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4505(m, f, 8455441, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn17620(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g-9))))
	if q&32 == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn17668(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, p, g, q, r int32
	var s int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 != 0 {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4505(m, f, 8455441, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn17620(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g-9))))
	if q&32 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn17714(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, g, t, u, h, v, w, x, y, i int32
	var z, A, j, e, B, k, C, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	q = Fn710(m, p, 8799523, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if d == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn4537(m, d+44, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[187]))
	if d != z {
		f = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(A)+100))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != B {
		f = 0
		goto c
	}
	k = 16
	m.StepsLeft = b - 1
	C = Fn4731(m, i+k, e, j+k, e)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(C == 0)
c:
	if f != 0 {
		goto f
	}
	l = 2
g:
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8455441, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = *(*int32)(unsafe.Add(a, _consts[186]))
	if t == u {
		goto b
	}
	goto j
e:
	n = 3
	goto h
f:
	l = 3
	goto g
}
func Fn17725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, e, n, o, f, g, p, c, q, r, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	j = Fn719(m, l2, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&64 != 0 {
		f = 6
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
		f = 262
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		h = 6
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = h
	m.StepsLeft = b
	return
}
func Fn17737(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, y, d, j, z, A, k, B, C, D, e, E int32
	var l, n, h, i, o, p, F, G, q, f, r, g, s, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	w = Fn710(m, v, 8555028, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if d == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if d != e {
		goto e
	}
f:
	t = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4505(m, k, 8455441, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[186]))
	if z == A {
		goto a
	}
	goto i
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if E&1 != 0 {
		goto j
	}
	q = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == d)
	if f == d {
		g = r
		goto b
	}
	if f != 0 {
		q = f
		goto k
	}
	g = r
b:
	s = g
l:
	if s == 0 {
		t = 2
		goto g
	}
	goto f
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if l == 0 {
		goto m
	}
	n = l + 1
	h = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = n - 1
	o = 0
	p = base.B2i32(i != o)
	if i == o {
		g = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	G = *(*int32)(unsafe.Add(a, uint32(F+h)))
	if G != d {
		n = i
		h = h + 4
		goto n
	}
	g = p
	goto b
m:
	s = 0
	goto l
}
func Fn17758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, c, j, y, z, k, A, B, l, n, d, C, o, p int32
	var g, h, q, r, D, E, s, e, t, f, u, i int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(x-16)))
	if c == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&83 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+256))
	if l != 26 {
		goto f
	}
	n = 0
g:
	if n != 0 {
		i = 3
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[174]))
	if d != c {
		goto h
	}
i:
	i = 3
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
j:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return
	}
k:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	m.StepsLeft = a - 1
	Fn4505(m, k, 8455441, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	m.StepsLeft = a
	return
l:
	y = *(*int32)(unsafe.Add(b, uint32(j)+16))
	z = *(*int32)(unsafe.Add(b, _consts[186]))
	if y == z {
		goto j
	}
	goto m
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	n = l
	goto g
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if C&1 != 0 {
		goto n
	}
	s = c
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(s)+8))
	t = base.B2i32(e == d)
	if e == d {
		f = t
		goto a
	}
	if e != 0 {
		s = e
		goto o
	}
	f = t
a:
	u = f
p:
	if u == 0 {
		i = 2
		goto b
	}
	goto i
n:
	o = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if o == 0 {
		goto q
	}
	p = o + 1
	g = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = p - 1
	q = 0
	r = base.B2i32(h != q)
	if h == q {
		f = r
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+g)))
	if E != d {
		p = h
		g = g + 4
		goto r
	}
	f = r
	goto a
q:
	u = 0
	goto p
}
func Fn17796(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4505(m, f, 8455441, f)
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
	l = *(*int32)(unsafe.Add(a, _consts[186]))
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
func Fn17798(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4505(m, g, 8455441, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if l == n {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn17620(m, c+8, l1, 1)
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
func Fn17847(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, B, C, n, o, D, E, p, F, q, c, r, G int32
	var H, g, h, I, s, i, t, e, f, J, u, K, L, v, j, w int32
	var k, l, N, O, x int32
	_ = G
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	A = Fn710(m, z, 8799523, d)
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
	n = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if n == 0 {
		goto f
	}
	q = n + 132
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto g
	}
	g = r
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if s == -1 {
		goto c
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == c {
		k = i
		goto d
	}
	e = i
	f = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn18572(m, f+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != c {
		e = j
		f = w
		goto i
	}
	k = j
d:
	l = k
j:
	if l == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O&64 != 0 {
		goto l
	}
	x = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto n
	}
o:
	p = 0
	m.StepsLeft = b - 1
	Fn4505(m, p, 8455441, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[186]))
	if D == E {
		goto a
	}
	goto o
g:
	m.StepsLeft = b - 1
	G = Fn4520(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto h
c:
	l = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
l:
	x = 3
	goto m
}
func Fn17949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, j, k, l, d, n, o, g, p, q, r, e int32
	_, _ = j, p
	h = m.G0
	c = h - 288
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[189]))
	if i == 2 {
		goto d
	}
	d = 1
	n = int32(*(*uint8)(unsafe.Add(b, _consts[190])))
	if n != d {
		e = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	g = c + 32
	m.StepsLeft = a - 1
	p = Fn885(m, g, 256, 8437505, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17934(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c + 32
	m.StepsLeft = a - 1
	j = Fn885(m, f, 256, 8638520, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17936(m, 2, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = int32(*(*uint8)(unsafe.Add(b, _consts[191])))
	if o&1 == 0 {
		e = d
		goto b
	}
	goto c
	goto c
}
func Fn17953(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, d, q int32
	var r, s int64
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	m.StepsLeft = c - 1
	b = Fn4991(m)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(i)
	r = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	j = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	m.StepsLeft = c - 1
	k = Fn319(m, b, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4966(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn17965(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, d, k, c, l, f, n, o, p, q, e, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[189]))
	if i != 2 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
	if j != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[197]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if k != 7 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(l) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn4568(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p - 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = q
c:
	m.StepsLeft = b - 1
	Fn4601(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	e = c
	goto c
}
func Fn17981(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, g, f, o, e, p, q, r, s, d, t, u, h, v, w int32
	var x, y, z, A, i, B, C, D int32
	var j, k, l, E, F int64
	_, _, _, _ = p, v, y, B
	n = m.G0
	c = n - 560
	m.G0 = c
	g = 16
	f = c + g
	o = m.G0
	e = o - g
	m.G0 = e
	if f != 0 {
		goto b
	}
c:
	m.G0 = e + 16
	E = *(*int64)(unsafe.Add(b, _consts[198]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = E
	r = int32(*(*uint8)(unsafe.Add(b, _consts[199])))
	*(*uint8)(unsafe.Add(b, uint32(c)+40)) = uint8(r)
	F = *(*int64)(unsafe.Add(b, uint32(c)+16))
	s = *(*int32)(unsafe.Add(b, _consts[200]))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = F + base.I64_extend_i32_s(s*60)
	d = c + 32
	m.StepsLeft = a - 1
	Fn17982(m, d|9, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	h = 1
	m.StepsLeft = a - 1
	v = Fn1364(m, d, u, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[200]))
	*(*int32)(unsafe.Add(b, uint32(c))) = x * 60
	m.StepsLeft = a - 1
	y = Fn885(m, d, 513, 8757101, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	i = 1
	m.StepsLeft = a - 1
	B = Fn1364(m, d, A, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17983(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 560
	m.StepsLeft = a
	return
b:
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	m.StepsLeft = a - 1
	p = Fn18408(m, 0, 1000, e+8)
	b = m.M
	a = m.StepsLeft
	j = *(*int64)(unsafe.Add(b, uint32(e)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(b, uint32(f))) = l
	q = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = base.I64_extend_i32_u(q)
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn17987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, C, r, c, s, D, E, j, k, F, t, l, u, f, g int32
	var G, v, H, I, w, n, x, o, d, J, K, y, z, A, L, p int32
	var B, N, h, O, i int32
	var P int64
	_ = D
	e = 0
	q = l1 << 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[201]))))
	if C == e {
		i = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	c = *(*int32)(unsafe.Add(a, _consts[203]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto f
	}
	j = s
g:
	k = *(*int32)(unsafe.Add(a, uint32(r)+16))
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(F|j)<<2)))
	if t == -1 {
		goto b
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == c {
		o = l
		goto c
	}
	f = l
	g = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(G != j) != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != H {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn18572(m, g+16, c+16, v)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		o = f
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto b
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != c {
		f = n
		g = x
		goto h
	}
	o = n
c:
	d = o
i:
	if d == 0 {
		i = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 6 {
		i = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&65280 == 0 {
		h = d
		goto e
	}
	if y&255 == 10 {
		goto k
	}
	p = d
l:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	h = p
e:
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	i = 1
a:
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	D = Fn4520(m, c)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = E
	goto g
b:
	d = 0
	goto i
j:
	m.StepsLeft = b
	return 0
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if L == 0 {
		h = A
		goto e
	}
	p = A
	goto l
}
func Fn17993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4505(m, c, 8587671, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[189]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[190])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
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
	Fn17936(m, 2, 8638456)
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
	d = Fn331(m, l1, k)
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
	Fn18325(m, 8392817, 2, 8895988, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn17994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d, l, n int32
	if l5 != 16 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if e&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4505(m, c, 8587671, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	g = *(*int32)(unsafe.Add(b, _consts[189]))
	if g == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[190])))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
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
	Fn17936(m, 2, 8638456)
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
	d = Fn331(m, l1, k)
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
	Fn18325(m, 8521679, 2, 8896823, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn18000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, o, p, q, r, s, f, g, t, u, c, h, v, w int32
	var i, j, x, d, k, y int32
	if l5 != 16 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if l&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8587671, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	o = *(*int32)(unsafe.Add(b, _consts[189]))
	if o == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[190])))
	if q&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn17936(m, 2, 8638456)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 6 {
		goto h
	}
	c = f
i:
	if c == 3 {
		goto j
	}
	i = c
k:
	if i != 4 {
		goto l
	}
	j = 4
	m.StepsLeft = a - 1
	x = Fn4731(m, l1+16, j, 8668077, j)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(x == 0)
e:
	if d != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn18325(m, k, 2, 8943289, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	m.StepsLeft = a
	return 0
f:
	d = 1
	goto e
h:
	g = 6
	m.StepsLeft = a - 1
	t = Fn4731(m, l1+16, g, 8453913, g)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = u
	goto i
j:
	h = 3
	m.StepsLeft = a - 1
	v = Fn4731(m, l1+16, h, 8412439, h)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = w
	goto k
l:
	d = 0
	goto e
}
func Fn18043(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, l, n, o, f, g, e, p, q, h, c, r, i, s int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d-32))))
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(d-40)))
	f = *(*int32)(unsafe.Add(b, uint32(o-72)))
	if f != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8719806, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	h = e
h:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto j
	}
	i = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, uint32(d-44)))
	if n != 3 {
		goto e
	}
	goto c
l:
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = q
	goto h
f:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto l
	}
	goto g
m:
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = s
	goto i
j:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto m
	}
	i = 3
	goto k
}
func Fn18055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, f, q, r, s, t, h, g, i, d, j, k int32
	var u, v, c int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if p == r {
		goto c
	}
b:
	m.StepsLeft = b - 1
	s = Fn4469(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return s
c:
	h = 72
	g = *(*int32)(unsafe.Add(a, uint32(f-h)))
	i = *(*int32)(unsafe.Add(a, uint32(e-h)))
	if i != 0 {
		goto e
	}
	d = 1
	if g != 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if j == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f-68)))
	if k == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if u != v {
		c = d
		goto a
	}
	c = 0
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
e:
	if g != 0 {
		m.StepsLeft = b
		return base.B2i32(g != i)
	}
	m.StepsLeft = b
	return 1
}
func Fn18084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, d, c, k, z, l, A, g, t, B, u, C, v, D, h int32
	var E, n, F, o, p, q, w, G, x, e, f, H, i, r, s int32
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto g
	}
	if l1 != 0 {
		s = j
		goto d
	}
	i = l2
	r = j
e:
	if l3 == 0 {
		s = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	s = i
d:
	m.StepsLeft = b
	return s
g:
	d = l2
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	if base.B2i32(d == k)|base.B2i32(base.B2i32(l1 < k)|base.B2i32(c <= l1) == k) != 0 {
		i = d
		r = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 1 {
		f = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	if A != 0 {
		goto l
	}
	u = 8
m:
	C = *(*int32)(unsafe.Add(a, uint32(g+u)))
	if l != 0 {
		goto n
	}
	v = 0
o:
	m.StepsLeft = b - 1
	D = Fn5061(m, C, v)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		h = 1
		goto c
	}
j:
	h = 0
c:
	if h == 0 {
		f = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch E - 1 {
	case 0:
		goto p
	case 1:
		goto f
	default:
		f = c
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d = H
	c = f
	goto h
i:
	t = 1
	if g == 0 {
		h = t
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != 0 {
		goto k
	}
	h = t
	goto c
l:
	u = 12
	goto m
n:
	v = l + 16
	goto o
f:
	if l1 == c {
		goto q
	}
	f = c + 1
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = F + 16
	if n == o {
		goto r
	}
	if n == 0 {
		goto s
	}
	if o == 0 {
		goto t
	}
	p = n
	q = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != G {
		goto v
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto u
	}
	e = 1
b:
	if e == 0 {
		f = c
		goto a
	}
	goto f
r:
	e = 1
	goto b
s:
	e = 0
	goto b
t:
	e = 0
	goto b
v:
	e = 0
	goto b
q:
	i = d
	r = l1
	goto e
}
func Fn18108(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, g, k, h, c, d, l, n, e, o, p, q, r, s, t int32
	var u, v, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(j)+36))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	c = h
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(c) {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == 47 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, u, c, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	i = 1
	c = c - i
	d = d + i
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l != 60 {
		goto g
	}
	goto e
f:
	m.StepsLeft = a - 1
	e = Fn5024(m, c, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 62
	*(*uint8)(unsafe.Add(b, uint32(e+d-1))) = uint8(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, e, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn18130(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, c, h, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u, v int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g != 7 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn4568(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	e = Fn4577(m, o, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 1 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn735(m, e, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = v + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	r = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	goto e
}
func Fn18148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn4537(m, e+44, l2)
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
	Fn680(m, l0, 8709657, h)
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
	Fn680(m, l0, 8423052, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = f
	goto a
}
func Fn18161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, h, p, q, i, j, r, k, s, t, u, c, v int32
	var l, d, w, e, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+360))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+271)))
	if g != 0 {
		h = 524288
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = o&-524289 | h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if g != 0 {
		j = 0
	} else {
		j = 100000000
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(r)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	t = Fn6152(m, s, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	if t != 0 {
		e = 0
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(k)+12))
		if c != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(c)+388))
			if v != 0 {
				l = c + 384
			} else {
				l = 0
			}
			d = l
		} else {
			d = 0
		}
		if d == 0 {
			e = 1
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(d)+12))
			e = base.B2i32(uint32(w) < 2)
		}
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(x)
	m.StepsLeft = b
	return e
}
func Fn18233(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, g, p, c, h, q, r, i, d, s, j, t int32
	var k, u, v, w, x int32
	_ = l
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if c != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k != 0 {
		goto p
	}
b:
	w = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn5303(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5354(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5354(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
l:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h == 0 {
		d = c
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn5438(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	d = i
c:
	m.StepsLeft = a - 1
	Fn6080(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn5438(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	u = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18243(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, p, q, e, r, f, s, t, i, u, j, v, k, w int32
	var l, x, y, n, z, o, A, B, c int32
	g = 0
	d = -1
	if l0 == g {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
e:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = r
g:
	if f == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch s - 13 {
	case 0, 2:
		j = g
		goto c
	case 1:
		goto h
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
d:
	e = 0
	goto e
f:
	f = 0
	goto g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn5327(m, v, 8851839)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	l = k + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto i
	}
	o = l
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5358(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = o
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5296(m, t, 1, l0+28)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	j = i
	goto c
b:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5327(m, y, 8992977)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	o = l + n
	goto j
}
func Fn18340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, h, e, g, k, l, n, o, p, f, q, r, i, s, t int32
	var d int32
	_ = o
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	j = m.G0
	h = 16
	e = j - h
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	g = Fn3195(m, l0+h, 8766836, 65705, l1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn908(m, g, -1073741824, e+12, 8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = t
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn3155(m, g, 3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if l1 == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		d = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if q&64 != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	i = r - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = i
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = c
	goto a
}
func Fn18365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, g, l, h, n, f, d, o, p, q, r, s, t int32
	var c int32
	if l2 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	e = 8900417
h:
	if l0 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 0 {
		goto c
	}
	if l3&4 != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	g = Fn18366(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != -1 {
		c = g
		goto b
	}
	if l3&2 != 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn18325(m, h, 8, 8393890, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = -1
	m.StepsLeft = a - 1
	d = Fn18364(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p == 0 {
		c = f
		goto b
	}
	if l3&1 != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	s = Fn18366(m, d, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
b:
	m.StepsLeft = a
	return c
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto f
g:
	e = l1
	goto h
i:
	m.StepsLeft = a - 1
	j = Fn1429(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = -1
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	q = Fn1429(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto b
	}
	goto d
	goto d
}
func Fn18424(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, h, f, s, g, i, j, k, l, e, c, t, n, u int32
	var o int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	m.StepsLeft = a - 1
	r = m.Wasi_snapshot_preview1.Environ_sizes_get(m, d+12, d+8)
	b = m.M
	a = m.StepsLeft
	if r&65535 == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn18393(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(b, _consts[117])) = o
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 0 {
		goto g
	}
	f = h + 1
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	g = Fn18597(m, s)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto b
	}
	i = 4
	j = 0
	if f == j {
		e = j
		goto c
	}
	p = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(i)
	k = base.I32_wrap_i64(p)
	if uint32(f|i) < 65536 {
		e = k
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(p)>>32)) != 0 {
		goto h
	}
	l = k
i:
	e = l
c:
	m.StepsLeft = a - 1
	c = Fn18597(m, e)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	n = 0
	if base.B2i32(t&3 == n)|base.B2i32(e == n) != 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), e)
d:
	if c != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn18598(m, g)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn18393(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 30490324
	goto a
j:
	m.StepsLeft = a - 1
	u = m.Wasi_snapshot_preview1.Environ_get(m, c, g)
	b = m.M
	a = m.StepsLeft
	if u&65535 == 0 {
		o = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn18598(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
h:
	l = -1
	goto i
}
func Fn18430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, f, g, l, c, n, o, h, p, i, j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn18422(m, l0, d+12, 30490332, 30490336, 1)
	b = m.M
	a = m.StepsLeft
	f = -1
	if e == f {
		*(*int32)(unsafe.Add(b, _consts[39])) = 44
		j = f
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[205]))
		l = m.G0
		c = l - 16
		m.G0 = c
		m.StepsLeft = a - 1
		n = Fn18585(m, g)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		o = m.Wasi_snapshot_preview1.Path_readlink(m, e, g, n, l1, l2, c+12)
		b = m.M
		a = m.StepsLeft
		h = o & 65535
		if h != 0 {
			*(*int32)(unsafe.Add(b, _consts[39])) = h
			i = -1
		} else {
			p = *(*int32)(unsafe.Add(b, uint32(c)+12))
			i = p
		}
		m.G0 = c + 16
		j = i
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return j
}
func Fn18453(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	b = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[211])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	h = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = h
	i = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return 0
}
func Fn18547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, f, g, e, o, p, q, h, r, n int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+60))
	*(*int32)(unsafe.Add(b, uint32(l2)+60)) = i - 1 | i
	d = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d == j {
		goto c
	}
	k = j - d
	if uint32(k) < uint32(l1) {
		goto d
	}
	c = l1
e:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = c + d
	l = l0 + c
	f = l1 - c
h:
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return l1
c:
	l = l0
	f = l1
	goto h
d:
	c = k
	goto e
f:
	base.MemoryCopy(m, l0, d, c)
	goto g
i:
	g = l
	e = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn18530(m, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = a
	return l1 - e
m:
	n = e - h
	if n != 0 {
		g = g + h
		e = n
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l2, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	goto b
	goto b
}
func Fn18548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g int64
	var e, h, i, j, f, k, l, n, o, p, q, r int32
	_ = l
	if 3 <= uint32(l2) {
		goto d
	}
	c = base.I64_extend_i32_s(l1)
	if l2 != 1 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = c - base.I64_extend_i32_s(e-h)
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == j {
		goto b
	}
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	g = m.T0[p].(func(*base.Module, int32, int64, int32) int64)(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if g < 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r & -17
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
}
func Fn18562(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, d, h, i, j, w, k, l, n, o, p, e, q, r, s int32
	var t, x, u, f, v int32
	c = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = c + 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	h = d & 255
	if base.B2i32(h == 32)|base.B2i32(4294967290 < uint32(d-14)) != 0 {
		c = b
		goto b
	}
	i = 1
	switch h - 43 {
	case 0:
		j = i
		goto a
	default:
	case 2:
		goto c
	}
	k = b - 1
	l = d
	n = i
d:
	o = 0
	p = l - 48
	if uint32(p) <= 9 {
		goto e
	}
	f = o
f:
	if n != 0 {
		goto g
	}
	v = f
h:
	m.StepsLeft = a
	return v
a:
	w = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	k = b
	l = w
	n = j
	goto d
c:
	j = 0
	goto a
e:
	e = k + 1
	q = p
	r = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 10
	t = r*s - q
	x = int32(*(*int8)(unsafe.Add(g, uint32(e))))
	u = x - 48
	if uint32(u) < uint32(s) {
		e = e + 1
		q = u
		r = t
		goto i
	}
	f = t
	goto f
g:
	v = 0 - f
	goto h
}
func Fn18617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, l, e, f, n, g, h, o, p, q, i, r, j, s, t int32
	var u, v, w, x, k, y int32
	_ = w
	c = *(*int32)(unsafe.Add(a, _consts[214]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn18577(m, c, l6)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == l6&255 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
g:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[215]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l4, h, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	w = Fn4572(m, 13689448, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	m.StepsLeft = b
	return 0
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4681(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	u = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto h
d:
	e = d
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn18577(m, c, l5)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == l5&255 {
		goto i
	}
	g = 0
j:
	if g == 0 {
		goto b
	}
	goto g
i:
	g = f
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn18624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, g, s, F, t, u, c, G, h, d, i, H, j, I, v, w int32
	var J, x, e, k, K, l, L, y, z, N, A, f, n, O, o, P int32
	var B, C, Q, D, p, R, q, S, T, U, V, E, W int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto b
	}
	g = l1
	s = r
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn18578(m, 8687587, s)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto f
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto e
	}
b:
	c = 0
g:
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	S = Fn8893(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return S
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l2)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 104, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	c = g
	goto g
h:
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if G != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = h
	i = 8888955
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	j = Fn6282(m, H)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	v = Fn6282(m, I)
	b = m.M
	a = m.StepsLeft
	if j != v {
		x = v
		goto k
	}
	w = 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if J != 0 {
		d = d + w
		i = i + w
		goto j
	}
	x = j
k:
	if j-x == 0 {
		p = 13279904
		goto d
	}
	e = h
	k = 8879603
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	l = Fn6282(m, K)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	y = Fn6282(m, L)
	b = m.M
	a = m.StepsLeft
	if l != y {
		A = y
		goto m
	}
	z = 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if N != 0 {
		e = e + z
		k = k + z
		goto l
	}
	A = l
m:
	if l-A == 0 {
		p = 13279912
		goto d
	}
	f = h
	n = 8876446
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn6282(m, O)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	B = Fn6282(m, P)
	b = m.M
	a = m.StepsLeft
	if o != B {
		D = B
		goto o
	}
	C = 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if Q != 0 {
		f = f + C
		n = n + C
		goto n
	}
	D = o
o:
	if o-D != 0 {
		q = -1
		goto p
	}
	p = 13279920
d:
	R = *(*int32)(unsafe.Add(b, uint32(p)))
	q = R
p:
	if q < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = q
	goto i
a:
	m.StepsLeft = a
	return 0
}
func Fn18674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn673(m, i, k, 0, h, j)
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
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	u = Fn719(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 8
	m.StepsLeft = a - 1
	x = Fn1145(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn4505(m, l, l2, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn672(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn18679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn711(m, g, e, 8805900, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1171(m, n, o, l2)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn18694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, c, l, f, n, g, h, i, d, o, p int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 1 {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12388(m, f, l1, l4, l3, l2)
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
	Fn672(m, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn673(m, 1, c, c, c, c)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((o-l6)&255) < uint32(l5) {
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
func Fn18745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if p == -1 {
		goto c
	}
	h = d - l3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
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
e:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4505(m, g, 8739926, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	e = d - l2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
	goto g
}
func Fn18777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, c, i, f, j, k, l, n, o, p, g, q, r, s int32
	var t int32
	var u int64
	_ = l
	h = m.G0
	d = h - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(f)
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn3242(m, k, c, d, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, e+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn18803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4505(m, e, l2, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k&6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4681(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&6 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4681(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
}
func Fn18817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, D, i, e, r, s, E, d, t, u, v, w, k, x, l, F int32
	var G, n, f, o, y, z, A, B, H, p, c, I, q, C, J, j int32
	var K, L, N, h int32
	g = 0
	D = m.G0
	i = D - 16
	m.G0 = i
	if l0 == g {
		h = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		h = g
		goto b
	}
	r = 50000
	s = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	t = (s - l1&1) & 58
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if u < s {
		goto f
	}
	w = u & 255
	if t == w {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	k = w
g:
	x = 2
	l = int32(uint32(l1)>>(uint(x)%32)) & 1
	if l1&x != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	G = Fn6105(m, k, l)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		c = e
		goto a
	}
i:
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(r) < uint32(n) {
		goto c
	}
	f = e + n
	o = r - n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= y {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	A = Fn5075(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if A < 0 {
		c = f
		goto a
	}
	B = A
l:
	m.StepsLeft = a - 1
	H = Fn6104(m, B, l)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(o) < uint32(p) {
		goto c
	}
	f = f + p
	o = o - p
	goto j
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
m:
	if c == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == q {
		h = g
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn5057(m, q, c-q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+132))
	L = *(*int32)(unsafe.Add(b, uint32(j)+128))
	m.StepsLeft = a - 1
	Fn5520(m, K, 0, L, 12, j+136)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	h = C
	goto b
a:
	m.G0 = d + 16
	goto m
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	v = Fn5075(m, e, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= v {
		k = v
		goto g
	}
	c = e
	goto a
h:
	m.StepsLeft = a - 1
	F = Fn6104(m, k, l)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	c = e
	goto a
c:
	c = 0
	goto a
k:
	z = y & 255
	if t == z {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	B = z
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(i))) = 8573218
	m.StepsLeft = a - 1
	Fn5557(m, l0, 7, 8965463, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		h = g
		goto b
	}
d:
	m.StepsLeft = a
	return 0
}
