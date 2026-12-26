package p62

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p56"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, c, n, o, f, g, p, i, d, h int32
	var j, e, q, k, r int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(n) {
		h = 0
		goto a
	}
	f = c + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	e = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(e) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(f))) = q | base.I64_extend_i32_u(i&127)<<(uint(e)%64)
	if i < 0 {
		e = e + 7
		goto c
	}
	d = 1
d:
	if d == 0 {
		h = d
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	r = int64(uint64(k) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(k) & 7
	h = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	d = 0
	goto d
}
func Fn44(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	var f int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	f = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(c)<<32
b:
	m.StepsLeft = a
	return f
a:
	if c == 0 {
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 0
}
func Fn88(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, n, o, p, g, q, h, r, i, j, d, s, t, f int32
	var u, k, v int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c < 0 {
		goto a
	}
	l = 12620148
	n = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if n&4 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	i = h + (r|c)<<2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == -1 {
		goto b
	}
	d = j + h
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == s {
		goto f
	}
g:
	i = d + 12
	goto e
a:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	goto a
c:
	goto h
b:
	f = 0
	goto c
d:
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(o) <= uint32(c) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	g = p + c<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		f = g
		goto c
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == 0 {
		f = d
		goto c
	}
	goto g
i:
	m.StepsLeft = b
	return
}
func Fn106(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, h, p, i, q, r, s, c, t, e, f, j, u, v int32
	var w, x, k, d, g, y int32
	m.StepsLeft = b - 1
	Fn4647(m, l0+48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0+80)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if o == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, l0+128)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	e = t + c*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if j == 255 {
		goto c
	}
	u = j - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(u)
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c != v {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if w-1 == c {
		goto g
	}
h:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4531(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	k = 12
	d = c
	g = x + c*k - k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		goto d
	}
	d = d - 1
	g = g - 12
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = d
	goto h
d:
	goto j
}
func Fn110(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g int32
	m.StepsLeft = b - 1
	Fn108(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn117(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, e, j, c, k int32
	d = l0 + 80
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if f == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(b, uint32(g)+244))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn3205(m, i, e, j, d, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn129(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, f, j, k, c int32
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if g != 0 {
		c = d
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+52)) = uint8(h)
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(b, uint32(e)+64))
	f = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if f == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k == 0 {
		c = d
		goto a
	}
	c = -1
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn131(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, e, l, n, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn128(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn129(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+48))
	k = *(*int32)(unsafe.Add(b, uint32(d)+68))
	*(*int32)(unsafe.Add(b, uint32(d)+68)) = k + 1
	e = *(*int32)(unsafe.Add(b, uint32(c)+48))
	l = *(*int32)(unsafe.Add(b, uint32(e)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn132(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, l, n, o, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn128(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn129(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+48))
	k = *(*int32)(unsafe.Add(b, uint32(d)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	e = 2
	goto e
}
func Fn148(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, f, n, o int32
	_ = g
	g = 12716220
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*int32)(unsafe.Add(b, _consts[7])) = 0
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, _consts[8])) = i
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[8])) = c
	m.StepsLeft = a - 1
	Fn147(m, c, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if k == 1 {
		goto c
	}
	e = d + 60
d:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = 4
	n = *(*int32)(unsafe.Add(b, uint32(d)+44))
	o = *(*int32)(unsafe.Add(b, uint32(c+l<<(uint(f)%32)+n<<(uint(f)%32)+32)))
	c = o
	goto a
b:
	m.StepsLeft = a
	return
c:
	e = c + 28
	goto d
}
func Fn162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	m.StepsLeft = a - 1
	Fn173(m, l0, l1, l2, l3, l4, 1, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = e | 8388608
	f = *(*int32)(unsafe.Add(b, uint32(c)+204))
	if f == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = g | 16
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn192(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn173(m, c, l0+48, e, f, g, int32(uint32(h&8388608)>>23), i&805306368)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = a
	return k
}
func Fn195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, e, h, i, j int32
	_ = i
	f = *(*int32)(unsafe.Add(b, _consts[8]))
	d = l0
	c = f + 48
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c+9))))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	i = Fn4552(m, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	d = d - 1
	c = c + 16
	goto a
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = h + 1
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k int32
	var l int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if c&1 != 0 {
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = *(*int32)(unsafe.Add(a, uint32(g+c)))
		e = h
	} else {
		e = c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = i + l1
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b
	return
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, e, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(f)+68))
	if c != d {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if g != 0 {
		goto d
	}
e:
	e = base.I32_div_s(c-d, int32(28))
	m.StepsLeft = a - 1
	Fn3285(m, l1, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3286(m, l1, e, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = l1
	m.StepsLeft = a - 1
	Fn197(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+48)) = h
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn204(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, a, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	a = g
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		d = *(*int32)(unsafe.Add(b, uint32(a)+128))
		if d != 0 {
			a = d
			continue
		}
		break
		break
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+140))
	if e != 0 {
		f = 0
		*(*int32)(unsafe.Add(b, uint32(e)+140)) = f
		*(*int32)(unsafe.Add(b, uint32(a)+140)) = f
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(a)+140)) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+140)) = a
	m.StepsLeft = c
	return a
}
func Fn212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, e, p, d, f, g, h, i, q, r, s, t int32
	var j int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if o == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if e != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if f != 0 {
		d = f
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	i = d
h:
	q = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if t != 0 {
		goto i
	}
	j = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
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
	i = e
	goto h
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	goto g
i:
	j = 3
	goto j
}
func Fn228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, e, n, d, f, g, h, i, o, p, q, r, j int32
	_ = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if e != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if f != 0 {
		d = f
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if g != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	i = d
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if r != 0 {
		goto h
	}
	j = -1
i:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	i = e
	goto g
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	goto f
h:
	j = 0
	goto i
}
func Fn229(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, g, n, d, h, i, j, e, o, p, q, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn211(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+128))
	if l == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if g == 0 {
		goto d
	}
	e = g
e:
	o = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if o != 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn205(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
b:
	m.StepsLeft = a
	return f + 56
a:
	m.StepsLeft = a
	return 0
c:
	f = c
	goto b
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+128))
	d = n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+128))
	if h != 0 {
		d = h
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+140))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = d
	e = d
	goto e
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = j
	goto h
}
func Fn239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn670(m)
		a = m.M
		b = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if e&65280 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+19)))
	if f&d != 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8625299, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn282(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn670(m)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, _consts[10]))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = f + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
}
func Fn299(m *base.Module, l0 int32, l1 int32) float64 {
	e := m.M
	var c, f, d int32
	var a, b float64
	c = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	a = base.F64_reinterpret_i64(base.I64_extend_i32_u(c&2146435072-54525952) << 32)
	f = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	if f == 0 {
		b = a
	} else {
		d = int32(uint32(c)>>20) & 2047
		if 106 < uint32(d) {
			b = a
		} else {
			b = base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-d<<20)<<32))
		}
	}
	return b
}
func Fn305(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g, h int32
	b = l0 - 4
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(1) << (uint(d) % 32)
	if b != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	if h == l0 {
		goto c
	}
d:
	m.StepsLeft = c
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if !(8 <= e) {
		f = e << 2
		g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = b
		goto a
	}
	m.StepsLeft = c - 1
	Fn10608(m, b)
	a = m.M
	c = m.StepsLeft
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto d
}
func Fn307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, e, f int32
	m.StepsLeft = a - 1
	d = Fn308(m, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = d + b
		f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
		*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(f)
		if f != 0 {
			b = b + 1
			continue
		}
		break
		break
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(c, uint32(l1))) = e
	} else {
	}
	m.StepsLeft = a
	return d
}
func Fn316(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, e, g int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	if l1 == 2 {
		d = 12716496
	} else {
		d = 12621632
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	*(*int32)(unsafe.Add(c, _consts[13])) = e
	m.StepsLeft = a - 1
	Fn4569(m, e, 154, b+12)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, f, l, n, o, p, e, q, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(j)
	d = c + 15
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	f = Fn4501(m, k, l0, l1)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		if d != 0 {
			n = 1
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
		} else {
		}
		o = *(*int32)(unsafe.Add(a, uint32(l)+20))
		e = o
	} else {
		if d != 0 {
			p = 0
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
		} else {
		}
		e = 0
	}
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.G0 = c + 16
	if e != 0 {
		g = e
	} else {
		g = q
	}
	if r != 0 {
		h = g
	} else {
		h = 0
	}
	m.StepsLeft = b
	return h
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h int32
	_ = e
	d = m.G0
	a = d - 32
	m.G0 = a
	m.StepsLeft = b - 1
	e = Fn4767(m, l2, a+28, a+24, 0)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	g = *(*int32)(unsafe.Add(c, uint32(a)+24))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = g
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8545393, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&512 == 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+l1<<2)))
	e = base.B2i32(f != 0)
d:
	return e
a:
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(b&128 == c) != 0 {
		e = 1
		goto d
	}
	goto b
c:
	return 0
}
func Fn370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, d int32
	var k, l int64
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f&33554431 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	i = Fn348(m, h, c+8, g, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if c&2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if d&64 != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e | 16
		} else {
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if f != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h | 16384
			}
		}
	}
	return
}
func Fn377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, n, o, p, w, x, g, h, y, q, i, r, d, e, z int32
	var s, A, B, t, j, u, k, v, C, l int32
	_ = w
	if l0 != l4 {
		l = l4
		goto a
	}
	c = l1
	f = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		l = l4
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n != 0 {
		goto f
	}
g:
	c = c + 4
	f = f - 1
	goto e
a:
	m.StepsLeft = a
	return l
h:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	l = C
	goto a
f:
	o = n + 88
	p = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if p == 0 {
		goto i
	}
	g = p
j:
	h = *(*int32)(unsafe.Add(b, uint32(o)+16))
	y = *(*int32)(unsafe.Add(b, uint32(o)+12))
	q = *(*int32)(unsafe.Add(b, uint32(h+(y|g)<<2)))
	if q == -1 {
		goto b
	}
	i = q + h
	r = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if r == l3 {
		k = i
		goto c
	}
	d = i
	e = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(z != g) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if s != A {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn10583(m, e+16, l3+16, s)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		k = d
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if t == -1 {
		goto b
	}
	j = t + h
	u = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if u != l3 {
		d = j
		e = u
		goto k
	}
	k = j
c:
	v = k
l:
	if v != 0 {
		goto h
	}
	goto g
i:
	m.StepsLeft = a - 1
	w = Fn4485(m, l3)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = x
	goto j
b:
	v = 0
	goto l
}
func Fn380(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[16]))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4562(m, d, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn528(m, 8451376, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn383(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	_ = i
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn366(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn4968(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn4551(m, f, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, d, e, f, p, q, k, l, g, r int32
	if l0&32 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = 36
	if n&h != h {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if o == 11 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4464(m, 128, 8448783, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	i = l2 + 16
	j = 8424016
	if i == j {
		goto f
	}
	c = i
	d = j
	e = 11
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto h
	}
	f = 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[17]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[17]))))
	if k == l {
		c = c + f
		d = d + f
		e = e - f
		goto g
	}
	g = k - l
b:
	if g == 0 {
		goto a
	}
	goto d
f:
	g = 0
	goto b
h:
	g = 0
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3&255 | l4<<8
	e = *(*int32)(unsafe.Add(c, _consts[18]))
	m.StepsLeft = a - 1
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3&1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = f
	m.StepsLeft = a - 1
	h = Fn403(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, e, g, h, i, j, k int32
	_ = j
	f = m.G0
	b = f - 32
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	d = 2
c:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	e = 1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3<<8 | e
	g = *(*int32)(unsafe.Add(c, _consts[18]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = h
	m.StepsLeft = a - 1
	j = Fn403(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
b:
	d = 3
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h, i, j int32
	_ = i
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(c, uint32(b))) = l2
	d = 1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3<<8 | d
	f = *(*int32)(unsafe.Add(c, _consts[18]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = g
	m.StepsLeft = a - 1
	i = Fn403(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn409(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, i, l, j, n, d, e, o, p, q, r, s, t, u, v, f int32
	var w, x, y, z, A, b, g, h int32
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	i = Fn4501(m, k, l0, l1)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	j = Fn410(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	if j != 0 {
		h = j
		goto d
	}
	if l1&-2 != 4 {
		h = 0
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto h
	}
	f = 0
	if d|32 != 102 {
		b = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if w|32 != 97 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if x|32 != 108 {
		b = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if y|32 != 115 {
		b = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z|32 != 101 {
		b = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	b = A
a:
	g = b
e:
	h = g
d:
	m.StepsLeft = c
	return h
f:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c
	return l
g:
	m.StepsLeft = c
	return 0
h:
	e = 0
	if d != 78 {
		goto i
	}
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 117 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 108 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	g = r
	goto e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s|32 != 114 {
		b = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if t|32 != 117 {
		b = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if u|32 != 101 {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	g = v
	goto e
i:
	if base.B2i32(d == 84)|base.B2i32(d == 116) != 0 {
		goto c
	}
	if d != 110 {
		b = e
		goto a
	}
	goto j
b:
	if d != 84 {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, B, C, j, k, D, u, l, v, h, i, E, w, F, G int32
	var x, n, y, o, p, H, c, I, z, J, A, e, f, K, L, N int32
	var O, P, Q, R, S, g, T, U, V, W, X, d, q, r int32
	_ = B
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto i
	}
	j = t
j:
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	D = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(D|j)<<2)))
	if u == -1 {
		goto d
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == l0 {
		o = l
		goto e
	}
	h = l
	i = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(E != j) != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != F {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn10583(m, i+16, l0+16, w)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		o = h
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto d
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != l0 {
		h = n
		i = y
		goto k
	}
	o = n
e:
	p = o
l:
	if p != 0 {
		goto m
	}
	c = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn410(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	if z != 0 {
		r = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A&-2 != 4 {
		r = 0
		goto g
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 4 {
		goto o
	}
	g = 0
	if e|32 != 102 {
		d = g
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if T|32 != 97 {
		d = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if U|32 != 108 {
		d = g
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if V|32 != 115 {
		d = g
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W|32 != 101 {
		d = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[20]))
	d = X
a:
	q = d
h:
	r = q
g:
	m.StepsLeft = b
	return r
i:
	m.StepsLeft = b - 1
	B = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = C
	goto j
d:
	p = 0
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b
	return H
n:
	m.StepsLeft = b
	return 0
o:
	f = 0
	if e != 78 {
		goto p
	}
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if K|32 != 117 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L|32 != 108 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N|32 != 108 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	q = O
	goto h
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if P|32 != 114 {
		d = f
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Q|32 != 117 {
		d = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if R|32 != 101 {
		d = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	q = S
	goto h
p:
	if base.B2i32(e == 84)|base.B2i32(e == 116) != 0 {
		goto c
	}
	if e != 110 {
		d = f
		goto a
	}
	goto q
b:
	if e != 84 {
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, e, j int32
	d = 0
	if l1 == d {
		goto a
	}
	c = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f <= c {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, g+h*c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = c + 1
	goto c
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto e
}
func Fn458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8619163, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn459(m, l1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn494(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, j, k, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	g = Fn709(m, f, 8627875, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	j = Fn4502(m, 12622680, i)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, c, i, j int32
	var k int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+280))
	if f != 0 {
		goto b
	}
	c = l1 + l2<<4
	m.StepsLeft = a - 1
	Fn4648(m, c+32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(l4)))
	j = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = k
	m.StepsLeft = a
	return
b:
	if l0 != 0 {
		goto c
	}
	e = d
d:
	m.StepsLeft = a - 1
	Fn784(m, e, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = l0
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e == c {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn244(m, e, 8469610, 18, l1+1)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn567(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn591(m, 147, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn591(m, 146, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn575(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e int32
	var f, g, h int64
	m.StepsLeft = b - 1
	c = Fn576(m, 32)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 67
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b
	return c
}
func Fn578(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f int32
	var g int64
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	c = Fn576(m, 24)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b
	return c
}
func Fn579(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a - 1
	c = Fn576(m, 24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 64
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if f&d != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a
	return c
}
func Fn596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, d, k, l, c, e, n, o, p, f int32
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if g == 3 {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if d == 4 {
		goto d
	}
	if d == 549 {
		goto e
	}
	c = 0
a:
	m.StepsLeft = a - 1
	e = Fn595(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c != 0 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a
	return f
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = Fn595(m, h, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = i
		m.StepsLeft = a
		return l0
	}
b:
	m.StepsLeft = a
	return 0
d:
	c = 1
	goto a
e:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	l = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	c = base.B2i32(l == 4)
	goto a
f:
	m.StepsLeft = a - 1
	o = Fn577(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = o
	goto g
}
func Fn658(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, d, f, a, g, h, i int32
	_ = h
	e = l0
	d = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(c, uint32(a)+9)) = uint16(d)
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(c, uint32(a)+11)) = uint8(d)
	g = *(*int32)(unsafe.Add(c, _consts[23]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = g
	m.StepsLeft = b - 1
	h = Fn415(m, 12622612, a+8)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn662(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var d, a, e, g, f, h int32
	d = l0
	a = l0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if e != 95 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l1))) = g - 1
	f = a
c:
	d = d + 1
	a = f
	goto a
d:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(h)
	m.StepsLeft = b
	return
b:
	if e == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(e)
	f = a + 1
	goto c
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, e, l, h, n, o, p, q, f, i, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != 1 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if l == 1 {
			f = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
			if n&252 != 204 {
				f = e
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[24]))
				p = *(*int32)(unsafe.Add(a, uint32(h)+16))
				q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
				f = q
			}
		}
		i = f
	} else {
		i = g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	m.StepsLeft = b - 1
	Fn680(m, l0, i, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, i, j, k, f, c int32
	d = 2
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if 6 < uint32(e) {
		c = d
		goto a
	}
	if e == 1 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	i = Fn4685(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto e
	}
	f = i
f:
	c = f
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	g = Fn692(m, 8509085, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	f = 2
	goto f
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[8]))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	i = Fn695(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn699(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i int32
	var j float64
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if e == 4 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[8]))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 0 <= h {
		goto a
	}
	m.StepsLeft = a
	return math.Float64frombits(uint64(0x7ff8000000000000))
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return base.F64_convert_i32_s(f)
a:
	m.StepsLeft = a - 1
	j = Fn698(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return j
	}
	m.StepsLeft = a
	return float64(0)
}
func Fn734(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h, i int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	f = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if f&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn4551(m, g, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	f = *(*int32)(unsafe.Add(c, uint32(l3)+4))
	if f&64 != 0 {
		goto b
	}
	d = 262
c:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	Fn739(m, l0, l1, l2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
b:
	d = 6
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&d != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4464(m, l2, 8605762, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn754(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if e&1 == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8391595, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&d == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4464(m, l2, 8605729, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l4
	f = *(*int32)(unsafe.Add(c, uint32(l4)+4))
	if f&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	Fn785(m, l0, l1, l2, l3, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i int32
	_ = d
	d = 12716212
	e = *(*int32)(unsafe.Add(b, _consts[25]))
	*(*int32)(unsafe.Add(b, _consts[25])) = l0
	if l3 != 0 {
		c = 3
	} else {
		c = 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, c, 0, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = e
	m.StepsLeft = a
	return h
}
func Fn803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn10426(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if f&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn821(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k int32
	var e, f, g, l, n, h, o, p, d int64
	_ = j
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		m.StepsLeft = b - 1
		j = Fn10427(m, 0, 1000, c+8)
		a = m.M
		b = m.StepsLeft
		e = *(*int64)(unsafe.Add(a, uint32(c)+8))
		f = 1000000000
		g = base.I64_div_u_s(e, f)
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		k = base.I32_div_u_s(base.I32_wrap_i64(e-g*f), int32(1000))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(k)
	} else {
	}
	m.G0 = c + 16
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = l + n
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = o + p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	if 1000000 <= d {
		*(*int64)(unsafe.Add(a, uint32(l0))) = h + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d - 1000000
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, a, c int32
	b = m.G0
	a = b + -64
	m.G0 = a
	c = 48
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = c
	base.MemoryFill(m, b+-48, int32(0), c)
	*(*int32)(unsafe.Add(d, _consts[26])) = 52
	m.G0 = a - -64
	return -1
}
func Fn834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, f, h, c, i, j, d int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == e {
		d = e
	} else {
		m.StepsLeft = b - 1
		f = Fn4501(m, g, 8554194, 27)
		a = m.M
		b = m.StepsLeft
		if f == 0 {
			d = e
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
			if h != 6 {
				d = e
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
				if i&64 != 0 {
					d = c
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
					d = c
				}
			}
		}
	}
	m.StepsLeft = b
	return d
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, g, c, h, i, z, A, j, B, C, D, E, F, G, am int32
	var H, I, k, d, l, n, J, K, o, L, N, O, P, Q, R, an int32
	var S, T, p, e, q, r, U, V, s, W, X, Y, Z, aa, ab, ao int32
	var ac, ad, t, f, u, v, ae, af, w, ag, ah, ai, aj, ak, al, ap int32
	if uint32(l1) < 7 {
		goto a
	}
	x = 8686403
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y == 0 {
		goto c
	}
	g = l0 + 1
	c = x
	h = 6
	i = y
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 0
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(h == z)|(base.B2i32(i != A)|base.B2i32(A == z)) != 0 {
		D = c
		E = i
		goto e
	}
	j = 1
	B = c + j
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C != 0 {
		g = g + j
		c = B
		h = h - j
		i = C
		goto d
	}
	D = B
	E = 0
e:
	F = D
	G = E
f:
	am = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G-am == 0 {
		goto g
	}
h:
	if uint32(l1) < 9 {
		goto a
	}
	S = 8686442
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if T == 0 {
		goto i
	}
	p = l0 + 1
	e = S
	q = 8
	r = T
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 0
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(q == U)|(base.B2i32(r != V)|base.B2i32(V == U)) != 0 {
		Y = e
		Z = r
		goto k
	}
	s = 1
	W = e + s
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		p = p + s
		e = W
		q = q - s
		r = X
		goto j
	}
	Y = W
	Z = 0
k:
	aa = Y
	ab = Z
l:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ab-ao != 0 {
		goto a
	}
	ac = 8686442
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ad == 0 {
		goto m
	}
	t = l2 + 1
	f = ac
	u = 8
	v = ad
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0
	af = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(u == ae)|(base.B2i32(v != af)|base.B2i32(af == ae)) != 0 {
		ai = f
		aj = v
		goto o
	}
	w = 1
	ag = f + w
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ah != 0 {
		t = t + w
		f = ag
		u = u - w
		v = ah
		goto n
	}
	ai = ag
	aj = 0
o:
	ak = ai
	al = aj
p:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if al-ap != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 1
c:
	F = x
	G = 0
	goto f
g:
	H = 8686403
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if I == 0 {
		goto q
	}
	k = l2 + 1
	d = H
	l = 6
	n = I
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 0
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(l == J)|(base.B2i32(n != K)|base.B2i32(K == J)) != 0 {
		O = d
		P = n
		goto s
	}
	o = 1
	L = d + o
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N != 0 {
		k = k + o
		d = L
		l = l - o
		n = N
		goto r
	}
	O = L
	P = 0
s:
	Q = O
	R = P
t:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if R-an != 0 {
		goto b
	}
	goto h
q:
	Q = H
	R = 0
	goto t
i:
	aa = S
	ab = 0
	goto l
m:
	ak = ac
	al = 0
	goto p
}
func Fn871(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	_ = g
	d = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if d == 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	g = Fn4537(m, 12716056, l0, 12726032)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[28]))
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	e = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, _consts[27])) = 775
		*(*int32)(unsafe.Add(b, _consts[28])) = e
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, e, i, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	d = Fn879(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if uint32(l1) <= uint32(d) {
		e = l1 - 1
		i = 0
		*(*uint8)(unsafe.Add(c, uint32(l0+e))) = uint8(i)
		f = e
	} else {
		f = d
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var g, b, h, c, d, e, f int32
	m.StepsLeft = a - 1
	g = Fn10596(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b = Fn10584(m, l1, 92, g+1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn10596(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn10584(m, l1, 47, h+1)
	a = m.StepsLeft
	d = 0
	if base.B2i32(b == 0)|base.B2i32(c == d) == d {
		if uint32(c) < uint32(b) {
			e = b
		} else {
			e = c
		}
		m.StepsLeft = a
		return e + 1
	}
	if b != 0 {
		m.StepsLeft = a
		return b + 1
	}
	if c != 0 {
		f = c + 1
	} else {
		f = l1
	}
	m.StepsLeft = a
	return f
}
func Fn890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, p, e, q, j, r, k, c, d, l, z, A, s, t, u int32
	var f, g, B, C, D, E, v, w, n, x, y, o int32
	h = 0
	if l1 == h {
		o = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0+24))) = i
	if i != 0 {
		goto d
	}
	p = 0
e:
	e = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		o = h
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	j = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if r == j {
		f = l1
		g = j
		goto b
	}
	k = q + 1
	c = l1
	d = r
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 0 {
		goto h
	}
	if d == l {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn10497(m, l)
	b = m.M
	a = m.StepsLeft
	if z == A {
		goto c
	}
	f = c
	g = d
b:
	m.StepsLeft = a - 1
	B = Fn10497(m, g)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	D = Fn10497(m, C)
	b = m.M
	a = m.StepsLeft
	if B-D == 0 {
		goto i
	}
	v = l0 + 24
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(v))) = n
	if n != 0 {
		goto k
	}
	x = 0
l:
	y = x
m:
	e = y
	goto f
a:
	m.StepsLeft = a
	return o
d:
	p = i + 8
	goto e
n:
	f = t
	g = j
	goto b
h:
	f = c
	g = d
	goto b
c:
	s = 1
	t = c + s
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if u != 0 {
		k = k + s
		c = t
		d = u
		goto g
	}
	goto n
i:
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	o = E
	goto a
j:
	y = 0
	goto m
k:
	x = n + 8
	goto l
}
func Fn893(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, D, p, q, E, r, e, f, s, t, u, g, d, c, l int32
	var F, v, w, x, y, G, n, H, z, h, A, o, I, B, C, J int32
	var K, L, N, i, O, P, Q int32
	_, _ = I, O
	j = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j + 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0+j))))
	if D == 32 {
		j = k
		goto b
	}
	if k == 1 {
		goto a
	}
	p = 1
	q = l0 + k - p
	m.StepsLeft = a - 1
	E = Fn10596(m, q)
	b = m.M
	a = m.StepsLeft
	r = E + p
	if r == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, q, r)
a:
	e = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(f == 32)|base.B2i32(f == 46) == 0 {
		goto d
	}
	K = 95
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(K)
e:
	e = e + 1
	goto c
f:
	m.StepsLeft = a - 1
	L = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 1
	m.StepsLeft = a - 1
	O = Fn4543(m, 12725876, l0, L, i)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	m.G0 = i + 16
	Q = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a
	return base.B2i32(Q == 0)
d:
	if f != 91 {
		goto h
	}
	s = 0
i:
	if s != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn10587(m, l0, 91)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto j
	}
k:
	goto f
h:
	s = f
	goto i
j:
	u = t + 1
	g = u
	d = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		J = 0
		*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(J)
		goto k
	}
	c = g
	l = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	v = F - 9
	w = 0
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == w) == w {
		goto n
	}
	m.StepsLeft = a - 1
	y = Fn10587(m, c, 93)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	G = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	n = G + c
p:
	if c != d {
		goto q
	}
	h = n
r:
	A = h + 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	I = base.B2i32(o == 91)
	if o == 91 {
		goto s
	}
	B = 0
t:
	if o == 91 {
		goto u
	}
	C = h
v:
	g = B
	d = C
	goto l
n:
	x = 1
	c = c + x
	l = l + x
	goto m
o:
	n = y + 1
	goto p
q:
	m.StepsLeft = a - 1
	H = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	z = H + 1
	if z != 0 {
		goto w
	}
x:
	h = n + d - l
	goto r
w:
	base.MemoryCopy(m, d, c, z)
	goto x
s:
	B = A
	goto t
u:
	C = A
	goto v
g:
	m.StepsLeft = a
	return 0
}
func Fn914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	e = Fn3126(m, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(h)+64)))
	j = g&65527 | i&8
	*(*uint16)(unsafe.Add(b, uint32(l0)+64)) = uint16(j)
	m.StepsLeft = a
	return e
}
func Fn924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, i, f, j, g, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a - 1
	Fn4647(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if g != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
c:
	if l1 != 0 {
		goto f
	}
	e = 7
g:
	m.StepsLeft = a - 1
	h = Fn3119(m, d, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = h
	goto d
f:
	e = 3
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		e = -1
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
		m.StepsLeft = b
		return e
	}
	m.StepsLeft = b - 1
	f = Fn3139(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+64)))
	n = j&65527 | l&8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(n)
	m.StepsLeft = b
	return f
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, j, e, k, l, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 == 11 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn3129(m, e, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = k
d:
	m.StepsLeft = a
	return f
a:
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if g == d {
		f = d
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn4571(m, h, i, 303)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -2
}
func Fn933(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, f, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn960(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	f := m.M
	var c, a, d, e int64
	var b int32
	if l0&3 == 0 {
		goto b
	}
a:
	b = 9192576
c:
	e = int64(*(*int32)(unsafe.Add(f, uint32(b+base.I32_wrap_i64(l1)<<2))))
	return l2 + e - 1
b:
	c = base.I64_rem_s(l0, int64(400))
	a = 0
	d = base.I64_rem_s(l0, int64(100))
	if base.B2i32(c == a)|base.B2i32(d != a) != 0 {
		b = 9192512
		goto c
	}
	goto a
	goto a
}
func Fn974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if b == c {
		goto a
	}
	if b < c {
		goto b
	}
	g = 1
c:
	h = g
d:
	return h
a:
	d = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if d == e {
		h = 0
		goto d
	}
	if d < e {
		goto e
	}
	f = 1
f:
	return f
e:
	f = -1
	goto f
b:
	g = -1
	goto c
}
func Fn983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c int64
	var d, e int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if uint64(b-2147483648) <= 18446744069414584319 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	c = b
c:
	e = base.I32_wrap_i64(c)
d:
	return e
a:
	d = 0
	if l1 == d {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = f
	goto c
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.M
	var a, b, c, d float64
	a = base.F64_div(base.F64_convert_i32_s(l1), float64(60))
	b = base.F64_div(base.F64_convert_i32_s(l2), float64(3600))
	c = base.F64_div(base.F64_convert_i32_s(l3), float64(3.6e+09))
	if 0 <= l0 {
		d = base.F64_add(base.F64_add(base.F64_add(a, base.F64_convert_i32_u(l0)), b), c)
	} else {
		d = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(l0), a), b), c)
	}
	*(*float64)(unsafe.Add(e, uint32(l4))) = d
	return
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, i, j, d, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&(c-1) == 0 {
		goto a
	}
	d = c
	h = e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + 1
	m.StepsLeft = a
	return h + d<<4
a:
	if c != 0 {
		goto c
	}
	f = 16
d:
	m.StepsLeft = a - 1
	g = Fn4979(m, e, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = j
	h = g
	goto b
c:
	f = c << 5
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn994(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if 9223372035 < uint64(l1) {
		return 10
	}
	if 999999999 < uint32(l2) {
		return 11
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	c = (base.B2i32(l2 != b) | base.B2i32(l1 != 0)) & l3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(c)
	return b
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, k, d int32
	var l, n, e int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = g + h
	i = base.B2i32(999999999 < uint32(b))
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = base.I64_extend_i32_u(i) + (l + n)
	if 999999999 < uint32(b) {
		c = b - 1000000000
	} else {
		c = b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 9223372035 < uint64(e) {
		d = 10
	} else {
		if 999999999 < uint32(c) {
			d = 11
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int64)(unsafe.Add(a, uint32(l0))) = e
			f = 0
			k = (base.B2i32(c != f) | base.B2i32(e != 0)) & j
			*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(k)
			d = f
		}
	}
	return d
}
func Fn996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d int64
	var e, f, a int32
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	d = *(*int64)(unsafe.Add(b, uint32(l1)))
	if uint64(c) < uint64(d) {
		a = -1
	} else {
		if uint64(d) < uint64(c) {
			a = 1
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			if uint32(e) < uint32(f) {
				a = -1
			} else {
				a = base.B2i32(uint32(f) < uint32(e))
			}
		}
	}
	return a
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, c, i, f, j, d int32
	var k, l, e int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = g - h
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	e = base.I64_extend_i32_s(b>>31) + (k - l)
	if b < 0 {
		c = b + 1000000000
	} else {
		c = b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 9223372035 < uint64(e) {
		d = 10
	} else {
		if 999999999 < uint32(c) {
			d = 11
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int64)(unsafe.Add(a, uint32(l0))) = e
			f = 0
			j = (base.B2i32(c != f) | base.B2i32(e != 0)) & i
			*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
			d = f
		}
	}
	return d
}
func Fn999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, p, g, h, b, i, j, c, d int32
	var k, l, n, o int64
	e = 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if p == e {
		goto d
	}
	if f&1 != 0 {
		d = e
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(n) < uint64(o) {
		c = -1
		goto a
	}
	if uint64(o) < uint64(n) {
		c = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(j) {
		c = -1
		goto a
	}
	c = base.B2i32(uint32(j) < uint32(i))
a:
	d = c
c:
	return d
d:
	if f&1 == 0 {
		d = -1
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(k) < uint64(l) {
		b = -1
		goto b
	}
	if uint64(l) < uint64(k) {
		b = 1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) < uint32(h) {
		b = -1
		goto b
	}
	b = base.B2i32(uint32(h) < uint32(g))
b:
	return b
}
func Fn1021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, o, p, g, q, r, s, t, h, c, d, i, j, u int32
	var v, w, e, k int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 8 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if p == r {
		goto c
	}
a:
	m.StepsLeft = b - 1
	s = Fn4434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return s
c:
	h = 16
	c = f - h
	d = g - h
	i = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u == i {
		goto e
	}
	if j&1 != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn996(m, c, d)
	a = m.M
	b = m.StepsLeft
	e = w
b:
	k = e
f:
	m.StepsLeft = b
	return k
d:
	m.StepsLeft = b
	return 0
e:
	if j&1 == 0 {
		e = -1
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn996(m, d, c)
	a = m.M
	b = m.StepsLeft
	k = v
	goto f
}
func Fn1022(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, e, f, g, j int32
	var k, l int64
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d)+252))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 16
	f = c - e
	g = l0 - e
	k = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = k
	l = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(f))) = l
	m.StepsLeft = a - 1
	Fn4364(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1023(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, d, e, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z, N int32
	var A, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	h = c + 16
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = i
	e = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn1036(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, f, g, i, j int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		e = d - 32
		if int32(1)<<(uint(e)%32)&57345 != 0 {
			f = base.B2i32(uint32(e) <= 15)
		} else {
			f = 0
		}
		if f|base.B2i32(d == 9) != 0 {
			g = c + 1
			*(*int32)(unsafe.Add(b, uint32(l0))) = g
			c = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	i = Fn1046(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn1050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var a, d, e, g, c int32
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 15
	if a == 0 {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if e == 0 {
		c = d
		goto a
	}
	if l0&255 != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(f, uint32(a+4)))
	c = g
a:
	m.StepsLeft = b
	return c
c:
	a = a + 8
	goto b
}
func Fn1062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, C, n, o, i, j, p, q, D, E, r, e, s, f, t int32
	var d, F, u, v, k, l, w, x, G, H, y, g, z, h, A, I int32
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[30]))
	if l1 == c {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto d
	}
	r = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(e == c)
	if e == c {
		f = s
		goto b
	}
	if e != 0 {
		r = e
		goto e
	}
	f = s
b:
	t = f
f:
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[31]))
	if l1 == d {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if F&1 != 0 {
		goto g
	}
	y = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(g == d)
	if g == d {
		h = z
		goto c
	}
	if g != 0 {
		y = g
		goto h
	}
	h = z
c:
	A = h
i:
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8448728, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if n == 0 {
		goto k
	}
	o = n + 1
	i = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = o - 1
	p = 0
	q = base.B2i32(j != p)
	if j == p {
		f = q
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		o = j
		i = i + 4
		goto l
	}
	f = q
	goto b
k:
	t = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if u == 0 {
		goto m
	}
	v = u + 1
	k = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = v - 1
	w = 0
	x = base.B2i32(l != w)
	if l == w {
		h = x
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	H = *(*int32)(unsafe.Add(b, uint32(G+k)))
	if H != d {
		v = l
		k = k + 4
		goto n
	}
	h = x
	goto c
m:
	A = 0
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn1063(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, g, C, h, D, l, n, o, p, E, q, F, G, r, i int32
	var H, c, d, s, I, j, t, u, J, v, K, w, x, e, f, y int32
	var k, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	g = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	h = g + 8
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = g + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	e = i
	f = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	k = 16
	z = y - k
	if z != 0 {
		e = e + k
		f = f + k
		y = z
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = K
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	goto i
}
func Fn1069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, n, o, p, q, F, r, G, H, s, i int32
	var I, c, d, t, J, j, u, v, K, w, L, x, y, f, g, z int32
	var k, A int32
	var l, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4+72)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	h = e + 24
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 56
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != i+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn1075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn1079(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, e, j, f, k, d, l, g int32
	m.StepsLeft = a - 1
	c = Fn4385(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if i == 1 {
		goto b
	}
	g = c
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if 2 <= uint32(e) {
		goto d
	}
	d = c
e:
	m.StepsLeft = a - 1
	Fn1211(m, l0-16, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = d
	goto c
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	f = Fn4533(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = f
	d = f
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = e - 1
	goto g
}
func Fn1082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if c != 8 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if d != 8 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)+96))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+96))
	if g == j {
		goto b
	}
a:
	m.StepsLeft = a - 1
	k = Fn4434(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8434614, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 1
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1084(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, i, E, n, o, p, q, F, r, G, H, s, j int32
	var I, d, e, t, J, k, u, v, K, w, L, x, y, f, g, z int32
	var l, A int32
	var h, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	i = c + 32
	m.StepsLeft = b - 1
	Fn4356(m, i, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 64
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = j
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	l = 16
	A = z - l
	if A != 0 {
		f = f + l
		g = g + l
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	d = j
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+t)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = L
	x = 16
	y = d + x
	if y != j+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	goto i
}
func Fn1087(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-32)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0-24)))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0-20)))
	if e != 0 {
		goto g
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	m.StepsLeft = a - 1
	Fn977(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn973(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn973(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn973(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, k, l, n, g, o, c, p, f, q, r, s int32
	var t int32
	var u int64
	d = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch i - 3 {
	case 0:
		goto d
	default:
		c = d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 8:
		goto h
	case 13:
		goto i
	case 15:
		goto j
	}
a:
	f = c
c:
	if f != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4418(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto l
	}
m:
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	f = 1
	goto c
j:
	m.StepsLeft = a - 1
	p = Fn10583(m, l1+16, 8540985, 18)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(p == 0)
	goto c
i:
	g = 16
	m.StepsLeft = a - 1
	o = Fn10583(m, l1+g, 8541004, g)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(o == 0)
	goto a
h:
	m.StepsLeft = a - 1
	n = Fn10583(m, l1+16, 8451868, 11)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	c = d
	goto a
g:
	u = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if u == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
d:
	m.StepsLeft = a - 1
	l = Fn10583(m, l1+16, 8574407, 3)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	k = Fn10583(m, l1+16, 8414415, 7)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	j = Fn10583(m, l1+16, 8409814, 5)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		c = d
		goto a
	}
	goto b
k:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(e))) = r
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8621174, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto m
	}
l:
	m.StepsLeft = a
	return
}
func Fn1100(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, _consts[32]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[33]))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	Fn4975(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, _consts[32])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn982(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = 0
	goto e
}
func Fn1101(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, o, e, c, p, i, q, r, s, t, f, j, k, l int32
	var n, u, v, w int32
	g = *(*int32)(unsafe.Add(a, _consts[34]))
	if g != 0 {
		goto e
	}
	h = 9192484
f:
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	if e == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		f = e
		goto b
	}
a:
	f = 8646866
b:
	j = f
j:
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	if k != 0 {
		goto k
	}
	l = 9192484
l:
	m.StepsLeft = b - 1
	n = Fn1102(m, j, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if n == 0 {
		goto m
	}
d:
	m.StepsLeft = b
	return n
e:
	h = g
	goto f
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		f = d
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	c = Fn4501(m, 12628508, 8550043, 14)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn941(m, i+16, h)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s + 16
	goto j
k:
	l = k
	goto l
c:
	m.StepsLeft = b
	return 0
m:
	v = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn4470(m, v, 8501589, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, k, l, n, o, d, e, f, p, q, r, s, t, u int32
	var g, h, i, j int64
	m.StepsLeft = a - 1
	b = Fn972(m)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn951(m, l2, b, b+8, b+16)
	c = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(c, uint32(b)+176)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = d
	g = 86400
	h = base.I64_rem_s(l2, g)
	i = h>>63&g + h
	e = base.I32_wrap_i64(i)
	f = 60
	p = base.I32_rem_u_s(e, f)
	*(*int64)(unsafe.Add(c, uint32(b)+40)) = base.I64_extend_i32_u(p)
	q = base.I32_div_u_s(e, int32(3600))
	j = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(c, uint32(b)+24)) = j
	r = base.I32_div_s(base.I32_wrap_i64(j*4294963696+i), f)
	*(*int64)(unsafe.Add(c, uint32(b)+32)) = base.I64_extend_i32_s(r)
b:
	m.StepsLeft = a - 1
	s = Fn1104(m, l0, l1, b, l3)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn973(m, b)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return s
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	l = Fn1101(m)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(c, uint32(b)+64)) = l
	m.StepsLeft = a - 1
	Fn954(m, b, l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1125(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, _consts[33]))
	if d != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn982(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[33])) = 0
		goto c
	}
f:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f == 0 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(b, _consts[33])) = c
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn982(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1142(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 8
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1143(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1144(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1133(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1152(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[33]))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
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
c:
	m.StepsLeft = a - 1
	f = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	h = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a - 1
	Fn1153(m, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = d - 8
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(l1)
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(l2)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_s(l3)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn970(m, j, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1133(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = d - 8
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn954(m, e, base.I64_extend_i32_s(l1))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn970(m, i, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(k)+48)) = 0
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn1133(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1190(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h int32
	var i int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-8)))
	if d == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(d)+48))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(i)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1133(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, e, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d - 24
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn1196(m, c+12, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425527, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn1198(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 24
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1199(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1144(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1133(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1199(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	_, _ = f, i
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	f = Fn4544(m, l1, 8545224, 13, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1200(m, l0, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn4544(m, l1, 8550065, 8, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c-8))))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1211(m, c-16, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1144(m, d, c)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1133(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1225(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn670(m)
		b = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-12)))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c-6))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c-7))))
	e = (h + i) & 3
	if d != e {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = d - e
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1238(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 32
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1239(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1144(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1133(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1241(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	_ = e
	if l0 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	e = Fn718(m, l1, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn978(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 1
		*(*uint8)(unsafe.Add(b, uint32(c-8))) = uint8(i)
		*(*int32)(unsafe.Add(b, uint32(c-16))) = g
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1245(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, c, i, j, e, k, l, n, f, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = l0 + 16
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1237(m, c-32, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1243(m, d, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8425787, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1287(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 != 0 {
		b = 816
	} else {
		b = 952
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	} else {
	}
	if l0 != 0 {
		d = 824
	} else {
		d = 960
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	} else {
	}
	return
}
func Fn1293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, f, g, h, e, i, j, l, n, o int32
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if 32 <= uint32(k) {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn10345(m, 8490734, 8192, 8585163, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	n = Fn1294(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	c = l1 + 16
	d = 8664413
	f = 32
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g == h {
		goto f
	}
	j = g - h
g:
	if j == 0 {
		goto d
	}
	goto c
f:
	e = 1
	i = f - e
	if i != 0 {
		c = c + e
		d = d + e
		f = i
		goto e
	}
	j = 0
	goto g
a:
	m.StepsLeft = a
	return 0
}
func Fn1307(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = 0
	e = *(*int32)(unsafe.Add(b, _consts[40]))
	f = *(*int32)(unsafe.Add(b, _consts[41]))
	d = base.B2i32(l0 != c) & base.B2i32(e != c) & base.B2i32(f != c)
	if d != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	Fn1302(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 1, 8439260, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1310(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if e&1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if g&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1317(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, e, h, i, j, k, f int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn1319(m, 9382048, 22, 503, d, 112)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	m.StepsLeft = a - 1
	i = Fn1320(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	f = d
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn1304(m, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn1322(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	var f int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b & c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e&c | b&1
	return
}
func Fn1334(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[40]))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1312(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 8, 8519795, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	c = 2
	goto e
}
func Fn1335(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[40]))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1315(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 8, 8539711, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	c = 2
	goto e
}
func Fn1346(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j int32
	_ = h
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 1
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8607212, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		h = 12623552
		i = *(*int32)(unsafe.Add(c, _consts[42]))
		j = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, _consts[42])) = i&-2 | base.B2i32(j != 0)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn1350(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, e, j, k int32
	c = *(*int32)(unsafe.Add(b, _consts[43]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[44]))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, d, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[44])) = e
	j = *(*int32)(unsafe.Add(b, _consts[29]))
	if j == e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5007(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	var h int64
	_ = f
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = 12623968
		h = *(*int64)(unsafe.Add(b, _consts[46]))
		*(*int64)(unsafe.Add(b, _consts[46])) = h + base.I64_extend_i32_u(c)
	} else {
	}
	if uint32(c) < uint32(l1) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[47])) = uint8(g)
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn1357(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	e = *(*int32)(unsafe.Add(b, _consts[48]))
	if e != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, _consts[49]))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn1358(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*(*uint16)(unsafe.Add(b, _consts[50])) = uint16(d)
	*(*int64)(unsafe.Add(b, _consts[51])) = 0
	*(*uint8)(unsafe.Add(b, _consts[52])) = uint8(d)
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn881(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[49])) = 0
	goto e
}
func Fn1359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn1360(m, l3^1, b+4)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1369(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, e, f, j, g int32
	c = *(*int32)(unsafe.Add(b, _consts[53]))
	if c != 0 {
		m.StepsLeft = a - 1
		h = m.T0[c].(func(*base.Module) int32)(m)
		b = m.M
		a = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return h
	}
	d = *(*int32)(unsafe.Add(b, _consts[54]))
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	e = 12623984
	f = 0
	m.StepsLeft = a - 1
	j = Fn10672(m, d, e, f)
	b = m.M
	a = m.StepsLeft
	if j != -1 {
		g = e
	} else {
		g = f
	}
	m.StepsLeft = a
	return g
}
func Fn1380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != b {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c != 0 {
			d = c
		} else {
			d = l0
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l0
	} else {
	}
	return
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = l2
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4958(m)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
c:
	base.MemoryFill(m, b, int32(0), int32(64))
	*(*int32)(unsafe.Add(c, uint32(b)+36)) = l4
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	*(*uint8)(unsafe.Add(c, uint32(b)+40)) = uint8(d)
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	e = Fn4928(m, 64)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn1385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l0
	return
}
func Fn1387(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, d, j int32
	m.StepsLeft = b - 1
	e = Fn1386(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	if e != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		if l1 == g {
			c = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			d = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
			*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
			d = i
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j - 1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1392(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	m.StepsLeft = a - 1
	e = Fn4444(m, b+12, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn1306(m, g, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1399(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_, _, _ = e, g, i
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[55]))
	if l0 != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn1306(m, 8761975, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn1306(m, 8747376, 19)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn1306(m, 8747356, 19)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1405(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, e, j int32
	_ = h
	d = 0
	m.StepsLeft = a - 1
	c = Fn1275(m, l0, l1, d, 3, 8666563, 1, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn1306(m, c+16, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	if e&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1414(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 1024 {
			e = c << 2
			f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[56])))
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if d != 0 {
					g = *(*int32)(unsafe.Add(b, uint32(d)+12))
					m.StepsLeft = a - 1
					Fn10608(m, d)
					b = m.M
					a = m.StepsLeft
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[56]))) = 0
			c = c + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, _consts[57])) = 0
	m.StepsLeft = a
	return
}
func Fn1431(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	m.StepsLeft = a - 1
	Fn419(m, 12628468)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[58]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1438(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if f != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn1445(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	switch l0 - 4 {
	case 0, 1, 2, 3, 4, 5, 6, 8, 11, 12, 13, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54:
		goto a
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn1438(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, l, n, d, g, o, p, h, i, q, r, c, j, k, s int32
	if l1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e == 4 {
		goto d
	}
	d = e
e:
	if d == 3 {
		goto f
	}
	h = d
g:
	if h == 2 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	r = Fn10572(m, l1+16)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(r != 0)
b:
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(c)
	j = 0
	if base.B2i32(l5 == 2)|base.B2i32(l5 == 8)|(base.B2i32(c == j)|base.B2i32(l5 == 64)) == j {
		goto j
	}
k:
	m.StepsLeft = a
	return 0
c:
	c = 0
	goto b
a:
	c = 1
	goto b
d:
	f = 4
	m.StepsLeft = a - 1
	l = Fn4695(m, l1+16, f, 8535465, f)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = n
	goto e
f:
	g = 3
	m.StepsLeft = a - 1
	o = Fn4695(m, l1+16, g, 8446402, g)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = p
	goto g
h:
	i = 2
	m.StepsLeft = a - 1
	q = Fn4695(m, l1+16, i, 8495766, i)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto a
	}
	goto i
j:
	k = 0
	m.StepsLeft = a - 1
	Fn10345(m, k, 8192, 8585382, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto k
	}
	m.StepsLeft = a
	return 0
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, b, e, g, h, i, j int32
	_ = i
	f = m.G0
	d = 128
	b = f - d
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn1512(m, l0, l1, b, d)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if base.B2i32(l2 == 0)|base.B2i32(e != -1) == 0 {
		goto c
	}
b:
	m.G0 = b + 128
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(c, _consts[59]))
	m.StepsLeft = a - 1
	i = Fn506(m, h, b, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1521(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, l, n, o, p, g, d, e, h, i int32
	var q int64
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	k = 12628684
	m.StepsLeft = a - 1
	l = Fn1513(m, c+12, 4, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn1702(m, 12628654)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = base.I32_wrap_i64(q)
c:
	*(*int32)(unsafe.Add(b, _consts[60])) = g
	d = 1
	e = 12628696
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 624 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[61])) = 624
	m.StepsLeft = a - 1
	Fn1516(m, k)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = o
	goto c
e:
	h = 4
	i = *(*int32)(unsafe.Add(b, uint32(e-h)))
	*(*int32)(unsafe.Add(b, uint32(e))) = d + (int32(uint32(i)>>30)^i)*1812433253
	d = d + 1
	e = e + h
	goto d
}
func Fn1539(m *base.Module, l0 int32) int64 {
	d := m.M
	var e, a, b, c int64
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = e - 7046029254386353131
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	b = (int64(uint64(a)>>30) ^ a) * -4658895280553007687
	c = (int64(uint64(b)>>27) ^ b) * -7723592293110705685
	return int64(uint64(c)>>31) ^ c
}
func Fn1541(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, f, d, b, g, e int64
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = c ^ f
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ b
	g = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	e = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(e, int64(45))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d ^ b<<17
	*(*int64)(unsafe.Add(a, uint32(l0))) = c ^ e
	return base.I64_rotl(b*5, int64(7)) * 9
}
func Fn1554(m *base.Module, l0 float64, l1 float64, l2 float64) int64 {
	var b, c, a, d, e float64
	b = base.F64_div(l1, l2)
	c = base.F64_div(l0, l2)
	a = base.F64_sub(b, c)
	d = base.F64_ceil(a)
	if base.F64_le(base.F64_abs(l0), base.F64_abs(l1)) != 0 {
		e = base.F64_sub(base.F64_div(base.F64_neg(l0), l2), base.F64_sub(a, b))
	} else {
		e = base.F64_sub(b, base.F64_add(c, a))
	}
	return base.I64_trunc_sat_f64_u(d) + base.I64_extend_i32_u(base.F64_eq(a, d)&base.F64_gt(e, float64(0)))
}
func Fn1581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, h, p, f, q, i, j, k, r, g, l, s int32
	var t, u, v int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o != 7 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1579(m, t, u, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == d {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == 1 {
		k = h
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn3189(m, e)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 1 {
	case 0:
		k = f
		goto c
	case 1:
		goto f
	default:
		g = d
	}
b:
	l = g
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4472(m, 8499523, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = r + 16
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto h
	}
	j = 8496529
i:
	l = j
	goto g
h:
	j = i + 16
	goto i
a:
	m.StepsLeft = b
	return
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, k, D, l, n, o, p, E, q, F, G, r, h int32
	var H, d, e, s, I, i, t, u, J, v, K, w, x, f, g, y int32
	var j, z, L, N int32
	var O, P int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4356(m, k, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = h
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	j = 16
	z = y - j
	if z != 0 {
		f = f + j
		g = g + j
		y = z
		goto f
	}
b:
	m.StepsLeft = b - 1
	L = Fn1693(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = h
	e = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+s)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = K
	w = 16
	x = d + w
	if x != h+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto i
}
func Fn1918(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	_ = e
	d = *(*int32)(unsafe.Add(b, _consts[62]))
	if d == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn4563(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
b:
	e = 12711964
	f = *(*int32)(unsafe.Add(b, _consts[63]))
	c = f - 1
	*(*int32)(unsafe.Add(b, _consts[63])) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[64])) = 0
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, d int32
	switch l5 - 1 {
	case 0:
		d = 0
		goto a
	default:
	case 3:
		goto b
	}
	d = -1
a:
	m.StepsLeft = a
	return d
b:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	g = Fn1419(m, l1+16, 12631780)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	c = -1
g:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn1926(m, 12631764, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
f:
	c = 0
	goto g
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, h, i, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = e
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		g = -1
		goto c
	}
a:
	g = 0
c:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn1945(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a - 1
	c = Fn4501(m, l0, 8518522, 11)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn4660(m, c, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	d = i
e:
	e = 0
	if e < d {
		goto f
	}
	f = e
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	goto b
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h
	goto e
d:
	m.StepsLeft = a
	return
f:
	f = d
	goto g
}
func Fn1961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, n, j, c, d, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	h = l2
	l = 8591090
	i = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == i {
		e = l
		f = i
		goto a
	}
	j = l0 + 1
	c = l
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto e
	}
	if d == k {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn10497(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn10497(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn4986(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = z
h:
	*(*int64)(unsafe.Add(b, uint32(g))) = -4294967296
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(h)
	m.StepsLeft = a - 1
	B = Fn1382(m, 9387896, g, h, 1, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	r = B
i:
	m.StepsLeft = a
	return r
j:
	e = p
	f = i
	goto a
e:
	e = c
	f = d
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		j = j + o
		c = p
		d = q
		goto d
	}
	goto j
f:
	r = 0
	goto i
g:
	m.StepsLeft = a - 1
	x = Fn5008(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = x
		goto h
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, n, j, c, d, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	h = l2
	l = 8513969
	i = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == i {
		e = l
		f = i
		goto a
	}
	j = l0 + 1
	c = l
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto e
	}
	if d == k {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn10497(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn10497(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn4986(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = z
h:
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(g))) = 0
	m.StepsLeft = a - 1
	B = Fn1382(m, 9387916, g, h, 1, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	r = B
i:
	m.StepsLeft = a
	return r
j:
	e = p
	f = i
	goto a
e:
	e = c
	f = d
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		j = j + o
		c = p
		d = q
		goto d
	}
	goto j
f:
	r = 0
	goto i
g:
	m.StepsLeft = a - 1
	x = Fn5008(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = x
		goto h
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1966(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 28
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8510180, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn1984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, e, n, f, o, g, h, c, p, q, d, i, r, s int32
	var t, u int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if j&4 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = f + (o|l1)<<2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == -1 {
		goto a
	}
	c = h + f
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l1 == p {
		goto f
	}
g:
	g = c + 12
	goto e
h:
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if r == 1 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
k:
	m.StepsLeft = a - 1
	t = Fn4562(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	m.StepsLeft = a
	return base.B2i32(t == 0)
b:
	goto h
a:
	d = 0
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(k) <= uint32(l1) {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = l + l1<<4
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if n != 0 {
		d = e
		goto b
	}
	goto a
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if q == 0 {
		d = c
		goto b
	}
	goto g
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn10608(m, i)
	b = m.M
	a = m.StepsLeft
	goto k
c:
	m.StepsLeft = a
	return 0
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, c int32
	if l2&64 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 11
		m.StepsLeft = a
		return -1
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	d = Fn4575(m, f, l1)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		c = 0
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		c = g
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 5
		m.StepsLeft = a
		return -1
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	m.StepsLeft = a
	return 0
}
func Fn1993(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c int32
	d = 0
	if l0 == -1 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if e == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[67]))
	if f == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	if g != l0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 0
}
func Fn1995(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto d
	}
a:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if f&2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn10608(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2014(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn670(m)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(f-56)))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + 8
	m.StepsLeft = a
	return
}
func Fn2034(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, C, h, D, l, n, o, p, E, q, F, G, r, i int32
	var H, c, d, s, I, j, t, u, J, v, K, w, x, f, g, y int32
	var k, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 11760596
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = K
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	goto i
}
func Fn2038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, d, e, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z, N int32
	var A, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	h = c + 16
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = i
	e = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn2041(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, i, j, k, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn2030(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	f = -1
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn903(m, d, 536870917, b+12, 1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if i != 0 {
		goto d
	}
	e = k
e:
	f = e
	goto c
d:
	e = -1
	goto e
}
func Fn2067(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, j, e, k, l, n, o, p, f, q, g, r, h, b, s, t int32
	var i int32
	c = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 60 {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if l != 36 {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if n != 50 {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if o != 121 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if p != 36 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if 9 < uint32((f-48)&255) {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	g = q - 48
	if 9 < uint32(g&255) {
		b = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if r != 36 {
		b = c
		goto a
	}
	h = g&255 + (f*10+32)&254
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	b = base.B2i32(uint32(h-4) < 28)
a:
	if b != 0 {
		goto b
	}
	i = -1
c:
	m.G0 = e + 16
	m.StepsLeft = d
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = d - 1
	Fn721(m, l0, 8405021, 4, s)
	a = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		i = 0
		goto c
	}
	m.StepsLeft = d
	return 0
}
func Fn2101(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, l, e, n, f, o, g, h, c, p, q, d, r, s int32
	var t int32
	_ = i
	if int32(base.Ui32(int32(2091007))>>(uint(l0)%32))&1&base.B2i32(uint32(l0) <= 20) != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[70])))
		m.StepsLeft = b
		return t
	}
	i = 12710360
	j = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if j&4 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[72]))
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	g = f + (o|l0)<<2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == -1 {
		goto a
	}
	c = h + f
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l0 == p {
		goto e
	}
f:
	g = c + 12
	goto d
g:
	if d == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s
b:
	goto g
a:
	d = 0
	goto b
c:
	k = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(k) <= uint32(l0) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	e = l + l0<<4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 0 {
		d = e
		goto b
	}
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q == 0 {
		d = c
		goto b
	}
	goto f
h:
	m.StepsLeft = b
	return 8507473
}
func Fn2112(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, b, h, i, c, d, e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = Fn3126(m, l0, b+12, 4)
	f = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if h == 4 {
		c = *(*int32)(unsafe.Add(f, uint32(b)+12))
		d = 16711935
		e = base.I32_rotr(c&d, int32(8)) | base.I32_rotr(c, int32(24))&d
	} else {
		e = 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn2115(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, b, h, i, c, d, e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = Fn3126(m, l0, b+14, 2)
	f = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	c = int32(*(*uint16)(unsafe.Add(f, uint32(b)+14)))
	m.G0 = b + 16
	d = 8
	if 2 <= uint32(h) {
		e = c<<(uint(d)%32) | int32(uint32(c)>>(uint(d)%32))
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e & 65535
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, e, f, g int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = 1
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	*(*uint8)(unsafe.Add(h, uint32(c))) = uint8(e)
	f = 1
	if e != 0 {
		b = b + 2
		c = c + f
		d = d - f
		goto a
	}
	g = 0
b:
	m.StepsLeft = a
	return g
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, f, p, g, c, h, i, q, j, r, d, s, e int32
	_ = k
	switch l0 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		e = l3
	}
a:
	m.StepsLeft = a
	return e
e:
	g = l2 + l3
	c = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c + l3
	if h == 0 {
		goto b
	}
	i = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c+g-i))))
	j = q - 9
	if base.B2i32(23 < uint32(j))|base.B2i32(i<<(uint(j)%32)&8388639 == 0) != 0 {
		goto b
	}
	c = c - 1
	goto f
d:
	m.StepsLeft = a - 1
	k = Fn1306(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[40]))
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, _consts[75]))
	f = o
h:
	if 0 < f {
		e = l3
		goto a
	}
	m.StepsLeft = a - 1
	Fn1368(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return l3
	}
c:
	m.StepsLeft = a
	return 0
g:
	f = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn736(m, l1, l2, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	e = d
	goto a
j:
	if c != 0 {
		goto k
	}
	d = l3
l:
	goto i
b:
	goto j
k:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(r)
	d = h
	goto l
}
func Fn2151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, c int32
	a = 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == a {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(l0+a))))
	if uint32(c) < 48 {
		goto a
	}
	if base.B2i32(uint32(l1) < 3)|base.B2i32(base.I32_extend8_s(c) < 58) != 0 {
		a = a + 1
		goto b
	}
a:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(l1))
}
func Fn2152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, c int32
	a = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != l1 {
		goto c
	}
a:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(l1))
c:
	c = int32(*(*int8)(unsafe.Add(d, uint32(l0+a))))
	if base.B2i32(c < 0)|base.B2i32(uint32((c-48)&255) < 10) != 0 {
		a = a + 1
		goto b
	}
	goto a
	goto a
}
func Fn2191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, f, i, j int32
	m.StepsLeft = a - 1
	g = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn10584(m, l1, 47, g+1)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto a
	}
	c = l1
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	if l2 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	c = d + 1
	goto b
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if e != 0 {
		goto e
	}
f:
	f = c - base.B2i32(1 < c-l1) - l1
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = f
	m.StepsLeft = a - 1
	i = Fn4988(m, l1, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = i
	goto d
e:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
}
func Fn2192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, o, p, d, e, q, r, s, i, f, g, j, t, u, k int32
	var v, l, w, n, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if h != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if s != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if k != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if l != 0 {
		goto j
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if n == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4930(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h + o<<2
	e = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		r = *(*int32)(unsafe.Add(b, uint32(c)+16))
		m.StepsLeft = a - 1
		Fn10608(m, r)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn10608(m, q)
	b = m.M
	a = m.StepsLeft
	d = d + 4
	e = e - 1
	goto k
f:
	i = 0
	f = i
	g = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if !(uint32(t) <= uint32(g)) {
		u = *(*int32)(unsafe.Add(b, uint32(f+j)))
		m.StepsLeft = a - 1
		Fn10608(m, u)
		b = m.M
		a = m.StepsLeft
		f = f + 4
		g = g + 1
		goto l
	}
	m.StepsLeft = a - 1
	Fn10608(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn4930(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2195(m *base.Module) int32 {
	c := m.M
	var a, d, e, f, g, h, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, _consts[76]))
	if d == a {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, _consts[77]))
		if e == 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, _consts[78]))
			if f == 0 {
				b = a
			} else {
				g = *(*int32)(unsafe.Add(c, _consts[79]))
				if g == 0 {
					b = a
				} else {
					h = *(*int32)(unsafe.Add(c, _consts[80]))
					b = base.B2i32(h != 0)
				}
			}
		}
	}
	return b
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = e - f
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l1)))
		base.MemoryCopy(m, d, i, c)
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
}
func Fn2203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return 1
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if e == c {
		d = 8615665
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	f = Fn2202(m, l0, l1, 9406752)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return f
}
func Fn2213(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, i, j, k, f, h, l, e, n, o, p, q, r, c int32
	d = 1
	if l0 == 0 {
		goto c
	}
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		f = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		f = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = base.B2i32(k != 0)
b:
	h = f
d:
	if h != 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == n {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != p {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn2212(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	c = q
a:
	m.StepsLeft = b
	return c
c:
	h = 0
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn2214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, i, j, d, f, c, k, l, n, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if g != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	e = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = base.B2i32(j != 0)
b:
	f = d
d:
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
a:
	m.StepsLeft = b
	return
c:
	f = 0
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c int32
	if base.B2i32(l0 == 0)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		goto a
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if 25 < uint32((c-65)&255) {
		b = b + 1
		goto b
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
}
func Fn2220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	d := m.M
	var a, c, e int32
	if uint32(l1) <= uint32(l0) {
	} else {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(l1) <= uint32(a) {
				break
			}
			c = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
			if uint32((c-65)&255) <= 25 {
				e = c | 32
				*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(e)
			} else {
			}
			a = a + 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, B, l, C, f, D, n, d, c, g, t, u, o, h int32
	var p, E, q, v, w, F, G, x, y, z, H, I, A, J, K, r int32
	var s, i int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == e {
		i = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		i = e
		goto a
	}
	if j != k {
		goto c
	}
d:
	i = 1
a:
	m.StepsLeft = a
	return i
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	l = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l2, k-j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if l == 0 {
		i = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = D - f
	d = 0
	c = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + 2
	if uint32(n) <= uint32(g) {
		goto g
	}
	v = f + d
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w != 37 {
		goto h
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(f+g))))
	G = int32(*(*int8)(unsafe.Add(b, uint32(v+1))))
	m.StepsLeft = a - 1
	x = Fn2207(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn2207(m, F)
	b = m.M
	a = m.StepsLeft
	z = x<<4 + y
	m.StepsLeft = a - 1
	H = Fn2215(m, z)
	b = m.M
	a = m.StepsLeft
	if H != 0 {
		goto i
	}
	I = 37
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(I)
	A = 1
	m.StepsLeft = a - 1
	J = Fn2208(m, x, A)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(J)
	m.StepsLeft = a - 1
	K = Fn2208(m, y, A)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(K)
	r = g
	s = c + 3
b:
	d = r + 1
	c = s
	goto f
e:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	goto d
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	goto j
g:
	t = n - d
	if uint32(t) <= uint32(n) {
		goto l
	}
	u = 0
m:
	o = f + d
	h = c
	p = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(E)
	q = 1
	o = o + q
	h = h + q
	p = p - q
	goto n
l:
	u = t
	goto m
h:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(w)
	r = d
	s = c + 1
	goto b
i:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(z)
	r = g
	s = c + 1
	goto b
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d&l1 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if uint32(e) <= uint32(c) {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn2202(m, l2, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = h | l1
a:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn2232(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, d, g, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch l1 - 1 {
	case 0:
		e = a
		goto a
	case 1:
		goto b
	default:
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	c = f*10 + a*100
	d = 2
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+l0))))
	e = g + c
a:
	return e & 255
b:
	c = a * 10
	d = 1
	goto c
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, e, d, g, h, i, j int32
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if f != 47 {
		goto d
	}
	e = b + 1
	m.StepsLeft = a - 1
	d = Fn2241(m, l0, e, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn2242(m, l0, e, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn2246(m, l0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l2
d:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn2285(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, h, d, e, l, i, n, f, o, g, p, q, r, j int32
	_ = q
	c = 0
	k = m.G0
	h = 16
	d = k - h
	m.G0 = d
	e = l0 + h
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = e + l
	if base.B2i32(e == c)|base.B2i32(uint32(i) <= uint32(e)) != 0 {
		g = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		g = c
	}
a:
	if g != 1 {
		goto c
	}
	j = c
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
b:
	f = l0 + 17
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(f) {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch o - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto g
	default:
		g = c
		goto a
	}
f:
	g = 1
	goto a
g:
	f = f + 1
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8551843
	p = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	q = Fn527(m, p, 0, 8591232, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = -1
		goto d
	}
	m.StepsLeft = a
	return 0
}
func Fn2286(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, l, i, f, g, n, h, c, o, p, q, j, e, r, s, t int32
	var k int32
	_ = s
	b = 0
	l = m.G0
	i = 16
	f = l - i
	m.G0 = f
	g = l0 + i
	n = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	h = g + n
	if base.B2i32(g == b)|base.B2i32(h == b) != 0 {
		e = b
		goto a
	}
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c) {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	switch o - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		j = c
		goto b
	default:
		e = b
	case 4:
		goto e
	}
a:
	if e != 1 {
		goto f
	}
	k = b
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return k
d:
	e = 1
	goto a
b:
	c = j + 1
	goto c
e:
	if h-c < 3 {
		e = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	switch p - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	switch q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		j = c + 2
		goto b
	default:
		e = b
		goto a
	}
f:
	*(*int32)(unsafe.Add(d, uint32(f))) = 8482348
	r = *(*int32)(unsafe.Add(d, _consts[81]))
	m.StepsLeft = a - 1
	s = Fn527(m, r, 0, 8591232, f)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = -1
		goto g
	}
	m.StepsLeft = a
	return 0
}
func Fn2289(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, l, i, f, g, n, h, c, o, p, q, j, e, r, s, t int32
	var k int32
	_ = s
	b = 0
	l = m.G0
	i = 16
	f = l - i
	m.G0 = f
	g = l0 + i
	n = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	h = g + n
	if base.B2i32(g == b)|base.B2i32(h == b) != 0 {
		e = b
		goto a
	}
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c) {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	switch o - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		j = c
		goto b
	default:
		e = b
	case 4:
		goto e
	}
a:
	if e == 0 {
		goto f
	}
	k = b
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return k
d:
	e = 1
	goto a
b:
	c = j + 1
	goto c
e:
	if h-c < 3 {
		e = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	switch p - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	switch q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		j = c + 2
		goto b
	default:
		e = b
		goto a
	}
f:
	*(*int32)(unsafe.Add(d, uint32(f))) = 8519440
	r = *(*int32)(unsafe.Add(d, _consts[81]))
	m.StepsLeft = a - 1
	s = Fn527(m, r, 0, 8591232, f)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = -1
		goto g
	}
	m.StepsLeft = a
	return 0
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, g, c, e, i, j, f int32
	m.StepsLeft = a - 1
	d = Fn2278(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	g = 1
	c = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if c == 0 {
		f = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if base.B2i32(e == 0)|base.B2i32(c == e) != 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn2283(m, c, e-c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	f = 4
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
}
func Fn2327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	if l1 == 0 {
		m.StepsLeft = a
		return 9
	}
	d = (l1 + 3) & -4
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	m.StepsLeft = a - 1
	c = Fn2328(m, l0, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		m.StepsLeft = a
		return 2
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 1
	m.StepsLeft = a
	return 0
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = f
	d = (l2 + 3) & -4
	if uint32(c) <= uint32(d^-1) {
		g = c
	} else {
		g = f
	}
	if uint32(c) < uint32(d) {
		e = d + g
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a - 1
	h = Fn2322(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return h
}
func Fn2330(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, e, l int32
	_ = j
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 1
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		*(*int32)(unsafe.Add(b, uint32(l0))) = l
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	h = Fn2325(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	j = Fn2325(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = d
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn2331(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	c = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2332(m, l0, c, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		c = e
		goto e
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn2337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, c, i, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(l1^-1) < uint32(f) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = l1 + f
	m.StepsLeft = a - 1
	c = Fn2323(m, h, g<<2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn2338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) <= uint32(c) {
		goto a
	}
	d = c
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(i+d<<2))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = j + 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	f = Fn2337(m, l0, 128)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = h
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 2
}
func Fn2357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, l, n, d, o, p, e int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn2331(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	j = Fn2344(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	l = Fn2325(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto d
e:
	m.StepsLeft = a - 1
	o = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto f
}
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, f int32
	if l0 == 0 {
		goto a
	}
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l2 == c) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	d = Fn2322(m, l1*l2<<2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		goto d
	}
	e = 2
e:
	f = e
f:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 3
b:
	f = 7
	goto f
c:
	m.StepsLeft = a
	return 0
d:
	e = 0
	goto e
}
func Fn2363(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, i, c, j, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 4294967167 < uint32(f) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = f + 128
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	c = Fn2323(m, h, g*i<<2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn2364(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, j, c, k, d, f int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) <= uint32(e) {
		goto a
	}
	c = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = k + d*c
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	h = Fn2363(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = j
	goto b
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryFill(m, f, int32(0), d)
	goto d
}
func Fn2372(m *base.Module, l0 int32) int32 {
	f := m.M
	var d, b, c, e, a int32
	d = 65510
	if uint32(d) < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 13261 {
		goto c
	}
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if uint32(l0) < 40865 {
		goto d
	}
	if uint32(l0) < 63785 {
		a = 65535
		goto a
	}
	if l0 == d {
		a = 65535
		goto a
	}
	b = 12481152
	c = -127570
b:
	e = int32(*(*uint16)(unsafe.Add(f, uint32(c+(b+l0<<1)))))
	a = e
a:
	return a & 65535
c:
	if uint32(l0-167) < 939 {
		goto e
	}
	if uint32(l0) <= 8207 {
		a = 65535
		goto a
	}
	b = 12429232
	c = -16416
	goto b
e:
	b = 12427344
	c = -334
	goto b
d:
	b = 12439344
	c = -39936
	goto b
}
func Fn2374(m *base.Module, l0 int32) int32 {
	f := m.M
	var d, b, c, e, a int32
	d = 65511
	if uint32(d) < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 13277 {
		goto c
	}
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if uint32(l0) < 55204 {
		goto d
	}
	if uint32(l0) < 63744 {
		a = 65535
		goto a
	}
	if l0 == d {
		a = 65535
		goto a
	}
	b = 12339280
	c = -127488
b:
	e = int32(*(*uint16)(unsafe.Add(f, uint32(c+(b+l0<<1)))))
	a = e
a:
	return a & 65535
c:
	if uint32(l0-161) < 945 {
		goto e
	}
	if uint32(l0) <= 8212 {
		a = 65535
		goto a
	}
	b = 12258656
	c = -16426
	goto b
e:
	b = 12256752
	c = -322
	goto b
d:
	b = 12268800
	c = -39936
	goto b
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, c, b, h, d, e int32
	g = base.I32_rem_u_s(l2, l1)
	c = 12
	b = l0 + g*c + c
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(f, uint32(b)))
	if h == l2 {
		e = b
		goto b
	}
	d = *(*int32)(unsafe.Add(f, uint32(b)+8))
	if d != 0 {
		b = l0 + d*12
		goto a
	}
	e = 0
b:
	m.StepsLeft = a
	return e
}
func Fn2553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	var e, c, f, a, d, g, h int32
	e = base.I32_div_u_s(l0, int32(700))
	if l2 != 0 {
		c = e
	} else {
		c = int32(uint32(l0) >> 1)
	}
	f = base.I32_div_u_s(c, l1)
	a = c + f
	d = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 456 <= uint32(a) {
			g = base.I32_div_u_s(a, int32(35))
			a = g
			d = d + 36
			continue
		}
		break
		break
	}
	h = base.I32_div_u_s(a*36&65532, (a+38)&65535)
	m.StepsLeft = b
	return d + h
}
func Fn2568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, g, e int32
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	b = Fn2358(m, l1, l3+1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		e = d
		goto a
	}
	if l3 != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(b+l3))) = uint8(g)
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	e = b
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, b, l2, l3)
	goto d
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, j, k, l, f, n, o, p, d int32
	_ = i
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	i = Fn2567(m, l0, l2, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	o = Fn2572(m, l0, l2, f, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
a:
	m.StepsLeft = a
	return d
c:
	f = e
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn2578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, d, e, f, g int32
	a = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != l2 {
		goto c
	}
a:
	m.StepsLeft = b
	return base.B2i32(uint32(l2) <= uint32(a))
c:
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[82]))))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l1+a))))
	g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+uint32(_consts[82]))))
	if e == g {
		a = a + 1
		goto b
	}
	goto a
	goto a
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, f, g, j, h, i int32
	c = l0
	d = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[82]))))
		g = 0
		j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
		h = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[82]))))
		if base.B2i32(e == g)|base.B2i32(f != h) == g {
			i = 1
			c = c + i
			d = d + i
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return base.B2i32(h == f)
}
func Fn2586(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, _consts[83])) = 0
	c = *(*int32)(unsafe.Add(b, _consts[84]))
	if c != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[85]))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	if c != 0 {
		goto e
	}
f:
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	goto f
c:
	m.StepsLeft = a - 1
	e = Fn2325(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, _consts[85])) = e
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = g + l2
	h = *(*int32)(unsafe.Add(b, uint32(c-4)))
	if uint32(d) <= uint32(h) {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2571(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 2
d:
	m.StepsLeft = a - 1
	e = Fn2567(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn2602(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, e, c, a int32
	b = 0
	if uint32(l1-l0) < 2 {
		a = b
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
		if 25 < uint32((e&223-65)&255) {
			a = b
		} else {
			c = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
			a = base.B2i32(c == 58) | base.B2i32(c == 124)
		}
	}
	return a
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, g, d, b, h int32
	if l3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 7 {
		goto a
	}
	switch l2 - l1 - 2 {
	case 0:
		goto b
	case 1:
		goto d
	default:
	}
a:
	return
b:
	c = 0
	if uint32(l2-l1) < 2 {
		b = c
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((g&223-65)&255) {
		b = c
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b = base.B2i32(d == 58) | base.B2i32(d == 124)
c:
	if b == 0 {
		goto a
	}
	h = 58
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(h)
	goto a
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2-1))))
	if f != 47 {
		goto a
	}
	goto b
	goto b
}
func Fn2615(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch d {
	case 0, 5:
		a = c
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	a = base.B2i32(g == 7)
a:
	return a
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == 0 {
		a = c
		goto a
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto b
	}
	a = c
	goto a
}
func Fn2624(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[84]))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l0))) = 10397548
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn4508(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a - 1
	g = Fn2625(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn2634(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	d = Fn506(m, f, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(c))) = 10397548
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn785(m, h, d, 8438180, 6, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h, i int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn838(m, l0, l1, b+15)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d|l4 == 0 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(c, _consts[81]))
	m.StepsLeft = a - 1
	h = Fn506(m, g, 8591364, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2669(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, l, u, v, e, f, w, n, g, o, c, d, x, p, y int32
	var z, q, h, r, i, j, s, A int32
	_, _ = t, u
	if l0 == 0 {
		goto e
	}
	t = 12710856
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l == 0 {
		goto f
	}
	e = l
g:
	f = *(*int32)(unsafe.Add(b, _consts[87]))
	w = *(*int32)(unsafe.Add(b, _consts[88]))
	n = *(*int32)(unsafe.Add(b, uint32(f+(w|e)<<2)))
	if n == -1 {
		goto a
	}
	g = n + f
	o = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if o == l0 {
		i = g
		goto b
	}
	c = g
	d = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(x != e) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p != y {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn10583(m, d+16, l0+16, p)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		i = c
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == -1 {
		goto a
	}
	h = q + f
	r = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if r != l0 {
		c = h
		d = r
		goto h
	}
	i = h
b:
	j = i
i:
	if j == 0 {
		goto d
	}
	s = j
j:
	A = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a
	return A
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	k = Fn4501(m, 12710856, 8508715, 9)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		s = k
		goto j
	}
	goto d
f:
	m.StepsLeft = a - 1
	u = Fn4485(m, l0)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = v
	goto g
a:
	j = 0
	goto i
}
func Fn2711(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[29]))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	i = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	j = Fn527(m, i, 0, 8526317, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn5007(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn2750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, k, D, l, n, o, p, E, q, F, G, r, h int32
	var H, d, e, s, I, i, t, u, J, v, K, w, x, f, g, y int32
	var j, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4356(m, k, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = h
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	j = 16
	z = y - j
	if z != 0 {
		f = f + j
		g = g + j
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = h
	e = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+s)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = K
	w = 16
	x = d + w
	if x != h+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto i
}
func Fn2765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, g, h, f int32
	d = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b = Fn10604(m, d, l1)
	c = m.M
	a = m.StepsLeft
	e = 0
	if base.B2i32(b == e)|base.B2i32(l0 == b) != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b-1))))
	if g != 10 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b-2))))
	if h != 13 {
		goto a
	}
	f = 1
d:
	m.StepsLeft = a
	return f
a:
	d = b + 1
	goto b
c:
	f = base.B2i32(b != e)
	goto d
}
func Fn2766(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, q, n, o, r, c, e, f, g, h, i, s, t, u, v int32
	var w, x, j, k, p, y int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn4978(m, l&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	o = 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = l0 + o
	e = r
	f = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + o + f
	if e == 0 {
		goto e
	}
	h = e - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if i == 43 {
		goto f
	}
	if base.B2i32(i != 37)|base.B2i32(uint32(h) < 2) != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	u = Fn10496(m, t)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	w = Fn10496(m, v)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn846(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(x)
	j = c + 2
	k = e - 3
b:
	p = 1
	c = j + p
	e = k
	f = f + p
	goto d
c:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a
	return d
e:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(y)
	goto g
f:
	s = 32
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(s)
	j = c
	k = h
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(i)
	j = c
	k = h
	goto b
}
func Fn2770(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, h, f, b, g, i int32
	e = 0
	if l0 == e {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn2766(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+12))
	b = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != f {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(uint32(b) < uint32(f))
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b+d+16))))
	if base.B2i32(g == 127)|base.B2i32(uint32(g) < 32) == 0 {
		b = b + 1
		goto d
	}
	goto b
	goto b
}
func Fn2771(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, c, d, f int32
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch c - 10 {
	case 0, 3:
		goto a
	case 1, 2:
		goto c
	default:
	}
	if c == 0 {
		goto a
	}
c:
	a = a + 1
	goto b
d:
	d = base.B2i32(c == 13)
	f = int32(*(*uint8)(unsafe.Add(e, uint32(a+d))))
	m.StepsLeft = b
	return a + (d + base.B2i32(f == 10))
a:
	goto d
}
func Fn2776(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, q, i, j, r, c, e, f, g, k, l, s, t, u, v int32
	var w, n, o, p, x int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn4978(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	i = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = l0 + j
	e = r
	f = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + j + f
	if e == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = e - 1
	if base.B2i32(k != 37)|base.B2i32(uint32(l) < 2) != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	t = Fn10496(m, s)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	v = Fn10496(m, u)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn846(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(w)
	n = c + 2
	o = e - 3
e:
	p = 1
	c = n + p
	e = o
	f = f + p
	goto c
b:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a
	return d
d:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(x)
	goto f
a:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(k)
	n = c
	o = l
	goto e
}
func Fn2786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, j, k, e int32
	_, _ = f, i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	i = Fn3120(m, h, 3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	f = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2821(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, c, j, k, e int32
	f = 3
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch g - 4 {
	case 0, 1:
		e = f
		goto a
	case 2:
		goto c
	default:
	}
b:
	e = 2
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(d)+16)))
	if 57 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = 0
	m.StepsLeft = a - 1
	j = Fn4653(m, d+16, i, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		e = f
		goto a
	}
	goto b
d:
	m.StepsLeft = a
	return
}
func Fn2822(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if uint32((h-2)&255) <= 4 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2892(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[90]))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn3049(m, l1, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10397548
	goto d
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[90]))
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, _consts[90])) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn3048(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
	goto c
}
func Fn2964(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	m.StepsLeft = a - 1
	c = Fn325(m, 8416223, 17)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		d = c + 16
	} else {
		d = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	m.StepsLeft = a - 1
	e = Fn325(m, 8419540, 17)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		f = e + 16
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	m.StepsLeft = a - 1
	g = Fn325(m, 8509402, 14)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		h = g + 16
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	m.StepsLeft = a - 1
	i = Fn325(m, 8570549, 17)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		j = i + 16
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = j
	k = 16
	m.StepsLeft = a - 1
	l = Fn325(m, 8525304, k)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		n = l + k
	} else {
		n = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = n
	m.StepsLeft = a
	return
}
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, b, h, i int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4964(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
c:
	base.MemoryFill(m, b, int32(0), int32(176))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 34359738400
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	m.StepsLeft = a - 1
	h = Fn3118(m, 12485836, b, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	d = Fn4928(m, 176)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		b = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, e, c, f, d, g, o, w, x, h, p, q, r, i, j int32
	var y, z, A, s, t, u, B, C, k, D, E, v int32
	if l2&4 == 0 {
		goto b
	}
	k = l1
c:
	if l2&1 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	E = Fn10672(m, k, l3, 0)
	b = m.M
	a = m.StepsLeft
	v = E
e:
	m.StepsLeft = a
	return v
b:
	l = 8682370
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 0 {
		goto f
	}
	r = l
g:
	i = r
	j = 0
a:
	m.StepsLeft = a - 1
	y = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	A = Fn10497(m, z)
	b = m.M
	a = m.StepsLeft
	if y-A != 0 {
		goto h
	}
	s = 7
i:
	t = l1 + s
	u = 1
	m.StepsLeft = a - 1
	B = Fn1422(m, t, int32(uint32(l2^-1)>>(uint(u)%32))&u)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	if B != 0 {
		v = -1
		goto e
	}
	k = t
	goto c
f:
	e = l1 + 1
	c = l
	f = 6
	d = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = 0
	if base.B2i32(g == o)|base.B2i32(f == o) != 0 {
		i = c
		j = d
		goto a
	}
	if d != g {
		goto l
	}
m:
	h = 1
	p = c + h
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if q != 0 {
		e = e + h
		c = p
		f = f - h
		d = q
		goto k
	}
	r = p
	goto g
l:
	m.StepsLeft = a - 1
	w = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn10497(m, g)
	b = m.M
	a = m.StepsLeft
	if w != x {
		i = c
		j = d
		goto a
	}
	goto m
h:
	s = 0
	goto i
j:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	D = Fn10672(m, k, l3, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return D
}
func Fn3047(m *base.Module) int32 {
	b := m.M
	var a, d, e, c int32
	a = *(*int32)(unsafe.Add(b, _consts[91]))
	d = *(*int32)(unsafe.Add(b, _consts[92]))
	if uint32(d) < uint32(a) {
		goto a
	}
	c = 0
b:
	return c
a:
	if !(uint32(a) <= 8) {
		e = *(*int32)(unsafe.Add(b, _consts[93]))
		c = e + a*12 - 108
		goto b
	}
	return a*12 + 12712340
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l2&8 != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l5
	d = 0
	m.StepsLeft = a - 1
	f = Fn4446(m, d, l4, l5)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3055(m, l0, l1, d, 2, 1, l3, f)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	if l2&8 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l7
	m.StepsLeft = a - 1
	f = Fn4446(m, 0, l6, l7)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
	d = 8611321
e:
	m.StepsLeft = a - 1
	Fn3055(m, d, l1, 0, l3, l4, l5, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	d = i
	goto e
}
func Fn3073(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn3022(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3053(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	j = int32(*(*uint16)(unsafe.Add(b, uint32(c)+64)))
	k = j | 16
	*(*uint16)(unsafe.Add(b, uint32(c)+64)) = uint16(k)
	m.StepsLeft = a
	return
}
func Fn3102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e int32
	if l0 != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn10345(m, d, 8192, 8560867, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[6]))
	if i != 0 {
		goto c
	}
	e = 92
d:
	m.StepsLeft = a
	return e
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 2 <= uint32(c) {
		goto e
	}
	if c == 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a - 1
	Fn679(m, l1, 8470294, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return -500
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return -1
c:
	e = -500
	goto d
}
func Fn3128(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, g, c, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if i <= j {
		goto b
	}
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	if d&8 != 0 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	k = Fn3129(m, l0, 12, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	if k != -1 {
		c = f
		goto a
	}
	g = f | 8
	*(*uint16)(unsafe.Add(b, uint32(l0)+64)) = uint16(g)
	c = g
a:
	h = int32(uint32(c&8) >> 3)
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn3133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, e, h, i, j, f, k, l int32
	d = 0
	base.MemoryFill(m, l1, d, int32(144))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == d {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return h
a:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(j)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j, k int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	m.StepsLeft = a - 1
	f = Fn4444(m, b+12, 0, l1, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn3130(m, l0, d, f)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, e, f, g int32
	b = l0
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) == 0 {
		goto e
	}
a:
	f = 1
	b = b + f
	c = c - f
	goto c
f:
	m.StepsLeft = a
	return g
b:
	goto f
d:
	g = 0
	goto b
e:
	e = d - 43
	if base.B2i32(3 < uint32(e))|base.B2i32(e == 1) != 0 {
		g = -1
		goto b
	}
	goto a
	goto a
}
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, h, f, g, i, j, c int32
	b = 0
	m.StepsLeft = a - 1
	e = Fn3155(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(e)))
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(f)+32))
	if g == 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, l3)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn3161(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto a
	}
	c = 0
b:
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = f
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn78(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto f
	}
	m.StepsLeft = b
	return
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, o, p, g, q, r, s, e, h, t, d, i, j, k, u int32
	var l, n int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	f = 8436357
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4501(m, o, l0, p)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	r = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn4501(m, q, f, r)
	b = m.M
	a = m.StepsLeft
	e = s
d:
	if e == 0 {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if h == 1 {
		d = c
		goto a
	}
	if h != 6 {
		n = c
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	d = t
a:
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn4503(m, 12710856, d)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto b
	}
	k = j
g:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	l = u
h:
	n = l
e:
	m.StepsLeft = a
	return n
c:
	e = 0
	goto d
b:
	l = 0
	goto h
f:
	m.StepsLeft = a - 1
	i = Fn4501(m, 12710856, 8508715, 9)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		k = i
		goto g
	}
	goto b
	goto b
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, y, c, l, z, P, n, A, B, e, Q, o, f, R, C, p int32
	var D, d, q, E, S, r, F, G, g, T, s, h, U, H, t, I int32
	var i, u, J, V, v, K, L, j, W, w, k, X, N, x int32
	_, _, _ = Q, T, W
	O = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if O != 0 {
		goto a
	}
	y = 12712508
	m.StepsLeft = b - 1
	c = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	z = (l + c) & 536870911
	*(*int32)(unsafe.Add(a, _consts[95])) = z
	P = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = P + base.B2i32(uint32(z) < uint32(l)) + int32(uint32(c)>>29)
	n = l & 63
	if n != 0 {
		goto d
	}
	o = l0
	f = c
e:
	if uint32(f) < 64 {
		goto f
	}
	m.StepsLeft = b - 1
	R = Fn3175(m, y, o, f&-64)
	a = m.M
	b = m.StepsLeft
	C = R
	p = f & 63
g:
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(12712532), C, p)
b:
	D = 12712508
	m.StepsLeft = b - 1
	d = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	E = (q + d) & 536870911
	*(*int32)(unsafe.Add(a, _consts[95])) = E
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = S + base.B2i32(uint32(E) < uint32(q)) + int32(uint32(d)>>29)
	r = q & 63
	if r != 0 {
		goto h
	}
	s = l1
	h = d
i:
	if uint32(h) < 64 {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn3175(m, D, s, h&-64)
	a = m.M
	b = m.StepsLeft
	H = U
	t = h & 63
k:
	if t == 0 {
		goto c
	}
	base.MemoryCopy(m, int32(12712532), H, t)
c:
	I = 12712508
	i = 4
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	J = (u + i) & 536870911
	*(*int32)(unsafe.Add(a, _consts[95])) = J
	V = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = V + base.B2i32(uint32(J) < uint32(u)) + 0
	v = u & 63
	if v != 0 {
		goto l
	}
	w = l2
	k = i
m:
	if uint32(k) < 64 {
		goto n
	}
	m.StepsLeft = b - 1
	X = Fn3175(m, I, w, k&-64)
	a = m.M
	b = m.StepsLeft
	N = X
	x = k & 63
o:
	if x == 0 {
		goto a
	}
	base.MemoryCopy(m, int32(12712532), N, x)
a:
	m.StepsLeft = b
	return
d:
	A = 12712532
	B = A + n
	e = 64 - n
	if uint32(c) < uint32(e) {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Q = Fn3175(m, y, A, 64)
	a = m.M
	b = m.StepsLeft
	o = l0 + e
	f = c - e
	goto e
p:
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, B, l0, c)
	goto b
q:
	base.MemoryCopy(m, B, l0, e)
	goto r
f:
	C = o
	p = f
	goto g
h:
	F = 12712532
	G = F + r
	g = 64 - r
	if uint32(d) < uint32(g) {
		goto s
	}
	if g != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	T = Fn3175(m, D, F, 64)
	a = m.M
	b = m.StepsLeft
	s = l1 + g
	h = d - g
	goto i
s:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, G, l1, d)
	goto c
t:
	base.MemoryCopy(m, G, l1, g)
	goto u
j:
	H = s
	t = h
	goto k
l:
	K = 12712532
	L = K + v
	j = 64 - v
	if uint32(i) < uint32(j) {
		goto v
	}
	if j != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	W = Fn3175(m, I, K, 64)
	a = m.M
	b = m.StepsLeft
	w = l2 + j
	k = i - j
	goto m
v:
	base.MemoryCopy(m, L, l2, i)
	goto a
w:
	base.MemoryCopy(m, L, l2, j)
	goto x
n:
	N = w
	x = k
	goto o
}
func Fn3189(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 1 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
		if f&252 != 204 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[24]))
			h = *(*int32)(unsafe.Add(a, uint32(d)+16))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
			c = i
		}
	}
	return c
}
func Fn3197(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, c, d, h, i, g int32
	e = *(*int32)(unsafe.Add(b, _consts[97]))
	if e != 0 {
		goto b
	}
	f = 12716208
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		goto e
	}
a:
	f = c + 32
	goto c
b:
	g = e
f:
	m.StepsLeft = a
	return g
g:
	i = *(*int32)(unsafe.Add(b, uint32(d)+104))
	g = i
	goto f
d:
	m.StepsLeft = a
	return 0
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h != 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3199(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, d, f, h, g int32
	e = 12716208
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		goto e
	}
a:
	e = c + 32
	goto c
f:
	m.StepsLeft = a
	return g
b:
	goto f
d:
	g = 0
	goto b
e:
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f|base.B2i32(h != 1) != 0 {
		g = f
		goto b
	}
	goto a
	goto a
}
func Fn3204(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e, h int32
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(f)
	d = *(*int32)(unsafe.Add(b, _consts[99]))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 1 {
		e = 8762000
	} else {
		e = 8461380
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8596517, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, b, f, g, h, i int32
	var j, k int64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = c - 1
	Fn3205(m, l0, l1, h, d, 2, b, d, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn3208(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, a, e, f, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	a = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != d {
		goto c
	}
a:
	m.StepsLeft = b
	return base.B2i32(uint32(d) <= uint32(a))
c:
	e = 1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a+(l0+16)))))
	g = *(*int32)(unsafe.Add(c, uint32(int32(uint32(f)>>3)&28)+uint32(_consts[100])))
	if int32(uint32(g)>>(uint(f)%32))&e != 0 {
		a = a + e
		goto b
	}
	goto a
	goto a
}
func Fn3212(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, a, g, h, f, i, j, k, d int32
	e = 0
	a = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a == 0 {
		d = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+24)))
	if g == 8 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if f != 0 {
		goto e
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	a = k
	goto c
f:
	m.StepsLeft = c
	return d
a:
	goto f
d:
	h = *(*int32)(unsafe.Add(b, uint32(a)+16))
	d = h
	goto a
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if i != 1 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j != 0 {
		d = e
		goto a
	}
	goto b
	goto b
}
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, f, g, p, h, e, q, r, s, t, i, d int32
	var j int32
	var u int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	m.StepsLeft = b - 1
	n = Fn4761(m, c+8, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if l2 != 0 {
		goto d
	}
	j = 8550114
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto f
	}
	h = l2
	e = f
g:
	switch e {
	case 0:
		i = 8510066
		goto b
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	t = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	d = t
a:
	j = d
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = p
	goto g
b:
	d = i
	goto a
i:
	i = 8535465
	goto b
h:
	d = 8542427
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = s + 16
	goto a
}
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, f, c, g, h int32
	if l2 != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if f != 1 {
		goto a
	}
	c = base.B2i32(l0&124 != 0) & l3
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	g = Fn3230(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	m.StepsLeft = a
	return g
c:
	b = 0
	if l0&32 == b {
		c = b
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if e != 4 {
		c = b
		goto b
	}
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn3258(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	h = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn4470(m, h, 8395239, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn3270(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[6]))
	if f == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+80))
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(h+int32(uint32(l0)>>(uint(d)%32))&1073741820-12)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn4464(m, d, 8621494, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn3279(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	d = 0
	*(*uint8)(unsafe.Add(b, _consts[102])) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	if e != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3204(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(b, _consts[29]))
	if f != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, _consts[103]))
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5007(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3299(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8685965, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn4681(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4681(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn4678(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4678(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 4 {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		d = l0 + g
		*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(d))) = f ^ -1
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	h = Fn3366(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return h
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + e
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 4 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		d = l0 + h
		*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(d))) = g ^ -1
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	i = Fn3366(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4684(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, e, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + g
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	} else {
	}
	return l1 + 28
}
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	c = l0 + e
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	} else {
	}
	m.StepsLeft = a - 1
	Fn3569(m, l0+16, d, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 56
}
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	} else {
	}
	m.StepsLeft = b - 1
	Fn3561(m, l0+e, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return i + 56
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, i, d int32
	if l0 == 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l2 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 12 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i
a:
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = l2 + e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	return b
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	f = Fn3276(m, l0, l2, int32(uint32(e)>>31))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	c = 12715888
d:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 10 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn3552(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3271(m, l+24, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l1
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3277(m, i+24, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+d+e<<2))) = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	} else {
	}
	return l1 + 28
}
func Fn3684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return k + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn3685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3686(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3688(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3690(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3692(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3694(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3696(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3698(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3700(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3702(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3704(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3706(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3708(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3711(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3713(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3715(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4508(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3717(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4516(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k, l int32
	_ = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if f&10 != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+26)))
	if g&16 == 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	c = j
d:
	m.StepsLeft = a - 1
	Fn4560(m, c, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	c = 12716056
	goto d
b:
	m.StepsLeft = a - 1
	h = Fn3221(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn3768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 12715888
c:
	m.StepsLeft = a - 1
	Fn665(m, f, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+j)+8)) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return k + 28
b:
	e = d
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+f)+8)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return l + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(f)>>(uint(g<<1+6)%32))&3 != 0 {
		c = -2147483648
	} else {
		c = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d&2147483647 | c
	return l1 + 28
}
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, l, g, h, n, i, f, o, p, q, r, j, d, s int32
	var t int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+l)+8)) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 10 {
		goto c
	}
	i = e
	f = g
d:
	switch f {
	case 0:
		j = 8510066
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4472(m, 8498114, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return t
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	f = n
	goto d
b:
	d = j
	goto a
f:
	j = 8535465
	goto b
e:
	d = 8542427
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn4083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d int32
	e = *(*int32)(unsafe.Add(b, _consts[104]))
	if e <= 0 {
		goto a
	}
	d = l1 + 28
b:
	m.StepsLeft = a
	return d
a:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if f != 0 {
		goto c
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if h != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = a
	return i
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+g)+8)) = 3
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn4093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i int32
	var j int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 1 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, f, g, h int32
	var i int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + e
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[8])) = g
	m.StepsLeft = b - 1
	Fn198(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 1
}
func Fn4126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	i = base.I32_div_s(l1-h, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if j == 1 {
		goto a
	}
	e = d
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b - 1
	k = Fn3293(m, l0, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn4140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn4701(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4701(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 12715888
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, f, g, q, h, e, r, s, t, u int32
	var i, d, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 0 {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p == 0 {
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3264(m, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn3263(m, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto g
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f == 10 {
		goto j
	}
	h = l0
	e = f
k:
	switch e {
	case 0:
		i = 8510066
		goto c
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	u = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	d = u
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4472(m, 8497241, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto i
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = q
	goto k
c:
	d = i
	goto a
m:
	i = 8535465
	goto c
l:
	d = 8542427
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = t + 16
	goto a
}
func Fn4214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if i == 1 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return k + 28
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d + f
	return l1 + 28
}
func Fn4240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(g, f)
	return l1 + 28
}
func Fn4243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f - d
	return l1 + 28
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(g, f)
	return l1 + 28
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d * f
	return l1 + 28
}
func Fn4255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(g, f)
	return l1 + 28
}
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f == h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f != h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f == h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f != h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_eq(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_ne(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_eq(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_ne(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f < h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if h <= f {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f < h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h <= f {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f < h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if h <= f {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_lt(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_lt(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f <= h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if h < f {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f <= h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h < f {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f <= h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if h < f {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if i == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	j = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_le(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_le(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3293(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c + 1
	if d < c {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	}
	return l1 + 28
}
func Fn4324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c - 1
	if c <= d {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	}
	return l1 + 28
}
func Fn4326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	return l1 + 28
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g - 1
	return l1 + 28
}
func Fn4357(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h&15 == 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4565(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4381(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, f, g, j, k, h, l, n, e int32
	d = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn4378(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741823 < uint32(k) {
		d = c
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4383(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f != 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = g
	m.StepsLeft = a
	return g
}
func Fn4393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, f, h, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if d&4 != 0 {
		e = 8540116
	} else {
		e = 8581714
	}
	if d&1 != 0 {
		f = 8606182
	} else {
		f = e
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8620453, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn4395(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, f, g, l, u, n, c, v, w, x, h, o, p, d, q int32
	var r, e, s, i, t int32
	j = *(*int32)(unsafe.Add(b, _consts[25]))
	if j == 0 {
		goto c
	}
	c = j
d:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == v {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if w&8 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if c == 0 {
		goto g
	}
	o = 1
	if h == c {
		i = o
		goto a
	}
	p = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if c != d {
		goto i
	}
	q = 0
j:
	if q != 0 {
		p = d
		goto h
	}
	if d != 0 {
		i = o
		goto a
	}
	r = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if e != 0 {
		goto l
	}
	s = 0
m:
	if s != 0 {
		r = e
		goto k
	}
	i = base.B2i32(e != 0)
a:
	t = i
n:
	m.StepsLeft = a
	return t
c:
	k = 12716208
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto q
	}
r:
	k = f + 32
	goto o
s:
	c = n
	goto d
b:
	goto s
p:
	n = 0
	goto b
q:
	l = *(*int32)(unsafe.Add(b, uint32(g)+12))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if l|base.B2i32(u != 1) != 0 {
		n = l
		goto b
	}
	goto r
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 0
g:
	t = 0
	goto n
i:
	q = d
	goto j
l:
	s = base.B2i32(h != e)
	goto m
}
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, e, i, f, j int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(e)+212))
	f = 0
	m.StepsLeft = a - 1
	Fn3205(m, i, l0, e, l2, 1, c, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, e, i, f, j int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(e)+200))
	f = 0
	m.StepsLeft = a - 1
	Fn3205(m, i, l0, e, l2, 1, c, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, l, n, e, j, o, c, p, q, r, s, k, f int32
	d = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if g == d {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if i == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	e = base.B2i32(l == n)
a:
	if e == 0 {
		f = 1
		goto b
	}
	j = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == l1 {
		f = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p&-1073741824 == 1073741824 {
		goto c
	}
d:
	f = 1
b:
	m.StepsLeft = b
	return f
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if q&64 != 0 {
		goto e
	}
	k = c
f:
	if k == l1 {
		f = j
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	r = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	k = s
	goto f
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	if l2 != 0 {
		d = 8505860
	} else {
		d = 8481296
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8620594, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn4420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, d, g, e, h int32
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	if l1 != c {
		goto c
	}
	e = 1
d:
	m.StepsLeft = a
	return e
c:
	h = *(*int32)(unsafe.Add(f, uint32(c)+8))
	c = h
	goto a
b:
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
	if base.B2i32(b == d)|base.B2i32(l0 == b) != 0 {
		e = base.B2i32(b != d)
		goto d
	}
	g = *(*int32)(unsafe.Add(f, uint32(b)+8))
	b = g
	goto e
}
func Fn4427(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8701494, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, c, f, n, u, o, g, p, d, e, v, q, w, x int32
	var r, h, s, i, j, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k + 44
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	c = *(*int32)(unsafe.Add(a, uint32(t)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|u)<<2)))
	if o == -1 {
		goto a
	}
	g = o + f
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == c {
		i = g
		goto b
	}
	d = g
	e = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(v != n) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != w {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn10583(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		i = d
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == -1 {
		goto a
	}
	h = r + f
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != c {
		d = h
		e = s
		goto d
	}
	i = h
b:
	j = i
e:
	if j == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	m.StepsLeft = b
	return 0
a:
	j = 0
	goto e
f:
	m.StepsLeft = b
	return -1
}
func Fn4448(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, h, i, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
	m.StepsLeft = a - 1
	Fn4449(m, b+8, l0, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if d != 0 {
		h = *(*int32)(unsafe.Add(c, uint32(d)+12))
		i = 0
		*(*uint8)(unsafe.Add(c, uint32(d+h)+16)) = uint8(i)
		j = *(*int32)(unsafe.Add(c, uint32(b)+8))
		e = j
	} else {
		e = 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn4451(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, d, l int32
	_ = h
	m.StepsLeft = a - 1
	c = Fn4448(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c+16, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4460(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j int32
	d = l0
	e = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4459(m, f, g, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = d - 1
	e = e + 4
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, f, j, k, l, n, o, p, g, e, q, r, s, t int32
	var h, u int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	h = l1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	m.StepsLeft = b - 1
	Fn4463(m, l0, h, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if base.B2i32(14 < uint32(f))|base.B2i32(int32(1)<<(uint(f)%32)&30671 == 0) != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn3190(m)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	p = Fn3198(m)
	a = m.M
	b = m.StepsLeft
	e = p
b:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = e
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = t
	goto d
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	e = g
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	e = l
	goto b
g:
	r = *(*int32)(unsafe.Add(a, _consts[106]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto h
e:
	m.StepsLeft = b
	return
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i int32
	m.StepsLeft = a - 1
	c = Fn4446(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4459(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, f, i, j, k, l, n, o, g, e, p, q, r, s int32
	var t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if base.B2i32(14 < uint32(f))|base.B2i32(int32(1)<<(uint(f)%32)&30671 == 0) != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn3190(m)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	o = Fn3198(m)
	a = m.M
	b = m.StepsLeft
	e = o
b:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4463(m, l0, s, t, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	e = g
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	e = k
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn4465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, f, d, g, k, l, n, o, p, q, h, e, r, s, t int32
	var u, i, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	i = l0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	m.StepsLeft = b - 1
	Fn4463(m, 64, i, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 64
	d = c + 12
	if base.I32_popcnt(f) != 1 {
		goto a
	}
	g = base.I32_ctz(f)
	if base.B2i32(14 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&30671 == 0) != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if k != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn3190(m)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	m.StepsLeft = b - 1
	q = Fn3198(m)
	a = m.M
	b = m.StepsLeft
	e = q
b:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = e
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = u
	goto d
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	e = h
	goto b
f:
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	e = n
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto h
e:
	m.StepsLeft = b
	return
}
func Fn4473(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, e, j, k, l int32
	_, _ = g, j
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	g = Fn4444(m, c+8, d, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[110]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn506(m, i, e, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h int32
	d = l2 + l3
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn330(m, l1, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if 4294967293 < uint32(l5-3) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if base.B2i32(e == c)|base.B2i32(0 <= c|e) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8516271, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a
	return 0
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(b, _consts[111])) = 1048576
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn330(m, l1, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if 0 <= c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8474668, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, _consts[111])) = c
	m.StepsLeft = a
	return 0
}
func Fn4487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, g, h, f, i, j int32
	c = l0
	d = l1
	e = l2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[112]))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
			f = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[112]))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(j)
			c = c + 2
			d = d + f
			e = e - f
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn4497(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	if l0 != 0 {
		b = e
	} else {
		b = 2766
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	if l0 != 0 {
		c = f
	} else {
		c = 2765
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	g = *(*int32)(unsafe.Add(a, _consts[116]))
	if l0 != 0 {
		d = g
	} else {
		d = 2767
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	return
}
func Fn4505(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn4956(m)
	b = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 131
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10397548
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	m.StepsLeft = c
	return a
}
func Fn4506(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn4990(m, 44)
	b = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = 131
		*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
		*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10397548
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
		*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
		*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn4526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, p, q, r, c, e, g, s, t, u, h, l, v, w, x, y int32
	var z, d, f, i, A, B, C, j, n, D, o int32
	_ = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&32 != 0 {
		goto c
	}
	if l0 == 12716056 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = D
e:
	m.StepsLeft = b
	return o
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = r
	e = q
	g = p * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != v {
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k & -33
	m.StepsLeft = b
	return c
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if s != 12 {
		h = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		h = c
		goto a
	}
	h = c - 1
a:
	l = 24
	c = h
	e = e + l
	g = g - l
	goto f
d:
	w = 12716056
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	y = *(*int32)(unsafe.Add(a, _consts[119]))
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	d = z
	f = y
	i = x * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		m.StepsLeft = b
		return d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A != 12 {
		j = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if C != 0 {
		j = d
		goto b
	}
	j = d - 1
b:
	n = 24
	d = j
	f = f + n
	i = i - n
	goto h
}
func Fn4564(m *base.Module, l0 int32) {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, h, e int32
	f = *(*int32)(unsafe.Add(c, _consts[5]))
	g = *(*int32)(unsafe.Add(c, _consts[4]))
	b = g
	d = f * 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			h = *(*int32)(unsafe.Add(c, uint32(b)))
			if l0 == h {
				*(*int32)(unsafe.Add(c, uint32(b))) = -1
			} else {
			}
			e = 12
			b = b + e
			d = d - e
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn4576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, h, e, f, c, i, j, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = d + (h|l1)<<2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == -1 {
		goto d
	}
	c = f + d
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l1 == i {
		goto e
	}
a:
	e = c + 12
	goto c
f:
	m.StepsLeft = a
	return g
b:
	goto f
d:
	g = 0
	goto b
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if j == 0 {
		g = c
		goto b
	}
	goto a
	goto a
}
func Fn4587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int64
	var f, g int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn4600(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn670(m)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4607(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j, k int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8389055, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn4608(m, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4609(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn709(m, f, 8389199, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn4610(m, i, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn4611(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8389199, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn4612(m, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4615(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[121]))
	f = *(*int32)(unsafe.Add(b, uint32(c)+24))
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	d = Fn4978(m, (f-int32(uint32(g^-1)>>30)&1)<<4+56)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 0
	e = d + 8
	i = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a - 1
	Fn4356(m, e, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4619(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, e, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn4978(m, (g-int32(uint32(h^-1)>>30)&1)<<4+96)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 48
	base.MemoryFill(m, c, int32(0), d)
	e = c + d
	m.StepsLeft = a - 1
	Fn4356(m, e, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4504(m, c, f, 131, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4640(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[6]))
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
	e = c
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int32)(unsafe.Add(b, _consts[6])) = 0
	goto b
c:
	m.StepsLeft = a - 1
	Fn497(m, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(b, _consts[6]))
		e = g
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn4643(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = e - c
	if c == e {
		g = 64
	} else {
		g = int32(uint32(f) >> 3)
	}
	h = g << 4
	m.StepsLeft = a - 1
	d = Fn4979(m, c, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + f
	m.StepsLeft = a
	return
}
func Fn4646(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c&15<<2)+uint32(_consts[122])))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, h, i, q, j, d, r, s, t, u, f, k, l, v int32
	var n, e, w, x, y, z, g, A int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p == 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 10 {
		goto e
	}
	j = l1
	d = h
f:
	if d == 0 {
		goto g
	}
	if d == 8 {
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn667(m, d)
	a = m.M
	b = m.StepsLeft
	f = u
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 10 {
		goto i
	}
	n = l2
	e = k
j:
	if e == 0 {
		goto k
	}
	if e == 8 {
		goto l
	}
	m.StepsLeft = b - 1
	z = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4472(m, 8455899, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto m
	}
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	d = q
	goto f
g:
	f = 8510066
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = t + 16
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	e = v
	goto j
k:
	g = 8510066
	goto b
l:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = y + 16
	goto b
m:
	m.StepsLeft = b
	return
}
func Fn4700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, e, f int32
	var k, l, c, n, o, d float64
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if g == 5 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4670(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = l
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if i == 5 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn4670(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = o
e:
	if base.F64_lt(c, d) != 0 {
		goto f
	}
	e = 1
g:
	if base.F64_ne(c, d) != 0 {
		goto h
	}
	f = 0
i:
	m.StepsLeft = a
	return f
b:
	k = *(*float64)(unsafe.Add(b, uint32(l0)))
	c = k
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*float64)(unsafe.Add(b, uint32(l1)))
	d = n
	goto e
f:
	e = -1
	goto g
h:
	f = e
	goto i
}
func Fn4716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, c, h, i, j int32
	e = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)+272))
	if f == e {
		goto a
	}
	g = f + 1
	b = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = g - 1
	h = 0
	if c == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)+288))
	j = *(*int32)(unsafe.Add(d, uint32(i+b)))
	if j != l1 {
		g = c
		b = b + 4
		goto b
	}
c:
	m.StepsLeft = a
	return base.B2i32(c != h)
a:
	m.StepsLeft = a
	return 0
}
func Fn4718(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var c, e, a, g, d int32
	c = l0 + 16
	e = *(*int32)(unsafe.Add(f, uint32(l0)+12))
	a = c
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.B2i32(uint32(c+e) <= uint32(a))
	if uint32(c+e) <= uint32(a) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if base.B2i32(uint32((d-123)&255) < 181)|base.B2i32(uint32(d-58) < 7) != 0 {
		goto a
	}
	if 5 < uint32(d-91) {
		a = a + 1
		goto b
	}
a:
	m.StepsLeft = b
	return g
}
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, d, e, f, g int32
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = l1 + b
		if uint32(d) < uint32(l1+l2) {
			e = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
			f = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[17]))))
			*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(f)
			b = b + 1
			continue
		}
		break
		break
	}
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(l0+l2))) = uint8(g)
	m.StepsLeft = a
	return l0
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	s := m.M
	var c, d, e, f, g, j, k, l, h, n, b, i, o, p, q, r int32
	if l0 == l2 {
		goto b
	}
	if uint32(l1) < uint32(l3) {
		goto c
	}
	c = l3
d:
	if uint32(l4) < uint32(c) {
		goto e
	}
	d = c
f:
	e = 0
	if d == e {
		b = e
		goto a
	}
	f = l0
	g = l2
	j = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(s, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(s, uint32(g))))
	if k == l {
		goto h
	}
	b = k - l
a:
	if b != 0 {
		goto i
	}
	if uint32(l4) < uint32(l3) {
		goto j
	}
	i = l3
k:
	if uint32(l1) < uint32(i) {
		goto l
	}
	o = 1
m:
	if uint32(l4) < uint32(l1) {
		goto n
	}
	p = l1
o:
	if p != i {
		goto p
	}
	q = 0
q:
	r = q
r:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a
	return 0
c:
	c = l1
	goto d
e:
	d = l4
	goto f
h:
	h = 1
	n = j - h
	if n != 0 {
		f = f + h
		g = g + h
		j = n
		goto g
	}
	b = e
	goto a
i:
	r = b
	goto r
j:
	i = l4
	goto k
l:
	o = -1
	goto m
n:
	p = l4
	goto o
p:
	q = o
	goto q
}
func Fn4737(m *base.Module, l0 float64) int32 {
	var b, a, c float64
	b = float64(4.294967296e+09)
	a = base.F64_copysign(base.F64_sub(l0, base.F64_mul(base.F64_trunc(base.F64_mul(l0, float64(2.3283064365386963e-10))), b)), l0)
	if base.F64_lt(a, float64(0)) != 0 {
		c = base.F64_add(base.F64_ceil(a), b)
	} else {
		c = a
	}
	return base.I32_trunc_sat_f64_u(c)
}
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, i, d, f, g, j, c, h, k int32
	e = l0 + 16
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	f = d - 1
	g = f + e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if j != 92 {
		d = f
		goto a
	}
	c = g
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return base.B2i32(c != 0)
b:
	c = 0
	goto c
d:
	h = c + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = e + k - h
	goto e
}
func Fn4742(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[123]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[124]))
	if d != 0 {
		goto d
	}
e:
	base.MemoryCopy(m, int32(12715548), l0, int32(56))
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[123])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[124]))
	m.StepsLeft = a - 1
	Fn4975(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[124])) = 0
	goto e
}
func Fn4743(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f int32
	var d int64
	e = 12715604
	base.MemoryCopy(m, l0, e, int32(68))
	c = 0
	*(*int32)(unsafe.Add(b, _consts[125])) = c
	d = 0
	*(*int64)(unsafe.Add(b, _consts[126])) = d
	*(*int64)(unsafe.Add(b, _consts[127])) = d
	*(*uint16)(unsafe.Add(b, _consts[128])) = uint16(c)
	m.StepsLeft = a - 1
	Fn4504(m, 12715628, 8, c, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4745(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	e = 0
	*(*uint8)(unsafe.Add(b, _consts[128])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4746(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[129]))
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
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, _consts[129])) = 0
	goto d
}
func Fn4747(m *base.Module) {
	a := m.M
	var c, d, e, b int32
	_, _, _ = c, d, e
	c = 12715448
	*(*int32)(unsafe.Add(a, _consts[130])) = 0
	*(*int64)(unsafe.Add(a, _consts[131])) = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = 12
	d = 12715740
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = 28
	e = 12715808
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
	*(*int64)(unsafe.Add(a, _consts[137])) = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = 4
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	return
}
func Fn4749(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[109]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(b, _consts[109])) = l0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn4755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f int32
	_ = e
	if l1&64 != 0 {
		b = 8436819
		goto a
	}
	if l1&32 != 0 {
		b = 8436874
		goto a
	}
	if l0&l1&65536 == 0 {
		goto b
	}
	b = 8577692
a:
	d = *(*int32)(unsafe.Add(c, _consts[143]))
	m.StepsLeft = a - 1
	e = Fn506(m, d, b, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return l0 | l1
c:
	m.StepsLeft = a
	return 0
}
func Fn4758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[144])))
	if e == 1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = int32(*(*uint8)(unsafe.Add(b, _consts[145])))
	if f&4 != 0 {
		goto a
	}
	d = 12620696
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	d = c
	goto d
a:
	goto c
e:
	m.StepsLeft = a
	return
}
func Fn4769(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, t, u, g, h, v, o, i, p, c, d, w, q, x, y int32
	var r, j, s, k, e, f, z, A, B, C, D int32
	_ = t
	l = *(*int32)(unsafe.Add(a, _consts[146]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto e
	}
	g = n
f:
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h+(v|g)<<2)))
	if o == -1 {
		goto a
	}
	i = o + h
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if p == l0 {
		k = i
		goto b
	}
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(w != g) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != x {
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn10583(m, d+16, l0+16, q)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		k = c
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == -1 {
		goto a
	}
	j = r + h
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s != l0 {
		c = j
		d = s
		goto g
	}
	k = j
b:
	e = k
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z != 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(C)
d:
	m.StepsLeft = b
	return base.B2i32(e != 0)
e:
	m.StepsLeft = b - 1
	t = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = u
	goto f
a:
	e = 0
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn4781(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var p, x, c, q, d, e, f, g, y, z, r, s, h, A, t, i int32
	var j, k, l, B, C, u, v, n, w, o int32
	p = -1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if x != 3 {
		o = p
		goto a
	}
	c = l0 + 16
	q = 8423612
	if c == q {
		goto d
	}
	d = c
	e = q
	f = 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	g = 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[17]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[17]))))
	if r == s {
		d = d + g
		e = e + g
		f = f - g
		goto e
	}
	h = r - s
b:
	if h == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if A != 3 {
		o = p
		goto a
	}
	t = 8422890
	if c == t {
		goto h
	}
	i = c
	j = t
	k = 3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto j
	}
	l = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[17]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[17]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto i
	}
	n = u - v
c:
	if n != 0 {
		goto k
	}
	w = 1
l:
	o = w
a:
	m.StepsLeft = a
	return o
d:
	h = 0
	goto b
f:
	h = 0
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	n = 0
	goto c
j:
	n = 0
	goto c
k:
	w = -1
	goto l
}
func Fn4805(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[129]))
	if c != 0 {
		d = 16
		e = *(*int32)(unsafe.Add(b, uint32(c)+12))
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a - 1
		g = Fn4856(m, c+d, e, l0+d, f)
		b = m.M
		a = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return g
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&64 == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn4806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, l, u, v, g, h, w, n, i, o, d, e, x, p int32
	var y, z, q, j, r, k, f, A, B, C int32
	_, _, _ = t, u, B
	s = m.G0
	c = s - 16
	m.G0 = c
	t = 12715628
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto d
	}
	g = l
e:
	h = *(*int32)(unsafe.Add(a, _consts[147]))
	w = *(*int32)(unsafe.Add(a, _consts[148]))
	n = *(*int32)(unsafe.Add(a, uint32(h+(w|g)<<2)))
	if n == -1 {
		goto a
	}
	i = n + h
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == l0 {
		k = i
		goto b
	}
	d = i
	e = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(x != g) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != y {
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn10583(m, e+16, l0+16, p)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		k = d
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == -1 {
		goto a
	}
	j = q + h
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r != l0 {
		d = j
		e = r
		goto f
	}
	k = j
b:
	f = k
g:
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	B = Fn4539(m, 12715628, l0, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	u = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = v
	goto e
a:
	f = 0
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A | l1
	goto j
i:
	m.StepsLeft = b
	return
}
func Fn4807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, e, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn4768(m, h)
	b = m.M
	a = m.StepsLeft
	e = i
c:
	if e != 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	l = Fn4863(m, d, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l
b:
	e = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8578686, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4811(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g&64 != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	h = Fn4778(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = c + 16
	m.StepsLeft = a
	return h
}
func Fn4835(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e int32
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint16)(unsafe.Add(d, uint32(b))))
	switch c - 512 {
	case 0, 1, 3:
		goto a
	case 2:
		goto b
	default:
	}
	switch c - 768 {
	case 0, 2:
		goto a
	case 1:
		goto b
	default:
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
b:
	goto d
a:
	e = *(*int32)(unsafe.Add(d, uint32(b)+8))
	b = e
	goto c
}
func Fn4841(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	_, _ = d, i
	c = *(*int32)(unsafe.Add(a, _consts[123]))
	d = 12715576
	e = *(*int32)(unsafe.Add(a, _consts[149]))
	b = c + e*20
	f = *(*int32)(unsafe.Add(a, _consts[150]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[149])) = h
	i = 12715448
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = j - 1
	return
}
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f, d, h, i, j, k int32
	e = 3
	if base.B2i32(l2&e == 0)|base.B2i32(l2 == e) != 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(uint32(c-768) < 3)|base.B2i32(c == 516)|base.B2i32(c == 550) == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g != 4 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	d = Fn4776(m, f, 156, l0, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 4
	*(*uint8)(unsafe.Add(b, uint32(d)+27)) = uint8(i)
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8403208, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return
}
func Fn4857(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, i, j, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d != 0 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	m.StepsLeft = b
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4807(m, d, 8553177)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = i
		goto d
	}
	m.StepsLeft = b
	return
}
func Fn4862(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	e = Fn4811(m, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn4729(m, g, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	m.StepsLeft = a - 1
	j = Fn4811(m, b+8)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4876(m *base.Module) int32 {
	a := m.M
	var b, c, f, e, g, h, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[150]))
	if c == b {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if f&64 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = base.B2i32(h&2 == 0)
a:
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	return base.B2i32(g != 0)
}
func Fn4888(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, e, q, r, i, s, f, g, j, k, l, h, n, o, b int32
	d = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if p != 256 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if q != 64 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if r != 6 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s != 7 {
		b = d
		goto a
	}
	f = i + 16
	g = 8626981
	j = 7
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == l {
		goto c
	}
	o = k - l
d:
	b = base.B2i32(o == 0)
a:
	m.StepsLeft = c
	return b
c:
	h = 1
	n = j - h
	if n != 0 {
		f = f + h
		g = g + h
		j = n
		goto b
	}
	o = 0
	goto d
}
func Fn4898(m *base.Module) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, f, g, h, i, c int32
	e = 0
	b = 12715548
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(b)+4))
	g = *(*int32)(unsafe.Add(d, uint32(f)+4))
	if g&16 != 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(d, uint32(f)+12))
	if h != 0 {
		goto c
	}
	if g&4194304 == 0 {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(b)))
	b = i
	goto b
d:
	m.StepsLeft = a
	return c
a:
	goto d
c:
	c = 1
	goto a
}
func Fn4901(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c == 1 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+25)) = uint8(c)
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if h == 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	m.StepsLeft = a
	return
a:
	d = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+25)) = uint8(d)
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn4862(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn4778(m, l1+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	m.StepsLeft = a
	return
}
func Fn4906(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, c, g, f int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	b = 0
	c = l0 + 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == e {
			break
		}
		g = *(*int32)(unsafe.Add(d, uint32(c)))
		f = int32(*(*uint16)(unsafe.Add(d, uint32(g))))
		if base.B2i32(f == 258)|base.B2i32(f == 549) != 0 {
			break
		}
		b = b + 1
		c = c + 4
		continue
		break
	}
	m.StepsLeft = a
	return base.B2i32(uint32(b) < uint32(e))
}
func Fn4910(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, e, g, b int32
	d = 1
	a = *(*int32)(unsafe.Add(c, _consts[151]))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if f == d {
		return int32(uint32(a&8) >> 3)
	}
	if a&512 != 0 {
		b = d
	} else {
		e = 0
		if a&8192 == e {
			b = e
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)+104))
			b = base.B2i32(g != l1)
		}
	}
	return b
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, l, n, f, g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i == 1 {
		goto b
	}
	g = -1
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return g
b:
	d = c + 8
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn4814(m, d, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	l = Fn4831(m, l0, 123, d, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l2 == 18 {
		goto d
	}
	f = int32(1) << (uint(l2) % 32)
e:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = f
	g = e
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	f = 12
	goto e
}
func Fn4923(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4646(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	_ = h
	d = m.G0
	b = d - 1040
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+1036)) = l2
	if l0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+1036))
	m.StepsLeft = a - 1
	h = Fn10568(m, b, 1024, l1, g)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4927(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(c, uint32(b)+1036))
	m.StepsLeft = a - 1
	Fn4926(m, l1, e)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 1040
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[152])) = uint8(e)
	f = *(*int32)(unsafe.Add(b, _consts[29]))
	if f == 0 {
		goto a
	}
b:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+164)))
	m.G0 = c + 16
	m.StepsLeft = a
	return 0 - i
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4935(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn4941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, c, f, g int32
	d = l1 + 4095
	m.StepsLeft = a - 1
	e = Fn4971(m, l0, int32(uint32(d)>>12))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if e != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		c = i + d&4190208
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if uint32(c) < uint32(f) {
			g = f
		} else {
			g = c
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	} else {
	}
	m.StepsLeft = a
	return e
}
func Fn5001(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, n, o, p, h, q, i, r, j, k, f, s, t, g int32
	var u, v, l, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[153]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+228))
	e = int32(uint32(l0) >> 3)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n&4 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = i + (r|e)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		goto a
	}
	f = k + i
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == s {
		goto g
	}
h:
	j = f + 12
	goto f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	l = u - v
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	w = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn4558(m, w, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10608(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	goto i
a:
	g = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(o) <= uint32(e) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = p + e<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q != 0 {
		g = h
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		g = f
		goto b
	}
	goto h
j:
	m.StepsLeft = b
	return
}
func Fn5004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, j, k, f, d, l int32
	c = *(*int32)(unsafe.Add(b, _consts[153]))
	m.StepsLeft = a - 1
	e = Fn4947(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+232)))
	m.StepsLeft = a - 1
	i = Fn4948(m, c, l0-h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+232)))
	f = i - k<<1
	if uint32(f) < uint32(l1) {
		goto d
	}
	d = l1
e:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn5005(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	d = f
	goto e
f:
	base.MemoryCopy(m, e, l0, d)
	goto g
}
func Fn5021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, h, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 < b) != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(e, _consts[154]))
	m.StepsLeft = a - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1+1)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		d = b
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(e, uint32(l1+c))) = uint8(h)
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, l0, l1)
	goto d
}
func Fn5022(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b, g, c, h, i, f int32
	e = 0
	if l0 == e {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn10596(m, l0)
	d = m.M
	a = m.StepsLeft
	if b < 0 {
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(d, _consts[154]))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, b+1)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if c == 0 {
		f = e
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(d, uint32(b+c))) = uint8(i)
	f = c
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, c, l0, b)
	goto e
}
func Fn5024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, i, d, e, f, g int32
	if l0 != l1 {
		goto a
	}
b:
	g = 0
c:
	m.StepsLeft = a
	return g
a:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	b = l0
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	d = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	e = i - d
	if e != 0 {
		g = e
		goto c
	}
	f = 1
	if d != 0 {
		b = b + f
		c = c + f
		goto f
	}
	goto b
d:
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a
	return 1
}
func Fn5025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, g, e int32
	if l0 == l1 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	b = l0
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	if d != g {
		goto e
	}
	e = 1
	if d != 0 {
		b = b + e
		c = c + e
		goto d
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, f, g, k int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn5056(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = j
f:
	m.StepsLeft = a
	return f
d:
	g = -1
	m.StepsLeft = a - 1
	Fn5062(m, l0, l1, 0, l2, g, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return l2
c:
	f = 0
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	e = -1
	m.StepsLeft = a - 1
	Fn5062(m, l0, l1, 0, c, e, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5081(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c < 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	f = h + c<<3
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(f))) = l1
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e, i int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c)|base.B2i32(l3 < c) != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5056(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = h
f:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn5062(m, l0, l1, 0, l2, l3, -1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return l2
c:
	e = 0
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
	m.StepsLeft = a - 1
	Fn5062(m, l0, l1, 0, d, l3, -1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e, i int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c)|base.B2i32(l3 < c) != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5056(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = h
f:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn5062(m, l0, l1, 0, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return l2
c:
	e = 0
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
	m.StepsLeft = a - 1
	Fn5062(m, l0, l1, 0, d, -1, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, f, j, k, l, n, o, p, g, d int32
	var h int64
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&7 != 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != f {
		goto b
	}
	g = f
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	d = g
a:
	m.StepsLeft = b
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = Fn5021(m, e, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		g = k
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn5127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if e&3 != 0 {
			c = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(d) < uint32(l1) {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - l1
				f = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(l0))) = f + l1
				g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g - l1
				c = l1
			}
		}
	}
	return c
}
func Fn5132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, i, b int32
	c = -1
	if l0 == 0 {
		b = c
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		if g&7 != 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(h-d) < uint32(l1) {
				b = c
			} else {
				e = l1 + d
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
				f = 0
				i = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(f)
				b = f
			}
		}
	}
	return b
}
func Fn5153(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = c - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = 0
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, k, l, n, o, p, c, e, f, g, q, h int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	n = Fn5373(m, l0+108, d, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n & p
a:
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c <= 0 {
		goto b
	}
	e = 1
	f = c - e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != e {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 0
b:
	goto d
e:
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(g+c<<2-8)))
	h = q
	goto g
}
func Fn5241(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, c, i, j, d, e, y, z, k, A, l, n, o, p, q, f int32
	var g, B, C, r, D, s, t, u, v, w, E, F, G, h int32
	_ = E
	x = m.G0
	c = x - 16
	m.G0 = c
	i = 10451324
	j = 8666661
	if l0 != j {
		goto b
	}
c:
	o = 0
d:
	p = o
e:
	if p == 0 {
		h = i
		goto a
	}
	q = 8666261
	if l0 != q {
		goto f
	}
g:
	u = 0
h:
	v = u
i:
	if v == 0 {
		h = i
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	E = Fn5239(m, l0, 3, w, w, c+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = G
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	if l0 == 0 {
		goto k
	}
	d = l0
	e = j
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[156]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[156]))))
	l = z - A
	if l != 0 {
		o = l
		goto d
	}
	n = 1
	if k != 0 {
		d = d + n
		e = e + n
		goto l
	}
	goto c
k:
	p = -1
	goto e
f:
	if l0 == 0 {
		goto m
	}
	f = l0
	g = q
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[156]))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[156]))))
	s = C - D
	if s != 0 {
		u = s
		goto h
	}
	t = 1
	if r != 0 {
		f = f + t
		g = g + t
		goto n
	}
	goto g
m:
	v = -1
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn5245(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o int32
	if l0 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if d&1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	b = m.M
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
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, b, g, c, f int32
	_ = g
	if l3 == 0 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l4))) = e
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		return e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = base.B2i32(d < b)
	if d < b {
		c = d
	} else {
		c = b
	}
	if c != 0 {
		base.MemoryCopy(m, l1, l3, c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	if d < b {
		f = -3
	} else {
		f = b
	}
	return f
}
func Fn5256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var Q, R, w, p, k, q, x, y, S, r, a, c, e, T, z, U int32
	var A, B, l, C, D, s, t, E, F, i, j, G, H, V, W, I int32
	var J, K, L, n, u, o, v, f, g, h, N, O, P int32
	_ = U
	if l3 == 0 {
		goto c
	}
	k = 0
	if base.B2i32(l4 == k)|(base.B2i32(l1 == k)|base.B2i32(l2 == k)) == k {
		goto d
	}
	P = -1
e:
	m.StepsLeft = d
	return P
c:
	Q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(2 <= Q) {
		p = 0
		*(*int32)(unsafe.Add(b, uint32(l2))) = p
		*(*int32)(unsafe.Add(b, uint32(l4))) = p
		m.StepsLeft = d
		return p
	}
	R = 65279
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(R)
	w = 2
	*(*int32)(unsafe.Add(b, uint32(l2))) = w
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	m.StepsLeft = d
	return w
d:
	if l3 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l4)))
	if x <= 0 {
		o = l1
		v = l3
		goto b
	}
	y = x + l3
	S = *(*int32)(unsafe.Add(b, uint32(l2)))
	r = l1 + S&-2
	a = l1
	c = l3
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 0 <= e {
		goto h
	}
	z = e & 255
	if uint32(e) <= 4294967263 {
		goto i
	}
	U = base.B2i32(uint32(e) < 4294967280)
	if uint32(e) < 4294967280 {
		goto j
	}
	A = 65536
k:
	if uint32(e) < 4294967280 {
		goto l
	}
	B = 4
m:
	l = B
	C = A
	D = z & 15
n:
	if y-c < l {
		o = a
		v = c
		goto b
	}
	s = D
	t = 1
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	E = -2
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c+t))))
	if F&192 != 128 {
		f = a
		g = c
		h = E
		goto a
	}
	i = s << 6
	j = i | F&63
	G = t + 1
	if l != G {
		s = j
		t = G
		goto o
	}
	if base.B2i32(uint32(j) < uint32(C))|base.B2i32(1114111 < uint32(i))|base.B2i32(s&67108832 == 864) != 0 {
		f = a
		g = c
		h = E
		goto a
	}
	if uint32(i) <= 65535 {
		goto p
	}
	if r-a < 4 {
		goto q
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(j)
	H = j - 65536
	V = int32(uint32(H) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(V)
	W = int32(uint32(H)>>18) | 216
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(W)
	I = 3
	J = I
	K = int32(uint32(i)>>8)&I | -36
	L = 4
r:
	*(*uint8)(unsafe.Add(b, uint32(a+J))) = uint8(K)
	n = c + l
	u = a + L
s:
	if uint32(n) < uint32(y) {
		a = u
		c = n
		goto g
	}
	o = u
	v = n
b:
	f = o
	g = v
	h = o - l1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f - l1
	N = h
	O = g - l3
t:
	*(*int32)(unsafe.Add(b, uint32(l4))) = O
	P = N
	goto e
f:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	N = q
	O = q
	goto t
h:
	if !(uint32(r) <= uint32(a)) {
		T = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(T)
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(e)
		n = c + 1
		u = a + 2
		goto s
	}
	f = a
	g = c
	h = -3
	goto a
i:
	if !(uint32(e) < 4294967234) {
		l = 2
		C = 128
		D = z & 31
		goto n
	}
	f = a
	g = c
	h = -2
	goto a
j:
	A = 2048
	goto k
l:
	B = 3
	goto m
p:
	if !(uint32(r) <= uint32(a)) {
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(j)
		J = 1
		K = int32(uint32(i) >> 8)
		L = 2
		goto r
	}
	f = a
	g = c
	h = -3
	goto a
q:
	f = a
	g = c
	h = -3
	goto a
}
func Fn5281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l2) < uint32(c) {
		a = l2
	} else {
		a = c
	}
	if a != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		base.MemoryCopy(m, l1, d, a)
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = e + a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f - a
	return a
}
func Fn5309(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f, k, l int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c&512 != 0 {
		goto a
	}
	if c&1024 == 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = j + 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if d < e {
		goto d
	}
	f = e
e:
	m.StepsLeft = a - 1
	k = Fn5260(m, h, i*f, l0+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, _consts[157]))
	if g == 0 {
		goto a
	}
	goto c
d:
	f = d
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn5312(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, j, f, k, l, n, o int32
	_ = k
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto d
	}
	d = -1
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto h
	}
b:
	n = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn5268(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = g
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	k = Fn5267(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5322(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn5323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, e, f int32
	if l0 == 0 {
		m.StepsLeft = b
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		f = 1
	} else {
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn5327(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, d, h, i, j, c, k int32
	if l0 != 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn5484(m, c, c, c, 23, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if e&2 != 0 {
		goto c
	}
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5484(m, d, h, i, 23, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6013(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn5337(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 8)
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
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5022(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return c
}
func Fn5356(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = f
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	c = 0
	goto d
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto i
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto f
g:
	g = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto h
	}
b:
	m.StepsLeft = a
	return
i:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5390(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto g
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5392(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, f, i, j, k, l int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 0 {
		c = d
		goto e
	}
	goto d
f:
	g = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
h:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, i, j, k, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(f == 18)|base.B2i32(l0 == l1) != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g == 18 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	j = Fn5428(m, h, l1, i, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l1
c:
	m.StepsLeft = a
	return 0
}
func Fn5430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, i, j, k, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(f == 18)|base.B2i32(l0 == l1) != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g == 18 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	j = Fn5428(m, h, l1, i, e, l0, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l1
c:
	m.StepsLeft = a
	return 0
}
func Fn5470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn5468(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = h - 2
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	l = Fn5022(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto b
d:
	if f == 14 {
		goto c
	}
	d = e
	goto b
	goto c
}
func Fn5471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, f, i, j, k, l, n, e int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn5429(m, l0, l1, d, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = h - 2
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	l = Fn5022(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto b
d:
	if f == 14 {
		goto c
	}
	e = d
	goto b
	goto c
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn5429(m, l0, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = h - 2
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	l = Fn5022(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto b
d:
	if f == 14 {
		goto c
	}
	d = e
	goto b
	goto c
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	_ = h
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[158]))
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, _consts[159]))
		*(*int32)(unsafe.Add(b, _consts[158])) = f
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	g = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	h = Fn5043(m, g, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l14
	m.StepsLeft = a - 1
	e = Fn5488(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, l14)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, e, b, f, g int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = l14
	m.StepsLeft = a - 1
	f = Fn5487(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, c, l9, l10, l11, l12, c, l13, l14)
	d = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn5512(m *base.Module) int32 {
	b := m.M
	var d, e, a, f, c int32
	_, _ = d, e
	d = 12718004
	e = 12718000
	a = *(*int32)(unsafe.Add(b, _consts[160]))
	f = *(*int32)(unsafe.Add(b, _consts[161]))
	c = a ^ f
	*(*int32)(unsafe.Add(b, _consts[161])) = base.I32_rotl(c, int32(13))
	*(*int32)(unsafe.Add(b, _consts[160])) = c<<9 ^ base.I32_rotl(a, int32(26)) ^ c
	return (a*-957401248 | int32(uint32(a*-1640531525)>>27)) * 5
}
func Fn5566(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, f, h, g, i, e, j, k, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
		if d == 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(d)+4))
			h = *(*int32)(unsafe.Add(c, uint32(f)+4))
			g = h - 2
			if base.B2i32(g == 0)|base.B2i32(g == 16) != 0 {
				b = a
			} else {
				i = *(*int32)(unsafe.Add(c, uint32(d)))
				if l1 == i {
					b = a
				} else {
					if l1 != 0 {
						e = l1
					} else {
						e = f
					}
					j = *(*int32)(unsafe.Add(c, uint32(e)+4))
					if j == 9 {
						b = a
					} else {
						k = *(*int32)(unsafe.Add(c, uint32(e)+24))
						b = k
					}
				}
			}
		}
	}
	return b
}
func Fn5570(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, i, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if e == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if d == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if f != 1 {
		b = a
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	b = i
a:
	return b
b:
	g = *(*int32)(unsafe.Add(c, uint32(e)))
	if d == g {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+44))
	return h
}
func Fn5642(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, h, g, i int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	g = d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	m.StepsLeft = a - 1
	Fn5632(m, l0, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	c = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5632(m, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto f
	}
	g = e
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn5669(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, f, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f != 0 {
		goto i
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5669(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5669(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn5102(m, e, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5102(m, f, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, f, i, c, j, g, h, b int32
	d = -1
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		b = d
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5988(m, l1, 8611803)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if f == 0 {
		b = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5991(m, f, l2, l3, l4)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	switch c {
	case 0:
		goto c
	default:
	case 2:
		b = c
		goto a
	}
	g = 0
	if c <= g {
		goto d
	}
	h = g
e:
	b = h
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
d:
	h = -1
	goto e
}
func Fn5683(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 160)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), int32(160))
	m.StepsLeft = a - 1
	h = Fn5022(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = h
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	m.StepsLeft = a - 1
	Fn5484(m, d, d, d, 18, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, h, e, i, f int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 <= d) == d {
		goto b
	}
	f = d
c:
	m.StepsLeft = a
	return f
b:
	g = *(*int32)(unsafe.Add(c, _consts[154]))
	m.StepsLeft = a - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 160)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	base.MemoryFill(m, b, int32(0), int32(160))
	*(*int32)(unsafe.Add(c, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+88)) = l0
	f = b
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 18, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5757(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, d, h int32
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5484(m, d, d, d, 1, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return
c:
	c = 0
	m.StepsLeft = a - 1
	Fn5484(m, c, c, c, 1, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6013(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var a, f, d, g, h, c, i int32
	a = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(e, uint32(d)+12)) = l2
	m.StepsLeft = b - 1
	g = Fn5487(m, a, a, a, a, a, 1, l0, 3, a, a, a, a, a, a, a, l1, l2)
	e = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	c = 0
	m.StepsLeft = b - 1
	Fn5484(m, c, c, c, 1, c)
	e = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, i, c, j, d int32
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	Fn5484(m, c, c, c, 1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6013(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5782(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, i, f, g, h, a int32
	d = -1
	if l0 == 0 {
		a = d
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		a = d
		goto a
	}
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i != 1 {
		a = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if f == 0 {
		goto b
	}
	h = f
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = h
	a = 1
a:
	return a
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if g == 0 {
		a = e
		goto a
	}
	h = g
	goto c
}
func Fn5784(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = -1
	if l0 == 0 {
		a = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		if d == 0 {
			a = c
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, uint32(d)+4))
			if f != 1 {
				a = e
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
				if g == 0 {
					a = e
				} else {
					*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
					a = 1
				}
			}
		}
	}
	return a
}
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, f, i, g, j, c, k, d int32
	e = 0
	if l2 == e {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	f = Fn5510(m, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	Fn5484(m, c, c, c, 1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6013(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5794(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g int32
	if l0 == 0 {
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		f = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = f - 2
		if base.B2i32(d == 0)|base.B2i32(d == 16) != 0 {
			return c + 1
		}
		return c + 2
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	return g
}
func Fn5795(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, c int32
	d = 0
	if l0 == d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		c = d
		goto a
	}
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		goto d
	}
	b = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 1 {
		goto f
	}
b:
	c = 0
a:
	return c
c:
	return -1
d:
	b = g
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != 0 {
		c = f
		goto a
	}
	goto b
	goto b
}
func Fn5796(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, f, g, b int32
	a = 0
	if l0 == a {
		return -1
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+64))
	if d == 0 {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)+68))
		if e != 0 {
			f = e
		} else {
			f = d
		}
		g = *(*int32)(unsafe.Add(c, uint32(f)+4))
		if base.B2i32(18 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&262556 == 0) != 0 {
			b = a
		} else {
			b = 1
		}
	}
	return b
}
func Fn5802(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = 0
	if l0 == b {
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch e - 2 {
	case 0:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		return base.B2i32(f == 0)
	default:
		c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if c == 0 {
			d = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)+104))
			if h != 1 {
				d = b
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)+100))
				d = i
			}
		}
		return d
	case 2:
		g = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		return base.B2i32(g == 0)
	}
}
func Fn5805(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(c, _consts[154]))
	m.StepsLeft = b - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 40)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	if a != 0 {
		d = 0
		*(*int64)(unsafe.Add(c, uint32(a)+32)) = d
		*(*int64)(unsafe.Add(c, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(c, uint32(a)+16)) = d
		*(*int64)(unsafe.Add(c, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(c, uint32(a))) = d
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn5818(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn5882(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f, k int32
	c = 0
	if l0 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 2
		g = *(*int32)(unsafe.Add(b, uint32(l0)+56))
		*(*int32)(unsafe.Add(b, uint32(l0)+56)) = g + 1
		h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		d = h
		e = i
		f = j
	} else {
		d = c
		e = c
		f = 0
	}
	m.StepsLeft = a - 1
	Fn5484(m, f, d, e, 17, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, e, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn5338(m, l6)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+120))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5892(m, c, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn5922(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f, k int32
	c = 0
	if l0 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
		g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g + 1
		h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		d = h
		e = i
		f = j
	} else {
		d = c
		e = c
		f = 0
	}
	m.StepsLeft = a - 1
	Fn5484(m, f, d, e, 16, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, i, c, n, e, f, g, j, o, k, d, l int32
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if i == 0 {
		goto b
	}
	c = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == l1 {
		goto e
	}
	if e == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	f = e
	g = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if j != o {
		goto i
	}
	k = 1
	if j != 0 {
		f = f + k
		g = g + k
		goto h
	}
	d = 1
a:
	if d == 0 {
		goto c
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		c = l
		goto d
	}
	goto b
e:
	d = 1
	goto a
f:
	d = 0
	goto a
g:
	d = 0
	goto a
i:
	d = 0
	goto a
}
func Fn5955(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, i, f, d, j, k, p, l, q, g, n, o, r, h int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if b == e {
		h = e
		goto a
	}
	if l0 == b {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i&512 != 0 {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i | 512
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d == f {
		g = f
		goto b
	}
	if l0 == d {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j&512 != 0 {
		g = f
		goto b
	}
	k = 512
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j | k
	m.StepsLeft = c - 1
	p = Fn5955(m, l0, d)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = q ^ k
	g = p
b:
	n = g
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	r = *(*int32)(unsafe.Add(a, uint32(o)+48))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = r ^ 512
	h = n
a:
	m.StepsLeft = c
	return h
c:
	m.StepsLeft = c
	return l1
d:
	n = b
	goto e
}
func Fn5961(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, j, r, f, h, s, k, c, t, u, l, v, w, i, n int32
	var o, d, p, e int32
	g = 1
	if l0 == 0 {
		e = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		e = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		e = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 < uint32(r-6) {
		e = 0
		goto a
	}
	f = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		d = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k == 0 {
		d = f
		goto b
	}
	c = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	l = u - 2
	if base.B2i32(l == 0)|base.B2i32(l == 12) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn5954(m, c)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(w == 0)
f:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 7 {
		goto g
	}
	if i == 0 {
		goto c
	}
	d = 0
b:
	p = d
h:
	e = p
a:
	m.StepsLeft = b
	return e
i:
	p = base.B2i32(n != 7)
	goto h
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = base.B2i32(v != 0)
	goto f
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		c = o
		goto d
	}
	goto i
g:
	if i == 0 {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn5984(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)))
		switch d - 1 {
		case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			b = e
		default:
			b = a
		}
	}
	return b
}
func Fn5985(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = c - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a == 0 {
	} else {
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
		*(*int32)(unsafe.Add(b, uint32(a))) = 28
		if l1 == 0 {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
		}
	}
	m.StepsLeft = c
	return a
}
func Fn5986(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = c - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		*(*int32)(unsafe.Add(b, uint32(a))) = 21
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b, f, g, h, c, i, j, k, n, o, l int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(d, uint32(l0)))
	f = 2
	if b == f {
		goto b
	}
	g = 3
c:
	if b == 1 {
		goto d
	}
	h = g
e:
	c = *(*int32)(unsafe.Add(d, uint32(l1)))
	i = 2
	if c == i {
		goto f
	}
	j = 3
g:
	if c == 1 {
		goto h
	}
	k = j
i:
	m.StepsLeft = a - 1
	n = Fn6002(m, b, l0, 0, h, c, l1, 0, k)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto j
	}
	l = n
k:
	m.StepsLeft = a
	return l
a:
	l = -2
	goto k
b:
	g = f
	goto c
d:
	h = 1
	goto e
f:
	j = i
	goto g
h:
	k = 1
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn6045(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, g, d, h, i, j int32
	m.StepsLeft = a - 1
	Fn6010(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, _consts[154]))
	m.StepsLeft = a - 1
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 520)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	base.MemoryFill(m, b, d, int32(520))
	m.StepsLeft = a - 1
	h = Fn6043(m, b, d, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 <= h {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6044(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return b
}
func Fn6046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, f, g, h, i int32
	m.StepsLeft = a - 1
	Fn6010(m)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, _consts[154]))
	m.StepsLeft = a - 1
	b = m.T0[e].(func(*base.Module, int32) int32)(m, 520)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	base.MemoryFill(m, b, int32(0), int32(520))
	m.StepsLeft = a - 1
	g = Fn6043(m, b, l0, l1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 <= g {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6044(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return b
}
func Fn6141(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	_ = f
	d = int32(*(*uint8)(unsafe.Add(b, _consts[162])))
	if d == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6010(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	f = 12486720
	g = *(*int32)(unsafe.Add(b, _consts[163]))
	*(*int32)(unsafe.Add(b, _consts[164])) = g
	*(*int32)(unsafe.Add(b, _consts[163])) = 3027
	c = 0
	m.StepsLeft = a - 1
	Fn4504(m, 12718448, c, c, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 1
		*(*uint8)(unsafe.Add(b, _consts[162])) = uint8(i)
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn6145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if c != 0 {
		goto a
	}
b:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if d != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	i = Fn4562(m, 12710360, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = b
	return i
a:
	*(*int32)(unsafe.Add(a, _consts[158])) = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = 2901
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = 0
	goto b
c:
	m.StepsLeft = b - 1
	Fn4563(m, 12718448)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, _consts[164]))
		*(*int32)(unsafe.Add(a, _consts[163])) = f
		g = 0
		*(*uint8)(unsafe.Add(a, _consts[162])) = uint8(g)
		goto d
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn6155(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _ = e, g
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 9 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto b
c:
	m.StepsLeft = a - 1
	e = Fn6157(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn6158(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
}
func Fn6160(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, e int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[170])))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[172]))
	if c == 0 {
		goto b
	}
	e = c
c:
	m.StepsLeft = a
	return e
a:
	g = *(*int32)(unsafe.Add(b, _consts[171]))
	m.StepsLeft = a - 1
	h = Fn85(m, 12718384, 8403716, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[172])) = d
	e = d
	goto c
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, e, f, c, l, g, n, h, i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	m.StepsLeft = a - 1
	Fn6162(m, 1, 0, l3, l4, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return
	}
	e = *(*int32)(unsafe.Add(b, _consts[173]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(e)+4))
		*(*int32)(unsafe.Add(b, uint32(e+24))) = f
		if f != 0 {
			c = f + 8
		} else {
			c = 0
		}
		if c == 0 {
		} else {
			l = *(*int32)(unsafe.Add(b, uint32(c)+16))
			if l != 0 {
			} else {
				g = 0
				m.StepsLeft = a - 1
				n = Fn10596(m, l0)
				b = m.M
				a = m.StepsLeft
				h = n + 1
				m.StepsLeft = a - 1
				i = Fn10607(m, h)
				b = m.M
				a = m.StepsLeft
				if base.B2i32(i == g)|base.B2i32(h == g) == g {
					base.MemoryCopy(m, i, l0, h)
				} else {
				}
				*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
func Fn6174(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, f, j, g, e, k int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[173]))
	if c != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[174]))
	if j != 0 {
		goto c
	}
	g = 0
d:
	e = g
e:
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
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
g:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(c+24))) = d
	if d != 0 {
		goto h
	}
	f = 0
i:
	e = f
	goto e
h:
	f = d + 8
	goto i
c:
	g = 12717824
	goto d
f:
	m.StepsLeft = a - 1
	Fn6175(m, l1, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	m.StepsLeft = a
	return
}
func Fn6181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn6141(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	g = Fn4536(m, 12718448, f, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
	goto b
}
func Fn6182(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, w, x, y, f, p, z, c, q, A, B, g, h, C, r, i int32
	var s, d, e, D, t, E, F, u, j, v, k, l, G, H, I, n int32
	_, _ = z, A
	o = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w != 8 {
		n = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p != 0 {
		f = p
		goto e
	}
	z = 12718448
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto f
	}
	g = q
g:
	h = *(*int32)(unsafe.Add(a, _consts[175]))
	C = *(*int32)(unsafe.Add(a, _consts[176]))
	r = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if r == -1 {
		goto b
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto c
	}
	d = i
	e = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(D != g) != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != E {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn10583(m, e+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		k = d
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto b
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		d = j
		e = v
		goto h
	}
	k = j
c:
	l = k
i:
	if l == 0 {
		n = o
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	n = H
a:
	m.StepsLeft = b
	return n
f:
	m.StepsLeft = b - 1
	A = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = B
	goto g
b:
	l = 0
	goto i
j:
	m.StepsLeft = b
	return 0
}
func Fn6184(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = f - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return c
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto g
	}
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn6202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, e, f, g int32
	b = l0
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	e = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	if d|e == 0 {
		goto b
	}
	f = 1
	if d == e {
		b = b + f
		c = c + f
		goto a
	}
	if uint32(e) < uint32(d) {
		goto c
	}
	g = -1
d:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
c:
	g = 1
	goto d
}
func Fn6203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, f, g, h, e int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	if f != g {
		goto c
	}
	e = 1
	b = b + e
	c = c + e
	d = d - e
	goto a
d:
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	if uint32(g) < uint32(f) {
		goto e
	}
	h = -1
f:
	goto d
e:
	h = 1
	goto f
}
func Fn6211(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	if uint32(l0) <= 97 {
		goto a
	}
	c = l0
b:
	return c
a:
	if 84 < uint32(l0) {
		goto c
	}
	if 71 < uint32(l0) {
		goto d
	}
	if 58 < uint32(l0) {
		goto e
	}
	a = 46
	if uint32(l0) < uint32(a) {
		goto f
	}
	b = a
g:
	c = b
	goto b
c:
	return 85
d:
	return 72
e:
	return 59
f:
	b = 33
	goto g
}
func Fn6248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, e, b, g, h int32
	f = 1
	if uint32(l0) <= uint32(f) {
		d = f
	} else {
		d = l0
	}
	if 65535 <= uint32(d) {
		e = 65535
	} else {
		e = d
	}
	m.StepsLeft = a - 1
	b = Fn6196(m, e<<3+56, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if b != 0 {
		h = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+49)) = uint8(h)
		*(*uint16)(unsafe.Add(c, uint32(b)+50)) = uint16(e)
		*(*int64)(unsafe.Add(c, uint32(b)+24)) = 0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn6250(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto e
	}
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if g&1 != 0 {
		goto g
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, h, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6259(m *base.Module, l0 int32) {
	c := m.M
	var b, a int32
	if l0 != -36 {
		if l0 == -47 {
			a = 2
		} else {
			if l0 != -53 {
				if uint32(l0+23) < 21 {
					b = 4
				} else {
					b = 1
				}
				a = b
			} else {
				a = 3
			}
		}
	} else {
		a = 5
	}
	*(*int32)(unsafe.Add(c, _consts[177])) = a
	return
}
func Fn6267(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = 1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b - 1
	e = Fn4510(m, a+16, a)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(c, uint32(l0))) = e
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn6268(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 6
	e = *(*int32)(unsafe.Add(b, _consts[15]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	m.StepsLeft = c - 1
	f = Fn4510(m, a+16, a)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn6269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	_ = d
	if l3 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4536(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		goto a
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+9)))
	if h == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	d = Fn4537(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[6]))
	if f != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6257(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = h + 1
	m.StepsLeft = a - 1
	i = Fn6275(m, c, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = k - 1
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn6300(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, h, f, i, j int32
	d = l1
	e = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	f = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = d - 1
	e = e + 4
	goto c
b:
	m.StepsLeft = a
	return
}
func Fn6327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(b != 31153)&base.B2i32(b != 7247) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l1 != 0 {
		goto b
	}
c:
	if c == -4 {
		goto d
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
d:
	return
}
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[178]))
	if e == 0 {
		goto c
	}
d:
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[179])) = uint8(f)
	m.StepsLeft = a - 1
	c = Fn1319(m, l0, l1, 3114, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return c
c:
	if l2 != 0 {
		goto f
	}
	d = 16384
g:
	*(*int32)(unsafe.Add(b, _consts[178])) = d
	goto d
f:
	d = l2
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn6354(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1325(m, c, h, 3115)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6404(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var g, c, h, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = g
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		if h != 0 {
			break
		}
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		if uint32(d) < 2 {
			break
		}
		e = 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = d - e
		f = c + e
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
		c = f
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn6405(m *base.Module, l0 int32) {
	b := m.StepsLeft
	c := m.M
	var d, e, f, a, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(c, uint32(l0)))
		a = d - 1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = int32(*(*uint8)(unsafe.Add(c, uint32(a+(e+f)))))
			if g|base.B2i32(a == -1) != 0 {
				break
			}
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
			a = a - 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn6415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = 100
	c = base.I32_div_u_s(l0, b)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0-c*b)+uint32(_consts[180]))))
	e = 4
	f = 3855
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = (d<<(uint(e)%32)|d)&f<<16 | (g<<(uint(e)%32)|g)&f
	return
}
func Fn6419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	p := m.M
	var b, c, d, e, f, g, h, i, j, q, k, l, n, o int32
	if l1 != 4 {
		c = l0
		e = l1
		g = 1
		i = 0
		b = c
		d = e
		f = g
		h = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				o = h
				break
			}
			j = 1
			q = int32(*(*int8)(unsafe.Add(p, uint32(b))))
			c = b - j
			e = d - j
			g = f * 10
			i = f*q + h
			b = c
			d = e
			f = g
			h = i
			continue
			break
		}
	} else {
		k = *(*int32)(unsafe.Add(p, uint32(l0-3)))
		l = 983055
		n = int32(uint32(k)>>8)&l + k&l*10
		o = n&255*100 + int32(uint32(n)>>16)
	}
	m.StepsLeft = a
	return o
}
func Fn6422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	c := m.M
	var b, d, e, f, g, h, i int32
	b = l0
	d = l1 - 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			e = b + 4
			f = *(*int32)(unsafe.Add(c, uint32(b)))
			g = 10000
			h = base.I32_div_u_s(f, g)
			i = *(*int32)(unsafe.Add(c, uint32(e)))
			*(*int32)(unsafe.Add(c, uint32(e))) = h + i
			*(*int32)(unsafe.Add(c, uint32(b))) = f - h*g
			b = e
			d = d - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn6441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn6465(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	_ = e
	if l0 == 4 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn679(m, l1, 8578576, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[181]))
	c = 0
	m.StepsLeft = a - 1
	e = Fn527(m, d, c, 8481742, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4474(m, 8578576, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f-8)))
	m.StepsLeft = a - 1
	h = Fn6438(m, g, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[182]))
	m.StepsLeft = a - 1
	c = Fn6441(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c-12))) = 0
	*(*int32)(unsafe.Add(b, uint32(c-8))) = h
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6517(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	d = 8443007
c:
	k = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	l = Fn5452(m, l1, c, d, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a - 1
	f = Fn6522(m, l0, 8443007, 5, 8680781, 29)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l2)+12))
		c = f
		d = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, e, j, f, g, h, k, o, l, c, n, p, d int32
	i = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l1 == e {
		goto c
	}
	if e&1 != 0 {
		goto d
	}
	j = e
e:
	if j != 0 {
		d = i
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f == l1 {
		goto f
	}
	if f == 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	g = f
	h = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if k != o {
		goto j
	}
	l = 1
	if k != 0 {
		g = g + l
		h = h + l
		goto i
	}
	c = 1
a:
	if c == 0 {
		d = i
		goto b
	}
	n = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if p != 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
	d = n
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 1
d:
	j = 0
	goto e
f:
	c = 1
	goto a
g:
	c = 0
	goto a
h:
	c = 0
	goto a
j:
	c = 0
	goto a
}
func Fn6563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, h, a, i, f, g, j, k, e int32
	d = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	if l1 < d {
		e = d
		goto a
	}
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = i
c:
	if f <= l1 {
		e = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = g
	m.StepsLeft = b - 1
	Fn5115(m, l0, 3213, a+4)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(c, uint32(a)+12))
	e = k
a:
	m.G0 = a + 16
	m.StepsLeft = b
	return e
b:
	f = -1
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn6574(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o int32
	_ = j
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(d)))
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
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	g = Fn6184(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	j = Fn6158(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, l0-72)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	m.StepsLeft = a - 1
	Fn4930(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6186(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6588(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, e, k int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	c = l0 + 16
	h = *(*int32)(unsafe.Add(b, _consts[183]))
	m.StepsLeft = a - 1
	i = Fn10591(m, c, h)
	b = m.M
	a = m.StepsLeft
	d = i + c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j != 0 {
		goto b
	}
	e = 0
c:
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6547(m, 5, 8568413, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn6547(m, 12, 8502396, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
e:
	m.StepsLeft = a
	return 0
b:
	e = d
	goto c
d:
	m.StepsLeft = a
	return 1
}
func Fn6598(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, c, F, o, d, z, h, G, i, p, H, I, j, q, J, K int32
	var A, k, e, f, r, L, B, l, s, N, O, n, t, P, Q, g int32
	var u, v, C, R, S, w, x, D, T, U, y int32
	E = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = E - 72
	m.StepsLeft = a - 1
	Fn6578(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	o = l0 + 72
	d = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(d) < uint32(z) {
		goto i
	}
	h = d
j:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if G&4 != 0 {
		goto k
	}
	j = d
	q = d*24 + 8
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		k = h
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J+q))))
	if K != 0 {
		A = j
		goto c
	}
	j = j + 1
	q = q + 24
	goto l
h:
	m.StepsLeft = a
	return
m:
	if d != k {
		goto n
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(f) < uint32(e) {
		goto o
	}
	r = f
p:
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	B = L & 4
	if B != 0 {
		goto q
	}
	n = f
	t = f*24 + 8
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == r {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P+t))))
	if Q != 0 {
		g = n
		goto d
	}
	n = n + 1
	t = t + 24
	goto r
i:
	h = z
	goto j
a:
	goto m
c:
	k = A
	goto a
k:
	i = d
	p = d<<4 | 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		k = h
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H+p))))
	if I != 0 {
		A = i
		goto c
	}
	i = i + 1
	p = p + 16
	goto s
n:
	*(*int32)(unsafe.Add(b, uint32(o))) = k
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
o:
	r = e
	goto p
b:
	goto e
d:
	if uint32(e) <= uint32(g) {
		goto b
	}
	if B != 0 {
		goto t
	}
	w = g
	x = g*24 + 32
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == e-1 {
		goto f
	}
	D = w + 1
	T = *(*int32)(unsafe.Add(b, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T+x))))
	if U == 0 {
		w = D
		x = x + 24
		goto u
	}
	y = D
g:
	*(*int32)(unsafe.Add(b, uint32(o))) = y
	goto e
q:
	l = f
	s = f<<4 | 8
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == r {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N+s))))
	if O != 0 {
		g = l
		goto d
	}
	l = l + 1
	s = s + 16
	goto v
f:
	y = e
	goto g
t:
	u = g
	v = g<<4 + 24
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == e-1 {
		goto f
	}
	C = u + 1
	R = *(*int32)(unsafe.Add(b, uint32(c)+16))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(R+v))))
	if S == 0 {
		u = C
		v = v + 16
		goto w
	}
	y = C
	goto g
}
func Fn6604(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, f, g, k, b, e, h, i, j int32
	d = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f == d {
		b = d
	} else {
		g = *(*int32)(unsafe.Add(c, uint32(f)))
		if g == 0 {
			b = d
		} else {
			k = *(*int32)(unsafe.Add(c, uint32(g)))
			b = k
		}
	}
	if b == 0 {
		j = 0
	} else {
		e = 0
		h = b + 44
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(c, uint32(h)))
			if i == 0 {
				j = e
				break
			}
			e = e + 1
			h = i + 24
			continue
			break
		}
	}
	m.StepsLeft = a
	return j
}
func Fn6605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, n, d, i, e, j, f, k, l, o int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == c {
		d = c
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(g)))
		if h == 0 {
			d = c
		} else {
			n = *(*int32)(unsafe.Add(b, uint32(h)))
			d = n
		}
	}
	i = 0
	if base.B2i32(d == i)|base.B2i32(l1 < i) != 0 {
		l = c
	} else {
		e = l1
		j = d + 44
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(j)))
			k = 0
			if base.B2i32(f == k)|base.B2i32(e <= k) != 0 {
				l = f
				break
			}
			e = e - 1
			j = f + 24
			continue
			break
		}
	}
	m.StepsLeft = a - 1
	Fn6606(m, l0, l, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, e, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		e = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		e = f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	k = Fn7630(m, c, e, g, h, i, l1, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n + 1
	m.StepsLeft = b
	return
}
func Fn6626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, k, i, e, j, l, f, n, o, p, q, r, g, s int32
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == d {
		g = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6563(m, h, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		g = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
	if i == e {
		f = e
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		f = e
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(j)))
	f = l
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	q = Fn6562(m, f, n, o, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
a:
	m.StepsLeft = a - 1
	Fn6606(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6628(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, j, c, k, l, n, e, f, o, p, i int32
	_ = l
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == d {
		c = d
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(g)))
		if h == 0 {
			c = d
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(h)))
			c = j
		}
	}
	if c == 0 {
		i = d
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if k == 5 {
			m.StepsLeft = a - 1
			l = Fn6550(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		n = *(*int32)(unsafe.Add(b, uint32(c)+12))
		e = n
		f = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if e == 0 {
				i = f
				break
			}
			o = *(*int32)(unsafe.Add(b, uint32(e)+4))
			p = *(*int32)(unsafe.Add(b, uint32(e)+24))
			e = p
			f = f + base.B2i32(o == 1)
			continue
			break
		}
	}
	m.StepsLeft = a
	return i
}
func Fn6630(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var d, g, e, f, c, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = g + 12
b:
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h != 1 {
		f = c + 24
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	e = d + 24
	goto b
}
func Fn6636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, q, r, c, h, f, s, t, u, v, l, w, x, i, y, z int32
	var A, e, B, C, j, D, E, F, G, H, n, I, d, o, p, J int32
	var K, L, N, O, P, Q, R, S, T, g int32
	var U int64
	k = 0
	q = *(*int32)(unsafe.Add(b, _consts[184]))
	m.StepsLeft = a - 1
	r = Fn6526(m, l1, q)
	b = m.M
	a = m.StepsLeft
	if r == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	h = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	switch h - 2 {
	case 0:
		goto f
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
	default:
	}
b:
	d = 0
a:
	o = d
m:
	if o != 0 {
		g = k
		goto c
	}
	p = -1
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 8680981, 2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		g = p
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn6635(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if O != 0 {
		g = p
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, 8664280, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	g = S
c:
	m.StepsLeft = a
	return g
e:
	o = 1
	goto m
n:
	n = 1
	m.StepsLeft = a - 1
	I = Fn10583(m, c, 8502467, h+n)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		d = n
		goto a
	}
	goto b
k:
	U = *(*int64)(unsafe.Add(b, uint32(c)))
	if U == 28268948331128674 {
		goto e
	}
	goto b
l:
	m.StepsLeft = a - 1
	H = Fn10583(m, c, 8411516, 9)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto e
	}
	goto b
j:
	m.StepsLeft = a - 1
	G = Fn10583(m, c, 8565864, 7)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto n
	}
	goto e
i:
	e = 1
	m.StepsLeft = a - 1
	B = Fn10583(m, c, 8597037, 6)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn10583(m, c, 8404315, 6)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		d = e
		goto a
	}
	j = h + 1
	m.StepsLeft = a - 1
	D = Fn10583(m, c, 8515311, j)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn10583(m, c, 8551950, j)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn10583(m, c, 8507108, j)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto b
	}
	d = e
	goto a
g:
	i = 1
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	if y == 7106403 {
		d = i
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	if z == 6778217 {
		d = i
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if A != 7496311 {
		goto b
	}
	d = i
	goto a
f:
	l = 1
	m.StepsLeft = a - 1
	w = Fn10583(m, c, 8475739, 3)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		d = l
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn10583(m, c, 8468117, 3)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto b
	}
	d = l
	goto a
h:
	f = 1
	m.StepsLeft = a - 1
	s = Fn10583(m, c, 8612940, 5)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn10583(m, c, 8543029, 5)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn10583(m, c, 8514534, 5)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn10583(m, c, 8609020, 5)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		goto b
	}
	d = f
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn6641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, p, q, d, l, n, e, f, g, c, o, h, i, j int32
	k = 1
	if l0 == l1 {
		j = k
		goto a
	}
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(d == 0)|base.B2i32(d != l) != 0 {
		h = d
		i = l
		goto b
	}
	n = 1
	e = l0 + n
	f = l1 + n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if c == 0 {
		h = c
		i = g
		goto b
	}
	o = 1
	if c == g {
		e = e + o
		f = f + o
		goto e
	}
	h = c
	i = g
b:
	j = base.B2i32(h-i == 0)
a:
	m.StepsLeft = a
	return j
c:
	if l1 == 0 {
		j = k
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a
	return base.B2i32(p == 0)
d:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	m.StepsLeft = a
	return base.B2i32(q == 0)
}
func Fn6642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	k = Fn5291(m, l0, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.StepsLeft = a
	return c
c:
	e = -1
	m.StepsLeft = a - 1
	f = Fn5291(m, l0, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		c = e
		goto b
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn6648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, c, d, e, h, i int32
	m.StepsLeft = a - 1
	f = Fn5260(m, l0, 1, 8761975)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto b
	}
	b = 0
	if b < l1 {
		goto c
	}
	c = b
d:
	d = c + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d - 1
	if e == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn5260(m, l0, 2, 8724178)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 <= h {
		d = e
		goto e
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
c:
	c = l1
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn6649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, h, e, f, g int32
	b = l0
	c = l1
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			h = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
			e = (d + h) * 1025
			f = 1
			b = b + f
			c = c - f
			d = int32(uint32(e)>>6) ^ e
			continue
		}
		break
		break
	}
	g = d * 9
	m.StepsLeft = a
	return (int32(uint32(g)>>11) ^ g) * 32769
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e int32
	if uint32(l3) < 17 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn2358(m, f, l3+1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 2
a:
	if l3 != 0 {
		goto d
	}
e:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l3))) = uint8(e)
	m.StepsLeft = a
	return e
b:
	d = l1
	goto a
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, d, l2, l3)
	goto e
}
func Fn6651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, i, j, e, f, g int32
	b = l0
	c = l1
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			j = int32(*(*uint8)(unsafe.Add(h, uint32(i)+uint32(_consts[82]))))
			e = (d + j) * 1025
			f = 1
			b = b + f
			c = c - f
			d = int32(uint32(e)>>6) ^ e
			continue
		}
		break
		break
	}
	g = d * 9
	m.StepsLeft = a
	return (int32(uint32(g)>>11) ^ g) * 32769
}
func Fn6656(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, k, l, d, n, o int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn2344(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = Fn2357(m, h, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	m.StepsLeft = a - 1
	n = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	k = Fn2325(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto d
}
func Fn6660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, p, i, q, r, c, g, j, k, s, t, d, u int32
	var v, e, w, h int32
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(l2 == f) != 0 {
		h = f
		goto a
	}
	l = 10611376
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[82]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[82]))))
	q = *(*int32)(unsafe.Add(b, _consts[185]))
	r = base.I32_rem_u_s(o*(i*i)+l2, q)
	c = r<<4 + 10611392
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == g {
		d = g
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l2 == k {
		goto d
	}
	if uint32(l2) < uint32(k) {
		d = g
		goto b
	}
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = l + t<<4
	goto c
a:
	m.StepsLeft = a
	return h
f:
	if d != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, _consts[186]))
	m.StepsLeft = a - 1
	e = Fn6657(m, l0, v, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if uint32(e) < 9 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = e
	h = e
	goto a
b:
	goto f
d:
	m.StepsLeft = a - 1
	s = Fn2579(m, j, l1, l2)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto e
	}
	d = c
	goto b
g:
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a
	return u
h:
	m.StepsLeft = a
	return 0
}
func Fn6663(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g, h, i, j, k, l int32
	_, _ = h, k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6700(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 0 {
		goto e
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)+84))
	m.StepsLeft = a - 1
	k = Fn2361(m, j, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)+88))
	m.StepsLeft = a - 1
	h = Fn2361(m, g, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, p, i, q, r, c, g, j, k, s, t, d, u int32
	var v, e, w, h int32
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(l2 == f) != 0 {
		h = f
		goto a
	}
	l = 10612480
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[82]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[82]))))
	q = *(*int32)(unsafe.Add(b, _consts[187]))
	r = base.I32_rem_u_s(o*(i*i)+l2, q)
	c = r<<4 + 10612496
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == g {
		d = g
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l2 == k {
		goto d
	}
	if uint32(l2) < uint32(k) {
		d = g
		goto b
	}
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = l + t<<4
	goto c
a:
	m.StepsLeft = a
	return h
f:
	if d != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, _consts[186]))
	m.StepsLeft = a - 1
	e = Fn6657(m, l0, v, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if e == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = e
	h = e
	goto a
b:
	goto f
d:
	m.StepsLeft = a - 1
	s = Fn2579(m, j, l1, l2)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto e
	}
	d = c
	goto b
g:
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a
	return u
h:
	m.StepsLeft = a
	return 0
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, g, p, q, c, f, h, i, r, s, d, t, u int32
	var e, v, j int32
	k = 10614608
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[82]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[82]))))
	p = *(*int32)(unsafe.Add(b, _consts[188]))
	q = base.I32_rem_u_s(n*(g*g)+l2, p)
	c = q<<4 + 10614624
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == f {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l2 == i {
		goto c
	}
	if uint32(l2) < uint32(i) {
		d = f
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = k + s<<4
	goto b
e:
	if d != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, _consts[186]))
	m.StepsLeft = a - 1
	e = Fn6657(m, l0, u, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = a
	return j
a:
	goto e
c:
	m.StepsLeft = a - 1
	r = Fn2579(m, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto d
	}
	d = c
	goto a
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a
	return t
g:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = e
	j = e
	goto i
}
func Fn6687(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	var j, k int64
	e = m.G0
	c = e - 16
	m.G0 = c
	j = *(*int64)(unsafe.Add(b, uint32(l0)+56))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	*(*int64)(unsafe.Add(b, uint32(c))) = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(f)+88))
	m.StepsLeft = a - 1
	Fn6700(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2570(m, c+8, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2570(m, c, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2359(m, e, 52)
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
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn6699(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	d = c
f:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	k = *(*int32)(unsafe.Add(b, uint32(j)+76))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto f
}
func Fn6703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	return
}
func Fn6705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
}
func Fn6706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, k, l, e, n, o int32
	_ = n
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if c != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e != 0 {
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6707(m, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6704(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	goto a
h:
	m.StepsLeft = b - 1
	n = m.T0[e].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	m.StepsLeft = a - 1
	c = Fn2345(m, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		if d == 0 {
			*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c
		} else {
			*(*int32)(unsafe.Add(b, uint32(d)+28)) = c
			f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
			*(*int32)(unsafe.Add(b, uint32(c)+32)) = f
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, e int32
	_ = h
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = f - g
	m.StepsLeft = a - 1
	h = Fn2567(m, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d == 0 {
		m.StepsLeft = a
		return 2
	}
	if c != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		base.MemoryCopy(m, d, j, c)
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(k+c))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c
	m.StepsLeft = a
	return e
}
func Fn6738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, d, i, e, j, f, k, l, n, o int32
	base.MemoryCopy(m, l1, l0, int32(48))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = c + h
		if uint32(g) <= uint32(d) {
			break
		}
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		e = i - 9
		if base.B2i32(23 < uint32(e))|base.B2i32(int32(1)<<(uint(e)%32)&8388627 == 0) != 0 {
			break
		}
		c = c + 1
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if l == f {
			base.MemoryFill(m, l1, int32(0), int32(48))
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
			o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, h, c, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(e) < uint32(d+l2) {
		goto a
	}
	c = d
b:
	if l2 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = l2 + c
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a - 1
	f = Fn6748(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	c = h
	goto b
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, l1, l2)
	goto d
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if b == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3454
	return l1
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d|32 == 120 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3470
	c = l1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	e = Fn6743(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3469
	m.StepsLeft = a
	return l1 + 1
c:
	m.StepsLeft = a
	return 0
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d == 45 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6743(m, l0, 8686459, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6730(m, g, l1, 18)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3453
	c = l1
d:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3472
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
c:
	c = l2
	goto d
}
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b != 33 {
		if b != 47 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 3490
			return l1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3492
		return l1 + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3493
	return l1 + 1
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d == 45 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn6743(m, l0, 8686458, 2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3490
	c = l1
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	e = Fn6743(m, l0, 8686454, 3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3496
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 47 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3499
		return l1 + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[189])))
	if c != 255 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3500
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d - e
		return l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3498
	return l1
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	f = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[189])))
	if f != 255 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		*(*int32)(unsafe.Add(b, uint32(l0)+100)) = g - h + 1
		c = 3508
	} else {
		c = 3503
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	i = Fn6743(m, l0, 8683458, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if i != 0 {
		d = l2
	} else {
		d = l1
	}
	m.StepsLeft = a
	return d
}
func Fn6841(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, e, f, j, k int32
	_, _ = g, j
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if d != 0 {
		goto b
	}
	e = c
c:
	f = e - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+144)) = f
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6842(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = Fn6841(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+140)) = 0
		i = *(*int32)(unsafe.Add(b, uint32(l0)+144))
		e = i
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn6844(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, e, h, k, i, j, l, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e == 1 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	j = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = l
a:
	return c
b:
	h = f
	goto c
d:
	if e == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(k+e<<2-4)))
	if i == 0 {
		c = b
		goto a
	}
	j = i
	goto e
}
func Fn6846(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, c, j, k, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if e != 0 {
		goto b
	}
	c = d
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if j&2 != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6730(m, f, g, 8)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		c = i
		goto c
	}
e:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6730(m, k, l, 10)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn6848(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var d, i, j, e, c, f, g, h, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = d
	c = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(j+g<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k != l1 {
		e = f
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l != 2 {
		e = f
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, h, i, g, d, e, f, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	g = c
	d = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i+f<<2)))
	if j != l1 {
		g = e
		d = f
		goto b
	}
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f + 1
a:
	m.StepsLeft = b
	return
}
func Fn6854(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var c, h, i, e, d, f, g, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = c
	d = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i+g<<2)))
	if j != 12719044 {
		e = f
		d = g
		goto b
	}
	goto a
	goto a
}
func Fn6896(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, f, g, h, i, c, j, k, l, n int32
	d = 10778128
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d+4)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if uint32(f) <= uint32(g) {
		goto d
	}
e:
	d = d + 8
	e = e + 1
	goto c
f:
	m.StepsLeft = a
	return base.B2i32(uint32(e) < 2)
a:
	goto f
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != f {
		goto h
	}
b:
	if uint32(f) <= uint32(c) {
		goto a
	}
	goto e
h:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h+c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[82]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i+c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[82]))))
	if k == n {
		c = c + 1
		goto g
	}
	goto b
	goto b
}
func Fn6897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
	_ = l
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = *(*int32)(unsafe.Add(b, uint32(e+f<<2-4)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g == 161 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	i = Fn6898(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return i
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	l = Fn2339(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 1
a:
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 4 {
		goto d
	}
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn2364(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h - i
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn6916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h int32
	m.StepsLeft = b - 1
	c = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(g))) = 3512
		h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3527
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn6928(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, e, i, j, k, l int32
	_ = i
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn6841(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if d == 0 {
		goto b
	}
	e = d - 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6901(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	k = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn6933(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b, i, j, k int32
	if l0 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn2324(m, 1, 152)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	m.StepsLeft = a - 1
	e = Fn2359(m, d, 152)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn6694(m, b, l0, 3540, 3541, 3542, 1, 2)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6696(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return b
}
func Fn6935(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i int32
	_ = g
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l0 == f {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn6696(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if d == 0 {
		goto a
	}
	e = d - 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6928(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn6939(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, f, g, h, i, j, k, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 1 {
		goto a
	}
	d = 10
b:
	m.StepsLeft = c
	return d
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	g = Fn6930(m, f)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(i)+48)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
		k = *(*int32)(unsafe.Add(a, uint32(b)+24))
		d = k
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, e, i, f, j, k, l, n, o, d int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if g != 3 {
		d = 10
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	e = Fn6929(m, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	f = 0
	if e == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn6689(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 4
	m.StepsLeft = a - 1
	Fn6932(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = o
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g, h, i int32
	m.StepsLeft = a - 1
	b = Fn7654(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	m.StepsLeft = a - 1
	d = Fn6943(m, f, b, b, l2, l3, 0, l4)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = b
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 4
c:
	m.StepsLeft = a - 1
	Fn6543(m, l4, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5402(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
}
func Fn6946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, h, c, i, e, j, k, g int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6947(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return -1
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if k&64 != 0 {
		goto f
	}
	g = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = a
	return 0
f:
	g = 6
	goto g
}
func Fn6952(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, o, p, q, r, d, j, k, l, n, s int32
	var t int32
	_, _, _ = o, q, s
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	g = 0
	if g < f {
		goto d
	}
	h = g
e:
	i = h
f:
	m.StepsLeft = a - 1
	o = Fn6116(m, l1, c, i, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6116(m, l1, 8665135, 1, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	k = 0
	if k < j {
		goto h
	}
	l = k
i:
	n = l
j:
	m.StepsLeft = a - 1
	s = Fn6116(m, l1, d, n, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = 0
	goto f
d:
	h = f
	goto e
a:
	m.StepsLeft = a
	return
g:
	n = 0
	goto j
h:
	l = j
	goto i
}
func Fn6957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, i, f int32
	d = l1
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn2345(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if e != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i == 1 {
		goto f
	}
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	goto e
f:
	f = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if f != 0 {
		d = f
		e = c
		goto b
	}
	goto a
	goto a
}
func Fn6958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, i, g, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3546
	e = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if f != 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a
	return 0
}
func Fn6966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e, f, g, h, i int32
	b = l0
	c = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
		f = int32(*(*uint8)(unsafe.Add(d, uint32(e)+uint32(_consts[17]))))
		g = 0
		h = int32(*(*int8)(unsafe.Add(d, uint32(c))))
		if base.B2i32(e == g)|base.B2i32(f != h) == g {
			i = 1
			b = b + i
			c = c + i
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return base.B2i32(h == f)
}
func Fn6985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, e, c, i, f, d, j, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 8 {
		goto b
	}
	f = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if d == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if j != 1 {
		f = d
		goto c
	}
	g = d
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	e = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if i != 1 {
		e = c
		goto e
	}
	g = c
	goto d
}
func Fn6987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, c, h, s, i, d, t, j, e, u, k, f, v, l, n int32
	var o, p, w, x, q, y, z, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = r + 24
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 8 {
		goto b
	}
	j = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if e == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u != 1 {
		j = e
		goto c
	}
	k = e
d:
	f = k
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3546
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return A
a:
	f = 0
	goto e
b:
	i = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if d == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t != 1 {
		i = d
		goto g
	}
	k = d
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if n != 0 {
		goto h
	}
	o = 3547
i:
	if n != 0 {
		goto j
	}
	p = 3548
k:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	x = Fn6980(m, w, v)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto l
	}
	q = p
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b
	return y
h:
	o = 3557
	goto i
j:
	p = 3556
	goto k
l:
	q = o
	goto m
}
func Fn7032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+40))
		if d != 0 {
			*(*int32)(unsafe.Add(a, uint32(d)+44)) = l1
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b
		e = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	return
}
func Fn7034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn7052(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if i != 12 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j != 124 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn7053(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn7035(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+52))
	m.StepsLeft = a
	return h
}
func Fn7036(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = b & -512
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		c = e | (b&511 + 1)
		goto a
	}
	if uint32(b) < 512 {
		c = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 1 {
		goto b
	}
	c = e | 1
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
b:
	return
}
func Fn7040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	} else {
	}
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == e {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == g {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	} else {
	}
	return
}
func Fn7045(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o int32
	_, _, _ = g, j, n
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	g = Fn2361(m, f, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	j = Fn2361(m, i, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	n = Fn2361(m, l, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = c - 52
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(d) <= uint32(e) {
		*(*int32)(unsafe.Add(b, uint32(c-48))) = 3609
		m.StepsLeft = a
		return l1
	}
	f = *(*int32)(unsafe.Add(b, uint32(c-44)))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return g
}
func Fn7063(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, f, i, g, c, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = h - d
	f = 52
	i = base.I32_div_s(e, f)
	g = (i + 1025) * f
	m.StepsLeft = a - 1
	c = Fn2323(m, d, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		m.StepsLeft = a
		return 2
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c + e
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c + g
	m.StepsLeft = a
	return 0
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if uint32(e-c) <= uint32(l2) {
		goto a
	}
	d = c
b:
	if l2 != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = i + l2
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	f = Fn7069(m, l0, l2+1024)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	d = h
	goto b
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l1, l2)
	goto d
}
func Fn7069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, c, i, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	e = h - d + l1
	m.StepsLeft = a - 1
	c = Fn2323(m, d, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		f = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = f
		m.StepsLeft = a
		return f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c + e
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = c + (g - d)
	m.StepsLeft = a
	return 0
}
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, e, n, g, h, f, i, j, q, r, k, l, s, t, u int32
	var c, o, v, w int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	n = base.I32_extend8_s(e)
	if 0 <= n {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn7075(m, d+12, l3)
	b = m.M
	a = m.StepsLeft
	c = t
a:
	m.G0 = d + 16
	if c != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if w != 37 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 15
	m.StepsLeft = a
	return l2 + 1
b:
	c = 0
	goto a
g:
	m.StepsLeft = a - 1
	u = Fn7089(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	c = u
	goto a
d:
	if e != 45 {
		goto h
	}
	g = l2 + 1
	if uint32(l3) <= uint32(g) {
		goto b
	}
	h = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	i = base.I32_extend8_s(f)
	if i < h {
		k = f
		l = h
		goto c
	}
	if i == 45 {
		goto i
	}
	j = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[190]))))
	if q == j {
		c = j
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn7089(m, g, l3)
	b = m.M
	a = m.StepsLeft
	if r|base.B2i32(i == 0) != 0 {
		c = j
		goto a
	}
	k = f
	l = h
c:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[190]))))
	c = l | base.B2i32(s == 1)
	goto a
h:
	if e == 92 {
		goto g
	}
	k = e
	l = base.B2i32(n == 0)
	goto c
i:
	c = 1
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	m.StepsLeft = a - 1
	o = Fn7076(m, l0, l1+32, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+32)) = l2
		*(*int32)(unsafe.Add(b, uint32(l1)+36)) = o - l2
		m.StepsLeft = a
		return o
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return l2
}
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	m.StepsLeft = a - 1
	b = Fn7076(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	if uint32(l3) <= uint32(b) {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if e != 40 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+56)) = 2
	m.StepsLeft = a
	return b + 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(c, uint32(l1)+56)) = 1
	m.StepsLeft = a
	return b
}
func Fn7089(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, c, d, a int32
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if f != 92 {
		a = 0
	} else {
		b = 1
		c = l0 + b
		if uint32(l1) <= uint32(c) {
			a = b
		} else {
			d = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
			if 13 < uint32(d) {
				a = b
			} else {
				a = int32(base.Ui32(int32(3071)) >> (uint(d) % 32))
			}
		}
	}
	return a & 1
}
func Fn7093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = l2 + 4
	if uint32(l3) < uint32(b) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if d != 33 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if e != 45 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if f == 45 {
		*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 16
		return b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 60
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	return l2 + c
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, e, f, o, h, i, g, j, k, q, r, l, n, s, t int32
	var u, c, v, w int32
	d = l2 + 1
	p = m.G0
	e = p - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	if uint32(l3) <= uint32(d) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = base.I32_extend8_s(f)
	if 0 <= o {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn7075(m, e+12, l3)
	b = m.M
	a = m.StepsLeft
	c = t
a:
	m.G0 = e + 16
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 64
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	m.StepsLeft = a
	return d
b:
	c = 0
	goto a
f:
	m.StepsLeft = a - 1
	u = Fn7089(m, d, l3)
	b = m.M
	a = m.StepsLeft
	c = u
	goto a
d:
	if f != 45 {
		goto g
	}
	h = l2 + 2
	if uint32(l3) <= uint32(h) {
		goto b
	}
	i = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	j = base.I32_extend8_s(g)
	if j < i {
		l = g
		n = i
		goto c
	}
	if j == 45 {
		goto h
	}
	k = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[190]))))
	if q == k {
		c = k
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn7089(m, h, l3)
	b = m.M
	a = m.StepsLeft
	if r|base.B2i32(j == 0) != 0 {
		c = k
		goto a
	}
	l = g
	n = i
c:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[190]))))
	c = n | base.B2i32(s == 1)
	goto a
g:
	if f == 92 {
		goto f
	}
	l = f
	n = base.B2i32(o == 0)
	goto c
h:
	c = 1
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 3
	m.StepsLeft = a - 1
	v = Fn7076(m, l0, l1, d, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
	m.StepsLeft = a
	return 0
}
func Fn7103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, l, f, n, o, p, c, g, q, r, h, i, j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn7067(m, d+12, l3)
	b = m.M
	a = m.StepsLeft
	if e != 2097151 {
		goto a
	}
	f = 1
b:
	if f != 0 {
		goto c
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	g = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if 0 <= g {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn7067(m, c+12, l3)
	b = m.M
	a = m.StepsLeft
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = q
	i = r
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	m.G0 = c + 16
	j = i
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	l = Fn7077(m, e)
	b = m.M
	a = m.StepsLeft
	f = l
	goto b
c:
	m.StepsLeft = a - 1
	n = Fn7088(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		j = n
		goto f
	}
	m.StepsLeft = a
	return 0
d:
	h = g
	i = l2 + 1
	goto e
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var G, d, o, p, q, i, r, a, s, t, u, v, f, j, k, l int32
	var w, c, x, y, z, A, n, B, C, D, g, h, H, E, F int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	o = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 0 <= o {
		goto d
	}
	p = d + 12
	q = 1
	i = *(*int32)(unsafe.Add(b, uint32(p)))
	r = i + q
	a = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if uint32(a) <= 223 {
		goto e
	}
	if uint32(a) <= 239 {
		goto f
	}
	if 244 < uint32(a) {
		goto b
	}
	if a == 244 {
		goto g
	}
	u = 191
h:
	if a == 240 {
		goto i
	}
	v = 128
j:
	f = 3
	j = u
	k = v
	l = 7
c:
	w = l & a
	c = r
	x = f
	y = j
	z = k
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	A = 2097151
	if uint32(l2) <= uint32(c) {
		g = A
		h = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(uint32(n) < uint32(z))|base.B2i32(uint32(y) < uint32(n)) != 0 {
		g = A
		h = c
		goto a
	}
	B = n&63 | w<<6
	C = 1
	D = x - C
	if D != 0 {
		w = B
		c = c + C
		x = D
		y = 191
		z = 128
		goto k
	}
	g = B
	h = i + f + 1
a:
	*(*int32)(unsafe.Add(b, uint32(p))) = h
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = g
	F = H
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = 12
	m.G0 = d + 16
	m.StepsLeft = e
	return F
d:
	E = o
	F = l1 + 1
	goto l
b:
	g = 2097151
	h = r
	goto a
e:
	if uint32(a) < 194 {
		goto b
	}
	f = q
	j = 191
	k = 128
	l = 31
	goto c
f:
	if a == 237 {
		goto m
	}
	s = 191
n:
	if a == 224 {
		goto o
	}
	t = 128
p:
	f = 2
	j = s
	k = t
	l = 15
	goto c
m:
	s = 159
	goto n
o:
	t = 160
	goto p
g:
	u = 143
	goto h
i:
	v = 144
	goto j
}
func Fn7127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, h, c, i, e, j, g, k, l, n int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+8))
	g = j + 1
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = g
b:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn7647(m, c, 0, l2, k+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn7157(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var e, d, c, f int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l1 == e {
		*(*int32)(unsafe.Add(b, uint32(l0)+36)) = 0
	} else {
	}
	d = l0 + 44
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = *(*int32)(unsafe.Add(b, uint32(d)))
		if c != 0 {
			f = *(*int32)(unsafe.Add(b, uint32(c)+36))
			if l1 == f {
				*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
			} else {
			}
			d = c + 24
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn7196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, i, c, j, e, k, g, l, h, n, o int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	c = i
a:
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	g = k + 1
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = g
b:
	m.StepsLeft = a - 1
	Fn7646(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn5460(m, c, h+16, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn7210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l0
	return
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, g, j, k, h, e, i, l, f int32
	b = l0
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	g = 8
	j = int32(*(*uint8)(unsafe.Add(d, uint32(b+g))))
	if j == g {
		goto e
	}
b:
	b = b + 16
	c = c + 1
	goto d
f:
	m.StepsLeft = a
	return base.B2i32(uint32(c) < uint32(l1))
a:
	goto f
e:
	k = *(*int32)(unsafe.Add(d, uint32(b)))
	h = k - 16
	e = 0
	if h == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(d, uint32(h)))
	if i == 0 {
		f = e
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(i)))
	f = l
c:
	if f == l2 {
		goto a
	}
	goto b
	goto b
}
func Fn7221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, f, g, r, h, d, s, i, j, t, k, u, c, l, n int32
	var o, v, w, p int32
	e = 7
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = q - 5
	if uint32(f) <= 13 {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = base.B2i32(r == 0)
d:
	if h != 0 {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = s - 5
	if uint32(i) <= 13 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = base.B2i32(t == 0)
h:
	if k != 0 {
		c = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		p = 0
		goto i
	}
	c = 8
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		goto j
	}
k:
	o = 10786296
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto m
	}
	p = -1
i:
	m.StepsLeft = b
	return p
b:
	g = 1
	if int32(base.Ui32(int32(16035))>>(uint(f)%32))&g != 0 {
		h = g
		goto d
	}
	goto c
e:
	c = 8
	goto a
f:
	j = 1
	if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j != 0 {
		k = j
		goto h
	}
	goto g
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != 0 {
		o = n
		goto l
	}
	goto k
m:
	m.StepsLeft = b
	return 0
}
func Fn7235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, j, k, e, l, f, g int32
	if l1 == 0 {
		goto a
	}
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, h, c, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5469(m, c, l2, 8568525)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		g = e
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f != 0 {
		c = f
		goto c
	}
a:
	g = 0
d:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn7243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, f int32
	d = 0
	if l0 == d {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		if e == 0 {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(e)))
			c = g
		}
	}
	if c == 0 {
		m.StepsLeft = a - 1
		Fn6548(m, 11, 1)
		b = m.M
		a = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return -1
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f == 14 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 10
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
	}
	m.StepsLeft = a
	return 0
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, j, g, k, l, d, n, o int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j == 18 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = l
b:
	if d != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
h:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
i:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn7586(m, d, l1, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	goto h
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if g != 0 {
		m.StepsLeft = a - 1
		k = Fn7579(m, g)
		b = m.M
		a = m.StepsLeft
		d = k
		goto b
	}
	d = 0
	goto b
g:
	if l2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n == 1 {
		goto d
	}
	goto c
	goto c
}
func Fn7254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, g, d, i, j, k int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
c:
	g = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)+28))
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn7625(m, d, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i != 1 {
		g = d
		goto d
	}
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn7255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, g, d, i, j, k int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
c:
	g = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn7625(m, d, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i != 1 {
		g = d
		goto d
	}
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn7271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, g, c, l, h, d, n, i, f, o int32
	_, _ = n, o
	m.StepsLeft = a - 1
	e = Fn7580(m, l0)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		c = 1
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(e)+4))
		if j != 0 {
			c = 0
		} else {
			*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1
			k = *(*int32)(unsafe.Add(b, uint32(l1)+20))
			g = 1
			*(*int32)(unsafe.Add(b, uint32(l1)+20)) = k + g
			c = g
		}
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if l != 1 {
		} else {
			h = l0 + 44
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if d == 0 {
					break
				}
				m.StepsLeft = a - 1
				n = Fn7269(m, d, l1)
				b = m.M
				a = m.StepsLeft
				i = d + 12
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					f = *(*int32)(unsafe.Add(b, uint32(i)))
					if f == 0 {
						break
					}
					m.StepsLeft = a - 1
					o = Fn7269(m, f, l1)
					b = m.M
					a = m.StepsLeft
					i = f + 24
					continue
					break
				}
				h = d + 24
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn7331(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, f, k, d, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 2 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn5353(m, i, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 2
		goto b
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k == f {
		goto e
	}
	d = 3
f:
	if uint32(d) < uint32(e) {
		goto g
	}
	g = d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	goto d
e:
	d = f
	goto f
g:
	g = e
	goto h
}
func Fn7336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, e, k, f, g, h, l, i, c, n, o, p int32
	j = m.G0
	d = j - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn6188(m, l0, d+15)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == l1 {
		goto d
	}
	if e == 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	f = e
	g = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if h != l {
		goto h
	}
	i = 1
	if h != 0 {
		f = f + i
		g = g + i
		goto g
	}
	c = 1
a:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	if n == 1 {
		goto i
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return base.B2i32(c != 0)
b:
	m.StepsLeft = a
	return 0
d:
	c = 1
	goto a
e:
	c = 0
	goto a
f:
	c = 0
	goto a
h:
	c = 0
	goto a
i:
	o = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, j, f, k, g, l, n, o, p int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	c = h
a:
	if c == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto e
	}
	f = l1
f:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	o = Fn5022(m, k+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = o
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
e:
	f = 12714048
	goto f
g:
	l = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn7402(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, g, f, d, h int32
	e = l0 + 44
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(c, uint32(e)))
	if b == 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn6186(m, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	f = b + 12
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(f)))
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6186(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		f = d + 24
		goto c
	}
b:
	m.StepsLeft = a
	return
d:
	e = b + 24
	goto a
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn7438(m, b+8, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = 1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	Fn7586(m, d, l0, g)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, f, g, h, c int32
	b = 0
	e = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	if e == b {
		c = b
		goto a
	}
	if 1 < uint32(l1) {
		goto b
	}
	f = l0 + 16
	m.StepsLeft = a - 1
	g = Fn10596(m, f)
	d = m.M
	a = m.StepsLeft
	if g != e {
		c = b
		goto a
	}
	if l1 != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn10729(m, f, 0, 1)
	d = m.M
	a = m.StepsLeft
	if h != 0 {
		c = b
		goto a
	}
b:
	c = 1
a:
	m.StepsLeft = a
	return c
}
func Fn7476(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, e, i, j, k, f int32
	g = *(*int32)(unsafe.Add(b, _consts[8]))
	if g != 0 {
		goto a
	}
	d = 8745933
b:
	e = 0
	i = *(*int32)(unsafe.Add(b, _consts[158]))
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, i, d, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = e
d:
	m.StepsLeft = a
	return f
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+128))
	if c != 0 {
		f = c
		goto d
	}
	d = 8730452
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn7481(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8627875, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h-16)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6603(m, i, j, 0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var a, e, c, d int32
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(a) {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	c = e - 9
	if base.B2i32(23 < uint32(c))|base.B2i32(int32(1)<<(uint(c)%32)&8388635 == 0) != 0 {
		d = a
		goto a
	}
	a = a + 1
	goto b
d:
	m.StepsLeft = b
	return d
a:
	goto d
c:
	d = l1
	goto a
}
func Fn7489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = l0 + 64
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if e == 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = g + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn7627(m, c, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n int32
	if l1&8192 == 0 {
		goto a
	}
	d = l0 + 12
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e == 1 {
		goto f
	}
g:
	d = c + 24
	goto e
a:
	m.StepsLeft = a
	return
h:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if h == 0 {
		goto i
	}
j:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if j == 0 {
		goto k
	}
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7508(m, l0, 8509412)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	goto a
b:
	goto h
f:
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	g = Fn10589(m, f, 8509412)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto b
	}
	goto g
i:
	m.StepsLeft = a - 1
	Fn7508(m, c, 8602613)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto j
	}
d:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn7508(m, c, 8396716)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn7507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, c, q, l, e, n, o, f, g, h, d, p, i, j int32
	k = l0 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q == 1 {
		goto e
	}
b:
	k = c + 24
	goto d
f:
	m.StepsLeft = a
	return c
a:
	goto f
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(e == 0)|base.B2i32(e != n) != 0 {
		i = e
		j = n
		goto c
	}
	o = 1
	f = l + o
	g = l1 + o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if d == 0 {
		i = d
		j = h
		goto c
	}
	p = 1
	if d == h {
		f = f + p
		g = g + p
		goto g
	}
	i = d
	j = h
c:
	if i-j == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7527(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, o, p, i, q, j, e, k, f, g, l, r, n, d int32
	h = l0 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[191]))
	i = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if i == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn6525(m, i, p)
	b = m.M
	a = m.StepsLeft
	j = q
f:
	if j == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = 8554524
	if e == k {
		goto g
	}
	if e == 0 {
		goto h
	}
	f = e
	g = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if l != r {
		goto j
	}
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		goto i
	}
	d = 1
a:
	if d != 0 {
		goto b
	}
c:
	h = c + 24
	goto d
k:
	m.StepsLeft = a
	return c
b:
	goto k
e:
	j = 0
	goto f
g:
	d = 1
	goto a
h:
	d = 0
	goto a
j:
	d = 0
	goto a
}
func Fn7532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, n, z, g, A, h, o, p, c, d, q, r, i, B, s, t int32
	var C, u, D, e, k, v, w, x, f, l, y int32
	j = 0
	if l0 == j {
		g = j
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		g = j
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	g = z
c:
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+40))
	if h != 0 {
		goto f
	}
	y = 0
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
f:
	o = 0
	if h == o {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if p == 0 {
		goto i
	}
	c = h
	d = p
	q = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = c + 1
	if 0 <= base.I32_extend8_s(d) {
		e = r
		goto b
	}
	i = -1
	B = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if -65 < B {
		f = i
		goto a
	}
	s = c + 2
	t = 224
	if d&t != t {
		e = s
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	if -65 < C {
		f = i
		goto a
	}
	u = 240
	if d&u == u {
		goto k
	}
	e = c + 3
b:
	k = q + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if v != 0 {
		c = e
		d = v
		q = k
		goto j
	}
	w = 0
	if w < k {
		goto l
	}
	x = w
m:
	f = x
a:
	l = f
d:
	y = l
	goto g
h:
	l = -1
	goto d
i:
	l = 0
	goto d
k:
	if d&248 != 240 {
		f = i
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(c)+3)))
	if -65 < D {
		f = i
		goto a
	}
	e = c + 4
	goto b
l:
	x = k
	goto m
}
func Fn7570(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, f, j, k, l, c, d, g, n, e, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn5417(m, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = l - 16
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g == 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	e = n
b:
	if e != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn6183(m, c, f, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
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
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6187(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7576(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d int32
	var h int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	c = Fn4952(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, _consts[192]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	h = *(*int64)(unsafe.Add(b, _consts[193]))
	*(*int64)(unsafe.Add(b, uint32(c))) = h
	if l0 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	d = c
a:
	m.StepsLeft = a
	return d
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		d = e
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, s, t, f, g, u, l, h, n, c, d, v, o, w, x int32
	var p, i, q, j, r, y, z int32
	_ = s
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	y = Fn4417(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	m.StepsLeft = b
	return y
g:
	if l3 != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto j
	}
	f = k
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g+(u|f)<<2)))
	if l == -1 {
		goto a
	}
	h = l + g
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if n == l1 {
		j = h
		goto b
	}
	c = h
	d = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(v != f) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != w {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn10583(m, d+16, l1+16, o)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		j = c
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == -1 {
		goto a
	}
	i = p + g
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q != l1 {
		c = i
		d = q
		goto l
	}
	j = i
b:
	r = j
m:
	if r != 0 {
		goto g
	}
	goto e
j:
	m.StepsLeft = b - 1
	s = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = t
	goto k
a:
	r = 0
	goto m
f:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto i
}
func Fn7596(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, f, c, h, i, d, j, k int32
	m.StepsLeft = a - 1
	e = Fn7595(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = e - 16
	c = f - -64
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if h != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	d = Fn7128(m, f, 0)
	b = m.M
	a = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if j != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4647(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	goto e
}
func Fn7601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, f, k, l, g, n, o, d int32
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if i == 10 {
		goto c
	}
	f = l1
d:
	m.StepsLeft = a - 1
	k = Fn7621(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g < 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6600(m, l0-16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(g < n)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = j + 8
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn7606(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-24)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	e = c + 16
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4630(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn7592(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4369(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn7609(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h int32
	var d int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn4978(m, (e-int32(uint32(f^-1)>>30)&1)<<4+72)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn7623(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return c + 24
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, l, h, E, n, o, p, q, F, r, G, H, s int32
	var i, I, c, d, t, J, j, u, v, K, w, L, x, y, f, g int32
	var z, k, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 72
	base.MemoryFill(m, e, int32(0), l)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 12721908
	h = e + l
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 104
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != i+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if c == e {
		goto c
	}
	d = c
d:
	m.StepsLeft = a - 1
	Fn6185(m, l2, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6183(m, l2, l3, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if j != k {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	d = g
	goto d
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn7588(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7620(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	if d&64 != 0 {
		goto a
	}
	c = l0 - 16
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, c, e, i, j, f, k, l int32
	_ = g
	m.StepsLeft = a - 1
	g = Fn718(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = d - 16
	e = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn6183(m, c, l2, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l3 != 0 {
		goto d
	}
	f = e
e:
	m.StepsLeft = a - 1
	Fn6185(m, c, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	*(*int32)(unsafe.Add(b, uint32(d-12))) = i
	j = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	f = j
	goto e
}
func Fn7628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, f, g, h, c, i, d int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		d = a
		goto a
	}
	f = *(*int32)(unsafe.Add(e, uint32(l1)+32))
	g = *(*int32)(unsafe.Add(e, uint32(l0)+32))
	if f != g {
		d = a
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	if h == 9 {
		goto b
	}
	c = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		d = a
		goto a
	}
	if c == l1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(e, uint32(c)+20))
	c = i
	goto c
a:
	m.StepsLeft = b
	return d
b:
	d = -1
	goto a
}
func Fn7632(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if f != 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+24))
	d = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn5434(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7633(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = g
	goto c
f:
	m.StepsLeft = a
	return
a:
	goto f
d:
	m.StepsLeft = a - 1
	Fn5462(m, l0, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn7638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g, h, i int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if e != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7636(m, l0, b, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+16))
	m.StepsLeft = a - 1
	Fn7638(m, l0, d, g, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	if b != l2 {
		goto d
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = i
	goto c
}
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k int32
	if l1 != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a - 1
	c = Fn5469(m, l0, l2, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g == 16 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn7624(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn5452(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
c:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = e
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, f, i, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l1&128 != 0 {
		goto b
	}
	e = 3
c:
	c = 0
	m.StepsLeft = a - 1
	f = Fn1275(m, d+16, h, 1, e, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	k = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if k&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	m.StepsLeft = a
	return 0
b:
	e = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	g = 6
	goto e
}
func Fn7699(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	c = -252
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[194])))
	m.StepsLeft = a - 1
	Fn735(m, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = c + 12
	goto d
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn7704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, c, f, d int32
	b = 0
	if base.B2i32(l0 <= b)|base.B2i32(l1 <= b) == b {
		goto a
	}
	c = 8727174
b:
	m.StepsLeft = a - 1
	Fn7709(m, 4, c, 0)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	d = 1
d:
	m.StepsLeft = a
	return d
a:
	e = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(l0) <= uint32(e) {
		d = 0
		goto d
	}
	c = 8727277
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn7705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, d, e, b int32
	c = 0
	if l0|l1|l2 < c {
		return 1
	}
	a = 0
	if base.B2i32(l2 == a)|(base.B2i32(l0 == a)|base.B2i32(l1 == a)) != 0 {
		b = c
	} else {
		d = base.I32_div_u_s(int32(2147483647), l1)
		if d < l0 {
			b = 1
		} else {
			e = base.I32_div_u_s(d, l2)
			b = base.B2i32(e < l0)
		}
	}
	return b
}
func Fn7710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	_, _ = g, i
	c = *(*int32)(unsafe.Add(b, _consts[159]))
	d = l0 - 3
	if uint32(d) <= 4 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn5043(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn10546(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[195])))
	m.StepsLeft = a - 1
	Fn10556(m, e, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, j, c, d, k, l, f, n, o int32
	if 0 < l2 {
		g = *(*int32)(unsafe.Add(b, uint32(l1)))
		h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		e = l1 + l2<<3
		i = *(*int32)(unsafe.Add(b, uint32(e-8)))
		j = *(*int32)(unsafe.Add(b, uint32(e-4)))
		m.StepsLeft = a - 1
		Fn7730(m, l0, g, h, i, j, l3)
		b = m.M
		a = m.StepsLeft
		if l2 <= 0 {
		} else {
			c = l1
			d = l2 - 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if d == 0 {
					break
				}
				k = *(*int32)(unsafe.Add(b, uint32(c)))
				l = *(*int32)(unsafe.Add(b, uint32(c+4)))
				f = c + 8
				n = *(*int32)(unsafe.Add(b, uint32(f)))
				o = *(*int32)(unsafe.Add(b, uint32(c+12)))
				m.StepsLeft = a - 1
				Fn7730(m, l0, k, l, n, o, l3)
				b = m.M
				a = m.StepsLeft
				c = f
				d = d - 1
				continue
				break
			}
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, g, e, h, i int32
	if l2 <= 0 {
	} else {
		b = l1
		d = l2 - 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				break
			}
			f = *(*int32)(unsafe.Add(c, uint32(b)))
			g = *(*int32)(unsafe.Add(c, uint32(b+4)))
			e = b + 8
			h = *(*int32)(unsafe.Add(c, uint32(e)))
			i = *(*int32)(unsafe.Add(c, uint32(b+12)))
			m.StepsLeft = a - 1
			Fn7730(m, l0, f, g, h, i, l3)
			c = m.M
			a = m.StepsLeft
			b = e
			d = d - 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn7767(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>24))
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>16)&255)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>8)&255)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l1, l0&255)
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
}
func Fn7770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, i, f, j, k, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == -1 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e << 8
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == -1 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = k + f
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn7771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, f, k, g, l, c int32
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e == -1 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == -1 {
		c = d
		goto a
	}
	g = 1
	if l0 == 0 {
		c = g
		goto a
	}
	l = f<<8 | e
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(l)
	c = g
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn7780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, b, h int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+756))
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn10607(m, l1)
	c = m.M
	a = m.StepsLeft
	b = g
c:
	if b != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7785(m, l0, 8393328)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return b
f:
	base.MemoryFill(m, b, int32(0), l1)
	goto g
}
func Fn7781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn10607(m, l1)
	b = m.M
	a = m.StepsLeft
	c = h
d:
	if c != 0 {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn7785(m, l0, 8393328)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return e
b:
	e = 0
	goto a
c:
	m.StepsLeft = a - 1
	f = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		c = f
		goto d
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn7784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn10607(m, l1)
	b = m.M
	a = m.StepsLeft
	c = i
c:
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8393328)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	d = 0
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn7792(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, b, I, d, j, J, K, L, v, g, p, w, k, N, O, x int32
	var P, Q, h, q, y, l, R, S, z, T, U, i, A, n, V, W int32
	var B, X, C, Y, f, r, Z, aa, e, s, D, t, E, F, u, o int32
	var ab, G, ac, ad int32
	H = m.G0
	b = H - 224
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto e
	}
	v = j
	g = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	p = int32(uint32(d) >> 16)
	w = p & 255
	if base.B2i32(uint32(w-123) < 4294967238)|base.B2i32(uint32(w-91) < 6) == 0 {
		goto g
	}
	k = b + g
	N = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(O)
	x = 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(Q)
	h = g + 4
h:
	q = int32(uint32(d) >> 8)
	y = q & 255
	if base.B2i32(uint32(y-123) < 4294967238)|base.B2i32(uint32(y-91) < 6) == 0 {
		goto i
	}
	l = h + b
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(S)
	z = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(U)
	i = h + 4
j:
	A = d & 255
	if base.B2i32(uint32(A-123) < 4294967238)|base.B2i32(uint32(A-91) < 6) == 0 {
		goto k
	}
	n = i + b
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(W)
	B = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(X)
	C = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Y)
	f = i + C
l:
	r = f + b
	if l1 == 0 {
		goto m
	}
	aa = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aa)
	e = -195
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = e + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if D == 0 {
		goto o
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if E == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if F == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(F)
	u = e + 3
	if u != 0 {
		e = u
		goto n
	}
	o = u + f + 197
a:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(ab)
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn7788(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
b:
	m.G0 = b + 224
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn7788(m, l1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
e:
	J = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(L)
	v = 91
	g = 4
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(q)
	i = h + 1
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(i+b))) = uint8(d)
	f = i + 1
	goto l
m:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	goto r
o:
	o = e + f + 197
	goto a
q:
	o = e + f + 199
	goto a
p:
	o = e + f + 198
	goto a
s:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn7795(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, b, I, d, j, J, K, L, v, g, p, w, k, N, O, x int32
	var P, Q, h, q, y, l, R, S, z, T, U, i, A, n, V, W int32
	var B, X, C, Y, f, r, Z, aa, e, s, D, t, E, F, u, o int32
	var ab, G, ac, ad, ae int32
	H = m.G0
	b = H - 224
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if I&16 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn7791(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto d
	}
	v = j
	g = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	p = int32(uint32(d) >> 16)
	w = p & 255
	if base.B2i32(uint32(w-123) < 4294967238)|base.B2i32(uint32(w-91) < 6) == 0 {
		goto f
	}
	k = b + g
	N = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(O)
	x = 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(Q)
	h = g + 4
g:
	q = int32(uint32(d) >> 8)
	y = q & 255
	if base.B2i32(uint32(y-123) < 4294967238)|base.B2i32(uint32(y-91) < 6) == 0 {
		goto h
	}
	l = h + b
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(S)
	z = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(U)
	i = h + 4
i:
	A = d & 255
	if base.B2i32(uint32(A-123) < 4294967238)|base.B2i32(uint32(A-91) < 6) == 0 {
		goto j
	}
	n = i + b
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(W)
	B = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(X)
	C = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Y)
	f = i + C
k:
	r = f + b
	if l1 == 0 {
		goto l
	}
	aa = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aa)
	e = -195
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = e + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if D == 0 {
		goto n
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if E == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if F == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(F)
	u = e + 3
	if u != 0 {
		e = u
		goto m
	}
	o = u + f + 197
a:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(ab)
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G != 0 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn7788(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
s:
	m.G0 = b + 224
	m.StepsLeft = c
	return
d:
	J = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[196]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(L)
	v = 91
	g = 4
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(q)
	i = h + 1
	goto i
j:
	*(*uint8)(unsafe.Add(a, uint32(i+b))) = uint8(d)
	f = i + 1
	goto k
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	goto q
n:
	o = e + f + 197
	goto a
p:
	o = e + f + 199
	goto a
o:
	o = e + f + 198
	goto a
r:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto s
	}
b:
	m.StepsLeft = c
	return
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = l1
	if l3 != 0 {
		goto b
	}
	c = 4055
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+480)) = c
	if l2 != 0 {
		goto d
	}
	d = 4056
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = 0
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8543398)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	c = l3
	goto c
d:
	d = l2
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = l1
	if l2 != 0 {
		goto c
	}
	c = 4057
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+480)) = 0
	goto b
c:
	c = l2
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = 0
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8543398)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto f
	}
	m.StepsLeft = a
	return
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	p := m.M
	var i, b, j, c, d, e, f, k, l, n, g, o, h int32
	i = 8
	if uint32(i) < uint32(l2) {
		b = i
		goto a
	}
	if l2 != 0 {
		b = l2
		goto a
	}
	m.StepsLeft = a
	return -1
a:
	if 7 < uint32(l1) {
		goto c
	}
	j = 8
	if uint32(j) < uint32(l1+b) {
		goto d
	}
	c = b
e:
	d = 0
	if c == d {
		h = d
		goto b
	}
	e = l0 + l1
	f = l1 + 10813024
	k = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(p, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(p, uint32(f))))
	if l == n {
		goto g
	}
	h = l - n
b:
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return -1
d:
	c = j - l1
	goto e
g:
	g = 1
	o = k - g
	if o != 0 {
		e = e + g
		f = f + g
		k = o
		goto f
	}
	h = d
	goto b
}
func Fn7886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g, h int32
	if l2 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+220))
		d = 768
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
		if f&32 != 0 {
			e = base.B2i32(c&d != d)
		} else {
			e = base.B2i32(c&2048 == 0)
		}
		if e == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+416))
			m.StepsLeft = a - 1
			h = Fn2087(m, g, l1, l2)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+416)) = h
		}
	}
	m.StepsLeft = a
	return
}
func Fn7889(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l1)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 0
	m.StepsLeft = a - 1
	Fn7890(m, l0, b, 65535, -1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), int32(276))
	m.StepsLeft = a - 1
	Fn7779(m, l0, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn7895(m *base.Module, l0 int32) int32 {
	var a float64
	var b, c int32
	a = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l0)), float64(0.5)))
	if base.F64_ge(a, float64(-2.147483648e+09)) != 0 {
		b = base.I32_trunc_sat_f64_s(a)
	} else {
		b = 0
	}
	if base.F64_le(a, float64(2.147483647e+09)) != 0 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn7901(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c int32
	var a float64
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		goto a
	}
	a = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(l0)), base.F64_convert_i32_s(l1)), float64(0.5)))
	c = 0
	if base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == c)|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == c) == 0 {
		return base.I32_trunc_sat_f64_s(a)
	}
a:
	return 0
}
func Fn7902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d float64
	var c int32
	if uint32(l0-1) <= 253 {
		b = float64(255)
		m.StepsLeft = a - 1
		d = Fn10526(m, base.F64_div(base.F64_convert_i32_u(l0), b), base.F64_mul(base.F64_convert_i32_s(l1), float64(1e-05)))
		a = m.StepsLeft
		c = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(d, b), float64(0.5))))
	} else {
		c = l0
	}
	m.StepsLeft = a
	return c & 255
}
func Fn7909(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
b:
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn7920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn7709(m, 4, 8735680, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn10404(m, d, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	d = g
	goto c
d:
	m.StepsLeft = a - 1
	Fn7709(m, 3, 8755164, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10466(m, 99)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, g, p, q, r, h, s, t, i, j, k, u, v int32
	var w, l, x, n, y, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	o = e + 17
	if uint32(l1) <= uint32(o) {
		c = d
		goto a
	}
	f = l0
	g = 10813104
	p = 17
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q == r {
		goto d
	}
	t = q - r
e:
	if t != 0 {
		c = d
		goto a
	}
	i = 0
	if e == i {
		n = i
		goto b
	}
	j = l0 + 17
	k = l2
	u = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if v == w {
		goto g
	}
	n = v - w
b:
	if n != 0 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	c = base.B2i32(y == 0)
a:
	m.StepsLeft = a
	return c
d:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto c
	}
	t = 0
	goto e
g:
	l = 1
	x = u - l
	if x != 0 {
		j = j + l
		k = k + l
		u = x
		goto f
	}
	n = i
	goto b
}
func Fn7934(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[197]))) = c
	d = c
	e = c
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[198])))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g <= d {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f+e)))
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	d = d + 1
	e = e + 4
	goto a
b:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[198]))) = 0
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
}
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, i float64
	d = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(d, base.F64_add(base.F64_mul(b, e), base.F64_mul(c, f)))
	g = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(g, base.F64_add(base.F64_mul(b, h), base.F64_mul(c, i)))
	return 1
}
func Fn7937(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o int64
	var c, p, h, i, q, r, s, t, d, u, j, k, v, w, x, y float64
	var e float64
	var z, f, l, A, B, g, n, C int32
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = o
	c = base.F64_div(base.F64_mul(l1, float64(3.141592653589793)), float64(180))
	z = m.G0
	f = z - 16
	m.G0 = f
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044816030 {
			d = float64(1)
		} else {
			m.StepsLeft = a - 1
			p = Fn10508(m, c, float64(0))
			b = m.M
			a = m.StepsLeft
			d = p
		}
	} else {
		if 2146435072 <= uint32(l) {
			d = base.F64_sub(c, c)
		} else {
			m.StepsLeft = a - 1
			A = Fn10509(m, c, f)
			b = m.M
			a = m.StepsLeft
			h = *(*float64)(unsafe.Add(b, uint32(f)+8))
			i = *(*float64)(unsafe.Add(b, uint32(f)))
			switch A&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				r = Fn10510(m, i, h, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(r)
			case 1:
				m.StepsLeft = a - 1
				s = Fn10508(m, i, h)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(s)
			case 2:
				m.StepsLeft = a - 1
				t = Fn10510(m, i, h, 1)
				b = m.M
				a = m.StepsLeft
				d = t
			default:
				m.StepsLeft = a - 1
				q = Fn10508(m, i, h)
				b = m.M
				a = m.StepsLeft
				d = q
			}
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(b, uint32(l0)+24)) = d
	B = m.G0
	g = B - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1045430272 {
			e = c
		} else {
			m.StepsLeft = a - 1
			u = Fn10510(m, c, float64(0), 0)
			b = m.M
			a = m.StepsLeft
			e = u
		}
	} else {
		if 2146435072 <= uint32(n) {
			e = base.F64_sub(c, c)
		} else {
			m.StepsLeft = a - 1
			C = Fn10509(m, c, g)
			b = m.M
			a = m.StepsLeft
			j = *(*float64)(unsafe.Add(b, uint32(g)+8))
			k = *(*float64)(unsafe.Add(b, uint32(g)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				w = Fn10508(m, k, j)
				b = m.M
				a = m.StepsLeft
				e = w
			case 1:
				m.StepsLeft = a - 1
				x = Fn10510(m, k, j, 1)
				b = m.M
				a = m.StepsLeft
				e = base.F64_neg(x)
			case 2:
				m.StepsLeft = a - 1
				y = Fn10508(m, k, j)
				b = m.M
				a = m.StepsLeft
				e = base.F64_neg(y)
			default:
				m.StepsLeft = a - 1
				v = Fn10510(m, k, j, 1)
				b = m.M
				a = m.StepsLeft
				e = v
			}
		}
	}
	m.G0 = g + 16
	*(*float64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	*(*float64)(unsafe.Add(b, uint32(l0)+16)) = base.F64_neg(e)
	m.StepsLeft = a
	return 1
}
func Fn7938(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var b, c int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	return 1
}
func Fn7945(m *base.Module, l0 int32, l1 float32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, i int32
	var e, j int64
	var f, g, h float64
	_ = i
	d = m.G0
	b = d + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	f = base.F64_div(base.F64_mul(base.F64_promote_f32(l1), float64(3.141592653589793)), float64(180))
	m.StepsLeft = c - 1
	g = Fn10511(m, f)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
	m.StepsLeft = c - 1
	h = Fn10530(m, f)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(b))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_neg(h)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	j = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	m.StepsLeft = c - 1
	i = Fn7947(m, d+-16, b, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn7952(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, i, j, q, r, s, t, c, f, u, k, l, v, w, x float64
	var y, d float64
	var z, g, n, A, B, h, o, C int32
	e = base.F64_mul(l0, float64(6.283185307179586))
	z = m.G0
	g = z - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1044816030 {
			c = float64(1)
		} else {
			m.StepsLeft = a - 1
			p = Fn10508(m, e, float64(0))
			b = m.M
			a = m.StepsLeft
			c = p
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			m.StepsLeft = a - 1
			A = Fn10509(m, e, g)
			b = m.M
			a = m.StepsLeft
			i = *(*float64)(unsafe.Add(b, uint32(g)+8))
			j = *(*float64)(unsafe.Add(b, uint32(g)))
			switch A&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				r = Fn10510(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(r)
			case 1:
				m.StepsLeft = a - 1
				s = Fn10508(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(s)
			case 2:
				m.StepsLeft = a - 1
				t = Fn10510(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = t
			default:
				m.StepsLeft = a - 1
				q = Fn10508(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = q
			}
		}
	}
	m.G0 = g + 16
	f = base.F64_mul(l0, float64(3.141592653589793))
	B = m.G0
	h = B - 16
	m.G0 = h
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(o) <= 1072243195 {
		if uint32(o) < 1044816030 {
			d = float64(1)
		} else {
			m.StepsLeft = a - 1
			u = Fn10508(m, f, float64(0))
			b = m.M
			a = m.StepsLeft
			d = u
		}
	} else {
		if 2146435072 <= uint32(o) {
			d = base.F64_sub(f, f)
		} else {
			m.StepsLeft = a - 1
			C = Fn10509(m, f, h)
			b = m.M
			a = m.StepsLeft
			k = *(*float64)(unsafe.Add(b, uint32(h)+8))
			l = *(*float64)(unsafe.Add(b, uint32(h)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				w = Fn10510(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(w)
			case 1:
				m.StepsLeft = a - 1
				x = Fn10508(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(x)
			case 2:
				m.StepsLeft = a - 1
				y = Fn10510(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = y
			default:
				m.StepsLeft = a - 1
				v = Fn10508(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = v
			}
		}
	}
	m.G0 = h + 16
	m.StepsLeft = a
	return base.F64_add(base.F64_mul(c, float64(0.07999999821186066)), base.F64_add(base.F64_mul(d, float64(0.5)), float64(0.41999998688697815)))
}
func Fn7958(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(1)) != 0 {
		b = base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_add(a, a), float64(-3)))), float64(1))
	} else {
		b = float64(0)
	}
	return b
}
func Fn7968(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, q, i, j, r, s, t, u, c, f, v, k, l, w, x float64
	var y, z, d, A float64
	var B, g, n, C, D, h, o, E int32
	p = base.F64_div(l0, l1)
	e = base.F64_mul(p, float64(6.283185307179586))
	B = m.G0
	g = B - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1044816030 {
			c = float64(1)
		} else {
			m.StepsLeft = a - 1
			q = Fn10508(m, e, float64(0))
			b = m.M
			a = m.StepsLeft
			c = q
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			m.StepsLeft = a - 1
			C = Fn10509(m, e, g)
			b = m.M
			a = m.StepsLeft
			i = *(*float64)(unsafe.Add(b, uint32(g)+8))
			j = *(*float64)(unsafe.Add(b, uint32(g)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				s = Fn10510(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(s)
			case 1:
				m.StepsLeft = a - 1
				t = Fn10508(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(t)
			case 2:
				m.StepsLeft = a - 1
				u = Fn10510(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = u
			default:
				m.StepsLeft = a - 1
				r = Fn10508(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = r
			}
		}
	}
	m.G0 = g + 16
	f = base.F64_mul(p, float64(3.141592653589793))
	D = m.G0
	h = D - 16
	m.G0 = h
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(o) <= 1072243195 {
		if uint32(o) < 1044816030 {
			d = float64(1)
		} else {
			m.StepsLeft = a - 1
			v = Fn10508(m, f, float64(0))
			b = m.M
			a = m.StepsLeft
			d = v
		}
	} else {
		if 2146435072 <= uint32(o) {
			d = base.F64_sub(f, f)
		} else {
			m.StepsLeft = a - 1
			E = Fn10509(m, f, h)
			b = m.M
			a = m.StepsLeft
			k = *(*float64)(unsafe.Add(b, uint32(h)+8))
			l = *(*float64)(unsafe.Add(b, uint32(h)))
			switch E&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				x = Fn10510(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(x)
			case 1:
				m.StepsLeft = a - 1
				y = Fn10508(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(y)
			case 2:
				m.StepsLeft = a - 1
				z = Fn10510(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = z
			default:
				m.StepsLeft = a - 1
				w = Fn10508(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = w
			}
		}
	}
	m.G0 = h + 16
	m.StepsLeft = a - 1
	A = Fn7951(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.07999999821186066)), base.F64_add(base.F64_mul(d, float64(0.5)), float64(0.41999998688697815))), A)
}
func Fn7971(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, f, g, k, l, n, o, c, i float64
	var p, e, h, q int32
	if base.F64_le(base.F64_abs(l0), float64(1)) != 0 {
		d = base.F64_mul(l0, float64(3.141592653589793))
		p = m.G0
		e = p - 16
		m.G0 = e
		h = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
		if uint32(h) <= 1072243195 {
			if uint32(h) < 1044816030 {
				c = float64(1)
			} else {
				m.StepsLeft = a - 1
				j = Fn10508(m, d, float64(0))
				b = m.M
				a = m.StepsLeft
				c = j
			}
		} else {
			if 2146435072 <= uint32(h) {
				c = base.F64_sub(d, d)
			} else {
				m.StepsLeft = a - 1
				q = Fn10509(m, d, e)
				b = m.M
				a = m.StepsLeft
				f = *(*float64)(unsafe.Add(b, uint32(e)+8))
				g = *(*float64)(unsafe.Add(b, uint32(e)))
				switch q&3 - 1 {
				case 0:
					m.StepsLeft = a - 1
					l = Fn10510(m, g, f, 1)
					b = m.M
					a = m.StepsLeft
					c = base.F64_neg(l)
				case 1:
					m.StepsLeft = a - 1
					n = Fn10508(m, g, f)
					b = m.M
					a = m.StepsLeft
					c = base.F64_neg(n)
				case 2:
					m.StepsLeft = a - 1
					o = Fn10510(m, g, f, 1)
					b = m.M
					a = m.StepsLeft
					c = o
				default:
					m.StepsLeft = a - 1
					k = Fn10508(m, g, f)
					b = m.M
					a = m.StepsLeft
					c = k
				}
			}
		}
		m.G0 = e + 16
		i = base.F64_mul(base.F64_add(c, float64(1)), float64(0.5))
	} else {
		i = float64(0)
	}
	m.StepsLeft = a
	return i
}
func Fn7973(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = 0
	c = e
	d = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(g) <= uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(f+d)))
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = c + 1
	d = d + 12
	goto b
c:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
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
}
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, j, k, l, n, o, p, f, q, g, r, h, s, i, b int32
	var c int32
	if l4 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[199])))
	if l2 < l {
		b = l3
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[200])))
	if n < l2 {
		b = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[201])))
	if l1 < o {
		b = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[202])))
	if p < l1 {
		b = l3
		goto a
	}
	if l3 == -1 {
		goto e
	}
	f = l3
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[198])))
	g = 2
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<(uint(g)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(r+l1<<(uint(g)%32))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[203])))
	if h == s {
		goto g
	}
	i = h
h:
	b = i
a:
	c = b
b:
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l1 < d {
		c = l3
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l2 < e {
		c = l3
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j+d <= l1 {
		c = l3
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if k+e <= l2 {
		c = l3
		goto b
	}
	goto d
e:
	f = 2130706432
	goto f
g:
	i = f
	goto h
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, o, p, q, r, g, s, h, d, t, u int32
	var v, w, b, i, c int32
	if l4 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[199])))
	if l2 < l {
		b = l3
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[200])))
	if n < l2 {
		b = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[201])))
	if l1 < o {
		b = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[202])))
	if p < l1 {
		b = l3
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r+l1))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[203])))
	if g == s {
		goto e
	}
	d = l0 + g<<2
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+1040))
	w = *(*int32)(unsafe.Add(a, uint32(d)+2064))
	b = t<<16 + u<<24 + v<<8 + w
a:
	i = b
f:
	c = i
b:
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l1 < e {
		c = l3
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l2 < f {
		c = l3
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j+e <= l1 {
		c = l3
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if k+f <= l2 {
		c = l3
		goto b
	}
	goto d
e:
	if l3 == -1 {
		goto g
	}
	h = l3
h:
	i = h
	goto f
g:
	h = 2130706432
	goto h
}
func Fn8005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, k, d, b, h, e, f, i, l, j, g int32
	c = 0
	if l1 == c {
		g = c
	} else {
		m.StepsLeft = a - 1
		k = Fn8015(m, l1)
		a = m.StepsLeft
		d = int32(uint32(l1) >> (uint(k) % 32))
		b = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d&1 != 0 {
				h = 1
				d = int32(uint32(d) >> (uint(h) % 32))
				b = b + h
				continue
			}
			break
			break
		}
		e = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if e&1 == 0 {
				i = 1
				e = int32(uint32(e) >> (uint(i) % 32))
				f = f + i
				continue
			}
			break
			break
		}
		if b <= 0 {
			g = c
		} else {
			l = base.I32_div_u_s(l0<<(uint(b)%32)-l0+127, int32(255))
			if 32 <= uint32(b) {
				j = l0 << 24
			} else {
				j = l
			}
			g = j << (uint(f) % 32) & l1
		}
	}
	m.StepsLeft = a
	return g
}
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var d, f, g, b, h, i, c int32
	d = 1
	m.StepsLeft = a - 1
	f = Fn7704(m, l0, l1)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if f != 0 {
		c = d
	} else {
		b = l0 * l1
		if 2147483616 < b {
			c = d
		} else {
			h = base.I32_div_s(b+7, int32(-8))
			i = base.I32_div_s(b+31, int32(32))
			*(*int32)(unsafe.Add(e, uint32(l2))) = h + i<<2
			c = 0
		}
	}
	m.StepsLeft = a
	return c
}
func Fn8017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	_ = i
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	e = Fn4444(m, c+12, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn8023(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8031(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[205])))
	if 0 < c {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[206])))
	m.StepsLeft = a - 1
	Fn7765(m, c&255, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[205])))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[206])))
	m.StepsLeft = a - 1
	h = Fn7774(m, l0+30104, f, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[205]))) = 0
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, A, c, B, j, C, e, q, r, d, D, k, E, f, F, g int32
	var G, H, I, J, K, l, L, N, n, O, P, Q, R, h, S, i int32
	var T, U, V, W, X, o, Y, Z, p, aa, ab, w, x, ac, s, t int32
	var ad, ae, af, u, y int32
	var z, ag, ah int64
	_ = C
	v = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	B = m.G0
	j = B - 16
	m.G0 = j
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 0
	z = 1000000000
	m.StepsLeft = a - 1
	C = Fn10427(m, v, z, j+8)
	b = m.M
	a = m.StepsLeft
	ag = *(*int64)(unsafe.Add(b, uint32(j)+8))
	ah = base.I64_div_u_s(ag, z)
	m.G0 = j + 16
	*(*uint32)(unsafe.Add(b, uint32(c)+28)) = uint32(ah)
	e = c + 12
	q = 0
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if r|d == q {
		y = 1
	} else {
		if r <= d {
			u = q
		} else {
			D = *(*int32)(unsafe.Add(b, uint32(e)+16))
			*(*int64)(unsafe.Add(b, _consts[207])) = base.I64_extend_i32_u(D - 1)
			k = r - d
			E = *(*int32)(unsafe.Add(b, uint32(e)+8))
			if E == 0 {
				f = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
					if F <= f {
						u = 1
						break
					}
					g = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						G = *(*int32)(unsafe.Add(b, uint32(l0)+4))
						if g < G {
							m.StepsLeft = a - 1
							H = Fn10535(m)
							b = m.M
							a = m.StepsLeft
							I = base.I32_rem_s(H, k)
							m.StepsLeft = a - 1
							J = Fn10535(m)
							b = m.M
							a = m.StepsLeft
							K = base.I32_rem_s(J, k)
							l = f + d + K
							L = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[199])))
							if l < L {
							} else {
								N = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[200])))
								if N < l {
								} else {
									n = g + d + I
									O = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[201])))
									if n < O {
									} else {
										P = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[202])))
										if P < n {
										} else {
											m.StepsLeft = a - 1
											Q = Fn7727(m, l0, g, f)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											R = Fn7727(m, l0, n, l)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											Fn7725(m, l0, n, l, Q)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											Fn7725(m, l0, g, f, R)
											b = m.M
											a = m.StepsLeft
										}
									}
								}
							}
							g = g + 1
							continue
						}
						break
						break
					}
					f = f + 1
					continue
					break
				}
			} else {
				h = q
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					S = *(*int32)(unsafe.Add(b, uint32(l0)+8))
					if S <= h {
						u = 1
						break
					}
					i = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						T = *(*int32)(unsafe.Add(b, uint32(l0)+4))
						if i < T {
							m.StepsLeft = a - 1
							U = Fn10535(m)
							b = m.M
							a = m.StepsLeft
							V = base.I32_rem_s(U, k)
							m.StepsLeft = a - 1
							W = Fn10535(m)
							b = m.M
							a = m.StepsLeft
							X = base.I32_rem_s(W, k)
							o = h + d + X
							Y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[199])))
							if o < Y {
							} else {
								Z = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[200])))
								if Z < o {
								} else {
									p = i + d + V
									aa = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[201])))
									if p < aa {
									} else {
										ab = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[202])))
										if ab < p {
										} else {
											w = 0
											m.StepsLeft = a - 1
											x = Fn7727(m, l0, i, h)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											ac = Fn7727(m, l0, p, o)
											b = m.M
											a = m.StepsLeft
											s = w
											t = w
											for {
												a--
												if a < 0 {
													a = base.StepsOut(m, a)
												}
												ad = *(*int32)(unsafe.Add(b, uint32(e)+8))
												if uint32(ad) <= uint32(s) {
													break
												}
												ae = *(*int32)(unsafe.Add(b, uint32(e)+12))
												af = *(*int32)(unsafe.Add(b, uint32(ae+t)))
												if af == x {
													m.StepsLeft = a - 1
													Fn7725(m, l0, p, o, x)
													b = m.M
													a = m.StepsLeft
													m.StepsLeft = a - 1
													Fn7725(m, l0, i, h, ac)
													b = m.M
													a = m.StepsLeft
												} else {
												}
												s = s + 1
												t = t + 4
												continue
												break
											}
										}
									}
								}
							}
							i = i + 1
							continue
						}
						break
						break
					}
					h = h + 1
					continue
					break
				}
			}
		}
		y = u
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return y
}
func Fn8035(m *base.Module, l0 float32) int32 {
	var a int32
	if 2139095040 <= uint32(base.I32_reinterpret_f32(l0)&2147483647) {
		if base.F32_gt(l0, float32(0)) != 0 {
			a = 255
		} else {
			a = 0
		}
		return a
	}
	if base.F32_gt(l0, float32(255)) != 0 {
		return 255
	}
	if base.F32_lt(l0, float32(0)) != 0 {
		return 0
	}
	return base.I32_trunc_sat_f32_s(l0)
}
func Fn8043(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, C, h, D, l, n, o, p, E, q, F, G, r, i int32
	var H, c, d, s, I, j, t, u, J, v, K, w, x, f, g, y int32
	var k, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 12722160
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = K
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	goto i
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, g, h, c, r, i, j, k, s, l, d, n, o, t int32
	var u, p, v, w, x, y, z, A, F, B, C, D, G, E, H int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	q = int32(*(*uint8)(unsafe.Add(b, _consts[208])))
	if base.B2i32(e == 0)|base.B2i32(e != q) != 0 {
		i = e
		j = q
		goto a
	}
	f = l1 + 1
	g = 8735681
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto a
	}
	r = 1
	if c == h {
		f = f + r
		g = g + r
		goto b
	}
	i = c
	j = h
a:
	if i-j != 0 {
		goto c
	}
	C = 8458194
d:
	D = l0 - 4
	if uint32(D) <= 3 {
		goto e
	}
	E = 1
f:
	m.StepsLeft = a - 1
	Fn10343(m, 0, E, C, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	k = 8488342
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s == 0 {
		goto h
	}
	l = l1 + 1
	d = k
	n = 43
	o = s
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(n == t)|(base.B2i32(o != u)|base.B2i32(u == t)) != 0 {
		x = d
		y = o
		goto j
	}
	p = 1
	v = d + p
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if w != 0 {
		l = l + p
		d = v
		n = n - p
		o = w
		goto i
	}
	x = v
	y = 0
j:
	z = x
	A = y
k:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if A-F != 0 {
		goto l
	}
	B = k
m:
	C = B
	goto d
h:
	z = k
	A = 0
	goto k
l:
	B = l1
	goto m
e:
	G = *(*int32)(unsafe.Add(b, uint32(D<<2)+uint32(_consts[209])))
	E = G
	goto f
g:
	m.StepsLeft = a
	return
}
func Fn8181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var k, v, l, c, w, x, n, g, o, h, p, y, O, P, z, Q int32
	var d, A, B, R, S, T, C, q, D, U, V, E, e, F, G, r int32
	var i, s, j, t, H, W, X, I, Y, f, J, K, Z, aa, ab, L int32
	var u, N, ac, ad int32
	var ae, af int64
	k = l1 - -64
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+80)))
	l = 16 - v
	if l != 0 {
		base.MemoryFill(m, k+v, l, l)
	} else {
	}
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 16 {
			break
		}
		q = l1 + c
		D = int32(*(*uint8)(unsafe.Add(b, uint32(k+c))))
		*(*uint8)(unsafe.Add(b, uint32(q+16))) = uint8(D)
		U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
		V = D ^ U
		*(*uint8)(unsafe.Add(b, uint32(q+32))) = uint8(V)
		c = c + 1
		continue
		break
	}
	w = 0
	n = w
	o = w
	x = n
	g = o
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(g&255) <= 17 {
			h = 0
			p = x
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if h != 48 {
					y = l1 + h
					O = int32(*(*uint8)(unsafe.Add(b, uint32(p&255)+uint32(_consts[210]))))
					P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
					z = O ^ P
					*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(z)
					h = h + 1
					p = z
					continue
				}
				break
				break
			}
			n = p + g
			o = g + 1
			x = n
			g = o
			continue
		}
		break
		break
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+63)))
	d = 0
	A = Q
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 16 {
			B = d + (l1 + 48)
			R = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
			S = int32(*(*uint8)(unsafe.Add(b, uint32(k+d))))
			T = int32(*(*uint8)(unsafe.Add(b, uint32(S^A&255)+uint32(_consts[210]))))
			C = R ^ T
			*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
			d = d + 1
			A = C
			continue
		}
		break
		break
	}
	E = l1 + 48
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e == 16 {
			break
		}
		u = l1 + e
		N = int32(*(*uint8)(unsafe.Add(b, uint32(E+e))))
		*(*uint8)(unsafe.Add(b, uint32(u+16))) = uint8(N)
		ac = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
		ad = N ^ ac
		*(*uint8)(unsafe.Add(b, uint32(u+32))) = uint8(ad)
		e = e + 1
		continue
		break
	}
	F = 0
	r = F
	s = F
	G = r
	i = s
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(i&255) <= 17 {
			j = 0
			t = G
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if j != 48 {
					H = l1 + j
					W = int32(*(*uint8)(unsafe.Add(b, uint32(t&255)+uint32(_consts[210]))))
					X = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
					I = W ^ X
					*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
					j = j + 1
					t = I
					continue
				}
				break
				break
			}
			r = t + i
			s = i + 1
			G = r
			i = s
			continue
		}
		break
		break
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+63)))
	f = 0
	J = Y
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 16 {
			K = f + (l1 + 48)
			Z = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
			aa = int32(*(*uint8)(unsafe.Add(b, uint32(E+f))))
			ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa^J&255)+uint32(_consts[210]))))
			L = Z ^ ab
			*(*uint8)(unsafe.Add(b, uint32(K))) = uint8(L)
			f = f + 1
			J = L
			continue
		}
		break
		break
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = af
	m.StepsLeft = a
	return
}
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn8355(m, l0, l2, 8686117)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+80)))
			if 16 <= uint32(g) {
				e = -2000
			} else {
				e = 0
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn8183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return
}
func Fn8187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return
}
func Fn8197(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b int32
	var e, f, g, h int64
	d = m.G0
	b = d + -64
	m.G0 = b
	m.StepsLeft = c - 1
	Fn10629(m, b, l1, 64)
	a = m.M
	c = m.StepsLeft
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn8198(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e int32
	var f, g, h int64
	d = m.G0
	b = d + -64
	m.G0 = b
	m.StepsLeft = c - 1
	Fn10629(m, b, l1, 64)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, c int32
	if l1 != 101 {
		c = -1
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		e = Fn8355(m, l0, l2, 8647610)
		b = m.M
		a = m.StepsLeft
		if e != 0 {
			c = e
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(d)+204))
			h = *(*int32)(unsafe.Add(b, uint32(d)+200))
			if uint32(int32(uint32(h)>>3)) <= uint32(g) {
				f = -2000
			} else {
				f = 0
			}
			c = f
		}
	}
	m.StepsLeft = a
	return c
}
func Fn8223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 81985529216486895
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn8237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	return
}
func Fn8238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(b)
	return
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn8355(m, l0, l2, 8513318)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(f)+96))
			if 64 <= uint32(g) {
				e = -2000
			} else {
				e = 0
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn8248(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var h, J, K, aJ, aK, aL, aM, aN, aO, aP, aQ, L, N, O, P, Q int32
	var R, S, T, l, n, o, p, q, r, s, U, V, W, X, Y, Z int32
	var t, aa, i, ab, ac, f, g, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, j, H, k, I, b, c, ad, ae, af, ag, ah, d int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	h = -32
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if h != 0 {
			J = *(*int32)(unsafe.Add(a, uint32(l1+h+32)))
			K = 16711935
			*(*int32)(unsafe.Add(a, uint32(l0+h - -64))) = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
			h = h + 4
			continue
		}
		break
		break
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = aK
	n = aL
	o = aM
	p = aN
	q = aO
	r = aP
	s = aQ
	U = O
	V = P
	W = Q
	X = R
	Y = S
	Z = T
	t = aJ
	aa = L
	i = 0
	ab = N
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if i != 8 {
			ac = i << 11
			f = ac + 10851712
			g = ac + 10850688
			u = l
			v = n
			w = o
			x = p
			y = q
			z = r
			A = s
			B = U
			C = V
			D = W
			E = X
			F = Y
			G = Z
			j = -16
			H = t
			k = aa
			I = ab
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				if j != 0 {
					b = 255
					c = 2
					ad = *(*int32)(unsafe.Add(a, uint32(g+k&b<<(uint(c)%32))))
					ae = ad ^ I
					af = *(*int32)(unsafe.Add(a, uint32(g+ae&b<<(uint(c)%32))))
					ag = af ^ B
					ah = *(*int32)(unsafe.Add(a, uint32(f+ag&b<<(uint(c)%32))))
					d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
					ai = ah ^ C
					aj = *(*int32)(unsafe.Add(a, uint32(f+ai&b<<(uint(c)%32))))
					ak = aj ^ D
					al = *(*int32)(unsafe.Add(a, uint32(g+ak&b<<(uint(c)%32))))
					am = al ^ E
					an = *(*int32)(unsafe.Add(a, uint32(g+am&b<<(uint(c)%32))))
					ao = an ^ F
					ap = *(*int32)(unsafe.Add(a, uint32(f+ao&b<<(uint(c)%32))))
					aq = ap ^ G
					ar = *(*int32)(unsafe.Add(a, uint32(f+aq&b<<(uint(c)%32))))
					as = ar ^ A
					at = *(*int32)(unsafe.Add(a, uint32(g+as&b<<(uint(c)%32))))
					au = at ^ z
					av = *(*int32)(unsafe.Add(a, uint32(g+au&b<<(uint(c)%32))))
					aw = av ^ y
					ax = *(*int32)(unsafe.Add(a, uint32(f+aw&b<<(uint(c)%32))))
					ay = ax ^ x
					az = *(*int32)(unsafe.Add(a, uint32(f+ay&b<<(uint(c)%32))))
					aA = az ^ w
					aB = *(*int32)(unsafe.Add(a, uint32(g+aA&b<<(uint(c)%32))))
					aC = aB ^ v
					aD = *(*int32)(unsafe.Add(a, uint32(g+aC&b<<(uint(c)%32))))
					aE = aD ^ u
					aF = *(*int32)(unsafe.Add(a, uint32(f+aE&b<<(uint(c)%32))))
					aG = aF ^ (ad ^ H)
					aH = *(*int32)(unsafe.Add(a, uint32(f+aG&b<<(uint(c)%32))))
					u = base.I32_rotr(aH^aE, d)
					v = base.I32_rotr(aF^aC, d)
					w = base.I32_rotr(aD^aA, d)
					x = base.I32_rotr(aB^ay, d)
					y = base.I32_rotr(az^aw, d)
					z = base.I32_rotr(ax^au, d)
					A = base.I32_rotr(av^as, d)
					B = base.I32_rotr(aj^ag, d)
					C = base.I32_rotr(al^ai, d)
					D = base.I32_rotr(an^ak, d)
					E = base.I32_rotr(ap^am, d)
					F = base.I32_rotr(ar^ao, d)
					G = base.I32_rotr(at^aq, d)
					j = j + 4
					H = base.I32_rotr(aG, d)
					k = base.I32_rotr(k^af^aH, d)
					I = base.I32_rotr(ah^ae, d)
					continue
				}
				break
				break
			}
			l = u
			n = v
			o = w
			p = x
			q = y
			r = z
			s = A
			U = B
			V = C
			W = D
			X = E
			Y = F
			Z = G
			t = H
			aa = k
			i = i + 1
			ab = I
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s ^ T
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r ^ S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q ^ R
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n ^ O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l ^ N
	*(*int32)(unsafe.Add(a, uint32(l0))) = t ^ L
	aI = 32
	base.MemoryFill(m, l0+aI, int32(0), aI)
	m.StepsLeft = e
	return
}
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn8355(m, l0, l2, 8673231)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+72)))
			if 32 <= uint32(g) {
				e = -2000
			} else {
				e = 0
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, g, e, h, f int32
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			e = *(*int32)(unsafe.Add(b, uint32(l0)))
			h = *(*int32)(unsafe.Add(b, uint32((g^int32(uint32(e)>>24))<<2)+uint32(_consts[212])))
			*(*int32)(unsafe.Add(b, uint32(l0))) = h ^ e<<8
			f = 1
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
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, e, g, h, f int32
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			e = *(*int32)(unsafe.Add(b, uint32(l0)))
			g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			h = *(*int32)(unsafe.Add(b, uint32((e^g)&255<<2)+uint32(_consts[213])))
			*(*int32)(unsafe.Add(b, uint32(l0))) = h ^ int32(uint32(e)>>8)
			f = 1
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
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, e, g, h, f int32
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			e = *(*int32)(unsafe.Add(b, uint32(l0)))
			g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			h = *(*int32)(unsafe.Add(b, uint32((e^g)&255<<2)+uint32(_consts[214])))
			*(*int32)(unsafe.Add(b, uint32(l0))) = h ^ int32(uint32(e)>>8)
			f = 1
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
func Fn8266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn8267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	e := m.M
	var h, b, c, d, i, f, g int32
	h = *(*int32)(unsafe.Add(e, uint32(l0)))
	b = l1
	c = l2
	d = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			i = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
			f = (d + i) * 1025
			g = 1
			b = b + g
			c = c - g
			d = int32(uint32(f)>>6) ^ f
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(e, uint32(l0))) = d
	m.StepsLeft = a
	return
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn8355(m, l0, l2, 8510166)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(f)+40))
			if 16 <= uint32(g) {
				e = -2000
			} else {
				e = 0
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn8355(m, l0, l2, 8477712)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(f)+72))
			if 32 <= uint32(g) {
				e = -2000
			} else {
				e = 0
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var g, p, q, d, r, s, e, b, h, i, f, j, k, l, n, o int64
	var t int64
	var u, c int32
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = p ^ (q - l2)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = r ^ (s + l2)
	b = 32
	h = int64(uint64(e) >> (uint(b) % 64))
	i = int64(uint64(d) >> (uint(b) % 64))
	f = 4294967295
	j = e & f
	k = d & f
	l = j * k
	n = int64(uint64(l)>>(uint(b)%64)) + j*i
	o = k*h + n&f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d*g + g*e + h*i + int64(uint64(n)>>(uint(b)%64)) + int64(uint64(o)>>(uint(b)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = l&f | o<<(uint(b)%64)
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	return t ^ e*d
}
func Fn8351(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	_ = k
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4725(m, l0, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[18]))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, d, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn4536(m, 12722264, i, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn8360(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, i, f, g, h, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4986(m, 1, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	e = Fn4986(m, 1, c+d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 1
		g = c - e&(c-f)
		h = e + g
		*(*uint8)(unsafe.Add(b, uint32(h-f))) = uint8(g)
		m.StepsLeft = a
		return h
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn8385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 12722312
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn8396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = d + (l1 + c ^ -1)
	if b != 0 {
		if b != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			base.MemoryCopy(m, e, c, b)
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + b
	} else {
	}
	return
}
func Fn8445(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j int32
	_ = i
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+30)))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = g << 16
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8495(m *base.Module, l0 int32) int32 {
	var b, a, c, d int32
	if 28 <= l0 {
		a = l0 + 8244
	} else {
		if 21 <= l0 {
			a = l0 + 8624
		} else {
			if l0 < 0 {
				b = 10716
			} else {
				b = 8634
			}
			a = b + l0
		}
	}
	c = 94
	d = base.I32_div_s(a, c)
	return d<<8 + 8448 | (a - d*c + 33)
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, e, f int32
	b = l2
	c = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b <= c {
		goto b
	}
	d = (b + c) >> 1
	e = l1 + d<<2
	f = int32(*(*uint16)(unsafe.Add(g, uint32(e))))
	if uint32(l0) < uint32(f) {
		goto c
	}
	if uint32(f) < uint32(l0) {
		goto d
	}
	m.StepsLeft = a
	return e + 2
b:
	m.StepsLeft = a
	return 0
c:
	b = d
	goto a
d:
	c = d + 1
	goto a
}
func Fn8546(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, k, c, f, l, n, o, d int32
	_ = n
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if g&15 != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c
a:
	m.StepsLeft = a
	return d
c:
	e = -1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		d = e
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn8551(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k int32
	_, _ = g, j
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if d&15 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, -1, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn8555(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, k, c, f, l, n, o, d int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if g&15 != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
a:
	m.StepsLeft = a
	return d
c:
	e = -1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		d = e
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn8561(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, e, f, g, h, i, k, l, j, n, o, d, p, q, r, s int32
	_ = p
	a = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if a != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	r = Fn8548(m, l0)
	b = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = c
	return r
c:
	e = 0
	f = 1
	g = 92
	if base.B2i32(f|(base.B2i32(a == g)|base.B2i32(a == 39)|(base.B2i32(a == 34)|base.B2i32(uint32(g) < uint32(a-33)))) == e)|(base.B2i32(f|base.B2i32(25 < uint32(a&-33-65)) == e)|base.B2i32(f|base.B2i32(9 < uint32(a-48)) == e)) == e {
		goto e
	}
	d = a + 65248
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4556
	m.StepsLeft = c - 1
	p = Fn8560(m, d, l0)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4557
	goto d
e:
	if 1|base.B2i32(a != 32) == 0 {
		goto f
	}
	h = a - 65377
	i = base.B2i32(62 < uint32(h))
	if i|0 == 0 {
		goto g
	}
	if i|1 == 0 {
		goto h
	}
	j = base.B2i32(62 < uint32(h))
	if j|0 == 0 {
		goto i
	}
	if j|1 != 0 {
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))))
	d = o | 12288
	goto a
f:
	d = 12288
	goto a
j:
	d = a
	goto a
g:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a-65376)+uint32(_consts[215]))))
	d = k | 12288
	goto a
h:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a-65376)+uint32(_consts[216]))))
	d = l | 12288
	goto a
i:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))))
	d = n | 12288
	goto a
b:
	m.StepsLeft = c
	return 0
}
func Fn8571(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, k, c, f, l, n, o, d int32
	_ = n
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 17 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c
a:
	m.StepsLeft = a
	return d
c:
	e = -1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		d = e
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn8573(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, k, l, n, o, e, c int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+29)))
	if f != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = e
	c = e
a:
	m.StepsLeft = a
	return c
c:
	d = -1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 126, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 125, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn8595(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = l0 - 33
	if int32(1)<<(uint(a)%32)&-1140850113 != 0 {
		goto a
	}
	b = 0
b:
	if b != 0 {
		goto c
	}
	c = l0 - 91
	if base.B2i32(uint32(c) <= 5)&base.B2i32(c != 1)|base.B2i32(uint32(l0-123) < 3) == 0 {
		return 0
	}
c:
	return 1
a:
	b = base.B2i32(uint32(a) <= 31)
	goto b
}
func Fn8597(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k int32
	_, _ = g, j
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if d != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, -1, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn8607(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k int32
	_, _ = g, j
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, -1, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn8681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, d, g, e int32
	c = l0&16777215<<2 + 11613636
	b = l1
	d = int32(uint32(l0) >> 24)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			g = *(*int32)(unsafe.Add(f, uint32(c)))
			*(*int32)(unsafe.Add(f, uint32(b))) = g
			e = 4
			c = c + e
			b = b + e
			d = d - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return b
}
func Fn8682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, n, o, e, f, k, i, p, q, r, s, g, h, l, j int32
	var t, u int32
	if l1 == 0 {
		goto a
	}
	c = l1 - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l0) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	n = int32(*(*uint16)(unsafe.Add(b, _consts[219])))
	o = int32(*(*uint16)(unsafe.Add(b, _consts[220])))
	e = n - 1
	f = o
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e < f {
		goto c
	}
	k = int32(uint32(e+f) >> 1)
	i = k & 2147483646
	p = *(*int32)(unsafe.Add(b, uint32(k<<2|4)+uint32(_consts[221])))
	if uint32(p) < uint32(d) {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[221])))
	if uint32(q) <= uint32(d) {
		goto c
	}
	e = i - 2
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	if f <= e {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(b, _consts[222])))
	s = int32(*(*uint16)(unsafe.Add(b, _consts[219])))
	g = r - 1
	h = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto e
	}
	l = int32(uint32(g+h) >> 1)
	j = l & 2147483646
	t = *(*int32)(unsafe.Add(b, uint32(l<<2|4)+uint32(_consts[221])))
	if uint32(t) < uint32(d) {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[221])))
	if uint32(u) <= uint32(d) {
		goto e
	}
	g = j - 2
	goto d
c:
	goto h
g:
	f = i + 2
	goto b
i:
	m.StepsLeft = a
	return 1
k:
	if h <= g {
		c = c - 4
		goto f
	}
	goto a
e:
	goto k
j:
	h = j + 2
	goto d
}
func Fn8694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, i, e, j, o, p, N, w, f, q, k, x, y, z, A, B int32
	var C, c, r, g, l, s, t, O, D, h, u, n, E, F, G, H int32
	var I, J, d, K, L int32
	v = 0
	m.StepsLeft = a - 1
	i = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if i != -1 {
		goto e
	}
	f = l1
	q = 0
	k = v
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = k
		goto a
	}
	if q == 0 {
		goto g
	}
	A = q
	B = k
h:
	C = 1
	f = f + C
	q = A - C
	k = B
	goto f
i:
	r = 0
	if i != -1 {
		goto j
	}
	h = l1
	u = 0
	n = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		d = n
		goto b
	}
	if u == 0 {
		goto l
	}
	H = u
	I = n
m:
	J = 1
	h = h + J
	u = H - J
	n = I
	goto k
a:
	goto i
c:
	c = 0
	goto a
e:
	e = l1
	j = i
	o = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		c = o
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8705(m, e, l0)
	b = m.M
	a = m.StepsLeft
	if uint32(j) < uint32(p) {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if N == 92 {
		goto o
	}
	w = o
p:
	e = e + p
	j = j - p
	o = w
	goto n
o:
	w = e
	goto p
g:
	m.StepsLeft = a - 1
	y = Fn8705(m, f, l0)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto c
	}
	if 92 == x {
		goto q
	}
	z = k
r:
	A = y
	B = z
	goto h
q:
	z = f
	goto r
s:
	K = 0
	if base.B2i32(c == r)|base.B2i32(d == K) == K {
		goto t
	}
	if c != 0 {
		goto u
	}
	if d != 0 {
		goto v
	}
	L = l1
w:
	m.StepsLeft = a
	return L
b:
	goto s
d:
	d = 0
	goto b
j:
	g = l1
	l = i
	s = r
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		d = s
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn8705(m, g, l0)
	b = m.M
	a = m.StepsLeft
	if uint32(l) < uint32(t) {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O == 47 {
		goto y
	}
	D = s
z:
	g = g + t
	l = l - t
	s = D
	goto x
y:
	D = g
	goto z
l:
	m.StepsLeft = a - 1
	F = Fn8705(m, h, l0)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto d
	}
	if 47 == E {
		goto A
	}
	G = n
B:
	H = F
	I = G
	goto m
A:
	G = h
	goto B
t:
	if !(uint32(d) < uint32(c)) {
		m.StepsLeft = a
		return d + 1
	}
	m.StepsLeft = a
	return c + 1
u:
	m.StepsLeft = a
	return c + 1
v:
	L = d + 1
	goto w
}
func Fn8696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i int32
	var j int64
	_ = h
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[224])) = c
	d = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, _consts[226])) = d
	j = *(*int64)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[228])) = j
	*(*int32)(unsafe.Add(a, _consts[229])) = 0
	m.StepsLeft = b - 1
	Fn8697(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, _consts[230]))
	m.StepsLeft = b - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn8705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, b int32
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto c
	}
	d = 2
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e&d != 0 {
		b = d
		goto b
	}
	f = 4
	if e&f != 0 {
		b = f
		goto b
	}
a:
	b = 1
b:
	return b
c:
	if l0 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	return h
}
func Fn8728(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	switch l0 + 4 {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
	}
	if l0 == -16 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn4474(m, 8465786, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8691262, 0)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	b = 0
	m.StepsLeft = a - 1
	Fn10345(m, b, 2, 8465970, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn8749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = i
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	e = *(*int32)(unsafe.Add(b, _consts[231]))
	f = *(*int32)(unsafe.Add(b, _consts[228]))
	m.StepsLeft = a - 1
	g = Fn8667(m, l0, l1, l3, l2, e, f, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	i = 12722556
	j = *(*int32)(unsafe.Add(b, _consts[229]))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[229])) = j + k
	m.G0 = c + 16
	m.StepsLeft = a
	return g
}
func Fn8750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k int32
	if l4 == 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[232])))
	m.StepsLeft = a - 1
	c = Fn8751(m, l0, l1, l3, l4, g, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		e = c
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn10345(m, d, 2, 8528697, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	j = Fn8749(m, l0, l1, l2, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
c:
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	e = f
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn8781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, a, f, d, g, h int32
	e = l1 + l2<<2
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a) < uint32(e) {
		goto c
	}
d:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(e))
a:
	a = a + 16
	goto b
c:
	f = *(*int32)(unsafe.Add(c, uint32(a+8)))
	d = l0 - f
	g = *(*int32)(unsafe.Add(c, uint32(a)))
	if uint32(d) < uint32(g) {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(a+4)))
	if uint32(h) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l3))) = d
	goto d
}
func Fn8808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, k, f int32
	g = *(*int32)(unsafe.Add(b, _consts[233]))
	if l2 != 0 {
		goto a
	}
	c = g
b:
	h = *(*int32)(unsafe.Add(b, _consts[234]))
	if l2 != 0 {
		goto c
	}
	d = h
d:
	if d == 1 {
		goto e
	}
f:
	e = 0
	m.StepsLeft = a - 1
	j = Fn8751(m, l0, l1, c, d, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	f = j
h:
	m.StepsLeft = a
	return f
a:
	c = l2
	goto b
c:
	d = l3
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i == 11569280 {
		f = 0
		goto h
	}
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn8813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, e, l int32
	_ = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	c = Fn4766(m, d+16, f, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4537(m, l3, c, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn8814(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8389199, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = 2
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	l = Fn8815(m, 0, j, k, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto c
d:
	e = 3
	goto e
}
func Fn8823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j, k int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8389055, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn8824(m, 0, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8825(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, d, f, i, j, g, k, l, n, o int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = e - 56
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f&33554432 != 0 {
		goto b
	}
	if f&16777216 != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	g = base.B2i32(j == 8)
d:
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn8827(m, e, 0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	d = i - 56
	goto a
c:
	g = 1
	goto d
e:
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8601055, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
f:
	m.StepsLeft = a
	return
}
func Fn8828(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8389199, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn8825(m, l0+16, h)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8829(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8389199, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn8830(m, 0, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	g = Fn709(m, f, 8513353, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*uint16)(unsafe.Add(c, uint32(e-32))) = uint16(i)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn8860(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, j, o, p, k, l, d, q, h, e, r, s, i, f, t int32
	var u, g, v, w int32
	_ = v
	m.StepsLeft = a - 1
	c = Fn8817(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j == -1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	k = 4
	l = 0
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if q&k != 0 {
		goto e
	}
	i = 8
	f = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == d {
		g = d
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+16))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t+i))))
	if u != 0 {
		goto c
	}
	i = i + 24
	f = f + 1
	goto f
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn8831(m, c, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	v = Fn8832(m, l0, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(p+j*12+k))) = g
	goto g
e:
	h = 8
	e = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == d {
		g = d
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r+h))))
	if s == 0 {
		h = h + 16
		e = e + 1
		goto h
	}
	g = e
	goto a
c:
	g = f
	goto a
	goto c
}
func Fn8864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, y, q, r, z, A, s, B, j, d, k, C, t, u int32
	var g, l, D, E, v, h, n, F, G, i, w, H, x, f, I, J int32
	var K, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o - 56
	m.StepsLeft = b - 1
	c = Fn8817(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = o - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto d
	}
	s = r
e:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(B+s*12+4)))
	if uint32(d) < uint32(j) {
		goto f
	}
	k = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = C & 4
	if t != 0 {
		goto h
	}
	v = 1
	h = d
	n = d*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == k {
		e = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	if G != 0 {
		i = h
		w = v
		goto c
	}
	h = h + 1
	n = n + 24
	goto i
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn8831(m, c, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	s = A
	goto e
j:
	m.StepsLeft = b
	return
f:
	k = j
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto j
c:
	if uint32(j) <= uint32(i) {
		e = w
		goto a
	}
	if t != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = H + i*24
	f = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if f != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
m:
	e = 4
	goto a
h:
	u = 1
	g = d
	l = d<<4 | 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		e = u
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
	if E != 0 {
		i = g
		w = u
		goto c
	}
	g = g + 1
	l = l + 16
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	m.StepsLeft = a - 1
	c = Fn4959(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = g + 1
		*(*uint8)(unsafe.Add(b, uint32(c)+72)) = uint8(base.B2i32(l2 != 0))
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11674976
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8885(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, x, o, p, y, z, q, A, e, d, i, B, r, f int32
	var j, C, D, g, k, E, F, h, G, s, H, I, t, u, v, w int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	n = l - 56
	m.StepsLeft = a - 1
	c = Fn8817(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = l - 36
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == -1 {
		goto e
	}
	q = p
f:
	A = *(*int32)(unsafe.Add(b, _consts[4]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(A+q*12+4)))
	if uint32(d) < uint32(e) {
		goto g
	}
	i = d
h:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = B & 4
	if r == 0 {
		goto i
	}
	g = d
	k = d<<4 | 8
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == i {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+k))))
	if F != 0 {
		h = g
		goto c
	}
	g = g + 1
	k = k + 16
	goto j
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn8831(m, c, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	q = z
	goto f
d:
	if v == 3 {
		goto k
	}
	w = 0
l:
	m.StepsLeft = a
	return w
g:
	i = e
	goto h
b:
	v = 3
	goto d
c:
	G = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		goto m
	}
	s = 2
n:
	if G|r != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	I = *(*int32)(unsafe.Add(b, uint32(H+h*24)+20))
	if I != 0 {
		goto p
	}
	t = 2
q:
	u = t
r:
	v = u
	goto d
i:
	f = d
	j = d*24 + 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == i {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+j))))
	if D != 0 {
		h = f
		goto c
	}
	f = f + 1
	j = j + 24
	goto s
m:
	s = 3
	goto n
o:
	u = s
	goto r
p:
	t = 1
	goto q
k:
	w = -1
	goto l
}
func Fn8887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, y, q, r, z, A, s, B, j, d, k, C, t, u int32
	var g, l, D, E, v, h, n, F, G, i, w, H, x, f, I, J int32
	var K, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = o - 56
	m.StepsLeft = b - 1
	c = Fn8817(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = o - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto d
	}
	s = r
e:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(B+s*12+4)))
	if uint32(d) < uint32(j) {
		goto f
	}
	k = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = C & 4
	if t != 0 {
		goto h
	}
	v = 1
	h = d
	n = d*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == k {
		e = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	if G != 0 {
		i = h
		w = v
		goto c
	}
	h = h + 1
	n = n + 24
	goto i
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn8831(m, c, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	s = A
	goto e
j:
	m.StepsLeft = b
	return
f:
	k = j
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto j
c:
	if uint32(j) <= uint32(i) {
		e = w
		goto a
	}
	if t != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = H + i*24
	f = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if f != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
m:
	e = 4
	goto a
h:
	u = 1
	g = d
	l = d<<4 | 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		e = u
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
	if E != 0 {
		i = g
		w = u
		goto c
	}
	g = g + 1
	l = l + 16
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn8913(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i - 88
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn8914(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if n&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 6
	goto e
}
func Fn8918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, j, e, k, c, l, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 88
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+80))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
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
g:
	m.StepsLeft = b
	return
b:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8591515, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	goto d
e:
	f = 6
	goto f
}
func Fn8927(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn8928(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn8929(m, e, 1)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8934(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn8935(m, e, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn8929(m, e, 1)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8935(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, e, h, c, i, j, k, l int32
	if l1 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8567803, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	i = *(*int32)(unsafe.Add(b, uint32(c)+64))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = l + 1
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn8930(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		c = g
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn8936(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if i == -1 {
		goto c
	}
	f = d - 120
	m.StepsLeft = a - 1
	Fn8928(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8937(m, c, f)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8938(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if i == -1 {
		goto c
	}
	f = d - 120
	m.StepsLeft = a - 1
	Fn8935(m, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8937(m, c, f)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8941(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, j, k, c, l, n int32
	_ = l
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if h == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d-120)))
	k = *(*int32)(unsafe.Add(b, uint32(d-104)))
	c = 0
	m.StepsLeft = a - 1
	l = Fn114(m, j, k, c, 8501453, 11, l1, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8959(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn8928(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-40)))
	m.StepsLeft = a - 1
	Fn8960(m, e, k)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8966(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn8928(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-16)))
	m.StepsLeft = a - 1
	Fn4566(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8967(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8968(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if j&65536 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	e = 3
	goto d
}
func Fn8984(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-96)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 2
	goto e
}
func Fn8987(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-96)))
	j = *(*int32)(unsafe.Add(b, uint32(e)+64))
	k = *(*int32)(unsafe.Add(b, uint32(j)+16))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, e)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8996(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j, k, l, n, o, p int32
	_ = o
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	i = *(*int32)(unsafe.Add(b, uint32(d)+64))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn8995(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
e:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	o = Fn8929(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn9005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, j, d, k, l, n, o, e int32
	_ = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i|base.B2i32(c == 0) != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	n = Fn4551(m, l, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
e:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
b:
	e = 2
	goto e
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto d
}
func Fn9018(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, l, h, E, n, o, p, q, F, r, G, H, s int32
	var i, I, c, d, t, J, j, u, v, K, w, L, x, y, f, g int32
	var z, k, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4+168)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 120
	base.MemoryFill(m, e, int32(0), l)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -1
	h = e + l
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 152
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != i+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn9024(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(c-88)))
	g = *(*int32)(unsafe.Add(a, uint32(c-84)))
	d = *(*int32)(unsafe.Add(a, uint32(f+g*40)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e != 0 {
		m.StepsLeft = b - 1
		m.T0[e].(func(*base.Module, int32, int32))(m, d, l1)
		a = m.M
		b = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return
}
func Fn9031(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, f, i, d, j, k, l int32
	_ = j
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if e == 0 {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c-4120))) = d
	m.StepsLeft = a - 1
	j = Fn3139(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9032(m, c-4168)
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
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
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
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9033(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c-4120)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn9034(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn9038(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if h == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c-4104))))
	if j != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	e = 3
	goto d
}
func Fn9039(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, d, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn9027(m, g-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	j = *(*int32)(unsafe.Add(b, _consts[15]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto d
	}
	d = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
d:
	d = 6
	goto e
}
func Fn9054(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, l, f, n, c, g, o, p, q, r, d, h, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(e-4128)))
	if l == 0 {
		goto c
	}
	c = e - 4104
	g = 0
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o != 46 {
		d = g
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if p == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if q != 46 {
		d = g
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	d = base.B2i32(r == 0)
a:
	h = d
e:
	if h != 0 {
		goto f
	}
	i = 2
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
h:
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
		goto h
	}
	m.StepsLeft = a
	return
d:
	h = 1
	goto e
f:
	i = 3
	goto g
}
func Fn9055(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8632701, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn9056(m, h-4168, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9096(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c != 0 {
		goto c
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 0
	goto d
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4647(m, l0+56)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = 0
	goto f
}
func Fn9097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, n, c, d, h, o, i, p, q, r, e, g, j, s int32
	var t, u int32
	m.StepsLeft = a - 1
	k = Fn9104(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if base.B2i32(n&4 == 0)|f != 0 {
		goto e
	}
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == c {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	i = 9
	if o&i != i {
		e = c
		goto b
	}
	switch h - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		e = c
	}
b:
	g = e
c:
	if g != 0 {
		goto i
	}
	j = 0
j:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn9096(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn9104(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto d
e:
	j = f
	goto j
f:
	g = 1
	goto c
h:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if q != 13 {
		e = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	e = base.B2i32(r == 10)
	goto b
g:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	g = base.B2i32(p == 10)
	goto c
}
func Fn9098(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-4128)))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn3128(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn9105(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, g, f, h, i, j, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 9
	if g&f != f {
		d = b
		goto a
	}
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		d = b
	}
a:
	return d
b:
	return 1
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if i != 13 {
		d = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	d = base.B2i32(j == 10)
	goto a
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	return base.B2i32(h == 10)
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn3102(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+116)))
	if d != 1 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn10345(m, c, 8192, 8700185, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[6]))
	if f != 0 {
		m.StepsLeft = a
		return -500
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
}
func Fn9120(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-4128)))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn3137(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	e = 2
	goto e
}
func Fn9121(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-4128)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if e == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn9124(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-4128)))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn3144(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8576671, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i int32
	if l2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn9138(m, g-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11683024
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8566982, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c-4156)))
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8540388, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	h = Fn4428(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn9178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 1
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8508390, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, uint32(h-12))) = i
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn9195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	_ = k
	d = *(*int32)(unsafe.Add(b, _consts[235]))
	if d != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f == 8 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4419(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8581311, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	k = Fn4562(m, l0+-64, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if g&4 == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn9203(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4647(m, d+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn4369(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn9204(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8389199, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h-24)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9205(m, i, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9207(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-24)))
	m.StepsLeft = a - 1
	Fn9208(m, f, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 0 {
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
	i = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	j = Fn506(m, i, 8543314, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9209(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-24)))
	m.StepsLeft = a - 1
	Fn9210(m, f, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 0 {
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
	i = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	j = Fn506(m, i, 8543274, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9214(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d int32
	_ = i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = Fn9215(m, h, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k != 0 {
		goto c
	}
	d = 3
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	d = 2
	goto d
}
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var d, e, f, g, b, c, h int32
	d = 0
	if l2 != 0 {
		e = d
	} else {
		e = 4
	}
	if l2 != 0 {
		f = 4
	} else {
		f = 0
	}
	g = l0 + f
	b = d
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = *(*int32)(unsafe.Add(i, uint32(g)))
		h = 0
		if base.B2i32(c == h)|base.B2i32(l1 <= b) == h {
			g = c + e
			b = b + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return c
}
func Fn9250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, f, k, c, d, g, h int32
	e = 0
	if e < l1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = -1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	h = e
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a - 1
	i = Fn9251(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i == -1 {
		h = -1
		goto b
	}
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = l1<<4 - f
	d = k + f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
	g = 16
	c = c - g
	d = d + g
	goto d
}
func Fn9251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e int32
	c = -1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	if l1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
b:
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	d = Fn4992(m, l1, 16, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d == 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn9252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	g := m.M
	var d, e, h, b, c, f int32
	d = 4
	e = l1 << (uint(d) % 32)
	h = *(*int32)(unsafe.Add(g, uint32(l0)+4))
	b = l2<<(uint(d)%32) - e
	c = h + e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != 0 {
			*(*int32)(unsafe.Add(g, uint32(c)+8)) = 1
			f = 16
			b = b - f
			c = c + f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn9259(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	d = f << 4
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	goto b
d:
	e = d - 16
	m.StepsLeft = a - 1
	Fn4647(m, e+c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		d = e
		goto c
	}
e:
	m.StepsLeft = a
	return
}
func Fn9260(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn709(m, f, 8389199, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn9261(m, i-16, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn9265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j, k int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8389055, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn9266(m, h-16, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9267(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8389199, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn9268(m, h-16, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4959(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11689904
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8566982, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9271(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, f, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[237]))
	if c == e {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+248))
	f = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if e == h {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn3205(m, f, l0, c, d, 1, l1, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn9268(m, l0-16, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn9282(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, d, b, h, i, e, j, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	h = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	*(*int32)(unsafe.Add(c, uint32(b))) = h
	i = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	m.StepsLeft = a - 1
	e = Fn9264(m, i-d, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if e != 0 {
		f = e
	} else {
		f = 12715888
	}
	m.StepsLeft = a
	return f
}
func Fn9289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, i, j, f int32
	_ = i
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if d&1 != 0 {
		goto a
	}
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(d&2 == c) != 0 {
		f = c
		goto b
	}
	e = 8685694
c:
	h = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	i = Fn506(m, h, e, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	f = -1
b:
	m.StepsLeft = a
	return f
a:
	e = 8685601
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn9291(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, e, i, j, k, l, n, o, p, q int32
	_ = p
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = 16
	d = l0 + c
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - c
	m.StepsLeft = a - 1
	i = Fn9289(m, e, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	l = Fn9292(m, k, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	p = Fn506(m, o, 8480526, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn9314(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-16)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(c-12)))
	m.StepsLeft = a - 1
	Fn9299(m, l1, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn9333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn4954(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	e = Fn4986(m, 64, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = 64
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		*(*int32)(unsafe.Add(b, uint32(c)+28)) = l3
		*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9340(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, i, j, h, k, e, l, n, o, p, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	g = f - 16
	m.StepsLeft = a - 1
	i = Fn9289(m, g, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	k = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if k == 0 {
		c = d
		goto a
	}
	e = l0 + 80
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if l != 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	o = *(*int32)(unsafe.Add(b, uint32(f-12)))
	m.StepsLeft = a - 1
	Fn9299(m, e, n, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn9342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, e, f, i, g, j int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	e = 128
c:
	m.StepsLeft = a - 1
	f = Fn3209(m, l0, d, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
e:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
b:
	e = d
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	if l1 != 0 {
		goto f
	}
	g = 8762000
g:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = g
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8454235, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	g = 8596965
	goto g
}
func Fn9343(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	_ = h
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&64 != 0 {
		d = 6
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = g + 1
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	h = Fn4536(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn9358(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = g
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	g = Fn4445(m, c+12, 0, 8625850, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l1))) = k
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn9361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = *(*int32)(unsafe.Add(b, _consts[238]))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
b:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, _consts[238])) = 0
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn9363(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, d, j, k, c, l, n, g, o, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if i == 0 {
		h = l0
		goto b
	}
	e = l0
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn9364(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+92))
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn9364(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+92))
	if n == 0 {
		h = c
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn9364(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != c {
		e = c
		f = g
		goto d
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return d
}
func Fn9373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var c, r, h, i, j, e, f, k, l, n, g, o, p, q, a int32
	c = 0
	if l1 == c {
		a = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	h = base.B2i32(r == 47)
	i = l1 - h
	if uint32(i) < 5 {
		a = c
		goto a
	}
	j = l0 + h
	e = j
	f = 8476369
	k = 5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	if l == n {
		goto c
	}
	p = l - n
d:
	if p != 0 {
		a = c
		goto a
	}
	if i == 5 {
		a = 1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(j)+5)))
	a = base.B2i32(q == 47) | base.B2i32(q == 92)
a:
	m.StepsLeft = b
	return a
c:
	g = 1
	o = k - g
	if o != 0 {
		e = e + g
		f = f + g
		k = o
		goto b
	}
	p = 0
	goto d
}
func Fn9376(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, e, c int32
	d = -1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if f != 0 {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+237)))
	if g&1 != 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn4559(m, 12724104, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[239])) = 0
	e = 0
	*(*int32)(unsafe.Add(b, _consts[240])) = e
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn9444(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, h, c, i, j, k int32
	_ = j
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	c = *(*int32)(unsafe.Add(b, uint32(d-h)))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+237)))
	if i&1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4561(m, 12724060, c, 4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
}
func Fn9460(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, c, j, e, k, l, n, o int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	c = *(*int32)(unsafe.Add(b, uint32(d-i)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+236)))
	o = n | 16
	*(*uint16)(unsafe.Add(b, uint32(c)+236)) = uint16(o)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[241]))
	e = 0
	m.StepsLeft = a - 1
	k = Fn527(m, j, e, 8424986, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn9473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if e&4 != 0 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[242])))
	if f == 0 {
		goto c
	}
b:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[243])))
	if h != 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if i&16 == 0 {
		b = c
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = 2
a:
	return b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if g&32 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, k, h, l, n, i, c int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(b, uint32(e)+106)))
	if f&4|f&8 != 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	g = j & 61440
	if g == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == k {
		c = d
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	l = Fn9382(m, e, l1+4, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	i = h
d:
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	i = 2
	goto d
}
func Fn9475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if d&4 != 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if e == c&61440 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
			f = d | 2
			*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(f)
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c&-61441 | e
		}
	}
	return 0
}
func Fn9498(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, e, k, l, n int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(c-i)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[241]))
	e = 0
	m.StepsLeft = a - 1
	k = Fn527(m, j, e, 8425037, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn9501(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, l, n, o, f int32
	_ = l
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	d = *(*int32)(unsafe.Add(b, uint32(c-j)))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d)+106)))
	if o&1 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, _consts[241]))
	e = 0
	m.StepsLeft = a - 1
	l = Fn527(m, k, e, 8425037, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	f = 3
	goto d
}
func Fn9504(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, d, n, e, o, p, f, q, r, g, h int32
	_ = o
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	d = *(*int32)(unsafe.Add(b, uint32(c-l)))
	if d == 0 {
		goto b
	}
	f = d + 24
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = base.B2i32(r != 0)
d:
	if g != 0 {
		goto e
	}
	h = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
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
b:
	n = *(*int32)(unsafe.Add(b, _consts[241]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn527(m, n, e, 8425037, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	g = 1
	goto d
e:
	h = 3
	goto f
}
func Fn9612(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	if e&4 == 0 {
		m.StepsLeft = a
		return l0
	}
	m.StepsLeft = a - 1
	d = Fn4963(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	base.MemoryCopy(m, d, l0, int32(156))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = h + 1
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	m.StepsLeft = a
	return d
}
func Fn9618(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l int32
	_ = i
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f-32)))
	c = *(*int32)(unsafe.Add(b, uint32(g)+48))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, _consts[244]))
	m.StepsLeft = a - 1
	i = Fn506(m, h, 8465161, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn9627(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var q, r, j, b, s, k, l, n, d, e, f, g, t, u, o, p int32
	var h, i int32
	q = *(*int32)(unsafe.Add(a, _consts[245]))
	if l0 != q {
		i = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[106]))
	j = *(*int32)(unsafe.Add(a, uint32(r)+100))
	b = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != s {
		i = 0
		goto a
	}
	k = 16
	l = l1 + k
	n = j + k
	if l == n {
		goto c
	}
	d = l
	e = n
	f = b
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 0 {
		goto e
	}
	g = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))))
	if o == p {
		d = d + g
		e = e + g
		f = f - g
		goto d
	}
	h = o - p
b:
	i = base.B2i32(h == 0)
a:
	m.StepsLeft = c
	return i
c:
	h = 0
	goto b
e:
	h = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto b
}
func Fn9629(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	if e&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn4422(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn9692(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9581(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[244]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn9709(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn9581(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[244]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn9721(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&16 != 0 {
		goto b
	}
	if e&512 != 0 {
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j + (k-32)&-16
a:
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f + g<<4
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 12 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	return i
}
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, n, o, v, w, e, f, x, p, g, q, c, d, y, r int32
	var z, A, s, h, t, i, j, B, k int32
	_ = v
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l2 == l {
		k = l0
		goto a
	}
	if l0 != 0 {
		goto e
	}
f:
	n = l + 88
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto g
	}
	e = o
h:
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f+(x|e)<<2)))
	if p == -1 {
		goto b
	}
	g = p + f
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == l1 {
		i = g
		goto c
	}
	c = g
	d = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(y != e) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != z {
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn10583(m, d+16, l1+16, r)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		i = c
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto b
	}
	h = s + f
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != l1 {
		c = h
		d = t
		goto i
	}
	i = h
c:
	j = i
j:
	if j == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	k = B
a:
	m.StepsLeft = b
	return k
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if u&4 != 0 {
		k = l0
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	v = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = w
	goto h
b:
	j = 0
	goto j
k:
	m.StepsLeft = b
	return 0
}
func Fn9829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, h, i, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn3210(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f != 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8572185, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	d = e
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, B, n, o, g, h, p, q, C, D, r, c, s, d, t, E int32
	var u, v, i, j, w, x, F, G, y, e, z, f, A, k int32
	l = 0
	if l0&1|base.B2i32(l1 == l2) != 0 {
		goto c
	}
	if base.B2i32(l2 == 0)|base.B2i32(3 < uint32(l0)) != 0 {
		k = l
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if B&1 != 0 {
		goto e
	}
	r = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(c == l1)
	if c == l1 {
		d = s
		goto a
	}
	if c != 0 {
		r = c
		goto f
	}
	d = s
a:
	t = d
g:
	if t != 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if E&1 != 0 {
		goto h
	}
	y = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(e == l2)
	if e == l2 {
		f = z
		goto b
	}
	if e != 0 {
		y = e
		goto i
	}
	f = z
b:
	A = f
j:
	if A == 0 {
		k = l
		goto d
	}
c:
	k = 1
d:
	m.StepsLeft = a
	return k
e:
	n = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if n == 0 {
		goto k
	}
	o = n + 1
	g = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = o - 1
	p = 0
	q = base.B2i32(h != p)
	if h == p {
		d = q
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	D = *(*int32)(unsafe.Add(b, uint32(C+g)))
	if D != l1 {
		o = h
		g = g + 4
		goto l
	}
	d = q
	goto a
k:
	t = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if u == 0 {
		goto m
	}
	v = u + 1
	i = 0
n:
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
	F = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	G = *(*int32)(unsafe.Add(b, uint32(F+i)))
	if G != l2 {
		v = j
		i = i + 4
		goto n
	}
	f = x
	goto b
m:
	A = 0
	goto j
}
func Fn9843(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1391(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[244]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn9923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, d, j, f, u, v, w, x, k, i, y, z, A, l, B int32
	var n, c, g, C, D, E, o, F, G, p, H, I, h, q, J, r int32
	var s int32
	e = 0
	t = m.G0
	d = t - 4240
	m.G0 = d
	j = 144
	base.MemoryFill(m, d, e, j)
	f = d + j
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(v) {
		h = e
	} else {
		m.StepsLeft = b - 1
		w = Fn9941(m, l1)
		a = m.M
		b = m.StepsLeft
		if w == -1 {
			h = e
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			i = *(*int32)(unsafe.Add(a, uint32(k)+12))
			y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(x+(i+y<<1)-4086) < 4294963199 {
				h = e
			} else {
				if i != 0 {
					base.MemoryCopy(m, f, k+16, i)
				} else {
				}
				z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				l = f + A
				B = 47
				*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(B)
				n = l1 + 16
				c = l + 6
				g = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					if g < C {
						D = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
						E = 47
						*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(E)
						*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(D)
						c = c + 2
						g = g + 1
						continue
					}
					break
					break
				}
				o = c - 5
				F = int32(*(*uint8)(unsafe.Add(a, _consts[246])))
				*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(F)
				G = *(*int32)(unsafe.Add(a, _consts[247]))
				*(*int32)(unsafe.Add(a, uint32(o))) = G
				p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				if p != 0 {
					base.MemoryCopy(m, c, n, p)
				} else {
				}
				H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				I = 0
				*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(I)
				h = f
			}
		}
	}
	if h != 0 {
		q = 0
		m.StepsLeft = b - 1
		J = Fn10672(m, f, d, q)
		a = m.M
		b = m.StepsLeft
		if J != 0 {
			r = -1
		} else {
			r = q
		}
		s = r
	} else {
		s = -1
	}
	m.G0 = d + 4240
	m.StepsLeft = b
	return s
}
func Fn9925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, d, e, s, t, u, v, k, i, w, x, y, l, z, n int32
	var c, f, A, B, C, o, D, E, p, F, G, g, q, H, I, J int32
	var j int32
	h = 0
	r = m.G0
	d = r - 4096
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= uint32(t) {
		g = h
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn9941(m, l1)
	a = m.M
	b = m.StepsLeft
	if u == -1 {
		g = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v+(i+w<<1)-4086) < 4294963199 {
		g = h
		goto a
	}
	if i != 0 {
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = d + y
	z = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
	n = l1 + 16
	c = l + 6
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < A {
		goto f
	}
	o = c - 5
	D = int32(*(*uint8)(unsafe.Add(a, _consts[246])))
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(G)
	g = d
a:
	if g == 0 {
		goto i
	}
	q = 0
	m.StepsLeft = b - 1
	H = Fn10451(m, d, q)
	a = m.M
	b = m.StepsLeft
	if H != -1 {
		j = q
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn9917(m, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	j = I
b:
	m.G0 = d + 4096
	m.StepsLeft = b
	return j
c:
	base.MemoryCopy(m, d, k+16, i)
	goto d
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	C = 47
	*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(B)
	c = c + 2
	f = f + 1
	goto e
g:
	base.MemoryCopy(m, c, n, p)
	goto h
i:
	j = -1
	goto b
j:
	m.StepsLeft = b
	return 0
}
func Fn9937(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[248]))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(b, _consts[248])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn9951(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l, i, n, j, c, d, k, s, t, o, p, q, f, g int32
	var u, v, w, r int32
	e = -128
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[249])))
	if h != 0 {
		goto g
	}
h:
	e = e + 4
	goto e
i:
	m.StepsLeft = a
	return r
b:
	goto i
f:
	r = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	i = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == i {
		f = l
		g = i
		goto a
	}
	j = l0 + 1
	c = l
	d = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto k
	}
	if d == k {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn10497(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto c
	}
	f = c
	g = d
a:
	m.StepsLeft = a - 1
	u = Fn10497(m, g)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	w = Fn10497(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w == 0 {
		r = h
		goto b
	}
	goto h
d:
	f = p
	g = i
	goto a
k:
	f = c
	g = d
	goto a
c:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		j = j + o
		c = p
		d = q
		goto j
	}
	goto d
	goto d
}
func Fn9960(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = *(*int32)(unsafe.Add(b, _consts[250]))
	if c == 2 {
		goto a
	}
b:
	m.StepsLeft = a
	return base.B2i32(c == 2)
a:
	d = *(*int32)(unsafe.Add(b, _consts[251]))
	if d == 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(b, _consts[253]))
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, 12724756)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, _consts[250])) = 1
	goto b
c:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[252])))
	if e&1 == 0 {
		goto f
	}
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn9965(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	d = int32(*(*uint8)(unsafe.Add(b, _consts[254])))
	if d != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[255]))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if f != 7 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[256]))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return i
a:
	c = 0
	m.StepsLeft = a - 1
	Fn10345(m, c, 2, 8492467, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn9972(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	e = *(*int32)(unsafe.Add(b, _consts[250]))
	if e == 2 {
		goto a
	}
	c = 1
	g = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if g != c {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414259)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
d:
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533193)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn9980(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn9965(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto d
	}
	d = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	d = 6
	goto e
}
func Fn9986(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[250]))
	if g != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn9962(m, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	c = 0
	m.StepsLeft = a - 1
	Fn10345(m, c, 2, 8492558, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn9995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int32
	m.StepsLeft = a - 1
	Fn316(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[257])) = 0
	e = *(*int32)(unsafe.Add(b, _consts[258]))
	if e == 5693 {
		*(*int32)(unsafe.Add(b, _consts[258])) = 0
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(b, _consts[259])) = c
	base.MemoryFill(m, int32(12619016), c, int32(120))
	m.StepsLeft = a
	return c
}
func Fn10005(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	_, _ = h, k
	f = m.G0
	c = f - 544
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[260]))
	*(*int32)(unsafe.Add(b, uint32(c))) = g * 60
	d = c + 16
	m.StepsLeft = a - 1
	h = Fn880(m, d, 513, 8603031, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	e = 1
	m.StepsLeft = a - 1
	k = Fn1359(m, d, j, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10003(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 544
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, f, g, k, t, c, u, l, n, h, i, o, p, v, w, q int32
	var d, r, e, s int32
	j = -1
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = j + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(k) <= uint32(g) {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	c = *(*int32)(unsafe.Add(b, uint32(t+f)))
	if c == l1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if u&1 != 0 {
		goto d
	}
	q = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(d == l1)
	if d == l1 {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto e
	}
	e = r
a:
	s = e
f:
	if s == 0 {
		j = g
		f = f + 4
		goto c
	}
b:
	m.StepsLeft = a
	return base.B2i32(uint32(g) < uint32(k))
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if l == 0 {
		goto g
	}
	n = l + 1
	h = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = n - 1
	o = 0
	p = base.B2i32(i != o)
	if i == o {
		e = p
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+h)))
	if w != l1 {
		n = i
		h = h + 4
		goto h
	}
	e = p
	goto a
g:
	s = 0
	goto f
}
func Fn10033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, h, f, i, j, g, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8576524, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) <= 3 {
		goto e
	}
	g = c
f:
	m.StepsLeft = a - 1
	k = Fn10035(m, l0, g, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
b:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[261])))
	j = *(*int32)(unsafe.Add(b, uint32(c+i)))
	g = j
	goto f
}
func Fn10034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, k, l, E, n, o, p, q, F, r, G, H, s int32
	var h, I, c, d, t, J, i, u, v, K, w, L, x, y, f, g int32
	var z, j, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 72
	base.MemoryFill(m, e, int32(0), k)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1
	l = e + k
	m.StepsLeft = b - 1
	Fn4356(m, l, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 104
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = h
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	j = 16
	A = z - j
	if A != 0 {
		f = f + j
		g = g + j
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = h
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != h+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto i
}
func Fn10066(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, w, c, l, x, y, f, g, z, n, h, o, d, e, A int32
	var p, B, C, q, i, r, j, s, t, D, E, u int32
	_ = x
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if v == 2 {
		goto d
	}
e:
	u = 0
f:
	m.StepsLeft = b
	return u
d:
	k = l0 + 44
	w = *(*int32)(unsafe.Add(a, _consts[106]))
	c = *(*int32)(unsafe.Add(a, uint32(w)+304))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto g
	}
	f = l
h:
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g+(z|f)<<2)))
	if n == -1 {
		goto a
	}
	h = n + g
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if o == c {
		j = h
		goto b
	}
	d = h
	e = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(A != f) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != B {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn10583(m, e+16, c+16, p)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		j = d
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == -1 {
		goto a
	}
	i = q + g
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r != c {
		d = i
		e = r
		goto i
	}
	j = i
b:
	s = j
j:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = *(*int32)(unsafe.Add(a, _consts[262]))
	if D != E {
		u = t
		goto f
	}
	goto e
g:
	m.StepsLeft = b - 1
	x = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = y
	goto h
a:
	s = 0
	goto j
}
func Fn10072(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, e, f, c, i, g, j, k int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h - 72
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto b
	}
c:
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8576524, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = c
d:
	m.StepsLeft = a - 1
	j = Fn10029(m, d, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		g = f
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn10084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, i, d, e, f, j, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if i&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	e = 0
	m.StepsLeft = a - 1
	f = Fn10094(m, l0, b, l2, e, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if f == 12715904 {
		g = 12715888
	} else {
		g = f
	}
	m.StepsLeft = a
	return g
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	f = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if f&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	g = Fn10093(m, l0, b, 0, l2, l4)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return g
}
func Fn10087(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10070(m, l0-72)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+-64)))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4565(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn10095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, r, h, s, e, l, t, n, u, o, v, f, i, j, k int32
	var p, w, q, d, x int32
	g = l2 + 16
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if h == 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
h:
	if s != 0 {
		goto i
	}
	n = 8
j:
	u = *(*int32)(unsafe.Add(b, uint32(e+n)))
	if h != 0 {
		goto k
	}
	o = 0
l:
	m.StepsLeft = a - 1
	v = Fn5025(m, u, o)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		f = 1
		goto b
	}
g:
	f = 0
b:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if i == g {
		goto m
	}
	if i == 0 {
		goto n
	}
	if g == 0 {
		goto o
	}
	j = i
	k = g
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if p != w {
		goto q
	}
	q = 1
	if p != 0 {
		j = j + q
		k = k + q
		goto p
	}
	d = 1
a:
	if d != 0 {
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = x
	goto e
r:
	m.StepsLeft = a
	return c
c:
	goto r
f:
	l = 1
	if e == 0 {
		f = l
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if t != 0 {
		goto h
	}
	f = l
	goto b
i:
	n = 12
	goto j
k:
	o = h + 16
	goto l
m:
	d = 1
	goto a
n:
	d = 0
	goto a
o:
	d = 0
	goto a
q:
	d = 0
	goto a
}
func Fn10115(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, g, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+40)))
	if d != 0 {
		e = c + 32
		if d == 10 {
			h = *(*int32)(unsafe.Add(b, uint32(e)))
			f = h + 8
		} else {
			f = e
		}
		m.StepsLeft = a
		return f
	}
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8490090, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn10116(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, i, g, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+56)))
	if d != 0 {
		e = c + 48
		if d == 10 {
			h = *(*int32)(unsafe.Add(b, uint32(e)))
			f = h + 8
		} else {
			f = e
		}
		i = *(*int32)(unsafe.Add(b, uint32(f)))
		m.StepsLeft = a
		return i
	}
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8489853, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn10117(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn10115(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	d = i - 392
	if uint32(d) <= 5 {
		goto e
	}
	e = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto d
e:
	j = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[263])))
	e = j
	goto f
}
func Fn10119(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn10116(m, l0+16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = h + 1
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn10193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, f, d, j, k, l, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 12725600 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = i
b:
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4418(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	e = Fn4503(m, 12725600, l1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto g
	}
h:
	d = f
	goto b
f:
	d = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12725600
	goto h
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8621174, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return
}
func Fn10194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, k, v, w, e, f, x, l, g, n, c, d, y, o int32
	var z, A, p, h, q, i, j, r int32
	_, _ = u, v
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 12725600 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		m.StepsLeft = b
		return t
	}
d:
	u = 12725600
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto e
	}
	e = k
f:
	f = *(*int32)(unsafe.Add(a, _consts[264]))
	x = *(*int32)(unsafe.Add(a, _consts[265]))
	l = *(*int32)(unsafe.Add(a, uint32(f+(x|e)<<2)))
	if l == -1 {
		goto a
	}
	g = l + f
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == l0 {
		i = g
		goto b
	}
	c = g
	d = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(y != e) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != z {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn10583(m, d+16, l0+16, o)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		i = c
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == -1 {
		goto a
	}
	h = p + f
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != l0 {
		c = h
		d = q
		goto g
	}
	i = h
b:
	j = i
h:
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return r
e:
	m.StepsLeft = b - 1
	v = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto f
a:
	j = 0
	goto h
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12725600
	goto k
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, e, f, d, k, l, n, o, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l3 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != 12725600 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d = j
b:
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn4408(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	g = o
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b - 1
	e = Fn4503(m, 12725600, l1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 != 0 {
		goto g
	}
h:
	d = f
	goto b
f:
	d = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = 12725600
	goto h
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620274, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = l2
		goto e
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, h, d int32
	m.StepsLeft = a - 1
	b = Fn4428(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(b)+4)))
	if f&16 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if g != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	switch h - 3 {
	case 0:
		d = 12725504
		goto c
	case 1:
		goto d
	default:
	}
a:
	d = b
c:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 12725412
}
func Fn10207(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5265(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5778(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn5668(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto g
}
func Fn10215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(f-16)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = m.T0[l2].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn10223(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, e, k, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn5754(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == -1 {
		goto d
	}
	if e != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8529607, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	f = 3
	goto f
}
func Fn10249(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = f
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	c = 0
	goto d
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != 0 {
		goto i
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto f
g:
	g = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto h
	}
b:
	m.StepsLeft = a
	return
i:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, c, d, e, f, o, j, k, l, n, g, p, q, h int32
	i = 0
	if l0 == l1 {
		h = i
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		goto e
	}
f:
	n = 0
g:
	g = n
c:
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if p == q {
		h = i
		goto a
	}
b:
	h = -1
a:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a
	return 1
e:
	if c == 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	e = c
	f = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	k = o - j
	if k != 0 {
		n = k
		goto g
	}
	l = 1
	if j != 0 {
		e = e + l
		f = f + l
		goto j
	}
	goto f
h:
	g = -1
	goto c
i:
	g = 1
	goto c
}
func Fn10251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var f, c, g, e, a, h, i int32
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	if l0 != 0 {
		g = *(*int32)(unsafe.Add(d, uint32(l0)+32))
		e = g
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(d, uint32(c))) = l2
	a = 0
	m.StepsLeft = b - 1
	h = Fn5494(m, a, a, a, e, a, 25, l1, 3, a, a, a, a, a, 8461360, c)
	d = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn10260(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, i, j, e, k, f, l, n, h, o, p, q, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	e = j
d:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	f = k
f:
	if f == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if l != 6 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn5291(m, n, 8663976)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h < 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5322(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = h
a:
	m.StepsLeft = a
	return c
c:
	e = 0
	goto d
e:
	f = 0
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn10267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, g, e, h, f, i, b int32
	c = -1
	m.StepsLeft = a - 1
	d = Fn10264(m, l0)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d < 0 {
		b = c
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn10266(m, l0, l1)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e < 0 {
		b = c
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn10258(m, l0)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f < 0 {
		b = c
		goto b
	}
	b = e + d + f
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn10270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, k, l, e, n, f, o, h, p, i, q, j, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = l
c:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = n
e:
	if f == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o != 2 {
		c = d
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5260(m, p, h, l0+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if i < 0 {
		goto g
	}
	j = i
h:
	c = j
a:
	m.StepsLeft = b
	return c
b:
	e = 0
	goto c
d:
	f = 0
	goto e
f:
	m.StepsLeft = b
	return 0
g:
	j = -1
	goto h
}
func Fn10282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, e, j, f, g int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	e = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = e
	if e != 0 {
		goto e
	}
	f = -1
f:
	g = f
g:
	m.StepsLeft = a
	return g
a:
	g = -1
	goto g
b:
	h = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
e:
	f = 0
	goto f
}
func Fn10331(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e, i, j, k int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn4951(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	d = Fn5277(m, 5971, 5972, c, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn10246(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	j = Fn5267(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10332(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn10333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, e, j, k, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn10331(m, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn10329(m, l0, l1, d, k)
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
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8469339, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10339(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, c, f, g, d int32
	b = 11736272
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 11736372 <= uint32(b) {
		d = 0
		goto c
	}
	c = *(*int32)(unsafe.Add(e, uint32(b)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn745(m, c)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f != 0 {
		goto a
	}
	d = -1
c:
	m.StepsLeft = a
	return d
a:
	b = b + 4
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn10342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	e = Fn4444(m, b+8, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	h = Fn1306(m, g, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, f, c, T, k, u, l, U, n, v, o, V, C, p, w int32
	var q, W, D, d, e, i, E, X, r, x, Y, F, G, H, I, y int32
	var J, z, g, h, s, K, Z, L, N, O, aa, P, ab, Q, R, A int32
	var S, ac, t int32
	j = 0
	B = -1
	f = l1 + 16
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(f&3 == j)|base.B2i32(c == j) == j {
		goto e
	}
	d = f
	e = c
	i = base.B2i32(c != j)
b:
	if i == 0 {
		goto d
	}
	E = 0
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(E == X)|base.B2i32(uint32(e) < 4) == E {
		goto f
	}
	J = d
	z = e
g:
	if z == 0 {
		goto d
	}
	g = J
	h = z
a:
	s = g
	K = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if 0 == Z {
		goto i
	}
	L = 1
	N = K - L
	if N != 0 {
		s = s + L
		K = N
		goto h
	}
d:
	O = 0
j:
	if O != 0 {
		t = B
		goto c
	}
	m.StepsLeft = a - 1
	aa = Fn10591(m, f, 8761897)
	b = m.M
	a = m.StepsLeft
	P = aa + f
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ab != 0 {
		goto k
	}
	Q = 0
l:
	if Q != 0 {
		t = B
		goto c
	}
	if l1 != 0 {
		goto m
	}
	R = 0
n:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = R
	A = 0
	S = *(*int32)(unsafe.Add(b, _consts[266]))
	if S == A {
		t = A
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	t = A
c:
	m.StepsLeft = a
	return t
e:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if T == 0 {
		goto p
	}
	k = c - 1
	u = 0
	l = l1 + 17
	if base.B2i32(l&3 == u)|base.B2i32(k == u) != 0 {
		d = l
		e = k
		i = base.B2i32(k != u)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		g = l
		h = k
		goto a
	}
	n = c - 2
	v = 0
	o = l1 + 18
	if base.B2i32(o&3 == v)|base.B2i32(n == v) != 0 {
		d = o
		e = n
		i = base.B2i32(n != v)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if V == 0 {
		g = o
		h = n
		goto a
	}
	C = 3
	p = c - C
	w = 0
	q = l1 + 19
	if base.B2i32(q&C == w)|base.B2i32(p == w) != 0 {
		d = q
		e = p
		i = base.B2i32(p != w)
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if W == 0 {
		g = q
		h = p
		goto a
	}
	D = c - 4
	d = l1 + 20
	e = D
	i = base.B2i32(D != 0)
	goto b
p:
	g = f
	h = c
	goto a
f:
	r = d
	x = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(r)))
	F = Y ^ 0
	G = -2139062144
	if (16843008-F|F)&G != G {
		g = r
		h = x
		goto a
	}
	H = 4
	I = r + H
	y = x - H
	if 3 < uint32(y) {
		r = I
		x = y
		goto q
	}
	J = I
	z = y
	goto g
i:
	O = s
	goto j
k:
	Q = P
	goto l
m:
	R = l1 + 16
	goto n
o:
	m.StepsLeft = a
	return 0
}
func Fn10371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, A, f, c, R, k, t, l, S, n, u, o, T, B, p, v int32
	var q, U, C, d, e, i, D, V, r, w, W, E, F, G, H, x int32
	var I, y, g, h, s, J, X, K, L, N, Y, O, Z, P, Q, z int32
	j = 0
	A = -1
	f = l1 + 16
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(f&3 == j)|base.B2i32(c == j) == j {
		goto e
	}
	d = f
	e = c
	i = base.B2i32(c != j)
b:
	if i == 0 {
		goto c
	}
	D = 0
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(D == V)|base.B2i32(uint32(e) < 4) == D {
		goto f
	}
	I = d
	y = e
g:
	if y == 0 {
		goto c
	}
	g = I
	h = y
a:
	s = g
	J = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if 0 == X {
		goto i
	}
	K = 1
	L = J - K
	if L != 0 {
		s = s + K
		J = L
		goto h
	}
c:
	N = 0
j:
	if N != 0 {
		z = A
		goto d
	}
	m.StepsLeft = a - 1
	Y = Fn10591(m, f, 8761897)
	b = m.M
	a = m.StepsLeft
	O = Y + f
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if Z != 0 {
		goto k
	}
	P = 0
l:
	if P != 0 {
		z = A
		goto d
	}
	if l1 != 0 {
		goto m
	}
	Q = 0
n:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = Q
	z = 0
d:
	m.StepsLeft = a
	return z
e:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if R == 0 {
		goto o
	}
	k = c - 1
	t = 0
	l = l1 + 17
	if base.B2i32(l&3 == t)|base.B2i32(k == t) != 0 {
		d = l
		e = k
		i = base.B2i32(k != t)
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if S == 0 {
		g = l
		h = k
		goto a
	}
	n = c - 2
	u = 0
	o = l1 + 18
	if base.B2i32(o&3 == u)|base.B2i32(n == u) != 0 {
		d = o
		e = n
		i = base.B2i32(n != u)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if T == 0 {
		g = o
		h = n
		goto a
	}
	B = 3
	p = c - B
	v = 0
	q = l1 + 19
	if base.B2i32(q&B == v)|base.B2i32(p == v) != 0 {
		d = q
		e = p
		i = base.B2i32(p != v)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if U == 0 {
		g = q
		h = p
		goto a
	}
	C = c - 4
	d = l1 + 20
	e = C
	i = base.B2i32(C != 0)
	goto b
o:
	g = f
	h = c
	goto a
f:
	r = d
	w = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(r)))
	E = W ^ 0
	F = -2139062144
	if (16843008-E|E)&F != F {
		g = r
		h = w
		goto a
	}
	G = 4
	H = r + G
	x = w - G
	if 3 < uint32(x) {
		r = H
		w = x
		goto p
	}
	I = H
	y = x
	goto g
i:
	N = s
	goto j
k:
	P = O
	goto l
m:
	Q = l1 + 16
	goto n
}
func Fn10374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, f, o, p, q, Q, r, s, t, u, v, g, w, x, y int32
	var z, R, A, h, B, S, i, d, j, C, D, E, T, F, G, H int32
	var I, J, k, K, L, N, O, U, P, l, n, V int32
	if l5 == 1 {
		goto c
	}
	S = 0
	*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(S)
	i = l1 + 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = i + 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	C = j & 255
	if base.B2i32(C == 32)|base.B2i32(4294967290 < uint32(j-14)) != 0 {
		i = d
		goto d
	}
	D = 1
	switch C - 43 {
	case 0:
		E = D
		goto a
	default:
	case 2:
		goto e
	}
	F = d - 1
	G = j
	H = D
f:
	I = 0
	J = G - 48
	if uint32(J) <= 9 {
		goto g
	}
	l = I
h:
	if H != 0 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(b, _consts[99])) = n
	if l5 != 8 {
		V = 0
		*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(V)
		*(*int32)(unsafe.Add(b, _consts[99])) = n
	}
k:
	m.StepsLeft = a
	return 0
c:
	e = l1 + 16
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	o = f & 255
	if base.B2i32(o == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = c
		goto l
	}
	p = 1
	switch o - 43 {
	case 0:
		q = p
		goto b
	default:
	case 2:
		goto m
	}
	r = c - 1
	s = f
	t = p
n:
	u = 0
	v = s - 48
	if uint32(v) <= 9 {
		goto o
	}
	h = u
p:
	if t != 0 {
		goto q
	}
	B = h
r:
	*(*int32)(unsafe.Add(b, _consts[99])) = B
	goto k
b:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	r = c
	s = Q
	t = q
	goto n
m:
	q = 0
	goto b
o:
	g = r + 1
	w = v
	x = u
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 10
	z = x*y - w
	R = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	A = R - 48
	if uint32(A) < uint32(y) {
		g = g + 1
		w = A
		x = z
		goto s
	}
	h = z
	goto p
q:
	B = 0 - h
	goto r
a:
	T = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	F = d
	G = T
	H = E
	goto f
e:
	E = 0
	goto a
g:
	k = F + 1
	K = J
	L = I
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 10
	O = L*N - K
	U = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	P = U - 48
	if uint32(P) < uint32(N) {
		k = k + 1
		K = P
		L = O
		goto t
	}
	l = O
	goto h
i:
	n = 0 - l
	goto j
}
func Fn10388(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, l, g, h, i, d, n, j, k, o int32
	e = 12726168
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if base.B2i32(f == 0)|base.B2i32(f != l) != 0 {
		j = f
		k = l
		goto a
	}
	g = c + 5
	h = l0 + 17
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if d == 0 {
		j = d
		k = i
		goto a
	}
	n = 1
	if d == i {
		g = g + n
		h = h + n
		goto d
	}
	j = d
	k = i
a:
	if j-k != 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(e))) = o
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return
}
func Fn10392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, c, b, f, g, d, i, j int32
	h = *(*int32)(unsafe.Add(e, _consts[267]))
	c = l0
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return l1
	}
	f = 16384
	if uint32(f) <= uint32(b) {
		goto d
	}
	g = b
e:
	m.StepsLeft = a - 1
	d = Fn10561(m, c, 1, g, h)
	e = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
b:
	c = c + d
	b = b - d
	goto c
d:
	g = f
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn10364(m)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[268]))
	d = *(*int32)(unsafe.Add(b, _consts[269]))
	if uint32(l1) <= uint32(8388608-(c+d)) {
		if l1 != 0 {
			base.MemoryCopy(m, c+12726232, l0, l1)
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[268])) = l1 + c
		m.StepsLeft = a
		return l1
	}
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[270])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4455(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10405(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, b, g, e, h, i, j int32
	_ = i
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = 8525275
	g = m.G0
	e = g - d
	m.G0 = e
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = b
	h = *(*int32)(unsafe.Add(c, _consts[159]))
	m.StepsLeft = a - 1
	i = Fn5043(m, h, 8714309, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10421(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g int32
	var d, h, e int64
	_ = g
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
	d = 1000000000
	m.StepsLeft = a - 1
	g = Fn10427(m, 0, d, b+8)
	c = m.M
	a = m.StepsLeft
	h = *(*int64)(unsafe.Add(c, uint32(b)+8))
	e = base.I64_div_u_s(h, d)
	if l0 != 0 {
		*(*int64)(unsafe.Add(c, uint32(l0))) = e
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn10423(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, h, c, e int32
	var i, f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2&255, b+8)
	d = m.M
	a = m.StepsLeft
	c = h & 65535
	if c != 0 {
		if c == 76 {
			e = 70
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(d, _consts[26])) = e
		f = -1
	} else {
		i = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = i
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn10435(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, h, c, e int32
	var i, f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = m.Wasi_snapshot_preview1.Fd_tell(m, l0, b+8)
	d = m.M
	a = m.StepsLeft
	c = h & 65535
	if c != 0 {
		if c == 76 {
			e = 70
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(d, _consts[26])) = e
		f = -1
	} else {
		i = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = i
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn10443(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, R, l, f, S, T, v, w, x, n, y, z, A, o, B int32
	var p, C, q, D, E, d, e, g, F, G, H, r, I, J, s, h int32
	var K, t, i, j, u, L, N, O, P, Q int32
	c = *(*int32)(unsafe.Add(a, _consts[271]))
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(S+1) {
		goto e
	}
	if (c^l0)&3 != 0 {
		goto f
	}
	if c&3 == 0 {
		d = c
		e = l0
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if v == 0 {
		goto a
	}
	w = 1
	x = l0 + w
	n = c + w
	if n&3 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	if y == 0 {
		goto a
	}
	z = 2
	A = l0 + z
	o = c + z
	if o&3 == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	if B == 0 {
		goto a
	}
	p = 3
	C = l0 + p
	q = c + p
	if q&p == 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 4
	d = c + E
	e = l0 + E
b:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	F = -2139062144
	if (16843008-g|g)&F != F {
		t = d
		i = g
		j = e
		goto c
	}
	G = d
	H = g
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	I = 4
	J = r + I
	s = G + I
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	K = -2139062144
	if (16843008-h|h)&K == K {
		G = s
		H = h
		r = J
		goto j
	}
	t = s
	i = h
	j = J
c:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	if i&255 == 0 {
		goto a
	}
	u = t + 1
	L = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	if P != 0 {
		u = u + N
		L = O
		goto k
	}
a:
	Q = l0
l:
	m.StepsLeft = b
	return Q
d:
	k = 0
	m.StepsLeft = b - 1
	R = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	l = R + 1
	m.StepsLeft = b - 1
	f = Fn10607(m, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(f == k)|base.B2i32(l == k) == k {
		goto m
	}
n:
	if f != 0 {
		Q = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 48
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, f, c, l)
	goto n
e:
	*(*int32)(unsafe.Add(a, _consts[26])) = 68
	m.StepsLeft = b
	return 0
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = c
	i = T
	j = l0
	goto c
g:
	d = n
	e = x
	goto b
h:
	d = o
	e = A
	goto b
i:
	d = q
	e = C
	goto b
}
func Fn10445(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, i, j, d, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn10428(m, l0, b+8)
	c = m.M
	a = m.StepsLeft
	if e != 0 {
		d = e
		goto a
	}
	f = 59
	i = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	if i != 2 {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(b)+16)))
	if j&36 != 0 {
		d = f
		goto a
	}
	g = 1
b:
	m.G0 = b + 32
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(c, _consts[26])) = d
	g = 0
	goto b
}
func Fn10464(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[272]))
	if c == 0 {
		d = 29503808
		*(*int32)(unsafe.Add(b, _consts[272])) = d
		e = d
	} else {
		e = c
	}
	if uint32(l0) <= 76 {
		f = l0
	} else {
		f = 0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[273]))))
	h = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	i = Fn10499(m, g+11740984, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn10465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = 8606917
	*(*int32)(unsafe.Add(c, uint32(a))) = l0
	m.StepsLeft = b - 1
	Fn10554(m, 12619776, 8757125, a)
	c = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10467(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(l1 == 0)|base.B2i32(base.I64_extend_i32_s(c-b) <= l1) != 0 {
		d = c
	} else {
		d = b + base.I32_wrap_i64(l1)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	return
}
func Fn10527(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d, e int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = 1
			e = d << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (e-d)&l0 != 0 {
				a = 0
			} else {
				if l0&e == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn10544(m *base.Module, l0 int32) int32 {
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
	g = Fn10543(m, l0)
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
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, g, j, h, f, i int32
	if l2 != 0 {
		goto a
	}
b:
	i = 0
c:
	m.StepsLeft = a
	return i
a:
	b = l1
	c = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(uint32(c) >> 1)
	e = b + d*l3
	m.StepsLeft = a - 1
	g = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if g < 0 {
		goto f
	}
	if g == 0 {
		i = e
		goto c
	}
	h = l3 + e
	f = c + (d ^ -1)
g:
	if f != 0 {
		b = h
		c = f
		goto d
	}
	goto b
e:
	m.StepsLeft = a
	return 0
f:
	h = b
	f = d
	goto g
}
func Fn10578(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, g int64
	var h, a, e, f, i int32
	d = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l0
	e = -1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(c, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(c, uint32(a)+96)) = base.I64_extend_i32_s(l0 - l0)
	if 1|base.B2i32(base.I64_extend_i32_s(e-l0) <= d) != 0 {
		f = e
	} else {
		f = l0 + base.I32_wrap_i64(d)
	}
	*(*int32)(unsafe.Add(c, uint32(a)+84)) = f
	m.StepsLeft = b - 1
	g = Fn10570(m, a, 10, 1, int64(-9223372036854775807-1))
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 112
	m.StepsLeft = b
	return g
}
func Fn10583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, c, d, g, h, i, e, j, f int32
	b = 0
	if l2 == b {
		f = b
		goto a
	}
	c = l0
	d = l1
	g = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	if h == i {
		goto c
	}
	f = h - i
a:
	m.StepsLeft = a
	return f
c:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto b
	}
	f = b
	goto a
}
func Fn10606(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if l0 == 0 {
		return base.MemorySize(m) << 16
	}
	a = 16
	b = int32(uint32(l0) >> (uint(a) % 32))
	c = 0
	if l0-b<<(uint(a)%32)|base.B2i32(l0 < c) == c {
		d = base.MemoryGrow(m, b)
		e = m.M
		if d == -1 {
			*(*int32)(unsafe.Add(e, _consts[26])) = 48
			return -1
		}
		return d << 16
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10621(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn10612(m, b, l1, l2, l3, l4^int64(-9223372036854775807-1))
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
func Fn10623(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn10624(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn10628(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = l8
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l6
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn10632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = l1
	e = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn10646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn709(m, e, 8389199, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn8847(m, l1, h-56, l2, 6, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c-l2))))
	if j != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	e = 3
	goto d
}
func Fn10649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c-l2)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	h = Fn709(m, g, 8646776, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h != -1 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(e-l1))) = j
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4960(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8566982, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, l, n, o, f int32
	_ = l
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	d = *(*int32)(unsafe.Add(b, uint32(c-j)))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d)+236)))
	if o&l2 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, _consts[241]))
	e = 0
	m.StepsLeft = a - 1
	l = Fn527(m, k, e, 8424986, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	f = 3
	goto d
}
func Fn10693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, l, i, f, g, n, h, c, o, p, q, j, e, r, s, t int32
	var k int32
	_ = s
	b = 0
	l = m.G0
	i = 16
	f = l - i
	m.G0 = f
	g = l0 + i
	n = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	h = g + n
	if base.B2i32(g == b)|base.B2i32(h == b) != 0 {
		e = b
		goto a
	}
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c) {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	switch o - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		j = c
		goto b
	default:
		e = b
	case 4:
		goto e
	}
a:
	if e == 0 {
		goto f
	}
	k = b
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return k
d:
	e = 1
	goto a
b:
	c = j + 1
	goto c
e:
	if h-c < 3 {
		e = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	switch p - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	switch q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		j = c + 2
		goto b
	default:
		e = b
		goto a
	}
f:
	*(*int32)(unsafe.Add(d, uint32(f))) = l1
	r = *(*int32)(unsafe.Add(d, _consts[81]))
	m.StepsLeft = a - 1
	s = Fn527(m, r, 0, 8591232, f)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = -1
		goto g
	}
	m.StepsLeft = a
	return 0
}
func Fn10696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, e, c, l, f, d, n, g, h, i, j int32
	if 128 <= uint32(l1) {
		goto a
	}
	g = l1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + i
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	j = i
c:
	m.StepsLeft = b
	return base.I32_extend8_s(j)
a:
	k = base.I32_rem_u_s(l1, l2)
	e = 12
	c = l3 + k*e + e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == l1 {
		d = c
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		c = l3 + f*12
		goto d
	}
	d = 0
e:
	if d == 0 {
		j = 255
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = n
	goto b
}
func Fn10701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 32
	m.G0 = b
	m.StepsLeft = a - 1
	Fn1393(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l2
	m.StepsLeft = a - 1
	Fn1396(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn1396(m, 2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(c, uint32(e)+4))
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	h = Fn4767(m, g, b+12, b+8, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = j
	m.StepsLeft = a - 1
	Fn4470(m, 0, l1, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, i, d, h, e, j, k, f, g, l int32
	b = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = l2
	if base.B2i32(l3 == b)|base.B2i32(l0 == b) == b {
		h = 0
		e = *(*int32)(unsafe.Add(c, uint32(l0)+36))
		if e == h {
			f = b
			g = h
		} else {
			j = *(*int32)(unsafe.Add(c, uint32(e)+32))
			k = *(*int32)(unsafe.Add(c, uint32(e)+28))
			f = j
			g = k
		}
	} else {
		f = b
		g = 0
	}
	m.StepsLeft = a - 1
	Fn6162(m, l3, l0, l1, l2, g, f)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, k, C, e, D, l, n, o, p, E, q, F, G, r, h int32
	var H, c, d, s, I, i, t, u, J, v, K, w, x, f, g, y int32
	var j, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, k, int32(0), l1)
	e = l1 + k
	m.StepsLeft = b - 1
	Fn4356(m, e, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 32
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = h
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	j = 16
	z = y - j
	if z != 0 {
		f = f + j
		g = g + j
		y = z
		goto f
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = h
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+s)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = K
	w = 16
	x = c + w
	if x != h+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto i
}
func Fn10742(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, d, e, l, y, n, z, o, p, f, q, A, r, g, B int32
	var h, i, s, C, j, D, t, u, v, E, k, w, F int32
	x = m.G0
	c = x - 16
	m.G0 = c
	d = c + 12
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 1 {
		goto g
	}
	p = l
h:
	f = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d != 0 {
		goto i
	}
j:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = A + 16
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i == h {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if C == 1 {
		v = s
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn3189(m, i)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch D - 1 {
	case 0:
		v = j
		goto d
	case 1:
		goto k
	default:
		k = h
	}
c:
	w = k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn4473(m, l0, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	g = 8762000
	goto b
e:
	r = 8762000
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	g = r
	goto b
f:
	if d != 0 {
		goto e
	}
	goto a
n:
	if d == 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = b - 1
	n = Fn3189(m, e)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = 1
	if uint32(o) < uint32((z-o)&255) {
		goto n
	}
	p = n
	goto h
i:
	if f != 0 {
		goto o
	}
	q = 8762000
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto j
o:
	q = 8665129
	goto p
d:
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = E + 16
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t != 0 {
		goto q
	}
	u = 8496529
r:
	w = u
	goto l
q:
	u = t + 16
	goto r
m:
	m.StepsLeft = b
	return
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, f, g, l, h, e, n, o, p, q, i, d, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k == 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto e
	}
	h = l2
	e = f
f:
	switch e {
	case 0:
		i = 8510066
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
	q = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	d = q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn678(m, l0, l3, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = l
	goto f
b:
	d = i
	goto a
h:
	i = 8535465
	goto b
g:
	d = 8542427
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = p + 16
	goto a
j:
	m.StepsLeft = b
	return
}
func Fn10747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, e, l, h, n, o, p, q, f, i, r, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != 1 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if l == 1 {
			f = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
			if n&252 != 204 {
				f = e
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[24]))
				p = *(*int32)(unsafe.Add(a, uint32(h)+16))
				q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
				f = q
			}
		}
		i = f
	} else {
		i = g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn680(m, r, i, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn10751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if b == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return l1
}
func Fn10752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[189])))
	if f != 255 {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
		g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g + (h ^ -1)
		c = l4
	} else {
		c = l3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b - 1
	i = Fn6743(m, l0, 8683458, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	if i != 0 {
		d = l2
	} else {
		d = l1
	}
	m.StepsLeft = b
	return d
}
func Fn10756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, g, d, j, k int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto c
	}
	g = l3 + c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if j == 1 {
		goto b
	}
	g = l2 + d
	goto d
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn7625(m, d, l1, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
b:
	goto f
}
func Fn10757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, l, e, n int32
	_ = j
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	d = g
a:
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn718(m, l1, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 0
	m.StepsLeft = a - 1
	Fn6601(m, l0, l-16, e, e, e, 10610824)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn10758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d, k, l int32
	_ = k
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	d = 0
	m.StepsLeft = a - 1
	k = Fn527(m, d, d, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
}
