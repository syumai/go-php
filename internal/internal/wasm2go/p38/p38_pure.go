package p38

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p37"
	"math"
	"unsafe"
)

func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	m.StepsLeft = a - 1
	Fn127(m, l0, l1, l2, l3, l5, l6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l3, l4)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l3, l4)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l2, l3)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, g, h, d, i, n, j, o, p, q, r int32
	e = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto d
	}
	f = c + 8
	m.StepsLeft = a - 1
	k = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = c
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
	}
	h = l0
f:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	if d != 0 {
		goto g
	}
	i = l0
h:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if p == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
b:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r + -1
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	h = g
	goto f
g:
	i = d
	goto h
j:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, k, f, l, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn190(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d + e
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + e
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8434961, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	g = l + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, k, f, l, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn192(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d + e
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + e
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8434961, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	g = l + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, h, t, u, v, f, i, j, w, k, l, n, x, y int32
	var z, A, o, e, p, B, C, q, g, D, d int32
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if s != 0 {
		goto e
	}
	d = 127
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
e:
	h = 0
	m.StepsLeft = a - 1
	t = Fn205(m, c+16, l0, h, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		d = h
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if v == 4 {
		goto f
	}
	f = c + 16
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if i != 10 {
		k = f
		l = i
		goto g
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	k = j + 8
	l = w
g:
	n = l & 255
	switch n {
	case 0:
		o = 8464064
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = a - 1
	A = Fn3416(m, n)
	b = m.M
	a = m.StepsLeft
	e = A
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	p = 0
	m.StepsLeft = a - 1
	Fn5351(m, p, 8457431, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5095(m, c+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		d = p
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(q) < 256 {
		d = q
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8507990, g)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = g
	goto a
d:
	e = o
	goto c
i:
	o = 8477836
	goto d
h:
	e = 8481809
	goto c
j:
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+4))
	e = z + 16
	goto c
}
func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, j, f, g, k, l, h, n, o, p, q, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(i) <= uint32(l2) {
		d = -1
		goto a
	}
	e = l1 + l2*24
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	j = *(*int32)(unsafe.Add(a, uint32(e)+44))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if f&65280 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&128 == 0 {
		goto d
	}
	if g&15 != 8 {
		goto e
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
b:
	h = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 11 {
		d = h
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4814(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		d = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	d = -1
a:
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn5099(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, b, c, f, d, i, j, k, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(e, uint32(l2)+16))
	if c&2 == 0 {
		goto b
	}
	d = 8429110
a:
	i = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	*(*int32)(unsafe.Add(e, uint32(b))) = i + 16
	m.StepsLeft = a - 1
	j = Fn5314(m, 0, d, b)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = j
d:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
b:
	if c&1 != 0 {
		d = 8433444
		goto a
	}
	if c&268435456 != 0 {
		d = 8431469
		goto a
	}
	f = 0
	if c&64 == f {
		g = f
		goto d
	}
	d = 8429363
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, d, b, e, h, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(c, uint32(l2)+16))
	if b&2 == 0 {
		goto b
	}
	e = 8429058
a:
	h = *(*int32)(unsafe.Add(c, uint32(l2)+4))
	*(*int32)(unsafe.Add(c, uint32(d))) = h + 16
	m.StepsLeft = a - 1
	i = Fn5314(m, 0, e, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
e:
	*(*int32)(unsafe.Add(c, uint32(l2)+16)) = b | 32768
	f = 0
	goto d
b:
	if b&1 != 0 {
		e = 8433388
		goto a
	}
	if b&65536 != 0 {
		e = 8429302
		goto a
	}
	if b&268435456 == 0 {
		goto e
	}
	e = 8431418
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = d + -1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 43 {
		goto e
	}
	p = 32
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	i = c
	j = g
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
	if uint32(g) < 2 {
		goto a
	}
	if h != 37 {
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(k+-48) < 10)|base.B2i32(uint32(k|32+-97) < 6) == 0 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(l+-48) < 10)|base.B2i32(uint32(l|32+-97) < 6) != 0 {
		n = c + 1
		q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
		m.StepsLeft = a - 1
		r = Fn281(m, q)
		b = m.M
		a = m.StepsLeft
		s = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
		m.StepsLeft = a - 1
		t = Fn281(m, s)
		b = m.M
		a = m.StepsLeft
		u = t + r<<4
		*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
		i = c + 2
		j = d + -3
		goto b
	}
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(h)
	i = c
	j = g
	goto b
}
func Fn287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = d + -1
	if uint32(h) < 2 {
		goto a
	}
	if g&255 != 37 {
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(i+-48) < 10)|base.B2i32(uint32(i|32+-97) < 6) == 0 {
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(j+-48) < 10)|base.B2i32(uint32(j|32+-97) < 6) == 0 {
		goto a
	}
	k = c + 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	q = Fn281(m, p)
	b = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	m.StepsLeft = a - 1
	s = Fn281(m, r)
	b = m.M
	a = m.StepsLeft
	t = s + q<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(t)
	l = c + 2
	n = d + -3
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
func Fn364(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, q, g, r, s, c, t, h, i, j, u, f int32
	var k, v, d, w int32
	var x int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn365(m, l0+16)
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
	p = Fn366(m, e)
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
	if h&255 != 10 {
		f = c
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if u == 0 {
		d = j
		goto c
	}
	f = j
e:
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
a:
	m.StepsLeft = b
	return
}
func Fn390(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, p, q, d, r, i, s, j, k, t, e, l, n, f, g int32
	var u, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if c&1 == 0 {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	q = *(*int32)(unsafe.Add(b, uint32(p+c)))
	d = q
b:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if r == 1 {
		goto c
	}
	i = 11164416
d:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	j = 2
	k = s << (uint(j) % 32)
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	e = t << (uint(j) % 32)
	l = *(*int32)(unsafe.Add(b, uint32(d+k+e)))
	switch l {
	case 0, 2:
		goto a
	default:
	}
	n = l
	f = e + -4
	g = k + e + d + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o != 0 {
		n = o
		f = f + -4
		g = g + 4
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	i = 11164420
	goto d
f:
	m.StepsLeft = a
	return
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, i, j, k, e, f, d, l, g, n int32
	m.StepsLeft = c - 1
	b = Fn3221(m, l1)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i | 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		e = 6
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
		e = 262
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if l3 == f {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l3)))
		l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		if g&65280 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	}
	m.StepsLeft = c
	return b
}
func Fn400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, e, k, l, n, d, o int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if g&16 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if h != 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l + d
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8433300, c+d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + e
	*(*int32)(unsafe.Add(a, uint32(c))) = i + e
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8433216, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, g, e, h, i, b, j int32
	f = l0
	m.StepsLeft = c - 1
	d = Fn417(m, 16)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	if l1 == e {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		} else {
			b = 11252084
		}
	} else {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	m.StepsLeft = c
	return d
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, i, c, o, e, d, j, f, p, k, q, g, r, l int32
	h = l0
	n = l1
	i = int32(uint32(h)>>6) & 1020
	m.StepsLeft = a - 1
	c = Fn417(m, i+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(h)
	e = 0
	d = -1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if i == e {
			break
		}
		j = *(*int32)(unsafe.Add(b, uint32(l2)))
		*(*int32)(unsafe.Add(b, uint32(l2))) = j + 4
		f = *(*int32)(unsafe.Add(b, uint32(j)))
		*(*int32)(unsafe.Add(b, uint32(c+e+8))) = f
		if d != -1 {
			g = d
		} else {
			if f != 0 {
				p = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
				if p&65534 == 64 {
					k = 20
				} else {
					k = 4
				}
				q = *(*int32)(unsafe.Add(b, uint32(f+k)))
				g = q
			} else {
				g = -1
			}
		}
		e = e + 4
		d = g
		continue
		break
	}
	r = *(*int32)(unsafe.Add(b, _consts[2]))
	if d == -1 {
		l = r
	} else {
		l = d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = a
	return c
}
func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, n, g, o, i, p, j, k, l, q, r, s int32
	var t int32
	c = 0
	d = l1 + 12
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l5 == c {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = 2
f:
	m.StepsLeft = a - 1
	Fn5447(m, l0, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(i)+12))
	j = i
	k = g
	l = p
g:
	q = 8236
	*(*uint16)(unsafe.Add(b, uint32(j+l)+16)) = uint16(q)
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = k
a:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn451(m, l0, s, l3, l4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 1
	d = d + 4
	goto c
d:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = h + 2
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(f) < uint32(n) {
		j = e
		k = f
		l = h
		goto g
	}
	g = f
	goto f
b:
	m.StepsLeft = a
	return
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, G, H, g, I, h, J, r, i, K, k, c, s, t, u int32
	var v, l, w, x, y, n, z, A, L, d, e, o, B, p, N, q int32
	var O, C, P, D, E, F, Q, R, S int32
	j = l1 + 12
	f = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(G) <= uint32(f) {
		goto e
	}
	if f == 0 {
		goto f
	}
	if l3&3 == 0 {
		c = l3
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if H != 0 {
		goto g
	}
	e = l3 - l3
h:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == 0 {
		q = e
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(o)+12))
	p = B + e
	N = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(p) < uint32(N) {
		D = p
		E = o
		F = B
		goto j
	}
	q = p
i:
	m.StepsLeft = a - 1
	Fn5447(m, l0, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	P = *(*int32)(unsafe.Add(b, uint32(C)+12))
	D = q
	E = C
	F = P
j:
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, E+F+16, l3, e)
k:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = D
f:
	R = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn460(m, l0, R, 0, l2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	j = j + 4
	f = f + 1
	goto d
e:
	m.StepsLeft = a
	return
b:
	e = d - l3
	goto h
a:
	s = c + -5
	t = c + -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto l
	}
	y = v
	n = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if L != 0 {
		y = A
		n = n + z
		goto m
	}
	d = A
	goto b
g:
	g = l3 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	h = l3 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		d = h
		goto b
	}
	r = 3
	i = l3 + r
	if i&r == 0 {
		c = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		d = i
		goto b
	}
	k = l3 + 4
	if k&3 != 0 {
		d = k
		goto b
	}
	c = k
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn480(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, e, i, j, k, f, l, n, o int32
	d = 0
	*(*uint8)(unsafe.Add(b, _consts[3])) = uint8(d)
	c = *(*int32)(unsafe.Add(b, _consts[4]))
	if c == d {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	e = h + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, _consts[4])) = 0
c:
	m.StepsLeft = a - 1
	Fn97(m, 11164580)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn97(m, 11164616)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 11164596
	m.StepsLeft = a - 1
	Fn316(m, f, 87, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn313(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(b, _consts[5])) = 0
		o = 0
		*(*uint8)(unsafe.Add(b, _consts[6])) = uint8(o)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn498(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, i, b, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, f int32
	var L, g, e, N, O int32
	var P, Q, R, S, T, U, V int64
	_ = o
	h = m.G0
	d = h - 176
	m.G0 = d
	m.StepsLeft = c - 1
	Fn318(m, d, l0)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = d + 40
	j = 8
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = 20
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	P = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Q
	m.StepsLeft = c - 1
	Fn91(m, 11164580, 4)
	a = m.M
	c = m.StepsLeft
	R = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	m.StepsLeft = c - 1
	Fn91(m, 11164616, j)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	T = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = U
	m.StepsLeft = c - 1
	Fn312(m, 11164596)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	V = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(V, int64(32))
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	B = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int32)(unsafe.Add(a, _consts[22])) = u
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	m.StepsLeft = c - 1
	H = Fn490(m, d)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5335(m, 3, l0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = -1
b:
	m.StepsLeft = c - 1
	Fn326(m, d)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn483(m, d+40)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.G0 = d + 176
		m.StepsLeft = c
		return e
	}
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn477(m, l1)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	if f == 0 {
		e = 0
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, f)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = g
	e = g
	goto b
}
func Fn513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, f, k, l, n, g, o, p, h, i, q, r, d int32
	_, _ = k, q
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if l0 != 0 {
		goto b
	}
	f = 0
	k = 272
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn7238(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[35])) = f
	*(*int32)(unsafe.Add(a, _consts[34])) = f
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	g = -1
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c+12, c+8, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
c:
	m.StepsLeft = b
	return 0
d:
	q = 272
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn7238(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[35])) = i
	*(*int32)(unsafe.Add(a, _consts[34])) = h
	d = 0
	goto a
}
func Fn542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, n, r, s, E, F, G, d, H, j, I, k, J int32
	var l, K, o, e, t, u, v, w, p, x, y, z, q, A, B, L int32
	var f, C, N, O, P, Q, D int32
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g == 0 {
		goto g
	}
	h = base.I32_extend8_s(g)
	if h == 32 {
		goto h
	}
	if uint32(h+-14) < 4294967291 {
		goto i
	}
h:
	c = c + 1
	goto f
c:
	m.StepsLeft = a - 1
	P = Fn552(m, c, i, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = a
	return P
e:
	d = c + 1
	if d&3 == 0 {
		e = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H != 0 {
		goto j
	}
	C = d - d
k:
	m.StepsLeft = a - 1
	N = Fn552(m, d, C, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	m.StepsLeft = a
	return N
g:
	m.StepsLeft = a - 1
	F = Fn5425(m, 8581403)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	m.StepsLeft = a
	return F
i:
	if g == 34 {
		goto e
	}
	if g == 39 {
		goto e
	}
	i = 0
	n = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = n & 255
	if r == 0 {
		goto c
	}
	if r == 32 {
		goto c
	}
	if 4294967290 < uint32(base.I32_extend8_s(n)+-14) {
		goto c
	}
	s = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c+i+s))))
	i = i + s
	n = E
	goto l
d:
	m.StepsLeft = a
	return 0
b:
	C = f - d
	goto k
a:
	t = e + -5
	u = e + -4
m:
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
		goto m
	}
	z = w
	q = p
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if L != 0 {
		z = B
		q = q + A
		goto n
	}
	f = B
	goto b
j:
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if I == 0 {
		f = j
		goto b
	}
	D = 3
	k = c + D
	if k&D == 0 {
		e = k
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if J == 0 {
		f = k
		goto b
	}
	l = c + 4
	if l&3 == 0 {
		e = l
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if K == 0 {
		f = l
		goto b
	}
	o = c + 5
	if o&3 != 0 {
		f = o
		goto b
	}
	e = o
	goto a
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, g, j, k, l, n, o, f, p, q, h, r, s, d int32
	_ = n
	c = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	g = Fn2969(m, l0, l1, l2|32, l3, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn562(m, g, -1073741824, e+12, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != -1 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn2924(m, g, 3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l3 == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f == 0 {
		d = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if p&64 != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = q + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = h
	if h != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = c
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = s
	goto a
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, k, l, n, o, p, q, r, s, d int32
	var t, u int32
	_, _, _ = o, q, t
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	if l2&2 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 2
c:
	if l2&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn2828(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn2949(m, l0, c, -1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	o = Fn2924(m, n, 3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 3
d:
	m.StepsLeft = a - 1
	i = Fn593(m, 0, 2097152)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = i
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	q = Fn2924(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = 0
	m.StepsLeft = a - 1
	t = Fn2944(m, s, d, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn596(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	o := m.M
	var a, b, c, d, g, l, h, e, i, j int64
	var k, f, n int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 != 0 {
		goto b
	}
	k = 8643680
	if a != 0 {
		f = k
		goto a
	}
	if b == 0 {
		f = k
		goto a
	}
b:
	f = 8643744
a:
	c = 7
	d = 63
	g = a>>(uint(d)%64)&100 + a
	n = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(d)%64)&400+b)&65535, int32(100))
	l = int64(*(*int32)(unsafe.Add(o, uint32(f+base.I32_wrap_i64(l1)<<2))))
	h = base.I64_rem_s(l2+g+int64(uint64(g)>>2)-base.I64_extend_i32_u(n<<1)+l+6, c)
	e = h>>(uint(d)%64)&c + h
	if e == 0 {
		goto c
	}
	i = e
d:
	if l3 != 0 {
		goto e
	}
	j = e
f:
	return j
c:
	i = c
	goto d
e:
	j = i
	goto f
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, l, n, c, e, f, g, o, h int32
	if uint32(l1+-270) < 3 {
		goto a
	}
	d = l3&-8 + 24
	i = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if i != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn5420(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = j
	e = 150
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	g = c + 16
	if l3 == f {
		goto e
	}
	base.MemoryCopy(m, g, l2, l3)
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l3))) = uint8(o)
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	m.StepsLeft = b
	return
a:
	h = 273 - l1
	goto f
b:
	m.StepsLeft = b - 1
	l = Fn5415(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		e = 22
		goto d
	}
c:
	m.StepsLeft = b
	return
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, d, e, f, i, j, k, l, g int32
	h = m.G0
	a = h - 80
	m.G0 = a
	base.MemoryFill(m, a+12, int32(0), int32(68))
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	if l3 != 0 {
		d = 4
	} else {
		d = 1
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	if l5 != 0 {
		e = 4
	} else {
		e = 0
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(e)
	m.StepsLeft = c - 1
	f = Fn2933(m, l0, 7, 0, a+8)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	if f != 0 {
		g = f
	} else {
		if l5 == 0 {
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(a)+68))
			*(*int32)(unsafe.Add(b, uint32(l5))) = j
		}
		if l6 == 0 {
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(a)+76))
			*(*int32)(unsafe.Add(b, uint32(l6))) = k
		}
		l = *(*int32)(unsafe.Add(b, uint32(a)+72))
		g = l
	}
	m.G0 = a + 80
	m.StepsLeft = c
	return g
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, a, e, f, j, g, k, l, n, o, p, q, h int32
	d = 0
	i = m.G0
	a = i - 80
	m.G0 = a
	base.MemoryFill(m, a+12, d, int32(68))
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = l1
	if l6 != 0 {
		e = 2
	} else {
		e = d
	}
	f = 0
	j = e | base.B2i32(l4 != f)
	*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(j)
	g = 7
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	m.StepsLeft = c - 1
	k = Fn2933(m, l0, g, f, a+8)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = c
		return 0
	}
	if k != 0 {
		h = -1
	} else {
		if l4 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(b, uint32(a)+56))
			*(*int32)(unsafe.Add(b, uint32(l4))) = n
			o = *(*int32)(unsafe.Add(b, uint32(a)+60))
			*(*int32)(unsafe.Add(b, uint32(l5))) = o
		}
		if l6 == 0 {
		} else {
			p = *(*int32)(unsafe.Add(b, uint32(a)+64))
			*(*int32)(unsafe.Add(b, uint32(l6))) = p
		}
		q = *(*int32)(unsafe.Add(b, uint32(a)+72))
		h = q
	}
	m.G0 = a + 80
	m.StepsLeft = c
	return h
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, i, f, j, d, g, k, l, n, e int32
	h = m.G0
	a = h - 80
	m.G0 = a
	if l3&1 != 0 {
		goto d
	}
	if l4 == 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i == 0 {
		goto a
	}
	f = 0
	m.StepsLeft = c - 1
	Fn6840(m, f, 2, 8462708, f)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = -1
c:
	m.G0 = a + 80
	m.StepsLeft = c
	return e
a:
	d = 0
	base.MemoryFill(m, a+12, d, int32(68))
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = l1
	g = 8
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
	*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(base.B2i32(l4 != d))
	m.StepsLeft = c - 1
	k = Fn2933(m, l0, 7, d, a+g)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		e = -1
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+72))
	e = n
	goto c
b:
	m.StepsLeft = c
	return 0
}
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, f, k, l, n, o, p, g, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[37]))
	if d != 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn5393(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = e
	f = 0
	k = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	Fn5199(m, e, k+1, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	Fn5260(m, n, 11164924, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[37]))
	g = p
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	q = Fn5225(m, g, l0, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = c + 16
	if q != 0 {
		goto c
	}
	h = -1
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	h = 0
	goto d
}
func Fn767(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, B, C, f, D, g, E, l, h, F, i, d, n, o int32
	var p, q, j, r, s, t, k, u, v, G, e, w, x, y, H int32
	z = m.G0
	c = z - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(b, _consts[39]))
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn750(m, 8573361, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
e:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	if l1&3 == 0 {
		d = l1
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if C != 0 {
		goto f
	}
	w = l1 - l1
g:
	x = 8570557
	*(*int32)(unsafe.Add(b, uint32(c+32))) = x
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = x
	y = base.I32_div_s(74-w, int32(2))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = y
	m.StepsLeft = a - 1
	Fn750(m, 8572761, c+16)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
b:
	w = e - l1
	goto g
a:
	n = d + -5
	o = d + -4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto h
	}
	t = q
	k = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	G = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if G != 0 {
		t = v
		k = k + u
		goto i
	}
	e = v
	goto b
f:
	f = l1 + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if D == 0 {
		e = f
		goto b
	}
	g = l1 + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if E == 0 {
		e = g
		goto b
	}
	l = 3
	h = l1 + l
	if h&l == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		e = h
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
	goto a
}
func Fn777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, n, v, w, o, c, p, f, x, y, z, A, i, j, B, C int32
	var O, D, P, q, g, r, E, F, s, d, t, h, G, H, I, J int32
	var k, l, K, L, Q, N, R, u int32
	e = 9164048
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if n != 0 {
		goto d
	}
	q = -1
e:
	g = 9164048
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	if r != 0 {
		goto g
	}
	u = -1
h:
	m.StepsLeft = a
	return base.B2i32(u < q) - base.B2i32(q < u)
i:
	e = e + 12
	goto c
d:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e+4))))
	if v != 0 {
		goto j
	}
	D = 0
k:
	if D != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(b, uint32(e+8)))
	q = P
	goto e
j:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w != 0 {
		goto l
	}
	B = n
	C = 0
m:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	D = C - O
	goto k
l:
	o = l0 + 1
	c = n
	p = v + -1
	f = w
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f&255 != x {
		i = c
		j = f
		goto a
	}
	if x == 0 {
		i = c
		j = f
		goto a
	}
	if p == 0 {
		i = c
		j = f
		goto a
	}
	y = 1
	z = c + y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if A != 0 {
		o = o + y
		c = z
		p = p + -1
		f = A
		goto n
	}
	i = z
	j = 0
a:
	B = i
	C = j & 255
	goto m
o:
	g = g + 12
	goto f
g:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g+4))))
	if E != 0 {
		goto p
	}
	N = 0
q:
	if N != 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(b, uint32(g+8)))
	u = R
	goto h
p:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if F != 0 {
		goto r
	}
	K = r
	L = 0
s:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	N = L - Q
	goto q
r:
	s = l1 + 1
	d = r
	t = E + -1
	h = F
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h&255 != G {
		k = d
		l = h
		goto b
	}
	if G == 0 {
		k = d
		l = h
		goto b
	}
	if t == 0 {
		k = d
		l = h
		goto b
	}
	H = 1
	I = d + H
	J = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if J != 0 {
		s = s + H
		d = I
		t = t + -1
		h = J
		goto t
	}
	k = I
	l = 0
b:
	K = k
	L = l & 255
	goto s
}
func Fn802(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, x, q, r, d, y, g, e, f, h, i, s, j, k int32
	var l, z, A, t, u, v, n, B, w, C int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o + c
	x = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if !(25 < uint32((x&223+-65)&255)) {
		q = 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = p + q
		c = c + q
		goto c
	}
	r = 1
	m.StepsLeft = a - 1
	d = Fn5424(m, r, c+r)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, d, o, c)
d:
	g = 0
	e = 9183840
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn7221(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn7221(m, f)
	b = m.M
	a = m.StepsLeft
	if d != f {
		goto g
	}
	n = 0
b:
	if n != 0 {
		w = g
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(e+8)))
	w = B
h:
	g = w
	e = e + 12
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
g:
	if uint32(h) < uint32(i) {
		goto i
	}
	s = i
j:
	j = d
	k = f
	l = s
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	t = 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[40]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[40]))))
	if u == v {
		j = j + t
		k = k + t
		l = l + -1
		goto k
	}
	n = u - v
	goto b
i:
	s = h
	goto j
l:
	n = h - i
	goto b
}
func Fn808(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1970
	}
	c = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if d != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if e != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if f != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if g != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if h != -9999999 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	}
	return
}
func Fn825(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, g, e, h, i, l, n int32
	var f, j, o int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 246 <= uint32((d+-58)&255) {
		goto a
	}
	switch d + -43 {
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
	g = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	c = g
	goto b
a:
	e = c + 1
	h = d
	f = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h & 255
	switch i + -43 {
	case 0, 2:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	o = Fn826(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	m.StepsLeft = a
	return o * f
d:
	m.StepsLeft = a
	return -9999999
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if i == 45 {
		goto h
	}
	j = f
i:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	e = e + 1
	h = l
	f = j
	goto e
h:
	j = 0 - f
	goto i
g:
	m.StepsLeft = a
	return 0
}
func Fn854(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, f, n, d, o, p, g, q, h, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn852(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3222(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = -12
	l = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	*(*int32)(unsafe.Add(a, uint32(c+e))) = l
	f = -7
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = d
b:
	g = -8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(q)
	h = *(*int32)(unsafe.Add(a, uint32(l0+-16)))
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn649(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = r
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, n, o, p, q, i, r, c, s, g, t, u, v int32
	var h, w, x, y, z, j, A, e int32
	var B int64
	d = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch l + -3 {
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
a:
	g = c
e:
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	t = Fn3169(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	e = t
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
m:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-8))))
	if v != 0 {
		goto n
	}
	e = base.B2i32(l2 == 2)
	goto d
b:
	g = 1
	goto e
l:
	m.StepsLeft = a - 1
	s = Fn7207(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	g = base.B2i32(s == 0)
	goto e
k:
	i = 16
	m.StepsLeft = a - 1
	r = Fn7207(m, l1+i, 8481339, i)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(r == 0)
	goto a
j:
	m.StepsLeft = a - 1
	q = Fn7207(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto b
	}
	c = d
	goto a
i:
	B = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if B == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	p = Fn7207(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	c = d
	goto a
h:
	m.StepsLeft = a - 1
	o = Fn7207(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	n = Fn7207(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		c = d
		goto a
	}
	goto b
c:
	m.StepsLeft = a
	return 0
n:
	if l2 == 2 {
		e = 1
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn871(m, l0, l1, 3, l3, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if l2 != 1 {
		goto o
	}
	m.StepsLeft = a - 1
	x = Fn5140(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	j = x
p:
	m.StepsLeft = a - 1
	Fn5095(m, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	e = j
	goto d
o:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	j = base.B2i32(z != 1)
	goto p
}
func Fn919(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, c, i, q, j, k, r, s, d, h, e, t int32
	var u, v, w, l, x int32
	m.StepsLeft = a - 1
	f = Fn3115(m, l1)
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
	if q&4 == 0 {
		goto f
	}
	d = c
	h = c + 16
	e = i
c:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn5225(m, l0, e, d)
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
	g = g + -1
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
	goto c
}
func Fn938(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, h, i, j, k, e, l, n, o, p, q, r, d, s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if i == 8 {
		goto b
	}
	e = f
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, h, e, 8526423, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn939(m, o, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn941(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, h, i, j, k, e, l, n, o, p, q, r, d, s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if i == 8 {
		goto b
	}
	e = f
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, h, e, 8526423, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn942(m, o, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn942(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, f, j, k, c, l, n, o, d, p, q, h, r, s, t int32
	var u, v, w, i, x, y int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = g + -8
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	Fn908(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+-8))))
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, n)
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
c:
	d = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+96))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if q == 0 {
		goto e
	}
d:
	h = 0
	m.StepsLeft = a - 1
	Fn6840(m, h, 2, 8452978, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(c+-12)))
	if s != 2 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn821(m, f, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
g:
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn644(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = i
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	v = Fn818(m, f, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = v
	goto g
}
func Fn947(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, h, i, j, k, e, l, n, o, p, q, r, d, s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if i == 8 {
		goto b
	}
	e = f
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, h, e, 8526423, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn948(m, o, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn960(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if i == 8 {
		goto b
	}
	e = f
c:
	m.StepsLeft = c - 1
	k = Fn3463(m, h, e, 8466372, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn961(m, n, o)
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
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn984(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, n, f, o, d, g, p, h, i, j, k, q, r, s int32
	var t, u, v, w int32
	_ = t
	l = m.G0
	c = l - 16
	m.G0 = c
	e = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n == e {
		goto b
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	h = d
	i = d
	j = e
	k = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, j, h, 0, i, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	s = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	t = Fn3473(m, l1, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = v + -16
	m.StepsLeft = a - 1
	Fn985(m, c+12, r)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
b:
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto e
	}
	h = 1
	i = 6
	j = 9
	k = g
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn998(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, c, n, o, p, q, r, s, t, e, f, u, v, g int32
	var h, w, x, y, z, i, j, A int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = d + -32
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn908(m, o)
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
	q = *(*int32)(unsafe.Add(a, uint32(d+-28)))
	m.StepsLeft = b - 1
	r = Fn3473(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t + -8
	m.StepsLeft = b - 1
	f = Fn643(m)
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
	if h == 0 {
		i = g
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn5425(m, h)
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
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = j
e:
	m.StepsLeft = b
	return
}
func Fn999(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, n, o, p, q, r, d, f, s, t, g, h, u int32
	var v, w, x, i, j, y int32
	_ = p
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
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e + -20
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	m.StepsLeft = b - 1
	p = Fn3473(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = r + -8
	m.StepsLeft = b - 1
	f = Fn643(m)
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
	if h == 0 {
		i = g
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn5425(m, h)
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
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = j
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn1012(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, e, n, c, f, o, g, h, i, j, p, q, r, s, t int32
	var u, v, w, k, x int32
	_ = s
	d = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l == d {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	g = c
	h = c
	i = d
	j = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, i, g, 0, h, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	s = Fn3473(m, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	v = Fn1013(m, u+-32, q)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	k = 0
	m.StepsLeft = a - 1
	Fn5351(m, k, 8409563, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 7 {
		goto d
	}
	g = 1
	h = 6
	i = 9
	j = f
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, f, g, p, h, d, q, i, j, r, k, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l1 + 16
	f = *(*int32)(unsafe.Add(b, _consts[45]))
	if f != 0 {
		g = f
		goto b
	}
	g = 9004296
b:
	p = m.G0
	h = 16
	d = p - h
	m.G0 = d
	m.StepsLeft = a - 1
	q = Fn626(m, d+12, e, g)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + h
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	i = *(*int32)(unsafe.Add(b, _consts[46]))
	if i != 0 {
		goto c
	}
	j = 8533576
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8512256, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	n = -1
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
a:
	k = 0
	if l1 != 0 {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = l
	n = k
	goto f
c:
	j = i
	goto d
e:
	m.StepsLeft = a
	return 0
g:
	l = l1 + 16
	goto h
}
func Fn1028(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, e, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _ = k, o
	f = m.G0
	d = f - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = c + -24
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	m.StepsLeft = a - 1
	Fn1029(m, g, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(j) < 1073741824 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn121(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	r = *(*int32)(unsafe.Add(b, uint32(c+-28)))
	m.StepsLeft = a - 1
	Fn1016(m, q, r, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = u + 1
	m.StepsLeft = a - 1
	Fn1024(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.G0 = d + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn3113(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1076(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var D, i, p, E, q, F, j, k, G, r, H, I, s, t, u, v int32
	var J, w, g, h, x int32
	var e, f, b, l, c, y, z, K, L, A, B, n, o float64
	var C int64
	D = m.G0
	i = D - 16
	m.G0 = i
	p = 1
	E = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	if E == p {
		goto f
	}
	q = 1
	m.StepsLeft = a - 1
	Fn3420(m, q, q)
	d = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	j = 0
	s = j
	t = j
	u = p
	v = j
g:
	m.StepsLeft = a - 1
	Fn3421(m, u, s, 0, t, v)
	d = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
h:
	m.G0 = i + 16
	m.StepsLeft = a
	return
d:
	e = *(*float64)(unsafe.Add(d, uint32(w)))
	*(*int32)(unsafe.Add(d, uint32(l1)+8)) = 5
	C = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if uint32(g) < 1141899264 {
		goto i
	}
	if base.F64_ne(e, e) != 0 {
		n = e
		goto c
	}
	o = base.F64_copysign(float64(1.5707963267948966), e)
e:
	*(*float64)(unsafe.Add(d, uint32(l1))) = o
	goto h
j:
	w = i + 8
	goto d
f:
	k = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+56)))
	if G == 5 {
		w = k
		goto d
	}
	r = 1
	m.StepsLeft = a - 1
	H = Fn3449(m, k, i+8, r)
	d = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto j
	}
	s = r
	t = 20
	u = 9
	v = k
	goto g
b:
	m.StepsLeft = a
	return
c:
	o = n
	goto e
i:
	if 1071382527 < uint32(g) {
		goto k
	}
	if 1044381696 <= uint32(g) {
		b = e
		h = -1
		goto a
	}
	n = e
	goto c
a:
	l = base.F64_mul(b, b)
	c = base.F64_mul(l, l)
	y = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	z = base.F64_mul(l, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(g) {
		goto l
	}
	o = base.F64_sub(b, base.F64_mul(b, base.F64_add(y, z)))
	goto e
k:
	f = base.F64_abs(e)
	if 1072889855 < uint32(g) {
		goto m
	}
	if 1072037887 < uint32(g) {
		goto n
	}
	b = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	h = 0
	goto a
m:
	if 1073971199 < uint32(g) {
		goto o
	}
	b = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	h = 2
	goto a
n:
	b = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
	h = 1
	goto a
o:
	b = base.F64_div(float64(-1), f)
	h = 3
	goto a
l:
	x = h << 3
	K = *(*float64)(unsafe.Add(d, uint32(x)+uint32(_consts[47])))
	L = *(*float64)(unsafe.Add(d, uint32(x)+uint32(_consts[48])))
	A = base.F64_sub(K, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(y, z)), L), b))
	if C < 0 {
		goto p
	}
	B = A
q:
	n = B
	goto c
p:
	B = base.F64_neg(A)
	goto q
}
func Fn1078(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, l, w, n, x, f, g, y, o, z, A, p, q, r, s int32
	var B, t int32
	var h, e, i, c, C, u, j float64
	var k int64
	v = m.G0
	d = v - 16
	m.G0 = d
	l = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w == l {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	p = f
	q = f
	r = l
	s = f
f:
	m.StepsLeft = a - 1
	Fn3421(m, r, p, 0, q, s)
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
	h = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	e = base.F64_copysign(float64(0.5), h)
	i = base.F64_abs(h)
	k = base.I64_reinterpret_f64(i)
	if 4649454526309335039 < uint64(k) {
		goto h
	}
	m.StepsLeft = a - 1
	c = Fn7117(m, i)
	b = m.M
	a = m.StepsLeft
	if 4607182418800017407 < uint64(k) {
		goto i
	}
	if uint64(k) < 4490088828488384512 {
		u = h
		goto c
	}
	j = base.F64_mul(e, base.F64_sub(base.F64_add(c, c), base.F64_div(base.F64_mul(c, c), base.F64_add(c, float64(1)))))
d:
	*(*float64)(unsafe.Add(b, uint32(l1))) = j
	goto g
j:
	t = d + 8
	goto b
e:
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 5 {
		t = g
		goto b
	}
	o = 1
	m.StepsLeft = a - 1
	z = Fn3449(m, g, d+8, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	p = o
	q = 20
	r = 9
	s = g
	goto f
a:
	m.StepsLeft = a
	return
c:
	j = u
	goto d
h:
	m.StepsLeft = a - 1
	C = Fn7110(m, i)
	b = m.M
	a = m.StepsLeft
	u = base.F64_mul(base.F64_add(e, e), C)
	goto c
i:
	j = base.F64_mul(e, base.F64_add(c, base.F64_div(c, base.F64_add(c, float64(1)))))
	goto d
}
func Fn1079(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, j, x, k, y, e, f, z, l, A, B, n, o, p, q int32
	var C, r int32
	var D, d, g, s, t, u, E, v, h float64
	var i int64
	w = m.G0
	c = w - 16
	m.G0 = c
	j = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x == j {
		goto e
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
	e = 0
	n = e
	o = e
	p = j
	q = e
f:
	m.StepsLeft = a - 1
	Fn3421(m, p, n, 0, o, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	D = *(*float64)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	d = base.F64_abs(D)
	i = base.I64_reinterpret_f64(d)
	if 4604418530035630079 < uint64(i) {
		goto h
	}
	if uint64(i) < 4490088828488384512 {
		v = float64(1)
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn7117(m, d)
	b = m.M
	a = m.StepsLeft
	s = float64(1)
	t = base.F64_add(g, s)
	h = base.F64_add(base.F64_div(base.F64_mul(g, g), base.F64_add(t, t)), s)
d:
	*(*float64)(unsafe.Add(b, uint32(l1))) = h
	goto g
i:
	r = c + 8
	goto b
e:
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 5 {
		r = f
		goto b
	}
	l = 1
	m.StepsLeft = a - 1
	A = Fn3449(m, f, c+8, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	n = l
	o = 20
	p = 9
	q = f
	goto f
a:
	m.StepsLeft = a
	return
c:
	h = v
	goto d
h:
	if !(4649454526309335039 < uint64(i)) {
		m.StepsLeft = a - 1
		u = Fn7115(m, d)
		b = m.M
		a = m.StepsLeft
		h = base.F64_mul(base.F64_add(u, base.F64_div(float64(1), u)), float64(0.5))
		goto d
	}
	m.StepsLeft = a - 1
	E = Fn7110(m, d)
	b = m.M
	a = m.StepsLeft
	v = E
	goto c
}
func Fn1080(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, i, x, j, y, g, h, z, k, A, B, l, n, o, p int32
	var C, q int32
	var r, c, s, D, t, u, d, v float64
	var f int64
	w = m.G0
	e = w - 16
	m.G0 = e
	i = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x == i {
		goto d
	}
	j = 1
	m.StepsLeft = a - 1
	Fn3420(m, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = 0
	l = g
	n = g
	o = i
	p = g
e:
	m.StepsLeft = a - 1
	Fn3421(m, o, l, 0, n, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	r = *(*float64)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	c = base.F64_abs(r)
	f = base.I64_reinterpret_f64(c)
	if uint64(f) < 4603122931675955200 {
		goto g
	}
	if uint64(f) < 4626322721511309312 {
		goto h
	}
	d = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), c), float64(1))
a:
	if base.I64_reinterpret_f64(r) < 0 {
		goto i
	}
	v = d
j:
	*(*float64)(unsafe.Add(b, uint32(l1))) = v
	goto f
k:
	q = e + 8
	goto c
d:
	h = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 5 {
		q = h
		goto c
	}
	k = 1
	m.StepsLeft = a - 1
	A = Fn3449(m, h, e+8, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto k
	}
	l = k
	n = 20
	o = 9
	p = h
	goto e
b:
	m.StepsLeft = a
	return
g:
	if uint64(f) < 4598272728187797504 {
		goto l
	}
	m.StepsLeft = a - 1
	t = Fn7117(m, base.F64_add(c, c))
	b = m.M
	a = m.StepsLeft
	d = base.F64_div(t, base.F64_add(t, float64(2)))
	goto a
h:
	s = float64(2)
	m.StepsLeft = a - 1
	D = Fn7117(m, base.F64_add(c, c))
	b = m.M
	a = m.StepsLeft
	d = base.F64_sub(float64(1), base.F64_div(s, base.F64_add(D, s)))
	goto a
l:
	if uint64(f) < 4503599627370496 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn7117(m, base.F64_mul(c, float64(-2)))
	b = m.M
	a = m.StepsLeft
	d = base.F64_div(base.F64_neg(u), base.F64_add(u, float64(2)))
	goto a
i:
	v = base.F64_neg(d)
	goto j
}
func Fn1081(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, f, j, y, k, z, g, h, A, l, B, C, n, o, p, q int32
	var D, r, i int32
	var c, d, E, s, F, t, u, G, e, v float64
	var w int64
	x = m.G0
	f = x - 16
	m.G0 = f
	j = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y == j {
		goto d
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
e:
	m.StepsLeft = a - 1
	Fn3421(m, p, n, 0, o, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	c = *(*float64)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	d = base.F64_abs(c)
	w = base.I64_reinterpret_f64(c)
	i = base.I32_wrap_i64(int64(uint64(w)>>52)) & 2047
	if uint32(i) < 1049 {
		goto g
	}
	m.StepsLeft = a - 1
	E = Fn7124(m, d)
	b = m.M
	a = m.StepsLeft
	e = base.F64_add(E, float64(0.6931471805599453))
b:
	if w < 0 {
		goto h
	}
	v = e
i:
	*(*float64)(unsafe.Add(b, uint32(l1))) = v
	goto f
j:
	r = f + 8
	goto c
d:
	h = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 5 {
		r = h
		goto c
	}
	l = 1
	m.StepsLeft = a - 1
	B = Fn3449(m, h, f+8, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
	n = l
	o = 20
	p = 9
	q = h
	goto e
a:
	m.StepsLeft = a
	return
g:
	if !(uint32(i) < 1024) {
		s = float64(1)
		m.StepsLeft = a - 1
		F = Fn7124(m, base.F64_add(base.F64_add(d, d), base.F64_div(s, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), s))))))
		b = m.M
		a = m.StepsLeft
		e = F
		goto b
	}
	if uint32(i) < 997 {
		e = d
		goto b
	}
	t = base.F64_mul(c, c)
	u = float64(1)
	m.StepsLeft = a - 1
	G = Fn7126(m, base.F64_add(d, base.F64_div(t, base.F64_add(base.F64_sqrt(base.F64_add(t, u)), u))))
	b = m.M
	a = m.StepsLeft
	e = G
	goto b
h:
	v = base.F64_neg(e)
	goto i
}
func Fn1082(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, e, i, u, j, v, f, g, w, k, x, y, l, n, o, p int32
	var z, q, r int32
	var c, d, A, s, B, C, h float64
	t = m.G0
	e = t - 16
	m.G0 = e
	i = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u == i {
		goto d
	}
	j = 1
	m.StepsLeft = a - 1
	Fn3420(m, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	l = f
	n = f
	o = i
	p = f
e:
	m.StepsLeft = a - 1
	Fn3421(m, o, l, 0, n, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	c = *(*float64)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	r = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & 2047
	if 1023 < uint32(r) {
		goto g
	}
	d = base.F64_add(c, float64(-1))
	m.StepsLeft = a - 1
	A = Fn7126(m, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), base.F64_add(d, d)))))
	b = m.M
	a = m.StepsLeft
	h = A
c:
	*(*float64)(unsafe.Add(b, uint32(l1))) = h
	goto f
h:
	q = e + 8
	goto b
d:
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 5 {
		q = g
		goto b
	}
	k = 1
	m.StepsLeft = a - 1
	x = Fn3449(m, g, e+8, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	l = k
	n = 20
	o = 9
	p = g
	goto e
a:
	m.StepsLeft = a
	return
g:
	if !(1048 < uint32(r)) {
		s = float64(-1)
		m.StepsLeft = a - 1
		B = Fn7124(m, base.F64_add(base.F64_add(c, c), base.F64_div(s, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), s))))))
		b = m.M
		a = m.StepsLeft
		h = B
		goto c
	}
	m.StepsLeft = a - 1
	C = Fn7124(m, c)
	b = m.M
	a = m.StepsLeft
	h = base.F64_add(C, float64(0.6931471805599453))
	goto c
}
func Fn1083(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, d, h, y, i, z, e, f, A, j, B, C, k, l, n, o int32
	var D, p, q int32
	var r, c, s, t, u, E, g, v float64
	var w int64
	x = m.G0
	d = x - 16
	m.G0 = d
	h = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y == h {
		goto c
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	k = e
	l = e
	n = h
	o = e
d:
	m.StepsLeft = a - 1
	Fn3421(m, n, k, 0, l, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	r = *(*float64)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	c = base.F64_abs(r)
	w = base.I64_reinterpret_f64(r)
	q = base.I32_wrap_i64(int64(uint64(w)>>52)) & 2047
	if 1021 < uint32(q) {
		goto f
	}
	if uint32(q) < 991 {
		g = c
		goto g
	}
	s = base.F64_add(c, c)
	u = base.F64_add(s, base.F64_div(base.F64_mul(c, s), base.F64_sub(float64(1), c)))
h:
	m.StepsLeft = a - 1
	E = Fn7126(m, u)
	b = m.M
	a = m.StepsLeft
	g = base.F64_mul(E, float64(0.5))
g:
	if w < 0 {
		goto i
	}
	v = g
j:
	*(*float64)(unsafe.Add(b, uint32(l1))) = v
	goto e
k:
	p = d + 8
	goto b
c:
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 5 {
		p = f
		goto b
	}
	j = 1
	m.StepsLeft = a - 1
	B = Fn3449(m, f, d+8, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	k = j
	l = 20
	n = 9
	o = f
	goto d
a:
	m.StepsLeft = a
	return
f:
	t = base.F64_div(c, base.F64_sub(float64(1), c))
	u = base.F64_add(t, t)
	goto h
i:
	v = base.F64_neg(g)
	goto j
}
func Fn1086(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, t, u, i, j, k, l int32
	var v, n, o int32
	var w float64
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	i = d
	j = d
	k = f
	l = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, i, 0, j, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	w = *(*float64)(unsafe.Add(b, uint32(n)))
	if base.F64_eq(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	o = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	goto e
h:
	n = c + 8
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 5 {
		n = e
		goto b
	}
	h = 1
	m.StepsLeft = a - 1
	t = Fn3449(m, e, c+8, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	i = h
	j = 20
	k = 9
	l = e
	goto d
a:
	m.StepsLeft = a
	return
f:
	o = 3
	goto g
}
func Fn1087(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, d, e, t, h, u, v, i, j, k, l int32
	var w, n, o int32
	var p float64
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	i = d
	j = d
	k = f
	l = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, i, 0, j, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	p = *(*float64)(unsafe.Add(b, uint32(n)))
	if base.F64_ne(p, p) != 0 {
		goto f
	}
	o = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	goto e
h:
	n = c + 8
	goto b
c:
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 5 {
		n = e
		goto b
	}
	h = 1
	m.StepsLeft = a - 1
	u = Fn3449(m, e, c+8, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	i = h
	j = 20
	k = 9
	l = e
	goto d
a:
	m.StepsLeft = a
	return
f:
	o = 3
	goto g
}
func Fn1089(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f, n, E, o, F, h, i, G, p, H, I, q, r, s, t int32
	var J, u, d, v, K, w int32
	var g, L, N, O, x, y, z, P, Q, e, j, R, S, T, U, V float64
	var A, W, B, c float64
	var k, l, X, C int64
	_ = K
	D = m.G0
	f = D - 16
	m.G0 = f
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == n {
		goto d
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	h = 0
	q = h
	r = h
	s = n
	t = h
e:
	m.StepsLeft = b - 1
	Fn3421(m, s, q, 0, r, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	g = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	k = base.I64_reinterpret_f64(g)
	d = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if 63 <= uint32(d+-969) {
		goto g
	}
	v = d
h:
	K = 0
	O = *(*float64)(unsafe.Add(a, _consts[49]))
	x = *(*float64)(unsafe.Add(a, _consts[50]))
	y = base.F64_add(base.F64_mul(g, O), x)
	z = base.F64_sub(y, x)
	P = *(*float64)(unsafe.Add(a, _consts[51]))
	Q = *(*float64)(unsafe.Add(a, _consts[52]))
	e = base.F64_add(base.F64_mul(z, P), base.F64_add(base.F64_mul(z, Q), g))
	j = base.F64_mul(e, e)
	R = *(*float64)(unsafe.Add(a, _consts[53]))
	S = *(*float64)(unsafe.Add(a, _consts[54]))
	T = *(*float64)(unsafe.Add(a, _consts[55]))
	U = *(*float64)(unsafe.Add(a, _consts[56]))
	l = base.I64_reinterpret_f64(y)
	w = base.I32_wrap_i64(l) << 4 & 2032
	V = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	A = base.F64_add(base.F64_mul(base.F64_mul(j, j), base.F64_add(base.F64_mul(e, R), S)), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(e, T), U)), base.F64_add(V, e)))
	X = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	C = X + l<<45
	if v != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	W = Fn7116(m, A, C, l)
	a = m.M
	b = m.StepsLeft
	c = W
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	goto f
j:
	u = f + 8
	goto c
d:
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 5 {
		u = i
		goto c
	}
	p = 1
	m.StepsLeft = b - 1
	H = Fn3449(m, i, f+8, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto j
	}
	q = p
	r = 20
	s = 9
	t = i
	goto e
b:
	m.StepsLeft = b
	return
g:
	if !(969 <= uint32(d)) {
		c = float64(1)
		goto a
	}
	if uint32(d) < 1033 {
		v = 0
		goto h
	}
	if k == -4503599627370496 {
		c = float64(0)
		goto a
	}
	if d == 2047 {
		c = base.F64_add(g, float64(1))
		goto a
	}
	if !(-1 < k) {
		m.StepsLeft = b - 1
		L = Fn7113(m, 0)
		a = m.M
		b = m.StepsLeft
		c = L
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn7114(m, 0)
	a = m.M
	b = m.StepsLeft
	c = N
	goto a
i:
	B = base.F64_reinterpret_i64(C)
	c = base.F64_add(base.F64_mul(B, A), B)
	goto a
}
func Fn1090(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g := m.M
	var P, i, u, Q, v, R, n, o, S, w, T, U, x, y, z, A int32
	var V, B, j, C, p, d int32
	var b, D, k, l, E, a, q, F, e, G, H, I, h, J, K, r float64
	var L, N, O, s, f float64
	var t int64
	P = m.G0
	i = P - 16
	m.G0 = i
	u = 1
	Q = *(*int32)(unsafe.Add(g, uint32(l0)+28))
	if Q == u {
		goto h
	}
	v = 1
	m.StepsLeft = c - 1
	Fn3420(m, v, v)
	g = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	n = 0
	x = n
	y = n
	z = u
	A = n
i:
	m.StepsLeft = c - 1
	Fn3421(m, z, x, 0, y, A)
	g = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
j:
	m.G0 = i + 16
	m.StepsLeft = c
	return
e:
	b = *(*float64)(unsafe.Add(g, uint32(B)))
	*(*int32)(unsafe.Add(g, uint32(l1)+8)) = 5
	t = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if uint32(j) < 1078159482 {
		goto k
	}
	if base.F64_ne(b, b) != 0 {
		s = b
		goto c
	}
	if 0 <= t {
		goto l
	}
	f = float64(-1)
a:
	*(*float64)(unsafe.Add(g, uint32(l1))) = f
	goto j
m:
	B = i + 8
	goto e
h:
	o = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+56)))
	if S == 5 {
		B = o
		goto e
	}
	w = 1
	m.StepsLeft = c - 1
	T = Fn3449(m, o, i+8, w)
	g = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto m
	}
	x = w
	y = 20
	z = 9
	A = o
	goto i
b:
	m.StepsLeft = c
	return
c:
	f = s
	goto a
f:
	F = base.F64_mul(a, float64(0.5))
	e = base.F64_mul(a, F)
	G = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	H = base.F64_sub(float64(3), base.F64_mul(G, F))
	I = base.F64_mul(e, base.F64_div(base.F64_sub(G, H), base.F64_sub(float64(6), base.F64_mul(a, H))))
	if d != 0 {
		goto n
	}
	f = base.F64_sub(a, base.F64_sub(base.F64_mul(a, I), e))
	goto a
o:
	if uint32(j) < 1016070144 {
		s = b
		goto c
	}
	a = b
	d = 0
	q = float64(0)
	goto f
d:
	E = base.F64_sub(k, l)
	a = E
	d = p
	q = base.F64_sub(base.F64_sub(k, E), l)
	goto f
g:
	C = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	D = base.F64_convert_i32_s(C)
	p = C
	k = base.F64_add(b, base.F64_mul(D, float64(-0.6931471803691238)))
	l = base.F64_mul(D, float64(1.9082149292705877e-10))
	goto d
k:
	if uint32(j) < 1071001155 {
		goto o
	}
	if 1072734897 < uint32(j) {
		goto g
	}
	if t < 0 {
		goto p
	}
	p = 1
	k = base.F64_add(b, float64(-0.6931471803691238))
	l = float64(1.9082149292705877e-10)
	goto d
l:
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto g
	}
	f = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
p:
	p = -1
	k = base.F64_add(b, float64(0.6931471803691238))
	l = float64(-1.9082149292705877e-10)
	goto d
n:
	h = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(I, q)), q), e)
	switch d + 1 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	K = base.F64_reinterpret_i64(base.I64_extend_i32_u(d+1023) << 52)
	if uint32(d) < 57 {
		goto s
	}
	r = base.F64_add(base.F64_sub(a, h), float64(1))
	if d == 1024 {
		goto t
	}
	L = base.F64_mul(r, K)
u:
	f = base.F64_add(L, float64(-1))
	goto a
r:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto v
	}
	f = base.F64_mul(base.F64_sub(h, base.F64_add(a, float64(0.5))), float64(-2))
	goto a
q:
	f = base.F64_add(base.F64_mul(base.F64_sub(a, h), float64(0.5)), float64(-0.5))
	goto a
v:
	J = base.F64_sub(a, h)
	f = base.F64_add(base.F64_add(J, J), float64(1))
	goto a
s:
	N = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-d) << 52)
	if 19 < uint32(d) {
		goto w
	}
	O = base.F64_add(base.F64_sub(float64(1), N), base.F64_sub(a, h))
x:
	s = base.F64_mul(O, K)
	goto c
t:
	L = base.F64_mul(base.F64_add(r, r), float64(8.98846567431158e+307))
	goto u
w:
	O = base.F64_add(base.F64_sub(a, base.F64_add(h, N)), float64(1))
	goto x
}
func Fn1091(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var F, g, p, G, q, H, k, l, I, r, J, K, s, t, u, v int32
	var L, w, h int32
	var b, i, x, y, z, d, A, B, n, C, o, e, D, j float64
	var f, E int64
	F = m.G0
	g = F - 16
	m.G0 = g
	p = 1
	G = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if G == p {
		goto g
	}
	q = 1
	m.StepsLeft = a - 1
	Fn3420(m, q, q)
	c = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	s = k
	t = k
	u = p
	v = k
h:
	m.StepsLeft = a - 1
	Fn3421(m, u, s, 0, t, v)
	c = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	m.G0 = g + 16
	m.StepsLeft = a
	return
c:
	b = *(*float64)(unsafe.Add(c, uint32(w)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	f = base.I64_reinterpret_f64(b)
	if 4601133429810003967 < f {
		goto j
	}
	if uint64(f) < 13830554455654793216 {
		goto k
	}
	if base.F64_eq(b, float64(-1)) != 0 {
		D = math.Float64frombits(uint64(0xfff0000000000000))
		goto d
	}
	j = base.F64_div(base.F64_sub(b, b), float64(0))
b:
	*(*float64)(unsafe.Add(c, uint32(l1))) = j
	goto i
l:
	w = g + 8
	goto c
g:
	l = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if I == 5 {
		w = l
		goto c
	}
	r = 1
	m.StepsLeft = a - 1
	J = Fn3449(m, l, g+8, r)
	c = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	s = r
	t = 20
	u = 9
	v = l
	goto h
a:
	m.StepsLeft = a
	return
d:
	j = D
	goto b
e:
	n = base.F64_div(d, base.F64_add(d, float64(2)))
	C = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	o = base.F64_mul(n, n)
	e = base.F64_mul(o, o)
	D = base.F64_add(base.F64_mul(A, float64(0.6931471803691238)), base.F64_add(d, base.F64_sub(base.F64_add(base.F64_mul(n, base.F64_add(C, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), B), C)))
	goto d
f:
	i = base.F64_add(b, float64(1))
	E = base.I64_reinterpret_f64(i)
	h = base.I32_wrap_i64(int64(uint64(E)>>32)) + 614242
	if 1129316351 < uint32(h) {
		y = float64(0)
		goto m
	}
	if 1074790399 < uint32(h) {
		goto n
	}
	x = base.F64_sub(b, base.F64_add(i, float64(-1)))
o:
	y = base.F64_div(x, i)
m:
	z = base.F64_convert_i32_s(int32(uint32(h)>>20) + -1023)
	d = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(h&1048575+1072079006)<<32|E&4294967295), float64(-1))
	A = z
	B = base.F64_add(base.F64_mul(z, float64(1.9082149292705877e-10)), y)
	goto e
j:
	if uint64(f) <= 9218868437227405311 {
		goto f
	}
	j = b
	goto b
k:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(f)>>31)))) {
		j = b
		goto b
	}
	if 13822319959671308288 <= uint64(f) {
		goto f
	}
	d = b
	A = float64(0)
	B = float64(0)
	goto e
n:
	x = base.F64_add(base.F64_sub(b, i), float64(1))
	goto o
}
func Fn1093(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var L, g, s, N, t, O, i, j, P, u, Q, R, v, w, x, y int32
	var S, z, A, k, l, B int32
	var b, C, D, e, n, o, E, F, G, p, q, f, H, I, h float64
	var d, J, K, r int64
	L = m.G0
	g = L - 16
	m.G0 = g
	s = 1
	N = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if N == s {
		goto f
	}
	t = 1
	m.StepsLeft = a - 1
	Fn3420(m, t, t)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	v = i
	w = i
	x = s
	y = i
g:
	m.StepsLeft = a - 1
	Fn3421(m, x, v, 0, w, y)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = g + 16
	m.StepsLeft = a
	return
d:
	b = *(*float64)(unsafe.Add(c, uint32(z)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.I64_reinterpret_f64(b)
	if 4503599627370495 < d {
		goto i
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto j
	}
	h = base.F64_div(float64(-1), base.F64_mul(b, b))
b:
	*(*float64)(unsafe.Add(c, uint32(l1))) = h
	goto h
k:
	z = g + 8
	goto d
f:
	j = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if P == 5 {
		z = j
		goto d
	}
	u = 1
	m.StepsLeft = a - 1
	Q = Fn3449(m, j, g+8, u)
	c = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	v = u
	w = 20
	x = 9
	y = j
	goto g
a:
	m.StepsLeft = a
	return
e:
	h = I
	goto b
c:
	B = l + 614242
	C = base.F64_convert_i32_s(k + int32(uint32(B)>>20))
	D = base.F64_mul(C, float64(0.30102999566361177))
	e = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(B&1048575+1072079006)<<32|r&4294967295), float64(-1))
	n = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e, n)) & -4294967296)
	E = float64(0.4342944818781689)
	F = base.F64_mul(o, E)
	G = base.F64_add(D, F)
	p = base.F64_div(e, base.F64_add(e, float64(2)))
	q = base.F64_mul(p, p)
	f = base.F64_mul(q, q)
	H = base.F64_add(base.F64_mul(p, base.F64_add(n, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(q, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(e, o), n))
	I = base.F64_add(G, base.F64_add(base.F64_add(F, base.F64_sub(D, G)), base.F64_add(base.F64_mul(H, E), base.F64_add(base.F64_mul(C, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(H, o), float64(2.5082946711645275e-11))))))
	goto e
l:
	K = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	r = K
	k = -1077
	l = base.I32_wrap_i64(int64(uint64(K) >> 32))
	goto c
i:
	if 9218868437227405311 < uint64(d) {
		I = b
		goto e
	}
	A = -1023
	J = int64(uint64(d) >> 32)
	if J == 1072693248 {
		goto m
	}
	r = d
	k = A
	l = base.I32_wrap_i64(J)
	goto c
j:
	if -1 < d {
		goto l
	}
	h = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
m:
	if base.I32_wrap_i64(d) != 0 {
		r = d
		k = A
		l = 1072693248
		goto c
	}
	h = float64(0)
	goto b
}
func Fn1094(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, f, p, g, q, d, e, r, h, s, t, i, j, k, l int32
	var u, n int32
	var v float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	i = d
	j = d
	k = f
	l = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, i, 0, j, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	v = *(*float64)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_sqrt(v)
	goto e
f:
	n = c + 8
	goto b
c:
	e = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		n = e
		goto b
	}
	h = 1
	m.StepsLeft = a - 1
	s = Fn3449(m, e, c+8, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	i = h
	j = 20
	k = 9
	l = e
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn1101(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1098(m, o, 2, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn1102(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1098(m, o, 16, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn1103(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1098(m, o, 8, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn1129(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d != 2504 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	i = Fn5240(m, l1, c)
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
	l = Fn5240(m, l1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	e = Fn1379(m, l0+d, 4)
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
	q = Fn5240(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = d + 4
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = 6
	goto e
}
func Fn1145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, e, k, l, f, n, o, g, p, q int32
	var r, s int64
	_, _ = k, p
	h = m.G0
	c = h - 32
	m.G0 = c
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	m.StepsLeft = b - 1
	d = Fn1379(m, c+24, 8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	e = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	k = Fn5240(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	m.StepsLeft = b - 1
	f = Fn1379(m, c+24, 8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	p = Fn5240(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
b:
	e = 6
	goto c
d:
	g = 6
	goto e
}
func Fn1146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var D, e, E, o, c, f, F, G, H, p, I, q, J, r, s, i int32
	var K, L, g, N, k, O, t, u, P, v, h, j, l, w, x, y int32
	var z, n, A, B, C, Q, d int32
	var R, S int64
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E != 2 {
		d = 0
		goto a
	}
	o = e + -8
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 2 {
		goto f
	}
	f = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F&4 == f {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(G) <= uint32(c) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		g = p
		goto d
	}
c:
	g = 0
d:
	if g == 0 {
		d = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if N != 6 {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 16 {
		d = f
		goto a
	}
	t = 1
	u = o + 8
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(P) >> (uint(t) % 32))
	h = 0
	j = k + 17
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == h {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	w = l & 223
	x = w + -65 ^ (w + -71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48+-10)>>(uint(y)%32) == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = z & 223
	A = n + -65 ^ (n + -71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48+-10)>>(uint(B)%32) == 0 {
		goto b
	}
	C = 31
	Q = n + A>>(uint(C)%32)&217 + -16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(u+h))) = uint8(Q)
	h = h + 1
	j = j + 2
	goto h
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
f:
	R = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	d = 1
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (J|c)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	i = q + s
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if K != c {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if L == 0 {
		g = i
		goto d
	}
j:
	r = i + 12
	goto i
k:
	if uint32(v) <= uint32(h) {
		o = u
		c = c + t
		goto e
	}
	d = f
	goto a
b:
	goto k
}
func Fn1159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, j, k, l, n, d, e, f, g, h, w, x, y, z, A, p int64
	var q, r, s, B, t, u, o, C, v int64
	var i int32
	c = 0
	i = 0
	j = c
	k = c
	l = c
	n = c
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == 4 {
			break
		}
		d = j
		e = k
		f = l
		g = n
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 64 {
				w = *(*int64)(unsafe.Add(a, uint32(l1+i<<3)))
				if int64(uint64(w)>>(uint(h)%64))&1 == 0 {
					p = d
					q = e
					r = f
					s = g
				} else {
					x = *(*int64)(unsafe.Add(a, uint32(l0)+24))
					y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
					z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
					A = *(*int64)(unsafe.Add(a, uint32(l0)))
					p = A ^ d
					q = z ^ e
					r = y ^ f
					s = x ^ g
				}
				B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				t = *(*int64)(unsafe.Add(a, uint32(l0)))
				u = B ^ t
				o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u ^ o
				C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				v = o ^ C
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(v, int64(45))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ o<<17
				*(*int64)(unsafe.Add(a, uint32(l0))) = v ^ t
				d = p
				e = q
				f = r
				g = s
				h = h + 1
				continue
			}
			break
			break
		}
		i = i + 1
		j = d
		k = e
		l = f
		n = g
		continue
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return
}
func Fn1177(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 + -1 {
	case 0:
		if l1 != 0 {
			a = 325
		} else {
			a = 326
		}
		return a
	case 1:
		if l0&8 == 0 {
			if l1 != 0 {
				c = 329
			} else {
				c = 330
			}
			return c
		}
		if l1 != 0 {
			b = 327
		} else {
			b = 328
		}
		return b
	default:
		if l1 != 0 {
			g = 337
		} else {
			g = 338
		}
		return g
	case 4:
		if l1 != 0 {
			f = 335
		} else {
			f = 336
		}
		return f
	case 5:
		if l0&8 == 0 {
			if l1 != 0 {
				e = 333
			} else {
				e = 334
			}
			return e
		}
		if l1 != 0 {
			d = 331
		} else {
			d = 332
		}
		return d
	}
}
func Fn1201(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 + -1 {
	case 0:
		if l1 != 0 {
			a = 341
		} else {
			a = 342
		}
		return a
	case 1:
		if l0&8 == 0 {
			if l1 != 0 {
				c = 345
			} else {
				c = 346
			}
			return c
		}
		if l1 != 0 {
			b = 343
		} else {
			b = 344
		}
		return b
	default:
		if l1 != 0 {
			g = 351
		} else {
			g = 352
		}
		return g
	case 4:
		if l1 != 0 {
			f = 349
		} else {
			f = 350
		}
		return f
	case 5:
		if l0&8 == 0 {
			if l1 != 0 {
				e = 348
			} else {
				e = 340
			}
			return e
		}
		if l1 != 0 {
			d = 347
		} else {
			d = 339
		}
		return d
	}
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, e, n, o int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if g == 7 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3429(m, 2, 6, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	switch i + -2 {
	case 0:
		goto e
	case 1:
		d = 1
		goto c
	default:
	}
	m.StepsLeft = a - 1
	j = Fn3444(m, l3, c+15, 3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	e = l
g:
	m.StepsLeft = a - 1
	Fn1245(m, l0, l1, l2, e&1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3429(m, 3, 2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
c:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	e = d
	goto g
e:
	d = 0
	goto c
}
func Fn1274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, g, q, A, r, B, k, s, C, t, u, v, w, D, e, l int32
	var c, n, E, x, h, o, F, G, i, p, H, I, j, J, y, f int32
	var K, L, N, d int32
	z = m.G0
	g = z - 16
	m.G0 = g
	q = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == q {
		goto d
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = 0
	t = k
	u = k
	v = q
	w = k
e:
	m.StepsLeft = b - 1
	Fn3421(m, v, u, 0, t, w)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(c) < uint32(l) {
		goto h
	}
	n = c
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = E & 4
	if x == 0 {
		goto j
	}
	h = c
	o = c<<4 | 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == h {
		d = 1
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o))))
	if G != 0 {
		j = h
		goto c
	}
	h = h + 1
	o = o + 16
	goto k
d:
	s = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 7 {
		goto g
	}
	t = 6
	u = 1
	v = 9
	w = s
	goto e
b:
	m.StepsLeft = b
	return
h:
	n = l
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto f
c:
	if uint32(j) < uint32(l) {
		goto l
	}
	d = 1
	goto a
j:
	i = c
	p = c*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == i {
		d = 1
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+p))))
	if I != 0 {
		j = i
		goto c
	}
	i = i + 1
	p = p + 24
	goto m
l:
	if x == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
o:
	d = 4
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = J + j*24
	f = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if f == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if K&64 == 0 {
		goto q
	}
	d = 6
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	d = 262
	goto a
}
func Fn1275(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, w, I, x, J, l, y, K, z, A, B, C, L, c, f int32
	var N, n, o, D, O, P, p, q, E, Q, R, r, s, d, t, S int32
	var F, i, u, T, U, j, v, V, W, k, X, G, g, Y, Z, aa int32
	var e int32
	H = m.G0
	h = H - 16
	m.G0 = h
	w = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == w {
		goto f
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, x)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	l = 0
	z = l
	A = l
	B = w
	C = l
g:
	m.StepsLeft = b - 1
	Fn3421(m, B, A, 0, z, C)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
h:
	m.G0 = h + 16
	m.StepsLeft = b
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N&4 == 0 {
		goto j
	}
	n = f<<4 + -8
	o = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto c
	}
	D = o + -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+n))))
	if P == 0 {
		n = n + -16
		o = D
		goto k
	}
	r = D
d:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if uint32(d) < uint32(s) {
		goto l
	}
	t = d
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = S & 4
	if F == 0 {
		goto n
	}
	i = d
	u = d<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == i {
		e = 1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+u))))
	if U != 0 {
		k = i
		goto e
	}
	i = i + 1
	u = u + 16
	goto o
f:
	y = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 7 {
		goto i
	}
	z = 6
	A = 1
	B = 9
	C = y
	goto g
b:
	m.StepsLeft = b
	return
c:
	r = f
	goto d
j:
	p = f*24 + -16
	q = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto c
	}
	E = q + -1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+p))))
	if R == 0 {
		p = p + -24
		q = E
		goto p
	}
	r = E
	goto d
l:
	t = s
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto h
e:
	if uint32(k) < uint32(s) {
		goto q
	}
	e = 1
	goto a
n:
	j = d
	v = d*24 + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == j {
		e = 1
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+v))))
	if W != 0 {
		k = j
		goto e
	}
	j = j + 1
	v = v + 24
	goto r
q:
	if F == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
t:
	e = 4
	goto a
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = X + k*24
	g = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 == 0 {
		goto v
	}
	e = 6
	goto a
u:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto t
v:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	e = 262
	goto a
}
func Fn1287(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 + -1 {
	case 0:
		if l1 != 0 {
			a = 357
		} else {
			a = 358
		}
		return a
	case 1:
		if l0&8 == 0 {
			if l1 != 0 {
				c = 361
			} else {
				c = 362
			}
			return c
		}
		if l1 != 0 {
			b = 359
		} else {
			b = 360
		}
		return b
	default:
		if l1 != 0 {
			g = 369
		} else {
			g = 370
		}
		return g
	case 4:
		if l1 != 0 {
			f = 367
		} else {
			f = 368
		}
		return f
	case 5:
		if l0&8 == 0 {
			if l1 != 0 {
				e = 365
			} else {
				e = 366
			}
			return e
		}
		if l1 != 0 {
			d = 363
		} else {
			d = 364
		}
		return d
	}
}
func Fn1302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, g, h, t, i, j, e, u, v, k, l, w, n, o, p int32
	var f, x, y, q, r, c int32
	m.StepsLeft = b - 1
	d = Fn5157(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		i = l1
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
		i = h + 8
		j = t
	}
	if j&255 != 8 {
		c = d
	} else {
		if d != 1 {
			c = d
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(i)))
			u = *(*int32)(unsafe.Add(a, uint32(e)+16))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
			if v&16 == 0 {
				c = 1
			} else {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
				if k != 10 {
					n = l0
					o = k
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l0)))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
					n = l + 8
					o = w
				}
				p = -1
				if o&255 != 8 {
					c = p
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(n)))
					x = *(*int32)(unsafe.Add(a, uint32(f)+16))
					y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
					if y&16 == 0 {
						c = p
					} else {
						if uint32(f) < uint32(e) {
							q = -1
						} else {
							q = 1
						}
						if f == e {
							r = 0
						} else {
							r = q
						}
						c = r
					}
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn1359(m *base.Module, l0 int32, l1 int32) {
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
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e+-12)))
	l = *(*int32)(unsafe.Add(b, uint32(e+-16)))
	d = 0
	g = 0
c:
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
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[59]))
	if p != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(c)))
	h = s<<(uint(base.I64_extend_i32_u(d<<3))%64) | g
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = q + d
	if uint32(f) < 8 {
		d = f
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(h)>>11)), float64(1.1102230246251565e-16))
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
}
func Fn1361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q, r int32
	var s, t int64
	_ = q
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	i = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(n) < 5 {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	q = Fn3385(m, p, 8403165, o)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	t = int64(uint64(s) >> 1)
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(t)
	goto a
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, c, d, h, l, n, f, e, i, o, p, q, j, g int32
	k = m.G0
	c = k - 256
	m.G0 = c
	if l3-l1 != 1 {
		base.MemoryFill(m, c, int32(0), int32(256))
		f = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) < uint32(l3) {
				q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
				j = 1
				*(*uint8)(unsafe.Add(b, uint32(c+q))) = uint8(j)
				f = f + j
				continue
			}
			break
			break
		}
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l0 + e
			if uint32(l2) <= uint32(i) {
				g = e
				break
			}
			o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
			if p != l4 {
				g = e
				break
			}
			e = e + 1
			continue
			break
		}
	} else {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = l0 + d
			if uint32(l2) <= uint32(h) {
				g = d
				break
			}
			l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if l4 == base.B2i32(l != n) {
				g = d
				break
			}
			d = d + 1
			continue
			break
		}
	}
	m.G0 = c + 256
	m.StepsLeft = a
	return g
}
func Fn1492(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var o, f, c, d, b, g, h, i, j, k, p, q, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = l0 + 16
	c = o
	d = f
	b = f
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != 92 {
		goto c
	}
	h = 1
	i = d + h
	if c == h {
		c = 0
		d = i
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == 48 {
		goto d
	}
	k = j
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	l = c + -2
	n = d + 2
f:
	c = l
	d = n
	b = b + 1
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == f+p {
		goto g
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - f
g:
	m.StepsLeft = e
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	l = c + -1
	n = d + 1
	goto f
d:
	k = 0
	goto e
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, f, l, g, n, o, h, p, i, q, e int32
	var c int64
	if l2 < 2 {
		e = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = l2 + -1
	c = base.I64_extend_i32_u(l2) + -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = base.B2i32(c == 0)
	if c == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	g = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 0, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[59]))
	if o != 0 {
		e = f
		goto a
	}
	if c == base.I64_extend_i32_s(g) {
		goto d
	}
	h = l1 + d
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	i = l1 + g
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(p)
d:
	d = d + -1
	c = c + -1
	goto b
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
}
func Fn1527(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, b, j, k, l, n, f, g, h int32
	var d int64
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	b = Fn5405(m, 4108)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, _consts[61]))
	if l != 0 {
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	f = b
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[64])) = g
	h = f
d:
	m.StepsLeft = c
	return h
b:
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	f = n
	g = e + 1
	goto e
c:
	m.StepsLeft = c
	return 0
}
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, f, d, k, h, e, l, n, o, i, p, q, r int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = g
	d = g << 3
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) <= uint32(f) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h+d+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	i = h
d:
	p = *(*int32)(unsafe.Add(a, uint32(i+d)))
	m.StepsLeft = b - 1
	q = Fn5225(m, l2, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	f = f + 1
	d = d + 8
	goto a
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = o
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn1661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, r, s, c, t, u, k, v, l, w, n, d, e, f, g int32
	var x, y, o, p, q, z, h int32
	i = 0
	j = 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	c = Fn1656(m, l0+j, r, l1+j, s, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		h = i
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if 12 < uint32(u) {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		h = i
		goto b
	}
	if k&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l != w {
		p = -1
		goto d
	}
	n = 16
	d = c + n
	e = l1 + n
	f = 0
	g = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		p = f
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = 1
	d = d + o
	e = e + o
	f = f | (x^y)&255
	g = g + -1
	goto g
f:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto c
	}
	if q&128 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
c:
	h = base.B2i32(p == 0)
	goto b
d:
	goto h
i:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, L, f, o, N, O, P, Q, j, R, S, p, q, y, d, c int32
	var h, z, e, T, U, V, W, X, Y, Z, aa, g, ab, A, r, ac int32
	var B, s, ad, C, t, ae, D, u, af, E, v, ag, F, G, ah, w int32
	var H, ai, I, J, k, aj, x, ak, al, i, am, an, ao, ap, l, aq int32
	var K int32
	_ = R
	n = 0
	L = m.G0
	f = L - 16
	m.G0 = f
	o = 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N != 60 {
		j = n
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if O != 36 {
		j = n
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if P != 50 {
		j = n
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	j = base.B2i32(Q == 121)
b:
	if j == 0 {
		K = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	m.StepsLeft = b - 1
	R = Fn7184(m, l0+16, 8564949, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	if l1 == 0 {
		l = o
		goto a
	}
	p = 8398918
	q = 4
	y = 0
	d = 5381
	c = y
	h = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = q + h
	if uint32(z) < 8 {
		goto m
	}
	e = 33
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	d = (((((((d*e+T)*e+U)*e+V)*e+W)*e+X)*e+Y)*e+Z)*e + aa
	c = c + 8
	h = h + -8
	goto l
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return 0
a:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = base.B2i32(aq != l)
	goto d
n:
	if i == 0 {
		l = o
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if am != 4 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	l = an
	goto a
m:
	g = p - h
	switch z {
	default:
		w = d
	case 1:
		goto p
	case 2:
		E = d
		v = g
		goto f
	case 3:
		goto q
	case 4:
		C = d
		t = g
		goto g
	case 5:
		goto r
	case 6:
		A = d
		r = g
		goto h
	case 7:
		goto s
	}
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = H + (ai|w)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != -1 {
		goto v
	}
	i = 0
w:
	goto n
i:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	w = F*33 + ah
	goto t
f:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	F = E*33 + ag
	G = v + 1
	goto i
j:
	af = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	E = D*33 + af
	v = u + 1
	goto f
g:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	D = C*33 + ae
	u = t + 1
	goto j
k:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	C = B*33 + ad
	t = s + 1
	goto g
h:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	B = A*33 + ac
	s = r + 1
	goto k
s:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	A = d*33 + ab
	r = p - h + 1
	goto h
p:
	F = d
	G = g
	goto i
q:
	D = d
	u = g
	goto j
r:
	B = d
	s = g
	goto k
v:
	k = H + J
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aj != w|-2147483648 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ak != q {
		goto c
	}
	m.StepsLeft = b - 1
	al = Fn7207(m, x+16, p, q)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		i = k
		goto w
	}
c:
	I = k + 12
	goto u
o:
	m.StepsLeft = b - 1
	ao = Fn5109(m, i, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	l = ao
	goto a
}
func Fn1675(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, o, g, d, e, f, p, c, q, r, s, t int32
	var h int32
	_, _ = n, s
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	k = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[73]))
	g = *(*int32)(unsafe.Add(b, _consts[74]))
	d = o * 24
	e = g
	f = g + 20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if p == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = r + 1
f:
	m.StepsLeft = a - 1
	s = Fn3492(m, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	h = 24
	d = d + -24
	e = e + h
	f = f + h
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn1714(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, k, c, d, l, n, o, h, e, f, i, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g == 0 {
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = k
		d = g + j<<2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c == 0 {
				break
			}
			l = *(*int32)(unsafe.Add(b, uint32(d)))
			m.StepsLeft = a - 1
			Fn7239(m, l)
			b = m.M
			a = m.StepsLeft
			c = c + -1
			d = d + 4
			continue
			break
		}
		n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		m.StepsLeft = a - 1
		Fn7239(m, n)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
	} else {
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
			if uint32(p) <= uint32(e) {
				break
			}
			q = *(*int32)(unsafe.Add(b, uint32(i+f)))
			m.StepsLeft = a - 1
			Fn7239(m, q)
			b = m.M
			a = m.StepsLeft
			e = e + 1
			f = f + 4
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn7239(m, i)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	}
	m.StepsLeft = a
	return
}
func Fn1727(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, u, e, v, l, w, x, f, g, n, y, h, z, o int32
	var p, q, A, i, r, B, s, C, j, D, d int32
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if u == 9 {
		goto e
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8505931, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	if w == x {
		goto f
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[76]))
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
	h = Fn4802(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z + -1 {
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
	Fn5353(m, 8505220, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		d = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+76)))
	if C&64 != 0 {
		d = s
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8505931, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = j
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
	p = 8456567
j:
	r = p
	goto h
i:
	p = o + 16
	goto j
}
func Fn1733(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, c, F, G, k, q, H, I, J, K, r, l, L, h, N, i int32
	var O, s, j, P, n, d, t, u, v, w, o, x, y, z, p, A int32
	var B, Q, f, e, g, R, C, D, S int32
	E = m.G0
	c = E - 4096
	m.G0 = c
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
d:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
g:
	k = *(*int32)(unsafe.Add(b, _consts[77]))
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn7217(m, k)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		r = q
		goto e
	}
	H = 0
	*(*int32)(unsafe.Add(b, _consts[78])) = 48
	l = H
f:
	if l == 0 {
		goto i
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if L != 0 {
		goto j
	}
	e = c - c
k:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	C = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	D = g + 16
	if e == C {
		goto l
	}
	base.MemoryCopy(m, D, c, e)
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(D+e))) = uint8(S)
	goto d
c:
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
e:
	l = r
	goto f
h:
	m.StepsLeft = a - 1
	I = Fn7221(m, k)
	b = m.M
	a = m.StepsLeft
	if !(uint32(I+1) <= 4096) {
		J = 0
		*(*int32)(unsafe.Add(b, _consts[78])) = 68
		l = J
		goto f
	}
	m.StepsLeft = a - 1
	K = Fn7215(m, c, k)
	b = m.M
	a = m.StepsLeft
	r = K
	goto e
b:
	e = f - c
	goto k
a:
	t = d + -5
	u = d + -4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(b, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto m
	}
	z = w
	p = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Q != 0 {
		z = B
		p = p + A
		goto n
	}
	f = B
	goto b
j:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if O == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if P == 0 {
		f = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
	goto a
}
func Fn1765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5391(m)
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
	r = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = s
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	k = Fn4820(m, j, c, d, e, e)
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
	f = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5095(m, d)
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
func Fn1785(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, i, k, f, g, l, d, n, o, p, e, h int32
	j = m.G0
	c = j - 16
	m.G0 = c
	i = l1 + 2
	base.MemoryFill(m, i, int32(0), int32(108))
	k = 3
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(k)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto b
	}
	e = 0
	h = f
a:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, i, h, e)
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 0 {
		goto d
	}
	d = 108
e:
	if uint32(g) <= uint32(d) {
		e = g
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8502810, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = o
	h = p
	goto a
d:
	d = 107
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn1804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n int32
	var e, o int64
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5420(m, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = f
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = e
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = e
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(j)
	o = int64(*(*int32)(unsafe.Add(b, _consts[81])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	d = Fn2922(m, 9205652, c, l1, 8558101)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	h = Fn5391(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(d)+76))
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = n | 16
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
}
func Fn1846(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0 {
	case 0:
		g = 48
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	}
	if l1 == 1 {
		goto p
	}
	f = 102
q:
	g = f
a:
	return g
o:
	if l1 == 1 {
		goto r
	}
	e = 101
s:
	return e
n:
	if l1 == 1 {
		goto t
	}
	d = 100
u:
	return d
m:
	if l1 == 1 {
		goto v
	}
	c = 99
w:
	return c
l:
	if l1 == 1 {
		goto x
	}
	b = 98
y:
	return b
k:
	if l1 == 1 {
		goto z
	}
	a = 97
A:
	return a
j:
	return 57
i:
	return 56
h:
	return 55
g:
	return 54
f:
	return 53
e:
	return 52
d:
	return 51
c:
	return 50
b:
	return 49
z:
	a = 65
	goto A
x:
	b = 66
	goto y
v:
	c = 67
	goto w
t:
	d = 68
	goto u
r:
	e = 69
	goto s
p:
	f = 70
	goto q
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, d, k, c, l, g, h, i, n, j int32
	var o int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		goto c
	}
	e = f
	d = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
	g = 0
	if d == g {
		j = g
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return j
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n
	j = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
f:
	o = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		e = i
		d = c
		goto d
	}
	goto g
e:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	goto i
}
func Fn1849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, h, j, k, f, g, l, n, o, p, q, e, r, s, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i == 0 {
		goto c
	}
	h = 1
	if c == 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == k {
		goto b
	}
	d = h
a:
	m.StepsLeft = b
	return d
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, 16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	f = 1
	if c == 0 {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		d = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != n {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if o != p {
		d = f
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8558068
	*(*int32)(unsafe.Add(a, uint32(e))) = 8558067
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	d = 1
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn1851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, d, i, j, k, l, n, o, p, f int32
	var q int64
	g = m.G0
	e = 16
	c = g - e
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8558068
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8558067
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if k != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn1840(m, d, c+8, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	f = 0
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	f = 1
	goto e
d:
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	goto b
}
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, e, n, f, o, c, p, k, l, d int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		d = g
		goto a
	}
	if i == h {
		goto b
	}
	j = 0
	e = i - h
	if e < j {
		d = j
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l2, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if f == 0 {
		d = j
		goto a
	}
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == c {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(p+c))))
	if uint32((k+-65)&255) < 26 {
		goto f
	}
	l = k
g:
	*(*uint8)(unsafe.Add(b, uint32(f+c))) = uint8(l)
	c = c + 1
	goto d
a:
	m.StepsLeft = a
	return d
b:
	d = 1
	goto a
c:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	*(*int32)(unsafe.Add(b, uint32(l1))) = f + e
	goto b
f:
	l = k | 32
	goto g
}
func Fn1866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, j, k, l, n, o, d, g, h, p, q, r, s, t int32
	var f int32
	i = m.G0
	e = i - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if l1 != 0 {
		goto d
	}
	g = 10433448
e:
	if l0 != 0 {
		goto f
	}
	f = 2
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
d:
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = base.B2i32(o != 0)
a:
	if d == 1 {
		g = l1
		goto e
	}
	f = 10
	goto b
f:
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p == 1 {
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn1864(m, l0, e+12, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn1855(m, l0, s, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	f = 3
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	f = h
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, g, c, k, l, n, o, p, d, h, i, q, r, s, t int32
	var e int32
	_ = s
	j = m.G0
	f = j - 16
	m.G0 = f
	g = 2
	if l0 == 0 {
		e = g
		goto a
	}
	if l1 == 0 {
		e = g
		goto a
	}
	if l2 == 0 {
		e = g
		goto a
	}
	if l4 != 0 {
		goto c
	}
	h = 10433448
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	m.StepsLeft = b - 1
	i = Fn1878(m, f, l1, l2, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if i != 0 {
		goto f
	}
	e = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
c:
	c = 0
	if l4 == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k == 0 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if n == 0 {
		d = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if o == 0 {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	d = base.B2i32(p != 0)
b:
	if d == 1 {
		h = l4
		goto d
	}
	e = 10
	goto a
f:
	if l3 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
g:
	m.StepsLeft = b - 1
	s = Fn1891(m, l0, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		e = i
		goto a
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l1) < uint32(l2) {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
b:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return l1 + 1
e:
	m.StepsLeft = a - 1
	e = Fn1880(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if !(uint32(b) < uint32(l2)) {
		m.StepsLeft = a
		return l2
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto b
	default:
		d = b
	case 14, 30:
		goto c
	}
d:
	m.StepsLeft = a
	return d
c:
	b = b + 1
	goto a
b:
	m.StepsLeft = a - 1
	c = Fn1901(m, l0, b, l2, l3)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if c != 0 {
		b = c
		goto a
	}
	d = 0
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn1901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l1) < uint32(l2) {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
b:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return l1 + 1
e:
	m.StepsLeft = a - 1
	e = Fn1880(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, l, n, g, h, o, p, q, c, i, d, e, r, s, t int32
	var j int32
	_ = s
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k != 1 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	l = Fn1870(m, l0, f, f, 9206484)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
d:
	i = 11247104
	switch c {
	case 0:
		j = c
		goto e
	case 1:
		goto f
	default:
	}
	if c == 12 {
		d = i
		e = 8398828
		goto b
	}
	d = 11247100
	e = 8448939
b:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	s = Fn3385(m, r, e, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = -1
e:
	m.StepsLeft = a
	return j
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = g + 16
	o = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	p = Fn1870(m, l0, h, h+o, 9206484)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	d = i
	e = 8506871
	goto b
}
func Fn1969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, d, h, p, q, r, s, t, i, j, u, g, v, w int32
	var k, l, n, x, y, e int32
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = (l1 + 3) & -4
	h = o + d
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(h) <= uint32(p) {
		k = f
		l = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == -1 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn1965(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = g
	l = w + d
b:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = x + (y - d)
a:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 0
}
func Fn2016(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 65510 < uint32(l0) {
		a = 65535
		goto a
	}
	if 40891 < uint32(l0) {
		goto c
	}
	if 942 <= uint32(l0+-164) {
		goto d
	}
	b = -328
	c = 11015600
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+l0<<1+b))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0) < 57344 {
		a = 65535
		goto a
	}
	if l0 == 65510 {
		a = 65535
		goto a
	}
	b = -114688
	c = 11083792
	goto b
d:
	if uint32(l0) <= 7742 {
		a = 65535
		goto a
	}
	b = -15486
	c = 11017488
	goto b
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, k, l, e, n, o, h, p, q, i, r, j int32
	f = l1 + l2<<2
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(c) {
		goto d
	}
	d = c + 4
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	k = Fn2213(m, g)
	b = m.M
	a = m.StepsLeft
	l = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	e = l << 3
	if e+9953488 == 9953488 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+34)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[82]))))
	if n&o != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[83]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+33)))
	if uint32(h) < uint32(p) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+33)) = uint8(h)
	c = d
	goto b
c:
	m.StepsLeft = a
	return j
a:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+33)) = uint8(r)
	j = base.B2i32(uint32(c) < uint32(f))
	goto c
d:
	i = 0
	if l3 == i {
		j = i
		goto c
	}
	goto a
e:
	if 11171 < uint32(g+-44032) {
		c = d
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+34)))
	if q&36 == 0 {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, f, d, k, g, h, c, l, n, i, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e+l3<<3) < uint32(j) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 3
	h = l3 + (k-d)>>(uint(g)%32) + 1024
	m.StepsLeft = b - 1
	c = Fn1959(m, d, h<<(uint(g)%32))
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + i<<3
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + h<<3
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + (e - d)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto a
b:
	m.StepsLeft = b
	return
e:
	i = (f - d) >> 3
	goto f
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, k, l, f, g, n, c, h, o, p, q, r, s int32
	var t int32
	d = 0
	e = l1 - l0
	if e < 13 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i|32 != 120 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j|32 != 110 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k != 45 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l != 45 {
		c = d
		goto a
	}
	f = l0 + 16
	m.StepsLeft = a - 1
	g = Fn2226(m, f, (l1-f)>>2, 567, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	h = e >> 2
	o = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	p = Fn2239(m, l0, h, o, 1)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto c
	}
	m.StepsLeft = a
	return 11
b:
	m.StepsLeft = a
	return 0
c:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, q, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return s
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, d, q, e, r, s, n, o, f, g, h, i, t, u int32
	var p, v, w, j int32
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(c) {
		j = k
		goto a
	}
	l = l3 + c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if uint32(l) <= uint32(q) {
		n = c
		o = d
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn1995(m, l1, d, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if e == 0 {
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = s
	o = e
b:
	f = o + n
	g = l3
	h = l2
	i = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(u)
	p = 1
	g = g + -1
	h = h + p
	i = i + p
	goto d
a:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return 0
e:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l3))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + l3
	j = f
	goto a
}
func Fn2307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, c, o, p, d, q, r, s int32
	var e int64
	_, _, _ = l, o, q
	m.StepsLeft = a - 1
	f = Fn1991(m, 11246956, 8192)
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
	h = Fn2255(m, 11246968, 11246956)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn2228(m, 11246988)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	l = Fn2230(m, 11246988, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	base.MemoryFill(m, int32(11246988), c, int32(40))
	m.StepsLeft = a - 1
	o = Fn2257(m, 11246968, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	e = 0
	*(*int64)(unsafe.Add(b, _consts[85])) = e
	*(*int64)(unsafe.Add(b, _consts[86])) = e
	*(*int32)(unsafe.Add(b, _consts[87])) = d
	m.StepsLeft = a - 1
	q = Fn1992(m, 11246956, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*int64)(unsafe.Add(b, _consts[88])) = 0
		*(*int32)(unsafe.Add(b, _consts[89])) = s
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2454(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2455(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 1, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2456(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 2, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2457(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 3, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2458(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 4, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2459(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 5, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2460(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 6, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2461(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 7, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2462(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 8, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2463(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 9, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2464(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 10, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2465(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 11, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2466(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 12, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2467(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 13, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2468(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 14, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2469(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 15, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2470(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 16, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2471(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2453(m, o, 17, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn2533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, f, g, k, l, n, o, h, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = j
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if uint32(f+-48) < 10 {
		d = d + 1
		goto c
	}
	if f != 36 {
		e = -1
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn2534(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 < g {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn5355(m, 8513201, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = -2
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = n + 1
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = o + h
	e = g + h
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, i, f, d, j, g, k int32
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l5
	m.StepsLeft = a - 1
	e = Fn536(m, b+16, 32, 8512723, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = l4 + l2 + e
	m.StepsLeft = a - 1
	d = Fn5415(m, f+1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, d, l1, l2)
b:
	g = d + l2
	if l4 == 0 {
		goto c
	}
	base.MemoryCopy(m, g, l3, l4)
c:
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, g+l4, b+16, e)
d:
	*(*int32)(unsafe.Add(c, uint32(l0))) = d
	k = 0
	*(*uint8)(unsafe.Add(c, uint32(d+f))) = uint8(k)
	m.G0 = b + 48
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn2588(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, o, g, d, e, f, p, c, q, r, s, t int32
	var h int32
	_, _ = n, s
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	k = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = 11164880
	o = *(*int32)(unsafe.Add(b, _consts[90]))
	g = *(*int32)(unsafe.Add(b, _consts[91]))
	d = o * 24
	e = g
	f = g + 20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if p == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = r + 1
f:
	m.StepsLeft = a - 1
	s = Fn3492(m, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	h = 24
	d = d + -24
	e = e + h
	f = f + h
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn2589(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, h, d, p, i, e, f, g, q, c, r, s, t int32
	var u, j int32
	_ = t
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	n = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	h = *(*int32)(unsafe.Add(b, _consts[92]))
	if h != 0 {
		goto e
	}
	d = 11249224
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = p * 24
	f = i
	g = i + 20
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if r&64 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = s + 1
h:
	m.StepsLeft = a - 1
	t = Fn3492(m, l1, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	j = 24
	e = e + -24
	f = f + j
	g = g + j
	goto g
a:
	m.StepsLeft = a
	return
e:
	d = h
	goto f
}
func Fn2601(m *base.Module, l0 int32) {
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
	f = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3458(m, c)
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
	g = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5416(m, s)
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
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2673(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x, y int32
	_ = x
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	j = d
	k = f
	l = d
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, j, 0, n, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	x = Fn181(m, o, 16)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
g:
	i = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = 9
	l = e
	n = 4
	goto d
}
func Fn2723(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, e, k, l, n, o, p, q, f, g, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	d = i + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if l&1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5095(m, n+72)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5416(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	base.MemoryFill(m, l0, int32(0), int32(44))
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn2740(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, d, n, f, g, o, p, h, i, j, k int32
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if e != 0 {
		goto a
	}
	j = -1
	k = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.StepsLeft = b
	return j
a:
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c == f {
		goto e
	}
	base.MemoryCopy(m, g, l, c)
e:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(o)
	h = d
	i = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 0
	k = i
	goto b
c:
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	h = p
	i = 6
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn2751(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, e, k, l, n, o, f, p, q, r, g, h, s, i int32
	var t int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto b
	}
	i = -1
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return i
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32))(m, k, l, b+12, b+8, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | 1
a:
	i = 0
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g & h
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s&h | g&1
	goto a
	goto a
}
func Fn2757(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[93]))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 8, 8469812, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	j = Fn2731(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	l = 16
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n + l
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 8, 8561574, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn2758(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[93]))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 8, 8480522, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	j = Fn2734(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	l = 16
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n + l
	m.StepsLeft = b - 1
	Fn6840(m, 8463276, 8, 8561608, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn2761(m *base.Module, l0 int32, l1 int32) {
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
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn2740(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 8, 8469748, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	k = Fn2735(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = 16
	d = *(*int32)(unsafe.Add(b, _consts[93]))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = o + n
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 8, 8561608, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, U, f, x, y, z, q, d, r, s, j, t, V, W, A, B int32
	var C, D, k, l, X, Y, Z, E, F, aa, c, ab, G, H, ac, n int32
	var ad, o, ae, I, p, af, u, e, J, K, L, N, v, O, P, Q int32
	var w, R, S, ag, g, T, ah, ai, aj, h int32
	_ = ah
	i = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(b, _consts[95]))
	if x == i {
		h = i
		goto c
	}
	y = 8519252
	if l1 != 0 {
		goto f
	}
	E = 0
g:
	if E == 0 {
		h = i
		goto c
	}
	m.StepsLeft = a - 1
	F = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if F == 0 {
		h = i
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5425(m, F)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = c
	G = *(*int32)(unsafe.Add(b, _consts[96]))
	if G == 0 {
		h = c
		goto c
	}
	H = 3
	if c&H == 0 {
		e = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ac != 0 {
		goto h
	}
	T = c - c
i:
	m.StepsLeft = a - 1
	ah = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, l0, f+12, T, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(f)+12))
	h = aj
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return h
f:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z == 0 {
		D = y
		goto j
	}
	q = l0 + 1
	d = y
	r = l1 + -1
	s = z
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = s & 255
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if t == 0 {
		k = d
		l = j
		goto e
	}
	if r == 0 {
		k = d
		l = j
		goto e
	}
	if s&255 == t {
		goto l
	}
	m.StepsLeft = a - 1
	V = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	W = Fn7086(m, t)
	b = m.M
	a = m.StepsLeft
	if V != W {
		k = d
		l = j
		goto e
	}
l:
	A = 1
	B = d + A
	C = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if C != 0 {
		q = q + A
		d = B
		r = r + -1
		s = C
		goto k
	}
	D = B
j:
	k = D
	l = 0
e:
	m.StepsLeft = a - 1
	X = Fn7086(m, l)
	b = m.M
	a = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	Z = Fn7086(m, Y)
	b = m.M
	a = m.StepsLeft
	E = X - Z
	goto g
d:
	m.StepsLeft = a
	return 0
b:
	T = g - c
	goto i
a:
	J = e + -5
	K = e + -4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	v = K + L
	O = *(*int32)(unsafe.Add(b, uint32(v)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = v
		goto m
	}
	Q = N
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ag != 0 {
		Q = S
		w = w + R
		goto n
	}
	g = S
	goto b
h:
	n = c + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ad == 0 {
		g = n
		goto b
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ae == 0 {
		g = o
		goto b
	}
	I = 3
	p = c + I
	if p&I == 0 {
		e = p
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if af == 0 {
		g = p
		goto b
	}
	u = c + 4
	if u&3 != 0 {
		g = u
		goto b
	}
	e = u
	goto a
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, I, J, K, L, t, N, o, u, O, p, d, j, c, P, Q int32
	var k, R, l, S, v, n, T, q, e, w, x, y, z, r, A, B int32
	var C, s, D, E, U, g, f, h, V, F, G, W, X, i int32
	_ = O
	m.StepsLeft = a - 1
	H = Fn2813(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		i = 0
		goto d
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	K = Fn7206(m, 8515888, J, 4)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto f
	}
	L = 0
	*(*int32)(unsafe.Add(b, _consts[78])) = 28
	d = L
g:
	if l2 == 0 {
		i = d
		goto d
	}
	if d == 0 {
		i = d
		goto d
	}
	j = 0
	m.StepsLeft = a - 1
	c = Fn2818(m, l0, j, j, j, j)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if c == 0 {
		i = d
		goto d
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Q != 0 {
		goto h
	}
	f = c - c
i:
	m.StepsLeft = a - 1
	h = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = f
	F = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	G = h + 16
	if f == F {
		goto j
	}
	base.MemoryCopy(m, G, c, f)
j:
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	W = 0
	*(*uint8)(unsafe.Add(b, uint32(G+f))) = uint8(W)
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	i = d
d:
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a
	return 0
f:
	t = 0
	m.StepsLeft = a - 1
	N = Fn7161(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn7009(m, l0, N)
	b = m.M
	a = m.StepsLeft
	if o < t {
		p = t
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn7144(m, o, l1)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		p = u
		goto e
	}
	m.StepsLeft = a - 1
	O = Fn6946(m, o)
	b = m.M
	a = m.StepsLeft
	p = 0
e:
	d = p
	goto g
b:
	f = g - c
	goto i
a:
	w = e + -5
	x = e + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	r = x + y
	A = *(*int32)(unsafe.Add(b, uint32(r)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = r
		goto k
	}
	C = z
	s = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	U = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if U != 0 {
		C = E
		s = s + D
		goto l
	}
	g = E
	goto b
h:
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if R == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if S == 0 {
		g = l
		goto b
	}
	v = 3
	n = c + v
	if n&v == 0 {
		e = n
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if T == 0 {
		g = n
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		g = q
		goto b
	}
	e = q
	goto a
}
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, g, l, h, n, f, d, o, p, q, r, s, t int32
	var c int32
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
d:
	if l1 != 0 {
		goto e
	}
	e = 8556780
f:
	if l0 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 0 {
		goto c
	}
	if l3&4 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn2813(m, l0)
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
g:
	m.StepsLeft = a - 1
	g = Fn2822(m, l0, e, l2)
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
	Fn6840(m, h, 8, 8390732, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = -1
	m.StepsLeft = a - 1
	d = Fn2820(m)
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
	if l3&1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn2813(m, d)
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
h:
	m.StepsLeft = a - 1
	s = Fn2822(m, d, e, l2)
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
	e = l1
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn2825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, j, k, l, s, n, e, o, p, t, q, r int32
	var f int32
	g = -1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch h + -114 {
	case 0:
		d = 0
		i = 1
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
	switch h + -97 {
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
	l = Fn7212(m, l0, k)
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
	p = Fn7212(m, l0, o)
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
	d = c
	i = 0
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
func Fn2829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, d, q, r, s, e, t, h, u, i, j, k, v, w, x int32
	var y, f, g, l, n, z, A, B int32
	var C, o int64
	_ = t
	m.StepsLeft = b - 1
	c = Fn2827(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn2831(m, d, 0)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e = s & 61440
	t = base.B2i32(e == 4096)
	if e == 4096 {
		goto d
	}
	h = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	if e == 8192 {
		goto f
	}
	j = 32
g:
	if e == 4096 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h | u&-35 | k
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v&32 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w | 1
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
d:
	h = 2
	goto e
f:
	j = i
	goto g
h:
	k = i
	goto i
j:
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
		m.StepsLeft = b
		return c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = m.G0
	f = y - 16
	m.G0 = f
	m.StepsLeft = b - 1
	g = Fn6963(m, x, f+8)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto k
	}
	if g == 76 {
		goto l
	}
	l = g
m:
	*(*int32)(unsafe.Add(a, _consts[78])) = l
	o = -1
n:
	m.G0 = f + 16
	n = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n
	if n != -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	if z != 70 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A | 1
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B & -33
	goto a
k:
	C = *(*int64)(unsafe.Add(a, uint32(f)+8))
	o = C
	goto n
l:
	l = 70
	goto m
}
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, C, d, q, r, j, c, k, l, e, n, D, E, s, t, u int32
	var v, f, g, F, G, H, w, o, I, J, K, p, x, y, L, N int32
	var z, O, P, Q, R, S, A, B, T, h int32
	i = 0
	C = m.G0
	d = C - 272
	m.G0 = d
	q = 8556296
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if r == 0 {
		v = q
		goto d
	}
	j = l1 + 1
	c = q
	k = 6
	l = r
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l & 255
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == 0 {
		f = c
		g = e
		goto b
	}
	if k == 0 {
		f = c
		g = e
		goto b
	}
	if l&255 == n {
		goto f
	}
	m.StepsLeft = a - 1
	D = Fn7086(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn7086(m, n)
	b = m.M
	a = m.StepsLeft
	if D != E {
		f = c
		g = e
		goto b
	}
f:
	s = 1
	t = c + s
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u != 0 {
		j = j + s
		c = t
		k = k + -1
		l = u
		goto e
	}
	v = t
d:
	f = v
	g = 0
b:
	m.StepsLeft = a - 1
	F = Fn7086(m, g)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	H = Fn7086(m, G)
	b = m.M
	a = m.StepsLeft
	if F-H != 0 {
		goto g
	}
	w = 7
h:
	o = l1 + w
	m.StepsLeft = a - 1
	I = Fn2813(m, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		h = i
		goto c
	}
	K = m.G0
	p = K - 16
	m.G0 = p
	m.StepsLeft = a - 1
	x = Fn7001(m, o, p+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	y = -1
	if x != y {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[78])) = 44
	z = y
j:
	m.G0 = p + 16
	if z != -1 {
		goto k
	}
	if l2&8 == 0 {
		h = i
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Q = Fn1803(m, P, d+16, 256)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	m.StepsLeft = a - 1
	Fn6842(m, 0, o, 2, 8435481, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = O
c:
	m.G0 = d + 272
	m.StepsLeft = a
	return h
g:
	w = i
	goto h
a:
	m.StepsLeft = a
	return 0
k:
	A = 1
	B = 0
	m.StepsLeft = a - 1
	Fn2447(m, A, B, B)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = A
	goto c
i:
	L = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	N = Fn6996(m, x, L)
	b = m.M
	a = m.StepsLeft
	z = N
	goto j
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, C, d, q, r, h, c, i, j, e, k, D, E, s, t, u int32
	var v, f, g, F, G, H, w, l, I, J, K, n, x, y, L, N int32
	var z, O, P, Q, R, S, A, B, T, o int32
	p = 0
	C = m.G0
	d = C - 272
	m.G0 = d
	q = 8556296
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if r == 0 {
		v = q
		goto d
	}
	h = l1 + 1
	c = q
	i = 6
	j = r
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j & 255
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		f = c
		g = e
		goto b
	}
	if i == 0 {
		f = c
		g = e
		goto b
	}
	if j&255 == k {
		goto f
	}
	m.StepsLeft = a - 1
	D = Fn7086(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn7086(m, k)
	b = m.M
	a = m.StepsLeft
	if D != E {
		f = c
		g = e
		goto b
	}
f:
	s = 1
	t = c + s
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if u != 0 {
		h = h + s
		c = t
		i = i + -1
		j = u
		goto e
	}
	v = t
d:
	f = v
	g = 0
b:
	m.StepsLeft = a - 1
	F = Fn7086(m, g)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	H = Fn7086(m, G)
	b = m.M
	a = m.StepsLeft
	if F-H != 0 {
		goto g
	}
	w = 7
h:
	l = l1 + w
	m.StepsLeft = a - 1
	I = Fn2813(m, l)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		o = p
		goto c
	}
	K = m.G0
	n = K - 16
	m.G0 = n
	m.StepsLeft = a - 1
	x = Fn7001(m, l, n+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	y = -1
	if x != y {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[78])) = 44
	z = y
j:
	m.G0 = n + 16
	if -1 < z {
		goto k
	}
	O = 0
	P = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Q = Fn1803(m, P, d+16, 256)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	m.StepsLeft = a - 1
	Fn6842(m, 0, l, 2, 8435481, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = O
c:
	m.G0 = d + 272
	m.StepsLeft = a
	return o
g:
	w = p
	goto h
a:
	m.StepsLeft = a
	return 0
k:
	A = 1
	B = 0
	m.StepsLeft = a - 1
	Fn2447(m, A, B, B)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = A
	goto c
i:
	L = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	N = Fn6997(m, x, L)
	b = m.M
	a = m.StepsLeft
	z = N
	goto j
}
func Fn2892(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, r, c, g, s, d, t, u, v, w, x, h, i, j int32
	var k, l, n, o, p, y, z, A int32
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	l = c
	n = c
	o = e
	p = c
d:
	m.StepsLeft = a - 1
	Fn3421(m, o, l, 0, n, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn2891(m, z, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 9 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	u = *(*int32)(unsafe.Add(b, _consts[75]))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	w = *(*int32)(unsafe.Add(b, _consts[98]))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[59]))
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
	l = h
	n = k
	o = j
	p = g
	goto d
a:
	m.StepsLeft = a
	return
f:
	j = h
	goto g
h:
	k = 0
	goto i
}
func Fn2904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var k, b, d, g, c, l, p, n, q, h, r, i, j, e, o int32
	_ = r
	k = 0
	b = l0
	d = l1
	g = k
	c = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	l = 1
	p = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	if p != 0 {
		goto e
	}
	i = c
	j = 0
	e = l
b:
	b = b + e
	d = d - e
	g = i
	c = j
	goto d
a:
	switch c&255 + -10 {
	case 0:
		goto f
	default:
		o = b
	case 3:
		goto c
	}
g:
	m.StepsLeft = a
	return o
e:
	m.StepsLeft = a - 1
	n = Fn7141(m, 0, b, d)
	f = m.M
	a = m.StepsLeft
	switch n + 2 {
	case 0, 1:
		goto h
	case 2:
		goto a
	default:
	}
	q = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	i = c
	j = q
	e = n
	goto b
h:
	h = 0
	m.StepsLeft = a - 1
	r = Fn7141(m, h, h, h)
	f = m.M
	a = m.StepsLeft
	i = g
	j = c
	e = l
	goto b
c:
	o = b + -1
	goto g
f:
	if g&255 != 13 {
		goto c
	}
	m.StepsLeft = a
	return b + -2
}
func Fn2950(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, e, j, k, l, f, n, o, p int32
	c = 0
	*(*int32)(unsafe.Add(b, _consts[99])) = c
	d = *(*int32)(unsafe.Add(b, _consts[92]))
	if d == c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	Fn5416(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[92])) = 0
b:
	e = *(*int32)(unsafe.Add(b, _consts[37]))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5251(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	Fn5416(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = 0
c:
	f = *(*int32)(unsafe.Add(b, _consts[100]))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5251(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[100])) = 0
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn2955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, d, I, g, J, h, K, t, i, L, l, c, u, v, w, x int32
	var n, y, z, A, o, B, C, N, e, p, q, r, D, O, E, F int32
	var s, P, f, Q, R, S, j, T, U, G, k int32
	H = m.G0
	d = H - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if I != 0 {
		goto f
	}
	p = l0 - l0
g:
	q = l0
	r = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto i
	}
	s = 0
d:
	if s == -1 {
		k = -1
		goto c
	}
	P = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	f = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	R = Fn5225(m, 11249224, f, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	if R != 0 {
		goto j
	}
	j = -1
k:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if T&64 != 0 {
		k = j
		goto c
	}
	U = *(*int32)(unsafe.Add(b, uint32(f)))
	G = U + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = G
	if G != 0 {
		k = j
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
	k = j
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
b:
	p = e - l0
	goto g
a:
	u = c + -5
	v = c + -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	n = v + w
	y = *(*int32)(unsafe.Add(b, uint32(n)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = n
		goto l
	}
	A = x
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if N != 0 {
		A = C
		o = o + B
		goto m
	}
	e = C
	goto b
f:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if J == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 0 {
		e = h
		goto b
	}
	t = 3
	i = l0 + t
	if i&t == 0 {
		c = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if L == 0 {
		e = i
		goto b
	}
	l = l0 + 4
	if l&3 != 0 {
		e = l
		goto b
	}
	c = l
	goto a
i:
	D = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	O = Fn7074(m, D)
	b = m.M
	a = m.StepsLeft
	if O != 0 {
		goto n
	}
	E = -1
	F = D&255 + -43
	if 3 < uint32(F) {
		s = E
		goto d
	}
	if F == 1 {
		s = E
		goto d
	}
n:
	q = q + 1
	r = r + -1
	goto h
e:
	m.StepsLeft = a
	return 0
j:
	j = 0
	goto k
}
func Fn3046(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, c, e, l, f, n, o, p int32
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
	switch h + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+208)))
	if o == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+200)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+54)))
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3015(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
g:
	m.StepsLeft = a - 1
	Fn3008(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, w, j, k, x, l, n, d, o, y, c, g, z, p, A int32
	var q, B, h, C, i, D, r, E, s, F, t, G, f, H, I, u int32
	var J int64
	_ = H
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w&64 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	l = k
	n = k + x<<3
f:
	d = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o&4194304 == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	m.StepsLeft = b - 1
	Fn3063(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	l = l1
	n = l1 + 8
	goto f
h:
	if o&16777216 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[102]))
	p = *(*int32)(unsafe.Add(a, uint32(z)+260))
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if g != A {
		goto a
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn5150(m, c+q, g, p+q, g)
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
	H = Fn3065(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	r = *(*int32)(unsafe.Add(a, uint32(D)+256))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i != E {
		f = c
		goto b
	}
	s = 16
	m.StepsLeft = b - 1
	F = Fn5150(m, c+s, i, r+s, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		f = c
		goto b
	}
	t = l0
	goto d
}
func Fn3092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, d, j, k, l, f, n, o, p int32
	g = m.G0
	c = g - 32
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	e = l2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == d {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j == l1 {
		goto e
	}
	e = e + 4
	d = d + 1
	goto c
b:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 16
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8413892, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l + f
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k + f
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8430694, c+f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, h, f, i, j, g, c, l, b, k, n int32
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(h-f) < 152 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 152
	b = f
b:
	base.MemoryCopy(m, b, l0, int32(152))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n & -129
	m.StepsLeft = d
	return b
a:
	i = h - e
	j = 168
	if uint32(j) < uint32(i) {
		goto c
	}
	g = j
d:
	m.StepsLeft = d - 1
	c = Fn5415(m, g)
	a = m.M
	d = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 168
	b = c + 16
	goto b
c:
	g = i
	goto d
e:
	m.StepsLeft = d
	return 0
}
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, e, f, g, h, o, i, p, j, k, l, q int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&4 != 0 {
		e = 8480924
	} else {
		e = 8502116
	}
	if d&1 != 0 {
		f = 8514846
	} else {
		f = e
	}
	g = 8581403
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		i = g
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(h)+4))
		i = o + 16
	}
	if l2 != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		j = 8569694
		k = p + 16
	} else {
		j = 8484771
		k = g
	}
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b+l))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + l
	m.StepsLeft = c - 1
	Fn5351(m, 0, 8426863, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn3166(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, f, d, l, g, h, n, o, i, p, j, q, r int32
	k = m.G0
	b = k - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&4 != 0 {
		goto a
	}
	f = 8502116
b:
	if e&1 != 0 {
		goto c
	}
	d = f
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 16
	h = l + g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = o + g
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + j
	m.StepsLeft = c - 1
	Fn5351(m, 0, 8433071, b+j)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	f = 8480924
	goto b
c:
	d = 8514846
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn5351(m, 0, 8484601, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto g
	}
f:
	m.StepsLeft = c
	return
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, c, d, l, e, n, o, p, f, q, r, g, s int32
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[105])) = h
	i = 11253624
	j = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+-32)))
	c = k
	d = j * 24
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if l == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	if e != n {
		f = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn5088(m, i)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	f = p
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 13
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = r + 16
c:
	c = c + 24
	d = d + -24
	goto a
b:
	g = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (s - g) >> 4
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 0
}
func Fn3217(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(p)+180))
	e = *(*int32)(unsafe.Add(a, uint32(q+(l1-l0+-32)>>2)))
	if e != 0 {
		d = e
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn3233(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = r
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s&33554431 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn3639(m, t+24, d)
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
	f = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 26 {
		i = g
		j = c
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if y&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
	j = h
f:
	if i&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3244(m *base.Module, l0 int32, l1 int32) {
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
	if i != g {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	f = g
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f + -1
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	j = Fn5250(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 2 {
		f = h
		goto a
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
	if e == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
e:
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		f = t
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	e = e + -1
	d = d + (l<<1&8 ^ 24)
	goto d
}
func Fn3313(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, f, p, g, q, d, e, r, h, s, t, i, j, k, l int32
	var u, n, v, w int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	i = d
	j = d
	k = f
	l = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, i, 0, j, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = w
	goto e
f:
	n = c + 12
	goto b
c:
	e = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		n = e
		goto b
	}
	h = 1
	m.StepsLeft = a - 1
	s = Fn3453(m, e, c+12, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	i = h
	j = 4
	k = 9
	l = e
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn3329(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, h, q, r, s, i, e, f, g, t int32
	var d, u, v, w, x int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn3462(m, k, 8533991, c)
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
	o = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h)+17)))
	if q&16 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn3467(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
d:
	i = 11252760
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(i)))
	if e != 0 {
		goto f
	}
	d = 0
c:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn3330(m, d, u, 0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn3330(m, d, w, 1, l1)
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
f:
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if t != 1 {
		d = g
		goto c
	}
	if g != 0 {
		d = g
		goto c
	}
g:
	i = e + 32
	goto e
}
func Fn3348(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, g, d, e, f, o, c, p, q, r, s, h int32
	_ = r
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	k = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[107]))
	g = *(*int32)(unsafe.Add(b, _consts[108]))
	d = n * 24
	e = g
	f = g + 20
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
f:
	m.StepsLeft = a - 1
	r = Fn3492(m, l1, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = 24
	d = d + -24
	e = e + h
	f = f + h
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn3382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	m.StepsLeft = a - 1
	c = Fn5313(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3381(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3392(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, v, g int32
	var w, x, c, y, z, A, B, d, C, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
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
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[110]))
	if h == f {
		j = f
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn5173(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto f
	}
	i = 11250216
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	g = Fn3563(m, j, s, v, t, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 6 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	d = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto i
	}
	k = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto d
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	A = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
f:
	i = 11250092
	goto g
i:
	k = 6
	goto j
}
func Fn3394(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, v, g int32
	var w, x, c, y, z, A, B, d, C, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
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
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[110]))
	if h == f {
		j = f
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn5173(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto f
	}
	i = 11250216
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+108))
	m.StepsLeft = b - 1
	g = Fn3563(m, j, s, v, t, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 6 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	d = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto i
	}
	k = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto d
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	A = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
f:
	i = 11250092
	goto g
i:
	k = 6
	goto j
}
func Fn3395(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, h, e, q, i, r, j, s, t, u, v, f int32
	var w, x, y, c, g, z, k, A int32
	l = m.G0
	d = l - 16
	m.G0 = d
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
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = *(*int32)(unsafe.Add(a, _consts[110]))
	if h == e {
		j = e
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn5173(m, h, e)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto e
	}
	i = 11250216
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	m.StepsLeft = b - 1
	f = Fn3563(m, j, s, v, t, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x != 10 {
		c = f
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y + 8
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	goto b
a:
	m.StepsLeft = b
	return
e:
	i = 11250092
	goto f
}
func Fn3396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, h, e, q, i, r, j, s, t, u, v, f int32
	var w, x, y, c, g, z, k, A int32
	l = m.G0
	d = l - 16
	m.G0 = d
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
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = *(*int32)(unsafe.Add(a, _consts[110]))
	if h == e {
		j = e
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn5173(m, h, e)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto e
	}
	i = 11250216
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+120))
	m.StepsLeft = b - 1
	f = Fn3563(m, j, s, v, t, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x != 10 {
		c = f
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y + 8
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	goto b
a:
	m.StepsLeft = b
	return
e:
	i = 11250092
	goto f
}
func Fn3397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, h, e, q, i, r, j, s, t, u, v, f int32
	var w, x, y, c, g, z, k, A int32
	l = m.G0
	d = l - 16
	m.G0 = d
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
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = *(*int32)(unsafe.Add(a, _consts[110]))
	if h == e {
		j = e
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn5173(m, h, e)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto e
	}
	i = 11250216
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	m.StepsLeft = b - 1
	f = Fn3563(m, j, s, v, t, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x != 10 {
		c = f
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y + 8
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	goto b
a:
	m.StepsLeft = b
	return
e:
	i = 11250092
	goto f
}
func Fn3399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, e, t int32
	var u, v, w, i, x, y, z int32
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[110]))
	if f == d {
		h = d
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5173(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto e
	}
	g = 11250216
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+120))
	m.StepsLeft = b - 1
	e = Fn3563(m, h, q, s, 1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 10 {
		i = e
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w + 8
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn3398(m, x, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	g = 11250092
	goto f
}
func Fn3414(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, f, s, c, g, h, i, t, j, k, l, u, v int32
	var w, x, n, e, y, z, A, o, B int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q != 6 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	g = r
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 10 {
		j = l0
		k = h
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = t
g:
	l = k & 255
	switch l {
	case 0:
		n = 8464064
		goto c
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	x = Fn3416(m, l)
	a = m.M
	b = m.StepsLeft
	e = x
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8431172, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	o = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	f = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = f
		g = f
		goto f
	}
d:
	m.StepsLeft = b
	return
c:
	e = n
	goto a
i:
	n = 8477836
	goto c
h:
	e = 8481809
	goto a
j:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = w + 16
	goto a
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k int32
	switch l0 + -1 {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	}
m:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn3431(m, l1, l2)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto m
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = a - 1
	Fn3430(m)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn3429(m, l1, l3, l4)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn3428(m, l1, l2, l4)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn3427(m, l1, l2, l4)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3426(m, l1, l2, l4)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn3425(m, l1, l2, l4)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn3424(m, l1, l2, l4)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn3423(m, l1, l2, l4)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn3422(m, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, e, d, i, j, k, l, g, n int32
	h = m.G0
	b = h - 32
	m.G0 = b
	f = l1 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 == 0 {
		goto b
	}
	d = 8406502
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if i != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn5342(m, l0, 8430205, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	if e&1 != 0 {
		d = 8495726
		goto a
	}
	if e&268435456 != 0 {
		d = 8461071
		goto a
	}
	d = 8415985
	goto a
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+316))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k + g
	m.StepsLeft = c - 1
	Fn5342(m, l0, 8561427, b+g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto e
	}
d:
	m.StepsLeft = c
	return
}
func Fn3465(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, f, i, j, g, b, l, d, n, o, p int32
	var k int64
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(h-f) < 16 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	d = f
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = d
	m.StepsLeft = c
	return d
a:
	i = h - e
	j = 32
	if uint32(j) < uint32(i) {
		goto c
	}
	g = j
d:
	m.StepsLeft = c - 1
	b = Fn5415(m, g)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	d = b + 16
	goto b
c:
	g = i
	goto d
e:
	m.StepsLeft = c
	return 0
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, k, h, s, l, f, t, i, j, n, g, e, u, o, p int32
	var v, q, d, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto d
	}
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((s+-58)&255) < 246 {
		goto b
	}
d:
	l = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto e
	}
	if j == 48 {
		d = f
		goto a
	}
e:
	n = l2 - i
	if 10 < n {
		d = f
		goto a
	}
	if j < 51 {
		goto f
	}
	if n == 10 {
		d = f
		goto a
	}
f:
	g = i + 1
	e = j + -48
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if l2 != g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 45 {
		goto i
	}
	o = 0
	if e+-1 < o {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - e
j:
	d = 1
a:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	x = Fn5242(m, k, w, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	z = Fn5232(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto k
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	q = (v + -48) & 255
	if 9 < uint32(q) {
		d = f
		goto a
	}
	g = g + 1
	e = e*10 + q
	goto g
i:
	p = 0
	if e < p {
		d = p
		goto a
	}
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, k, l, h, t, n, f, u, i, j, o, g, e, v, p int32
	var q, w, r, d, x, y, z, A, B int32
	_, _ = y, A
	s = m.G0
	c = s - 32
	m.G0 = c
	if l3 != 0 {
		goto d
	}
	k = 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto f
	}
	if h != 45 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((t+-58)&255) < 246 {
		goto b
	}
f:
	n = c + 28
	f = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(u == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto g
	}
	if j == 48 {
		d = f
		goto a
	}
g:
	o = l2 - i
	if 10 < o {
		d = f
		goto a
	}
	if j < 51 {
		goto h
	}
	if o == 10 {
		d = f
		goto a
	}
h:
	g = i + 1
	e = j + -48
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = e
	if l2 != g {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if v != 45 {
		goto k
	}
	p = 0
	if e+-1 < p {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0 - e
l:
	d = 1
a:
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	y = Fn5242(m, l, x, c+8)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
m:
	m.G0 = c + 32
	m.StepsLeft = a
	return
d:
	k = 3
	goto e
b:
	m.StepsLeft = a - 1
	A = Fn5232(m, l, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto m
j:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	r = (w + -48) & 255
	if 9 < uint32(r) {
		d = f
		goto a
	}
	g = g + 1
	e = e*10 + r
	goto i
k:
	q = 0
	if e < q {
		d = q
		goto a
	}
	goto l
c:
	m.StepsLeft = a
	return
}
func Fn3479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, k, h, s, l, f, t, i, j, n, g, e, u, o, p int32
	var v, q, d, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto d
	}
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((s+-58)&255) < 246 {
		goto b
	}
d:
	l = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto e
	}
	if j == 48 {
		d = f
		goto a
	}
e:
	n = l2 - i
	if 10 < n {
		d = f
		goto a
	}
	if j < 51 {
		goto f
	}
	if n == 10 {
		d = f
		goto a
	}
f:
	g = i + 1
	e = j + -48
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if l2 != g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 45 {
		goto i
	}
	o = 0
	if e+-1 < o {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - e
j:
	d = 1
a:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	x = Fn5242(m, k, w, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	z = Fn5232(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto k
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	q = (v + -48) & 255
	if 9 < uint32(q) {
		d = f
		goto a
	}
	g = g + 1
	e = e*10 + q
	goto g
i:
	p = 0
	if e < p {
		d = p
		goto a
	}
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn3480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, k, l, h, u, n, f, v, i, j, o, g, e, w int32
	var p, q, x, r, d, y, z, A, B, C int32
	_, _ = z, B
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t&64 != 0 {
		goto d
	}
	k = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto f
	}
	if h != 45 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((u+-58)&255) < 246 {
		goto b
	}
f:
	n = c + 28
	f = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(v == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto g
	}
	if j == 48 {
		d = f
		goto a
	}
g:
	o = l2 - i
	if 10 < o {
		d = f
		goto a
	}
	if j < 51 {
		goto h
	}
	if o == 10 {
		d = f
		goto a
	}
h:
	g = i + 1
	e = j + -48
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	if l2 != g {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w != 45 {
		goto k
	}
	p = 0
	if e+-1 < p {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - e
l:
	d = 1
a:
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	z = Fn5242(m, l, y, c+8)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	k = 6
	goto e
b:
	m.StepsLeft = b - 1
	B = Fn5232(m, l, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto m
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	r = (x + -48) & 255
	if 9 < uint32(r) {
		d = f
		goto a
	}
	g = g + 1
	e = e*10 + r
	goto i
k:
	q = 0
	if e < q {
		d = q
		goto a
	}
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn3483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, k, h, s, l, f, t, i, j, n, g, e, u, o, p int32
	var v, q, d, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto d
	}
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((s+-58)&255) < 246 {
		goto b
	}
d:
	l = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto e
	}
	if j == 48 {
		d = f
		goto a
	}
e:
	n = l2 - i
	if 10 < n {
		d = f
		goto a
	}
	if j < 51 {
		goto f
	}
	if n == 10 {
		d = f
		goto a
	}
f:
	g = i + 1
	e = j + -48
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if l2 != g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 45 {
		goto i
	}
	o = 0
	if e+-1 < o {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - e
j:
	d = 1
a:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	x = Fn5242(m, k, w, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	z = Fn5232(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto k
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	q = (v + -48) & 255
	if 9 < uint32(q) {
		d = f
		goto a
	}
	g = g + 1
	e = e*10 + q
	goto g
i:
	p = 0
	if e < p {
		d = p
		goto a
	}
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, h, i, d, j, k, l, f, n int32
	g = m.G0
	c = g - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&8192 != 0 {
		goto b
	}
	if e&536870912 == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + f
	*(*int32)(unsafe.Add(a, uint32(c))) = k + f
	m.StepsLeft = b - 1
	Fn5345(m, l2, 8519162, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h + d
	m.StepsLeft = b - 1
	Fn5345(m, l2, 8483719, c+d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn3532(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, e, h, b, d, f, i, n, o, p, j, k, l, q int32
	if l0 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if g == 0 {
		goto a
	}
	e = l0
	h = g
	b = 0
	d = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h & 255
	if f == 32 {
		goto b
	}
	if f == 44 {
		goto b
	}
	if f == 0 {
		goto f
	}
	if b != 0 {
		goto g
	}
	i = e
h:
	j = i
i:
	k = 1
	l = e + k
	q = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	e = l
	h = q
	b = j
	d = d + k
	goto e
a:
	m.StepsLeft = a
	return
c:
	j = 0
	goto i
f:
	if b == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn3533(m, b, d-b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
j:
	p = *(*int32)(unsafe.Add(c, _consts[111]))
	m.StepsLeft = a - 1
	Fn5208(m, p)
	c = m.M
	a = m.StepsLeft
	goto a
b:
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3533(m, b, d-b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	goto c
g:
	i = b
	goto h
d:
	m.StepsLeft = a
	return
}
func Fn3533(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, d, e, h, i, j, k, l, n, f, g, o, p, q, r int32
	var s, t, v, w, x, y, z int32
	_ = x
	u = m.G0
	c = u - 16
	m.G0 = c
	switch l1 + -3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	w = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	x = Fn5249(m, w, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8563262, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto g
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	if v == 1953069157 {
		goto b
	}
	goto a
f:
	f = l0
	g = 8485100
	o = 5
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if p != q {
		goto i
	}
	r = 1
	s = o + -1
	if s != 0 {
		f = f + r
		g = g + r
		o = s
		goto h
	}
	t = 0
j:
	if t != 0 {
		goto a
	}
	goto b
d:
	d = l0
	e = 8490504
	h = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i != j {
		goto l
	}
	k = 1
	l = h + -1
	if l != 0 {
		d = d + k
		e = e + k
		h = l
		goto k
	}
	n = 0
m:
	if n == 0 {
		goto b
	}
	goto a
l:
	n = i - j
	goto m
i:
	t = p - q
	goto j
c:
	m.StepsLeft = a
	return
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, c, k, d, l, n, o, p, e int32
	var q, r int64
	m.StepsLeft = b - 1
	f = Fn3634(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	e = 0
f:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	goto e
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&-1008 != 0 {
		e = 0
		goto f
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, d, e, f, k, l, n, o, p, q, g, r int32
	_, _ = h, n
	h = 324
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = l0
	m.StepsLeft = b - 1
	c = Fn5415(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l3 == d {
		goto c
	}
	base.MemoryCopy(m, e, l2, l3)
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l3))) = uint8(f)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, l4, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[112])) = i
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, d, e, f, k, l, n, o, p, g, q int32
	_ = h
	h = 324
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = l0
	m.StepsLeft = b - 1
	c = Fn5415(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l3 == d {
		goto c
	}
	base.MemoryCopy(m, e, l2, l3)
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l3))) = uint8(f)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l1, c, f)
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
	g = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[112])) = i
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, c, q, r, s, t, f, g, u, v, w, h, i, x, j int32
	var k, l, y, z, A, B, n, d, o int32
	var C int64
	p = m.G0
	e = 16
	c = p - e
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = q + e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8550478
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = t + 16
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	m.StepsLeft = b - 1
	v = Fn4900(m, c+8, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = v
	if l2 != 0 {
		goto f
	}
	o = 8485079
g:
	*(*int32)(unsafe.Add(a, uint32(l7))) = o
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = 8581403
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	g = f
	goto d
e:
	m.StepsLeft = b
	return
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h != 10 {
		j = l2
		k = h
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = x
h:
	l = k & 255
	switch l {
	case 0:
		n = 8464064
		goto b
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn3416(m, l)
	a = m.M
	b = m.StepsLeft
	d = B
a:
	o = d
	goto g
b:
	d = n
	goto a
j:
	n = 8477836
	goto b
i:
	d = 8481809
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = A + 16
	goto a
}
func Fn3590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, h, j, k, l, n, o, p, g, q, r, s, f int32
	var t int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if int32(uint32(e)>>(uint(h)%32))&d != 0 {
		f = d
		goto a
	}
	if e&29360128 == 0 {
		g = e
		goto c
	}
	if h != 8 {
		g = e
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	t = *(*int64)(unsafe.Add(b, uint32(l0+24)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	m.StepsLeft = a - 1
	n = Fn3591(m, j, c+8, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = p
c:
	m.StepsLeft = a - 1
	q = Fn3578(m, g, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		f = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3581(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn3592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, d, x, e, y, l, z, A, n, o, B, p, C, c, D int32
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
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&32 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	z = *(*int32)(unsafe.Add(b, _consts[113]))
	if uint32(z) <= uint32(int32(uint32(l+-1)>>2)) {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	n = *(*int32)(unsafe.Add(b, uint32(A+l)))
	if n != 0 {
		c = n
		goto c
	}
g:
	m.StepsLeft = a - 1
	o = Fn4822(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if o != 0 {
		c = o
		goto c
	}
b:
	m.StepsLeft = a
	return x
c:
	if l1 == c {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	if q != 0 {
		goto j
	}
	w = 0
k:
	if w == 0 {
		goto b
	}
h:
	d = d + 8
	goto e
f:
	m.StepsLeft = a - 1
	p = Fn4831(m, e, 388)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if p == 0 {
		goto b
	}
	c = p
	goto c
d:
	m.StepsLeft = a
	return 0
a:
	w = g
	goto k
i:
	u = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto a
	}
	if f != 0 {
		u = f
		goto l
	}
	g = v
	goto a
j:
	r = q + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r + -1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+284))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		r = j
		i = i + 4
		goto m
	}
	g = t
	goto a
}
func Fn3595(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, i, j, e, k, f, l, g, n int32
	h = m.G0
	d = h - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn4806(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 16
	if j != 0 {
		goto c
	}
	e = 8452849
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e
	m.StepsLeft = a - 1
	Fn5353(m, 8450125, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = 8496501
	goto d
e:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3600(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, d, j, k, e, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[59]))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch d + -84 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	switch d + -93 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	if d == 27 {
		e = 8414750
		goto c
	}
	e = 8414702
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8435481, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[114])))
	e = k
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn5136(m, l0+i, l0+j, l0+k)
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
	f = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, r)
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
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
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
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3727(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn5133(m, l0+i, l0+j, l0+k)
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
	f = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, r)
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
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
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
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn5139(m, l0+i, l0+j, l0+k)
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
	f = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, r)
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
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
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
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h != 6 {
		goto c
	}
	e = l0 + 8
	m.StepsLeft = a - 1
	i = Fn5149(m, e, e, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	f = l0 + 8
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[115])))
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
	q = Fn3634(m, l0, c, int32(uint32(p)>>31))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5095(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = t
		v = *(*int64)(unsafe.Add(b, uint32(c)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 6 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn5149(m, l1, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[115])))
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
	o = Fn3590(m, l0, c, int32(uint32(n)>>31))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5095(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
		t = *(*int64)(unsafe.Add(b, uint32(c)))
		*(*int64)(unsafe.Add(b, uint32(l1))) = t
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, f, d, k, l int32
	var n int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	f = 2
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
e:
	m.StepsLeft = b
	return
a:
	if l0 == l1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	f = j + 1
	d = e
	goto c
b:
	m.StepsLeft = b
	return
}
func Fn3955(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k != 10 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	t = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto a
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = q
d:
	m.StepsLeft = b
	return k + 28
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 != 10 {
		f = c
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	f = i
e:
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
	goto d
c:
	m.StepsLeft = b
	return 0
}
func Fn3964(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n != 12 {
		f = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p != 0 {
		i = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 11252440
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
e:
	m.StepsLeft = b - 1
	Fn3961(m, f, i, d, l1, l0)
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
	k = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, x)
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
a:
	m.StepsLeft = b
	return 0
}
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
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
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 11252440
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 12 {
		h = c
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p
d:
	m.StepsLeft = b - 1
	Fn3969(m, l0+16, g, h, l1, l0)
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
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, u)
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
a:
	m.StepsLeft = b
	return 0
}
func Fn3977(m *base.Module, l0 int32, l1 int32) int32 {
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
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, e, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 11252440
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 12 {
		h = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
d:
	m.StepsLeft = b - 1
	Fn3961(m, l0+k, g, h, l1, l0)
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
	j = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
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
	m.StepsLeft = b
	return x + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3984(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g != 12 {
		c = d
		i = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	}
	if i&255 != 4 {
		m.StepsLeft = b - 1
		u = Fn3983(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		v = m.ExcPending
		if v != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return u
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j + 1
	if j <= e {
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		r = *(*int32)(unsafe.Add(a, uint32(c)+4))
		s = *(*int32)(unsafe.Add(a, uint32(c)+8))
		l = e
		n = s
		o = r
	} else {
		k = 5
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
		l = 0
		n = k
		o = 1105199104
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = b
	return l1 + 28
}
func Fn3990(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g != 12 {
		c = d
		i = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	}
	if i&255 != 4 {
		m.StepsLeft = b - 1
		u = Fn3989(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		v = m.ExcPending
		if v != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return u
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j + -1
	if e < j {
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		r = *(*int32)(unsafe.Add(a, uint32(c)+4))
		s = *(*int32)(unsafe.Add(a, uint32(c)+8))
		l = e
		n = s
		o = r
	} else {
		k = 5
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
		l = 2097152
		n = k
		o = -1042284544
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = b
	return l1 + 28
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k != 6 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = n
	h = l1
d:
	m.StepsLeft = b
	return h + 28
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	o = Fn5123(m, c)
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
	g = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = w
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn4070(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3655(m, l0+4, k, d+12, l+n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		if g&65280 == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		}
		h = l1 + 28
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = p
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn4258(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5351(m, e, 8397881, e)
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
	g = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, p)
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
	i = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, v)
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
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5351(m, e, 8474265, e)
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
	g = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, p)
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
	i = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, v)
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
func Fn4330(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l == 10 {
		g = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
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
	Fn5342(m, 8, 8494179, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q
b:
	m.StepsLeft = b
	return g + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, i, c, j, f, k, g, l, n, d, o, p, q, r int32
	var s int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	if e != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	q = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return q
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	d = Fn5391(m)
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
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto b
}
func Fn4390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, h, i, d, j, o, k, p, q, r, s, e, f, t int32
	var l, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = g + n
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = h + -1
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(i) < uint32(j) {
		k = i
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if o&64 == 0 {
		goto a
	}
	k = j
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+k<<4)+11)))
	if q&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn4389(m, l0, l1, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	m.StepsLeft = b
	return r
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
d:
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b
	return 0
}
func Fn4398(m *base.Module, l0 int32, l1 int32) int32 {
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
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = q
d:
	m.StepsLeft = b
	return k + 28
b:
	if f&65280 == 0 {
		d = c
		goto a
	}
	if f&255 != 10 {
		g = c
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	g = i
e:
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
	goto d
c:
	m.StepsLeft = b
	return 0
}
func Fn4425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, r, f, g, j, s, t, u, v, e, h, w, x int32
	var k, y, l, z, n, A, o, B, C, D, i int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 7 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	f = r + d*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g+-1) {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if j == 255 {
		goto d
	}
	s = j + -1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(s)
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t == d {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5219(m, d)
	a = m.M
	b = m.StepsLeft
i:
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	if d != u+-1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[116]))
	e = d
	h = d*12 + v + -12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != 0 {
		goto f
	}
	e = e + -1
	h = h + -12
	goto j
a:
	m.StepsLeft = b
	return i + 28
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = D
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	goto b
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z == 0 {
		i = l1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		i = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto g
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto g
	}
	goto b
e:
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	goto e
k:
	m.StepsLeft = b
	return 0
}
func Fn4461(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
c:
	m.StepsLeft = b - 1
	c = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn4478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, n, z, c, f, A, o, p, g, q, d, e, B, r int32
	var C, D, s, h, t, i, u, j, E, F, G, H, v, I, J, K int32
	var k, L, N, w, O, P int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(x+y)))
	if l != 0 {
		w = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[119]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f+(A|o)<<2)))
	if p == -1 {
		goto b
	}
	g = f + p
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == c {
		i = g
		goto c
	}
	d = g
	e = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B != o {
		goto a
	}
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != C {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn7207(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		i = d
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == -1 {
		goto b
	}
	h = f + s
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != c {
		d = h
		e = t
		goto e
	}
	i = h
c:
	u = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E&8 != 0 {
		k = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if F != 1 {
		v = 0
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	v = H
h:
	m.StepsLeft = b - 1
	I = Fn3089(m, j, v, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[59]))
	if K != 0 {
		goto j
	}
	k = I
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = k
	w = k
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O))) = w
	m.StepsLeft = b
	return l1 + 28
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
b:
	u = 0
	goto f
i:
	m.StepsLeft = b
	return 0
}
func Fn4480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, e, k, f, l, g, n, d, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, _consts[59]))
	if i != 0 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = j & 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if e == 18 {
		goto c
	}
	if e == 34 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+k)+8)) = c | 2
	m.StepsLeft = a
	return l1 + 28
b:
	m.StepsLeft = a - 1
	o = Fn3659(m, l0, h)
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
d:
	if c != 0 {
		goto f
	}
	m.StepsLeft = a
	return l1 + 56
c:
	if c != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = int32(*(*uint8)(unsafe.Add(b, _consts[120])))
	if l != 1 {
		d = f
		goto a
	}
	h = f
	goto b
f:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[120])))
	if n == 1 {
		h = g
		goto b
	}
	d = g
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn4513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, j, f, k, l, n, c, o, g, p, q, r, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + h
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	f = j + e*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if k&6 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5095(m, l0+l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4539(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n != 0 {
		c = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = 11252440
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto a
	}
	if i&255 != 10 {
		f = c
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if p == 0 {
		d = k
		goto a
	}
	f = k
d:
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
	*(*int32)(unsafe.Add(a, _consts[76])) = s
	m.StepsLeft = b - 1
	Fn3236(m, e, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return 1
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn4557(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn5156(m, l0+i, l0+j, l0+k)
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
	f = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, r)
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
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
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
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4586(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto a
	}
	if h != 10 {
		k = d
		l = h
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
f:
	if l&255 == 4 {
		n = k
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x&4 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(y) <= uint32(e) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = z + e<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A != 0 {
		g = o
		goto c
	}
b:
	g = 0
c:
	if g == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if F == 1 {
		u = s
		goto d
	}
	i = s
e:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	I = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	i = I
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if H != 1 {
		i = t
		goto e
	}
	u = t
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (B|e)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto b
	}
	f = p + r
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C != e {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		g = f
		goto c
	}
k:
	q = f + 12
	goto j
i:
	m.StepsLeft = b
	return 0
}
func Fn4587(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto a
	}
	if h != 10 {
		k = d
		l = h
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = w
f:
	if l&255 == 4 {
		n = k
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y&4 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) <= uint32(e) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = A + e<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B != 0 {
		g = o
		goto c
	}
b:
	g = 0
c:
	if g == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if G == 1 {
		u = s
		goto d
	}
	i = s
e:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	J = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	i = J
	goto e
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if I != 1 {
		i = t
		goto e
	}
	u = t
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (C|e)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto b
	}
	f = p + r
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != e {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E == 0 {
		g = f
		goto c
	}
k:
	q = f + 12
	goto j
i:
	m.StepsLeft = b
	return 0
}
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch o + -6 {
	case 0:
		s = d
		goto b
	default:
		q = d
		r = o
	case 4:
		goto g
	}
h:
	if r&255 == 6 {
		s = q
		goto b
	}
	m.StepsLeft = b
	return l1 + 28
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		g = u
		goto i
	}
	m.StepsLeft = b - 1
	G = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
i:
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if v == -1 {
		goto c
	}
	i = h + v
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w == c {
		k = i
		goto d
	}
	e = i
	f = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != g {
		goto a
	}
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != K {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn7207(m, f+16, c+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == -1 {
		goto c
	}
	j = h + y
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if z != c {
		e = j
		f = z
		goto j
	}
	k = j
d:
	l = k
k:
	if l == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	A = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if O == 1 {
		C = A
		goto e
	}
	n = A
f:
	m.StepsLeft = b
	return n
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = E
	goto h
e:
	m.StepsLeft = b - 1
	R = Fn3659(m, l0, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto m
	}
	n = R
	goto f
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if Q != 1 {
		n = B
		goto f
	}
	C = B
	goto e
c:
	l = 0
	goto k
m:
	m.StepsLeft = b
	return 0
}
func Fn4597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, s, g, t, u, e, v, w, j, k, x, l, n int32
	var o, y, z, A, B, p, f, C, D, h, i, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		h = 6
		i = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	h = 262
	i = g
b:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return E + 28
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 10 {
		l = c
		n = j
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = x
e:
	o = n & 255
	switch o {
	case 0:
		p = 8464064
		goto c
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 8:
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn3416(m, o)
	a = m.M
	b = m.StepsLeft
	f = B
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8457621, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = 0
	i = l0 + D
	goto b
c:
	f = p
	goto a
g:
	p = 8477836
	goto c
f:
	f = 8481809
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = A + 16
	goto a
i:
	m.StepsLeft = b
	return 0
}
func Fn4599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, e, n, o, c, p, q, f, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = b - 1
	Fn5351(m, d, 8415872, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503264, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		f = 6
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = 262
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	if r == 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn4617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, d, H, e, j, I, r, s, k, t, f, g, J, u int32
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
	switch H + -4 {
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if Y != 1 {
		q = D
		goto b
	}
	E = D
m:
	m.StepsLeft = b - 1
	Z = Fn3659(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	q = Z
b:
	m.StepsLeft = b
	return q
c:
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	C = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if W != 0 {
		E = C
		goto m
	}
	q = C
	goto b
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&4 == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(P) <= uint32(h) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = Q + h<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		o = y
		goto e
	}
d:
	o = 0
e:
	p = o
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	d = N + 8
	goto h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(j+(I|r)<<2)))
	if s == -1 {
		goto f
	}
	k = j + s
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == e {
		n = k
		goto g
	}
	f = k
	g = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if J != r {
		goto a
	}
	if g == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != K {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn7207(m, g+16, e+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		n = f
		goto g
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto f
	}
	l = j + v
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != e {
		f = l
		g = w
		goto p
	}
	n = l
g:
	x = n
q:
	p = x
	goto c
f:
	x = 0
	goto q
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = z + (S|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto d
	}
	i = z + B
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if T != h {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U == 0 {
		o = i
		goto e
	}
s:
	A = i + 12
	goto r
n:
	m.StepsLeft = b
	return 0
}
func Fn4639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, k, e, f, c, l, n, g, o, h, p, q, r, s int32
	var t, u, v, w int32
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = d
	k = *(*int32)(unsafe.Add(a, _consts[121]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k+e<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c&d == i {
		g = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(l+c)))
	g = n
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 1 {
		goto c
	}
	h = 11164416
d:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(g+p<<2)))
	if q == 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3597(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	u = *(*int32)(unsafe.Add(a, uint32(t+e<<2)))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, l0+s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
c:
	h = 11164420
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, w, e, x, n, y, z, o, A, B, C, D, i, c int32
	var E, p, q, j, k, r, s, F, G, t, f, u, g, v int32
	h = l1 + 4
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = base.B2i32(uint32(h+l<<3) <= uint32(d))
	if uint32(h+l<<3) <= uint32(d) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if x&32 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, _consts[113]))
	if uint32(y) <= uint32(int32(uint32(n+-1)>>2)) {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	o = *(*int32)(unsafe.Add(b, uint32(z+n)))
	if o != 0 {
		c = o
		goto f
	}
e:
	m.StepsLeft = a - 1
	A = Fn4822(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	i = A
h:
	if i == 0 {
		goto b
	}
	c = i
f:
	if l2 == c {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if E&1 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+268))
	if p != 0 {
		goto k
	}
	v = 0
l:
	if v == 0 {
		goto b
	}
i:
	d = d + 8
	goto c
b:
	m.StepsLeft = a
	return w
d:
	m.StepsLeft = a - 1
	C = Fn4782(m, e, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		i = C
		goto h
	}
g:
	m.StepsLeft = a
	return 0
a:
	v = g
	goto l
j:
	t = l2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto a
	}
	if f != 0 {
		t = f
		goto m
	}
	g = u
	goto a
k:
	q = p + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q + -1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		g = s
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+284))
	G = *(*int32)(unsafe.Add(b, uint32(F+j)))
	if G != c {
		q = k
		j = j + 4
		goto n
	}
	g = s
	goto a
}
func Fn4811(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, k, d, l, n, o, p, i, f, q, j int32
	g = *(*int32)(unsafe.Add(a, _consts[123]))
	if g != -1 {
		j = g
		goto b
	}
	h = 11252760
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return j
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f = l
c:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = q
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 1 {
		goto f
	}
h:
	h = c + 32
	goto d
g:
	n = *(*int32)(unsafe.Add(a, _consts[59]))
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
	i = *(*int32)(unsafe.Add(a, _consts[124]))
	if i != 0 {
		f = i
		goto c
	}
a:
	f = d
	goto c
}
func Fn4840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, d, h, i, j, k int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[125]))
	if e == 0 {
		f = 1
		goto b
	}
	if e == 2147483647 {
		goto c
	}
	f = e
b:
	m.StepsLeft = a - 1
	d = Fn5390(m)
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
	i = Fn5239(m, 11252816, f, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8396151, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4875(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(b, _consts[126]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[126])) = 0
b:
	d = *(*int32)(unsafe.Add(b, _consts[127]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[127])) = 0
c:
	e = *(*int32)(unsafe.Add(b, _consts[128]))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5251(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[128])) = 0
d:
	m.StepsLeft = a - 1
	Fn5254(m, 11252240)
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
}
func Fn4894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, e, k, d, l, n, o, p, q, r int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	i = Fn5225(m, h, g, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4895(m, l0, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4896(m, q, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn5018(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, f, D, E, F, G, H, c, I, i, J, j, K, q, k, L int32
	var l, d, r, s, t, u, n, v, w, x, o, y, z, N, g, e int32
	var h, O, A, B, P, p int32
	_ = G
	C = m.G0
	f = C - 16
	m.G0 = f
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if D == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if E&64 != 0 {
		p = l0
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = F + 1
	p = l0
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return p
e:
	m.StepsLeft = a - 1
	G = Fn4906(m, l0, f+12, f+8, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	h = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = e
	A = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	B = h + 16
	if e == A {
		goto h
	}
	base.MemoryCopy(m, B, c, e)
h:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(B+e))) = uint8(P)
	p = h
	goto c
d:
	m.StepsLeft = a
	return 0
b:
	e = g - c
	goto g
a:
	r = d + -5
	s = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto i
	}
	x = u
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if N != 0 {
		x = z
		o = o + y
		goto j
	}
	g = z
	goto b
f:
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	q = 3
	k = c + q
	if k&q == 0 {
		d = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if L == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	d = l
	goto a
}
func Fn5029(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, f, k, d, l, n, o, p, q, r, g int32
	var s, t, u int64
	_ = h
	h = 11252352
	i = *(*int32)(unsafe.Add(a, _consts[130]))
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	e = j
	c = i + l0*28
	f = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == e {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	g = d
e:
	e = e + -1
	c = c + 28
	f = g
	goto a
b:
	*(*int32)(unsafe.Add(a, _consts[131])) = l0
	m.StepsLeft = b
	return f
c:
	o = 28
	p = *(*int32)(unsafe.Add(a, _consts[132]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+64))
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	g = q + r*o
	goto e
d:
	m.StepsLeft = b
	return 0
}
func Fn5052(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn4918(m, e, 198, l0, e)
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
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+120))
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
	if l1 != 3 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s | 4
c:
	m.StepsLeft = b - 1
	t = Fn92(m, 11252420, c+12)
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
}
func Fn5074(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, l, n, f, d, g, e, o, p, q int32
	_, _ = j, q
	c = *(*int32)(unsafe.Add(b, _consts[133]))
	if uint32(c) < 1073741824 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[135])))
	if h&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8580533, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = 0
	k = 1
	*(*uint8)(unsafe.Add(b, _consts[135])) = uint8(k)
	l = 257
	*(*uint16)(unsafe.Add(b, _consts[136])) = uint16(l)
	m.StepsLeft = a
	return
a:
	n = *(*int32)(unsafe.Add(b, _consts[134]))
	f = 131072
	if uint32(c) < uint32(f) {
		goto c
	}
	d = c + f
d:
	g = 1073741824
	if uint32(d) < uint32(g) {
		goto e
	}
	e = g
f:
	m.StepsLeft = a - 1
	o = Fn5423(m, n, e<<2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = 0
		*(*int32)(unsafe.Add(b, _consts[133])) = e
		*(*int32)(unsafe.Add(b, _consts[134])) = o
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
	e = d
	goto f
}
func Fn5099(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, h, e, p, c, d, q, i, j, r, f, g int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 7 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5221(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 775
	g = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return
c:
	h = 262
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if p&64 == 0 {
		goto d
	}
	f = h
	g = e
	goto b
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c == i {
		goto e
	}
	base.MemoryCopy(m, j, e+16, c)
e:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(r)
	f = h
	g = d
	goto b
}
func Fn5126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, f, j, k, l, n, g, o, d, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 != l1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == h {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(i) {
		goto e
	}
	d = c
a:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn5262(m, d, p, 117, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	g = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = g
	goto a
e:
	m.StepsLeft = b - 1
	f = Fn5221(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		d = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n
	goto a
b:
	m.StepsLeft = b
	return
}
func Fn5142(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d != 10 {
		e = l1
		j = d
		goto d
	}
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
d:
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
		goto e
	}
b:
	m.StepsLeft = a - 1
	r = Fn5140(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto f
	}
	l = 3
g:
	c = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
f:
	l = 2
	goto g
}
func Fn5183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, f, i, k, e, l, d, n, o, p, j int32
	g = 0
	h = l0 + l1
	c = g
c:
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[137]))))
	if i == k {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn5415(m, l1+1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, e, l0, c)
b:
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(d) {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(b, uint32(d+(e-l0)))) = uint8(o)
	d = d + 1
	goto f
a:
	m.StepsLeft = a
	return j
g:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(e+l1))) = uint8(p)
	j = e
	goto a
d:
	c = c + 1
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn5198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, z, A, B, e, f, C, q, g, r, c, d, D, h, E, i int32
	var j, k, s, t, u, v, w, l, x, n, y, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 0 {
		e = p
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	A = Fn5286(m, l1+16, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = B
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f+(C|e)<<2)))
	if q == -1 {
		goto b
	}
	g = f + q
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == l1 {
		o = g
		goto c
	}
	c = g
	d = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != e {
		goto a
	}
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != E {
		goto a
	}
	i = 0
	if h == i {
		l = i
		goto d
	}
	j = d + 16
	k = l1 + 16
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t != u {
		goto h
	}
	v = 1
	w = s + -1
	if w != 0 {
		j = j + v
		k = k + v
		s = w
		goto g
	}
	l = i
d:
	if l == 0 {
		o = c
		goto c
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto b
	}
	n = f + x
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != l1 {
		c = n
		d = y
		goto f
	}
	o = n
c:
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b
	return 0
h:
	l = t - u
	goto d
}
func Fn5206(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, n, e, o, p, f, q, r, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if k&128 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn5420(m, c<<5)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
c:
	h = 0
	i = h - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	d = c << 3
	j = g + d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = j
	if d == h {
		goto d
	}
	base.MemoryFill(m, j+i<<2, int32(255), d)
d:
	m.StepsLeft = a
	return
b:
	if c != 8 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn5402(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
		p = 16
		*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(p)
		f = 64
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e + f
		base.MemoryFill(m, e, int32(255), f)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	q = Fn5415(m, c<<5)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
	goto c
}
func Fn5269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, n, d, e, j, o, p, f, g, k, q, r, h, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(i) <= uint32(c) {
		l = -1
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if n&4 == 0 {
		goto d
	}
	d = c<<4 + -8
	e = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	j = e + -1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+d))))
	if p == 0 {
		d = d + -16
		e = j
		goto e
	}
	h = j
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	l = 0
c:
	m.StepsLeft = a
	return l
a:
	h = i
	goto b
d:
	f = c*24 + -16
	g = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto a
	}
	k = g + -1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+f))))
	if r == 0 {
		f = f + -24
		g = k
		goto f
	}
	h = k
	goto b
}
func Fn5295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, d, f, k, l, n, o, c, g, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + -1
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = d&-8 + 24
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5420(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = k
	g = 150
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0+16, d)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g | e&512
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(p)
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	n = Fn5415(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		g = 22
		goto d
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var j, v, w, x, y, k, l, e, f, z, A, n, o, p, q, c int32
	var g, B, d, C, D, E, F, r, h, G, s, t, u, i, H, I int32
	var J int32
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	j = base.I32_ctz(l0)
	if 14 < uint32(j) {
		goto a
	}
	if int32(1)<<(uint(j)%32)&30671 != 0 {
		goto g
	}
a:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	i = u
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[102]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
h:
	m.StepsLeft = b
	return
g:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, _consts[22]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = w
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		i = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	if base.B2i32(y != 0) == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	if k != 0 {
		n = k
		goto d
	}
	l = 11252760
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e != 0 {
		goto j
	}
	o = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	if p != -1 {
		s = p
		goto e
	}
	q = 11252760
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c != 0 {
		goto m
	}
	t = 0
n:
	i = t
	goto c
d:
	o = n
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)+100))
	n = A
	goto d
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto p
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z != 1 {
		goto o
	}
p:
	l = e + 32
	goto i
e:
	t = s
	goto n
q:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+64))
	h = C
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = G
	goto e
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto s
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 1 {
		goto q
	}
s:
	q = c + 32
	goto l
r:
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	if D == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if E != 149 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	if r != 0 {
		h = r
		goto f
	}
b:
	h = d
	goto f
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d, l, n, e, o, p, q, r int32
	_, _ = j, o
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	g = *(*int32)(unsafe.Add(b, _consts[59]))
	if g == -1 {
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[140]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	m.StepsLeft = a - 1
	j = Fn5311(m, c+8, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = *(*int32)(unsafe.Add(b, _consts[76]))
	if l == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[138])))
	if n&1 != 0 {
		goto b
	}
	if l0 != 0 {
		goto d
	}
	e = i
e:
	m.StepsLeft = a - 1
	o = Fn3385(m, e, d, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8435481, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
d:
	e = l0
	goto e
}
func Fn5357(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, j, k, l, n, d, f, w, e, x, y int32
	var z, A, o, g, B, p, q, h, i, C, D, E int32
	_ = C
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	h = t + 16
	i = u
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	C = Fn5312(m, c+12, 0, 8434949, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return E
e:
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	if v == 0 {
		h = 8449684
		i = 0
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn4810(m)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto g
	}
	k = 8519145
h:
	l = *(*int32)(unsafe.Add(a, _consts[123]))
	if l != -1 {
		p = l
		goto c
	}
	n = 11252760
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d != 0 {
		goto j
	}
	q = 0
k:
	h = k
	i = q
	goto b
g:
	k = j + 16
	goto h
c:
	q = p
	goto k
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+64))
	g = x
d:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = B
	goto c
j:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto n
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 1 {
		goto l
	}
n:
	n = d + 32
	goto i
m:
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	if y == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if z != 149 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	if o != 0 {
		g = o
		goto d
	}
a:
	g = e
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn5372(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, f, i, j, e, k, l, n, o, g, p, q int32
	_ = l
	h = m.G0
	d = h - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+148))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l0) <= uint32(f-i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if j == 0 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	e = Fn7236(m, l0)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	k = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	l = Fn5239(m, k, int32(uint32(e)>>3), d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = o + l0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	m.G0 = d + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn5375(m)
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
	m.StepsLeft = b - 1
	Fn5374(m, c, 8559299, f, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn5388(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5389(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5390(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5391(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5392(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5393(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 5)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5394(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 6)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5395(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 7)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5396(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 80
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5397(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 96)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 9)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5398(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 128
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+124))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 11)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5399(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 160
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+156))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5400(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 192
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+188))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 13)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5401(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 224)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 224
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+220))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 14)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5402(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+252))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 15)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5403(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 320)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 320
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+316))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5404(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, g, h, d, f, r, s, i, j int32
	var t, u, v int32
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = q + 1024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+1020))
	i = r ^ s
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = f
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = g
	goto d
g:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	t = Fn5377(m, c, 23)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn5439(m *base.Module) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, k, l, n, o, p, q, e, f, h, g, i, r, s, j int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[141]))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == c {
		e = c
		f = c
		h = c
		g = c
		i = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+216))
	n = *(*int32)(unsafe.Add(a, uint32(b)+212))
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = *(*int32)(unsafe.Add(a, uint32(b)+204))
	q = *(*int32)(unsafe.Add(a, uint32(b)+200))
	e = p
	f = o
	h = n
	g = q
	i = l
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = d - 1
	r = Fn5369(m, b)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto a
	}
	if g == 0 {
		j = c
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = d
	return r
c:
	m.StepsLeft = d
	return 0
}
func Fn5488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, j, h, c, i, k, d, e, f, l, n, o int32
	g = 0
	j = *(*int32)(unsafe.Add(b, _consts[142]))
	if g < j {
		goto a
	}
	h = g
b:
	c = g
	i = 10181840
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == c {
		d = h
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	if k < l0 {
		goto e
	}
	d = c
d:
	e = l0
	f = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f < 1 {
		goto g
	}
	l = e&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(l)
	e = int32(uint32(e) >> 6)
	f = f + -1
	goto f
a:
	h = j
	goto b
e:
	c = c + 1
	i = i + 4
	goto c
g:
	n = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[143])))
	o = n | e
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	m.StepsLeft = a
	return d + 1
}
func Fn5555(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = (n + -48) & 255
	if 9 < uint32(g) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((j+-48)&255) <= 9 {
		goto d
	}
	e = b + 2
e:
	if i != 0 {
		k = e
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 125 {
		f = c
		goto a
	}
	k = e + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = 1
a:
	return f
b:
	b = d
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g*10 + j + -48
	e = b + 3
	goto e
}
func Fn5572(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, o, D, c, E, h, F, i, G, p, j, H, k, d, q int32
	var r, s, t, l, u, v, w, n, x, y, I, f, e, g, J, z int32
	var A, K int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	o = *(*int32)(unsafe.Add(b, _consts[144]))
	if 5 < uint32(o) {
		c = 8439109
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[145])))
	c = D
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	z = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	A = g + 16
	if e == z {
		goto h
	}
	base.MemoryCopy(m, A, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(A+e))) = uint8(K)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	q = d + -5
	r = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	l = r + s
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = l
		goto i
	}
	w = t
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if I != 0 {
		w = y
		n = n + x
		goto j
	}
	f = y
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		f = i
		goto b
	}
	p = 3
	j = c + p
	if j&p == 0 {
		d = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if H == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn5587(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, d, l, n, o, e, p, q, r, f, s int32
	var t, u int32
	m.StepsLeft = a - 1
	Fn5251(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	c = *(*int32)(unsafe.Add(b, _consts[146]))
	if c == h {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5466(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(b, _consts[146])) = j
b:
	k = 0
	d = *(*int32)(unsafe.Add(b, _consts[147]))
	if d == k {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5467(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(b, _consts[147])) = n
c:
	o = 0
	e = *(*int32)(unsafe.Add(b, _consts[148]))
	if e == o {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5468(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(b, _consts[148])) = q
d:
	r = 0
	f = *(*int32)(unsafe.Add(b, _consts[149]))
	if f == r {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5526(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(b, _consts[149])) = t
e:
	m.StepsLeft = a - 1
	Fn5251(m, 11255184)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn5596(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if base.B2i32(uint32(j+-48) < 10)|base.B2i32(uint32(j|32+-97) < 26) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 467, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5598(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if uint32((p|32+-97)&255) < 26 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	j = 0
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 468, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5599(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, c, o, f, p, g, h, i, d, j, k, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != 6 {
		goto c
	}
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
	if base.B2i32(uint32(j) < 32)|base.B2i32(j == 127) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	k = 0
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 470, k, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5600(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, c, l, f, n, g, h, i, d, o, p int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n != 6 {
		goto c
	}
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
	if uint32((o+-48)&255) < 10 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 471, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5601(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if uint32((p+-97)&255) < 26 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	j = 0
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 473, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5602(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if uint32((p+-33)&255) < 94 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	j = 1
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 472, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5603(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if uint32((p+-32)&255) < 95 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	j = 1
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 474, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5604(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, j, r, k, l, s int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q != 6 {
		goto c
	}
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
	if 93 < uint32(j+-33) {
		k = 0
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn7074(m, j)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(r == 0)
g:
	if k != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	l = 0
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 475, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5606(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if uint32((p+-65)&255) < 26 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	j = 0
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 477, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5607(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto c
	}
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
	if base.B2i32(uint32(j+-48) < 10)|base.B2i32(uint32(j|32+-97) < 6) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 478, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn5621(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, e, n, i, x, y, z, o, A, B, C, f, p, D, E, Q int32
	var q, j, F, g, r, G, H, k, s, t, I, J, R, u, l, K int32
	var h, v, L, N, c, d, w, S, T, U, V, W, O int32
	P = m.G0
	e = P - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	i = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = base.I32_rotr(n&i, x) | base.I32_rotr(n, y)&i
	z = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = base.I32_rotr(z&i, x) | base.I32_rotr(z, y)&i
	o = 10316720
	A = 56
	B = int32(uint32(n)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	f = C - B
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	D = 3
	E = p + f<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = E
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = Q + base.B2i32(uint32(E) < uint32(p)) + int32(uint32(f)>>29)
	q = int32(uint32(p)>>(uint(D)%32)) & 63
	j = 64 - q
	if uint32(j) <= uint32(f) {
		F = l1 + 40
		if j == 0 {
		} else {
			base.MemoryCopy(m, F+q, o, j)
		}
		m.StepsLeft = a - 1
		Fn5620(m, l1, F)
		b = m.M
		a = m.StepsLeft
		g = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(g+63) < uint32(f) {
				m.StepsLeft = a - 1
				Fn5620(m, l1, o+g)
				b = m.M
				a = m.StepsLeft
				g = g + 64
				continue
			}
			break
			break
		}
		r = g
		G = 0
	} else {
		r = 0
		G = q
	}
	H = f - r
	if H == 0 {
	} else {
		base.MemoryCopy(m, l1+G+40, o+r, H)
	}
	k = 8
	s = e + k
	t = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	I = 64
	J = t + I
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = J
	R = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = R + base.B2i32(uint32(J) < uint32(t)) + 0
	u = int32(uint32(t)>>3) & 63
	l = I - u
	if uint32(l) <= uint32(k) {
		K = l1 + 40
		if l == 0 {
		} else {
			base.MemoryCopy(m, K+u, s, l)
		}
		m.StepsLeft = a - 1
		Fn5620(m, l1, K)
		b = m.M
		a = m.StepsLeft
		h = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h+63) < uint32(k) {
				m.StepsLeft = a - 1
				Fn5620(m, l1, s+h)
				b = m.M
				a = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		v = h
		L = 0
	} else {
		v = 0
		L = u
	}
	N = k - v
	if N == 0 {
	} else {
		base.MemoryCopy(m, l1+L+40, s+v, N)
	}
	c = l0
	d = l1
	w = 8
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if w == 0 {
			break
		}
		S = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(S)
		T = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
		*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(T)
		U = *(*int32)(unsafe.Add(b, uint32(d)))
		V = int32(uint32(U) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(V)
		W = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(W)
		O = 4
		c = c + O
		d = d + O
		w = w + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn5625(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, e, n, i, x, y, z, o, A, B, C, f, p, D, E, Q int32
	var q, j, F, g, r, G, H, k, s, t, I, J, R, u, l, K int32
	var h, v, L, N, c, d, w, S, T, U, V, W, O int32
	P = m.G0
	e = P - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	i = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = base.I32_rotr(n&i, x) | base.I32_rotr(n, y)&i
	z = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = base.I32_rotr(z&i, x) | base.I32_rotr(z, y)&i
	o = 10316720
	A = 56
	B = int32(uint32(n)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	f = C - B
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	D = 3
	E = p + f<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = E
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = Q + base.B2i32(uint32(E) < uint32(p)) + int32(uint32(f)>>29)
	q = int32(uint32(p)>>(uint(D)%32)) & 63
	j = 64 - q
	if uint32(j) <= uint32(f) {
		F = l1 + 40
		if j == 0 {
		} else {
			base.MemoryCopy(m, F+q, o, j)
		}
		m.StepsLeft = a - 1
		Fn5620(m, l1, F)
		b = m.M
		a = m.StepsLeft
		g = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(g+63) < uint32(f) {
				m.StepsLeft = a - 1
				Fn5620(m, l1, o+g)
				b = m.M
				a = m.StepsLeft
				g = g + 64
				continue
			}
			break
			break
		}
		r = g
		G = 0
	} else {
		r = 0
		G = q
	}
	H = f - r
	if H == 0 {
	} else {
		base.MemoryCopy(m, l1+G+40, o+r, H)
	}
	k = 8
	s = e + k
	t = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	I = 64
	J = t + I
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = J
	R = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = R + base.B2i32(uint32(J) < uint32(t)) + 0
	u = int32(uint32(t)>>3) & 63
	l = I - u
	if uint32(l) <= uint32(k) {
		K = l1 + 40
		if l == 0 {
		} else {
			base.MemoryCopy(m, K+u, s, l)
		}
		m.StepsLeft = a - 1
		Fn5620(m, l1, K)
		b = m.M
		a = m.StepsLeft
		h = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h+63) < uint32(k) {
				m.StepsLeft = a - 1
				Fn5620(m, l1, s+h)
				b = m.M
				a = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		v = h
		L = 0
	} else {
		v = 0
		L = u
	}
	N = k - v
	if N == 0 {
	} else {
		base.MemoryCopy(m, l1+L+40, s+v, N)
	}
	c = l0
	d = l1
	w = 7
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if w == 0 {
			break
		}
		S = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(S)
		T = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
		*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(T)
		U = *(*int32)(unsafe.Add(b, uint32(d)))
		V = int32(uint32(U) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(V)
		W = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(W)
		O = 4
		c = c + O
		d = d + O
		w = w + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	a := m.M
	var d, b, c int32
	var f, g, h, i, j, k, l, n, o, p, q, r int64
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if (l2+7)&-8 == d {
			break
		}
		b = l0 + d
		c = l1 + d
		f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
		g = int64(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(g)
		h = *(*int64)(unsafe.Add(a, uint32(c)))
		i = int64(uint64(h) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(i)
		j = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(j)
		k = *(*int64)(unsafe.Add(a, uint32(c)))
		l = int64(uint64(k) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(l)
		n = *(*int64)(unsafe.Add(a, uint32(c)))
		o = int64(uint64(n) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(o)
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		q = int64(uint64(p) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(q)
		r = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(r)
		d = d + 8
		continue
		break
	}
	m.StepsLeft = e
	return
}
func Fn5756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, k, l, x, d, c, g, y, e, P, Q, R, S, T, U, V int32
	var W, f, X, z, n, Y, A, o, Z, B, p, aa, C, q, ab, D int32
	var r, ac, E, F, ad, s, G, ae, H, I, i, af, t, ag, ah, h int32
	var J, K, ai, L, N, O, aj, j int32
	var u, v int64
	w = 0
	base.MemoryFill(m, l0, w, int32(48))
	if l1 == w {
		goto a
	}
	k = 8508175
	l = 4
	x = 0
	d = 5381
	c = x
	g = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = l + g
	if uint32(y) < 8 {
		goto j
	}
	e = 33
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	d = (((((((d*e+P)*e+Q)*e+R)*e+S)*e+T)*e+U)*e+V)*e + W
	c = c + 8
	g = g + -8
	goto i
k:
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 606290984
	m.StepsLeft = b
	return
a:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7046029290881679360
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	m.StepsLeft = b
	return
l:
	if h == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 10 {
		L = h
		N = J
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ai
m:
	if N&255 == 4 {
		goto k
	}
	O = 0
	m.StepsLeft = b - 1
	Fn6840(m, O, 8192, 8555872, O)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto n
	}
	goto a
j:
	f = k - g
	switch y {
	default:
		s = d
	case 1:
		goto o
	case 2:
		D = d
		r = f
		goto c
	case 3:
		goto p
	case 4:
		B = d
		p = f
		goto d
	case 5:
		goto q
	case 6:
		z = d
		n = f
		goto e
	case 7:
		goto r
	}
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = G + (ae|s)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != -1 {
		goto u
	}
	h = 0
v:
	goto l
f:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	s = E*33 + ad
	goto s
c:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	E = D*33 + ac
	F = r + 1
	goto f
g:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	D = C*33 + ab
	r = q + 1
	goto c
d:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	C = B*33 + aa
	q = p + 1
	goto g
h:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = A*33 + Z
	p = o + 1
	goto d
e:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = z*33 + Y
	o = n + 1
	goto h
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	z = d*33 + X
	n = k - g + 1
	goto e
o:
	E = d
	F = f
	goto f
p:
	C = d
	q = f
	goto g
q:
	A = d
	o = f
	goto h
u:
	i = G + I
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if af != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag != l {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn7207(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		h = i
		goto v
	}
b:
	H = i + 12
	goto t
n:
	m.StepsLeft = b
	return
}
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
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
		if d == 64 {
			break
		}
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
		u = t&i + o*r
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = n*g + n*h + o*p + int64(uint64(t)>>(uint(b)%64)) + int64(uint64(u)>>(uint(b)%64))
		*(*int64)(unsafe.Add(a, uint32(c))) = u<<(uint(b)%64) | s&i
		B = *(*int64)(unsafe.Add(a, uint32(c)+8))
		f = g*h ^ B + f
		d = d + 16
		continue
		break
	}
	m.G0 = c + 16
	v = (int64(uint64(f)>>37) ^ f) * 1609587791953885689
	m.StepsLeft = e
	return int64(uint64(v)>>32) ^ v
}
func Fn5808(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, k, s, t, u, d, e, h, v, w, x, y, z, l int32
	var n, A, o, p, B, C, f, g, i, D, E, F, G, H, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	k = 2
	s = int32(uint32(j) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	u = t<<3&56 | j<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(u)
	d = c + 8
	e = l1 + 32
	h = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		x = int32(uint32(w) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(x)
		y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(y)
		z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(z)
		l = 4
		d = d + l
		e = e + l
		h = h + -1
		goto c
	}
	n = 118
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = int32(uint32(A)>>3) & 127
	if uint32(o) < uint32(n) {
		goto d
	}
	p = 246
e:
	m.StepsLeft = b - 1
	Fn5797(m, l1, 10374768, p-o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5797(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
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
	if i == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(uint32(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(H)
	q = 4
	f = f + q
	g = g + q
	i = i + -1
	goto f
d:
	p = n
	goto e
a:
	m.StepsLeft = b
	return
b:
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
	goto b
}
func Fn5834(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, a, f, g, h, i, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	a = e - 48
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+27)) = uint8(d)
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 27
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 36
	m.StepsLeft = c - 1
	g = Fn3462(m, f, 8515526, a)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+44))
	j = *(*int32)(unsafe.Add(b, uint32(a)+40))
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	l = *(*int32)(unsafe.Add(b, uint32(a)+36))
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+27)))
	m.StepsLeft = c - 1
	Fn5835(m, l1, i, j, k, l, n, o, 0)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn5839(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, a, f, g, h, i, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	a = e - 48
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+27)) = uint8(d)
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 27
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 36
	m.StepsLeft = c - 1
	g = Fn3462(m, f, 8515526, a)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+44))
	j = *(*int32)(unsafe.Add(b, uint32(a)+40))
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	l = *(*int32)(unsafe.Add(b, uint32(a)+36))
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+27)))
	m.StepsLeft = c - 1
	Fn5835(m, l1, i, j, k, l, n, o, 1)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn5841(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, e, n, f, o, p, q, r int32
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	j = Fn3462(m, h, 8522544, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, e, f+16, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn5846(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, o, g, d, e, f, p, c, q, r, s, t int32
	var h int32
	_, _ = n, s
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	k = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[159]))
	g = *(*int32)(unsafe.Add(b, _consts[160]))
	d = o * 24
	e = g
	f = g + 20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if p == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = r + 1
f:
	m.StepsLeft = a - 1
	s = Fn3492(m, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	h = 24
	d = d + -24
	e = e + h
	f = f + h
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn5847(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, c, e, n, o, p, d, q, r, s int32
	var t int32
	_, _ = j, s
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	j = 0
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
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+44)))
	if p&1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
f:
	m.StepsLeft = a - 1
	s = Fn3492(m, l1, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = c + 24
	e = e + -24
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, k, e, l, n, f int32
	_ = l
	g = m.G0
	c = g - 128
	m.G0 = c
	m.StepsLeft = a - 1
	Fn5882(m, c+8, l0, l1, l2, l3, l4, 10377400)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn5873(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	f = 0
d:
	m.G0 = c + 128
	m.StepsLeft = a
	return f
c:
	d = *(*int32)(unsafe.Add(b, uint32(c+8)+60))
	if l3&4194304 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[163])) = d
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	f = -1
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, _consts[161]))
	if 11 < uint32(d) {
		e = 8439109
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[162])))
	e = k
f:
	m.StepsLeft = a - 1
	l = Fn3385(m, j, e, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, f, g, k, l, h, n, o, d, p, e, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	if k == l {
		goto a
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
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
a:
	m.StepsLeft = b
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+-24))))
	if o != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(c+-32)))
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		m.StepsLeft = b
		return
	}
	e = 0
	m.StepsLeft = b - 1
	Fn3037(m, l1, f, e, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5924(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 2 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn5928(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, e, l, f, n, g, o, p, q, h, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&12582912 != 4194304 {
		g = 4
		goto f
	}
e:
	g = 2
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 2 {
		h = 0
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = q
g:
	m.StepsLeft = b - 1
	Fn5929(m, l0, l1, o, 0, f, g, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
}
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, l, n, f, d, o, p, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	i = Fn3473(m, l0, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l5 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = n + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e+-8))) = 8
	*(*int32)(unsafe.Add(a, uint32(e+-16))) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		g = 6
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, f, d, l, n, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	i = Fn3473(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = l0
	*(*int64)(unsafe.Add(a, uint32(c+-12))) = 4294967296
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(c+-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c+-32))) = e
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
func Fn5961(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, e, f, n, o, g, p, h, i, j, q, r, d, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, _consts[59]))
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[164]))
	if n == o {
		goto b
	}
e:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8408976, g)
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
b:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	j = Fn5938(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+-24))))
	if r != 0 {
		goto f
	}
	d = 0
g:
	if i != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5948(m, j, d, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	d = c + -32
	goto g
h:
	m.StepsLeft = a - 1
	Fn5949(m, i, j, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5965(m *base.Module, l0 int32, l1 int32) {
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
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[164]))
	if l == n {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p&33554431 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn5966(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5975(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, r, h, s, e, t, u, v, w, i, j int32
	var x, y, c, f, z, A, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	if d != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	if q == r {
		goto a
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 1 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if u&4 != 0 {
		j = 2
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto h
	}
	i = 2
i:
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+64))
	c = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if uint32(f+-63) < 2 {
		goto k
	}
	if f != 164 {
		goto l
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z == x+1 {
		goto m
	}
l:
	c = c + 28
	goto j
h:
	i = 3
	goto i
n:
	if k != 0 {
		goto o
	}
	l = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto a
m:
	if f != 64 {
		k = 0
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = A
q:
	goto n
o:
	l = 3
	goto p
}
func Fn5976(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f, p, q, r, s int32
	var t, u, v, w int32
	_, _ = q, v
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[59]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[164]))
	if j == k {
		goto b
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	n = Fn5977(m, l1, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto f
	}
	f = 0
	p = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	q = Fn3405(m, p, f, 8478282, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if s != 11 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn4814(m, l1, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5983(m *base.Module, l0 int32, l1 int32) {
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
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	if n == o {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	g = Fn5984(m, c+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
f:
	h = 6
	goto g
}
func Fn5986(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, f, n, o, g, p, d, h, q, i, e int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l+-16)))
	if c != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[59]))
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[164]))
	if n == o {
		goto a
	}
f:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8408976, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&2097152 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
	h = 2
	if d&31457279 == 0 {
		e = h
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q != 0 {
		e = h
		goto b
	}
	if d&32768 != 0 {
		goto g
	}
	i = 3
h:
	e = i
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto a
g:
	i = 2
	goto h
}
func Fn6027(m *base.Module, l0 int32, l1 int32) {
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
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	if k == l {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o&33554431 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	Fn5966(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6037(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 2 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+316))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+312))
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6070(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, A, B, l, n, C, D, o, E, p, c, q, F int32
	var G, g, h, H, r, i, s, e, f, I, t, J, K, u, j, v int32
	var k, w int32
	_ = F
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	z = Fn3462(m, y, 8523688, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(B+-16)))
	if l != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	if n == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	D = *(*int32)(unsafe.Add(a, _consts[164]))
	if C == D {
		goto a
	}
g:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	p = l + 128
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		g = q
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = G
h:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(H|g)<<2)))
	if r == -1 {
		goto d
	}
	i = h + r
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto e
	}
	e = i
	f = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if I != g {
		goto b
	}
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != J {
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn7207(m, f+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		k = e
		goto e
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto d
	}
	j = h + u
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		e = j
		f = v
		goto i
	}
	k = j
e:
	w = k
j:
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	w = 0
	goto j
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, d, n, e, f, o, p, g, h, q, c, r, s, i int32
	_ = k
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	k = Fn3473(m, l2, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = n
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	f = 6
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o&64 != 0 {
		g = f
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		i = f
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
		i = 262
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = i
	m.StepsLeft = b
	return
}
func Fn6146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, e, k, l, f, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if d != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	if k == l {
		goto a
	}
f:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, f, j, k, g, l, c, n, d, o, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
d:
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 2 {
		h = 0
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+316))
	h = p
f:
	m.StepsLeft = b - 1
	Fn5929(m, l0, l1, n, 0, d, 8, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6199(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, e, d, f, k, l, n, o, p, g, q, r, s int32
	var t int32
	_ = s
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6023(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	if d != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if l&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + g
	*(*int32)(unsafe.Add(a, uint32(c))) = o + g
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	s = Fn3405(m, r, q, 8481973, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6201(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, e, f, l, g, n, o, p, h, q, r, s int32
	var t int32
	_ = s
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6199(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	if e != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g)+304))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = p + h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + h
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	s = Fn3405(m, r, q, 8481935, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6206(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, d, l, f, n, o, p, g, e, c, h, q, r, s int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(k+-32)))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+72))
	switch l {
	case 0, 3:
		goto b
	default:
	}
	o = *(*int32)(unsafe.Add(b, _consts[168]))
	if o == d {
		g = l0
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+180))
	g = p
e:
	e = g
c:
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
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == 1 {
		e = c
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8502443, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn6213(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, l, f, n, d, o, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	if k == l {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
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
	goto a
}
func Fn6215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6260(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn3462(m, h, 8534200, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d+-36))))
	if k == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8502040, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	f = d + -64
	m.StepsLeft = a - 1
	n = Fn6236(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn5221(m, n)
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
	Fn6255(m, l0+16, f, r, 0, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6264(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, f, j, s, t, k, u, v, l, i, c, d, n, w, x int32
	var o, g, p, y, z, A, h, B, q int32
	m.StepsLeft = a - 1
	e = Fn6236(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	f = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if j&33554432 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	f = s + -64
	goto e
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return q
g:
	B = *(*int32)(unsafe.Add(b, uint32(e)+24))
	q = B
	goto c
h:
	if k == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = 0
	i = u
	c = v
	d = l
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = d
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w&4 == 0 {
		goto j
	}
	o = c + 16
	g = n
k:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p == 12 {
		goto l
	}
	if p != 0 {
		goto a
	}
	h = d
b:
	i = i + -1
	c = o
	d = h
	n = g
	goto i
f:
	if j&16777216 != 0 {
		k = 1
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	k = base.B2i32(t == 8)
m:
	goto h
j:
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	o = c + 24
	g = x
	goto k
a:
	h = d + 1
	goto b
l:
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if z == 0 {
		h = d
		goto b
	}
	if g == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if A == 0 {
		h = d
		goto b
	}
	goto a
	goto a
}
func Fn6295(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = l0 + -12
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	k = Fn349(m, l0, j, e, 8402768, 5, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch n {
	case 0:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn5109(m, c, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	g = 0
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	s = Fn6264(m, l0+-64)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = s
		goto f
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	g = -1
	goto g
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o
	goto e
}
func Fn6300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, e, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn3169(m, l0, l1, 2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	if j != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&64 != 0 {
		goto e
	}
	e = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = Fn6241(m, l0+-64, n, c, l2)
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
	q = Fn3147(m, l0, l1, l2, l3)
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
e:
	e = 6
	goto f
}
func Fn6320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, f, g, j, h, k, l, n, o, p, q, r, s, c int32
	var t, u, v int32
	_ = t
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e * 40
	f = e + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f + -1
	if g < 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(j+d)))
	k = *(*int32)(unsafe.Add(b, uint32(h)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		d = d + -40
		f = g
		goto d
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return -1
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if q != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	c = 0
	m.StepsLeft = a - 1
	t = Fn349(m, r, s, l0+28, 8454090, 12, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+20)) = uint8(v)
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn6326(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, d, j, k, l, s, e, n, t int32
	var c, u int32
	var v int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f+-88)))
	if g != 0 {
		goto d
	}
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8507004, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f+-84)))
	i = g + r*40
	d = i + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&65280 == 0 {
		c = d
		goto a
	}
	if j&255 != 10 {
		e = d
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		c = l
		goto a
	}
	e = l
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
}
func Fn6342(m *base.Module, l0 int32) int32 {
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
		m.StepsLeft = b
		return 0
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g != 10 {
		e = d
		i = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	e = h + 8
	i = q
b:
	switch i&255 + -6 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	v = Fn5123(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
e:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		j = c
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return c
d:
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+204))
	m.StepsLeft = b
	return s
}
func Fn6367(m *base.Module, l0 int32, l1 int32) {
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
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(e+-48)))
	if j != -1 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8507004, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(e+-120)))
	n = *(*int32)(unsafe.Add(b, uint32(e+-104)))
	d = 0
	m.StepsLeft = a - 1
	o = Fn349(m, l, n, d, 8459861, 11, c, d, d, d)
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
	t = Fn3474(m, l1, s, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6404(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	var t int32
	_ = q
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if i != -1 {
		goto d
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8507004, e)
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+-39))))
	if k&1 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 16
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	q = Fn3405(m, p, o, 8559127, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto a
}
func Fn6416(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, g, l, c, n, h, e, o, p, q, r, s, t int32
	var u, f, v, w, x, y, z, A int32
	_, _ = s, z
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if k != -1 {
		goto e
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8507004, g)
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
e:
	c = d + -120
	m.StepsLeft = a - 1
	Fn6360(m, c, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = d + -96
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
	s = Fn6354(m, c, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn6353(m, c)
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
	z = Fn6354(m, c, 0)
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
func Fn6431(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if o != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	e = d + -40
	h = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 != 10 {
		f = e
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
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
}
func Fn6439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, g, n, d, o, p, e, q, r, f, s, t, h int32
	var u, v, w, x, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if n&4 == 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, p, int32(152))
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
	h = 0
	m.StepsLeft = b - 1
	Fn4818(m, f, s, t, c, h, h, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5140(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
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
func Fn6452(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, k, c, l, e, g, h, n, o, p, q, r, s, t, i int32
	var j, u, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = f + -88
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k == 0 {
		goto b
	}
	c = f + -84
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if e < 1 {
		goto d
	}
	h = g + e*40
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	if n == 0 {
		i = e
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn333(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5095(m, q+r*40+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	i = t
e:
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	e = j
	goto c
b:
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	u = Fn5417(m, g, 40)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = 0
		*(*int32)(unsafe.Add(b, uint32(d))) = u
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn6472(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, c, D, p, E, d, F, i, G, j, H, k, I, l, e int32
	var q, r, s, t, n, u, v, w, o, x, y, J, g, f, h, K int32
	var z, A, L int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[170])))
	if D != 0 {
		goto e
	}
	p = 0
	m.StepsLeft = a - 1
	Fn5351(m, p, 8499515, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	d = c + -4104
	if d&3 == 0 {
		e = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[171]))))
	if F != 0 {
		goto f
	}
	f = d - d
g:
	m.StepsLeft = a - 1
	h = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = f
	z = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	A = h + 16
	if f == z {
		goto h
	}
	base.MemoryCopy(m, A, d, f)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(A+f))) = uint8(L)
	m.StepsLeft = a
	return
b:
	f = g - d
	goto g
a:
	q = e + -5
	r = e + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	n = r + s
	u = *(*int32)(unsafe.Add(b, uint32(n)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = n
		goto i
	}
	w = t
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	J = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if J != 0 {
		w = y
		o = o + x
		goto j
	}
	g = y
	goto b
f:
	i = c + -4103
	if i&3 == 0 {
		e = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[172]))))
	if G == 0 {
		g = i
		goto b
	}
	j = c + -4102
	if j&3 == 0 {
		e = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[173]))))
	if H == 0 {
		g = j
		goto b
	}
	k = c + -4101
	if k&3 == 0 {
		e = k
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[174]))))
	if I == 0 {
		g = k
		goto b
	}
	l = c + -4100
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
	goto a
}
func Fn6526(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, k, l, n, o, p, q, r, g, s int32
	var t, u int32
	_, _ = p, t
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if d != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8499515, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	j = Fn2944(m, d, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 16
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[175]))
	m.StepsLeft = a - 1
	p = Fn3405(m, o, n, 8433153, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6527(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = g
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if s&2 == g {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6528(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6552(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn3462(m, i, 8388914, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	if e != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = c - 1
	Fn5351(m, f, 8499515, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn2859(m, e, n, 1, o, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6555(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o, p, q, r int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	h = Fn3462(m, g, 8462880, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	if j != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8499515, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	Fn6527(m, d+-4168)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	q = Fn2944(m, n, o, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
}
func Fn6556(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, e, l, n, o, d, p, f, q, g, r, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[170])))
	if k != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8499515, e)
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
	m.StepsLeft = a - 1
	Fn6527(m, c+-4168)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[170])))
	m.StepsLeft = a - 1
	d = Fn2936(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 10 {
		goto d
	}
	if d == -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(d&255<<2)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if r&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
d:
	f = c + -4088
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = q + 1
	goto e
f:
	h = 6
	goto g
}
func Fn6564(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, d, j, f, k, g, l, n, o, c, p, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	j = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[170])))
	if j != 0 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8499515, f)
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
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[177])))
	if g != 0 {
		c = g
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn6528(m, e, d+-4168, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[177])))
	c = o
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	goto b
}
func Fn6582(m *base.Module, l0 int32) {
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
	e = c + 64
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn6463(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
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
	if p != 0 {
		goto f
	}
	h = 1
g:
	if h != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	if i&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+72)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
j:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = f
	goto g
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if q != 46 {
		f = g
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	f = base.B2i32(r == 0)
	goto c
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, t, e, g, h, i, u, f int32
	var j, v, d, w int32
	var x int64
	_ = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n+-40)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto e
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	s = Fn3385(m, r, 8482262, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 != 10 {
		f = e
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if u == 0 {
		d = i
		goto a
	}
	f = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	d = f
a:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b
	return
}
func Fn6649(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, t, e, g, h, i, u, f int32
	var j, v, d, w int32
	var x int64
	_ = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n+-40)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto e
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	s = Fn3385(m, r, 8482262, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 != 10 {
		f = e
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if u == 0 {
		d = i
		goto a
	}
	f = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	d = f
a:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b
	return
}
func Fn6652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	k = Fn349(m, l0, j, e, 8402768, 5, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n {
	case 0:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn5109(m, c, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	g = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0+-40)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto f
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto g
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto e
}
func Fn6653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, n, e, f, g, o, p, q, r, h int32
	_ = q
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn3462(m, j, 8466404, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = n + -28
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f & 4
	if g == 0 {
		goto c
	}
	if (d^f)&2 == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	q = Fn3385(m, p, 8456861, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	h = d&3 | g
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
}
func Fn6667(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, e, g, h, i, p, f, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n+-36)))
	if c == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 != 10 {
		f = e
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	f = i
f:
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
}
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, c, i, j, f, k, l, d, n, o int32
	if l2 == 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8494068, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn5397(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn332(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10404448
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	l = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	d = *(*int32)(unsafe.Add(a, uint32(e+-36)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	n = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n & 3
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o + 1
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, f, l, n, o, d, p, q, g, r, s int32
	var t int32
	var u int64
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[105])) = h
	i = 11253624
	j = *(*int32)(unsafe.Add(a, uint32(l0+-40)))
	e = j
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if k == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[105]))
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if f != l {
		d = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn5088(m, i)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	d = o
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = q + 16
c:
	e = c + 4
	goto a
b:
	g = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	m.StepsLeft = b - 1
	s = Fn3115(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return s
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, f, n, g, o, h, p, q, i, r, s, e int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 != 3 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn6720(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	e = 11252440
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[178]))
	if d == f {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+244))
	g = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if o == f {
		goto d
	}
	if l1 != 0 {
		h = l1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	h = c
e:
	m.StepsLeft = a - 1
	Fn4818(m, g, l0, d, l3, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	if q != 0 {
		goto f
	}
	i = 11252440
g:
	e = i
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	r = Fn6705(m, l0+-16, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto c
f:
	i = l3
	goto g
}
func Fn6719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, d, i, j, k, l, n, f, o, p int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0+-4)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn4818(m, e, l0, h, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn5109(m, c, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto b
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k
	goto f
}
func Fn6738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, e, f, g, h, o, i, p, q, j, k, r, s, d int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[59]))
	if n != 0 {
		d = 0
		goto a
	}
	e = 16
	f = l1 + e
	g = l0 + e
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	o = *(*int32)(unsafe.Add(b, uint32(h+-8)))
	if o == 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	p = Fn6741(m, l2, h+-16, g, f, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == -1 {
		d = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = 0
	d = base.B2i32(k < j) - base.B2i32(j < k)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	r = Fn5157(m, g, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 + -4
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	k = Fn349(m, l0, j, e, 8402768, 5, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n {
	case 0:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn5109(m, c, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	g = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0+-16)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto f
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto g
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto e
}
func Fn6799(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, d, l, n, o, p, e, q, f, r int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn3462(m, h, 8523688, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn5184(m, k, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	o = Fn6800(m, n, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	f = q + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, s, t, u, l, n, v, o int32
	var p, q, r int32
	if l1 == 0 {
		goto b
	}
	if base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 6 {
		goto c
	}
	c = l1 + 16
	d = 8470652
	f = 6
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g != h {
		goto e
	}
	i = 1
	j = f + -1
	if j != 0 {
		c = c + i
		d = d + i
		f = j
		goto d
	}
	k = 0
f:
	if k == 0 {
		goto a
	}
c:
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[179]))
	if s == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2813(m, l1+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if t != 0 {
		r = -1
		goto h
	}
a:
	n = l3 + l2
i:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if v != 0 {
		goto j
	}
	o = 0
k:
	p = o
	q = n
l:
	*(*int32)(unsafe.Add(b, uint32(q))) = p
	r = 0
h:
	m.StepsLeft = a
	return r
b:
	l = l3 + l2
	if l1 != 0 {
		n = l
		goto i
	}
	p = 0
	q = l
	goto l
e:
	k = g - h
	goto f
g:
	m.StepsLeft = a
	return 0
j:
	o = l1 + 16
	goto k
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, P, o, p, f, g, q, r, s, t, u, v, h, i, w, x int32
	var y, z, A, B, j, k, C, D, E, F, G, H, l, n, I, J int32
	var K, L, N, O, e, c int32
	d = -1
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch P + -3 {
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
	*(*int32)(unsafe.Add(b, _consts[180])) = e
	c = 0
	goto a
f:
	l = p
	n = 8396228
	I = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if J != K {
		goto h
	}
	L = 1
	N = I + -1
	if N != 0 {
		l = l + L
		n = n + L
		I = N
		goto g
	}
	O = 0
i:
	if O != 0 {
		c = d
		goto a
	}
	e = o
	goto b
d:
	j = l1 + 16
	k = 8468687
	C = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if D != E {
		goto k
	}
	F = 1
	G = C + -1
	if G != 0 {
		j = j + F
		k = k + F
		C = G
		goto j
	}
	H = 0
l:
	if H != 0 {
		c = d
		goto a
	}
	e = 2
	goto b
e:
	h = l1 + 16
	i = 8463145
	w = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if x != y {
		goto n
	}
	z = 1
	A = w + -1
	if A != 0 {
		h = h + z
		i = i + z
		w = A
		goto m
	}
	B = 0
o:
	if B != 0 {
		c = d
		goto a
	}
	e = 1
	goto b
c:
	o = 3
	p = l1 + 16
	f = p
	g = 8464623
	q = o
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if r != s {
		goto q
	}
	t = 1
	u = q + -1
	if u != 0 {
		f = f + t
		g = g + t
		q = u
		goto p
	}
	v = 0
r:
	if v != 0 {
		goto f
	}
	e = 0
	goto b
q:
	v = r - s
	goto r
n:
	B = x - y
	goto o
k:
	H = D - E
	goto l
h:
	O = J - K
	goto i
}
func Fn6901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	if c == l1 {
		m.StepsLeft = a - 1
		Fn7239(m, l0+-24)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[78])) = 28
	m.StepsLeft = a
	return -1
}
func Fn6913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var j, c, b, d, k, f, h, l, n, o, g, i, p, q, r int32
	_, _, _ = k, n, q
	j = m.G0
	c = j - 256
	m.G0 = c
	if l2 <= l3 {
		goto a
	}
	if l4&73728 != 0 {
		goto a
	}
	b = l2 - l3
	d = 256
	k = base.B2i32(uint32(b) < uint32(d))
	if uint32(b) < uint32(d) {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto e
	}
	base.MemoryFill(m, c, l1, f)
e:
	if uint32(b) < uint32(d) {
		i = b
		goto f
	}
	h = b
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if l&32 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	n = Fn7175(m, c, 256, l0)
	e = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
h:
	g = h + -256
	if 255 < uint32(g) {
		h = g
		goto g
	}
	i = g
f:
	p = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if p&32 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn7175(m, c, i, l0)
	e = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 256
	m.StepsLeft = a
	return
c:
	f = b
	goto d
b:
	m.StepsLeft = a
	return
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var h, a, d, i, j, g, e, k, f int32
	h = m.G0
	a = h - 48
	m.G0 = a
	if -1 < l3 {
		*(*int32)(unsafe.Add(c, uint32(a)+44)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+40)) = l1
		m.StepsLeft = b - 1
		d = Fn6956(m, l0, a+40, 1, l3, a+36)
		c = m.M
		b = m.StepsLeft
		if d == 0 {
			k = *(*int32)(unsafe.Add(c, uint32(a)+36))
			f = k
		} else {
			if d != 76 {
				e = d
			} else {
				m.StepsLeft = b - 1
				i = Fn6952(m, l0, a+8)
				c = m.M
				b = m.StepsLeft
				if i != 0 {
					e = 76
				} else {
					j = int32(*(*uint8)(unsafe.Add(c, uint32(a)+16)))
					if j&2 != 0 {
						g = 70
					} else {
						g = 8
					}
					e = g
				}
			}
			*(*int32)(unsafe.Add(c, _consts[78])) = e
			f = -1
		}
	} else {
		*(*int32)(unsafe.Add(c, _consts[78])) = 28
		f = -1
	}
	m.G0 = a + 48
	m.StepsLeft = b
	return f
}
func Fn6988(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, f int32
	m.StepsLeft = a - 1
	c = Fn7236(m, 40)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn7236(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	e = Fn6960(m, l0, d, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)+16))
		m.StepsLeft = a - 1
		Fn7239(m, g)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
		h = 0
		*(*int32)(unsafe.Add(b, _consts[78])) = e
		m.StepsLeft = a
		return h
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c
	goto a
}
func Fn7008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, h, S, T, U, e, s, t, V, u, v, i, W, w, j, f int32
	var X, x, y, k, Y, l, Z, aa, z, A, n, ab, ac, o, B, ad int32
	var C, ae, p, af, ag, q, ah, D, E, ai, c, F, aj, ak, d, G int32
	var H, I, J, K, L, al, g, N int32
	var r, O, P, Q int64
	_, _, _, _, _, _ = S, T, W, Z, ac, ai
	R = m.G0
	h = R - 16
	m.G0 = h
	S = 28034728
	T = 28034732
	U = m.G0
	e = U - 16
	m.G0 = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch s + -46 {
	case 0:
		goto g
	case 1:
		o = l0
		goto a
	default:
	}
	if s != 0 {
		i = l0
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	if v != 0 {
		o = v
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	c = -1
b:
	m.G0 = e + 16
	F = -1
	if c != F {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	N = F
j:
	m.G0 = h + 16
	m.StepsLeft = b
	return N
k:
	ad = *(*int32)(unsafe.Add(a, _consts[181]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ae = Fn7221(m, C)
	a = m.M
	b = m.StepsLeft
	p = ae + 1
	if uint32(ad) < uint32(p) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	D = C
	E = af
m:
	m.StepsLeft = b - 1
	ai = Fn7215(m, E, D)
	a = m.M
	b = m.StepsLeft
	c = B
	goto b
a:
	m.StepsLeft = b - 1
	B = Fn7029(m, o, h+12, e+12)
	a = m.M
	b = m.StepsLeft
	if B != -1 {
		goto k
	}
	c = -1
	goto b
d:
	W = 0
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	f = Fn7221(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn7221(m, i)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+f+-1))))
	y = base.B2i32(x != 47)
	k = f + X + y + 1
	Y = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(k) <= uint32(Y) {
		z = w
		A = j
		goto n
	}
	m.StepsLeft = b - 1
	l = Fn7241(m, w, k)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto h
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = k
	*(*int32)(unsafe.Add(a, _consts[182])) = l
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	z = l
	A = aa
n:
	m.StepsLeft = b - 1
	n = Fn7215(m, z, A)
	a = m.M
	b = m.StepsLeft
	if x == 47 {
		goto o
	}
	ab = 47
	*(*uint16)(unsafe.Add(a, uint32(n+f))) = uint16(ab)
o:
	m.StepsLeft = b - 1
	ac = Fn7215(m, n+f+y, i)
	a = m.M
	b = m.StepsLeft
	o = n
	goto a
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if t == 0 {
		goto e
	}
	if t == 47 {
		goto p
	}
	u = 0
q:
	i = l0 + u
	goto d
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if V == 0 {
		goto e
	}
	u = 2
	goto q
l:
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	q = Fn7241(m, ag, p)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = p
	*(*int32)(unsafe.Add(a, _consts[97])) = q
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ah
	E = q
	goto m
i:
	aj = *(*int32)(unsafe.Add(a, _consts[97]))
	ak = m.G0
	d = ak - 32
	m.G0 = d
	G = int32(uint32(l1&503316480+-33554432) >> 25)
	if 9 < uint32(G) {
		goto r
	}
	H = int32(1) << (uint(G) % 32)
	if H&642 != 0 {
		goto s
	}
	if H&9 != 0 {
		P = -4211012
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
	g = -1
c:
	m.G0 = d + 32
	N = g
	goto j
f:
	m.StepsLeft = b - 1
	I = Fn6952(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = I
	g = -1
	goto c
s:
	if l1&67108864 != 0 {
		goto u
	}
	r = -4211012
v:
	if l1&268435456 != 0 {
		goto w
	}
	O = r
x:
	P = O
	goto f
u:
	r = -4194626
	goto v
w:
	O = r | 4194625
	goto x
t:
	J = -1
	K = 4095
	Q = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	L = Fn6969(m, c, int32(uint32(l1^J)>>24)&1, aj, int32(uint32(l1)>>12)&K, Q&P, Q, l1&K, d+4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = L
		g = J
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = al
	goto c
}
func Fn7009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, h, S, T, U, e, s, t, V, u, v, i, W, w, j, f int32
	var X, x, y, k, Y, l, Z, aa, z, A, n, ab, ac, o, B, ad int32
	var C, ae, p, af, ag, q, ah, D, E, ai, c, F, aj, ak, d, G int32
	var H, I, J, K, L, al, g, N int32
	var r, O, P, Q int64
	_, _, _, _, _, _ = S, T, W, Z, ac, ai
	R = m.G0
	h = R - 16
	m.G0 = h
	S = 28034728
	T = 28034732
	U = m.G0
	e = U - 16
	m.G0 = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch s + -46 {
	case 0:
		goto g
	case 1:
		o = l0
		goto a
	default:
	}
	if s != 0 {
		i = l0
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	if v != 0 {
		o = v
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	c = -1
b:
	m.G0 = e + 16
	F = -1
	if c != F {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	N = F
j:
	m.G0 = h + 16
	m.StepsLeft = b
	return N
k:
	ad = *(*int32)(unsafe.Add(a, _consts[181]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ae = Fn7221(m, C)
	a = m.M
	b = m.StepsLeft
	p = ae + 1
	if uint32(ad) < uint32(p) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	D = C
	E = af
m:
	m.StepsLeft = b - 1
	ai = Fn7215(m, E, D)
	a = m.M
	b = m.StepsLeft
	c = B
	goto b
a:
	m.StepsLeft = b - 1
	B = Fn7029(m, o, h+12, e+12)
	a = m.M
	b = m.StepsLeft
	if B != -1 {
		goto k
	}
	c = -1
	goto b
d:
	W = 0
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	f = Fn7221(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn7221(m, i)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+f+-1))))
	y = base.B2i32(x != 47)
	k = f + X + y + 1
	Y = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(k) <= uint32(Y) {
		z = w
		A = j
		goto n
	}
	m.StepsLeft = b - 1
	l = Fn7241(m, w, k)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto h
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = k
	*(*int32)(unsafe.Add(a, _consts[182])) = l
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	z = l
	A = aa
n:
	m.StepsLeft = b - 1
	n = Fn7215(m, z, A)
	a = m.M
	b = m.StepsLeft
	if x == 47 {
		goto o
	}
	ab = 47
	*(*uint16)(unsafe.Add(a, uint32(n+f))) = uint16(ab)
o:
	m.StepsLeft = b - 1
	ac = Fn7215(m, n+f+y, i)
	a = m.M
	b = m.StepsLeft
	o = n
	goto a
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if t == 0 {
		goto e
	}
	if t == 47 {
		goto p
	}
	u = 0
q:
	i = l0 + u
	goto d
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if V == 0 {
		goto e
	}
	u = 2
	goto q
l:
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	q = Fn7241(m, ag, p)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = p
	*(*int32)(unsafe.Add(a, _consts[97])) = q
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ah
	E = q
	goto m
i:
	aj = *(*int32)(unsafe.Add(a, _consts[97]))
	ak = m.G0
	d = ak - 32
	m.G0 = d
	G = int32(uint32(l1&503316480+-33554432) >> 25)
	if 9 < uint32(G) {
		goto r
	}
	H = int32(1) << (uint(G) % 32)
	if H&642 != 0 {
		goto s
	}
	if H&9 != 0 {
		P = -4211012
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
	g = -1
c:
	m.G0 = d + 32
	N = g
	goto j
f:
	m.StepsLeft = b - 1
	I = Fn6952(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = I
	g = -1
	goto c
s:
	if l1&67108864 != 0 {
		goto u
	}
	r = -4211012
v:
	if l1&268435456 != 0 {
		goto w
	}
	O = r
x:
	P = O
	goto f
u:
	r = -4194626
	goto v
w:
	O = r | 4194625
	goto x
t:
	J = -1
	K = 4095
	Q = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	L = Fn6969(m, c, int32(uint32(l1^J)>>24)&1, aj, int32(uint32(l1)>>12)&K, Q&P, Q, l1&K, d+4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = L
		g = J
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = al
	goto c
}
func Fn7010(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, O, P, Q, e, s, t, R, u, v, h, S, w, i, f int32
	var T, x, y, j, U, k, V, W, z, A, l, X, Y, n, B, Z int32
	var C, aa, o, ab, ac, p, ad, D, E, ae, c, F, af, ag, d, G int32
	var q, H, ah, r, I int32
	var J, K, L, ai int64
	_, _, _, _, _, _ = O, P, S, V, Y, ae
	N = m.G0
	g = N - 16
	m.G0 = g
	O = 28034728
	P = 28034732
	Q = m.G0
	e = Q - 16
	m.G0 = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch s + -46 {
	case 0:
		goto g
	case 1:
		n = l0
		goto a
	default:
	}
	if s != 0 {
		h = l0
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	if v != 0 {
		n = v
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	c = -1
b:
	m.G0 = e + 16
	F = -1
	if c != F {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	I = F
j:
	m.G0 = g + 16
	m.StepsLeft = b
	return I
k:
	Z = *(*int32)(unsafe.Add(a, _consts[181]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aa = Fn7221(m, C)
	a = m.M
	b = m.StepsLeft
	o = aa + 1
	if uint32(Z) < uint32(o) {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[97]))
	D = C
	E = ab
m:
	m.StepsLeft = b - 1
	ae = Fn7215(m, E, D)
	a = m.M
	b = m.StepsLeft
	c = B
	goto b
a:
	m.StepsLeft = b - 1
	B = Fn7029(m, n, g+12, e+12)
	a = m.M
	b = m.StepsLeft
	if B != -1 {
		goto k
	}
	c = -1
	goto b
d:
	S = 0
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	f = Fn7221(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+f+-1))))
	y = base.B2i32(x != 47)
	j = f + T + y + 1
	U = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(j) <= uint32(U) {
		z = w
		A = i
		goto n
	}
	m.StepsLeft = b - 1
	k = Fn7241(m, w, j)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto h
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = j
	*(*int32)(unsafe.Add(a, _consts[182])) = k
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	z = k
	A = W
n:
	m.StepsLeft = b - 1
	l = Fn7215(m, z, A)
	a = m.M
	b = m.StepsLeft
	if x == 47 {
		goto o
	}
	X = 47
	*(*uint16)(unsafe.Add(a, uint32(l+f))) = uint16(X)
o:
	m.StepsLeft = b - 1
	Y = Fn7215(m, l+f+y, h)
	a = m.M
	b = m.StepsLeft
	n = l
	goto a
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if t == 0 {
		goto e
	}
	if t == 47 {
		goto p
	}
	u = 0
q:
	h = l0 + u
	goto d
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if R == 0 {
		goto e
	}
	u = 2
	goto q
l:
	ac = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	p = Fn7241(m, ac, o)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = o
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ad
	E = p
	goto m
i:
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	ag = m.G0
	d = ag - 96
	m.G0 = d
	if 7 < uint32(l1) {
		goto r
	}
	m.StepsLeft = b - 1
	G = Fn6966(m, c, 1, af, d+32)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = G
c:
	r = -1
f:
	m.G0 = d + 96
	I = r
	goto j
r:
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
	goto c
s:
	q = 0
	if l1 == q {
		r = q
		goto f
	}
	m.StepsLeft = b - 1
	H = Fn6952(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = H
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if ah == 3 {
		goto t
	}
	J = 2
u:
	if uint32(l1) < 4 {
		goto v
	}
	K = J
w:
	L = K | base.I64_extend_i32_u(l1<<5&64)
	ai = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if L&ai == L {
		r = q
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 2
	goto c
t:
	J = 16384
	goto u
v:
	K = 0
	goto w
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, g, I, J, K, c, q, r, L, s, t, h, N, u, i, e int32
	var O, v, w, j, P, k, Q, R, x, y, l, S, T, n, z, U int32
	var A, V, o, W, X, p, Y, B, C, Z, d, D, aa, ab, ac, f int32
	var E, ad, F, G int32
	_, _, _, _, _, _ = I, J, N, Q, T, Z
	H = m.G0
	g = H - 16
	m.G0 = g
	I = 28034728
	J = 28034732
	K = m.G0
	c = K - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch q + -46 {
	case 0:
		goto e
	case 1:
		n = l0
		goto a
	default:
	}
	if q != 0 {
		h = l0
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	if t != 0 {
		n = t
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	D = -1
	if d != D {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	G = D
h:
	m.G0 = g + 16
	m.StepsLeft = b
	return G
i:
	U = *(*int32)(unsafe.Add(a, _consts[181]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	V = Fn7221(m, A)
	a = m.M
	b = m.StepsLeft
	o = V + 1
	if uint32(U) < uint32(o) {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	B = A
	C = W
k:
	m.StepsLeft = b - 1
	Z = Fn7215(m, C, B)
	a = m.M
	b = m.StepsLeft
	d = z
	goto b
a:
	m.StepsLeft = b - 1
	z = Fn7029(m, n, g+12, c+12)
	a = m.M
	b = m.StepsLeft
	if z != -1 {
		goto i
	}
	d = -1
	goto b
c:
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+e+-1))))
	w = base.B2i32(v != 47)
	j = e + O + w + 1
	P = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(j) <= uint32(P) {
		x = u
		y = i
		goto l
	}
	m.StepsLeft = b - 1
	k = Fn7241(m, u, j)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto f
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = j
	*(*int32)(unsafe.Add(a, _consts[182])) = k
	R = *(*int32)(unsafe.Add(a, _consts[77]))
	x = k
	y = R
l:
	m.StepsLeft = b - 1
	l = Fn7215(m, x, y)
	a = m.M
	b = m.StepsLeft
	if v == 47 {
		goto m
	}
	S = 47
	*(*uint16)(unsafe.Add(a, uint32(l+e))) = uint16(S)
m:
	m.StepsLeft = b - 1
	T = Fn7215(m, l+e+w, h)
	a = m.M
	b = m.StepsLeft
	n = l
	goto a
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if r == 0 {
		goto d
	}
	if r == 47 {
		goto n
	}
	s = 0
o:
	h = l0 + s
	goto c
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if L == 0 {
		goto d
	}
	s = 2
	goto o
j:
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	p = Fn7241(m, X, o)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = o
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = Y
	C = p
	goto k
g:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[97]))
	ac = m.G0
	f = ac - 16
	m.G0 = f
	m.StepsLeft = b - 1
	E = Fn6970(m, d, ab, l1, l2, f+12)
	a = m.M
	b = m.StepsLeft
	if E == aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = E
	F = -1
q:
	m.G0 = f + 16
	G = F
	goto h
p:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = ad
	goto q
}
func Fn7012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, j, T, U, V, f, u, v, W, w, x, k, X, y, l, i int32
	var Y, z, A, n, Z, o, aa, ab, B, C, p, ac, ad, q, D, ae int32
	var E, af, r, ag, ah, s, ai, F, G, aj, g, H, ak, al, am, c int32
	var I, h, an, J, ao, t, K int32
	var d, ap, aq, ar, as, L, e, N, O, P, Q, R, at, au, av int64
	_, _, _, _, _, _ = T, U, X, aa, ad, aj
	S = m.G0
	j = S - 16
	m.G0 = j
	T = 28034728
	U = 28034732
	V = m.G0
	f = V - 16
	m.G0 = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u + -46 {
	case 0:
		goto f
	case 1:
		q = l0
		goto a
	default:
	}
	if u != 0 {
		k = l0
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	if x != 0 {
		q = x
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	g = -1
b:
	m.G0 = f + 16
	H = -1
	if g != H {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	K = H
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
j:
	ae = *(*int32)(unsafe.Add(a, _consts[181]))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	af = Fn7221(m, E)
	a = m.M
	b = m.StepsLeft
	r = af + 1
	if uint32(ae) < uint32(r) {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	F = E
	G = ag
l:
	m.StepsLeft = b - 1
	aj = Fn7215(m, G, F)
	a = m.M
	b = m.StepsLeft
	g = D
	goto b
a:
	m.StepsLeft = b - 1
	D = Fn7029(m, q, j+12, f+12)
	a = m.M
	b = m.StepsLeft
	if D != -1 {
		goto j
	}
	g = -1
	goto b
c:
	X = 0
	y = *(*int32)(unsafe.Add(a, _consts[182]))
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	i = Fn7221(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn7221(m, k)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l+i+-1))))
	A = base.B2i32(z != 47)
	n = i + Y + A + 1
	Z = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(n) <= uint32(Z) {
		B = y
		C = l
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn7241(m, y, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto g
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	*(*int32)(unsafe.Add(a, _consts[182])) = o
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	B = o
	C = ab
m:
	m.StepsLeft = b - 1
	p = Fn7215(m, B, C)
	a = m.M
	b = m.StepsLeft
	if z == 47 {
		goto n
	}
	ac = 47
	*(*uint16)(unsafe.Add(a, uint32(p+i))) = uint16(ac)
n:
	m.StepsLeft = b - 1
	ad = Fn7215(m, p+i+A, k)
	a = m.M
	b = m.StepsLeft
	q = p
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if v == 0 {
		goto d
	}
	if v == 47 {
		goto o
	}
	w = 0
p:
	k = l0 + w
	goto c
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if W == 0 {
		goto d
	}
	w = 2
	goto p
k:
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	s = Fn7241(m, ah, r)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = r
	*(*int32)(unsafe.Add(a, _consts[97])) = s
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = ai
	G = s
	goto l
h:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	am = m.G0
	c = am - 64
	m.G0 = c
	m.StepsLeft = b - 1
	I = Fn6966(m, g, 1, al, c)
	a = m.M
	b = m.StepsLeft
	if I == ak {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = I
	t = -1
e:
	m.G0 = c + 64
	K = t
	goto i
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = d
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = h
	L = *(*int64)(unsafe.Add(a, uint32(c)+56))
	e = 1000000000
	N = base.I64_div_u_s(L, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+48))
	P = base.I64_div_u_s(O, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	R = base.I64_div_u_s(Q, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R
	at = Q - R*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(at)
	au = O - P*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(au)
	av = L - N*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	J = (an + -2) & 255
	if 5 < uint32(J) {
		t = h
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ao
	t = h
	goto e
}
func Fn7013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, j, U, V, W, f, u, v, X, w, x, k, Y, y, l, i int32
	var Z, z, A, n, aa, o, ab, ac, B, C, p, ad, ae, q, D, af int32
	var E, ag, r, ah, ai, s, aj, F, G, ak, g, H, I, al, am, c int32
	var J, h, an, K, ao, t, L int32
	var d, ap, aq, ar, as, N, e, O, P, Q, R, S, at, au, av int64
	_, _, _, _, _, _ = U, V, Y, ab, ae, ak
	T = m.G0
	j = T - 16
	m.G0 = j
	U = 28034728
	V = 28034732
	W = m.G0
	f = W - 16
	m.G0 = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u + -46 {
	case 0:
		goto f
	case 1:
		q = l0
		goto a
	default:
	}
	if u != 0 {
		k = l0
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	if x != 0 {
		q = x
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	g = -1
b:
	m.G0 = f + 16
	H = -1
	if g != H {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	L = H
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return L
j:
	af = *(*int32)(unsafe.Add(a, _consts[181]))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ag = Fn7221(m, E)
	a = m.M
	b = m.StepsLeft
	r = ag + 1
	if uint32(af) < uint32(r) {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	F = E
	G = ah
l:
	m.StepsLeft = b - 1
	ak = Fn7215(m, G, F)
	a = m.M
	b = m.StepsLeft
	g = D
	goto b
a:
	m.StepsLeft = b - 1
	D = Fn7029(m, q, j+12, f+12)
	a = m.M
	b = m.StepsLeft
	if D != -1 {
		goto j
	}
	g = -1
	goto b
c:
	Y = 0
	y = *(*int32)(unsafe.Add(a, _consts[182]))
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	i = Fn7221(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn7221(m, k)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l+i+-1))))
	A = base.B2i32(z != 47)
	n = i + Z + A + 1
	aa = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(n) <= uint32(aa) {
		B = y
		C = l
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn7241(m, y, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto g
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	*(*int32)(unsafe.Add(a, _consts[182])) = o
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	B = o
	C = ac
m:
	m.StepsLeft = b - 1
	p = Fn7215(m, B, C)
	a = m.M
	b = m.StepsLeft
	if z == 47 {
		goto n
	}
	ad = 47
	*(*uint16)(unsafe.Add(a, uint32(p+i))) = uint16(ad)
n:
	m.StepsLeft = b - 1
	ae = Fn7215(m, p+i+A, k)
	a = m.M
	b = m.StepsLeft
	q = p
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if v == 0 {
		goto d
	}
	if v == 47 {
		goto o
	}
	w = 0
p:
	k = l0 + w
	goto c
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if X == 0 {
		goto d
	}
	w = 2
	goto p
k:
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	s = Fn7241(m, ai, r)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = r
	*(*int32)(unsafe.Add(a, _consts[97])) = s
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = aj
	G = s
	goto l
h:
	I = 0
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	am = m.G0
	c = am - 64
	m.G0 = c
	m.StepsLeft = b - 1
	J = Fn6966(m, g, I, al, c)
	a = m.M
	b = m.StepsLeft
	if J == I {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = J
	t = -1
e:
	m.G0 = c + 64
	L = t
	goto i
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = d
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = h
	N = *(*int64)(unsafe.Add(a, uint32(c)+56))
	e = 1000000000
	O = base.I64_div_u_s(N, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Q = base.I64_div_u_s(P, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	S = base.I64_div_u_s(R, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S
	at = R - S*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(at)
	au = P - Q*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(au)
	av = N - O*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	K = (an + -2) & 255
	if 5 < uint32(K) {
		t = h
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ao
	t = h
	goto e
}
func Fn7015(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, H, I, J, c, p, q, K, r, s, g, L, t, h, e int32
	var N, u, v, i, O, j, P, Q, w, x, k, R, S, l, y, T int32
	var z, U, n, V, W, o, X, A, B, Y, d, C, Z, D, E, F int32
	_, _, _, _, _, _ = H, I, L, P, S, Y
	G = m.G0
	f = G - 16
	m.G0 = f
	H = 28034728
	I = 28034732
	J = m.G0
	c = J - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p + -46 {
	case 0:
		goto e
	case 1:
		l = l0
		goto a
	default:
	}
	if p != 0 {
		g = l0
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	if s != 0 {
		l = s
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	C = -1
	if d != C {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	F = C
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
i:
	T = *(*int32)(unsafe.Add(a, _consts[181]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn7221(m, z)
	a = m.M
	b = m.StepsLeft
	n = U + 1
	if uint32(T) < uint32(n) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	A = z
	B = V
k:
	m.StepsLeft = b - 1
	Y = Fn7215(m, B, A)
	a = m.M
	b = m.StepsLeft
	d = y
	goto b
a:
	m.StepsLeft = b - 1
	y = Fn7029(m, l, f+12, c+12)
	a = m.M
	b = m.StepsLeft
	if y != -1 {
		goto i
	}
	d = -1
	goto b
c:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	v = base.B2i32(u != 47)
	i = e + N + v + 1
	O = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(i) <= uint32(O) {
		w = t
		x = h
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, t, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	w = j
	x = Q
l:
	m.StepsLeft = b - 1
	k = Fn7215(m, w, x)
	a = m.M
	b = m.StepsLeft
	if u == 47 {
		goto m
	}
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(R)
m:
	m.StepsLeft = b - 1
	S = Fn7215(m, k+e+v, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto d
	}
	if q == 47 {
		goto n
	}
	r = 0
o:
	g = l0 + r
	goto c
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		goto d
	}
	r = 2
	goto o
j:
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn7241(m, W, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = n
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = X
	B = o
	goto k
g:
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	D = Fn6974(m, d, Z)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto p
	}
	E = 0
q:
	F = E
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	E = -1
	goto q
}
func Fn7016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, H, I, J, c, p, q, K, r, s, g, L, t, h, e int32
	var N, u, v, i, O, j, P, Q, w, x, k, R, S, l, y, T int32
	var z, U, n, V, W, o, X, A, B, Y, d, C, Z, D, E, F int32
	_, _, _, _, _, _ = H, I, L, P, S, Y
	G = m.G0
	f = G - 16
	m.G0 = f
	H = 28034728
	I = 28034732
	J = m.G0
	c = J - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p + -46 {
	case 0:
		goto e
	case 1:
		l = l0
		goto a
	default:
	}
	if p != 0 {
		g = l0
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	if s != 0 {
		l = s
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	C = -1
	if d != C {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	F = C
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
i:
	T = *(*int32)(unsafe.Add(a, _consts[181]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn7221(m, z)
	a = m.M
	b = m.StepsLeft
	n = U + 1
	if uint32(T) < uint32(n) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	A = z
	B = V
k:
	m.StepsLeft = b - 1
	Y = Fn7215(m, B, A)
	a = m.M
	b = m.StepsLeft
	d = y
	goto b
a:
	m.StepsLeft = b - 1
	y = Fn7029(m, l, f+12, c+12)
	a = m.M
	b = m.StepsLeft
	if y != -1 {
		goto i
	}
	d = -1
	goto b
c:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	v = base.B2i32(u != 47)
	i = e + N + v + 1
	O = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(i) <= uint32(O) {
		w = t
		x = h
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, t, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	w = j
	x = Q
l:
	m.StepsLeft = b - 1
	k = Fn7215(m, w, x)
	a = m.M
	b = m.StepsLeft
	if u == 47 {
		goto m
	}
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(R)
m:
	m.StepsLeft = b - 1
	S = Fn7215(m, k+e+v, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto d
	}
	if q == 47 {
		goto n
	}
	r = 0
o:
	g = l0 + r
	goto c
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		goto d
	}
	r = 2
	goto o
j:
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn7241(m, W, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = n
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = X
	B = o
	goto k
g:
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	D = Fn6971(m, d, Z)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto p
	}
	E = 0
q:
	F = E
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	E = -1
	goto q
}
func Fn7017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, H, I, J, c, p, q, K, r, s, g, L, t, h, e int32
	var N, u, v, i, O, j, P, Q, w, x, k, R, S, l, y, T int32
	var z, U, n, V, W, o, X, A, B, Y, d, C, Z, D, E, F int32
	_, _, _, _, _, _ = H, I, L, P, S, Y
	G = m.G0
	f = G - 16
	m.G0 = f
	H = 28034728
	I = 28034732
	J = m.G0
	c = J - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p + -46 {
	case 0:
		goto e
	case 1:
		l = l0
		goto a
	default:
	}
	if p != 0 {
		g = l0
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	if s != 0 {
		l = s
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	C = -1
	if d != C {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	F = C
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
i:
	T = *(*int32)(unsafe.Add(a, _consts[181]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn7221(m, z)
	a = m.M
	b = m.StepsLeft
	n = U + 1
	if uint32(T) < uint32(n) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	A = z
	B = V
k:
	m.StepsLeft = b - 1
	Y = Fn7215(m, B, A)
	a = m.M
	b = m.StepsLeft
	d = y
	goto b
a:
	m.StepsLeft = b - 1
	y = Fn7029(m, l, f+12, c+12)
	a = m.M
	b = m.StepsLeft
	if y != -1 {
		goto i
	}
	d = -1
	goto b
c:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	v = base.B2i32(u != 47)
	i = e + N + v + 1
	O = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(i) <= uint32(O) {
		w = t
		x = h
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, t, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	w = j
	x = Q
l:
	m.StepsLeft = b - 1
	k = Fn7215(m, w, x)
	a = m.M
	b = m.StepsLeft
	if u == 47 {
		goto m
	}
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(R)
m:
	m.StepsLeft = b - 1
	S = Fn7215(m, k+e+v, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto d
	}
	if q == 47 {
		goto n
	}
	r = 0
o:
	g = l0 + r
	goto c
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		goto d
	}
	r = 2
	goto o
j:
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn7241(m, W, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = n
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = X
	B = o
	goto k
g:
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	D = Fn6965(m, d, Z)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto p
	}
	E = 0
q:
	F = E
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	E = -1
	goto q
}
func Fn7018(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, H, I, J, c, r, s, K, t, u, g, L, v, h, e int32
	var N, w, x, i, O, j, P, Q, y, z, k, R, S, l, A, T int32
	var B, U, n, V, W, o, X, C, D, Y, d, Z, aa, ab, p, E int32
	var ac, q, F int32
	_, _, _, _, _, _, _ = H, I, L, P, S, Y, ac
	G = m.G0
	f = G - 16
	m.G0 = f
	H = 28034728
	I = 28034732
	J = m.G0
	c = J - 16
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -46 {
	case 0:
		goto f
	case 1:
		l = l0
		goto a
	default:
	}
	if r != 0 {
		g = l0
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	if u != 0 {
		l = u
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	if d != -1 {
		goto h
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	F = Z
i:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
j:
	T = *(*int32)(unsafe.Add(a, _consts[181]))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn7221(m, B)
	a = m.M
	b = m.StepsLeft
	n = U + 1
	if uint32(T) < uint32(n) {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	C = B
	D = V
l:
	m.StepsLeft = b - 1
	Y = Fn7215(m, D, C)
	a = m.M
	b = m.StepsLeft
	d = A
	goto b
a:
	m.StepsLeft = b - 1
	A = Fn7029(m, l, f+12, c+12)
	a = m.M
	b = m.StepsLeft
	if A != -1 {
		goto j
	}
	d = -1
	goto b
c:
	L = 0
	v = *(*int32)(unsafe.Add(a, _consts[182]))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	x = base.B2i32(w != 47)
	i = e + N + x + 1
	O = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(i) <= uint32(O) {
		y = v
		z = h
		goto m
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, v, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto g
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	y = j
	z = Q
m:
	m.StepsLeft = b - 1
	k = Fn7215(m, y, z)
	a = m.M
	b = m.StepsLeft
	if w == 47 {
		goto n
	}
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(R)
n:
	m.StepsLeft = b - 1
	S = Fn7215(m, k+e+x, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto d
	}
	if s == 47 {
		goto o
	}
	t = 0
p:
	g = l0 + t
	goto c
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		goto d
	}
	t = 2
	goto p
k:
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn7241(m, W, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = n
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = X
	D = o
	goto l
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	p = Fn6984(m, d, ab, 67117060)
	a = m.M
	b = m.StepsLeft
	if p == -1 {
		q = aa
		goto e
	}
	m.StepsLeft = b - 1
	E = Fn6988(m, p)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		q = E
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn6946(m, p)
	a = m.M
	b = m.StepsLeft
	q = 0
e:
	F = q
	goto i
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, f, F, G, H, c, p, q, I, r, s, g, J, t, h, e int32
	var K, u, v, i, L, j, N, O, w, x, k, P, Q, l, y, R int32
	var z, S, n, T, U, o, V, A, B, W, d, C, X, Y, Z, D int32
	_, _, _, _, _, _ = F, G, J, N, Q, W
	E = m.G0
	f = E - 16
	m.G0 = f
	F = 28034728
	G = 28034732
	H = m.G0
	c = H - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p + -46 {
	case 0:
		goto e
	case 1:
		l = l0
		goto a
	default:
	}
	if p != 0 {
		g = l0
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	if s != 0 {
		l = s
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	C = -1
	if d != C {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	D = C
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return D
i:
	R = *(*int32)(unsafe.Add(a, _consts[181]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn7221(m, z)
	a = m.M
	b = m.StepsLeft
	n = S + 1
	if uint32(R) < uint32(n) {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	A = z
	B = T
k:
	m.StepsLeft = b - 1
	W = Fn7215(m, B, A)
	a = m.M
	b = m.StepsLeft
	d = y
	goto b
a:
	m.StepsLeft = b - 1
	y = Fn7029(m, l, f+12, c+12)
	a = m.M
	b = m.StepsLeft
	if y != -1 {
		goto i
	}
	d = -1
	goto b
c:
	J = 0
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	v = base.B2i32(u != 47)
	i = e + K + v + 1
	L = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(i) <= uint32(L) {
		w = t
		x = h
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, t, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = j
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	w = j
	x = O
l:
	m.StepsLeft = b - 1
	k = Fn7215(m, w, x)
	a = m.M
	b = m.StepsLeft
	if u == 47 {
		goto m
	}
	P = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(P)
m:
	m.StepsLeft = b - 1
	Q = Fn7215(m, k+e+v, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto d
	}
	if q == 47 {
		goto n
	}
	r = 0
o:
	g = l0 + r
	goto c
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if I == 0 {
		goto d
	}
	r = 2
	goto o
j:
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn7241(m, U, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = n
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = V
	B = o
	goto k
g:
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Y = Fn6990(m, d, X, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		D = Y
		goto h
	}
	m.StepsLeft = b
	return 0
}
func Fn7020(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, H, I, J, c, p, q, K, r, s, g, L, t, h, e int32
	var N, u, v, i, O, j, P, Q, w, x, k, R, S, l, y, T int32
	var z, U, n, V, W, o, X, A, B, Y, d, C, Z, D, E, F int32
	_, _, _, _, _, _ = H, I, L, P, S, Y
	G = m.G0
	f = G - 16
	m.G0 = f
	H = 28034728
	I = 28034732
	J = m.G0
	c = J - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p + -46 {
	case 0:
		goto e
	case 1:
		l = l1
		goto a
	default:
	}
	if p != 0 {
		g = l1
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	if s != 0 {
		l = s
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	d = -1
b:
	m.G0 = c + 16
	C = -1
	if d != C {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	F = C
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
i:
	T = *(*int32)(unsafe.Add(a, _consts[181]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn7221(m, z)
	a = m.M
	b = m.StepsLeft
	n = U + 1
	if uint32(T) < uint32(n) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	A = z
	B = V
k:
	m.StepsLeft = b - 1
	Y = Fn7215(m, B, A)
	a = m.M
	b = m.StepsLeft
	d = y
	goto b
a:
	m.StepsLeft = b - 1
	y = Fn7029(m, l, f+12, c+12)
	a = m.M
	b = m.StepsLeft
	if y != -1 {
		goto i
	}
	d = -1
	goto b
c:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	v = base.B2i32(u != 47)
	i = e + N + v + 1
	O = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(i) <= uint32(O) {
		w = t
		x = h
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, t, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	w = j
	x = Q
l:
	m.StepsLeft = b - 1
	k = Fn7215(m, w, x)
	a = m.M
	b = m.StepsLeft
	if u == 47 {
		goto m
	}
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(R)
m:
	m.StepsLeft = b - 1
	S = Fn7215(m, k+e+v, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q == 0 {
		goto d
	}
	if q == 47 {
		goto n
	}
	r = 0
o:
	g = l1 + r
	goto c
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if K == 0 {
		goto d
	}
	r = 2
	goto o
j:
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn7241(m, W, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = n
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = X
	B = o
	goto k
g:
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	D = Fn6973(m, l0, d, Z)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto p
	}
	E = 0
q:
	F = E
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	E = -1
	goto q
}
func Fn7025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, j, U, V, W, f, u, v, X, w, x, k, Y, y, l, i int32
	var Z, z, A, n, aa, o, ab, ac, B, C, p, ad, ae, q, D, af int32
	var E, ag, r, ah, ai, s, aj, F, G, ak, g, H, al, am, an, c int32
	var I, J, h, ao, K, ap, t, L int32
	var d, aq, ar, as, at, N, e, O, P, Q, R, S, au, av, aw int64
	_, _, _, _, _, _ = U, V, Y, ab, ae, ak
	T = m.G0
	j = T - 16
	m.G0 = j
	U = 28034728
	V = 28034732
	W = m.G0
	f = W - 16
	m.G0 = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u + -46 {
	case 0:
		goto f
	case 1:
		q = l0
		goto a
	default:
	}
	if u != 0 {
		k = l0
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	if x != 0 {
		q = x
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[78])) = 48
	g = -1
b:
	m.G0 = f + 16
	H = -1
	if g != H {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 44
	L = H
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return L
j:
	af = *(*int32)(unsafe.Add(a, _consts[181]))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ag = Fn7221(m, E)
	a = m.M
	b = m.StepsLeft
	r = ag + 1
	if uint32(af) < uint32(r) {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	F = E
	G = ah
l:
	m.StepsLeft = b - 1
	ak = Fn7215(m, G, F)
	a = m.M
	b = m.StepsLeft
	g = D
	goto b
a:
	m.StepsLeft = b - 1
	D = Fn7029(m, q, j+12, f+12)
	a = m.M
	b = m.StepsLeft
	if D != -1 {
		goto j
	}
	g = -1
	goto b
c:
	Y = 0
	y = *(*int32)(unsafe.Add(a, _consts[182]))
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	i = Fn7221(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn7221(m, k)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l+i+-1))))
	A = base.B2i32(z != 47)
	n = i + Z + A + 1
	aa = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(n) <= uint32(aa) {
		B = y
		C = l
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn7241(m, y, n)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto g
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	*(*int32)(unsafe.Add(a, _consts[182])) = o
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	B = o
	C = ac
m:
	m.StepsLeft = b - 1
	p = Fn7215(m, B, C)
	a = m.M
	b = m.StepsLeft
	if z == 47 {
		goto n
	}
	ad = 47
	*(*uint16)(unsafe.Add(a, uint32(p+i))) = uint16(ad)
n:
	m.StepsLeft = b - 1
	ae = Fn7215(m, p+i+A, k)
	a = m.M
	b = m.StepsLeft
	q = p
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if v == 0 {
		goto d
	}
	if v == 47 {
		goto o
	}
	w = 0
p:
	k = l0 + w
	goto c
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if X == 0 {
		goto d
	}
	w = 2
	goto p
k:
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	s = Fn7241(m, ai, r)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = 48
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = r
	*(*int32)(unsafe.Add(a, _consts[97])) = s
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = aj
	G = s
	goto l
h:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[97]))
	an = m.G0
	c = an - 64
	m.G0 = c
	I = -1
	m.StepsLeft = b - 1
	J = Fn6966(m, g, (l2^I)&1, am, c)
	a = m.M
	b = m.StepsLeft
	if J == al {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = J
	t = I
e:
	m.G0 = c + 64
	L = t
	goto i
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = as
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = d
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = h
	N = *(*int64)(unsafe.Add(a, uint32(c)+56))
	e = 1000000000
	O = base.I64_div_u_s(N, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Q = base.I64_div_u_s(P, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	S = base.I64_div_u_s(R, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S
	au = R - S*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(au)
	av = P - Q*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(av)
	aw = N - O*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(aw)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = d
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	K = (ao + -2) & 255
	if 5 < uint32(K) {
		t = h
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ap
	t = h
	goto e
}
func Fn7048(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e, i, j int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	b = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[190])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	i = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = i
	j = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return f
}
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, c, R, q, S, y, h, z, f, A, B, j, C, k, r, D int32
	var T, E, F, s, l, U, V, W, d, t, X, u, Y, G, i, H int32
	var g, I, J, n, K, o, v, L, Z, N, O, w, p, aa, ab, ac int32
	var e, x, ad, ae, af int32
	var ag, ah, P int64
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	q = R + 131072
	if q != 14 {
		goto k
	}
	S = *(*int32)(unsafe.Add(b, _consts[193]))
	if S != 0 {
		goto l
	}
	y = 8529151
m:
	t = y
e:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = X + 131086
	if u != 14 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(b, _consts[193]))
	if Y != 0 {
		goto o
	}
	G = 8529151
p:
	x = G
f:
	ag = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ah = *(*int64)(unsafe.Add(b, uint32(l0)))
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c+24))) = ad + 1900
	P = 32
	*(*int64)(unsafe.Add(b, uint32(c+16))) = base.I64_rotl(ah, P)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_rotl(ag, P)
	m.StepsLeft = a - 1
	ae = Fn7182(m, l1, 26, 8573170, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto q
	}
	if ae < 26 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = q >> 16
	z = 65535
	f = q & z
	if f != z {
		goto g
	}
	if 5 < h {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[193])))
	if A != 0 {
		goto s
	}
	B = 8533991
t:
	t = B
	goto e
l:
	y = 8551439
	goto m
g:
	j = 8581403
	switch h + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		d = j
	case 3:
		goto w
	case 4:
		goto x
	}
a:
	t = d
	goto e
s:
	B = A + 8
	goto t
h:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		d = l
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[193])))
	m.StepsLeft = a - 1
	W = Fn7088(m, l, V)
	b = m.M
	a = m.StepsLeft
	d = W
	goto a
c:
	if f == 0 {
		s = k
		goto y
	}
	r = k
	D = f
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn7221(m, r)
	b = m.M
	a = m.StepsLeft
	E = r + T + 1
	F = D + -1
	if F != 0 {
		r = E
		D = F
		goto z
	}
	s = E
y:
	if h == 1 {
		d = s
		goto a
	}
	l = s
	goto h
x:
	if 3 < uint32(f) {
		d = j
		goto a
	}
	k = 10416736
	goto c
w:
	C = 8581403
	if f == 0 {
		l = C
		goto h
	}
	d = C
	goto a
v:
	if 49 < uint32(f) {
		d = j
		goto a
	}
	k = 10416416
	goto c
u:
	if 1 < uint32(f) {
		d = j
		goto a
	}
	k = 10416400
	goto c
n:
	i = u >> 16
	H = 65535
	g = u & H
	if g != H {
		goto i
	}
	if 5 < i {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[193])))
	if I != 0 {
		goto A
	}
	J = 8533991
B:
	x = J
	goto f
o:
	G = 8551439
	goto p
i:
	n = 8581403
	switch i + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		e = n
	case 3:
		goto E
	case 4:
		goto F
	}
b:
	x = e
	goto f
A:
	J = I + 8
	goto B
j:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa == 0 {
		e = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[193])))
	m.StepsLeft = a - 1
	ac = Fn7088(m, p, ab)
	b = m.M
	a = m.StepsLeft
	e = ac
	goto b
d:
	if g == 0 {
		w = o
		goto G
	}
	v = o
	L = g
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn7221(m, v)
	b = m.M
	a = m.StepsLeft
	N = v + Z + 1
	O = L + -1
	if O != 0 {
		v = N
		L = O
		goto H
	}
	w = N
G:
	if i == 1 {
		e = w
		goto b
	}
	p = w
	goto j
F:
	if 3 < uint32(g) {
		e = n
		goto b
	}
	o = 10416736
	goto d
E:
	K = 8581403
	if g == 0 {
		p = K
		goto j
	}
	e = K
	goto b
D:
	if 49 < uint32(g) {
		e = n
		goto b
	}
	o = 10416416
	goto d
C:
	if 1 < uint32(g) {
		e = n
		goto b
	}
	o = 10416400
	goto d
r:
	m.G0 = c + 32
	m.StepsLeft = a
	return l1
q:
	m.StepsLeft = a
	return 0
}
func Fn7071(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var r, s, f, b, t, u, h, i, j, k, v, w, l, c, d, n int32
	var o, p, q, g int32
	_ = r
	r = 0
	s = m.G0
	f = s - 400
	m.G0 = f
	b = f + 10
	t = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[190])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(k)
	v = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = v
	w = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+325)) = h
	if l1 != 0 {
		goto b
	}
	g = 0
a:
	m.G0 = f + 400
	m.StepsLeft = e
	return g
b:
	l = 65
	if uint32(l1) < uint32(l) {
		goto c
	}
	c = l
d:
	d = 0
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+75+d))))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(n)
	if n == 0 {
		p = d
		goto f
	}
	o = d + 1
	if c != o {
		d = o
		goto e
	}
	p = c
f:
	if p == c {
		goto g
	}
	g = 0
	goto a
c:
	c = l1
	goto d
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c+-1))) = uint8(q)
	g = q
	goto a
}
func Fn7101(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var c, B, o, C, p, q, a, h, r, s, t, d, u, v, k, w float64
	var l, e, x, i, f, y float64
	var z, g, A int64
	var n, j int32
	c = base.F64_abs(l0)
	z = base.I64_reinterpret_f64(l0)
	n = base.I32_wrap_i64(int64(uint64(z)>>52)) & 2047
	if uint32(n) < 1049 {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn7124(m, c)
	b = m.StepsLeft
	f = base.F64_add(B, float64(0.6931471805599453))
a:
	if z < 0 {
		goto g
	}
	y = f
h:
	m.StepsLeft = b
	return y
f:
	if !(uint32(n) < 1024) {
		o = float64(1)
		m.StepsLeft = b - 1
		C = Fn7124(m, base.F64_add(base.F64_add(c, c), base.F64_div(o, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), o))))))
		b = m.StepsLeft
		f = C
		goto a
	}
	if uint32(n) < 997 {
		f = c
		goto a
	}
	p = base.F64_mul(l0, l0)
	q = float64(1)
	a = base.F64_add(c, base.F64_div(p, base.F64_add(base.F64_sqrt(base.F64_add(p, q)), q)))
	g = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < g {
		goto i
	}
	if uint64(g) < 13830554455654793216 {
		goto j
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		x = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	i = base.F64_div(base.F64_sub(a, a), float64(0))
b:
	f = i
	goto a
c:
	i = x
	goto b
d:
	k = base.F64_div(d, base.F64_add(d, float64(2)))
	w = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	l = base.F64_mul(k, k)
	e = base.F64_mul(l, l)
	x = base.F64_add(base.F64_mul(u, float64(0.6931471803691238)), base.F64_add(d, base.F64_sub(base.F64_add(base.F64_mul(k, base.F64_add(w, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(l, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), v), w)))
	goto c
e:
	h = base.F64_add(a, float64(1))
	A = base.I64_reinterpret_f64(h)
	j = base.I32_wrap_i64(int64(uint64(A)>>32)) + 614242
	if 1129316351 < uint32(j) {
		s = float64(0)
		goto k
	}
	if 1074790399 < uint32(j) {
		goto l
	}
	r = base.F64_sub(a, base.F64_add(h, float64(-1)))
m:
	s = base.F64_div(r, h)
k:
	t = base.F64_convert_i32_s(int32(uint32(j)>>20) + -1023)
	d = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(j&1048575+1072079006)<<32|A&4294967295), float64(-1))
	u = t
	v = base.F64_add(base.F64_mul(t, float64(1.9082149292705877e-10)), s)
	goto d
i:
	if uint64(g) <= 9218868437227405311 {
		goto e
	}
	i = a
	goto b
j:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(g)>>31)))) {
		i = a
		goto b
	}
	if 13822319959671308288 <= uint64(g) {
		goto e
	}
	d = a
	u = float64(0)
	v = float64(0)
	goto d
l:
	r = base.F64_add(base.F64_sub(a, h), float64(1))
	goto m
g:
	y = base.F64_neg(f)
	goto h
}
func Fn7111(m *base.Module, l0 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var a, y, l, n, z, b, p, A, f, B, C, D, i, E, F, q float64
	var G, H, I, r, e, J, K, X, Y, Z, L, N, O, aa, ab, j float64
	var s, ac, ad, ae, af, ag, P, ah, Q, g, ai, R, S float64
	var t, u, v, w, aj, T int64
	var o, U, x, h, k, V, ak, W int32
	_ = ak
	a = base.F64_abs(l0)
	t = base.I64_reinterpret_f64(a)
	if 4604418530035630079 < uint64(t) {
		goto h
	}
	if uint64(t) < 4490088828488384512 {
		S = float64(1)
		goto e
	}
	u = base.I64_reinterpret_f64(a)
	o = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if uint32(o) < 1078159482 {
		goto i
	}
	if base.F64_ne(a, a) != 0 {
		r = a
		goto c
	}
	if 0 <= u {
		goto j
	}
	e = float64(-1)
a:
	J = float64(1)
	K = base.F64_add(e, J)
	m.StepsLeft = c
	return base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(K, K)), J)
e:
	m.StepsLeft = c
	return S
h:
	if 4649454526309335039 < uint64(t) {
		goto k
	}
	v = base.I64_reinterpret_f64(a)
	k = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if 63 <= uint32(k+-969) {
		goto l
	}
	V = k
m:
	ak = 0
	Z = *(*float64)(unsafe.Add(d, _consts[49]))
	L = *(*float64)(unsafe.Add(d, _consts[50]))
	N = base.F64_add(base.F64_mul(a, Z), L)
	O = base.F64_sub(N, L)
	aa = *(*float64)(unsafe.Add(d, _consts[51]))
	ab = *(*float64)(unsafe.Add(d, _consts[52]))
	j = base.F64_add(base.F64_mul(O, aa), base.F64_add(base.F64_mul(O, ab), a))
	s = base.F64_mul(j, j)
	ac = *(*float64)(unsafe.Add(d, _consts[53]))
	ad = *(*float64)(unsafe.Add(d, _consts[54]))
	ae = *(*float64)(unsafe.Add(d, _consts[55]))
	af = *(*float64)(unsafe.Add(d, _consts[56]))
	w = base.I64_reinterpret_f64(N)
	W = base.I32_wrap_i64(w) << 4 & 2032
	ag = *(*float64)(unsafe.Add(d, uint32(W)+uint32(_consts[57])))
	P = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(j, ac), ad)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(j, ae), af)), base.F64_add(ag, j)))
	aj = *(*int64)(unsafe.Add(d, uint32(W)+uint32(_consts[58])))
	T = aj + w<<45
	if V != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	ah = Fn7116(m, P, T, w)
	d = m.M
	c = m.StepsLeft
	g = ah
b:
	m.StepsLeft = c
	return base.F64_mul(base.F64_add(g, base.F64_div(float64(1), g)), float64(0.5))
c:
	e = r
	goto a
f:
	A = base.F64_mul(b, float64(0.5))
	f = base.F64_mul(b, A)
	B = base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	C = base.F64_sub(float64(3), base.F64_mul(B, A))
	D = base.F64_mul(f, base.F64_div(base.F64_sub(B, C), base.F64_sub(float64(6), base.F64_mul(b, C))))
	if h != 0 {
		goto o
	}
	e = base.F64_sub(b, base.F64_sub(base.F64_mul(b, D), f))
	goto a
p:
	if uint32(o) < 1016070144 {
		r = a
		goto c
	}
	b = a
	h = 0
	p = float64(0)
	goto f
d:
	z = base.F64_sub(l, n)
	b = z
	h = x
	p = base.F64_sub(base.F64_sub(l, z), n)
	goto f
g:
	U = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	y = base.F64_convert_i32_s(U)
	x = U
	l = base.F64_add(a, base.F64_mul(y, float64(-0.6931471803691238)))
	n = base.F64_mul(y, float64(1.9082149292705877e-10))
	goto d
i:
	if uint32(o) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(o) {
		goto g
	}
	if u < 0 {
		goto q
	}
	x = 1
	l = base.F64_add(a, float64(-0.6931471803691238))
	n = float64(1.9082149292705877e-10)
	goto d
j:
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto g
	}
	e = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
q:
	x = -1
	l = base.F64_add(a, float64(0.6931471803691238))
	n = float64(-1.9082149292705877e-10)
	goto d
o:
	i = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(D, p)), p), f)
	switch h + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	F = base.F64_reinterpret_i64(base.I64_extend_i32_u(h+1023) << 52)
	if uint32(h) < 57 {
		goto t
	}
	q = base.F64_add(base.F64_sub(b, i), float64(1))
	if h == 1024 {
		goto u
	}
	G = base.F64_mul(q, F)
v:
	e = base.F64_add(G, float64(-1))
	goto a
s:
	if base.F64_lt(b, float64(-0.25)) == 0 {
		goto w
	}
	e = base.F64_mul(base.F64_sub(i, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
r:
	e = base.F64_add(base.F64_mul(base.F64_sub(b, i), float64(0.5)), float64(-0.5))
	goto a
w:
	E = base.F64_sub(b, i)
	e = base.F64_add(base.F64_add(E, E), float64(1))
	goto a
t:
	H = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-h) << 52)
	if 19 < uint32(h) {
		goto x
	}
	I = base.F64_add(base.F64_sub(float64(1), H), base.F64_sub(b, i))
y:
	r = base.F64_mul(I, F)
	goto c
u:
	G = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto v
x:
	I = base.F64_add(base.F64_sub(b, base.F64_add(i, H)), float64(1))
	goto y
k:
	m.StepsLeft = c - 1
	ai = Fn7115(m, base.F64_add(a, float64(-1416.0996898839683)))
	d = m.M
	c = m.StepsLeft
	R = float64(2.247116418577895e+307)
	S = base.F64_mul(base.F64_mul(ai, R), R)
	goto e
l:
	if !(969 <= uint32(k)) {
		g = float64(1)
		goto b
	}
	if uint32(k) < 1033 {
		V = 0
		goto m
	}
	if v == -4503599627370496 {
		g = float64(0)
		goto b
	}
	if k == 2047 {
		g = base.F64_add(a, float64(1))
		goto b
	}
	if !(-1 < v) {
		m.StepsLeft = c - 1
		X = Fn7113(m, 0)
		d = m.M
		c = m.StepsLeft
		g = X
		goto b
	}
	m.StepsLeft = c - 1
	Y = Fn7114(m, 0)
	d = m.M
	c = m.StepsLeft
	g = Y
	goto b
n:
	Q = base.F64_reinterpret_i64(T)
	g = base.F64_add(base.F64_mul(Q, P), Q)
	goto b
}
func Fn7116(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var c, b, d, a, e, f, g float64
	if l2&2147483648 != 0 {
		b = base.F64_reinterpret_i64(l1 + 4602678819172646912)
		d = base.F64_mul(b, l0)
		a = base.F64_add(d, b)
		if base.F64_lt(a, float64(1)) == 0 {
			g = a
		} else {
			e = float64(1)
			f = base.F64_add(a, e)
			g = base.F64_add(base.F64_add(f, base.F64_add(base.F64_add(d, base.F64_sub(b, a)), base.F64_add(a, base.F64_sub(e, f)))), float64(-1))
		}
		return base.F64_mul(g, float64(2.2250738585072014e-308))
	}
	c = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(c, l0), c), float64(5.486124068793689e+303))
}
func Fn7132(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if 1074 < uint32(e) {
		h = l0
		goto a
	}
	if 1021 < uint32(e) {
		goto c
	}
	return base.F64_mul(l0, float64(0))
a:
	return h
c:
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) == 0 {
		goto d
	}
	c = base.F64_add(base.F64_add(a, b), float64(-1))
b:
	if d < 0 {
		goto e
	}
	g = c
f:
	h = g
	goto a
d:
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto b
	}
	c = base.F64_add(f, float64(1))
	goto b
e:
	g = base.F64_neg(c)
	goto f
}
func Fn7133(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn7136(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	var h, a, s, i, j, t, c, l, u, d, v, w, x, g, y, z float64
	var n, A, B, C, o, b, G, D, E float64
	var p, q int64
	var k, F, r, e int32
	h = base.F64_copysign(float64(0.5), l0)
	a = base.F64_abs(l0)
	p = base.I64_reinterpret_f64(a)
	if 4649454526309335039 < uint64(p) {
		goto g
	}
	q = base.I64_reinterpret_f64(a)
	k = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if uint32(k) < 1078159482 {
		goto h
	}
	if base.F64_ne(a, a) != 0 {
		o = a
		goto b
	}
	if 0 <= q {
		goto i
	}
	b = float64(-1)
a:
	if 4607182418800017407 < uint64(p) {
		goto j
	}
	if uint64(p) < 4490088828488384512 {
		E = l0
		goto d
	}
	m.StepsLeft = f
	return base.F64_mul(h, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
d:
	m.StepsLeft = f
	return E
g:
	m.StepsLeft = f - 1
	G = Fn7115(m, base.F64_add(a, float64(-1416.0996898839683)))
	f = m.StepsLeft
	D = float64(2.247116418577895e+307)
	E = base.F64_mul(base.F64_add(h, h), base.F64_mul(base.F64_mul(G, D), D))
	goto d
b:
	b = o
	goto a
e:
	u = base.F64_mul(c, float64(0.5))
	d = base.F64_mul(c, u)
	v = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	w = base.F64_sub(float64(3), base.F64_mul(v, u))
	x = base.F64_mul(d, base.F64_div(base.F64_sub(v, w), base.F64_sub(float64(6), base.F64_mul(c, w))))
	if e != 0 {
		goto k
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, x), d))
	goto a
l:
	if uint32(k) < 1016070144 {
		o = a
		goto b
	}
	c = a
	e = 0
	l = float64(0)
	goto e
c:
	t = base.F64_sub(i, j)
	c = t
	e = r
	l = base.F64_sub(base.F64_sub(i, t), j)
	goto e
f:
	F = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	s = base.F64_convert_i32_s(F)
	r = F
	i = base.F64_add(a, base.F64_mul(s, float64(-0.6931471803691238)))
	j = base.F64_mul(s, float64(1.9082149292705877e-10))
	goto c
h:
	if uint32(k) < 1071001155 {
		goto l
	}
	if 1072734897 < uint32(k) {
		goto f
	}
	if q < 0 {
		goto m
	}
	r = 1
	i = base.F64_add(a, float64(-0.6931471803691238))
	j = float64(1.9082149292705877e-10)
	goto c
i:
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto f
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
m:
	r = -1
	i = base.F64_add(a, float64(0.6931471803691238))
	j = float64(-1.9082149292705877e-10)
	goto c
k:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(x, l)), l), d)
	switch e + 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	z = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if uint32(e) < 57 {
		goto p
	}
	n = base.F64_add(base.F64_sub(c, g), float64(1))
	if e == 1024 {
		goto q
	}
	A = base.F64_mul(n, z)
r:
	b = base.F64_add(A, float64(-1))
	goto a
o:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto s
	}
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
n:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
s:
	y = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(y, y), float64(1))
	goto a
p:
	B = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if 19 < uint32(e) {
		goto t
	}
	C = base.F64_add(base.F64_sub(float64(1), B), base.F64_sub(c, g))
u:
	o = base.F64_mul(C, z)
	goto b
q:
	A = base.F64_mul(base.F64_add(n, n), float64(8.98846567431158e+307))
	goto r
t:
	C = base.F64_add(base.F64_sub(c, base.F64_add(g, B)), float64(1))
	goto u
j:
	m.StepsLeft = f
	return base.F64_mul(h, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
}
func Fn7169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, c, h, i, j, f, p, k, q, l, g, r, n, s, t int32
	var u, v, d int32
	e = l1
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		l = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i + -1 | i
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j | 32
	k = -1
e:
	if k == 0 {
		goto f
	}
	d = -1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == l {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = e & 255
	if r == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	d = n
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + p
	k = 0
	goto e
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+15, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if t != 1 {
		d = -1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn7174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, e, f, q, g, h, i, j, r int32
	var c, d, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n&128 == 0 {
		f = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == p {
		goto c
	}
	e = 2
d:
	f = e
b:
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, 0, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if c < 0 {
		k = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto f
	}
	i = 4
	j = g
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	d = c + base.I64_extend_i32_s(r-j)
h:
	if d < 2147483648 {
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 61
	m.StepsLeft = b
	return -1
c:
	e = 1
	goto d
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
e:
	m.StepsLeft = b
	return 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		d = c
		goto h
	}
	i = 20
	j = h
	goto g
}
func Fn7195(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, h, i, u, j, k, l, n, e, o, p, q, r, v int32
	var s, f, t int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	h = d & 255
	if h == 32 {
		b = c
		goto a
	}
	if 4294967290 < uint32(d+-14) {
		b = c
		goto a
	}
	switch h + -43 {
	case 0:
		i = 1
		goto b
	default:
	case 2:
		goto c
	}
	j = b + 0
	k = d
	l = 1
d:
	n = k + -48
	if 9 < uint32(n) {
		f = 0
		goto e
	}
	e = j + 1
	o = n
	p = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = p*q - o
	v = int32(*(*int8)(unsafe.Add(g, uint32(e))))
	s = v + -48
	if uint32(s) < uint32(q) {
		e = e + 1
		o = s
		p = r
		goto f
	}
	f = r
e:
	if l != 0 {
		goto g
	}
	t = f
h:
	m.StepsLeft = a
	return t
b:
	u = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	j = c
	k = u
	l = i
	goto d
c:
	i = 0
	goto b
g:
	t = 0 - f
	goto h
}
func Fn7196(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, h, i, u, j, k, l, n, e, o, p, q, r, v int32
	var s, f, t int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	h = d & 255
	if h == 32 {
		b = c
		goto a
	}
	if 4294967290 < uint32(d+-14) {
		b = c
		goto a
	}
	switch h + -43 {
	case 0:
		i = 1
		goto b
	default:
	case 2:
		goto c
	}
	j = b + 0
	k = d
	l = 1
d:
	n = k + -48
	if 9 < uint32(n) {
		f = 0
		goto e
	}
	e = j + 1
	o = n
	p = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = p*q - o
	v = int32(*(*int8)(unsafe.Add(g, uint32(e))))
	s = v + -48
	if uint32(s) < uint32(q) {
		e = e + 1
		o = s
		p = r
		goto f
	}
	f = r
e:
	if l != 0 {
		goto g
	}
	t = f
h:
	m.StepsLeft = a
	return t
b:
	u = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	j = c
	k = u
	l = i
	goto d
c:
	i = 0
	goto b
g:
	t = 0 - f
	goto h
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	g := m.M
	var l, h, a, i, j, b, e, n, o, p, q, r, s, f, c, t int32
	var k, u int32
	if l2 == 0 {
		m.StepsLeft = d
		return 0
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if l == 0 {
		s = l1
		goto b
	}
	h = l0 + 1
	a = l1
	i = l2 + -1
	j = l
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b = j & 255
	e = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
	if e == 0 {
		f = a
		c = b
		goto a
	}
	if i == 0 {
		f = a
		c = b
		goto a
	}
	if j&255 == e {
		goto d
	}
	if uint32(b+-65) < 26 {
		goto e
	}
	n = b
f:
	if uint32(e+-65) < 26 {
		goto g
	}
	o = e
h:
	if n != o {
		f = a
		c = b
		goto a
	}
d:
	p = 1
	q = a + p
	r = int32(*(*uint8)(unsafe.Add(g, uint32(h))))
	if r != 0 {
		h = h + p
		a = q
		i = i + -1
		j = r
		goto c
	}
	s = q
b:
	f = s
	c = 0
a:
	if uint32(c+-65) < 26 {
		goto i
	}
	t = c
j:
	k = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(k+-65) < 26 {
		goto k
	}
	u = k
l:
	m.StepsLeft = d
	return t - u
e:
	n = b | 32
	goto f
g:
	o = e | 32
	goto h
i:
	t = c | 32
	goto j
k:
	u = k | 32
	goto l
}
func Fn7254(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, h, i, e, c int32
	var j, d, k, l, f, g, r, n, s, o, p int64
	q = m.G0
	a = q - 16
	m.G0 = a
	if l1 != 0 {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		k = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 == 0 {
			if c == 0 {
				f = d
				g = k
			} else {
				l = base.I64_extend_i32_u(c)
				f = d << (uint(l) % 64)
				g = int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64)) | k<<(uint(l)%64)
			}
		} else {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		r = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			n = int64(-9223372036854775807 - 1)
		} else {
			n = 0
		}
		s = *(*int64)(unsafe.Add(b, uint32(a)))
		o = s
		p = r ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | n
	} else {
		j = 0
		o = j
		p = j
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	m.G0 = a + 16
	return
}
