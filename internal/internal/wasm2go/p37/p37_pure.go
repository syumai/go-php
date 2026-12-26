package p37

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p36"
	"unsafe"
)

func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	b = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if 0 < b {
		goto c
	}
	m.StepsLeft = a - 1
	d = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l2)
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
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn136(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, e, f, l, n, g, h, d, i, j, o, p, q, r int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = c + 8
	m.StepsLeft = a - 1
	l = m.T0[l1].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
	}
	h = l0
f:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
h:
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
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r + -1
	c = e
	goto b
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
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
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
	goto c
	goto c
}
func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, s, t, k, u, v, l, n, o, p, w int32
	var e int32
	var q, x, r, f int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = 1
	if g < c {
		goto b
	}
	h = g
c:
	i = h
	d = l0 + 20
	q = base.I64_extend_i32_s(l2)
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int64(*(*uint32)(unsafe.Add(b, uint32(d))))
	r = x*base.I64_extend_i32_s(l1) + q
	*(*uint32)(unsafe.Add(b, uint32(d))) = uint32(r)
	f = int64(uint64(r) >> 32)
	j = i + -1
	if j != 0 {
		i = j
		d = d + 4
		q = f
		goto d
	}
	if base.B2i32(f == 0) == 0 {
		goto e
	}
	m.StepsLeft = a
	return l0
b:
	h = c
	goto c
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if s <= c {
		goto f
	}
	e = l0
g:
	*(*uint32)(unsafe.Add(b, uint32(e+c<<2+20))) = uint32(f)
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c + 1
	m.StepsLeft = a
	return e
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn144(m, t+1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = v<<2 + 8
	if l == 0 {
		goto i
	}
	n = 12
	base.MemoryCopy(m, k+n, l0+n, l)
i:
	if l0 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o < 8 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7238(m, l0)
	b = m.M
	a = m.StepsLeft
k:
	e = k
	goto g
h:
	m.StepsLeft = a
	return 0
a:
	goto k
j:
	p = o << 2
	w = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[0]))) = l0
	goto a
}
func Fn158(m *base.Module, l0 int32) int32 {
	t := m.M
	var a, n, f, o, g, c, p, h, d, q, i, e, r, j, b, s int32
	var k, l int32
	a = *(*int32)(unsafe.Add(t, uint32(l0)))
	if a&7 == 0 {
		goto b
	}
	if a&1 == 0 {
		goto c
	}
	return 0
d:
	return 32
a:
	*(*int32)(unsafe.Add(t, uint32(l0))) = k
	return l
b:
	o = a & 65528
	if o != 0 {
		goto e
	}
	g = 16
f:
	if o != 0 {
		goto g
	}
	c = int32(uint32(a) >> 16)
h:
	p = c & 255
	if p != 0 {
		goto i
	}
	h = g | 8
j:
	if p != 0 {
		goto k
	}
	d = int32(uint32(c) >> 8)
l:
	q = d & 15
	if q != 0 {
		goto m
	}
	i = h | 4
n:
	if q != 0 {
		goto o
	}
	e = int32(uint32(d) >> 4)
p:
	r = e & 3
	if r != 0 {
		goto q
	}
	j = i | 2
r:
	if r != 0 {
		goto s
	}
	b = int32(uint32(e) >> 2)
t:
	if b&1 != 0 {
		k = b
		l = j
		goto a
	}
	if b == 0 {
		goto d
	}
	s = 1
	k = int32(uint32(b) >> (uint(s) % 32))
	l = j + s
	goto a
c:
	n = 2
	if a&n == 0 {
		f = n
		goto u
	}
	f = 1
u:
	k = int32(uint32(a) >> (uint(f) % 32))
	l = f
	goto a
e:
	g = 0
	goto f
g:
	c = a
	goto h
i:
	h = g
	goto j
k:
	d = c
	goto l
m:
	i = h
	goto n
o:
	e = d
	goto p
q:
	j = i
	goto r
s:
	b = e
	goto t
}
func Fn164(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	c := m.M
	var k, l, d, h, e, a, i, f, j int32
	var g float64
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if k != 48 {
		d = l0
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if l|32 != 120 {
		d = l0
		goto a
	}
	d = l0 + 2
a:
	h = l0
	e = d
	g = float64(0)
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if a == 0 {
		goto b
	}
	i = a + -48
	if uint32(i&255) < 10 {
		f = i
		goto c
	}
	if 5 < uint32((a+-65)&255) {
		goto e
	}
	f = a + -55
c:
	j = e + 1
	h = j
	e = j
	g = base.F64_add(base.F64_mul(g, float64(16)), base.F64_convert_i32_u(f&255))
	goto d
b:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = h
f:
	m.StepsLeft = b
	return g
e:
	if 5 < uint32((a+-97)&255) {
		goto b
	}
	f = a + -87
	goto c
}
func Fn169(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, c, h, n, i, o, d, p, q, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, f)
		a = m.M
		b = m.StepsLeft
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	i = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	if h&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
a:
	d = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if d == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, d)
		a = m.M
		b = m.StepsLeft
	}
b:
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, o, p, c, e, f, g, h, i, q, j, r, k, s int32
	d = l2&-8 + 24
	if l4&60 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn5420(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
	e = 150
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	g = c + 16
	if l2 == f {
		goto e
	}
	base.MemoryCopy(m, g, l1, l2)
e:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(g+l2))) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn179(m, l0, c, l3, l4, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j&64 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	k = r + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		goto a
	}
	if j&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	o = Fn5415(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		e = 22
		goto d
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return i
f:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn206(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, t, j, u, v, k, l, n int32
	var o, w, x, e, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 127
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g) < 2 {
		goto c
	}
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn3420(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = h
	l = 0
	n = i
d:
	o = 0
	m.StepsLeft = a - 1
	Fn3421(m, k, n, o, o, l)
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
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = 4
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = e
	goto e
f:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto b
c:
	if g == 0 {
		e = f
		goto b
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 4 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	e = t
	goto b
a:
	m.StepsLeft = a
	return
g:
	j = 1
	m.StepsLeft = a - 1
	u = Fn3446(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	k = 9
	l = d
	n = j
	goto d
}
func Fn261(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, s, f, c, t, u, v, g, h, i, k, l, n, o, p int32
	var j, w, q, x, y, z, A, B, r int32
	d = l0
	e = -2128831035
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(l0+l1) <= uint32(d)) {
		s = int32(*(*int8)(unsafe.Add(b, uint32(d))))
		d = d + 1
		e = e*16777619 ^ s
		goto c
	}
	f = e&1023<<2 + 11159660
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != t {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if l1 != u {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = 0
	if l1 == g {
		j = g
		goto b
	}
	h = l0
	i = v
	k = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if l != n {
		goto g
	}
	o = 1
	p = k + -1
	if p != 0 {
		h = h + o
		i = i + o
		k = p
		goto f
	}
	j = g
b:
	if j != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(f))) = w
	q = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if x != y {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	r = z - q + -33
i:
	*(*int32)(unsafe.Add(b, _consts[1])) = r
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
e:
	m.StepsLeft = a
	return
a:
	f = c + 12
	goto d
g:
	j = l - n
	goto b
h:
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	B = int32(*(*uint16)(unsafe.Add(b, uint32(c)+26)))
	r = A - (q + B) + -34
	goto i
}
func Fn277(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, g, q, h, r, d, e, s, i, j, t, u, k, l, n int32
	var o, v, w, f, x, y, z int32
	p = m.G0
	c = p - 16
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == g {
		goto c
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	k = d
	l = d
	n = g
	o = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, n, k, 0, l, o)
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
	x = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	y = Fn276(m, f+16, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	f = i
	goto b
a:
	m.StepsLeft = a
	return
g:
	j = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	k = j
	l = 4
	n = 9
	o = e
	goto d
}
func Fn285(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, g, q, h, r, d, e, s, i, j, t, u, k, l, n int32
	var o, v, w, f, x, y, z int32
	p = m.G0
	c = p - 16
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == g {
		goto c
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	k = d
	l = d
	n = g
	o = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, n, k, 0, l, o)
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
	x = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	y = Fn283(m, f+16, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = w
	goto b
c:
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	f = i
	goto b
a:
	m.StepsLeft = a
	return
g:
	j = 1
	m.StepsLeft = a - 1
	t = Fn3453(m, e, c+12, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	k = j
	l = 4
	n = 9
	o = e
	goto d
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, f, g, k, l, n, o, e, p, h, q int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if uint32(l2) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5415(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if l2 == f {
		goto d
	}
	base.MemoryCopy(m, g, l1, l2)
d:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l2))) = uint8(k)
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	m.StepsLeft = b - 1
	Fn294(m, l0, c, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if l2 != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	e = l
	goto b
a:
	m.StepsLeft = b
	return
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[2])))
	e = o
	goto b
e:
	h = 6
	goto f
}
func Fn310(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ap, j, v, w, e, d, k, N, f, aq, ar, as, at, au, av int32
	var aw, ax, g, ay, O, x, az, P, y, aA, Q, z, aB, R, A, aC int32
	var S, B, aD, T, U, aE, C, V, aF, W, X, p, aG, D, aH, aI int32
	var Y, q, Z, r, E, aJ, aK, F, aa, G, H, aL, ab, aM, ac, l int32
	var c, aN, aO, aP, s, aQ, t, aR, ad, u, aS, I, h, ae, af, ag int32
	var ah, J, ai, aj, ak, K, al, am, aT, n, i, o, aU, an, ao, aV int32
	var aW, aX int32
	_, _ = aN, aW
	L = 0
	ap = m.G0
	j = ap - 16
	m.G0 = j
	v = 8519252
	w = 10
	e = 5381
	d = L
	k = L
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = w + k
	if uint32(N) < 8 {
		goto n
	}
	f = 33
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	e = (((((((e*f+aq)*f+ar)*f+as)*f+at)*f+au)*f+av)*f+aw)*f + ax
	d = d + 8
	k = k + -8
	goto m
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return
o:
	if Y == 0 {
		goto d
	}
	q = 8519252
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn7212(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if Z != q {
		goto p
	}
	c = 0
q:
	if c != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aN = Fn5249(m, l0, 8519252, 10)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	goto d
n:
	g = v - k
	switch N {
	default:
		C = e
	case 1:
		goto s
	case 2:
		S = e
		B = g
		goto g
	case 3:
		goto t
	case 4:
		Q = e
		z = g
		goto h
	case 5:
		goto u
	case 6:
		O = e
		x = g
		goto i
	case 7:
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aF|C)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != -1 {
		goto y
	}
	Y = 0
z:
	goto o
j:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	C = T*33 + aE
	goto w
g:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	T = S*33 + aD
	U = B + 1
	goto j
k:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	S = R*33 + aC
	B = A + 1
	goto g
h:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	R = Q*33 + aB
	A = z + 1
	goto k
l:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Q = P*33 + aA
	z = y + 1
	goto h
i:
	az = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	P = O*33 + az
	y = x + 1
	goto l
v:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	O = e*33 + ay
	x = v - k + 1
	goto i
s:
	T = e
	U = g
	goto j
t:
	R = e
	A = g
	goto k
u:
	P = e
	y = g
	goto l
y:
	p = V + X
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != C|-2147483648 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aH != w {
		goto f
	}
	m.StepsLeft = b - 1
	aI = Fn7207(m, D+16, v, w)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		Y = p
		goto z
	}
f:
	W = p + 12
	goto x
r:
	if c&3 == 0 {
		h = c
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 0 {
		goto A
	}
	i = c - c
B:
	m.StepsLeft = b - 1
	o = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	an = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ao = o + 16
	if i == an {
		goto C
	}
	base.MemoryCopy(m, ao, c, i)
C:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+i))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	m.StepsLeft = b - 1
	aW = Fn5232(m, l0, 8519252, 10, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	goto d
p:
	r = 0
	E = Z - q
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))))
	if aJ != 0 {
		l = r
		goto c
	}
	aK = 0
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	if F == aK {
		l = r
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if aa == 0 {
		l = r
		goto c
	}
	G = aa
	H = F + 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aL = Fn7223(m, q, G, E)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto E
	}
	ab = G + E
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aM == 61 {
		goto F
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if ac != 0 {
		G = ac
		H = H + 4
		goto D
	}
	l = r
c:
	c = l
	goto q
F:
	l = ab + 1
	goto c
e:
	m.StepsLeft = b
	return
b:
	i = n - c
	goto B
a:
	ae = h + -5
	af = h + -4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	ah = ae + ag
	J = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = J
		goto G
	}
	ak = ah
	K = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	am = ak + al
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aT != 0 {
		ak = am
		K = K + al
		goto H
	}
	n = am
	goto b
A:
	s = c + 1
	if s&3 == 0 {
		h = s
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		n = s
		goto b
	}
	t = c + 2
	if t&3 == 0 {
		h = t
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 0 {
		n = t
		goto b
	}
	ad = 3
	u = c + ad
	if u&ad == 0 {
		h = u
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aS == 0 {
		n = u
		goto b
	}
	I = c + 4
	if I&3 != 0 {
		n = I
		goto b
	}
	h = I
	goto a
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, k, d, i, l, n, o, p, q, c, r, s, t, u, e int32
	var g, v, h int32
	j = m.G0
	f = j - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k == 0 {
		goto d
	}
	d = 0
	i = 42
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 != d {
		goto f
	}
	e = l2
	g = i
a:
	if g != 10 {
		h = e
		goto b
	}
	v = 10
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(v)
	h = e + 1
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return h
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	h = t
	goto b
f:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, f+15, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(f)+15)))
	if o != 0 {
		goto g
	}
	c = -1
h:
	if c == -1 {
		e = d
		g = c
		goto a
	}
	if c == 10 {
		e = d
		g = c
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(c)
	d = d + 1
	i = c
	goto e
c:
	m.StepsLeft = a
	return 0
g:
	c = q
	goto h
}
func Fn346(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, R, aj, S, ak, T, al, am, an, c, x, f, g, y, ao, U int32
	var q, z, ap, aq, r, A, ar, as, h, B, C, V, at, au, D, E int32
	var W, av, aw, F, k, i, G, ax, X, s, H, ay, az, t, I, aA int32
	var aB, l, aC, J, aD, aE, Y, K, Z, aF, aG, n, aH, d, aa, e int32
	var o, ab, L, N, aI, ac, aJ, ad, aK, aL, aM, u, ae, aN, af, aO int32
	var j, ag, p, aP, v, O, aQ, aR, w, P, aS, aT, ah, Q, aU, aV int32
	var aW int32
	var aX int64
	_ = aC
	m.StepsLeft = b - 1
	Fn5095(m, l0+128)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = R
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if aj == R {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ak + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5094(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if an != 0 {
		goto s
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = c + 32
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(g) < uint32(f) {
		goto t
	}
	y = g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = ao & 4
	if U == 0 {
		goto v
	}
	q = g
	z = g<<4 | 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == q {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+z))))
	if aq != 0 {
		h = q
		goto f
	}
	q = q + 1
	z = z + 16
	goto w
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aG != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	e = aa + n*12
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == d {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == n {
		u = o
		goto h
	}
	L = ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == n {
		goto y
	}
	N = aa + L*12
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if aI != d {
		goto z
	}
	if 4294967293 < uint32(o+-1) {
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+10)))
	if ac == 255 {
		goto i
	}
	aJ = ac + -1
	*(*uint8)(unsafe.Add(a, uint32(o)+10)) = uint8(aJ)
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ad == 255 {
		goto A
	}
	aK = ad + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aK)
A:
	aX = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aX
	m.StepsLeft = b - 1
	Fn5219(m, n)
	a = m.M
	b = m.StepsLeft
g:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(aV+aW*12)+4)) = aU + 1
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(i) < uint32(k) {
		goto B
	}
	G = i
C:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = ax & 4
	if X != 0 {
		goto D
	}
	s = i
	H = i*24 + 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == s {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+H))))
	if az != 0 {
		l = s
		goto l
	}
	s = s + 1
	H = H + 24
	goto E
t:
	y = f
	goto u
a:
	goto j
f:
	if uint32(f) <= uint32(h) {
		goto a
	}
	if U == 0 {
		goto F
	}
	B = h
	C = h<<4 + 24
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+-1 == B {
		goto m
	}
	V = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+C))))
	if au == 0 {
		B = V
		C = C + 16
		goto G
	}
	F = V
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	goto j
v:
	r = g
	A = g*24 + 8
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == r {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+A))))
	if as != 0 {
		h = r
		goto f
	}
	r = r + 1
	A = A + 24
	goto H
m:
	F = f
	goto n
F:
	D = h
	E = h*24 + 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+-1 == D {
		goto m
	}
	W = D + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+E))))
	if aw == 0 {
		D = W
		E = E + 24
		goto I
	}
	F = W
	goto n
o:
	if Z != 3 {
		goto b
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aF)
	m.StepsLeft = b
	return
B:
	G = k
	goto C
k:
	Z = 3
	goto o
l:
	aC = base.B2i32(uint32(k) <= uint32(l))
	if uint32(k) <= uint32(l) {
		goto J
	}
	J = 2
K:
	if X != 0 {
		K = J
		goto p
	}
	if uint32(k) <= uint32(l) {
		K = J
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+l*24)+20))
	if aE != 0 {
		goto L
	}
	Y = 2
M:
	K = Y
p:
	Z = K
	goto o
D:
	t = i
	I = i<<4 | 8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == t {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+I))))
	if aB != 0 {
		l = t
		goto l
	}
	t = t + 1
	I = I + 16
	goto N
J:
	J = 3
	goto K
L:
	Y = 1
	goto M
h:
	if 4294967293 < uint32(u+-1) {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if ae == 255 {
		goto q
	}
	aN = ae + -1
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(aN)
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if af == 255 {
		goto O
	}
	aO = af + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aO)
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ag) < uint32(j) {
		goto P
	}
	p = ag
Q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aP&4 == 0 {
		goto R
	}
	v = j
	O = j<<4 | 8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == v {
		Q = p
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+O))))
	if aR != 0 {
		ah = v
		goto r
	}
	v = v + 1
	O = O + 16
	goto S
y:
	m.StepsLeft = b - 1
	Fn5219(m, n)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aM
	goto h
z:
	aL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	L = aL
	goto x
P:
	p = j
	goto Q
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	goto g
r:
	Q = ah
	goto c
R:
	w = j
	P = j*24 + 8
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == w {
		Q = p
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+P))))
	if aT != 0 {
		ah = w
		goto r
	}
	w = w + 1
	P = P + 24
	goto T
}
func Fn354(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, g, n, o, p, c, h, q, r, e, f, s, i int32
	var t int32
	var u int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j)+240))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn4818(m, l, g, n, l1, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 10 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 1 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b - 1
	Fn5410(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	goto a
}
func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, o, f, g, e, h, p, q, r, s, t, i int32
	var j int32
	_ = q
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = a - 1
	l = Fn3473(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	j = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn5415(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	f = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if l3 == f {
		goto d
	}
	base.MemoryCopy(m, g, l2, l3)
d:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(g+l3))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	q = Fn349(m, h, p, e, 8476575, 11, e, 1, c, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[14]))
	if t != 0 {
		goto e
	}
	i = 0
f:
	j = i
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	i = -1
	goto f
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, e, q, f, g, h, i, r, j, k, l, n, s, d int32
	o = l0
	m.StepsLeft = c - 1
	b = Fn417(m, 28)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(o)
	if l1 == e {
		if l2 == 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
			s = *(*int32)(unsafe.Add(a, _consts[15]))
			d = s
		} else {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			if r&65534 == 64 {
				j = 20
			} else {
				j = 4
			}
			k = *(*int32)(unsafe.Add(a, uint32(l2+j)))
			l = *(*int32)(unsafe.Add(a, _consts[15]))
			if uint32(k) < uint32(l) {
				n = k
			} else {
				n = l
			}
			d = n
		}
	} else {
		q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		if q&65534 == 64 {
			f = 20
		} else {
			f = 4
		}
		g = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		h = *(*int32)(unsafe.Add(a, _consts[15]))
		if uint32(g) < uint32(h) {
			i = g
		} else {
			i = h
		}
		d = i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	m.StepsLeft = c
	return b
}
func Fn445(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, G, H, r, f, s, c, g, I, J, t, h, u, K, aa, L int32
	var v, N, w, i, x, O, ab, P, j, Q, y, R, z, k, A, d int32
	var l, S, T, B, n, C, U, ac, V, D, W, E, o, F, X, ad int32
	var Y, p, Z, q int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch e + -64 {
	case 0, 1:
		q = 24
		goto a
	case 2:
		goto d
	default:
	}
	if e != 3 {
		goto e
	}
d:
	q = 12
a:
	m.StepsLeft = a
	return q
e:
	if e&128 == 0 {
		goto f
	}
	G = 12
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = H
	f = H<<2 + G
	s = l0 + G
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		q = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(s)))
	if c == 0 {
		Q = f
		goto h
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch g + -64 {
	case 0, 1:
		j = 24
		goto b
	case 2:
		goto i
	default:
	}
	if g != 3 {
		goto j
	}
i:
	j = 12
b:
	Q = j + f
h:
	r = r + -1
	f = Q
	s = s + 4
	goto g
f:
	y = 8
	R = int32(uint32(e) >> (uint(y) % 32))
	z = R
	k = R<<2 + y
	A = l0 + y
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		q = k
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(A)))
	if d == 0 {
		Z = k
		goto l
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch l + -64 {
	case 0, 1:
		p = 24
		goto c
	case 2:
		goto m
	default:
	}
	if l != 3 {
		goto n
	}
m:
	p = 12
c:
	Z = p + k
l:
	z = z + -1
	k = Z
	A = A + 4
	goto k
j:
	if g&128 == 0 {
		goto o
	}
	I = 12
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = J
	h = J<<2 + I
	u = c + I
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		j = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(u)))
	if K == 0 {
		L = h
		goto q
	}
	m.StepsLeft = a - 1
	aa = Fn445(m, K)
	b = m.M
	a = m.StepsLeft
	L = aa + h
q:
	t = t + -1
	h = L
	u = u + 4
	goto p
o:
	v = 8
	N = int32(uint32(g) >> (uint(v) % 32))
	w = N
	i = N<<2 + v
	x = c + v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		j = i
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(x)))
	if O == 0 {
		P = i
		goto s
	}
	m.StepsLeft = a - 1
	ab = Fn445(m, O)
	b = m.M
	a = m.StepsLeft
	P = ab + i
s:
	w = w + -1
	i = P
	x = x + 4
	goto r
n:
	if l&128 == 0 {
		goto t
	}
	S = 12
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	B = T
	n = T<<2 + S
	C = d + S
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		p = n
		goto c
	}
	U = *(*int32)(unsafe.Add(b, uint32(C)))
	if U == 0 {
		V = n
		goto v
	}
	m.StepsLeft = a - 1
	ac = Fn445(m, U)
	b = m.M
	a = m.StepsLeft
	V = ac + n
v:
	B = B + -1
	n = V
	C = C + 4
	goto u
t:
	D = 8
	W = int32(uint32(l) >> (uint(D) % 32))
	E = W
	o = W<<2 + D
	F = d + D
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		p = o
		goto c
	}
	X = *(*int32)(unsafe.Add(b, uint32(F)))
	if X == 0 {
		Y = o
		goto x
	}
	m.StepsLeft = a - 1
	ad = Fn445(m, X)
	b = m.M
	a = m.StepsLeft
	Y = ad + o
x:
	E = E + -1
	o = Y
	F = F + 4
	goto w
}
func Fn475(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[16]))
	switch d + -60 {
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
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8550213, 5)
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
	n = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8570554, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	k = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8550184, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8550179, 4)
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
func Fn491(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, e, g, b, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, f, K, L, h int32
	var N, O, i, P, j, Q, R, S, d, T int32
	var U, V, W, X, Y, Z, aa int64
	_ = q
	k = 0
	l = m.G0
	e = l - 144
	m.G0 = e
	g = 8
	b = e + g
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = 20
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	U = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = U
	V = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = V
	m.StepsLeft = c - 1
	Fn91(m, 11164580, 4)
	a = m.M
	c = m.StepsLeft
	W = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	m.StepsLeft = c - 1
	Fn91(m, 11164616, g)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Y = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Z
	m.StepsLeft = c - 1
	Fn312(m, 11164596)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	aa = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aa, int64(32))
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, _consts[32])) = k
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	m.StepsLeft = c - 1
	I = Fn490(m, l0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto c
	}
	f = 0
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	if K != 0 {
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = L + 16
	if l1 != 8 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn5335(m, 2, h)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = f
b:
	m.StepsLeft = c - 1
	Fn483(m, e+8)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = e + 144
	m.StepsLeft = c
	return d
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if i == 0 {
		*(*int64)(unsafe.Add(a, _consts[45])) = 0
		P = 1
		*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(P)
	}
	m.StepsLeft = c - 1
	j = Fn492(m, 2)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		d = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn5349(m)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5350(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn5335(m, 1, h)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn496(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, d, l, e, n, o, p, q, r, s, f, h, g int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[20]))
	k = *(*int32)(unsafe.Add(b, _consts[18]))
	d = j - k
	l = *(*int32)(unsafe.Add(b, _consts[37]))
	if l != 0 {
		goto c
	}
	g = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	e = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	n = *(*int32)(unsafe.Add(b, _consts[33]))
	o = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+8, c+12, n, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5416(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = base.B2i32(uint32(f) < uint32(d)) - base.B2i32(uint32(d) < uint32(f)) + e
	if d != f {
		e = h
		goto d
	}
	g = h
	goto a
e:
	g = -1
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, h, i, j, e, k, l, n, o, p, q int32
	_, _ = k, p
	f = m.G0
	b = f - 304
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l0
	m.StepsLeft = a - 1
	d = Fn7182(m, b+48, 256, 8564677, b+32)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, _consts[15]))
	if l1 == h {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	m.StepsLeft = a - 1
	i = Fn7182(m, b+48+d, 256-d, 8513522, b+16)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = i + d
b:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	m.StepsLeft = a - 1
	k = Fn7182(m, b+48+e, 256-e, 8564656, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = 0
	o = *(*int32)(unsafe.Add(c, _consts[46]))
	m.StepsLeft = a - 1
	p = Fn3385(m, o, b+48, n)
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
}
func Fn544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, j, k, l, g, h, n, f, i, o, p, q, d, r, s int32
	var t int32
	var u int64
	_ = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 1 {
		g = e
		h = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == e {
		g = e
		h = c
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, e, j, c)
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = l
	h = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = n - h
	i = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f < 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, o+p, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if !(d < 1) {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + d
		t = 128
		u = *(*int64)(unsafe.Add(a, _consts[48]))
		*(*int64)(unsafe.Add(a, _consts[48])) = u + base.I64_extend_i32_u(d)
		f = f - d
		i = d + i
		goto c
	}
d:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b
	return 0
}
func Fn561(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var l, n, o, g, h, c, d, e, i, q, f, r, p, s, j, k int32
	l = 119
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+58)))
	o = n + -97
	if 22 < uint32(o) {
		g = l
		goto a
	}
	if int32(1)<<(uint(o)%32)&4325377 == 0 {
		g = l
		goto a
	}
	g = n
a:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(g)
	h = 0
	c = h
	d = h
	e = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 3 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+59+c))))
	if i == 43 {
		goto e
	}
	if i != 98 {
		goto f
	}
	j = d
	k = 1
c:
	c = c + 1
	d = j
	e = k
	goto d
b:
	if e != 0 {
		goto g
	}
	f = 1
h:
	if d == 0 {
		p = f
		goto i
	}
	r = 43
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(r)
	p = f + 1
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+p))) = uint8(s)
	m.StepsLeft = b
	return
f:
	if i != 0 {
		j = d
		k = e
		goto c
	}
	goto b
e:
	j = 1
	k = e
	goto c
g:
	q = 98
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(q)
	f = 2
	goto h
}
func Fn571(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, f, t, g, u, d, e, v, h, i, w, x, j, k, l int32
	var n, y, o, p, z, q, A, B, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	f = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	j = d
	k = f
	l = d
	n = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, l, 0, j, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	z = *(*int32)(unsafe.Add(b, uint32(p)+12))
	m.StepsLeft = a - 1
	q = Fn569(m, p+16, z, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	B = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if B&64 != 0 {
		goto f
	}
	r = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto e
c:
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto h
	}
	o = e
	goto b
a:
	m.StepsLeft = a
	return
h:
	h = c + 12
	i = 1
	m.StepsLeft = a - 1
	w = Fn3453(m, e, h, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		o = h
		goto b
	}
	j = 4
	k = 9
	l = i
	n = e
	goto d
f:
	r = 6
	goto g
}
func Fn605(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, f, g, c, h, i, a, u, v, j, w, d, k, x, y, l int64
	var n, o, p, q, r, z, s, t, A int64
	e = 86400
	f = base.I64_div_s(l0, e)
	g = f + (l0-f*e)>>63
	c = g + 719468
	if c < 0 {
		h = g + 573372
	} else {
		h = c
	}
	i = base.I64_div_s(h, int64(146097))
	a = i*-146097 + c
	u = base.I64_div_u_s(a, int64(36524))
	v = base.I64_div_u_s(a, int64(146096))
	j = 1460
	w = base.I64_div_u_s(a, j)
	d = u + a - (v + w)
	k = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = k + i*400
	x = base.I64_div_u_s(d, j)
	y = base.I64_div_u_s(d, int64(36500))
	l = a - x + y + k*-365
	n = 5
	o = 2
	p = l*n + o
	q = 153
	r = base.I64_div_u_s(p, q)
	z = base.I64_div_u_s(r*q+o, n)
	*(*int64)(unsafe.Add(b, uint32(l3))) = l - z + 1
	if uint64(p) < 1530 {
		s = 3
	} else {
		s = -9
	}
	t = s + r
	*(*int64)(unsafe.Add(b, uint32(l2))) = t
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = A + base.I64_extend_i32_u(base.B2i32(t < 3))
	return
}
func Fn607(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, k, l, N, n, e, o, p, O, P, Q, q, r, s, R int32
	var f, t, S, g, u, v, T, U, V, h, w, x, W, X, Y, y int32
	var c, i, z, A, B, C, Z, aa, j, D, E, F, G, H, I, J int64
	var K int64
	L = m.G0
	d = L - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch N + -1 {
	case 0, 1:
		n = 3600
		i = c + base.I64_extend_i32_s(l) + base.I64_extend_i32_s(k*n)
		e = 0
		m.StepsLeft = b - 1
		Fn605(m, i, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
		z = 86400
		A = base.I64_rem_s(i, z)
		B = A>>63&z + A
		o = base.I32_wrap_i64(B)
		p = 60
		O = base.I32_rem_u_s(o, p)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(O)
		P = base.I32_div_u_s(o, n)
		C = base.I64_extend_i32_u(P)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
		Q = base.I32_div_s(base.I32_wrap_i64(C*4294963696+B), p)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Q)
	case 2:
		q = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		s = d + 12
		R = m.G0
		f = R - 16
		m.G0 = f
		if r == q {
		} else {
			m.StepsLeft = b - 1
			t = Fn633(m, r, c, f+8)
			a = m.M
			b = m.StepsLeft
			if t == 0 {
			} else {
				if s == 0 {
				} else {
					S = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(s))) = S
				}
			}
		}
		m.G0 = f + 16
		Z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		aa = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
		j = Z + aa
		g = 0
		m.StepsLeft = b - 1
		Fn605(m, j, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
		D = 86400
		E = base.I64_rem_s(j, D)
		F = E>>63&D + E
		u = base.I32_wrap_i64(F)
		v = 60
		T = base.I32_rem_u_s(u, v)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(T)
		U = base.I32_div_u_s(u, int32(3600))
		G = base.I64_extend_i32_u(U)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
		V = base.I32_div_s(base.I32_wrap_i64(G*4294963696+F), v)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(V)
	default:
		h = 0
		m.StepsLeft = b - 1
		Fn605(m, c, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
		H = 86400
		I = base.I64_rem_s(c, H)
		J = I>>63&H + I
		w = base.I32_wrap_i64(J)
		x = 60
		W = base.I32_rem_u_s(w, x)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(W)
		X = base.I32_div_u_s(w, int32(3600))
		K = base.I64_extend_i32_u(X)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
		Y = base.I32_div_s(base.I32_wrap_i64(K*4294963696+J), x)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Y)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn608(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, j, k, d, l, n, A, B, C, o, c, D, e, p, q int32
	var E, F, G, H, I, J, K, L, f int32
	var g, r, s, t, u, N, h, v, w, x, y int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch z + -1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		f = 0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	m.StepsLeft = b
	return
b:
	f = 1
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn634(m, l1, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	h = l1 + N
	e = 0
	m.StepsLeft = b - 1
	Fn605(m, h, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	v = 86400
	w = base.I64_rem_s(h, v)
	x = w>>63&v + w
	p = base.I32_wrap_i64(x)
	q = 60
	E = base.I32_rem_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(E)
	F = base.I32_div_u_s(p, int32(3600))
	y = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	G = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), q)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn650(m, l0, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn652(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = 3600
	g = l1 + base.I64_extend_i32_s(i) + base.I64_extend_i32_s(j*k)
	d = 0
	m.StepsLeft = b - 1
	Fn605(m, g, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	r = 86400
	s = base.I64_rem_s(g, r)
	t = s>>63&r + s
	l = base.I32_wrap_i64(t)
	n = 60
	A = base.I32_rem_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(A)
	B = base.I32_div_u_s(l, k)
	u = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	C = base.I32_div_s(base.I32_wrap_i64(u*4294963696+t), n)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn614(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, p, j, e, f, k, l, n, q, r, o, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g == 60 {
		goto b
	}
	h = g
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 25 < uint32((h&223+-65)&255) {
		goto d
	}
	i = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	h = p
	d = d + 1
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	o = d + -1
	if o < 1 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn5426(m, c, o)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	m.StepsLeft = a
	return s
b:
	j = 1
	e = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c + e
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k == 0 {
		goto a
	}
	if k != 62 {
		e = e + 1
		goto f
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f + l
	n = e + -1
	if n < l {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5426(m, c+j, n)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return q
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, x, aa, ab, ac, ad, g, ae, h, af, y, i, ag, n, c int32
	var z, A, B, C, o, D, E, F, p, G, H, ah, e, I, q, J int32
	var K, L, ai, aj, j, ak, k, al, N, l, am, r, d, O, P, Q int32
	var R, s, S, T, U, t, V, W, an, f, u, ao, v, ap, aq, w int32
	var ar, as, at, au int32
	var X int64
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = 20
	*(*int32)(unsafe.Add(a, uint32(Y+Z*x))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(aa+ab*x)+4)) = l2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l3&3 == 0 {
		c = l3
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ad != 0 {
		goto e
	}
	I = l3 - l3
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = I + q
	K = J + 1
	m.StepsLeft = b - 1
	L = Fn5417(m, ac, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
	if l3&3 == 0 {
		d = l3
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aj != 0 {
		goto h
	}
	u = l3 - l3
i:
	if u == 0 {
		goto j
	}
	base.MemoryCopy(m, L+q, l3, u)
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = base.I64_extend_i32_u(K)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+J))) = uint8(v)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 20
	*(*int32)(unsafe.Add(a, uint32(ap+aq*w)+8)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(ar+as*w)+12)) = v
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(at+au*w)+16)) = v
	X = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = X + 1
	m.StepsLeft = b
	return base.I32_wrap_i64(X)
c:
	I = e - l3
	goto f
a:
	z = c + -5
	A = c + -4
k:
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
		goto k
	}
	F = C
	p = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah != 0 {
		F = H
		p = p + G
		goto l
	}
	e = H
	goto c
e:
	g = l3 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ae == 0 {
		e = g
		goto c
	}
	h = l3 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		e = h
		goto c
	}
	y = 3
	i = l3 + y
	if i&y == 0 {
		c = i
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == 0 {
		e = i
		goto c
	}
	n = l3 + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	c = n
	goto a
g:
	m.StepsLeft = b
	return 0
d:
	u = f - l3
	goto i
b:
	O = d + -5
	P = d + -4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	s = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = s
		goto m
	}
	U = R
	t = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an != 0 {
		U = W
		t = t + V
		goto n
	}
	f = W
	goto d
h:
	j = l3 + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak == 0 {
		f = j
		goto d
	}
	k = l3 + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		f = k
		goto d
	}
	N = 3
	l = l3 + N
	if l&N == 0 {
		d = l
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		f = l
		goto d
	}
	r = l3 + 4
	if r&3 != 0 {
		f = r
		goto d
	}
	d = r
	goto b
}
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var D, c, e, f, E, p, F, g, q, G, i, H, j, I, r, k int32
	var J, l, d, s, t, u, v, n, w, x, y, o, z, A, K, h int32
	var B, C int32
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if D != 34 {
		goto c
	}
	c = 0
	e = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if f == 92 {
		goto f
	}
	if f == 34 {
		goto g
	}
	if f == 39 {
		goto c
	}
	if f == 44 {
		goto c
	}
	p = e + 1
h:
	if l0 == 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(f)
i:
	c = c + 1
	e = p
	goto e
d:
	m.StepsLeft = a
	return C
c:
	if l0 == 0 {
		goto j
	}
	g = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	*(*uint8)(unsafe.Add(b, uint32(l0+g))) = uint8(q)
	if q != 0 {
		g = g + 1
		goto k
	}
	m.StepsLeft = a
	return g + 0
g:
	if l0 == 0 {
		C = c
		goto d
	}
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(F)
	m.StepsLeft = a
	return c
f:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if E != 92 {
		goto c
	}
	p = e + 2
	goto h
j:
	if l1&3 == 0 {
		d = l1
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if G != 0 {
		goto l
	}
	B = l1 - l1
m:
	C = B
	goto d
b:
	B = h - l1
	goto m
a:
	s = d + -5
	t = d + -4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(b, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto n
	}
	y = v
	o = n
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	K = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if K != 0 {
		y = A
		o = o + z
		goto o
	}
	h = A
	goto b
l:
	i = l1 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if H == 0 {
		h = i
		goto b
	}
	j = l1 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if I == 0 {
		h = j
		goto b
	}
	r = 3
	k = l1 + r
	if k&r == 0 {
		d = k
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if J == 0 {
		h = k
		goto b
	}
	l = l1 + 4
	if l&3 != 0 {
		h = l
		goto b
	}
	d = l
	goto a
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, e, f, g, k, h, l, n, o, p, q, r, s, i int32
	d = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	base.MemoryFill(m, b+12, d, int32(68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	if l2 != 0 {
		e = 2
	} else {
		e = d
	}
	f = 0
	if l6 != 0 {
		g = 4
	} else {
		g = f
	}
	k = e | base.B2i32(l3 != f) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(k)
	m.StepsLeft = c - 1
	h = Fn2933(m, l0, 7, 0, b+8)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = c
		return 0
	}
	if h != 0 {
		i = h
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		if l3 == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+56))
			*(*int32)(unsafe.Add(a, uint32(l3))) = o
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			*(*int32)(unsafe.Add(a, uint32(l4))) = p
		}
		if l2 == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+64))
			*(*int32)(unsafe.Add(a, uint32(l2))) = q
		}
		if l6 == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b)+68))
			*(*int32)(unsafe.Add(a, uint32(l6))) = r
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+72))
		i = s
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return i
}
func Fn768(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, f, g, o, d, p, q, h, r, s, i, j, k, l int32
	var t, u, v, w, x, y, z int32
	_, _ = u, y
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e) < 2 {
		goto c
	}
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn3420(m, g, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g
	j = f
	k = 0
d:
	l = 0
	m.StepsLeft = a - 1
	Fn3421(m, j, i, l, l, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	u = Fn2741(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn759(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn2735(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto e
c:
	if e == 0 {
		goto b
	}
	d = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != 4 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	goto b
a:
	m.StepsLeft = a
	return
f:
	h = 1
	m.StepsLeft = a - 1
	r = Fn3446(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	i = h
	j = 9
	k = d
	goto d
}
func Fn770(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, j, k, t, u, l, n, o int32
	var p, v, w, e, x int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g) < 2 {
		goto c
	}
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn3420(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = i
	n = h
	o = 0
d:
	p = 0
	m.StepsLeft = a - 1
	Fn3421(m, n, l, p, p, o)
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
	Fn728(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto e
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = w
	goto b
c:
	if g == 0 {
		e = f
		goto b
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 4 {
		goto g
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	e = j
	goto b
a:
	m.StepsLeft = a
	return
g:
	k = 1
	m.StepsLeft = a - 1
	t = Fn3446(m, d, c+12, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	l = k
	n = 9
	o = d
	goto d
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, h, c, i, l, j, f, g, n, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((e+-58)&255) < 246 {
		goto c
	}
	h = e
	c = 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((h+-48)&255) {
		goto e
	}
	if !(uint32(l1) <= uint32(c+-1)) {
		i = d + c
		*(*int32)(unsafe.Add(b, uint32(l0))) = i
		l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
		h = l
		c = c + 1
		goto d
	}
e:
	f = c + -1
	if l2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
f:
	m.StepsLeft = a - 1
	g = Fn5424(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, g, d, f)
g:
	m.StepsLeft = a - 1
	q = Fn7202(m, g, 0, 10)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	if e&255 == 0 {
		m.StepsLeft = a
		return -9999999
	}
	j = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	d = j
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn803(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, g, q, r, s, d, y, e, f, h, i, t, j, k int32
	var l, z, A, u, v, w, n, x, B int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	q = g + -32
	if 27 < uint32(q) {
		goto d
	}
	if int32(1)<<(uint(q)%32)&201388801 != 0 {
		goto a
	}
d:
	if g == 0 {
		goto a
	}
	if g != 9 {
		r = 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = p + r
		c = c + r
		goto c
	}
a:
	s = 1
	m.StepsLeft = a - 1
	d = Fn5424(m, s, c+s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, d, o, c)
f:
	e = 9183136
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto h
	}
	x = 0
i:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return x
	}
e:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	h = Fn7221(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn7221(m, f)
	b = m.M
	a = m.StepsLeft
	if d != f {
		goto j
	}
	n = 0
b:
	if n == 0 {
		x = e
		goto i
	}
	e = e + 12
	goto g
j:
	if uint32(h) < uint32(i) {
		goto k
	}
	t = i
l:
	j = d
	k = f
	l = t
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto n
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[49]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[49]))))
	if v == w {
		j = j + u
		k = k + u
		l = l + -1
		goto m
	}
	n = v - w
	goto b
k:
	t = h
	goto l
n:
	n = h - i
	goto b
}
func Fn826(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, g, c, h, l, i, f, n, j, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((e+-58)&255) < 246 {
		goto c
	}
	g = e
	c = 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((g+-48)&255) {
		goto e
	}
	if !(uint32(l1) <= uint32(c+-1)) {
		h = d + c
		*(*int32)(unsafe.Add(b, uint32(l0))) = h
		l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
		g = l
		c = c + 1
		goto d
	}
e:
	m.StepsLeft = a - 1
	f = Fn5424(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	j = c + -1
	if j == 0 {
		goto f
	}
	base.MemoryCopy(m, f, d, j)
f:
	m.StepsLeft = a - 1
	q = Fn7202(m, f, 0, 10)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	if e&255 == 0 {
		m.StepsLeft = a
		return -9999999
	}
	i = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	d = i
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, w, x, h, y, z, A, B, i, d, e, j, C, D int32
	var E, F, G, H, I, c, J, K, L, N, f, k, l, n, o, p int32
	var q, r, s, t int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto d
	}
b:
	m.StepsLeft = b - 1
	A = Fn3167(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
d:
	i = g + -8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto e
	}
	e = h + -8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto f
	}
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	Fn5351(m, D, 8409457, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if F != 0 {
		c = j
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	Fn642(m, d, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	c = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if J != 0 {
		f = c
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn642(m, c, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(k)+176))
	r = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if q != r {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(k)+48))
	t = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if s == t {
		o = 0
		goto c
	}
	if s < t {
		goto j
	}
	l = 1
k:
	p = l
l:
	m.StepsLeft = b
	return p
c:
	p = o
	goto l
i:
	if q < r {
		goto m
	}
	n = 1
n:
	o = n
	goto c
j:
	l = -1
	goto k
m:
	n = -1
	goto n
}
func Fn847(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, d, e, p, f, q, g, h, i, r, j, s int32
	var t, u int32
	var v, w int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn845(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3222(m, c, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-24))))
	if o != 1 {
		goto b
	}
	d = -20
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c+-24))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c+d))) = e
	switch e + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	h = -16
	w = *(*int64)(unsafe.Add(a, uint32(l0+h)))
	*(*int64)(unsafe.Add(a, uint32(c+h))) = w
	i = -4
	r = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	*(*int32)(unsafe.Add(a, uint32(c+i))) = r
	j = -8
	s = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	m.StepsLeft = b - 1
	t = Fn5425(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+j))) = t
	goto b
c:
	g = -16
	v = *(*int64)(unsafe.Add(a, uint32(l0+g)))
	*(*int64)(unsafe.Add(a, uint32(c+g))) = v
	m.StepsLeft = b
	return c
e:
	f = -16
	q = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	*(*int32)(unsafe.Add(a, uint32(c+f))) = q
	m.StepsLeft = b
	return c
}
func Fn914(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, o, f, p, d, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	h = d
	i = d
	j = e
	k = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, j, h, 0, i, k)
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
e:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	u = Fn3473(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w + -8
	m.StepsLeft = a - 1
	x = Fn915(m, c+12, s)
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
	Fn5351(m, l, 8409354, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	h = 1
	i = 6
	j = 9
	k = g
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn916(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, o, f, p, d, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	h = d
	i = d
	j = e
	k = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, j, h, 0, i, k)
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
e:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	u = Fn3473(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w + -8
	m.StepsLeft = a - 1
	x = Fn915(m, c+12, s)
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
	Fn5351(m, l, 8409401, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	h = 1
	i = 6
	j = 9
	k = g
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn921(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, q, f, r, d, g, s, h, i, j, k, t, l, u int32
	var n, v, w, o, x, y int32
	p = m.G0
	c = p - 16
	m.G0 = c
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
	d = 0
	h = d
	i = e
	j = d
	k = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, i, h, 0, k, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	l = l0 + 16
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = u + -8
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	v = Fn915(m, c+12, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	o = 0
	m.StepsLeft = a - 1
	Fn5351(m, o, 8409354, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 7 {
		goto e
	}
	h = 1
	i = 9
	j = g
	k = 6
	goto d
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn922(m, l, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn924(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, q, f, r, d, g, s, h, i, j, k, t, l, u int32
	var n, v, w, o, x, y int32
	p = m.G0
	c = p - 16
	m.G0 = c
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
	d = 0
	h = d
	i = e
	j = d
	k = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, i, h, 0, k, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	l = l0 + 16
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = u + -8
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	v = Fn915(m, c+12, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	o = 0
	m.StepsLeft = a - 1
	Fn5351(m, o, 8409401, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 7 {
		goto e
	}
	h = 1
	i = 9
	j = g
	k = 6
	goto d
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn922(m, l, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn934(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, b, i, j, k, e, l, n, o, p, q, r, s, t, d int32
	var u, f int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if j == 8 {
		goto b
	}
	e = g
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, i, e, 8426456, b)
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	r = Fn935(m, o, p, q)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = 2
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 776
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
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
func Fn945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, c, k, l, n, e, o, p, q, f, g, h, r, s int32
	var t, u, v, w, x, y, z int32
	_ = v
	i = 0
	j = m.G0
	d = 16
	c = j - d
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	e = i
d:
	m.StepsLeft = b - 1
	o = Fn3463(m, k, e, 8526769, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	g = f + -8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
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
	e = l0 + d
	goto d
a:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	v = Fn3473(m, l1, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn946(m, x+-24, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn948(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, f, g, d, k, l, e, n, o, h, p, q, r, i, s int32
	var t, u, v, w int64
	j = m.G0
	c = j - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn908(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(e+-20)))
	switch n + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int64)(unsafe.Add(a, uint32(i)+176))
	m.StepsLeft = b - 1
	Fn608(m, i, w)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	m.StepsLeft = b - 1
	Fn611(m, d, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = e + -16
	u = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn610(m, d, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	t = *(*int64)(unsafe.Add(a, uint32(e+-16)))
	m.StepsLeft = b - 1
	Fn609(m, d, t)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn954(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, b, i, j, k, e, f, l, n, o, p, q, r, s, t int32
	var d, u int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto b
	}
	f = g
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, i, f, 8464150, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn955(m, o, p, q, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn957(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, b, i, j, k, e, f, l, n, o, p, q, r, s, t int32
	var d, u int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto b
	}
	f = g
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, i, f, 8462872, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn958(m, o, p, q, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn962(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, p, f, q, g, d, r, s, h, t, u, i, j, k int32
	var l, v, w, n, x, y, z int32
	o = m.G0
	c = o - 32
	m.G0 = c
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	i = e
	j = g
	k = g
d:
	l = 0
	m.StepsLeft = a - 1
	Fn3421(m, i, j, l, l, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn842(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn961(m, c+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	goto e
c:
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r != 4 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	goto b
a:
	m.StepsLeft = a
	return
f:
	h = 1
	m.StepsLeft = a - 1
	t = Fn3446(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	i = 9
	j = h
	k = d
	goto d
}
func Fn971(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, o, f, p, d, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	h = d
	i = d
	j = e
	k = d
d:
	m.StepsLeft = a - 1
	Fn3421(m, j, h, 0, i, k)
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
e:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	u = Fn3473(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w + -24
	m.StepsLeft = a - 1
	x = Fn972(m, c+12, s)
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
	Fn5351(m, l, 8409303, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	h = 1
	i = 6
	j = 9
	k = g
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn1026(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, d, l, n, o, p, q, c, h, r, s, t, f, i, u int32
	var j, v, w, x, k, y int32
	_, _ = o, r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int32)(unsafe.Add(a, uint32(g+-24)))
	d = l0 + 72
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+-28)))
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	c = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == q {
		goto b
	}
	if c == p {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		c = h
		goto c
	}
b:
	m.StepsLeft = b - 1
	r = Fn3473(m, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = t + -8
	m.StepsLeft = b - 1
	i = Fn643(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	base.MemoryCopy(m, i, e, int32(224))
	j = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn5425(m, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = v
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = k
e:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
}
func Fn1071(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, f, l, v, n, w, i, j, x, o, y, z, p, q, r, s int32
	var A, t, B, e, k, C int32
	var d, D, g, h, E, F, G, H, c float64
	u = m.G0
	f = u - 16
	m.G0 = f
	l = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == l {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = 0
	p = i
	q = i
	r = l
	s = i
e:
	m.StepsLeft = a - 1
	Fn3421(m, r, p, 0, q, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	d = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	B = m.G0
	e = B - 16
	m.G0 = e
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if 1072243195 < uint32(k) {
		goto g
	}
	if uint32(k) < 1045430272 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn7108(m, d, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	c = D
a:
	m.G0 = e + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	goto f
h:
	t = f + 8
	goto c
d:
	j = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 5 {
		t = j
		goto c
	}
	o = 1
	m.StepsLeft = a - 1
	y = Fn3449(m, j, f+8, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto h
	}
	p = o
	q = 20
	r = 9
	s = j
	goto e
b:
	m.StepsLeft = a
	return
g:
	if !(uint32(k) < 2146435072) {
		c = base.F64_sub(d, d)
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn7107(m, d, e)
	b = m.M
	a = m.StepsLeft
	g = *(*float64)(unsafe.Add(b, uint32(e)+8))
	h = *(*float64)(unsafe.Add(b, uint32(e)))
	switch C & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	m.StepsLeft = a - 1
	E = Fn7108(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = E
	goto a
k:
	m.StepsLeft = a - 1
	H = Fn7105(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(H)
	goto a
j:
	m.StepsLeft = a - 1
	G = Fn7108(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(G)
	goto a
i:
	m.StepsLeft = a - 1
	F = Fn7105(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = F
	goto a
}
func Fn1072(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, f, l, v, n, w, i, j, x, o, y, z, p, q, r, s int32
	var A, t, B, d, k, C int32
	var e, D, g, h, E, F, G, H, c float64
	u = m.G0
	f = u - 16
	m.G0 = f
	l = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == l {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = 0
	p = i
	q = i
	r = l
	s = i
e:
	m.StepsLeft = a - 1
	Fn3421(m, r, p, 0, q, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	e = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	B = m.G0
	d = B - 16
	m.G0 = d
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(k) {
		goto g
	}
	if uint32(k) < 1044816030 {
		c = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn7105(m, e, float64(0))
	b = m.M
	a = m.StepsLeft
	c = D
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	goto f
h:
	t = f + 8
	goto c
d:
	j = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 5 {
		t = j
		goto c
	}
	o = 1
	m.StepsLeft = a - 1
	y = Fn3449(m, j, f+8, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto h
	}
	p = o
	q = 20
	r = 9
	s = j
	goto e
b:
	m.StepsLeft = a
	return
g:
	if !(uint32(k) < 2146435072) {
		c = base.F64_sub(e, e)
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn7107(m, e, d)
	b = m.M
	a = m.StepsLeft
	g = *(*float64)(unsafe.Add(b, uint32(d)+8))
	h = *(*float64)(unsafe.Add(b, uint32(d)))
	switch C & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	m.StepsLeft = a - 1
	E = Fn7105(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = E
	goto a
k:
	m.StepsLeft = a - 1
	H = Fn7108(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = H
	goto a
j:
	m.StepsLeft = a - 1
	G = Fn7105(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(G)
	goto a
i:
	m.StepsLeft = a - 1
	F = Fn7108(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(F)
	goto a
}
func Fn1073(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, e, j, t, k, u, g, h, v, l, w, x, n, o, p, q int32
	var y, r, z, d, i, A int32
	var c, B, C, D, E, f float64
	s = m.G0
	e = s - 16
	m.G0 = e
	j = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t == j {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	c = *(*float64)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	z = m.G0
	d = z - 16
	m.G0 = d
	i = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < uint32(i) {
		goto g
	}
	if uint32(i) < 1044381696 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn7137(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = B
b:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	goto f
h:
	r = e + 8
	goto c
d:
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		r = h
		goto c
	}
	l = 1
	m.StepsLeft = a - 1
	w = Fn3449(m, h, e+8, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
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
	if !(uint32(i) < 2146435072) {
		f = base.F64_sub(c, c)
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn7107(m, c, d)
	b = m.M
	a = m.StepsLeft
	C = *(*float64)(unsafe.Add(b, uint32(d)))
	D = *(*float64)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	E = Fn7137(m, C, D, A&1)
	b = m.M
	a = m.StepsLeft
	f = E
	goto b
}
func Fn1074(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var E, i, p, F, q, G, k, l, H, r, I, J, s, t, u, v int32
	var K, w, g int32
	var c, d, x, a, y, f, z, A, h, B, n, C, D, j float64
	var o int64
	E = m.G0
	i = E - 16
	m.G0 = i
	p = 1
	F = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if F == p {
		goto e
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, q)
	e = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	s = k
	t = k
	u = p
	v = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, u, s, 0, t, v)
	e = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	m.G0 = i + 16
	m.StepsLeft = b
	return
c:
	c = *(*float64)(unsafe.Add(e, uint32(w)))
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	o = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(int64(uint64(o)>>32)) & 2147483647
	if uint32(g) < 1072693248 {
		goto h
	}
	if g+-1072693248|base.I32_wrap_i64(o) != 0 {
		goto i
	}
	j = base.F64_add(base.F64_mul(c, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	*(*float64)(unsafe.Add(e, uint32(l1))) = j
	goto g
j:
	w = i + 8
	goto c
e:
	l = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if H == 5 {
		w = l
		goto c
	}
	r = 1
	m.StepsLeft = b - 1
	I = Fn3449(m, l, i+8, r)
	e = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	s = r
	t = 20
	u = 9
	v = l
	goto f
a:
	m.StepsLeft = b
	return
h:
	if 1071644671 < uint32(g) {
		goto k
	}
	if uint32(g+-1048576) < 1044381696 {
		D = c
		goto d
	}
	d = base.F64_mul(c, c)
	j = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), c)
	goto b
i:
	j = base.F64_div(float64(0), base.F64_sub(c, c))
	goto b
d:
	j = D
	goto b
k:
	x = float64(1)
	a = base.F64_mul(base.F64_sub(x, base.F64_abs(c)), float64(0.5))
	y = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), x))
	f = base.F64_sqrt(a)
	if uint32(g) < 1072640819 {
		goto l
	}
	z = base.F64_add(base.F64_mul(f, y), f)
	n = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(z, z), float64(-6.123233995736766e-17)))
m:
	if o < 0 {
		goto n
	}
	C = n
o:
	D = C
	goto d
l:
	A = float64(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & -4294967296)
	B = base.F64_div(base.F64_sub(a, base.F64_mul(h, h)), base.F64_add(f, h))
	n = base.F64_add(base.F64_sub(base.F64_sub(A, base.F64_add(h, h)), base.F64_sub(base.F64_mul(base.F64_add(f, f), y), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(B, B)))), A)
	goto m
n:
	C = base.F64_neg(n)
	goto o
}
func Fn1075(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f := m.M
	var E, h, p, F, q, G, l, n, H, r, I, J, s, t, u, v int32
	var K, w, i int32
	var e, x, d, y, b, z, A, B, a, o, j, C, D, g float64
	var k int64
	E = m.G0
	h = E - 16
	m.G0 = h
	p = 1
	F = *(*int32)(unsafe.Add(f, uint32(l0)+28))
	if F == p {
		goto e
	}
	q = 1
	m.StepsLeft = c - 1
	Fn3420(m, q, q)
	f = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	l = 0
	s = l
	t = l
	u = p
	v = l
f:
	m.StepsLeft = c - 1
	Fn3421(m, u, s, 0, t, v)
	f = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
g:
	m.G0 = h + 16
	m.StepsLeft = c
	return
c:
	e = *(*float64)(unsafe.Add(f, uint32(w)))
	*(*int32)(unsafe.Add(f, uint32(l1)+8)) = 5
	k = base.I64_reinterpret_f64(e)
	i = base.I32_wrap_i64(int64(uint64(k)>>32)) & 2147483647
	if uint32(i) < 1072693248 {
		goto h
	}
	if i+-1072693248|base.I32_wrap_i64(k) != 0 {
		goto i
	}
	if -1 < k {
		goto j
	}
	x = float64(3.141592653589793)
k:
	g = x
a:
	*(*float64)(unsafe.Add(f, uint32(l1))) = g
	goto g
l:
	w = h + 8
	goto c
e:
	n = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+56)))
	if H == 5 {
		w = n
		goto c
	}
	r = 1
	m.StepsLeft = c - 1
	I = Fn3449(m, n, h+8, r)
	f = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		goto l
	}
	s = r
	t = 20
	u = 9
	v = n
	goto f
b:
	m.StepsLeft = c
	return
h:
	if 1071644671 < uint32(i) {
		goto m
	}
	if uint32(i) < 1012924417 {
		D = float64(1.5707963267948966)
		goto d
	}
	d = base.F64_mul(e, e)
	g = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), e), float64(1.5707963267948966))
	goto a
i:
	g = base.F64_div(float64(0), base.F64_sub(e, e))
	goto a
j:
	x = float64(0)
	goto k
d:
	g = D
	goto a
m:
	if !(-1 < k) {
		y = float64(1)
		b = base.F64_mul(base.F64_add(e, y), float64(0.5))
		z = base.F64_sqrt(b)
		A = base.F64_sub(float64(1.5707963267948966), base.F64_add(z, base.F64_add(base.F64_mul(z, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), y))), float64(-6.123233995736766e-17))))
		g = base.F64_add(A, A)
		goto a
	}
	B = float64(1)
	a = base.F64_mul(base.F64_sub(B, e), float64(0.5))
	o = base.F64_sqrt(a)
	j = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & -4294967296)
	C = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), B)), o), base.F64_div(base.F64_sub(a, base.F64_mul(j, j)), base.F64_add(o, j))), j)
	D = base.F64_add(C, C)
	goto d
}
func Fn1085(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, d, e, s, h, t, u, i, j, k, l int32
	var v, n, o int32
	var w int64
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
	w = *(*int64)(unsafe.Add(b, uint32(n)))
	if w&9223372036854775807 < 9218868437227405312 {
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
func Fn1096(m *base.Module, l0 int32, l1 int32) {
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
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_div(v, float64(180)), float64(3.141592653589793))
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
func Fn1097(m *base.Module, l0 int32, l1 int32) {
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
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_div(v, float64(3.141592653589793)), float64(180))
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
func Fn1099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, e, p, h, f, i, j, g, k, q, c, d, r, l, s, n int32
	o = m.G0
	e = o - 48
	m.G0 = e
	if 4294967260 < uint32(l1+-37) {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[3]))
	n = p
b:
	m.G0 = e + 48
	m.StepsLeft = a
	return n
a:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(h)
	f = l0
	i = h
	j = e + 32
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = j + -1
	k = base.I32_div_u_s(f, l1)
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f-k*l1)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(q)
	c = i + 1
	if uint32(l1) <= uint32(f) {
		f = k
		i = c
		j = g
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn5415(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	l = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c == l {
		goto e
	}
	base.MemoryCopy(m, d+16, g, c)
e:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(s)
	n = d
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, k, l, d, n, e, o, p, h, q, r, i, s, f, g int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l1 == l0 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn1122(m, b+12, 4, l3)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		g = -1
		goto c
	}
	d = l1 - l0
	if d != -1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	f = n
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	g = 0
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
d:
	e = d + 1
	if e&d != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(c, uint32(b)+12))
	i = o
f:
	s = base.I32_rem_u_s(i, e)
	f = s + l0
	goto a
e:
	p = base.I32_rem_u_s(int32(-1), e)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if uint32(h) <= uint32(-2-p) {
		i = h
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn1122(m, b+12, 4, l3)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != -1 {
		goto g
	}
	g = -1
	goto c
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 28
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn1141(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn1141(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn1227(m *base.Module, l0 int32, l1 int32) int32 {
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
	if t != 7 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = u
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
e:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[56]))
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
	h = Fn4802(m, g)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w + -1 {
	case 0:
		n = h
		goto d
	case 1:
		goto g
	default:
		i = f
	}
c:
	o = i
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8192, 8503122, e)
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
		q = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = A
i:
	m.StepsLeft = b - 1
	B = Fn5221(m, q)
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
	goto f
d:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = x + 16
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k != 0 {
		goto j
	}
	l = 8456567
k:
	o = l
	goto h
j:
	l = k + 16
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn1305(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, d, e int32
	var q, r int64
	_ = i
	f = m.G0
	b = f - 48
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[57])) = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	*(*int32)(unsafe.Add(a, _consts[59])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	m.StepsLeft = c - 1
	i = Fn4816(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k != 4 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
c:
	m.G0 = b + 48
	e = 0
	m.StepsLeft = c
	return base.B2i32(e < d) - base.B2i32(d < e)
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	n = Fn5109(m, b, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = n
	goto c
}
func Fn1355(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, e, g, o, h, p, q, r, i, s, j, t, k, l int32
	var u, v, f int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o < g {
		goto f
	}
	h = -1
g:
	f = h
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	u = Fn5157(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	f = u
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = 4
	l = t
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto k
	}
	i = 262
l:
	k = i
	l = d
	goto b
d:
	if d == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	p = Fn5159(m, e, d)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	f = p
	goto a
f:
	h = 1
	goto g
c:
	m.StepsLeft = c
	return 0
k:
	i = 6
	goto l
i:
	j = 6
	goto j
}
func Fn1356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, g, p, e, c, q, r, h, s, f, d, i, t, u, j int32
	var v, w, x, k, y, z, A, l, B int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 6 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o
	c = 0
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	d = 0
g:
	i = 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = 0
	m.StepsLeft = b - 1
	v = Fn1116(m, e+i, t, f+i, u, base.B2i32(l2 != j))
	a = m.M
	b = m.StepsLeft
	if c == j {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	if d == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return v
d:
	m.StepsLeft = b - 1
	g = Fn5123(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = g
		c = g
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	h = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = h
	d = h
	goto g
}
func Fn1364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, n, f, o, d, g, p, h, i, j, k, q, r, s int32
	var t, u, v, w int32
	var x int64
	_ = v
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
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	t = Fn5221(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	x = *(*int64)(unsafe.Add(b, uint32(r+-16)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = x
	m.StepsLeft = a - 1
	v = Fn1257(m, c+8, l1)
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
func Fn1380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var p, g, a, c, e, h, i, j, k, f, l, n, o, q int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	g = int32(uint32(p) >> 1)
	a = 0
	c = l0 + 17
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g == a {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(c+-1))))
		h = e & 223
		i = h + -65 ^ (h + -71)
		j = 31
		if int32(uint32(i)>>(uint(j)%32))|(e^48+-10)>>(uint(j)%32) == 0 {
			break
		}
		k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
		f = k & 223
		l = f + -65 ^ (f + -71)
		n = 31
		if int32(uint32(l)>>(uint(n)%32))|(k^48+-10)>>(uint(n)%32) == 0 {
			break
		}
		o = 31
		q = f + l>>(uint(o)%32)&217 + -16 | (i>>(uint(o)%32)&9+e)<<4
		*(*uint8)(unsafe.Add(d, uint32(l1+a))) = uint8(q)
		a = a + 1
		c = c + 2
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(a))
}
func Fn1430(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, d, e, u, h, i, v, w, j, k, l int32
	var n, x, y, o, p, z, A, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	p = Fn5185(m, o, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	A = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if A&64 != 0 {
		goto f
	}
	q = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	goto e
h:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = y
	goto b
c:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 6 {
		goto i
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
i:
	i = 1
	m.StepsLeft = a - 1
	v = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
f:
	q = 6
	goto g
}
func Fn1431(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, d, e, u, h, i, v, w, j, k, l int32
	var n, x, y, o, p, z, A, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	p = Fn5184(m, o, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	A = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if A&64 != 0 {
		goto f
	}
	q = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	goto e
h:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = y
	goto b
c:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 6 {
		goto i
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = a
	return
i:
	i = 1
	m.StepsLeft = a - 1
	v = Fn3453(m, e, c+12, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
f:
	q = 6
	goto g
}
func Fn1537(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, g, n, c, s, h, t, u, v, w, d, e, i, j, o int32
	var p, q, r, k int32
	f = 0
	if l0 == f {
		k = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		k = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n < 255 {
		d = g
		e = n
		goto c
	}
b:
	m.StepsLeft = b - 1
	c = Fn5405(m, 4088)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	d = c
	e = w
c:
	i = d + 8
	j = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < j {
		goto h
	}
	o = 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i+j<<(uint(o)%32))+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(i+q<<(uint(o)%32))+12)) = p
	j = r
	goto g
a:
	m.StepsLeft = b
	return k
d:
	m.StepsLeft = b
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	goto f
h:
	k = i + e<<4
	goto a
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, t, G, H, k, l, I, u, n, v, h, i, J, w, K int32
	var L, x, o, y, p, c, N, d, O, z, e, P, Q, R, S, A int32
	var T, q, r, U, B, C, j, V, W, D, X, s, Y, E, Z, f int32
	_ = G
	F = m.G0
	g = F - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 0 {
		k = t
		goto g
	}
	m.StepsLeft = b - 1
	G = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = H
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(I|k)<<2)))
	if u == -1 {
		goto c
	}
	n = l + u
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l2 {
		p = n
		goto d
	}
	h = n
	i = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if J != k {
		goto b
	}
	if i == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if w != K {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn7207(m, i+16, l2+16, w)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		p = h
		goto d
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto c
	}
	o = l + x
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l2 {
		h = o
		i = y
		goto h
	}
	p = o
d:
	c = p
i:
	if c != 0 {
		goto j
	}
	f = -1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N != 12 {
		j = c
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 0 {
		j = d
		goto e
	}
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if P&64 == z {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn125(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = Q
l:
	if q == 0 {
		goto m
	}
	r = q
n:
	U = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if U&33554431 != 0 {
		B = r
		goto o
	}
m:
	B = 0
o:
	if B != 0 {
		goto p
	}
	C = -1
q:
	f = C
	goto a
c:
	c = 0
	goto i
e:
	m.StepsLeft = b - 1
	V = Fn5225(m, l0, l2, j)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	if V != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l3 + 16
	D = 0
	m.StepsLeft = b - 1
	Fn6840(m, D, 2, 8423458, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto f
	}
	f = D
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+180))
	A = *(*int32)(unsafe.Add(a, uint32(S+(d-e+-32)>>2)))
	if A != 0 {
		r = A
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn3233(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = T
	goto l
p:
	C = z
	goto q
r:
	s = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == s {
		f = s
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
	f = s
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, n, o, d, c, h, w, e, L, N, O, P, Q, R, S, T int32
	var f, U, x, p, V, y, q, W, z, r, X, A, s, Y, B, t int32
	var Z, C, D, aa, u, E, ab, F, G, k, ac, v, ad, ae, i, af int32
	var ag, H, ah, l, g, ai, aj, ak, I, J, al, am, an, K, ao int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	n = 8418454
	o = 16
	d = 5381
	c = j
	h = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = o + h
	if uint32(w) < 8 {
		goto k
	}
	e = 33
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	d = (((((((d*e+L)*e+N)*e+O)*e+P)*e+Q)*e+R)*e+S)*e + T
	c = c + 8
	h = h + -8
	goto j
a:
	m.StepsLeft = b
	return
l:
	if i == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if af != 6 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	l = ag
	g = 0
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	aj = Fn5415(m, ai+1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = I + 1
	if J == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, al, l+16, J)
o:
	if g == 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if am&64 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	K = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto a
k:
	f = n - h
	switch w {
	default:
		u = d
	case 1:
		goto p
	case 2:
		B = d
		t = f
		goto d
	case 3:
		goto q
	case 4:
		z = d
		r = f
		goto e
	case 5:
		goto r
	case 6:
		x = d
		p = f
		goto f
	case 7:
		goto s
	}
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = E + (ab|u)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != -1 {
		goto v
	}
	i = 0
w:
	goto l
g:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	u = C*33 + aa
	goto t
d:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	C = B*33 + Z
	D = t + 1
	goto g
h:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	B = A*33 + Y
	t = s + 1
	goto d
e:
	X = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	A = z*33 + X
	s = r + 1
	goto h
i:
	W = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	z = y*33 + W
	r = q + 1
	goto e
f:
	V = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	y = x*33 + V
	q = p + 1
	goto i
s:
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	x = d*33 + U
	p = n - h + 1
	goto f
p:
	C = d
	D = f
	goto g
q:
	A = d
	s = f
	goto h
r:
	y = d
	q = f
	goto i
v:
	k = E + G
	ac = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ac != u|-2147483648 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad != o {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn7207(m, v+16, n, o)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		i = k
		goto w
	}
b:
	F = k + 12
	goto u
m:
	m.StepsLeft = b - 1
	H = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		l = H
		g = H
		goto n
	}
c:
	m.StepsLeft = b
	return
}
func Fn1624(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, h, c, o, i, p, q, r, j, e, f, g, s, d, t int32
	var u, v, w, k int32
	_ = v
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, _consts[68]))
	if h != 0 {
		goto f
	}
	c = 11164924
g:
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o&4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a - 1
	Fn5205(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = r * 24
	f = j
	g = j + 20
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if t&64 != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = u + 1
i:
	m.StepsLeft = a - 1
	v = Fn3492(m, l1, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	k = 24
	e = e + -24
	f = f + k
	g = g + k
	goto h
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10170688
	goto c
f:
	c = h
	goto g
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, p, q, r, s, k, t, h, l, i, u, f, d, n, j, v int32
	var g, o, w, x, b int32
	e = 0
	m.StepsLeft = a - 1
	p = Fn2944(m, l0, e, e)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn2936(m, l0)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = e
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	k = Fn2936(m, l0)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k < 0 {
		b = 0
		goto a
	}
	if k&128 != 0 {
		goto c
	}
	h = 0
	l = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn2936(m, l0)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i < 0 {
		b = h
		goto a
	}
	f = i&127 | l<<7
	if 2048 < uint32(f) {
		b = h
		goto a
	}
	if i&128 != 0 {
		l = f
		goto d
	}
	d = 0
	n = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn2936(m, l0)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j < 0 {
		b = d
		goto a
	}
	g = j&127 | n<<7
	if 2048 < uint32(g) {
		b = d
		goto a
	}
	if j&128 != 0 {
		n = g
		goto e
	}
	if f == 0 {
		b = d
		goto a
	}
	if g == 0 {
		b = d
		goto a
	}
	o = 15
	if l2 != 0 {
		b = o
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(w))) = f
	x = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(x)+4)) = g
	b = o
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn1731(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, D, E, p, F, G, H, d, I, i, J, j, K, k, L int32
	var l, e, q, r, s, t, n, u, v, w, o, x, y, N, g, f int32
	var h, O, z, A, P, B int32
	C = m.G0
	c = C - 4112
	m.G0 = c
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
d:
	m.G0 = c + 4112
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	p = Fn1727(m, l0+16)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if p == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	G = Fn2968(m, p, c+15)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		goto f
	}
	B = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = B
	goto d
c:
	m.StepsLeft = a
	return
f:
	d = c + 15
	if d&3 == 0 {
		e = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if I != 0 {
		goto h
	}
	f = d - d
i:
	m.StepsLeft = a - 1
	h = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = f
	z = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	A = h + 16
	if f == z {
		goto j
	}
	base.MemoryCopy(m, A, c+15, f)
j:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(A+f))) = uint8(P)
	B = 262
	goto g
b:
	f = g - d
	goto i
a:
	q = e + -5
	r = e + -4
k:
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
		goto k
	}
	w = t
	o = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if N != 0 {
		w = y
		o = o + x
		goto l
	}
	g = y
	goto b
h:
	i = c + 16
	if i&3 == 0 {
		e = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = c + 17
	if j&3 == 0 {
		e = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	k = c + 18
	if k&3 == 0 {
		e = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if L == 0 {
		g = k
		goto b
	}
	l = c + 19
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
	goto a
}
func Fn1752(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, q, g, d, r, D, E, h, i, F, s, j int32
	var t, e, f, G, u, H, I, v, k, w, l, n, J, o, K, L int32
	var N, O, x, P, y, Q, R, S, T, p int32
	_, _ = D, S
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	B = Fn3462(m, A, 8523688, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	if q != 0 {
		goto g
	}
	g = 11249224
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		h = r
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = E
i:
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i+(F|h)<<2)))
	if s == -1 {
		goto c
	}
	j = i + s
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == d {
		l = j
		goto d
	}
	e = j
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G != h {
		goto b
	}
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != H {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn7207(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		l = e
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	k = i + v
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w != d {
		e = k
		f = w
		goto j
	}
	l = k
d:
	n = l
k:
	if n != 0 {
		goto l
	}
	o = 0
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	L = Fn2960(m, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 16
	x = 2
	m.StepsLeft = b - 1
	Fn6840(m, 0, x, 8556238, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = x
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J
	goto m
g:
	g = q
	goto h
c:
	n = 0
	goto k
n:
	y = 3
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q != 9205536 {
		p = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	S = Fn4841(m, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = y
	goto e
}
func Fn1756(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5391(m)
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
	u = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	j = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn4820(m, k, c, d, f, f)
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
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, e+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn5416(m, e)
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
func Fn1757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, c, k, e, l, n, o, p, q, r, g, s, h, t int32
	var u, v, f, w int32
	var x int64
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	x = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	o = Fn4820(m, n, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	g = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = -1
	if o != 0 {
		f = h
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t&255 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u + -1
c:
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn1764(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5391(m)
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
	u = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn4820(m, k, c, d, f, f)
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
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, e+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn5416(m, e)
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
func Fn1767(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, e, k, l, n, o, p, q, r, f, g, s, c int32
	var t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if h&83 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	i = Fn3473(m, l2, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
		m.StepsLeft = b
		return
	}
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn3499(m, l2, 8398061, 7, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if p == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5095(m, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn3498(m, l2, 8398061, 7)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = 0
	m.StepsLeft = b - 1
	Fn4818(m, f, g, s, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if i != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, _consts[48]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.I64_extend_i32_u(j+l2) <= B {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn2782(m, l1, l2)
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
	n = Fn2944(m, l, 0, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn2934(m, p, l1, f)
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
		g = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn2944(m, e, t, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w
c:
	m.StepsLeft = b - 1
	d = Fn2930(m, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	if uint32(h) < uint32(d+h) {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	z = y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(z)
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + d
	m.StepsLeft = b
	return d
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	f = *(*int32)(unsafe.Add(a, uint32(k+l2<<3+24)))
	if f != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[78])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	m.StepsLeft = b - 1
	Fn3585(m, n+16, q+16)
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
	s = *(*int32)(unsafe.Add(a, uint32(e+-4)))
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
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, o, i, j, c, p, q, r, s, k, l, t, e, n int32
	var u, v, d int32
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f == 63 {
		goto e
	}
	if f != 35 {
		d = l1
		goto a
	}
	g = l1 + 1
	m.StepsLeft = a - 1
	h = Fn1900(m, l0, g, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h != 0 {
		e = h
		n = g
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a
	return d
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(u)+64)) = n
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v)+68)) = e
	d = e
	goto a
e:
	i = l1 + 1
	j = 0
	m.StepsLeft = a - 1
	c = Fn1900(m, l0, i, l2, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		d = j
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+56)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(r)+60)) = c
	if uint32(l2) <= uint32(c) {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s == 35 {
		goto f
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
f:
	k = c + 1
	m.StepsLeft = a - 1
	l = Fn1900(m, l0, k, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		d = j
		goto a
	}
	e = l
	n = k
	goto d
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, W, e, w, f, D, X, k, E, F, l, Y, n, G, H int32
	var o, Z, p, I, J, K, q, aa, L, g, c, d, ab, s, x, ac int32
	var N, O, P, y, z, t, h, i, u, Q, ad, R, v, j, r, ae int32
	var S, T, af, ag, U, V, A int32
	B = 1
	m.StepsLeft = b - 1
	C = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if e == 0 {
		A = B
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if w == 0 {
		A = B
		goto e
	}
	f = w - e
	D = 0
	if e&3 == D {
		goto f
	}
	if f == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X != 58 {
		goto i
	}
	h = e
	i = f
b:
	u = h
	Q = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ad != 58 {
		goto k
	}
	v = u
l:
	if v == 0 {
		goto g
	}
	j = w + (v ^ -1)
	if j < 1 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn5415(m, j&2147483640+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	S = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	T = r + 16
	if j == S {
		goto m
	}
	base.MemoryCopy(m, T, v+1, j)
m:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(T+j))) = uint8(af)
	U = r
	V = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	A = V
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
g:
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	U = ag
	V = 6
	goto n
c:
	v = 0
	goto l
a:
	if g == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 58 {
		z = c
		t = d
		goto h
	}
	if uint32(d) < 4 {
		z = c
		t = d
		goto h
	}
	s = c
	x = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	N = ac ^ 976894522
	O = -2139062144
	if (16843008-N|N)&O != O {
		h = s
		i = x
		goto b
	}
	P = s + 4
	y = x + -4
	if 3 < uint32(y) {
		s = P
		x = y
		goto o
	}
	z = P
	t = y
h:
	if t == 0 {
		goto c
	}
	h = z
	i = t
	goto b
f:
	g = base.B2i32(f != D)
	c = e
	d = f
	goto a
i:
	k = f + -1
	E = 0
	F = base.B2i32(k != E)
	l = e + 1
	if l&3 == E {
		g = F
		c = l
		d = k
		goto a
	}
	if k == 0 {
		g = F
		c = l
		d = k
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 58 {
		h = l
		i = k
		goto b
	}
	n = f + -2
	G = 0
	H = base.B2i32(n != G)
	o = e + 2
	if o&3 == G {
		g = H
		c = o
		d = n
		goto a
	}
	if n == 0 {
		g = H
		c = o
		d = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == 58 {
		h = o
		i = n
		goto b
	}
	p = f + -3
	I = 0
	J = base.B2i32(p != I)
	K = 3
	q = e + K
	if q&K == I {
		g = J
		c = q
		d = p
		goto a
	}
	if p == 0 {
		g = J
		c = q
		d = p
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa == 58 {
		h = q
		i = p
		goto b
	}
	L = f + -4
	g = base.B2i32(L != 0)
	c = e + 4
	d = L
	goto a
k:
	R = Q + -1
	if R != 0 {
		u = u + 1
		Q = R
		goto j
	}
	goto c
	goto c
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, n, h, i, o, p, q, c, f, d, e, r, s, t int32
	var j int32
	_ = s
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k != 1 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	l = Fn1916(m, l0, g, g, 9206484)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
d:
	f = 11247104
	switch c {
	case 0:
		j = c
		goto e
	case 1:
		goto f
	default:
	}
	switch c + -14 {
	case 0:
		goto g
	case 1:
		d = f
		e = 8401416
		goto a
	default:
	}
	d = 11247100
	e = 8398762
a:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	s = Fn3385(m, r, e, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = -1
e:
	m.StepsLeft = a
	return j
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = h + 16
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	p = Fn1916(m, l0, i, i+o, 9206484)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
b:
	m.StepsLeft = a
	return 0
f:
	d = f
	e = 8506771
	goto a
g:
	d = f
	e = 8448969
	goto a
}
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, p, q, c, r, i, s, e, t, u, v, j, w, d int32
	var k, f, g, x, y, z, l int32
	_ = y
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n != 1 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	o = Fn1918(m, l0, h, h, 9206484)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	k = 11247104
	switch d {
	case 0:
		l = d
		goto e
	case 1:
		goto f
	default:
	}
	if d == 13 {
		f = 8398788
		g = k
		goto c
	}
	f = 8401390
	g = 11247100
c:
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	y = Fn3385(m, x, f, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = -1
e:
	m.StepsLeft = a
	return l
d:
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn5115(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = c + 16
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn1918(m, l0, i, i+s, 9206484)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	j = v + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	f = 8506803
	g = k
	goto c
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, e, d, f, g, n, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn1980(m, j)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return b
e:
	m.StepsLeft = c
	return 0
f:
	d = e
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l2 != f {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	m.StepsLeft = c
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	goto c
g:
	if uint32(l2) <= uint32(f) {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i
		goto b
	}
	goto d
	goto d
}
func Fn2012(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 65510 < uint32(l0) {
		a = 65535
		goto a
	}
	if 13261 < uint32(l0) {
		goto c
	}
	if 939 <= uint32(l0+-167) {
		goto d
	}
	b = -334
	c = 11100128
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+l0<<1+b))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if 40865 <= uint32(l0) {
		goto e
	}
	b = -39936
	c = 11112128
	goto b
d:
	if uint32(l0) <= 8207 {
		a = 65535
		goto a
	}
	b = -16416
	c = 11102016
	goto b
e:
	if uint32(l0) < 63785 {
		a = 65535
		goto a
	}
	if l0 == 65510 {
		a = 65535
		goto a
	}
	b = -127570
	c = 11153936
	goto b
}
func Fn2014(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 65511 < uint32(l0) {
		a = 65535
		goto a
	}
	if 13277 < uint32(l0) {
		goto c
	}
	if 945 <= uint32(l0+-161) {
		goto d
	}
	b = -322
	c = 10929536
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+l0<<1+b))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if 55204 <= uint32(l0) {
		goto e
	}
	b = -39936
	c = 10941584
	goto b
d:
	if uint32(l0) <= 8212 {
		a = 65535
		goto a
	}
	b = -16426
	c = 10931440
	goto b
e:
	if uint32(l0) < 63744 {
		a = 65535
		goto a
	}
	if l0 == 65511 {
		a = 65535
		goto a
	}
	b = -127488
	c = 11012064
	goto b
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, k, l, d, e, r, c, g, h, n, o, p, q, s, i, j int32
	var t, u, f int32
	a = l3
	if 127 < uint32(a) {
		goto d
	}
	k = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = l + k
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a)
	f = k
c:
	return base.I32_extend8_s(f)
d:
	if 194727 < uint32(a) {
		c = 65535
		goto a
	}
	if 65517 < uint32(a) {
		goto e
	}
	if 939 <= uint32(a+-167) {
		goto f
	}
	d = -334
	e = 10776912
b:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(e+a<<1+d))))
	c = r
a:
	g = c & 65535
	if g == 65535 {
		f = 255
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(h+2) <= uint32(l2) {
		goto g
	}
	f = 254
	goto c
e:
	if uint32(a) < 131210 {
		c = 65535
		goto a
	}
	if 172369 <= uint32(a) {
		goto h
	}
	d = -262420
	e = 10847168
	goto b
f:
	if uint32(a) < 8211 {
		c = 65535
		goto a
	}
	if !(40882 <= uint32(a)) {
		d = -16422
		e = 10778800
		goto b
	}
	if uint32(a) <= 64011 {
		c = 65535
		goto a
	}
	d = -128024
	e = 10844144
	goto b
h:
	if uint32(a) < 194708 {
		c = 65535
		goto a
	}
	if a == 194727 {
		c = 65535
		goto a
	}
	d = -389416
	e = 10929488
	goto b
g:
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h + n
	o = 65535
	p = 157
	q = base.I32_div_u_s(g&o, p)
	s = q + -127
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(s)
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + n
	j = g - q*p
	if 62 < uint32(j&o) {
		goto i
	}
	t = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
j:
	f = 2
	goto c
i:
	u = j + 98
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
	goto j
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if uint32(l) <= uint32(e) {
		goto e
	}
	h = *(*int32)(unsafe.Add(c, uint32(e)))
	if h == 2097151 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(d+b))) = h
	i = b + 4
	if 16380 <= b {
		goto f
	}
	f = i
b:
	e = e + 8
	b = f
	goto d
a:
	m.G0 = d + 16384
	m.StepsLeft = a
	return g
e:
	if b != 0 {
		goto g
	}
	g = 0
	goto a
f:
	m.StepsLeft = a - 1
	j = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, int32(uint32(i)>>2), l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if j != 0 {
		g = j
		goto a
	}
	f = 0
	goto b
c:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, b>>2, l2)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = p
	goto a
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	j := m.StepsLeft
	b := m.M
	var A, k, p, B, l, r, f, g, h, C, s, t, c, a, u, d int32
	var n, D, v, w, E, F, x, G, H, q, I, J, o, i, e, y int32
	var z int32
	_ = D
	A = m.G0
	k = A - 16
	m.G0 = k
	p = l0 + 28
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = p
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if base.I32_extend8_s(l) <= -1 {
		goto f
	}
	f = 1
c:
	g = l1
	h = B
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(f) <= uint32(h) {
		goto d
	}
	if uint32(l2) <= uint32(g) {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*uint8)(unsafe.Add(b, uint32(p+h))) = uint8(C)
	s = 1
	g = g + s
	h = h + s
	goto g
f:
	if l&224 == 192 {
		f = 2
		goto c
	}
	if l&240 == 224 {
		f = 3
		goto c
	}
	if l&248 == 240 {
		goto h
	}
	r = 0
i:
	f = r
	goto c
h:
	r = 4
	goto i
d:
	t = k + 12
	c = p + f
	a = *(*int32)(unsafe.Add(b, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	d = u & 255
	if u < 0 {
		goto j
	}
	n = 1
	D = base.B2i32(c-a < n)
	if c-a < n {
		goto k
	}
	v = a + n
l:
	if c-a < n {
		goto m
	}
	w = d
n:
	i = v
	e = w
a:
	*(*int32)(unsafe.Add(b, uint32(t))) = i
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	if e != 2097151 {
		goto e
	}
	if l4 != 0 {
		goto o
	}
	y = 0
	z = h
p:
	*(*uint8)(unsafe.Add(b, uint32(l0)+32)) = uint8(z)
	m.G0 = k + 16
	m.StepsLeft = j
	return y
j:
	if d&224 != 192 {
		goto q
	}
	if c-a < 2 {
		o = c
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = a + 2
	e = d<<6&1984 | E&127
	goto a
k:
	v = c
	goto l
m:
	w = 2097151
	goto n
b:
	i = o
	e = 2097151
	goto a
q:
	if d&240 != 224 {
		goto r
	}
	if c-a < 3 {
		o = c
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	x = 127
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	i = a + 3
	e = F&x<<6 | d<<12&61440 | G&x
	goto a
r:
	if d&248 != 240 {
		goto s
	}
	if c-a < 4 {
		o = c
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	q = 127
	I = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	i = a + 4
	e = H&q<<12 | d<<18&1835008 | I&q<<6 | J&q
	goto a
s:
	o = a + 1
	goto b
e:
	y = g
	z = 0
	goto p
o:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 65533
	goto e
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var l, a, g, d, e, h, i, n, j, o, f, p, q, r, s, k int32
	l = m.G0
	a = l - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[79]))) = a + 4096
	g = l0 + l1<<2
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[80]))) = a
	d = l0
	e = a
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(d) {
		goto d
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)))
	i = d + 4
	if 127 < uint32(h) {
		d = i
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[79])))
	if uint32(e) < uint32(n) {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn2220(m, a+4108, a+4104, a)
	c = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if j != 0 {
		f = j
		goto b
	}
	k = 2
e:
	m.G0 = a + 4112
	m.StepsLeft = b
	return k
d:
	p = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[80])))
	q = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[79])))
	m.StepsLeft = b - 1
	r = Fn2221(m, l0, g, e, p, q, a, l2, l3)
	c = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	k = r
	goto e
b:
	*(*uint8)(unsafe.Add(c, uint32(f))) = uint8(h)
	d = i
	e = f + 1
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, c, g, l, n, o, h, p, q, r, s, i, d, j, t int32
	var u, v, e int32
	_, _, _ = n, q, u
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	g = l0 + 68
	l = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	n = Fn2249(m, g, l, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = h
	if l2 == h {
		goto c
	}
	if l3 != 0 {
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	q = Fn2249(m, g, p, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	i = base.B2i32(s == 63)
	if l1 != 0 {
		d = l1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	d = c + 12
e:
	m.StepsLeft = a - 1
	j = Fn2260(m, d, l0, 0, l2+i, l3-i, 20, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != c+12 {
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn2257(m, d, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = j
	goto b
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, c, g, l, n, o, h, p, q, r, s, i, d, j, t int32
	var u, v, e int32
	_, _, _ = n, q, u
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	g = l0 + 76
	l = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	n = Fn2249(m, g, l, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = h
	if l2 == h {
		goto c
	}
	if l3 != 0 {
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	q = Fn2249(m, g, p, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	i = base.B2i32(s == 35)
	if l1 != 0 {
		d = l1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	d = c + 12
e:
	m.StepsLeft = a - 1
	j = Fn2260(m, d, l0, 0, l2+i, l3-i, 21, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != c+12 {
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn2257(m, d, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = j
	goto b
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aK, h, c, ab, d, t, aL, u, aM, aN, v, w, x, aO, y, ac int32
	var aP, s, i, ad, e, z, aQ, A, aR, aS, B, C, D, aT, ae, af int32
	var ag, aU, j, ah, k, ai, f, E, aV, F, aW, aX, G, H, I, aY int32
	var aj, ak, al, aZ, l, n, am, g, J, a0, K, a1, a2, L, N, O int32
	var a3, an, ao, ap, a4, a5, a6 int32
	var o, P, a7, aq, ar, Q, a8, as, R, at, au, p, S, a9, av, aw int64
	var T, ba, ax, U, ay, az, q, V, bb, aA, aB, W, bc, aC, X, aD int64
	var aE, r, Y, bd, aF, aG, Z, be, aH, aa, aI, aJ int64
	aK = m.G0
	h = 128
	c = aK - h
	m.G0 = c
	o = base.I64_extend_i32_u(int32(uint32(l0) >> 24))
	if o == 0 {
		goto l
	}
	ab = base.I32_wrap_i64(int64(uint64(o) >> 63))
	P = o
	d = ab
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto n
	}
	a7 = base.I64_div_s(P, int64(10))
	P = a7
	d = d + 1
	goto m
o:
	ac = c + y
	aP = 46
	*(*uint8)(unsafe.Add(b, uint32(ac))) = uint8(aP)
	s = ac + 1
	p = base.I64_extend_i32_u(int32(uint32(l0)>>16) & 255)
	i = 127 - y
	if p == 0 {
		goto p
	}
	ad = base.I32_wrap_i64(int64(uint64(p) >> 63))
	S = p
	e = ad
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S == 0 {
		goto r
	}
	a9 = base.I64_div_s(S, int64(10))
	S = a9
	e = e + 1
	goto q
a:
	goto o
b:
	if -1 < o {
		goto s
	}
	aM = 45
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aM)
s:
	aN = 0
	*(*uint8)(unsafe.Add(b, uint32(c+u))) = uint8(aN)
	if uint32(h) < uint32(d) {
		goto t
	}
	v = d
u:
	R = as
	w = ab - v
	x = c + v + -1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		y = u
		goto a
	}
	at = 10
	au = base.I64_div_u_s(R, at)
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(R-au*at))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(aO)
	R = au
	w = w + 1
	x = x + -1
	goto v
l:
	aL = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aL)
	y = 1
	goto a
n:
	aq = o >> 63
	ar = o ^ aq - aq
	if !(uint32(h) < uint32(d)) {
		as = ar
		u = d
		goto b
	}
	Q = ar
	t = h
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == t {
		as = Q
		u = h
		goto b
	}
	a8 = base.I64_div_u_s(Q, int64(10))
	Q = a8
	t = t + 1
	goto w
t:
	v = h
	goto u
c:
	ag = s + af
	aU = 46
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(aU)
	j = ag + 1
	q = base.I64_extend_i32_u(int32(uint32(l0)>>8) & 255)
	ah = c + 128
	k = ah - j
	if q == 0 {
		goto x
	}
	ai = base.I32_wrap_i64(int64(uint64(q) >> 63))
	V = q
	f = ai
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 0 {
		goto z
	}
	bb = base.I64_div_s(V, int64(10))
	V = bb
	f = f + 1
	goto y
d:
	af = ae
	goto c
e:
	if -1 < p {
		goto A
	}
	aR = 45
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aR)
A:
	aS = 0
	*(*uint8)(unsafe.Add(b, uint32(s+A))) = uint8(aS)
	if uint32(i) < uint32(e) {
		goto B
	}
	B = e
C:
	U = ax
	C = ad - B
	D = s + B + -1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		ae = A
		goto d
	}
	ay = 10
	az = base.I64_div_u_s(U, ay)
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(U-az*ay))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aT)
	U = az
	C = C + 1
	D = D + -1
	goto D
E:
	aQ = 48
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aQ)
	ae = 1
	goto d
r:
	av = p >> 63
	aw = p ^ av - av
	if uint32(i) < uint32(e) {
		goto F
	}
	ax = aw
	A = e
	goto e
p:
	if i != 0 {
		goto E
	}
	af = 0
	goto c
F:
	T = aw
	z = i
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == z {
		ax = T
		A = i
		goto e
	}
	ba = base.I64_div_u_s(T, int64(10))
	T = ba
	z = z + 1
	goto G
B:
	B = i
	goto C
f:
	al = j + ak
	aZ = 46
	*(*uint8)(unsafe.Add(b, uint32(al))) = uint8(aZ)
	l = al + 1
	r = base.I64_extend_i32_u(l0 & 255)
	n = ah - l
	if r == 0 {
		goto H
	}
	am = base.I32_wrap_i64(int64(uint64(r) >> 63))
	Y = r
	g = am
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 0 {
		goto J
	}
	bd = base.I64_div_s(Y, int64(10))
	Y = bd
	g = g + 1
	goto I
g:
	ak = aj
	goto f
h:
	if -1 < q {
		goto K
	}
	aW = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aW)
K:
	aX = 0
	*(*uint8)(unsafe.Add(b, uint32(j+F))) = uint8(aX)
	if uint32(k) < uint32(f) {
		goto L
	}
	G = f
M:
	X = aC
	H = ai - G
	I = j + G + -1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == 0 {
		aj = F
		goto g
	}
	aD = 10
	aE = base.I64_div_u_s(X, aD)
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(X-aE*aD))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(aY)
	X = aE
	H = H + 1
	I = I + -1
	goto N
O:
	aV = 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aV)
	aj = 1
	goto g
z:
	aA = q >> 63
	aB = q ^ aA - aA
	if uint32(k) < uint32(f) {
		goto P
	}
	aC = aB
	F = f
	goto h
x:
	if k != 0 {
		goto O
	}
	ak = 0
	goto f
P:
	W = aB
	E = k
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == E {
		aC = W
		F = k
		goto h
	}
	bc = base.I64_div_u_s(W, int64(10))
	W = bc
	E = E + 1
	goto Q
L:
	G = k
	goto M
i:
	ap = l + ao
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(ap))) = uint8(a4)
	m.StepsLeft = a - 1
	a5 = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, c, ap-c, l2)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto R
	}
	m.G0 = c + 128
	m.StepsLeft = a
	return a5
j:
	ao = an
	goto i
k:
	if -1 < r {
		goto S
	}
	a1 = 45
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a1)
S:
	a2 = 0
	*(*uint8)(unsafe.Add(b, uint32(l+K))) = uint8(a2)
	if uint32(n) < uint32(g) {
		goto T
	}
	L = g
U:
	aa = aH
	N = am - L
	O = l + L + -1
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N == 0 {
		an = K
		goto j
	}
	aI = 10
	aJ = base.I64_div_u_s(aa, aI)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(aa-aJ*aI))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(a3)
	aa = aJ
	N = N + 1
	O = O + -1
	goto V
W:
	a0 = 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a0)
	an = 1
	goto j
J:
	aF = r >> 63
	aG = r ^ aF - aF
	if uint32(n) < uint32(g) {
		goto X
	}
	aH = aG
	K = g
	goto k
H:
	if n != 0 {
		goto W
	}
	ao = 0
	goto i
X:
	Z = aG
	J = n
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == J {
		aH = Z
		K = n
		goto k
	}
	be = base.I64_div_u_s(Z, int64(10))
	Z = be
	J = J + 1
	goto Y
T:
	L = n
	goto U
R:
	m.StepsLeft = a
	return 0
}
func Fn2303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, l, n, e, o, p, f, q, r, s, t, u int32
	var v, g, w, x, h, y, z, A, B int32
	_ = A
	m.StepsLeft = a - 1
	c = Fn1994(m, l0, 88)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = l0
	m.StepsLeft = a - 1
	j = Fn2281(m, l1, c, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	d = 32
	m.StepsLeft = a - 1
	l = Fn2278(m, l1+d, c+d, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 40
	m.StepsLeft = a - 1
	o = Fn2278(m, l1+e, c+e, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = 12
	m.StepsLeft = a - 1
	q = Fn2274(m, l1+f, c+f, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+48)))
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+50)))
	*(*uint8)(unsafe.Add(b, uint32(c)+50)) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn2279(m, l1, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	g = 68
	m.StepsLeft = a - 1
	w = Fn2278(m, l1+g, c+g, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	h = 76
	m.StepsLeft = a - 1
	y = Fn2278(m, l1+h, c+h, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	A = Fn2261(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2318(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, f, g, k, l, h, n, o, p, q, r, s int32
	var t int64
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn2310(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if d != 0 {
		goto c
	}
	e = 8581403
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if d != 0 {
		goto e
	}
	f = 8581403
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if d != 0 {
		goto g
	}
	g = 8581403
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	k = 0
	l = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	h = Fn3405(m, l, k, 8426580, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn3556(m, o, h, 8416593, 6, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	t = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 8563933
	goto d
e:
	f = d
	goto f
g:
	g = 8563825
	goto h
i:
	m.StepsLeft = a - 1
	Fn5095(m, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, f, d, l, g, h, n, o, p, q, e, r, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k != 0 {
		goto c
	}
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j
	m.StepsLeft = c
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto e
	}
	i = 262
f:
	j = i
	goto d
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[2])))
	e = q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	e = o
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto g
	}
	m.StepsLeft = c - 1
	d = Fn5415(m, b&-8+24)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if b == g {
		goto i
	}
	base.MemoryCopy(m, h, f, b)
i:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(n)
	e = d
	goto a
h:
	m.StepsLeft = c
	return 0
e:
	i = 6
	goto f
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, f, d, l, g, h, n, o, p, q, e, r, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k|b == 0 {
		j = 1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(b) < 2 {
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn5415(m, b&-8+24)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if b == g {
		goto e
	}
	base.MemoryCopy(m, h, f, b)
e:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(n)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto f
	}
	i = 262
g:
	j = i
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j
	m.StepsLeft = c
	return 0
c:
	if b != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	e = o
	goto a
d:
	m.StepsLeft = c
	return 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[2])))
	e = q
	goto a
f:
	i = 6
	goto g
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, e, k, d, l, n, o, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn5095(m, 11247760)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	m.StepsLeft = b - 1
	h = Fn2420(m, l0, l1, l2, l3, l5, 20, 1, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[83])) = e
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[84])) = k
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	if e&65280 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
c:
	m.StepsLeft = b - 1
	n = Fn4839(m, 8443680, 20, c, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
}
func Fn2425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var h, b, c, d, g, f, i int32
	h = *(*int32)(unsafe.Add(e, uint32(l1)))
	b = h + l0 + -1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if uint32(b) < uint32(l0) {
		goto e
	}
	switch c + -9 {
	case 0:
		goto a
	case 1, 4:
		goto f
	case 2, 3:
		goto g
	default:
	}
	if c == 32 {
		goto a
	}
g:
	f = b + 1
b:
	i = 0
	*(*uint8)(unsafe.Add(e, uint32(f))) = uint8(i)
	*(*int32)(unsafe.Add(e, uint32(l1))) = f - l0
	m.StepsLeft = a
	return base.B2i32(c == 32) | base.B2i32(c == 9)
a:
	d = b + -1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l0) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(d))))
	if g == 32 {
		goto i
	}
	if g != 9 {
		goto c
	}
i:
	d = d + -1
	goto h
e:
	if c == 9 {
		goto a
	}
	if c == 32 {
		goto a
	}
	f = b + 1
	goto b
f:
	b = b + -1
	goto d
c:
	f = d + 1
	goto b
}
func Fn2431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, g, h, o, i, p, j, k, f, q, r, e, s, t int32
	var u, v, l int32
	_, _ = s, u
	n = m.G0
	c = n - 528
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != 0 {
		goto c
	}
	l = 0
d:
	m.G0 = c + 528
	m.StepsLeft = a
	return l
c:
	g = 0
	h = l1 + 58
	m.StepsLeft = a - 1
	o = Fn7216(m, h, 8558104)
	b = m.M
	a = m.StepsLeft
	i = h + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p != 0 {
		goto e
	}
	j = g
f:
	if j == 0 {
		e = g
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	f = Fn2429(m, d, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 226 {
		e = k
		goto b
	}
	if f == 250 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 16
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8427021, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = -1
b:
	m.StepsLeft = a - 1
	s = Fn2934(m, d, 8581221, 6)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = 0
	l = e
	goto d
e:
	j = i
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn2442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, d, g, k, h, l int32
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	f = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
c:
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
g:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _ = f, h, l, q
	e = m.G0
	c = e - 48
	m.G0 = c
	if l4 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = l2 + 1
	d = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	f = Fn7168(m, d, 8570292, c+32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	switch l3 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn7176(m, 8572663, 11, 1, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0+l1<<2)))
	p = int32(*(*int8)(unsafe.Add(b, uint32(o+l2))))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = p
	m.StepsLeft = a - 1
	q = Fn7168(m, d, 8573221, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0+l1<<2)))
	k = int32(*(*int8)(unsafe.Add(b, uint32(j+l2))))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	l = Fn7168(m, d, 8573248, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2525(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, d, i, u, j, v, e, f, w, k, l, x, y, n, o, p int32
	var q, z, r, s, A, c, g, h, B, C int32
	t = m.G0
	d = t - 16
	m.G0 = d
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
	e = 0
	n = e
	o = i
	p = e
	q = e
e:
	m.StepsLeft = a - 1
	Fn3421(m, o, p, 0, n, q)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	A = *(*int32)(unsafe.Add(b, uint32(s)+12))
	c = -1
	g = s + 16
	h = A
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	C = *(*int32)(unsafe.Add(b, uint32((B^c)&255<<2)+uint32(_consts[89])))
	c = C ^ int32(uint32(c)>>8)
	g = g + 1
	h = h + -1
	goto g
d:
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 6 {
		goto h
	}
	r = f
	goto b
a:
	m.StepsLeft = a
	return
h:
	k = d + 12
	l = 1
	m.StepsLeft = a - 1
	x = Fn3453(m, f, k, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		r = k
		goto b
	}
	n = 4
	o = 9
	p = l
	q = f
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c ^ -1
	goto f
	goto c
}
func Fn2593(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, g, q, d, h, i, r, j, k, l, n, s, c, t, u int32
	var e, v, o, w int32
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == f {
		goto b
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
	j = d
	k = d
	l = f
	n = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, l, k, 0, j, n)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	c = Fn2594(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8397493, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = l0 + 48
	i = 9
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == i {
		goto d
	}
	j = 14
	k = 1
	l = i
	n = h
	goto c
a:
	m.StepsLeft = a
	return
e:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	if o&65280 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = w + 1
f:
	m.StepsLeft = a
	return
}
func Fn2597(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, i, o, c, j, d, p, k, q, e, f, g, h, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n == 2 {
		goto c
	}
	i = 2
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	e = c
	f = c
	g = 1
	h = c
b:
	m.StepsLeft = a - 1
	Fn3421(m, g, f, 0, e, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn2594(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8397493, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	j = l0 + 48
	d = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == d {
		goto f
	}
	e = 14
	f = 1
	g = d
	h = j
	goto b
a:
	m.StepsLeft = a
	return
f:
	k = l0 + 64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto d
	}
	e = 6
	f = 2
	g = d
	h = k
	goto b
e:
	m.StepsLeft = a - 1
	v = Fn2596(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
g:
	m.StepsLeft = a
	return
}
func Fn2598(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, i, o, c, j, d, p, k, q, e, f, g, h, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n == 2 {
		goto c
	}
	i = 2
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	e = c
	f = c
	g = 1
	h = c
b:
	m.StepsLeft = a - 1
	Fn3421(m, g, f, 0, e, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn2594(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8397493, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	j = l0 + 48
	d = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == d {
		goto f
	}
	e = 14
	f = 1
	g = d
	h = j
	goto b
a:
	m.StepsLeft = a
	return
f:
	k = l0 + 64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto d
	}
	e = 6
	f = 2
	g = d
	h = k
	goto b
e:
	m.StepsLeft = a - 1
	v = Fn2599(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
g:
	m.StepsLeft = a
	return
}
func Fn2604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, f, q, d, g, r, h, i, j, k, s, t, l, n, u int32
	var c, v, w, x, o, y int32
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == e {
		goto b
	}
	f = 1
	m.StepsLeft = b - 1
	Fn3420(m, f, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	h = d
	i = d
	j = e
	k = d
c:
	m.StepsLeft = b - 1
	Fn3421(m, j, i, 0, h, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	if l != 0 {
		c = l
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = n
	c = n
e:
	m.StepsLeft = b - 1
	v = Fn2596(m, c, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
f:
	m.StepsLeft = b
	return
b:
	g = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 7 {
		goto d
	}
	h = 6
	i = 1
	j = 9
	k = g
	goto c
a:
	m.StepsLeft = b
	return
}
func Fn2609(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, g, p, c, d, h, q, i, j, k, l, r, s, t, e int32
	var u, v, w, n, x, y, z, A, B int32
	_ = A
	f = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o == f {
		goto c
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	i = c
	j = c
	k = f
	l = c
d:
	m.StepsLeft = a - 1
	Fn3421(m, k, j, 0, i, l)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	e = Fn4847(m, s, 8441137, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn726(m, e, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto f
	}
	n = 0
	m.StepsLeft = a - 1
	Fn6840(m, n, 2, 8470921, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	d = l0 + 48
	h = 9
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == h {
		goto e
	}
	i = 14
	j = 1
	k = h
	l = d
	goto d
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn4843(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn727(m, e, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
}
func Fn2618(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, l, c, n, d, o, p, q, g, r, s, t, u, v, h int32
	var w, x, e, y, i, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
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
c:
	d = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch o + -6 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn5117(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	h = 0
	m.StepsLeft = a - 1
	w = Fn2961(m, v+16, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
f:
	if e != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, _consts[92]))
	q = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	g = Fn4849(m, d, 8462775, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+32))
	e = s
	goto f
g:
	y = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if y != 0 {
		goto i
	}
	i = 3
j:
	j = i
	goto h
i:
	i = 2
	goto j
}
func Fn2619(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, f, s, c, g, t, d, u, v, w, x, y, h, i, j int32
	var k, l, n, o, p, z, A, B, C, q int32
	e = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	B = Fn2933(m, A, 6, 0, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	q = 3
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t != 9 {
		goto g
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	v = *(*int32)(unsafe.Add(b, _consts[92]))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	x = *(*int32)(unsafe.Add(b, _consts[93]))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[14]))
	if i != 0 {
		goto h
	}
	j = 9
i:
	if i != 0 {
		goto j
	}
	k = 14
k:
	l = h
	n = k
	o = j
	p = g
	goto d
a:
	m.StepsLeft = a
	return
h:
	j = h
	goto i
j:
	k = 0
	goto k
e:
	q = 2
	goto f
}
func Fn2645(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, h, v, i, w, j, g, x, k, l, y, z, n, o, p int32
	var q, A, B, e, C, f, D, c, r, s, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	h = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == h {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	n = j
	o = h
	p = j
e:
	q = 0
	m.StepsLeft = a - 1
	Fn3421(m, o, n, q, q, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	if -1 < e {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = B
	goto c
d:
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != 4 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = k
	e = k
	goto c
a:
	m.StepsLeft = a
	return
h:
	l = 1
	m.StepsLeft = a - 1
	y = Fn3446(m, g, d+12, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	n = l
	o = 9
	p = g
	goto e
f:
	f = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	r = 1000000
	s = base.I32_div_u_s(e, r)
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(s)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = (e - s*r) * 1000
	m.StepsLeft = a - 1
	t = Fn6933(m, 10413952, f, c, f)
	b = m.M
	a = m.StepsLeft
	if t == f {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[94])) = t
i:
	m.G0 = c + 16
	goto b
	goto b
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, f, e, k, l, n, o, p, g, q, r, d int32
	_ = o
	c = -1
	switch l0 + c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	m.StepsLeft = a - 1
	Fn6836(m, l1, 5)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
b:
	m.StepsLeft = a
	return d
g:
	g = *(*int32)(unsafe.Add(b, _consts[95]))
	if g == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l1, -1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
f:
	f = 0
	m.StepsLeft = a - 1
	e = Fn2969(m, l3, 8518471, 8, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn2934(m, e, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn2924(m, e, 3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l == l2 {
		goto c
	}
	d = c
	goto b
e:
	m.StepsLeft = a - 1
	Fn5355(m, 8473912, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	h = Fn2490(m, l3, 8491296, l1, l4, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = c
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn2721(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, j, k, f, g, A, B, l, n, o, p int32
	var c, h, C, d, D, E, F, G, q, i, H, r, s, t, e, I int32
	var J, K, L, N, O int32
	_ = N
	u = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[97]))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if w == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[97])) = x
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	t = y
h:
	*(*int32)(unsafe.Add(a, _consts[99])) = t
i:
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	if e == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
a:
	m.StepsLeft = b - 1
	K = Fn1033(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K != 0 {
		goto c
	}
	N = 32
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = O | 2
c:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	if base.B2i32(z != 0) == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	if j != 0 {
		l = j
		goto d
	}
	k = 11252760
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f != 0 {
		goto l
	}
	n = 0
m:
	*(*int32)(unsafe.Add(a, _consts[97])) = n
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	if o != -1 {
		r = o
		goto e
	}
	p = 11252760
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != 0 {
		goto o
	}
	s = 0
p:
	t = s
	goto h
d:
	n = l
	goto m
q:
	B = *(*int32)(unsafe.Add(a, uint32(g)+100))
	l = B
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto r
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto q
	}
r:
	k = f + 32
	goto k
e:
	s = r
	goto p
s:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+64))
	i = D
f:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = H
	goto e
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto u
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto s
	}
u:
	p = c + 32
	goto n
t:
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	if E == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 149 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if G != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	if q != 0 {
		i = q
		goto f
	}
b:
	i = d
	goto f
j:
	m.StepsLeft = b
	return
}
func Fn2731(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, g, e, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, f int32
	var d int64
	_, _, _, _ = j, o, s, u
	h = m.G0
	b = h - 48
	m.G0 = b
	g = -1
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	if e == 0 {
		f = g
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if i&32 == 0 {
		f = g
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	m.StepsLeft = c - 1
	j = Fn2729(m, e, b+12)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == 0 {
		goto c
	}
	o = 11248408
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = p + -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	s = Fn2725(m, q, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	u = Fn92(m, 11248408, 11248424)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.StepsLeft = c - 1
	Fn2730(m, b+12)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
}
func Fn2756(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn3462(m, j, 8463617, a)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if -1 < e {
		g = e
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	g = f
c:
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	p = Fn2747(m, n, g, o)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		h = 3
		goto d
	}
	m.StepsLeft = c - 1
	Fn6840(m, 8463276, 8, 8443456, 0)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn2762(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, d, p, q, r int32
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
	h = *(*int32)(unsafe.Add(b, _consts[104]))
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	i = Fn2740(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 8, 8480522, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	m.StepsLeft = a - 1
	l = Fn2738(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = 16
	d = *(*int32)(unsafe.Add(b, _consts[104]))
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(b, uint32(c))) = p + o
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 8, 8561608, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2768(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn3462(m, g, 8515538, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[104]))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if l != 1 {
		goto d
	}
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
	m.StepsLeft = a - 1
	Fn100(m, 11248408, 1, 1394, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	q = Fn2770(m, d, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
b:
	m.StepsLeft = a - 1
	Fn3480(m, l1, 8487576, 4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8484153, 4, i&15)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8421456, 5, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8465042, 5, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8476443, 10, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8476420, 11, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8504527, 11, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return l1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, J, c, aF, K, L, x, h, y, l, N, O, P, Q, r int32
	var s, R, S, aG, T, U, z, n, d, A, B, V, aH, W, X, Y int32
	var C, Z, aa, ab, ac, ad, ae, af, aI, ag, ah, aJ, ai, aj, ak, D int32
	var al, am, an, ao, ap, aq, aK, aL, aM, aN, o, e, aO, t, aP, u int32
	var aQ, ar, v, aR, E, i, as, at, au, av, F, aw, ax, ay, G, az int32
	var aA, aS, p, aB, aC, f, g, aT, aD, w, aU, aV, aE, H, aW, aX int32
	var I, aY, aZ, a0, a1, q int32
	_, _, _, _ = aW, aX, aY, aZ
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == j {
		q = j
		goto e
	}
	J = *(*int32)(unsafe.Add(b, _consts[106]))
	if J != 0 {
		goto h
	}
	c = 8551439
i:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aF == 0 {
		q = j
		goto e
	}
	K = 8556009
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if L != 0 {
		goto j
	}
	R = K
	S = 0
k:
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if S-aG != 0 {
		q = j
		goto e
	}
	T = 8549984
	U = int32(*(*int8)(unsafe.Add(b, _consts[107])))
	z = U & 255
	if z != 0 {
		goto l
	}
	e = k
a:
	if e != 0 {
		q = j
		goto e
	}
	if c&3 == 0 {
		i = c
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aO != 0 {
		goto m
	}
	aB = c - c
n:
	aC = l1 + aB
	f = aC + 10
	m.StepsLeft = a - 1
	g = Fn5415(m, f)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto g
	}
	aD = aC + 9
	if uint32(l1) < uint32(f) {
		goto o
	}
	w = aD
p:
	if w == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, g, aU, w)
q:
	aV = 0
	*(*uint8)(unsafe.Add(b, uint32(g+w))) = uint8(aV)
	aE = 8549972
	m.StepsLeft = a - 1
	H = Fn7226(m, g, f)
	b = m.M
	a = m.StepsLeft
	if f != H {
		goto r
	}
	m.StepsLeft = a - 1
	aW = Fn7221(m, aE)
	b = m.M
	a = m.StepsLeft
s:
	m.StepsLeft = a - 1
	I = Fn7226(m, g, f)
	b = m.M
	a = m.StepsLeft
	if f != I {
		goto t
	}
	m.StepsLeft = a - 1
	aY = Fn7221(m, c)
	b = m.M
	a = m.StepsLeft
u:
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, a0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	q = aD
e:
	m.StepsLeft = a
	return q
h:
	c = J
	goto i
j:
	x = k + 1
	h = K
	y = 4
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if l&255 != N {
		r = h
		s = l
		goto f
	}
	if N == 0 {
		r = h
		s = l
		goto f
	}
	if y == 0 {
		r = h
		s = l
		goto f
	}
	O = 1
	P = h + O
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if Q != 0 {
		x = x + O
		h = P
		y = y + -1
		l = Q
		goto v
	}
	r = P
	s = 0
f:
	R = r
	S = s & 255
	goto k
l:
	n = 0
	m.StepsLeft = a - 1
	d = Fn7211(m, k, U)
	b = m.M
	a = m.StepsLeft
	if d == n {
		o = n
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, _consts[108])))
	if A != 0 {
		goto w
	}
	e = d
	goto a
c:
	e = o
	goto a
w:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if B == 0 {
		o = n
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, _consts[109])))
	if V != 0 {
		goto x
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	W = 8
	X = aH<<(uint(W)%32) | B
	Y = z<<(uint(W)%32) | A
	if X != Y {
		goto y
	}
	e = d
	goto a
x:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if af == 0 {
		o = n
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[110])))
	if aI != 0 {
		goto z
	}
	ag = 8
	ah = 16
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	ai = 24
	aj = af<<(uint(ag)%32) | B<<(uint(ah)%32) | aJ<<(uint(ai)%32)
	ak = A<<(uint(ah)%32) | z<<(uint(ai)%32) | V<<(uint(ag)%32)
	if aj != ak {
		goto A
	}
	e = d
	goto a
y:
	C = d
	Z = X
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = C + 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(C+2))))
	ac = ab & 255
	if ac == 0 {
		goto C
	}
	ad = Z<<8&65280 | ac
	if ad != Y {
		C = aa
		Z = ad
		goto B
	}
C:
	if ab&255 != 0 {
		goto D
	}
	ae = 0
E:
	e = ae
	goto a
D:
	ae = aa
	goto E
z:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if aK == 0 {
		o = n
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(b, _consts[111])))
	if aL != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	aM = Fn7231(m, d, T)
	b = m.M
	a = m.StepsLeft
	e = aM
	goto a
A:
	D = d
	al = aj
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = D + 1
	an = int32(*(*uint8)(unsafe.Add(b, uint32(D+3))))
	ao = an & 255
	if ao == 0 {
		goto H
	}
	ap = (al | ao) << 8
	if ap != ak {
		D = am
		al = ap
		goto G
	}
H:
	if an&255 != 0 {
		goto I
	}
	aq = 0
J:
	e = aq
	goto a
I:
	aq = am
	goto J
F:
	m.StepsLeft = a - 1
	aN = Fn7232(m, d, T)
	b = m.M
	a = m.StepsLeft
	o = aN
	goto c
d:
	aB = p - c
	goto n
b:
	as = i + -5
	at = i + -4
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = 4
	av = as + au
	F = at + au
	aw = *(*int32)(unsafe.Add(b, uint32(F)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = F
		goto K
	}
	ay = av
	G = F
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 1
	aA = ay + az
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aS != 0 {
		ay = aA
		G = G + az
		goto L
	}
	p = aA
	goto d
m:
	t = c + 1
	if t&3 == 0 {
		i = t
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aP == 0 {
		p = t
		goto d
	}
	u = c + 2
	if u&3 == 0 {
		i = u
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aQ == 0 {
		p = u
		goto d
	}
	ar = 3
	v = c + ar
	if v&ar == 0 {
		i = v
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aR == 0 {
		p = v
		goto d
	}
	E = c + 4
	if E&3 != 0 {
		p = E
		goto d
	}
	i = E
	goto b
g:
	m.StepsLeft = a
	return 0
o:
	w = l1
	goto p
r:
	m.StepsLeft = a - 1
	aX = Fn7220(m, g+H, aE, f-H)
	b = m.M
	a = m.StepsLeft
	goto s
t:
	m.StepsLeft = a - 1
	aZ = Fn7220(m, g+I, c, f-I)
	b = m.M
	a = m.StepsLeft
	goto u
}
func Fn2807(m *base.Module) float64 {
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
	g = *(*float64)(unsafe.Add(a, _consts[112]))
	if base.F64_ne(g, float64(0)) != 0 {
		e = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	if f == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, 11249040)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, _consts[112]))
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
	if b == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	r = Fn6949(m, 0, 1000, d+8)
	a = m.M
	c = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(s)
d:
	m.G0 = d + 16
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	h = base.F64_add(base.F64_div(base.F64_convert_i64_s(u), float64(1e+06)), base.F64_convert_i64_s(v))
	*(*float64)(unsafe.Add(a, _consts[112])) = h
	e = h
	goto a
c:
	m.StepsLeft = c
	return float64(0)
}
func Fn2826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, e, n, o, d, p, h, i, q, r, s, t, j, k int32
	var u, f int32
	g = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b - 1
	e = Fn2823(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == -1 {
		f = g
		goto b
	}
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
c:
	m.StepsLeft = b - 1
	d = Fn2827(m, e, 8515804, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 11157616
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	r = Fn5426(m, i+16, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = r
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 8
	f = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn7026(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn6950(m, e)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto e
	}
f:
	k = 0
	m.StepsLeft = b - 1
	Fn6840(m, k, 2, 8462454, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[94])) = j
	goto f
}
func Fn2872(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, r, c, g, s, d, t, u, v, w, x, h, i, j int32
	var k, l, n, o, p, y, z, A, B int32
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
	A = Fn2932(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	u = *(*int32)(unsafe.Add(b, _consts[92]))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	w = *(*int32)(unsafe.Add(b, _consts[93]))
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
f:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[14]))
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
	l = h
	n = k
	o = j
	p = g
	goto d
a:
	m.StepsLeft = a
	return
g:
	j = h
	goto h
i:
	k = 0
	goto j
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, r, c, g, s, d, t, u, v, w, x, h, i, j int32
	var k, l, n, o, p, y, z, A, B int32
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
	A = Fn2925(m, z, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	u = *(*int32)(unsafe.Add(b, _consts[92]))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	w = *(*int32)(unsafe.Add(b, _consts[93]))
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
f:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[14]))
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
	l = h
	n = k
	o = j
	p = g
	goto d
a:
	m.StepsLeft = a
	return
g:
	j = h
	goto h
i:
	k = 0
	goto j
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2878(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, f, s, c, g, t, d, u, v, w, x, y, h, i, j int32
	var k, l, n, o, p, z, A, q, B, C int32
	e = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	q = 0
	m.StepsLeft = a - 1
	B = Fn2944(m, A, q, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	v = *(*int32)(unsafe.Add(b, _consts[92]))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	x = *(*int32)(unsafe.Add(b, _consts[93]))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[14]))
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
	l = h
	n = k
	o = j
	p = g
	goto d
a:
	m.StepsLeft = a
	return
g:
	j = h
	goto h
i:
	k = 0
	goto j
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2879(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, f, s, c, g, t, d, u, v, w, x, y, h, i, j int32
	var k, l, n, o, p, z, A, q int32
	e = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == e {
		goto c
	}
	f = 1
	m.StepsLeft = b - 1
	Fn3420(m, f, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	l = c
	n = c
	o = e
	p = c
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, l, 0, n, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if q != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	h = 1
	i = *(*int32)(unsafe.Add(a, _consts[14]))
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
	l = h
	n = k
	o = j
	p = g
	goto d
a:
	m.StepsLeft = b
	return
g:
	j = h
	goto h
i:
	k = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b
	return
}
func Fn2885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, f, r, c, g, s, d, t, u, v, w, x, h, i, j int32
	var k, l, n, o, p, y, z, A, B int32
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == e {
		goto c
	}
	f = 1
	m.StepsLeft = b - 1
	Fn3420(m, f, f)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	Fn3421(m, o, l, 0, n, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	A = Fn2947(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	m.StepsLeft = b
	return
c:
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 9 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	h = 1
	i = *(*int32)(unsafe.Add(a, _consts[14]))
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
	m.StepsLeft = b
	return
f:
	j = h
	goto g
h:
	k = 0
	goto i
}
func Fn2938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bw, az, bx, by, c, d, aa, aA, bz, A, aB, aC, B, bA, C, aD int32
	var aE, D, bB, E, aF, aG, aH, F, bC, aI, n, e, f, bD, ab, an int32
	var bE, aJ, aK, aL, ao, ap, ac, r, s, ad, aM, bF, aN, G, aO, bG int32
	var H, aP, aQ, I, bH, J, aR, aS, K, bI, L, aT, aU, aV, N, bJ int32
	var aW, o, g, h, bK, ae, aq, bL, aX, aY, aZ, ar, as, af, t, u int32
	var ag, a0, bM, a1, v, a2, bN, O, a3, a4, P, bO, Q, a5, a6, R int32
	var bP, S, a7, a8, a9, T, bQ, ba, p, i, j, bR, ah, at, bS, bb int32
	var bc, bd, au, av, ai, w, x, aj, be, bT, bf, bg, bh, bU, U, bi int32
	var bj, V, bV, W, bk, bl, X, bW, Y, bm, bn, bo, Z, bX, bp, q int32
	var k, l, bY, ak, aw, bZ, bq, br, bs, ax, ay, al, y, z, am, bt int32
	var b0, bu, bv int32
	if l1 != 0 {
		goto w
	}
	bw = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	az = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	bx = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	c = bw - az
	d = bx + az
x:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if aa&4 == 0 {
		goto y
	}
	aA = 0
	if d&3 == aA {
		goto m
	}
	if c == 0 {
		goto m
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bz != 13 {
		goto z
	}
	r = d
	s = c
e:
	ad = r
	aM = s
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bF != 13 {
		goto B
	}
	G = ad
C:
	aO = 0
	if d&3 == aO {
		goto n
	}
	if c == 0 {
		goto n
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bG != 10 {
		goto D
	}
	t = d
	u = c
f:
	ag = t
	a0 = u
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bM != 10 {
		goto F
	}
	v = ag
G:
	if G == 0 {
		goto o
	}
	if v == G+1 {
		goto o
	}
	if v == 0 {
		goto H
	}
	if uint32(v) < uint32(G) {
		goto p
	}
H:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = aa&-13 | 8
	m.StepsLeft = a
	return G
w:
	by = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = by
	d = l1 + 16
	goto x
y:
	if aa&8 == 0 {
		goto I
	}
	a2 = 0
	if d&3 == a2 {
		goto q
	}
	if c == 0 {
		goto q
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bN != 13 {
		goto J
	}
	w = d
	x = c
g:
	aj = w
	be = x
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bT != 13 {
		goto L
	}
	bg = aj
M:
	m.StepsLeft = a
	return bg
j:
	G = 0
	goto C
a:
	if n == 0 {
		goto j
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bD == 13 {
		ap = e
		ac = f
		goto r
	}
	if uint32(f) < 4 {
		ap = e
		ac = f
		goto r
	}
	ab = e
	an = f
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = *(*int32)(unsafe.Add(b, uint32(ab)))
	aJ = bE ^ 218959117
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		r = ab
		s = an
		goto e
	}
	aL = ab + 4
	ao = an + -4
	if 3 < uint32(ao) {
		ab = aL
		an = ao
		goto N
	}
	ap = aL
	ac = ao
r:
	if ac == 0 {
		goto j
	}
	r = ap
	s = ac
	goto e
m:
	n = base.B2i32(c != aA)
	e = d
	f = c
	goto a
z:
	A = c + -1
	aB = 0
	aC = base.B2i32(A != aB)
	B = d + 1
	if B&3 == aB {
		n = aC
		e = B
		f = A
		goto a
	}
	if A == 0 {
		n = aC
		e = B
		f = A
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bA == 13 {
		r = B
		s = A
		goto e
	}
	C = c + -2
	aD = 0
	aE = base.B2i32(C != aD)
	D = d + 2
	if D&3 == aD {
		n = aE
		e = D
		f = C
		goto a
	}
	if C == 0 {
		n = aE
		e = D
		f = C
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bB == 13 {
		r = D
		s = C
		goto e
	}
	E = c + -3
	aF = 0
	aG = base.B2i32(E != aF)
	aH = 3
	F = d + aH
	if F&aH == aF {
		n = aG
		e = F
		f = E
		goto a
	}
	if E == 0 {
		n = aG
		e = F
		f = E
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bC == 13 {
		r = F
		s = E
		goto e
	}
	aI = c + -4
	n = base.B2i32(aI != 0)
	e = d + 4
	f = aI
	goto a
B:
	aN = aM + -1
	if aN != 0 {
		ad = ad + 1
		aM = aN
		goto A
	}
	goto j
k:
	v = 0
	goto G
b:
	if o == 0 {
		goto k
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if bK == 10 {
		as = g
		af = h
		goto s
	}
	if uint32(h) < 4 {
		as = g
		af = h
		goto s
	}
	ae = g
	aq = h
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = *(*int32)(unsafe.Add(b, uint32(ae)))
	aX = bL ^ 168430090
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		t = ae
		u = aq
		goto f
	}
	aZ = ae + 4
	ar = aq + -4
	if 3 < uint32(ar) {
		ae = aZ
		aq = ar
		goto O
	}
	as = aZ
	af = ar
s:
	if af == 0 {
		goto k
	}
	t = as
	u = af
	goto f
n:
	o = base.B2i32(c != aO)
	g = d
	h = c
	goto b
D:
	H = c + -1
	aP = 0
	aQ = base.B2i32(H != aP)
	I = d + 1
	if I&3 == aP {
		o = aQ
		g = I
		h = H
		goto b
	}
	if H == 0 {
		o = aQ
		g = I
		h = H
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bH == 10 {
		t = I
		u = H
		goto f
	}
	J = c + -2
	aR = 0
	aS = base.B2i32(J != aR)
	K = d + 2
	if K&3 == aR {
		o = aS
		g = K
		h = J
		goto b
	}
	if J == 0 {
		o = aS
		g = K
		h = J
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bI == 10 {
		t = K
		u = J
		goto f
	}
	L = c + -3
	aT = 0
	aU = base.B2i32(L != aT)
	aV = 3
	N = d + aV
	if N&aV == aT {
		o = aU
		g = N
		h = L
		goto b
	}
	if L == 0 {
		o = aU
		g = N
		h = L
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bJ == 10 {
		t = N
		u = L
		goto f
	}
	aW = c + -4
	o = base.B2i32(aW != 0)
	g = d + 4
	h = aW
	goto b
F:
	a1 = a0 + -1
	if a1 != 0 {
		ag = ag + 1
		a0 = a1
		goto E
	}
	goto k
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = aa & -5
	m.StepsLeft = a
	return v
o:
	if v != 0 {
		goto p
	}
	m.StepsLeft = a
	return 0
I:
	bh = 0
	if d&3 == bh {
		goto t
	}
	if c == 0 {
		goto t
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bU != 10 {
		goto P
	}
	y = d
	z = c
h:
	am = y
	bt = z
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if b0 != 10 {
		goto R
	}
	bv = am
S:
	m.StepsLeft = a
	return bv
l:
	bg = 0
	goto M
c:
	if p == 0 {
		goto l
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bR == 13 {
		av = i
		ai = j
		goto u
	}
	if uint32(j) < 4 {
		av = i
		ai = j
		goto u
	}
	ah = i
	at = j
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = *(*int32)(unsafe.Add(b, uint32(ah)))
	bb = bS ^ 218959117
	bc = -2139062144
	if (16843008-bb|bb)&bc != bc {
		w = ah
		x = at
		goto g
	}
	bd = ah + 4
	au = at + -4
	if 3 < uint32(au) {
		ah = bd
		at = au
		goto T
	}
	av = bd
	ai = au
u:
	if ai == 0 {
		goto l
	}
	w = av
	x = ai
	goto g
q:
	p = base.B2i32(c != a2)
	i = d
	j = c
	goto c
J:
	O = c + -1
	a3 = 0
	a4 = base.B2i32(O != a3)
	P = d + 1
	if P&3 == a3 {
		p = a4
		i = P
		j = O
		goto c
	}
	if O == 0 {
		p = a4
		i = P
		j = O
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bO == 13 {
		w = P
		x = O
		goto g
	}
	Q = c + -2
	a5 = 0
	a6 = base.B2i32(Q != a5)
	R = d + 2
	if R&3 == a5 {
		p = a6
		i = R
		j = Q
		goto c
	}
	if Q == 0 {
		p = a6
		i = R
		j = Q
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bP == 13 {
		w = R
		x = Q
		goto g
	}
	S = c + -3
	a7 = 0
	a8 = base.B2i32(S != a7)
	a9 = 3
	T = d + a9
	if T&a9 == a7 {
		p = a8
		i = T
		j = S
		goto c
	}
	if S == 0 {
		p = a8
		i = T
		j = S
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bQ == 13 {
		w = T
		x = S
		goto g
	}
	ba = c + -4
	p = base.B2i32(ba != 0)
	i = d + 4
	j = ba
	goto c
L:
	bf = be + -1
	if bf != 0 {
		aj = aj + 1
		be = bf
		goto K
	}
	goto l
i:
	bv = 0
	goto S
d:
	if q == 0 {
		goto i
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bY == 10 {
		ay = k
		al = l
		goto v
	}
	if uint32(l) < 4 {
		ay = k
		al = l
		goto v
	}
	ak = k
	aw = l
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(ak)))
	bq = bZ ^ 168430090
	br = -2139062144
	if (16843008-bq|bq)&br != br {
		y = ak
		z = aw
		goto h
	}
	bs = ak + 4
	ax = aw + -4
	if 3 < uint32(ax) {
		ak = bs
		aw = ax
		goto U
	}
	ay = bs
	al = ax
v:
	if al == 0 {
		goto i
	}
	y = ay
	z = al
	goto h
t:
	q = base.B2i32(c != bh)
	k = d
	l = c
	goto d
P:
	U = c + -1
	bi = 0
	bj = base.B2i32(U != bi)
	V = d + 1
	if V&3 == bi {
		q = bj
		k = V
		l = U
		goto d
	}
	if U == 0 {
		q = bj
		k = V
		l = U
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bV == 10 {
		y = V
		z = U
		goto h
	}
	W = c + -2
	bk = 0
	bl = base.B2i32(W != bk)
	X = d + 2
	if X&3 == bk {
		q = bl
		k = X
		l = W
		goto d
	}
	if W == 0 {
		q = bl
		k = X
		l = W
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bW == 10 {
		y = X
		z = W
		goto h
	}
	Y = c + -3
	bm = 0
	bn = base.B2i32(Y != bm)
	bo = 3
	Z = d + bo
	if Z&bo == bm {
		q = bn
		k = Z
		l = Y
		goto d
	}
	if Y == 0 {
		q = bn
		k = Z
		l = Y
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bX == 10 {
		y = Z
		z = Y
		goto h
	}
	bp = c + -4
	q = base.B2i32(bp != 0)
	k = d + 4
	l = bp
	goto d
R:
	bu = bt + -1
	if bu != 0 {
		am = am + 1
		bt = bu
		goto Q
	}
	goto i
	goto i
}
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aw, p, ax, q, ay, O, r, az, x, f, P, Q, R, S, y int32
	var T, U, V, z, W, X, aA, k, s, Y, c, A, l, d, Z, e int32
	var aB, aC, aD, aE, aF, aG, aH, aI, g, aJ, aa, B, aK, ab, C, aL int32
	var ac, D, aM, ad, E, aN, ae, F, aO, af, ag, aP, G, ah, aQ, ai int32
	var aj, t, aR, H, aS, aT, h, n, aU, aV, aW, aX, aY, i, aZ, ak int32
	var a0, a1, a2, a3, I, a4, u, a5, v, a6, al, w, a7, J, j, am int32
	var an, ao, ap, K, aq, ar, as, L, at, au, a8, o, av, a9, ba int32
	_ = a9
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&3 == 0 {
		f = l1
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aw != 0 {
		goto p
	}
	s = l1 - l1
q:
	Y = 0
	c = 5381
	A = Y
	l = Y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + A
	Z = s + l
	if uint32(Z) < 8 {
		goto s
	}
	e = 33
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+aB)*e+aC)*e+aD)*e+aE)*e+aF)*e+aG)*e+aH)*e + aI
	A = A + 8
	l = l + -8
	goto r
g:
	m.StepsLeft = b
	return
b:
	s = k - l1
	goto q
a:
	P = f + -5
	Q = f + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 4
	S = P + R
	y = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = y
		goto t
	}
	V = S
	z = y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	X = V + W
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aA != 0 {
		V = X
		z = z + W
		goto u
	}
	k = X
	goto b
p:
	p = l1 + 1
	if p&3 == 0 {
		f = p
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax == 0 {
		k = p
		goto b
	}
	q = l1 + 2
	if q&3 == 0 {
		f = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		k = q
		goto b
	}
	O = 3
	r = l1 + O
	if r&O == 0 {
		f = r
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		k = r
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		k = x
		goto b
	}
	f = x
	goto a
v:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aU) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	aV = Fn5221(m, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aX&64 != 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + -1
h:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aZ) {
		goto w
	}
	I = i
i:
	if l2&3 == 0 {
		j = l2
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a4 != 0 {
		goto x
	}
	av = l2 - l2
y:
	m.StepsLeft = b - 1
	a9 = Fn5249(m, I, l2, av)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto e
	}
	goto g
s:
	g = l1 - l
	switch Z {
	default:
		G = c
	case 1:
		goto z
	case 2:
		ae = c
		F = g
		goto j
	case 3:
		goto A
	case 4:
		ac = c
		D = g
		goto k
	case 5:
		goto B
	case 6:
		aa = c
		B = g
		goto l
	case 7:
		goto C
	}
D:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ai = ah + (aQ|G)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != -1 {
		goto F
	}
	h = 0
G:
	goto v
m:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	G = af*33 + aP
	goto D
j:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	af = ae*33 + aO
	ag = F + 1
	goto m
n:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ae = ad*33 + aN
	F = E + 1
	goto j
k:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ad = ac*33 + aM
	E = D + 1
	goto n
o:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ac = ab*33 + aL
	D = C + 1
	goto k
l:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ab = aa*33 + aK
	C = B + 1
	goto o
C:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aa = c*33 + aJ
	B = l1 - l + 1
	goto l
z:
	af = c
	ag = g
	goto m
A:
	ad = c
	E = g
	goto n
B:
	ab = c
	C = g
	goto o
F:
	t = ah + aj
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aR != G|-2147483648 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if H == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aS != s {
		goto f
	}
	m.StepsLeft = b - 1
	aT = Fn7207(m, H+16, l1, s)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		h = t
		goto G
	}
f:
	ai = t + 12
	goto E
e:
	m.StepsLeft = b
	return
w:
	m.StepsLeft = b - 1
	ak = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a1&64 != 0 {
		I = ak
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 + -1
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	I = a3
	goto i
d:
	av = o - l2
	goto y
c:
	am = j + -5
	an = j + -4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 4
	ap = am + ao
	K = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = K
		goto H
	}
	as = ap
	L = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	au = as + at
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a8 != 0 {
		as = au
		L = L + at
		goto I
	}
	o = au
	goto d
x:
	u = l2 + 1
	if u&3 == 0 {
		j = u
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a5 == 0 {
		o = u
		goto d
	}
	v = l2 + 2
	if v&3 == 0 {
		j = v
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a6 == 0 {
		o = v
		goto d
	}
	al = 3
	w = l2 + al
	if w&al == 0 {
		j = w
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a7 == 0 {
		o = w
		goto d
	}
	J = l2 + 4
	if J&3 != 0 {
		o = J
		goto d
	}
	j = J
	goto c
}
func Fn3081(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	if h != 0 {
		c = h
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = i
	j = 0
	m.StepsLeft = b - 1
	Fn5199(m, i, j, 1471, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	c = u
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v&4 == 0 {
		goto e
	}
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
b:
	f = 0
c:
	if f == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	q = C
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	g = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn5199(m, g, p, 1472, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	G = Fn5239(m, F, l0, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I | 524288
	q = g
	goto g
e:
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
	e = l + o
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != l0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B == 0 {
		f = e
		goto c
	}
i:
	n = e + 12
	goto h
}
func Fn3141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, f, k, l, e, n, o, p, q, r int32
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = 16
	f = l1 + d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j + d
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503482, c+d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428655, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(e != 0)
a:
	m.StepsLeft = b
	return 0
}
func Fn3179(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, s, t, i, u, j, v, k, l, e, w, x, f, n int32
	var d, o, y, z, g, h, A, p, B, C, D, E, F, G int32
	_, _ = q, F
	q = 11253576
	c = int32(uint32(l0) >> 3)
	r = int32(*(*uint8)(unsafe.Add(b, _consts[115])))
	if r&4 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, _consts[116]))
	if uint32(s) <= uint32(c) {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[117]))
	i = t + c<<4
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if u != 0 {
		f = i
		goto c
	}
b:
	f = 0
c:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	d = n & -4
	o = n & 3
	if o != 2 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+20))
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	g = z
	h = y * 24
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g+8))))
	if A == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	Fn3176(m, p&-4, p&3, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	g = g + 24
	h = h + -24
	goto h
d:
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, _consts[117]))
	v = *(*int32)(unsafe.Add(b, _consts[118]))
	k = j + (v|c)<<2
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l == -1 {
		goto b
	}
	e = j + l
	w = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if w != c {
		goto l
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if x == 0 {
		f = e
		goto c
	}
l:
	k = e + 12
	goto k
e:
	m.StepsLeft = a - 1
	F = Fn5250(m, 11253576, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = a - 1
	Fn3176(m, d, o, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5411(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, d, f, n, o, g, p, q, r, e, s, t int32
	var h, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[120])) = i
	j = 11253624
	k = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+-32)))
	c = l
	d = k * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	f = c + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if o == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	p = *(*int32)(unsafe.Add(a, _consts[121]))
	if g != p {
		e = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn5088(m, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	e = r
d:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	t = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = t + 16
a:
	c = c + 24
	d = d + -24
	goto b
c:
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (u - h) >> 4
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 0
}
func Fn3189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, g, h, i, s, f, j, t int32
	var e, u int32
	var v int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn3462(m, l, 8389030, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn3190(m, p, q, 0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&65280 == 0 {
		e = d
		goto c
	}
	if g&255 != 10 {
		f = d
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if s == 0 {
		e = i
		goto c
	}
	f = i
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	e = f
c:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3227(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, g, h, d, e, o, c, i, j, p, q, r, s int32
	var t, u, v, w int32
	_ = k
	k = 741
	l = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	f = 2
	n = l | f
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(n)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(f) {
		goto b
	}
	h = g
	d = 4
	e = 1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(e) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(o+d)))
	if c&1 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 256
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if r == 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + -1
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = w
	d = d + 4
	e = e + 1
	goto c
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
}
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, e, l, f, g, n, o, p int32
	_ = k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if h&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = b - 1
	Fn5351(m, c, 8438404, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
c:
	k = 320
	d = *(*int32)(unsafe.Add(a, _consts[56]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3408(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+112)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
e:
	*(*int32)(unsafe.Add(a, _consts[56])) = d
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, _consts[56]))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = 11253092
	goto b
}
func Fn3251(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3249(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if v == 0 {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j != 0 {
		g = j
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l == 0 {
		goto h
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
h:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if B == 0 {
		goto c
	}
	h = e + 56
	o = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 != 10 {
		i = h
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	f = i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3263(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn3236(m, l0, 0)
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
	d = c + -48
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3232(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn5095(m, l0+56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+72)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+96)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+88)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if uint32(q) < 2 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn5251(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn5416(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
c:
	j = *(*int32)(unsafe.Add(b, uint32(c+-44)))
	if j&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3269(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, j, v, d, k, l, n, g, w, x, y, e, z, h int32
	var o, p, q, A, i, r, B, f, C, s int32
	var D int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn3249(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if u != 0 {
		goto d
	}
	e = c
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if z != 0 {
		goto e
	}
	s = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j != 0 {
		g = j
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l == 0 {
		goto i
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
i:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if w != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
e:
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto c
	}
	if o&255 != 10 {
		i = h
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		f = q
		goto c
	}
	i = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	f = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	s = C
	goto f
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, b, i, j, k, l, g, n, f, o, p int32
	var d int64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = e
	j = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == e {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		if g&65280 == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
		}
	}
	m.StepsLeft = c - 1
	Fn3275(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = c
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3322(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, j, v, k, w, d, e, x, l, n, y, z, o, p, q int32
	var r, A, B, s, t, f, g, h, C, i, D, E int32
	u = m.G0
	c = u - 16
	m.G0 = c
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == j {
		goto e
	}
	k = 1
	m.StepsLeft = a - 1
	Fn3420(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	o = d
	p = d
	q = j
	r = d
f:
	m.StepsLeft = a - 1
	Fn3421(m, q, o, 0, p, r)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	t = 11252760
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)))
	if f != 0 {
		goto h
	}
	i = 0
d:
	m.StepsLeft = a - 1
	D = Fn252(m, s, i, 256)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
j:
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = B
	goto c
e:
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != 6 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	s = l
	goto c
a:
	m.StepsLeft = a
	return
k:
	n = 1
	m.StepsLeft = a - 1
	y = Fn3453(m, e, c+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	o = n
	p = 4
	q = 9
	r = e
	goto f
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
h:
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C != 1 {
		i = h
		goto d
	}
	if h != 0 {
		i = h
		goto d
	}
l:
	t = f + 32
	goto g
}
func Fn3332(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, p, h, q, c, i, r, j, k, l, n, s, d, e, t, o int32
	var u, v, w, x, f, y, z int32
	g = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == g {
		goto c
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	j = c
	k = c
	l = g
	n = c
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, j, 0, k, n)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	e = Fn3116(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10170688
	m.StepsLeft = a
	return
c:
	i = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 8 {
		goto e
	}
	j = 1
	k = 18
	l = 9
	n = i
	goto d
a:
	m.StepsLeft = a
	return
f:
	o = 1
	u = *(*int32)(unsafe.Add(b, uint32(d)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if v != 0 {
		f = o
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if w != 10147600 {
		f = o
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	f = int32(uint32(x&32) >> 5)
b:
	m.StepsLeft = a - 1
	y = Fn5284(m, e, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
}
func Fn3383(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, j, k, d, l, f, n, o, p, g, q int32
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
e:
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[56]))
	if g == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
d:
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, h, E, i, F, o, j, G, k, d, p, q, r, s, l, t int32
	var u, v, n, w, x, H, f, e, g, I, y, z, J, c, A, K int32
	var B, L, C, N int32
	if l1 != 0 {
		goto e
	}
	c = 0
f:
	m.StepsLeft = a - 1
	A = Fn3386(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B&64 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)))
	C = L + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	if C != 0 {
		goto a
	}
	if B&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return A
e:
	if l1&3 == 0 {
		d = l1
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if D != 0 {
		goto h
	}
	e = l1 - l1
i:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto j
	}
	base.MemoryCopy(m, z, l1, e)
j:
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(J)
	c = g
	goto f
c:
	e = f - l1
	goto i
b:
	p = d + -5
	q = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto k
	}
	v = s
	n = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		v = x
		n = n + w
		goto l
	}
	f = x
	goto c
h:
	h = l1 + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		f = h
		goto c
	}
	i = l1 + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if F == 0 {
		f = i
		goto c
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		d = j
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == 0 {
		f = j
		goto c
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto c
	}
	d = k
	goto b
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return A
g:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	if l0 != 0 {
		goto b
	}
	d = g
c:
	m.StepsLeft = c - 1
	h = Fn3473(m, b+16, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j&64 != 0 {
		goto e
	}
	e = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+108))
	m.StepsLeft = c - 1
	Fn3555(m, d, k, n, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	if l2 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+104))
	m.StepsLeft = c - 1
	Fn3555(m, d, p, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn3379(m, t)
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
b:
	d = l0
	goto c
a:
	m.StepsLeft = c
	return 0
e:
	e = 6
	goto f
}
func Fn3400(m *base.Module, l0 int32, l1 int32) {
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
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	if h == f {
		j = f
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn5173(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto f
	}
	i = 11250216
g:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+100))
	m.StepsLeft = b - 1
	c = Fn3563(m, j, v, x, 1, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto b
	}
	if k&255 != 10 {
		g = c
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto b
	}
	g = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
b:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	goto d
a:
	m.StepsLeft = b
	return
f:
	i = 11250092
	goto g
}
func Fn3418(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, c, y, z, d, A, e, B, C, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g + -1 {
	case 0:
		goto a
	case 1, 2:
		goto b
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	default:
		f = 0
	}
i:
	m.StepsLeft = b
	return f
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	c = Fn5264(m, 11252012, x)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto j
	}
	d = 0
k:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if d == A {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+184))
	m.StepsLeft = b
	return B
g:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b
	return v
f:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+180))
	m.StepsLeft = b
	return t
e:
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+116))
	m.StepsLeft = b
	return r
d:
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+176))
	m.StepsLeft = b
	return p
c:
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+172))
	m.StepsLeft = b
	return n
b:
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+168))
	m.StepsLeft = b
	return k
a:
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+164))
	m.StepsLeft = b
	return i
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = z
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)+188))
	f = C
	goto i
}
func Fn3468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, f, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, e int32
	var w int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h&33554431 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if f&65280 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	l = Fn4814(m, c, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn3590(m, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	e = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = -1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	t = Fn4814(m, l0, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, r, h, n, c, H, i, I, j, J, s, k, K, o, d, t int32
	var u, v, w, p, x, y, z, q, A, B, L, f, g, e, N, C int32
	var D, E, l, F, O, P, Q, R, S, T int32
	_ = R
	G = *(*int32)(unsafe.Add(b, _consts[126]))
	if l2 != 0 {
		goto e
	}
	r = G
f:
	h = l0
	n = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto d
	}
	if base.B2i32(l1 == -1)|base.B2i32(n < l1) == 0 {
		goto d
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H != 0 {
		goto h
	}
	g = c - c
i:
	m.StepsLeft = a - 1
	e = Fn5415(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = g
	C = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	D = e + 16
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	l = C
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E + l
	if uint32(E+g) <= uint32(F) {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(b, uint32(D+l))) = uint8(P)
	l = l + 1
	goto j
e:
	r = l2
	goto f
d:
	m.StepsLeft = a
	return
b:
	g = f - c
	goto i
a:
	t = d + -5
	u = d + -4
l:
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
		goto l
	}
	z = w
	q = p
m:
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
		goto m
	}
	f = B
	goto b
h:
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		f = j
		goto b
	}
	s = 3
	k = c + s
	if k&s == 0 {
		d = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K == 0 {
		f = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		f = o
		goto b
	}
	d = o
	goto a
c:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	R = Fn5247(m, r, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	h = h + 28
	n = n + 1
	goto g
k:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(D+g))) = uint8(Q)
	goto n
}
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, f, i, j, k, l, n, d, o int32
	var p int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e = h + l0<<4
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f&33554431 == 0 {
		goto a
	}
	if f&l4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	m.StepsLeft = c - 1
	l = Fn4904(m, b+32)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 16
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + d
	*(*int32)(unsafe.Add(a, uint32(b))) = i + d
	m.StepsLeft = c - 1
	Fn5342(m, l3, 8505974, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, h, i, q, j, e, k, r, s, t, u, f, v int32
	var w, g, x, l, y, n, z int32
	var A int64
	o = m.G0
	c = o - 32
	m.G0 = c
	A = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	m.StepsLeft = b - 1
	d = Fn4904(m, c+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h != 10 {
		j = l2
		e = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = q
d:
	k = e & 255
	if k != 0 {
		goto e
	}
	f = 8464064
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + g
	m.StepsLeft = b - 1
	Fn5353(m, 8432271, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	if l&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	if k == 8 {
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+16))
		t = *(*int32)(unsafe.Add(a, uint32(s)+4))
		f = t + 16
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn3416(m, e&255)
	a = m.M
	b = m.StepsLeft
	f = u
	goto c
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3594(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, i, j, e, k, l, n, o, d, p, f, q, g, r int32
	h = m.G0
	a = h - 48
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn3577(m, l0, i+-16, l1, a+44, a+40, a+36, a+32, a+28)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = 16
	k = *(*int32)(unsafe.Add(b, uint32(a)+28))
	*(*int32)(unsafe.Add(b, uint32(a+e))) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+36))
	*(*int32)(unsafe.Add(b, uint32(a))) = l
	n = *(*int32)(unsafe.Add(b, uint32(a)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = n
	o = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = o
	d = *(*int32)(unsafe.Add(b, uint32(a)+32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + e
	m.StepsLeft = c - 1
	Fn5353(m, 8506374, a)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	g = q + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn7239(m, d)
	b = m.M
	c = m.StepsLeft
a:
	m.G0 = a + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn5416(m, d)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3605(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn3602(m, i, 0, c+12)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l&-256 == 2147483392 {
		goto c
	}
	e = 8192
d:
	m.StepsLeft = a - 1
	Fn5343(m, e, 8523226, c)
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
	g = o + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto e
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
	e = 16384
	goto d
e:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3606(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, e, d, f, p, g, q, h, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	m.StepsLeft = b - 1
	k = Fn3602(m, j, l0, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + e
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = o + e
	if n == 1 {
		goto c
	}
	f = 16384
d:
	m.StepsLeft = b - 1
	Fn5343(m, f, 8523190, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	h = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 8192
	goto d
e:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3614(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, p, q, r, s, t, u, v, f, d, g, h, w, i int32
	var j, x, k, l, n, y int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == e {
		f = e
		goto a
	}
	if l1 == 0 {
		f = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(p) < uint32(l1) {
		f = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 2 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if r&4 == 0 {
		goto c
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s+l1<<4+-16)))
	d = t + 16
d:
	g = 8581403
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		i = g
		j = g
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = 8550478
	j = w + 16
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto f
	}
	k = 8581403
g:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if d != 0 {
		goto h
	}
	l = 8581403
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	if d != 0 {
		goto j
	}
	n = 8581403
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x + 16
	m.StepsLeft = c - 1
	Fn5342(m, 2, 8459185, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto l
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	d = f
	goto d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(u+l1<<4+-16)))
	f = v
	goto a
f:
	k = 8563825
	goto g
h:
	l = d
	goto i
j:
	n = 8564965
	goto k
l:
	m.StepsLeft = c
	return
}
func Fn3624(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, l, n, o, e, p, q, f, r, g, s int32
	var t int64
	_ = n
	h = m.G0
	c = h - 32
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b - 1
	d = Fn4904(m, c+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	n = Fn4906(m, l, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = k + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + e
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	m.StepsLeft = b - 1
	Fn5353(m, 8432447, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	g = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3628(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, l, n, o, e, p, q, f, r, g, s int32
	var t int64
	_ = n
	h = m.G0
	c = h - 32
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b - 1
	d = Fn4904(m, c+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	n = Fn4906(m, l, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = k + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + e
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	m.StepsLeft = b - 1
	Fn5353(m, 8432865, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	g = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3639(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, j, g, d, k, i, l, e, n, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h&1 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return
	}
	c = h & -2
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
c:
	g = c + 8
	d = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g+f<<2) <= uint32(d) {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != l1 {
		d = d + 4
		goto d
	}
e:
	i = f + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	l = *(*int32)(unsafe.Add(b, uint32(g+i<<2)))
	*(*int32)(unsafe.Add(b, uint32(d+0))) = l
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(e) < 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e<<2 != n {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e << 1
	m.StepsLeft = a - 1
	o = Fn5417(m, c, e<<3+8)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o | 1
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn3646(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, d, i, g, j, k, h, c, q, l, f, n, o, r int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = (p + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[128]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(i-g) < uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + e
	f = g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, f, int32(0), n)
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(r+o))) = f
	m.StepsLeft = b
	return
a:
	j = e + 16
	k = i - d
	if uint32(k) < uint32(j) {
		goto e
	}
	h = k
f:
	m.StepsLeft = b - 1
	c = Fn5415(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[128])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l + e
	f = l
	goto b
e:
	h = j
	goto f
g:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	m.StepsLeft = b
	return
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, d, e, i, q, j, k, r, s, t, l int32
	var f, u, v, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	c = Fn3574(m, (l2<<4-l0+n)&-16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p | 262144
	if l1 == 0 {
		goto b
	}
	g = 48
	h = l1
	d = c + g
	e = l0 + g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	i = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	j = 16
	k = h + -1
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto c
	}
b:
	r = 312
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != f+16 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn3659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, k, l, c, n, e, f, o, p, q, r, s, g int32
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if i == 1 {
		goto c
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[134]))
	if d == j {
		g = l1
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	if l == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[103]))
	if c == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if n&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	f = e + -54
	if uint32(f) <= 18 {
		goto e
	}
f:
	if e == 147 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(p+q)+8)) = 0
a:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = s | 1
d:
	m.StepsLeft = b
	return g
e:
	if int32(1)<<(uint(f)%32)&262147 != 0 {
		goto a
	}
	goto f
c:
	m.StepsLeft = b - 1
	Fn4817(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5124(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5129(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5131(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5138(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5147(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5148(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5144(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5145(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		c = l2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 11252440
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		d = l3
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11252440
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn5146(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_lt(f, e) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i + -4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_lt(f, e) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i + -4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_le(f, e) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i + -4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_le(f, e) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i + -4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, f, k, l, n, d, o, p, q, r, s, g, t, e int32
	var u, c, v int32
	var w int64
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494281, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b
	return 11252440
b:
	m.StepsLeft = b
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if j == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if l == 0 {
		c = l0
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 10 {
		e = l0
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	r = Fn3635(m, l0, l1, 2, int32(uint32(q)>>31), l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return r
a:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	c = e
	goto a
f:
	g = d + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if t == 0 {
		c = g
		goto a
	}
	e = g
	goto c
}
func Fn3957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, q, r, d, s, t, h, u, v, e, w, i int32
	var x, j, y, z, A, f, B, k, C, l, D, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 12 {
		g = c
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 12 {
		h = d
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t
e:
	m.StepsLeft = b - 1
	Fn3958(m, g, q, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, g, p, q, d, r, s, t, e, u, h, v, i int32
	var w, x, y, f, z, j, A, k, B, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 12 {
		g = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
e:
	m.StepsLeft = b - 1
	Fn3961(m, g, l0+p, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if u == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, f, p, q, d, r, g, s, h, t, u, v int32
	var e, w, i, x, j, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 12 {
		f = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
d:
	m.StepsLeft = b - 1
	Fn3969(m, l0+16, l0+k, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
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
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, f, q, r, d, s, g, t, h, u, v int32
	var w, e, x, i, y, j, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 12 {
		f = c
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p
d:
	m.StepsLeft = b - 1
	Fn3961(m, l0+l, l0+k, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, r, e, s, g, t, u int32
	var h, k, v, w int32
	_ = q
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 10 {
		goto d
	}
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
a:
	m.StepsLeft = b - 1
	q = Fn5175(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = d
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = j
		goto e
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, r, e, s, g, t, u int32
	var h, k, v, w int32
	_ = q
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 10 {
		goto d
	}
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
a:
	m.StepsLeft = b - 1
	q = Fn5177(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = d
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = j
		goto e
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, h, k, e, l, c, f, n, o, g, i, p, q, r, s int32
	var t, u int32
	_ = q
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + j
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto c
	}
	if h != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	c = d
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + o
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if i&65280 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
d:
	m.StepsLeft = b - 1
	q = Fn5175(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4785(m, e, l0+s, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		goto f
	}
	c = e + 8
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4001(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, h, k, e, l, c, f, n, o, g, i, p, q, r, s int32
	var t, u int32
	_ = q
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + j
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto c
	}
	if h != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	c = d
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + o
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if i&65280 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
d:
	m.StepsLeft = b - 1
	q = Fn5177(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4785(m, e, l0+s, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		goto f
	}
	c = e + 8
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, q, r, g, c, s, h, i, f, t, j int32
	var u, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = q + r
	m.StepsLeft = b - 1
	c = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	i = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == h {
	} else {
		base.MemoryCopy(m, i, e+16, f)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = t + 1
	if j == 0 {
	} else {
		base.MemoryCopy(m, i+f, d+16, j)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p&n&512 | 22
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + u
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	m.StepsLeft = b
	return l1 + 28
}
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, g, n, o, c, p, q, r, h, s, t int32
	var i, u, v, w int32
	var x, y int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if k == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	v = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p != 10 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5410(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto a
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if t == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	goto a
}
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3655(m, l0+4, l, c+12, n+o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	i = l1 + 28
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn4083(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, b, e, d, l, n, f, o, p, g, h int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e == 10 {
		goto a
	}
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	m.StepsLeft = c - 1
	d = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	g = d
d:
	h = i + j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	m.StepsLeft = c
	return l1 + 28
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
	goto d
c:
	m.StepsLeft = c
	return 0
}
func Fn4142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, i, q, e, j, r, k, s, l, n, t, u, v, w int32
	var x, y, z, f, g, A, o, B, p, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h != 12 {
		e = d
		j = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	e = i
	j = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j&255 + -8 {
	case 0:
		l = e
		goto a
	default:
		f = c
	case 2:
		goto f
	}
b:
	g = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if A == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
a:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, n, t, u+v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = z
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if s != 8 {
		f = c
		goto b
	}
	l = k + 8
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn4146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, c, g, h, q, r, s, t, u, i, v int32
	var w, f, x, j, y, k, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 6 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	g = o
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
d:
	m.StepsLeft = b - 1
	e = Fn5118(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
	g = e
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, n, o, d, i, p, e, q, c, j, k, r, s, t int32
	var u, v, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h != 0 {
		d = g
		i = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, f, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	d = 11252440
	i = o
c:
	if i&255 != 6 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = p
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, k, j, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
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
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	e = Fn5118(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
	j = e
	goto e
}
func Fn4190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 12 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4191(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, h, i, q, r, j, s, e, t, k, u, c, v int32
	var f, g, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 12 {
		h = d
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = p
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4191(m, h, i, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	k = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 12 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4191(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4211(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 12 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4212(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, h, i, q, r, j, s, e, t, k, u, c, v int32
	var f, g, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 12 {
		h = d
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = p
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4212(m, h, i, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	k = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 12 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4212(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 12 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4294(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 12 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4294(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, d, k, l, e, g, h, n, o, p, q, r, s, f int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i+j)))
	if c == 0 {
		goto b
	}
	if c&1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if g&65280 == 0 {
		f = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&128 == 0 {
		goto c
	}
	if h&15 != 8 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	f = l1
a:
	m.StepsLeft = b
	return f + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4317(m, p+16, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s
	goto a
d:
	m.StepsLeft = b - 1
	Fn5099(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = l1
		goto a
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn4336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, e, t, u, d int32
	var v, f, w, g, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i + -6 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 4:
		goto g
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8472640, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	c = s + 8
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	p = Fn4831(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r))) = p
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = l
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, r, s, e int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch (d<<7 | int32(uint32(d)>>1)) & 255 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8472640, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	c = p + 8
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	l = Fn4831(m, j, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = l
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = i
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, g, j, k, d, l, n, h, o, p int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 0 {
		goto d
	}
	if e == 0 {
		goto a
	}
	if f != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = k
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = h
a:
	m.StepsLeft = b - 1
	o = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	h = d
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	if e == 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn4350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, f, r, g, s, t, d, u, h, v, i, j, w int32
	var x, e, y, k, z, l, n, A, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q + -6 {
	case 0:
		g = c
		goto c
	default:
	case 4:
		goto d
	}
e:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8472805, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if y == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto a
	}
	n = e
f:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
c:
	m.StepsLeft = b - 1
	Fn4349(m, o, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		n = d
		goto f
	}
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if r != 6 {
		goto e
	}
	g = f + 8
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn4412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, q, r, s, i, t, u, j, c, e, k, v, l int32
	var w, n, x, o, p, y, z int32
	d = 1
	f = 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if int32(uint32(g)>>(uint(q)%32))&d == 0 {
		c = d
		e = f
		goto a
	}
	if g != 512 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	i = Fn5264(m, 11252012, s)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		c = d
		e = f
		goto a
	}
d:
	c = 0
	e = 3
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k == 18 {
		goto g
	}
	if k == 34 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = e
	m.StepsLeft = b
	return l1 + 28
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = u
	goto f
b:
	m.StepsLeft = b - 1
	y = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
h:
	if c == 0 {
		goto j
	}
	m.StepsLeft = b
	return l1 + 56
g:
	if c == 0 {
		m.StepsLeft = b
		return l1 + 56
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w != 1 {
		o = l
		goto c
	}
	p = l
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if x == 1 {
		p = n
		goto b
	}
	o = n
	goto c
i:
	m.StepsLeft = b
	return 0
}
func Fn4463(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
d:
	m.StepsLeft = b - 1
	c = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4471(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, n, b, o, d, p, q, f, r, s, g, h, t, i, j int32
	var k int32
	var u, v int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 12 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o == 10 {
		goto b
	}
	m.StepsLeft = c - 1
	d = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = g
	j = h
	k = 778
e:
	*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = k
	m.StepsLeft = c
	return l1 + 28
a:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = v
	j = i
	k = t
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s
	goto d
c:
	m.StepsLeft = c
	return 0
}
func Fn4472(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, g, e, k, h, l, n, d, o, p, f, q, i int32
	var r int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g == 10 {
		goto c
	}
	if g != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	f = e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	m.StepsLeft = c
	return l1 + 28
d:
	m.StepsLeft = c - 1
	d = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	f = d
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n
	goto b
a:
	m.StepsLeft = c
	return 0
}
func Fn4482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, c, e, p, f, q, g, r, h, i, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d)+8)))
	if j != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = o & 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e == 18 {
		goto f
	}
	if e == 34 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = c | 2
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	s = Fn3659(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	m.StepsLeft = b
	return h
g:
	if c != 0 {
		goto h
	}
	m.StepsLeft = b
	return l1 + 56
f:
	if c != 0 {
		m.StepsLeft = b
		return l1 + 56
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if q != 1 {
		h = f
		goto c
	}
	i = f
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if r == 1 {
		i = g
		goto b
	}
	h = g
	goto c
}
func Fn4505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, f, r, g, s, t, h, i, j, u, k, v int32
	var d, w, l, x, n, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e != 12 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	i = l1 + 8
	j = l0 + p
d:
	m.StepsLeft = b - 1
	Fn4191(m, h, j, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = i
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
c:
	f = l1 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + r
	if e == 10 {
		h = c
		i = f
		j = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8479160, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4310(m, c, g, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		goto e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y, z int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn5351(m, e, 8438503, e)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
}
func Fn4538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, c, j, k, f, l, n, g, o, p, q, r int32
	var s, t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 10 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = s
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5410(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[56])) = q
	m.StepsLeft = b - 1
	Fn3236(m, d, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
c:
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
	goto a
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4552(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g != 10 {
		c = d
		i = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	c = h + 8
	i = o
b:
	if uint32(i&255) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + q
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if j&65280 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if s != 1 {
		l = k
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn3659(m, l0, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return l
c:
	l = l1 + 28
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn4601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, r, d, s, h, t, e, f, u, g, i, v, j int32
	var w, x, y, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o != 8 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		g = d
		i = c
		goto a
	}
	k = c
c:
	l = 6
	n = k
d:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	m.StepsLeft = b
	return l1 + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8415937, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
a:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	l = 262
	n = i
	goto d
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		k = e
		goto c
	}
	g = f
	i = e
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn4603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, g, H, I, h, c, J, i, d, K, L, N, j int32
	var k, O, e, P, l, Q, n, R, S, T int32
	var U int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch p + -1 {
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
		h = 0
	}
l:
	c = h
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + J
	if c != 0 {
		j = c
		k = 6
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(L)
	U = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	N = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	j = d
	k = 262
m:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if P == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T + 28
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn4864(m, E)
	a = m.M
	b = m.StepsLeft
	G = 0
	g = *(*int32)(unsafe.Add(a, _consts[77]))
	if F == G {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+184))
	c = H
	goto a
j:
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c = D
	goto a
i:
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+180))
	c = B
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+116))
	c = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+176))
	c = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+172))
	c = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+168))
	c = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+164))
	c = r
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)+188))
	h = I
	goto l
b:
	m.StepsLeft = b
	return 0
}
func Fn4605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, h, o, p, e, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, i, I, J, j, c, K, d, L int32
	var N, O, k, l, n, P int32
	var Q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if h == 0 {
		goto c
	}
	if h != 10 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	e = o + 8
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q + -1 {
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
		j = 0
	}
l:
	c = j
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		k = 6
		l = c
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(N)
	Q = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	O = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	k = 262
	l = d
m:
	n = l0 + K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
c:
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = 11252440
		goto b
	}
n:
	m.StepsLeft = b
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn4864(m, F)
	a = m.M
	b = m.StepsLeft
	H = 0
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	if G == H {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+184))
	c = I
	goto a
j:
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = E
	goto a
i:
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+180))
	c = C
	goto a
h:
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+116))
	c = A
	goto a
g:
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+176))
	c = y
	goto a
f:
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+172))
	c = w
	goto a
e:
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+168))
	c = u
	goto a
d:
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+164))
	c = s
	goto a
o:
	J = *(*int32)(unsafe.Add(a, uint32(i)+188))
	j = J
	goto l
}
func Fn4631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, f, d, k, l, n, g, o, p, q, r, e, h, s, t int32
	var u, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(f) < 2 {
		goto a
	}
	if f != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 1 < uint32(k) {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	g = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch r & 3 {
	case 0:
		e = 1
		goto d
	case 1:
		goto e
	default:
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if s != 1 {
		i = h
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn3659(m, l0, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	i = t
f:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b
	return 0
e:
	e = 2
	goto d
}
func Fn4632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, e, f, n, g, o, h, p, q, r, s, t, u, i int32
	var j, v, w, x, k int32
	d = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(e) < uint32(d) {
		g = c
		goto d
	}
	if e != 10 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 2 <= uint32(n) {
		goto b
	}
	g = f + 8
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch p & 3 {
	case 0:
		goto e
	case 1:
		i = d
		goto f
	default:
	}
	i = 3
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if v != 1 {
		k = j
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn3659(m, l0, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = w
g:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return l1 + 28
e:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r&4 != 0 {
		goto a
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
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
c:
	m.StepsLeft = b
	return 0
}
func Fn4636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, f, l, n, o, p, q, r, g, e, s int32
	var t, u int32
	_ = r
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn3053(m, l0+h, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if j&32 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	f = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if q&4 == 0 {
		goto d
	}
	r = 312
	g = *(*int32)(unsafe.Add(a, _consts[131]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[130])) = s
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, _consts[138])) = t
	*(*int32)(unsafe.Add(a, _consts[131])) = e
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[130])) = c
	goto e
}
func Fn4637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, e, p, q, f, r, g, s, t, u int32
	var v, h, w, x, y, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if c&1 == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[129]))
	l = *(*int32)(unsafe.Add(a, uint32(k+c)))
	d = l
b:
	if d == 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p == 1 {
		m.StepsLeft = b
		return l1 + 28
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + q
	m.StepsLeft = b - 1
	Fn5095(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w != 1 {
		i = h
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn3659(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
d:
	m.StepsLeft = b
	return i
}
func Fn4649(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, f, g, n, o, p, q, h, i, r, d, s, e, t, u int32
	var b, j, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = k + l
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		i = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[139]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o+q*24)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	e = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(d) <= uint32(s-e) {
		goto b
	}
	m.StepsLeft = c - 1
	t = Fn3574(m, d)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	b = t
	j = 262144
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	m.StepsLeft = c
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, _consts[130])) = e + d
	b = e
	j = 0
	goto d
c:
	m.StepsLeft = c
	return 0
}
func Fn4705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e == o {
		goto d
	}
	c = 0
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g == 18 {
		goto e
	}
	if g == 34 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto g
	}
	h = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
d:
	if !(4 <= uint32(e)) {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn5164(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto a
	}
i:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	u = Fn3659(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	m.StepsLeft = a
	return u
c:
	m.StepsLeft = a
	return k
f:
	if c != 0 {
		goto j
	}
	m.StepsLeft = a
	return l1 + 56
e:
	if c == 0 {
		goto k
	}
	m.StepsLeft = a
	return l1 + 56
g:
	h = 3
	goto h
k:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if s != 1 {
		k = i
		goto c
	}
	l = i
	goto b
j:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if t == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e == o {
		goto d
	}
	c = 0
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g == 18 {
		goto e
	}
	if g == 34 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
d:
	if !(4 <= uint32(e)) {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn5164(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto a
	}
i:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	u = Fn3659(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	m.StepsLeft = a
	return u
c:
	m.StepsLeft = a
	return k
f:
	if c == 0 {
		goto j
	}
	m.StepsLeft = a
	return l1 + 56
e:
	if c != 0 {
		goto k
	}
	m.StepsLeft = a
	return l1 + 56
g:
	h = 2
	goto h
k:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if s != 1 {
		k = i
		goto c
	}
	l = i
	goto b
j:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if t == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn4888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, f, d, h, i, o, j, p, k, g, q, l, r, s, t int32
	var u, v, w, e int32
	_ = v
	n = m.G0
	c = n - 16
	m.G0 = c
	f = l1 + 12
	d = 0
	h = -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h + 1
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(i) < uint32(o) {
		goto d
	}
	e = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
e:
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[140]))
	u = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	m.StepsLeft = a - 1
	v = Fn3405(m, t, 0, 8500445, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = s
	goto a
d:
	j = 0
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(p)+8))
	m.StepsLeft = a - 1
	g = Fn4886(m, l0, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		e = j
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4889(m, d, g, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l == 0 {
		e = j
		goto a
	}
	if g&d == 0 {
		f = f + 4
		d = l
		h = i
		goto c
	}
	goto e
b:
	m.StepsLeft = a
	return 0
}
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, g, n, o, h, z, p, q, i, r, e, f, A, s, B int32
	var C, t, j, u, k, v, d, D, E, w, F, G, H, l, I, x int32
	var J, K int32
	y = m.G0
	c = y - 32
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	g = 1
g:
	if l2 != 0 {
		goto h
	}
	n = 11252732
i:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+16))
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(h+(z|p)<<2)))
	if q == -1 {
		goto b
	}
	i = h + q
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r == l0 {
		k = i
		goto c
	}
	e = i
	f = r
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != p {
		goto a
	}
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != B {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn7207(m, f+16, l0+16, s)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		k = e
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == -1 {
		goto b
	}
	j = h + t
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u != l0 {
		e = j
		f = u
		goto j
	}
	k = j
c:
	v = k
k:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 2 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if E == 0 {
		goto d
	}
	if l1 != 0 {
		goto l
	}
	w = d
m:
	F = *(*int32)(unsafe.Add(a, uint32(w)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+100))
	H = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G + l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F + l
	m.StepsLeft = b - 1
	Fn5345(m, g, 8561481, c+l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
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
	x = d
o:
	J = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 16
	m.StepsLeft = b - 1
	Fn5345(m, g, 8563231, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = 11252092
	goto i
b:
	v = 0
	goto k
l:
	w = l1
	goto m
e:
	m.StepsLeft = b
	return
n:
	x = l1
	goto o
}
func Fn4907(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, t, u, R, v, w, x, f, g, h, S, T, y, z, A, i int32
	var U, V, c, j, B, W, C, D, E, k, l, n, X, Y, F, G int32
	var H, o, Z, aa, e, I, J, ab, K, L, N, p, q, r, ac, ad int32
	var O, P, Q, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+256))
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d != R {
		c = d
		j = t
		goto a
	}
	v = 16
	w = l0 + v
	x = u + v
	if w != x {
		goto g
	}
	i = 0
b:
	if i != 0 {
		goto h
	}
	m.StepsLeft = b
	return 1
a:
	B = *(*int32)(unsafe.Add(a, uint32(j)+260))
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if c != W {
		e = c
		I = j
		goto c
	}
	C = 16
	D = l0 + C
	E = B + C
	if D != E {
		goto i
	}
	o = 0
d:
	if o != 0 {
		goto j
	}
	m.StepsLeft = b
	return 2
h:
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = V
	j = U
	goto a
g:
	f = w
	g = x
	h = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[127]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[127]))))
	if z == A {
		f = f + y
		g = g + y
		h = h + -1
		goto k
	}
	i = z - A
	goto b
l:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(I)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e != ab {
		goto e
	}
	K = 16
	L = l0 + K
	N = J + K
	if L != N {
		goto m
	}
	s = 0
f:
	if s != 0 {
		goto e
	}
	m.StepsLeft = b
	return 3
j:
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = aa
	I = Z
	goto c
i:
	k = D
	l = E
	n = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[127]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[127]))))
	if G == H {
		k = k + F
		l = l + F
		n = n + -1
		goto n
	}
	o = G - H
	goto d
o:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
e:
	m.StepsLeft = b
	return 0
m:
	p = L
	q = N
	r = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto q
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[127]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[127]))))
	if P == Q {
		p = p + O
		q = q + O
		r = r + -1
		goto p
	}
	s = P - Q
	goto f
q:
	s = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto f
}
func Fn4914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, g, h, n, c, i, o, d, j, p, q, r, k, l, s int32
	var t int32
	if l1 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = l0 + l1
	f = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = e + -1 + f
	if uint32(g) < uint32(l0) {
		goto b
	}
	h = f + -1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if n == 47 {
		f = h
		goto a
	}
	c = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = e + c
	if uint32(i) < uint32(l0) {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o != 47 {
		goto e
	}
	d = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = e + d
	if uint32(j) < uint32(l0) {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != 47 {
		goto h
	}
	d = d + -1
	goto f
b:
	t = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(t)
	m.StepsLeft = a
	return 1
h:
	k = l1 + d
	l = 1
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(k+l0+l))) = uint8(s)
	m.StepsLeft = a
	return k + l
g:
	r = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(r)
	m.StepsLeft = a
	return 1
d:
	q = 46
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(q)
	m.StepsLeft = a
	return 1
e:
	c = c + -1
	goto c
}
func Fn4920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, i, l, j, n, o, k, p, q, r, s, h int32
	var t int64
	_ = q
	c = *(*int32)(unsafe.Add(a, _consts[142]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d + 1
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if d < e {
		goto b
	}
	f = e
	g = e << 4
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d < f {
		goto d
	}
	i = f + 16
	*(*int32)(unsafe.Add(a, _consts[143])) = i
	f = i
	g = g + 256
	goto c
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p != 6 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4884(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
e:
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = k + d<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	m.StepsLeft = b
	return d
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+120))
	k = o
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	j = Fn5417(m, l, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+120)) = j
		k = j
		goto a
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn4930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, e, n, o, p, q, r, g, s, d, f, t int32
	var h, u int32
	i = l2
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4931(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4932(m, l1, c+31)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if n == 64 {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn444(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 267
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn447(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn421(m, c+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	d = g
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if h&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn4945(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, w, f, j, k, x, l, y, z, A, d, h, n, B int32
	var o, C, D, E, g, p, q, F, r, G, e, H, s, I, t, J int32
	var K, L, N, u, O, P int32
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if i == 64 {
		goto g
	}
	if i == 71 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454717, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8414218, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454618, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	c = Fn4940(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+256))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != x {
		d = f
		h = j
		goto c
	}
	l = 16
	m.StepsLeft = b - 1
	y = Fn5150(m, c+l, f, k+l, f)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto j
	}
	e = 1
b:
	if e == 3 {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if H == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	t = I + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = e << 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(N)
	if L&64 != 0 {
		goto k
	}
	u = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)+260))
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d != B {
		g = d
		p = h
		goto e
	}
	o = 16
	m.StepsLeft = b - 1
	C = Fn5150(m, c+o, d, n+o, d)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto m
	}
	e = 2
	goto b
j:
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = A
	h = z
	goto c
e:
	q = *(*int32)(unsafe.Add(a, uint32(p)+80))
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g != F {
		goto f
	}
	r = 16
	m.StepsLeft = b - 1
	G = Fn5150(m, c+r, g, q+r, g)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto f
	}
	e = 3
	goto b
m:
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = E
	p = D
	goto e
f:
	e = 0
	goto b
k:
	u = 6
	goto l
}
func Fn5048(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, x, p, f, j, k, y, g, q, h, z, l, n, r, i int32
	var d, A, s, t, B, u, c, C, D, E, F, G, H, I, o, v int32
	var J, K, L int32
	_, _ = C, F
	w = m.G0
	e = w - 16
	m.G0 = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if x != 6 {
		goto b
	}
	p = l1 + 8
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < j {
		goto c
	}
	if j != 45 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((y+-58)&255) < 246 {
		goto b
	}
c:
	g = f + 16
	q = e + 12
	h = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = base.B2i32(z == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(g+l))))
	if uint32(k) < 2 {
		goto d
	}
	if n == 48 {
		c = h
		goto a
	}
d:
	r = k - l
	if 10 < r {
		c = h
		goto a
	}
	if n < 51 {
		goto e
	}
	if r == 10 {
		c = h
		goto a
	}
e:
	i = l + 1
	d = n + -48
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	if k != i {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 45 {
		goto h
	}
	s = 0
	if d+-1 < s {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - d
i:
	c = 1
a:
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn4920(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = 28
	G = *(*int32)(unsafe.Add(a, _consts[142]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+120))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 4
	v = H + I<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	J = *(*int32)(unsafe.Add(a, _consts[142]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+120))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(K+L<<(uint(o)%32))+12)) = 1
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	u = (B + -48) & 255
	if 9 < uint32(u) {
		c = h
		goto a
	}
	i = i + 1
	d = d*10 + u
	goto f
h:
	t = 0
	if d < t {
		c = t
		goto a
	}
	goto i
j:
	m.StepsLeft = b
	return
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, g, y, z, A, h, B, i, n, C, o, D, c, p, q int32
	var r, E, s, t, F, e, G, j, H, I, u, J, K, d, v, k int32
	var L, w, N, O, P, Q, l int32
	f = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if x != 256 {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if y != 64 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if z != 6 {
		c = f
		goto a
	}
	A = 0
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	i = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if h != i {
		goto e
	}
	p = 1
f:
	if p == 0 {
		goto g
	}
	q = 0
	m.StepsLeft = b - 1
	r = Fn4918(m, l0, 184, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	switch l2 {
	case 0, 3:
		goto h
	default:
	}
i:
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F | 131072
	m.StepsLeft = b
	return r
g:
	e = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if G != 256 {
		d = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if H != 64 {
		d = e
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if I != 6 {
		d = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if J != 7 {
		d = e
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn7207(m, u+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(K == 0)
c:
	if d == 0 {
		goto j
	}
	v = 0
	m.StepsLeft = b - 1
	k = Fn4918(m, l0, 200, v, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	switch l2 {
	case 0, 3:
		goto k
	default:
		l = k
	}
d:
	m.StepsLeft = b
	return l
a:
	p = c
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != C {
		c = A
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	D = Fn7207(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(D == 0)
	goto a
b:
	m.StepsLeft = b
	return 0
h:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	goto i
j:
	m.StepsLeft = b - 1
	N = Fn4962(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != -1 {
		l = 0
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn4969(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	l = P
	goto d
k:
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	m.StepsLeft = b
	return k
}
func Fn5055(m *base.Module, l0 int32) int32 {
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
	q = Fn4957(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	s = Fn5184(m, e, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	u = Fn4957(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	h = Fn7208(m, i, 92, w)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto c
	}
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i + x - j
c:
	if base.B2i32(h != 0) == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn5415(m, f&-8+24)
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
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + g
	if uint32(n+f) <= uint32(o) {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(A)
	g = g + 1
	goto d
a:
	m.StepsLeft = b
	return 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
f:
	m.StepsLeft = b - 1
	C = Fn4957(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f))) = uint8(B)
	goto f
}
func Fn5082(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, e, l, f, c, n, o, p, q, g, r, s int32
	var t, u, v int32
	_ = h
	h = 0
	*(*int32)(unsafe.Add(b, _consts[144])) = 1
	i = *(*int32)(unsafe.Add(b, _consts[145]))
	*(*int32)(unsafe.Add(b, _consts[146])) = i
	d = *(*int32)(unsafe.Add(b, _consts[147]))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn5085(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = j
d:
	c = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
	if n != 1 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(b, _consts[144]))
	*(*int32)(unsafe.Add(b, _consts[144])) = p + 1
	*(*int32)(unsafe.Add(b, _consts[147])) = o
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	g = q + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3232(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	u = Fn5085(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto e
c:
	e = 0
	m.StepsLeft = a - 1
	Fn3277(m, d, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		f = d
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5116(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, c, o, p, q, F, G, H, h, I, i, J, r, j, K, k int32
	var e, s, t, u, v, l, w, x, y, n, z, A, L, g, f, d int32
	var N, B, C, O, P, Q, D int32
	_ = F
	E = m.G0
	c = E - 1088
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, _consts[149]))
	p = 1
	if uint32(p) < uint32(o) {
		goto d
	}
	q = p
e:
	m.StepsLeft = a - 1
	F = Fn167(m, l0, q, 46, 69, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H != 0 {
		goto f
	}
	f = c - c
g:
	m.StepsLeft = a - 1
	d = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	C = d + 16
	if f == B {
		goto h
	}
	base.MemoryCopy(m, C, c, f)
h:
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(C+f))) = uint8(O)
	if base.F64_eq(l0, l0) != 0 {
		D = 534
		goto i
	}
	m.StepsLeft = a - 1
	Fn5112(m, 6)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+4))
	D = Q | 512
i:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = D
	m.G0 = c + 1088
	m.StepsLeft = a
	return d
d:
	q = o
	goto e
c:
	m.StepsLeft = a
	return 0
b:
	f = g - c
	goto g
a:
	s = e + -5
	t = e + -4
j:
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
		goto j
	}
	y = v
	n = l
k:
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
		goto k
	}
	g = A
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		g = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		e = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		g = k
		goto b
	}
	e = k
	goto a
}
func Fn5154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, g, r, d, h, i, s, t, u int32
	var v, j, w, x, y, k, z int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 6 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	f = n
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 6 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	h = q
g:
	i = 16
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	if s != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 28034768
h:
	m.StepsLeft = b - 1
	t = Fn7213(m, f+i, h+i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	if d == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	e = Fn5123(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = e
		f = e
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	g = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = g
	h = g
	goto g
}
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, e, g int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 10170688
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8589934584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l3 != 0 {
		goto a
	}
	d = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if uint32(l1) < 9 {
		e = 8
		goto c
	}
	if 33554433 <= uint32(l1) {
		goto d
	}
	e = int32(2) << (uint(base.I32_clz(l1+-1)^31) % 32)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	d = 151
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558810, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return
}
func Fn5201(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, e, h int32
	f = m.G0
	d = f - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 80
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10170688
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	if uint32(l0) < 9 {
		e = 8
		goto b
	}
	if 33554433 <= uint32(l0) {
		goto c
	}
	e = int32(2) << (uint(base.I32_clz(l0+-1)^31) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558810, d)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5203(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, f, k, l, n, g, o, p, q, h, r, i, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 33554432 <= uint32(d) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn5423(m, f+e<<2, d<<5|8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h - r<<2
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d << (uint(i) % 32)
	m.StepsLeft = b - 1
	Fn5345(m, i, 8558810, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = e << 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	p = Fn5418(m, f+g, d<<5|8, o<<4-g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = p
		goto d
	}
a:
	m.StepsLeft = b
	return
}
func Fn5272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, h, p, n, f, i, q, r, g, j, s, t, e, u, k int32
	var v, w, o, l int32
	_ = u
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(d) {
		goto d
	}
	h = c
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = p & 4
	if n != 0 {
		goto f
	}
	f = c
	i = c*24 + 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == f {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+i))))
	if r != 0 {
		e = f
		goto b
	}
	f = f + 1
	i = i + 24
	goto g
d:
	h = d
	goto e
a:
	m.StepsLeft = a
	return 3
b:
	u = base.B2i32(uint32(d) <= uint32(e))
	if uint32(d) <= uint32(e) {
		goto h
	}
	k = 2
i:
	if n != 0 {
		l = k
		goto c
	}
	if uint32(d) <= uint32(e) {
		l = k
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v+e*24)+20))
	if w != 0 {
		goto j
	}
	o = 2
k:
	l = o
c:
	m.StepsLeft = a
	return l
f:
	g = c
	j = c<<4 | 8
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == g {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s+j))))
	if t != 0 {
		e = g
		goto b
	}
	g = g + 1
	j = j + 16
	goto l
h:
	k = 3
	goto i
j:
	o = 1
	goto k
}
func Fn5273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, n, k, d, i, o, p, e, j, q, r, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = n & 4
	if k == 0 {
		goto e
	}
	d = c
	i = c<<4 | 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == d {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+i))))
	if p != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == 0 {
		goto g
	}
	m.StepsLeft = a
	return l + f<<4
e:
	e = c
	j = c*24 + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == e {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+j))))
	if r != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto h
g:
	m.StepsLeft = a
	return l + f*24
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	c := m.M
	var e, n, g, h, i, f, b, o, j, k, p, l, a int32
	e = 0
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	g = base.B2i32(n == 45)
	h = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	if uint32(l1) < 2 {
		goto c
	}
	if h == 48 {
		a = e
		goto a
	}
c:
	i = l1 - g
	if 10 < i {
		a = e
		goto a
	}
	if h < 51 {
		goto d
	}
	if i == 10 {
		a = e
		goto a
	}
d:
	f = g + 1
	b = h + -48
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = b
	if l1 != f {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if o != 45 {
		goto g
	}
	j = 0
	if b+-1 < j {
		a = j
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0 - b
b:
	a = 1
a:
	m.StepsLeft = d
	return a
f:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l0+f))))
	l = (p + -48) & 255
	if 9 < uint32(l) {
		a = e
		goto a
	}
	f = f + 1
	b = b*10 + l
	goto e
g:
	k = 0
	if b < k {
		a = k
		goto a
	}
	goto b
	goto b
}
func Fn5306(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, f, j, k, l, e, n, o, p, q, r, s, t int32
	var u, g int32
	_ = r
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[88]))
	d = l0
	f = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(d+4)))
	l = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, k, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	o = Fn5225(m, 11254932, e, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	r = Fn7168(m, i, 8580920, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if t&64 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	g = u + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	if g == 0 {
		m.StepsLeft = a - 1
		Fn7239(m, e)
		b = m.M
		a = m.StepsLeft
	}
e:
	d = d + 16
	f = f + -1
	goto b
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, l, n, f, o, g, h, p, i, q, r, e int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == d {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, b, l2, l3)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(n) <= uint32(l1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = p
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
d:
	i = 0
	m.StepsLeft = c - 1
	q = Fn5426(m, 8581403, i)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	e = i
	goto a
}
func Fn5333(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, s, c, i, j, k, t, u, d, l, e, n, v, w, o, p int32
	var f, q, r, x, g, y int32
	var z int64
	_ = t
	h = 0
	s = m.G0
	c = s - 192
	m.G0 = c
	i = -1
	j = h
	k = h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 1 {
		e = j
		n = k
		goto c
	}
	t = 256
	u = *(*int32)(unsafe.Add(b, _consts[153]))
	d = c + 16
	*(*int32)(unsafe.Add(b, _consts[153])) = d
	l = c + 12
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	e = u
	n = 0
c:
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4792(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(b, _consts[153])) = e
	m.G0 = c + 192
	m.StepsLeft = a
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = int32(m.ExcTag)
	z = int64(m.ExcVals[0])
	m.ExcPending = 0
	if w == 0 {
		goto g
	}
	m.ExcPending = 1
h:
	m.StepsLeft = a
	return
g:
	o = int32(z)
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(o+4)))
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	q = c + 12
	r = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if r == 0 {
		goto a
	}
	if q == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == q {
		goto i
	}
	g = 0
j:
	if g != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn6904(m, f, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = g
	j = e
	k = p
	goto b
a:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = r
	goto j
}
func Fn5359(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, o, g, d, p, h, q, i, j, k, l, n, r, s int32
	var t int32
	_ = r
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	c = *(*int32)(unsafe.Add(a, _consts[156]))
	o = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(c) < uint32(o) {
		i = e
		j = f
		k = c
		goto a
	}
	g = c&-4096 + 4096
	*(*int32)(unsafe.Add(a, _consts[157])) = g
	m.StepsLeft = b - 1
	d = Fn5423(m, f, (e+g)<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = d
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[129])) = d + h<<2 + -1
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	i = h
	j = d
	k = q
a:
	l = 2
	n = j + i<<(uint(l)%32) + k<<(uint(l)%32)
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	r = 328
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = s + 1
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b
	return n - t
b:
	m.StepsLeft = b
	return 0
}
func Fn5360(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, c, o, p, G, q, r, s, e, f, g, H, I, t, u int32
	var v, h, J, K, d, w, x, L, y, z, A, i, j, k, N, O int32
	var B, C, D, l, E, P, Q int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n&96 != 64 {
		goto a
	}
	if n&256 == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if F&1 != 0 {
		goto a
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+256))
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c != G {
		d = c
		w = o
		goto f
	}
	q = 16
	r = l0 + q
	s = p + q
	if r != s {
		goto g
	}
	h = 0
b:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = K
	w = J
f:
	x = *(*int32)(unsafe.Add(a, uint32(w)+260))
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d != L {
		goto c
	}
	y = 16
	z = l0 + y
	A = x + y
	if z != A {
		goto h
	}
	l = 0
d:
	if l == 0 {
		goto a
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	if uint32(E) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q | 32
a:
	m.StepsLeft = b
	return
g:
	e = r
	f = s
	g = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[127]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[127]))))
	if u == v {
		e = e + t
		f = f + t
		g = g + -1
		goto j
	}
	h = u - v
	goto b
k:
	h = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto b
h:
	i = z
	j = A
	k = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[127]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[127]))))
	if C == D {
		i = i + B
		j = j + B
		k = k + -1
		goto l
	}
	l = C - D
	goto d
m:
	l = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
i:
	m.StepsLeft = b
	return
}
func Fn5451(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, f, g, k, l, n, o, d, h, p, q, c, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	if 255 < uint32(l1) {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 255
	m.StepsLeft = a - 1
	i = Fn5402(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8396130, 0)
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(d^-1) < uint32(l1) {
		goto e
	}
	h = d + l1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h | 4095
	m.StepsLeft = a - 1
	p = Fn5418(m, e, h&-4096+4096, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto b
d:
	f = l1 | 4095
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	g = l1&-4096 + 4096
	if 2097150 < uint32(f) {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn5405(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	n = Fn5415(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var t, e, n, u, d, o, v, w, x, c, y, z, p, i, q, j int32
	var f, k, A, l, g, h, B, C, D, r, s, E, F int32
	t = m.G0
	e = t - 16
	m.G0 = e
	n = l0 + 20
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 != d {
		o = n + d
		v = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
		w = int32(*(*uint8)(unsafe.Add(b, uint32(l1+u+512+d))))
		x = v | w
		*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(x)
		d = d + 1
		goto c
	}
	if l2 == 32 {
		goto a
	}
	c = 128
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 256 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+int32(uint32(c)>>3))+512)))
	if int32(uint32(z)>>(uint(c&7)%32))&1 == 0 {
		goto b
	}
	p = e + 10
	i = 0
	q = *(*int32)(unsafe.Add(b, _consts[159]))
	if i < q {
		goto e
	}
	j = i
f:
	f = i
	k = 10181840
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == f {
		l = j
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	if A < c {
		goto i
	}
	l = f
h:
	g = c
	h = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < 1 {
		goto k
	}
	B = g&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(p+h))) = uint8(B)
	g = int32(uint32(g) >> 6)
	h = h + -1
	goto j
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	c = c + 1
	goto d
l:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+10)))
	s = n + int32(uint32(r)>>3)
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	F = int32(int64(int32(1)<<(uint(r&7)%32)) | int64(E))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(F)
	goto b
e:
	j = q
	goto f
i:
	f = f + 1
	k = k + 4
	goto g
k:
	C = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[160])))
	D = C | g
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(D)
	goto l
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var g, K, o, p, q, r, b, s, t, L, h, N, i, O, u, j int32
	var P, k, e, v, w, x, y, l, z, A, B, n, C, D, Q, f int32
	var E, F, R, G, d, H, I, J, S int32
	_ = K
	if l2 == 0 {
		m.StepsLeft = a
		return -48
	}
	if l0 < 100 {
		goto c
	}
	q = 10306928
	r = l0 + -100
d:
	b = q
	s = r + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = s + -1
	if t < 1 {
		goto f
	}
	if b&3 == 0 {
		e = b
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if L != 0 {
		goto g
	}
	E = b - b
h:
	F = b + E + 1
	R = int32(*(*uint8)(unsafe.Add(c, uint32(F))))
	if R != 0 {
		b = F
		s = t
		goto e
	}
	m.StepsLeft = a
	return -29
c:
	g = 0
	K = base.B2i32(l0 < g)
	if l0 < g {
		goto i
	}
	o = 1
j:
	if l0 < g {
		goto k
	}
	p = 10313989
l:
	q = p
	r = o
	goto d
i:
	o = g - l0
	goto j
k:
	p = 10311472
	goto l
f:
	G = l2 + -1
	d = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(b+d))))
	if H != 0 {
		goto n
	}
	I = d
	J = d
o:
	S = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+J))) = uint8(S)
	m.StepsLeft = a
	return I
b:
	E = f - b
	goto h
a:
	v = e + -5
	w = e + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	l = w + x
	z = *(*int32)(unsafe.Add(c, uint32(l)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = l
		goto p
	}
	B = y
	n = l
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if Q != 0 {
		B = D
		n = n + C
		goto q
	}
	f = D
	goto b
g:
	h = b + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if N == 0 {
		f = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if O == 0 {
		f = i
		goto b
	}
	u = 3
	j = b + u
	if j&u == 0 {
		e = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if P == 0 {
		f = j
		goto b
	}
	k = b + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	e = k
	goto a
r:
	*(*uint8)(unsafe.Add(c, uint32(l1+d))) = uint8(H)
	d = d + 1
	goto m
n:
	if G != d {
		goto r
	}
	I = -48
	J = G
	goto o
}
func Fn5579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, c, j, e, g, k, l, n, o, p, q, f int32
	h = *(*int32)(unsafe.Add(b, _consts[161]))
	i = *(*int32)(unsafe.Add(b, _consts[162]))
	d = h * 24
	c = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	Fn5580(m, g, k+1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
b:
	d = d + -24
	c = c + 24
	goto c
d:
	n = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	Fn5466(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[163])) = 0
	m.StepsLeft = a - 1
	Fn5095(m, 11255144)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, 11255160)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = 0
		*(*int32)(unsafe.Add(b, _consts[164])) = f
		*(*int32)(unsafe.Add(b, _consts[165])) = f
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, i, e, j, r, s, t, u, f, v, w, c int32
	var x, y, k, z, A, l, n, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 10 {
		i = l0
		e = g
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	e = q
d:
	j = e & 255
	if j != 0 {
		goto e
	}
	f = 8464064
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8192, 8482198, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w != 4 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 255 < uint32(c) {
		goto g
	}
	m.StepsLeft = b - 1
	x = m.T0[l2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	if j == 8 {
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+16))
		t = *(*int32)(unsafe.Add(a, uint32(s)+4))
		f = t + 16
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn3416(m, e&255)
	a = m.M
	b = m.StepsLeft
	f = u
	goto c
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	if uint32(c) < 4294967168 {
		goto j
	}
	m.StepsLeft = b - 1
	z = m.T0[l2].(func(*base.Module, int32) int32)(m, c+256)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto k
	}
	l = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto a
h:
	k = 3
	goto i
j:
	if c < 0 {
		goto m
	}
	if l3 != 0 {
		goto n
	}
	n = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto a
k:
	l = 3
	goto l
m:
	if l4 != 0 {
		goto p
	}
	o = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto a
n:
	n = 3
	goto o
p:
	o = 3
	goto q
}
func Fn5605(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, c, o, f, p, g, h, i, d, q, j, k, r int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l == 1 {
		goto c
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
c:
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != 6 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto e
	}
	i = g + 16
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = q + -9
	if 23 < uint32(j) {
		goto b
	}
	if int32(1)<<(uint(j)%32)&8388639 == 0 {
		goto b
	}
	d = d + 1
	goto f
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	k = 0
	m.StepsLeft = a - 1
	Fn5597(m, f, l1, 476, k, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	goto h
}
func Fn5609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var bi, bX, bY, b8, bj, aF, bZ, b9, b, aG, W, p, b0, X, ca, bk int32
	var bl, bm, bn, bo, i, Y, aH, Z, k, aa, aI, ab, ac, bp, bq, br int32
	var bs, ad, ae, af, ag, bt, bu, bv, bw, ah, ai, aj, ak, bx, by, bz int32
	var al, q, r, d, s, aJ, t, l, u, aK, v, w, x, y, z, A int32
	var B, C, D, E, am, bA, bB, b1, e, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, bC, b2, an, cb, c, aZ, ao, F, b3 int32
	var ap, cc, bD, bE, bF, bG, bH, j, aq, a0, ar, n, as, a1, at, au int32
	var bI, bJ, bK, bL, av, aw, ax, ay, bM, bN, bO, bP, az, aA, aB, aC int32
	var bQ, bR, bS, aD, G, H, f, I, a2, J, o, K, a3, L, N, O int32
	var P, Q, R, S, T, U, V, aE, bT, bU, b4, g, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bV, b5, bW, b6, b7 int32
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = 3
	bY = bi + l2<<(uint(bX)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + base.B2i32(uint32(bY) < uint32(bi)) + int32(uint32(l2)>>29)
	bj = int32(uint32(bi)>>(uint(bX)%32)) & 63
	aF = 64 - bj
	if uint32(aF) <= uint32(l2) {
		bZ = l0 + 24
		if aF == 0 {
		} else {
			base.MemoryCopy(m, bZ+bj, l1, aF)
		}
		b9 = m.G0
		b = b9 - 64
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		X = 0
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if X == 64 {
				break
			}
			ca = *(*int32)(unsafe.Add(a, uint32(bZ+X)))
			*(*int32)(unsafe.Add(a, uint32(b+X))) = ca
			X = X + 4
			continue
			break
		}
		bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bn = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = 3
		Y = base.I32_rotl(bn+((aG^W)&p^aG+b0), i)
		aH = 7
		Z = base.I32_rotl(bl+aG+(Y&(W^p)^W), aH)
		k = 11
		aa = base.I32_rotl(bm+W+(Z&(Y^p)^p), k)
		aI = 19
		ab = base.I32_rotl(bk+p+(aa&(Z^Y)^Y), aI)
		ac = base.I32_rotl(bo+Y+(ab&(aa^Z)^Z), i)
		bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
		br = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ad = base.I32_rotl(Z+bs+(ac&(ab^aa)^aa), aH)
		ae = base.I32_rotl(aa+br+(ad&(ac^ab)^ab), k)
		af = base.I32_rotl(ab+bq+(ae&(ad^ac)^ac), aI)
		ag = base.I32_rotl(ac+bp+(af&(ae^ad)^ad), i)
		bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ah = base.I32_rotl(ad+bw+(ag&(af^ae)^ae), aH)
		ai = base.I32_rotl(ae+bv+(ah&(ag^af)^af), k)
		aj = base.I32_rotl(af+bu+(ai&(ah^ag)^ag), aI)
		ak = base.I32_rotl(ag+bt+(aj&(ai^ah)^ah), i)
		bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
		by = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
		al = base.I32_rotl(ah+bz+(ak&(aj^ai)^ai), aH)
		q = base.I32_rotl(ai+by+(al&(ak^aj)^aj), k)
		r = base.I32_rotl(aj+bx+(q&(al^ak)^ak), aI)
		d = 1518500249
		s = base.I32_rotl(bn+ak+(r&(q|al)|q&al)+d, i)
		aJ = 5
		t = base.I32_rotl(bo+al+(s&(r|q)|r&q)+d, aJ)
		l = 9
		u = base.I32_rotl(bp+q+(t&(s|r)|s&r)+d, l)
		aK = 13
		v = base.I32_rotl(bt+r+(u&(t|s)|t&s)+d, aK)
		w = base.I32_rotl(bl+s+(v&(u|t)|u&t)+d, i)
		x = base.I32_rotl(bs+t+(w&(v|u)|v&u)+d, aJ)
		y = base.I32_rotl(bw+u+(x&(w|v)|w&v)+d, l)
		z = base.I32_rotl(bz+v+(y&(x|w)|x&w)+d, aK)
		A = base.I32_rotl(bm+w+(z&(y|x)|y&x)+d, i)
		B = base.I32_rotl(br+x+(A&(z|y)|z&y)+d, aJ)
		C = base.I32_rotl(bv+y+(B&(A|z)|A&z)+d, l)
		D = base.I32_rotl(by+z+(C&(B|A)|B&A)+d, aK)
		E = base.I32_rotl(bk+A+(D&(C|B)|C&B)+d, i)
		am = base.I32_rotl(bq+B+(E&(D|C)|D&C)+d, aJ)
		bA = base.I32_rotl(bu+C+(am&(E|D)|E&D)+d, l)
		bB = base.I32_rotl(bx+D+(bA&(am|E)|am&E)+d, aK)
		b1 = bB ^ bA
		e = 1859775393
		aL = base.I32_rotl(bn+E+(b1^am)+e, i)
		aM = base.I32_rotl(bp+am+(b1^aL)+e, l)
		aN = base.I32_rotl(bo+bA+(aL^bB^aM)+e, k)
		aO = 15
		aP = base.I32_rotl(bt+bB+(aM^aL^aN)+e, aO)
		aQ = base.I32_rotl(bm+aL+(aN^aM^aP)+e, i)
		aR = base.I32_rotl(bv+aM+(aP^aN^aQ)+e, l)
		aS = base.I32_rotl(br+aN+(aQ^aP^aR)+e, k)
		aT = base.I32_rotl(by+aP+(aR^aQ^aS)+e, aO)
		aU = base.I32_rotl(bl+aQ+(aS^aR^aT)+e, i)
		aV = base.I32_rotl(bw+aR+(aT^aS^aU)+e, l)
		aW = base.I32_rotl(bs+aS+(aU^aT^aV)+e, k)
		aX = base.I32_rotl(bz+aT+(aV^aU^aW)+e, aO)
		aY = base.I32_rotl(bk+aU+(aW^aV^aX)+e, i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = aY + b0
		bC = base.I32_rotl(bu+aV+(aX^aW^aY)+e, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC + aG
		b2 = base.I32_rotl(bq+aW+(aY^aX^bC)+e, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b2 + W
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(bx+aX+(bC^aY^b2)+e, aO) + p
		an = aF
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if uint32(an+63) < uint32(l2) {
				cb = m.G0
				c = cb - 64
				aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
				ap = 0
				for {
					h--
					if h < 0 {
						h = base.StepsOut(m, h)
					}
					if ap == 64 {
						break
					}
					cc = *(*int32)(unsafe.Add(a, uint32(l1+an+ap)))
					*(*int32)(unsafe.Add(a, uint32(c+ap))) = cc
					ap = ap + 4
					continue
					break
				}
				bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
				bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
				bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
				bG = *(*int32)(unsafe.Add(a, uint32(c)))
				bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
				j = 3
				aq = base.I32_rotl(bG+((aZ^ao)&F^aZ+b3), j)
				a0 = 7
				ar = base.I32_rotl(bE+aZ+(aq&(ao^F)^ao), a0)
				n = 11
				as = base.I32_rotl(bF+ao+(ar&(aq^F)^F), n)
				a1 = 19
				at = base.I32_rotl(bD+F+(as&(ar^aq)^aq), a1)
				au = base.I32_rotl(bH+aq+(at&(as^ar)^ar), j)
				bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
				bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
				bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
				bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
				av = base.I32_rotl(ar+bL+(au&(at^as)^as), a0)
				aw = base.I32_rotl(as+bK+(av&(au^at)^at), n)
				ax = base.I32_rotl(at+bJ+(aw&(av^au)^au), a1)
				ay = base.I32_rotl(au+bI+(ax&(aw^av)^av), j)
				bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
				bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
				bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
				bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
				az = base.I32_rotl(av+bP+(ay&(ax^aw)^aw), a0)
				aA = base.I32_rotl(aw+bO+(az&(ay^ax)^ax), n)
				aB = base.I32_rotl(ax+bN+(aA&(az^ay)^ay), a1)
				aC = base.I32_rotl(ay+bM+(aB&(aA^az)^az), j)
				bQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
				bR = *(*int32)(unsafe.Add(a, uint32(c)+56))
				bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
				aD = base.I32_rotl(az+bS+(aC&(aB^aA)^aA), a0)
				G = base.I32_rotl(aA+bR+(aD&(aC^aB)^aB), n)
				H = base.I32_rotl(aB+bQ+(G&(aD^aC)^aC), a1)
				f = 1518500249
				I = base.I32_rotl(bG+aC+(H&(G|aD)|G&aD)+f, j)
				a2 = 5
				J = base.I32_rotl(bH+aD+(I&(H|G)|H&G)+f, a2)
				o = 9
				K = base.I32_rotl(bI+G+(J&(I|H)|I&H)+f, o)
				a3 = 13
				L = base.I32_rotl(bM+H+(K&(J|I)|J&I)+f, a3)
				N = base.I32_rotl(bE+I+(L&(K|J)|K&J)+f, j)
				O = base.I32_rotl(bL+J+(N&(L|K)|L&K)+f, a2)
				P = base.I32_rotl(bP+K+(O&(N|L)|N&L)+f, o)
				Q = base.I32_rotl(bS+L+(P&(O|N)|O&N)+f, a3)
				R = base.I32_rotl(bF+N+(Q&(P|O)|P&O)+f, j)
				S = base.I32_rotl(bK+O+(R&(Q|P)|Q&P)+f, a2)
				T = base.I32_rotl(bO+P+(S&(R|Q)|R&Q)+f, o)
				U = base.I32_rotl(bR+Q+(T&(S|R)|S&R)+f, a3)
				V = base.I32_rotl(bD+R+(U&(T|S)|T&S)+f, j)
				aE = base.I32_rotl(bJ+S+(V&(U|T)|U&T)+f, a2)
				bT = base.I32_rotl(bN+T+(aE&(V|U)|V&U)+f, o)
				bU = base.I32_rotl(bQ+U+(bT&(aE|V)|aE&V)+f, a3)
				b4 = bU ^ bT
				g = 1859775393
				a4 = base.I32_rotl(bG+V+(b4^aE)+g, j)
				a5 = base.I32_rotl(bI+aE+(b4^a4)+g, o)
				a6 = base.I32_rotl(bH+bT+(a4^bU^a5)+g, n)
				a7 = 15
				a8 = base.I32_rotl(bM+bU+(a5^a4^a6)+g, a7)
				a9 = base.I32_rotl(bF+a4+(a6^a5^a8)+g, j)
				ba = base.I32_rotl(bO+a5+(a8^a6^a9)+g, o)
				bb = base.I32_rotl(bK+a6+(a9^a8^ba)+g, n)
				bc = base.I32_rotl(bR+a8+(ba^a9^bb)+g, a7)
				bd = base.I32_rotl(bE+a9+(bb^ba^bc)+g, j)
				be = base.I32_rotl(bP+ba+(bc^bb^bd)+g, o)
				bf = base.I32_rotl(bL+bb+(bd^bc^be)+g, n)
				bg = base.I32_rotl(bS+bc+(be^bd^bf)+g, a7)
				bh = base.I32_rotl(bD+bd+(bf^be^bg)+g, j)
				*(*int32)(unsafe.Add(a, uint32(l0))) = bh + b3
				bV = base.I32_rotl(bN+be+(bg^bf^bh)+g, o)
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV + aZ
				b5 = base.I32_rotl(bJ+bf+(bh^bg^bV)+g, n)
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5 + ao
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(bQ+bg+(bV^bh^b5)+g, a7) + F
				an = an + 64
				continue
			}
			break
			break
		}
		bW = an
		b6 = 0
	} else {
		bW = 0
		b6 = bj
	}
	b7 = l2 - bW
	if b7 == 0 {
	} else {
		base.MemoryCopy(m, l0+b6+24, l1+bW, b7)
	}
	m.StepsLeft = h
	return
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 40
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5620(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5620(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 40
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5620(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5620(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn5627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l int64
	var f, d, i, c, j, g, k int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	h = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = h
	f = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(e) <= uint64(h) {
	} else {
		l = *(*int64)(unsafe.Add(b, uint32(l0)+72))
		*(*int64)(unsafe.Add(b, uint32(l0)+72)) = l + 1
	}
	d = 128 - f
	if uint32(d) <= uint32(l2) {
		i = l0 + 80
		if d == 0 {
		} else {
			base.MemoryCopy(m, i+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5628(m, l0, i)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+127) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5628(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 128
				continue
			}
			break
			break
		}
		j = 0
		g = c
	} else {
		j = f
		g = 0
	}
	k = l2 - g
	if k == 0 {
	} else {
		base.MemoryCopy(m, l0+j+80, l1+g, k)
	}
	m.StepsLeft = a
	return
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l int64
	var f, d, i, c, j, g, k int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	h = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = h
	f = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(e) <= uint64(h) {
	} else {
		l = *(*int64)(unsafe.Add(b, uint32(l0)+72))
		*(*int64)(unsafe.Add(b, uint32(l0)+72)) = l + 1
	}
	d = 128 - f
	if uint32(d) <= uint32(l2) {
		i = l0 + 80
		if d == 0 {
		} else {
			base.MemoryCopy(m, i+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5628(m, l0, i)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+127) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5628(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 128
				continue
			}
			break
			break
		}
		j = 0
		g = c
	} else {
		j = f
		g = 0
	}
	k = l2 - g
	if k == 0 {
	} else {
		base.MemoryCopy(m, l0+j+80, l1+g, k)
	}
	m.StepsLeft = a
	return
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 24
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5671(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5671(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+24, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn5675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 28
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5676(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5676(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn5679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 40
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5680(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5680(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(d) <= uint32(l2) {
		j = l0 + 48
		if d == 0 {
		} else {
			base.MemoryCopy(m, j+f, l1, d)
		}
		m.StepsLeft = a - 1
		Fn5684(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(c+63) < uint32(l2) {
				m.StepsLeft = a - 1
				Fn5684(m, l0, l1+c)
				b = m.M
				a = m.StepsLeft
				c = c + 64
				continue
			}
			break
			break
		}
		g = c
		k = 0
	} else {
		g = 0
		k = f
	}
	l = l2 - g
	if l == 0 {
	} else {
		base.MemoryCopy(m, l0+k+48, l1+g, l)
	}
	m.StepsLeft = a
	return
}
func Fn5748(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, d, c, g, v, e, Q, R, S, T, U, V, W, X int32
	var f, Y, w, n, Z, x, o, aa, y, p, ab, z, q, ac, A, r int32
	var ad, B, C, ae, s, D, af, E, F, i, ag, t, ah, ai, h, G int32
	var H, aj, I, J, j, K, ak int32
	var L, N, O, P int64
	if l1 == 0 {
		goto i
	}
	k = 8508175
	l = 4
	u = 0
	d = 5381
	c = u
	g = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + g
	if uint32(v) < 8 {
		goto k
	}
	e = 33
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	d = (((((((d*e+Q)*e+R)*e+S)*e+T)*e+U)*e+V)*e+W)*e + X
	c = c + 8
	g = g + -8
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	m.StepsLeft = b
	return
i:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto a
l:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto a
m:
	if h == 0 {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G != 10 {
		I = h
		J = G
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = aj
n:
	if J&255 != 4 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto a
k:
	f = k - g
	switch v {
	default:
		s = d
	case 1:
		goto p
	case 2:
		A = d
		r = f
		goto c
	case 3:
		goto q
	case 4:
		y = d
		p = f
		goto d
	case 5:
		goto r
	case 6:
		w = d
		n = f
		goto e
	case 7:
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = D + (af|s)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		goto v
	}
	h = 0
w:
	goto m
f:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	s = B*33 + ae
	goto t
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	B = A*33 + ad
	C = r + 1
	goto f
g:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	A = z*33 + ac
	r = q + 1
	goto c
d:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	z = y*33 + ab
	q = p + 1
	goto g
h:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = x*33 + aa
	p = o + 1
	goto d
e:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	x = w*33 + Z
	o = n + 1
	goto h
s:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	w = d*33 + Y
	n = k - g + 1
	goto e
p:
	B = d
	C = f
	goto f
q:
	z = d
	q = f
	goto g
r:
	x = d
	o = f
	goto h
v:
	i = D + F
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ah != l {
		goto b
	}
	m.StepsLeft = b - 1
	ai = Fn7207(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		h = i
		goto w
	}
b:
	E = i + 12
	goto u
o:
	K = 0
	m.StepsLeft = b - 1
	Fn6840(m, K, 8192, 8555872, K)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn5750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, v, b, e, i, f, j, r, w, x, g, ah, ai, aj, y, ak int32
	var z, s, al, A, B, t, am, u, C, D, E, F, G, H, I, J int32
	var K, L, h, N, c, k, O, l, n, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, o, ab, d, p, q, ac, ad, ae int32
	var af int64
	ag = m.G0
	v = 16
	b = ag - v
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	e = l1 + v
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = x & 15
	switch g {
	default:
		F = w
		G = f
		H = j
		I = r
	case 1, 2, 3, 4:
		goto d
	case 5, 6, 7, 8:
		goto e
	case 9, 10, 11, 12:
		goto f
	case 13, 14, 15:
		goto g
	}
h:
	J = H ^ i
	K = I ^ i
	L = G ^ i
	h = J + K + L + (F ^ i)
	N = h + K
	c = 16
	k = -2048144789
	O = (int32(uint32(N)>>(uint(c)%32)) ^ N) * k
	l = 13
	n = -1028477387
	P = (int32(uint32(O)>>(uint(l)%32)) ^ O) * n
	Q = int32(uint32(P)>>(uint(c)%32)) ^ P
	R = (int32(uint32(h)>>(uint(c)%32)) ^ h) * k
	S = (int32(uint32(R)>>(uint(l)%32)) ^ R) * n
	T = h + J
	U = (int32(uint32(T)>>(uint(c)%32)) ^ T) * k
	V = (int32(uint32(U)>>(uint(l)%32)) ^ U) * n
	W = int32(uint32(V)>>(uint(c)%32)) ^ V
	X = h + L
	Y = (int32(uint32(X)>>(uint(c)%32)) ^ X) * k
	Z = (int32(uint32(Y)>>(uint(l)%32)) ^ Y) * n
	aa = int32(uint32(Z)>>(uint(c)%32)) ^ Z
	o = Q + (int32(uint32(S)>>(uint(c)%32)) ^ S) + W + aa
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + Q
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	d = 16711935
	p = 8
	q = 24
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotr(ab&d, p) | base.I32_rotr(ab, q)&d
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotr(ac&d, p) | base.I32_rotr(ac, q)&d
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotr(ad&d, p) | base.I32_rotr(ad, q)&d
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(ae&d, p) | base.I32_rotr(ae, q)&d
	m.G0 = b + 16
	return
a:
	F = (int32(uint32(u*597399067)>>17)|u*-888307712)*-1425107063 ^ w
	G = C
	H = D
	I = E
	goto h
b:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	u = am
	C = A
	D = B
	E = (int32(uint32(t*-1425107063)>>16)|t*-1752629248)*951274213 ^ r
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = z
	B = (int32(uint32(s*951274213)>>15)|s*-1781923840)*-1578923117 ^ j
	t = al
	goto b
g:
	y = int32(uint32(x) >> (uint(128-g<<3) % 32))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = (int32(uint32(y*-1578923117)>>14)|y*776732672)*597399067 ^ f
	s = ak
	goto c
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = f
	s = int32(uint32(aj) >> (uint(96-g<<3) % 32))
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = f
	B = j
	t = int32(uint32(ai) >> (uint(64-g<<3) % 32))
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(uint32(ah) >> (uint(32-g<<3) % 32))
	C = f
	D = j
	E = r
	goto a
}
func Fn5752(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, t, d, c, g, u, e, Q, R, S, T, U, V, W, X int32
	var f, Y, v, l, Z, w, n, aa, x, o, ab, y, p, ac, z, q int32
	var ad, A, B, ae, r, C, af, D, E, i, ag, s, ah, ai, h, F int32
	var G, aj, H, I, J, ak int32
	var K, L, N, O, P int64
	if l1 == 0 {
		goto i
	}
	j = 8508175
	k = 4
	t = 0
	d = 5381
	c = t
	g = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = k + g
	if uint32(u) < 8 {
		goto k
	}
	e = 33
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	d = (((((((d*e+Q)*e+R)*e+S)*e+T)*e+U)*e+V)*e+W)*e + X
	c = c + 8
	g = g + -8
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	m.StepsLeft = b
	return
i:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto a
l:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto a
m:
	if h == 0 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F != 10 {
		H = h
		I = F
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	I = aj
n:
	if I&255 != 4 {
		goto o
	}
	K = int64(*(*int32)(unsafe.Add(a, uint32(H))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto a
k:
	f = j - g
	switch u {
	default:
		r = d
	case 1:
		goto p
	case 2:
		z = d
		q = f
		goto c
	case 3:
		goto q
	case 4:
		x = d
		o = f
		goto d
	case 5:
		goto r
	case 6:
		v = d
		l = f
		goto e
	case 7:
		goto s
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = C + (af|r)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != -1 {
		goto v
	}
	h = 0
w:
	goto m
f:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	r = A*33 + ae
	goto t
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	A = z*33 + ad
	B = q + 1
	goto f
g:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	z = y*33 + ac
	q = p + 1
	goto c
d:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = x*33 + ab
	p = o + 1
	goto g
h:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	x = w*33 + aa
	o = n + 1
	goto d
e:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	w = v*33 + Z
	n = l + 1
	goto h
s:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	v = d*33 + Y
	l = j - g + 1
	goto e
p:
	A = d
	B = f
	goto f
q:
	y = d
	p = f
	goto g
r:
	w = d
	n = f
	goto h
v:
	i = C + E
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != r|-2147483648 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ah != k {
		goto b
	}
	m.StepsLeft = b - 1
	ai = Fn7207(m, s+16, j, k)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		h = i
		goto w
	}
b:
	D = i + 12
	goto u
o:
	J = 0
	m.StepsLeft = b - 1
	Fn6840(m, J, 8192, 8555872, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn5762(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, k, l, v, d, c, g, w, e, Q, R, S, T, U, V, W int32
	var X, f, Y, x, n, Z, y, o, aa, z, p, ab, A, q, ac, B int32
	var r, ad, C, D, ae, s, E, af, F, G, i, ag, t, ah, ai, h int32
	var H, I, aj, J, K, L, ak, N, O int32
	var P, j int64
	u = 0
	base.MemoryFill(m, l0, u, int32(88))
	if l1 == u {
		goto b
	}
	k = 8508175
	l = 4
	v = 0
	d = 5381
	c = v
	g = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = l + g
	if uint32(w) < 8 {
		goto k
	}
	e = 33
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	d = (((((((d*e+Q)*e+R)*e+S)*e+T)*e+U)*e+V)*e+W)*e + X
	c = c + 8
	g = g + -8
	goto j
l:
	j = int64(*(*int32)(unsafe.Add(a, uint32(J))))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j + 7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j + -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j + 6983438078262162902
	O = 40
	base.MemoryFill(m, l0+O, int32(0), O)
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7046029288634856825
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	N = 40
	base.MemoryFill(m, l0+N, int32(0), N)
	m.StepsLeft = b
	return
c:
	L = 0
	m.StepsLeft = b - 1
	Fn6840(m, L, 8192, 8555872, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto m
	}
	goto b
n:
	if h == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H != 10 {
		J = h
		K = H
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	J = I + 8
	K = aj
o:
	if K&255 == 4 {
		goto l
	}
	goto c
k:
	f = k - g
	switch w {
	default:
		s = d
	case 1:
		goto p
	case 2:
		B = d
		r = f
		goto d
	case 3:
		goto q
	case 4:
		z = d
		p = f
		goto e
	case 5:
		goto r
	case 6:
		x = d
		n = f
		goto f
	case 7:
		goto s
	}
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = E + (af|s)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != -1 {
		goto v
	}
	h = 0
w:
	goto n
g:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	s = C*33 + ae
	goto t
d:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = B*33 + ad
	D = r + 1
	goto g
h:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = A*33 + ac
	r = q + 1
	goto d
e:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = z*33 + ab
	q = p + 1
	goto h
i:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = y*33 + aa
	p = o + 1
	goto e
f:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = x*33 + Z
	o = n + 1
	goto i
s:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	x = d*33 + Y
	n = k - g + 1
	goto f
p:
	C = d
	D = f
	goto g
q:
	A = d
	q = f
	goto h
r:
	y = d
	o = f
	goto i
v:
	i = E + G
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != s|-2147483648 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ah != l {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn7207(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		h = i
		goto w
	}
a:
	F = i + 12
	goto u
m:
	m.StepsLeft = b
	return
}
func Fn5780(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != b)
	c = l3 + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(c) >> 3)
	return
}
func Fn5845(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn3462(m, h, 8526769, c)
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
	n = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if s != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8470010, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5850(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, d, J, l, n, K, o, p, q, L, N, O int32
	var P, r, f, Q, e, R, s, t, S, u, v, w, T, U, V, W int32
	var x, g, X, y, z, A, Y, B, h, i, j, k, Z, aa, C, D int32
	var E int32
	F = m.G0
	c = F - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	H = Fn3462(m, G, 8388922, c+32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 6 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		o = d
		p = l
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = K
i:
	q = p & 255
	switch q {
	case 0:
		r = 8464064
		goto e
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	P = Fn3416(m, q)
	a = m.M
	b = m.StepsLeft
	f = P
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458788, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 6 {
		goto m
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s != 10 {
		u = e
		v = s
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = S
n:
	w = v & 255
	switch w {
	case 0:
		x = 8464064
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
	W = Fn3416(m, w)
	a = m.M
	b = m.StepsLeft
	g = W
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn3432(m, 2, 8458788, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	f = r
	goto c
k:
	r = 8477836
	goto e
j:
	f = 8481809
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f = O + 16
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != Y {
		D = -1
		goto g
	}
	B = 16
	h = y + B
	i = z + B
	j = 0
	k = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		D = j
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = 1
	h = h + C
	i = i + C
	j = j | (Z^aa)&255
	k = k + -1
	goto r
f:
	g = x
	goto d
p:
	x = 8477836
	goto f
o:
	g = 8481809
	goto d
q:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = V + 16
	goto d
s:
	if D != 0 {
		goto t
	}
	E = 3
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
g:
	goto s
t:
	E = 2
	goto u
}
func Fn5943(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn3462(m, i, 8526769, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	f = d + -32
	g = d + -12
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = 2
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(d+-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	r = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn5990(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, e, f, o, p, g, q, r, s, h, i, t int32
	var d, u int32
	var v int64
	j = m.G0
	c = j - 16
	m.G0 = c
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
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(n+-16)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, _consts[14]))
	if f == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	p = *(*int32)(unsafe.Add(b, _consts[176]))
	if o == p {
		goto b
	}
e:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8408976, g)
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
	r = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	i = h + 4
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+t<<3) <= uint32(d) {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = v
	m.StepsLeft = a - 1
	Fn5988(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = d + 8
	goto f
}
func Fn6013(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[176]))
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+-5))))
	if q&32 == 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
g:
	s = *(*int64)(unsafe.Add(a, uint32(g+-12)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn5966(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6015(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[176]))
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+-5))))
	if q&32 != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
g:
	s = *(*int64)(unsafe.Add(a, uint32(g+-12)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn5966(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6086(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn3462(m, v, 8449599, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(y+-16)))
	if d != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[176]))
	if z == A {
		goto b
	}
e:
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8408976, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if e == d {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if E&1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if l != 0 {
		goto h
	}
	s = 0
i:
	if s == 0 {
		t = 2
		goto j
	}
f:
	t = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
a:
	s = g
	goto i
g:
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
		goto a
	}
	if f != 0 {
		q = f
		goto k
	}
	g = r
	goto a
h:
	n = l + 1
	h = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = n + -1
	o = 0
	p = base.B2i32(i != o)
	if i == o {
		g = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+284))
	G = *(*int32)(unsafe.Add(a, uint32(F+h)))
	if G != d {
		n = i
		h = h + 4
		goto l
	}
	g = p
	goto a
}
func Fn6088(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, e, i, j, f, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = u, w
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[176]))
	if i == j {
		goto a
	}
e:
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
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if p == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q&32 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 16
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	u = Fn3405(m, t, s, 8436808, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	w = Fn3473(m, l1, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6107(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, w, c, j, x, y, k, z, A, l, d, B, n, o, g int32
	var h, p, q, C, D, r, e, s, f, t, i int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = a
	return
d:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(w+-16)))
	if c != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, _consts[14]))
	if j == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)+16))
	y = *(*int32)(unsafe.Add(b, _consts[176]))
	if x == y {
		goto b
	}
g:
	k = 0
	m.StepsLeft = a - 1
	Fn5351(m, k, 8408976, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if A&83 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+252))
	if l == 0 {
		goto h
	}
	if l != 59 {
		i = 3
		goto c
	}
h:
	d = *(*int32)(unsafe.Add(b, _consts[177]))
	if c == d {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if B&1 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+268))
	if n != 0 {
		goto k
	}
	t = 0
l:
	if t == 0 {
		i = 2
		goto c
	}
i:
	i = 3
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	goto b
a:
	t = f
	goto l
j:
	r = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(e == d)
	if e == d {
		f = s
		goto a
	}
	if e != 0 {
		r = e
		goto m
	}
	f = s
	goto a
k:
	o = n + 1
	g = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = o + -1
	p = 0
	q = base.B2i32(h != p)
	if h == p {
		f = q
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+284))
	D = *(*int32)(unsafe.Add(b, uint32(C+g)))
	if D != d {
		o = h
		g = g + 4
		goto n
	}
	f = q
	goto a
}
func Fn6149(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(k+-16)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[176]))
	if l == n {
		goto a
	}
e:
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8408976, g)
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
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p&33554431 != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
g:
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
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
func Fn6162(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.StepsLeft = b
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(F+-16)))
	if o != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[176]))
	if G == H {
		goto d
	}
g:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto h
	}
	e = c - c
i:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e == B {
		goto j
	}
	base.MemoryCopy(m, C, c, e)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	goto d
b:
	e = f - c
	goto i
a:
	s = d + -5
	t = d + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
	goto b
h:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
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
func Fn6163(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.StepsLeft = b
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(F+-16)))
	if o != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[176]))
	if G == H {
		goto d
	}
g:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		m.StepsLeft = b
		return
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto h
	}
	e = c - c
i:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e == B {
		goto j
	}
	base.MemoryCopy(m, C, c, e)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	goto d
b:
	e = f - c
	goto i
a:
	s = d + -5
	t = d + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
	goto b
h:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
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
func Fn6167(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, e, f, l, n, g, o, p, q, h, r, s, c, d int32
	var t, u, v, w int32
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
b:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(k+-16)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, _consts[14]))
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+16))
	n = *(*int32)(unsafe.Add(b, _consts[176]))
	if l == n {
		goto b
	}
e:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8408976, g)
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
	h = *(*int32)(unsafe.Add(b, _consts[178]))
	r = *(*int32)(unsafe.Add(b, uint32(h)+20))
	s = *(*int32)(unsafe.Add(b, uint32(h)+16))
	c = s
	d = r * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(c+20)))
	m.StepsLeft = a - 1
	Fn6168(m, u, v, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	c = c + 24
	d = d + -24
	goto f
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, f, H, s, t, u, i, v, j, e, k, l, n, I, J, w int32
	var x, y, g, h, K, L, N, z, d, O, A, B, C, o, p, q int32
	var P, Q, D, E, F, r, R, c, S, T, U, V, W, X, Y, Z int32
	_, _ = U, Y
	G = m.G0
	f = G - 16
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if H != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	i = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if v == i {
		g = u
		h = i
		goto b
	}
	j = t + 1
	e = u
	k = v
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k & 255
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n != 0 {
		goto g
	}
	g = e
	h = l
b:
	m.StepsLeft = a - 1
	K = Fn7086(m, h)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	N = Fn7086(m, L)
	b = m.M
	a = m.StepsLeft
	if K-N != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(z)+12))
	O = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != O {
		c = l1
		goto c
	}
	A = 16
	B = z + A
	C = l1 + A
	if B != C {
		goto h
	}
	r = 0
d:
	if r != 0 {
		c = l1
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = R
c:
	if l4 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn5906(m, l0, f)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	U = Fn5226(m, T, c, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto e
	}
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return
j:
	g = x
	h = i
	goto b
g:
	if k&255 == n {
		goto k
	}
	m.StepsLeft = a - 1
	I = Fn7086(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn7086(m, n)
	b = m.M
	a = m.StepsLeft
	if I != J {
		g = e
		h = l
		goto b
	}
k:
	w = 1
	x = e + w
	y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if y != 0 {
		j = j + w
		e = x
		k = y
		goto f
	}
	goto j
h:
	o = B
	p = C
	q = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	D = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[127]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[127]))))
	if E == F {
		o = o + D
		p = p + D
		q = q + -1
		goto l
	}
	r = E - F
	goto d
m:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
i:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if W&64 != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = X + 1
n:
	m.StepsLeft = a - 1
	Y = Fn3492(m, l2, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
}
func Fn6169(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, e, f, l, n, g, o, p, q, h, r, s, c, d int32
	var t, u, v, w int32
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
b:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(k+-16)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, _consts[14]))
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+16))
	n = *(*int32)(unsafe.Add(b, _consts[176]))
	if l == n {
		goto b
	}
e:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8408976, g)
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
	h = *(*int32)(unsafe.Add(b, _consts[178]))
	r = *(*int32)(unsafe.Add(b, uint32(h)+20))
	s = *(*int32)(unsafe.Add(b, uint32(h)+16))
	c = s
	d = r * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(c+20)))
	m.StepsLeft = a - 1
	Fn6168(m, u, v, l1, e, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	c = c + 24
	d = d + -24
	goto f
}
func Fn6176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.StepsLeft = b
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(F+-16)))
	if o != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[176]))
	if G == H {
		goto d
	}
g:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto h
	}
	e = c - c
i:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e == B {
		goto j
	}
	base.MemoryCopy(m, C, c, e)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	goto d
b:
	e = f - c
	goto i
a:
	s = d + -5
	t = d + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
	goto b
h:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 0 {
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
func Fn6193(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn3462(m, z, 8523688, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(C+-16)))
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	if o == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[176]))
	if D == E {
		goto a
	}
g:
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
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
	q = n + 128
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		g = r
		goto h
	}
	m.StepsLeft = b - 1
	G = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if s == -1 {
		goto d
	}
	i = h + s
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == c {
		k = i
		goto e
	}
	e = i
	f = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != g {
		goto b
	}
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn7207(m, f+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto e
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto d
	}
	j = h + v
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != c {
		e = j
		f = w
		goto i
	}
	k = j
e:
	l = k
j:
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O&64 != 0 {
		goto k
	}
	x = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto a
d:
	l = 0
	goto j
k:
	x = 3
	goto l
}
func Fn6195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, o, d, p, f, g, q, r, h, i, s, c, t int32
	var u, j int32
	_ = n
	k = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if k != 0 {
		e = 11255640
	} else {
		e = 11255636
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	n = Fn3473(m, l3, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = p
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1
	g = 6
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&64 != 0 {
		h = g
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		j = g
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
		j = 262
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = j
	m.StepsLeft = b
	return
}
func Fn6207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, h, o, p, q, i, f, d, g, r, e, s int32
	var t int32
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
		goto a
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l+-32)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch n {
	case 0, 3:
		goto b
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[179]))
	if p == c {
		i = l0
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+180))
	i = q
e:
	f = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		f = d
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		f = d
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+100))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8502443, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, d, s, h, i, j, t, f, k int32
	var u, e, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	o = Fn3462(m, n, 8389030, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn6235(m, g, q, r, g, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&65280 == 0 {
		e = d
		goto c
	}
	if h&255 != 10 {
		f = d
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if t == 0 {
		e = j
		goto c
	}
	f = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	e = f
c:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6254(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, e, l, n, f, g, o, p, h, i, q, r int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	l = Fn3462(m, e, 8533507, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 3 {
		h = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(f+-8))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = p
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn6255(m, l0+16, f+-64, q, i, base.B2i32(h == 1))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, u, d, v, w, x, y, z, l, A, e, c, B, n, o, j int32
	var k, p, q, C, D, r, f, s, g, t, E, F, G, H, I, J int32
	var h int32
	_, _ = w, H
	i = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(b, uint32(l1)+240))
	m.StepsLeft = a - 1
	w = Fn349(m, l2, l1, v, 8437376, 11, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, _consts[14]))
	if y != 0 {
		h = -1
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if z != 8 {
		goto d
	}
	l = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(A)+16))
	c = *(*int32)(unsafe.Add(b, _consts[177]))
	if e == c {
		h = l
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)+268))
	if n != 0 {
		goto f
	}
	t = 0
g:
	if t != 0 {
		h = l
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = E + 16
	F = 0
	G = *(*int32)(unsafe.Add(b, _consts[181]))
	m.StepsLeft = a - 1
	H = Fn3405(m, G, F, 8489239, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	h = -1
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
a:
	t = g
	goto g
e:
	r = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto a
	}
	if f != 0 {
		r = f
		goto h
	}
	g = s
	goto a
f:
	o = n + 1
	j = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = o + -1
	p = 0
	q = base.B2i32(k != p)
	if k == p {
		g = q
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+284))
	D = *(*int32)(unsafe.Add(b, uint32(C+j)))
	if D != c {
		o = k
		j = j + 4
		goto i
	}
	g = q
	goto a
}
func Fn6322(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, s, t, c, u, j, k, l, v int32
	var e, n, w, d, x int32
	var y int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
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
a:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f+-84)))
	i = *(*int32)(unsafe.Add(a, uint32(g+r*40)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto b
	}
	if j&255 != 10 {
		e = c
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if v == 0 {
		d = l
		goto b
	}
	e = l
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
e:
	m.StepsLeft = b
	return
}
func Fn6340(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn3462(m, k, 8523688, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	f = j + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6351(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if p != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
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
	h = d + -112
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r == 0 {
		goto e
	}
	e = d + -120
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 != 10 {
		f = e
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
f:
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
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn6357(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if p != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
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
	h = d + -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r == 0 {
		goto e
	}
	e = d + -72
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 != 10 {
		f = e
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
f:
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
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn6358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if p != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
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
	h = d + -80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r == 0 {
		goto e
	}
	e = d + -88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 != 10 {
		f = e
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
f:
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
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn6362(m *base.Module, l0 int32, l1 int32) {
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
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn6354(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	d = 0
	m.StepsLeft = a - 1
	k = Fn349(m, i, j, d, 8402196, 6, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn5140(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[14]))
	if r == 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6355(m, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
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
	goto d
f:
	s = *(*int32)(unsafe.Add(b, _consts[14]))
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6368(m *base.Module, l0 int32, l1 int32) {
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
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if k != -1 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8507004, f)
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
	n = *(*int32)(unsafe.Add(b, uint32(d+-120)))
	o = *(*int32)(unsafe.Add(b, uint32(d+-104)))
	e = 0
	m.StepsLeft = a - 1
	p = Fn349(m, n, o, e, 8459861, 11, c, e, e, e)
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
	Fn3539(m, d+-40, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	v = Fn3474(m, l1, u, 2, c, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6407(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if p != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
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
	h = d + -24
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r == 0 {
		goto e
	}
	e = d + -32
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 != 10 {
		f = e
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
f:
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
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn6413(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, p, g, q, h, r, s, c, t, i, j, k, u, e int32
	var l, v, d, w int32
	var x int64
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
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f+-48)))
	if p != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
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
d:
	h = *(*int32)(unsafe.Add(a, uint32(f+-96)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto b
	}
	if i&255 != 10 {
		e = c
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	e = k
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = e
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
e:
	m.StepsLeft = b
	return
}
func Fn6426(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, g, q, r, s, h, t, e, i, j, k, u, f int32
	var l, v, d, w int32
	var x int64
	_ = r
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
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if p != -1 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8507004, g)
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
d:
	m.StepsLeft = b - 1
	r = Fn6354(m, c+-120, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = c + -80
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t == 0 {
		goto e
	}
	e = c + -88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		d = e
		goto b
	}
	if i&255 != 10 {
		f = e
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	f = k
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = f
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn6434(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	if n != 0 {
		e = f
		goto b
	}
	if d == 0 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	if q != 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn3496(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn5240(m, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, d, f, s, g, t, h, c, u, v, w, x, y, i, j int32
	var k, l, n, o, z, A, B, p, C, D, q, E int32
	e = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == f {
		goto c
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	k = h
	l = e
	n = f
	o = h
d:
	m.StepsLeft = b - 1
	Fn3421(m, n, l, 0, k, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 7 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	q = B + 24
g:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
c:
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u + -7 {
	case 0:
		i = 1
		goto h
	case 1:
		goto i
	default:
	}
	i = 0
h:
	j = i
j:
	if j != 0 {
		goto e
	}
	k = 10
	l = 1
	n = 9
	o = c
	goto d
a:
	m.StepsLeft = b
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	y = Fn5172(m, w, x)
	a = m.M
	b = m.StepsLeft
	j = y
	goto j
f:
	p = d + 12
	m.StepsLeft = b - 1
	C = Fn6432(m, c, 3321, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	q = p
	goto g
}
func Fn6445(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, l, g, d, h, n, i, o, p int32
	m.StepsLeft = a - 1
	Fn6315(m, l0+-88)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = -32
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != -8 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	i = n + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
a:
	e = e + 4
	goto d
g:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6476(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, C, c, d, D, E, F, G, p, H, e, I, h, J, i, K int32
	var j, L, k, f, q, r, s, t, l, u, v, w, n, x, y, N int32
	var g, z, O, P, A, Q, R, B int32
	o = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	E = Fn3462(m, D, 8411084, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == -1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	if G != 0 {
		goto e
	}
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8499515, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	e = d + -4104
	if e&3 == 0 {
		f = e
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))))
	if I != 0 {
		goto f
	}
	z = e - e
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	A = Fn1434(m, e, z, O, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if R&64 != 0 {
		goto h
	}
	B = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto d
b:
	z = g - e
	goto g
a:
	q = f + -5
	r = f + -4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	t = q + s
	l = r + s
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = l
		goto j
	}
	w = t
	n = l
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		w = y
		n = n + x
		goto k
	}
	g = y
	goto b
f:
	h = d + -4103
	if h&3 == 0 {
		f = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))))
	if J == 0 {
		g = h
		goto b
	}
	i = d + -4102
	if i&3 == 0 {
		f = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))))
	if K == 0 {
		g = i
		goto b
	}
	j = d + -4101
	if j&3 == 0 {
		f = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))))
	if L == 0 {
		g = j
		goto b
	}
	k = d + -4100
	if k&3 != 0 {
		g = k
		goto b
	}
	f = k
	goto a
h:
	B = 6
	goto i
}
func Fn6481(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, e, j, g, k, l, d, n, o, p, q, f, r, s int32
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
		goto a
	}
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c + -4168
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	g = j & 240
	if g == 0 {
		goto d
	}
	if g != 32 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn6479(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
d:
	m.StepsLeft = b - 1
	p = Fn6479(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn6482(m, f, e, f, f, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, h, f, p, i, q, r, s, e, g, t, j, k, u int32
	var v, w, x, y, l, z, A, B, c, C, D int32
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n = Fn6548(m, l0, l5, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	m.StepsLeft = b
	return -1
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	u = Fn5426(m, j+16, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if w == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+56)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	l = Fn2902(m, y, l1, l2, l3, k, u)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto h
	}
	m.StepsLeft = b - 1
	A = Fn2903(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	if l4 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
i:
	m.StepsLeft = b
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto j
	}
	g = 1
c:
	if g == 0 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t&4 != 0 {
		goto d
	}
k:
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = 9
	if p&i != i {
		e = f
		goto b
	}
	switch h + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		e = f
	}
b:
	g = e
	goto c
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if r != 13 {
		e = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	e = base.B2i32(s == 10)
	goto b
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	g = base.B2i32(q == 10)
	goto c
}
func Fn6560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, e, f, o, g, p, d, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn3462(m, k, 8466404, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	if e != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8499515, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < g {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	d = Fn2931(m, e, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto b
e:
	h = 6
	goto f
}
func Fn6580(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, i, d, k, l, n, e, o, p, f, q, r, s, g, t int32
	var h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	i = j & 240
	if i == 0 {
		goto d
	}
	if i != 32 {
		goto e
	}
	d = l0 + 72
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if k != 0 {
		h = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6479(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if o&64 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 6
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return h
e:
	h = l0 + 48
	goto a
d:
	f = l0 + 72
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if q != 0 {
		h = f
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6479(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn6482(m, g, c, g, g, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return f
	}
b:
	m.StepsLeft = a
	return 0
f:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = p + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 262
	m.StepsLeft = a
	return d
}
func Fn6581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, d, D, i, E, j, F, k, G, n, e, q, r, s, t int32
	var o, u, v, w, p, x, y, H, g, f, h, I, z, A, J, K int32
	var L, l, N, O, B int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C&3840 != 256 {
		goto d
	}
	d = c + 64
	if d&3 == 0 {
		e = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 0 {
		goto e
	}
	f = d - d
f:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	z = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	A = h + 16
	if f == z {
		goto g
	}
	base.MemoryCopy(m, A, d, f)
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(J)
h:
	B = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
j:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	K = Fn6479(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K == -1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if N&64 != 0 {
		B = 6
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	goto h
b:
	f = g - d
	goto f
a:
	q = e + -5
	r = e + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	t = q + s
	o = r + s
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = o
		goto k
	}
	w = t
	p = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 0 {
		w = y
		p = p + x
		goto l
	}
	g = y
	goto b
e:
	i = c + 65
	if i&3 == 0 {
		e = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E == 0 {
		g = i
		goto b
	}
	j = c + 66
	if j&3 == 0 {
		e = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F == 0 {
		g = j
		goto b
	}
	k = c + 67
	if k&3 == 0 {
		e = k
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G == 0 {
		g = k
		goto b
	}
	n = c + 68
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
	goto a
c:
	m.StepsLeft = b
	return
}
func Fn6704(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, d, s, g, h, i, t, f, j, u int32
	var e, v, k int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	o = Fn3462(m, n, 8389030, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn6705(m, q+-16, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 != 10 {
		f = d
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		e = i
		goto b
	}
	f = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	e = f
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	k = v
	goto e
}
func Fn6709(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, e, l, n, o, p, q, r, c, s, d, t int32
	var f, u, v, w int32
	_ = p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = h
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < uint32(l) {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[189]))
	m.StepsLeft = b - 1
	p = Fn3385(m, o, 8490948, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	i = Fn6703(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	if k != 0 {
		goto b
	}
	e = i
	goto d
a:
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r + e<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn6752(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, f, p, q, g, r, c, s, t, u, v, h, i, j int32
	var w, e, k, x, d, y int32
	var z int64
	_ = u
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o + -16
	m.StepsLeft = b - 1
	p = Fn6733(m, f, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if r == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto f
	}
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	u = Fn3385(m, t, 8447742, s)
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
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto c
	}
	if h&255 != 10 {
		e = c
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if w == 0 {
		d = j
		goto c
	}
	e = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	d = e
c:
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	goto b
}
func Fn6828(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, p, F, k, G, q, H, c, I, h, J, i, K, r, j int32
	var L, l, d, s, t, u, v, n, w, x, y, o, z, A, N, f int32
	var e, g, O, B, C, P int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	p = Fn6825(m, l0+16)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if p == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(p)))
	if 255 < k {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(k&255<<2)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	q = k + -260
	if 151 < uint32(q) {
		c = 0
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[191])))
	c = H
g:
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I != 0 {
		goto h
	}
	e = c - c
i:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	B = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	C = g + 16
	if e == B {
		goto j
	}
	base.MemoryCopy(m, C, c, e)
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(C+e))) = uint8(P)
	goto d
b:
	e = f - c
	goto i
a:
	s = d + -5
	t = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(b, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto k
	}
	y = v
	o = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if N != 0 {
		y = A
		o = o + z
		goto l
	}
	f = A
	goto b
h:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
	goto a
}
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, h, c, f, d, l, e, n, i, o, p, q, r, j int32
	_ = q
	g = 0
	k = m.G0
	h = 16
	c = k - h
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	d = Fn2969(m, f+h, 8515694, l1|65536, c+12, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	j = -1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3741
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3742
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3743
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	p = o | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(p)
	m.StepsLeft = b - 1
	q = Fn2933(m, d, i, e, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = g
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn6853(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, d, g, k, h, l int32
	c = *(*int32)(unsafe.Add(a, _consts[192]))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	f = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[192])) = 0
c:
	d = *(*int32)(unsafe.Add(a, _consts[193]))
	if d == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, _consts[193])) = 0
e:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
g:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn6864(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, x, y, z, A, d, B, C int32
	_ = h
	e = 0
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[194])) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(b, _consts[195])))
	if g == e {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[196])) = 2705
	*(*int32)(unsafe.Add(b, _consts[151])) = 2704
	*(*int32)(unsafe.Add(b, _consts[197])) = 2706
	m.StepsLeft = a - 1
	h = Fn2804(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5327(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2954(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn177(m, 0, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn688(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6853(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn170(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[198])))
	m.StepsLeft = a - 1
	Fn5433(m, q, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2717(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5296(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	c = *(*int32)(unsafe.Add(b, _consts[199]))
	if c == u {
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(b, _consts[199])) = v
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = 0
	*(*uint8)(unsafe.Add(b, _consts[195])) = uint8(x)
	y = *(*int32)(unsafe.Add(b, _consts[200]))
	m.StepsLeft = a - 1
	Fn7239(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2496(m, 11257032)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	d = *(*int32)(unsafe.Add(b, _consts[201]))
	if d == A {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
	B = 0
	*(*int32)(unsafe.Add(b, _consts[201])) = B
d:
	m.StepsLeft = a - 1
	Fn383(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, d, e, g, h, i, j, k, l, s, t, u, n, o int32
	var p, v, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch r {
	case 0:
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	}
b:
	n = -1
	if l5 == 8 {
		f = n
		goto c
	}
	o = 16
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + o
	if l5 == o {
		goto g
	}
	p = 1
h:
	m.StepsLeft = a - 1
	Fn6840(m, 0, p, 8565179, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	f = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = l1
	f = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if u != 1718383203 {
		goto b
	}
	goto a
d:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+16)))
	if s == 26220 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l1+16))))
	if t == 29551 {
		goto a
	}
	goto b
f:
	d = l1 + 16
	e = 8499902
	g = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h != i {
		goto k
	}
	j = 1
	k = g + -1
	if k != 0 {
		d = d + j
		e = e + j
		g = k
		goto j
	}
	l = 0
l:
	if l != 0 {
		goto b
	}
	goto a
k:
	l = h - i
	goto l
g:
	p = 2
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn7004(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, p, h, f, q, g, i, j, k, e, c, r, s, l int32
	var n int64
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = a - 1
	p = Fn6948(m, d+12, d+8)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != 0 {
		goto e
	}
	l = 28034720
f:
	*(*int32)(unsafe.Add(b, _consts[12])) = l
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn6976(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = h + 1
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	g = Fn7236(m, q)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	i = 4
	if f != 0 {
		goto g
	}
	e = 0
d:
	m.StepsLeft = a - 1
	c = Fn7236(m, e)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+-4))))
	if r&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a - 1
	Fn6976(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = a - 1
	s = Fn6947(m, c, g)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		l = c
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	n = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(i)
	j = base.I32_wrap_i64(n)
	if uint32(i|f) < 65536 {
		e = j
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		goto i
	}
	k = j
j:
	e = k
	goto d
i:
	k = -1
	goto j
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, e, f, g, h, d, i int32
	j = m.G0
	b = j - 32
	m.G0 = b
	if l1 == 2147483647 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 50
a:
	i = -1
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
b:
	if l2 != 3 {
		goto d
	}
	m.StepsLeft = c - 1
	k = Fn6952(m, l0, b)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		goto e
	}
	f = 8
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = f
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[94])) = 50
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = 4
	if uint32(g) < uint32(h) {
		goto h
	}
	d = h
i:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, l3, b+28, d)
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	i = 0
	goto c
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 254 <= uint32((e+-7)&255) {
		goto g
	}
	f = 57
	goto f
h:
	d = g
	goto i
}
func Fn7042(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, f, F, g, G, H, h, I, d, u, J, v, K, L, N, w int32
	var x, O, y, P, l, Q, c, n, o, ac, ad, z, p, R, i, j int32
	var A, S, B, e, C, k, T, U, V, W, q, r, X, Y, ae, Z int32
	var af, s, D, aa, ab, t int32
	if l0&3 == 0 {
		d = l0
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if E != 0 {
		goto h
	}
	n = l0
e:
	if n == l0 {
		goto i
	}
	o = n - l0
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	if ac == 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(b, _consts[94])) = 28
	m.StepsLeft = a
	return -1
j:
	ad = *(*int32)(unsafe.Add(b, _consts[12]))
	if ad != -1 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7004(m)
	b = m.M
	a = m.StepsLeft
k:
	z = 0
	p = *(*int32)(unsafe.Add(b, _consts[12]))
	if p == z {
		t = z
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(p)))
	if R == 0 {
		t = z
		goto c
	}
	i = p
	j = R
	A = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto m
	}
	Z = 0
n:
	if Z != 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(j+o))))
	if af != 61 {
		goto f
	}
	s = i
o:
	D = A + 4
	aa = *(*int32)(unsafe.Add(b, uint32(D)))
	if aa != 0 {
		i = s
		j = aa
		A = D
		goto l
	}
	ab = 0
	if D == s {
		t = ab
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(s))) = 0
	t = ab
c:
	m.StepsLeft = a
	return t
a:
	n = c
	goto e
b:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	J = -2139062144
	if (16843008-u|u)&J != J {
		y = d
		goto g
	}
	v = d
	K = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K ^ 1027423549
	N = -2139062144
	if (16843008-L|L)&N != N {
		y = v
		goto g
	}
	w = v + 4
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	O = -2139062144
	if (16843008-x|x)&O == O {
		v = w
		K = x
		goto p
	}
	y = w
g:
	P = y + -1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = P + 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		c = l
		goto a
	}
	if Q != 61 {
		P = l
		goto q
	}
	c = l
	goto a
r:
	f = l0 + 1
	if f&3 != 0 {
		goto s
	}
	d = f
	goto b
h:
	if E != 61 {
		goto r
	}
	n = l0
	goto e
s:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if F == 0 {
		c = f
		goto a
	}
	if F == 61 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G == 0 {
		c = g
		goto a
	}
	if G == 61 {
		c = g
		goto a
	}
	H = 3
	h = l0 + H
	if h&H == 0 {
		d = h
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		c = h
		goto a
	}
	if I == 61 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
f:
	if A == i {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = j
t:
	s = i + 4
	goto o
m:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if S != 0 {
		goto u
	}
	X = j
	Y = 0
v:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - ae
	goto n
u:
	B = l0 + 1
	e = j
	C = o + -1
	k = S
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if k&255 != T {
		q = e
		r = k
		goto d
	}
	if T == 0 {
		q = e
		r = k
		goto d
	}
	if C == 0 {
		q = e
		r = k
		goto d
	}
	U = 1
	V = e + U
	W = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if W != 0 {
		B = B + U
		e = V
		C = C + -1
		k = W
		goto w
	}
	q = V
	r = 0
d:
	X = q
	Y = r & 255
	goto v
}
func Fn7064(m *base.Module, l0 int32) int64 {
	b := m.M
	var S, f, g, j, y, h, z, k, c, l, n, A, B, C, o, D int32
	var a, T, E, d, e, p, q, F, G, H, I, r, J, K, s, t int32
	var u, U, v, L, N, V int32
	var O, i, w, P, Q, x, R, W, X, Y int64
	S = m.G0
	f = S - 16
	m.G0 = f
	O = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(g) < 12 {
		i = O
		k = g
		goto e
	}
	j = 12
	y = base.I32_div_s(g, j)
	h = g - y*j
	if h < 0 {
		goto f
	}
	z = h
g:
	i = base.I64_extend_i32_s(y+h>>31) + O
	k = z
e:
	c = f + 12
	if 136 < uint64(i+-2) {
		goto h
	}
	l = base.I32_wrap_i64(i)
	n = (l + -68) >> 2
	if l&3 != 0 {
		goto i
	}
	A = n + -1
	if c == 0 {
		o = A
		goto a
	}
	B = A
	C = 1
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	o = B
a:
	R = base.I64_extend_i32_s(l*31536000 + o*86400 + 2087447296)
k:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	v = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[202])))
	if U != 0 {
		goto l
	}
	L = v
m:
	if 1 < k {
		goto n
	}
	N = v
o:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Y + (R + base.I64_extend_i32_s(N) + base.I64_extend_i32_s(V+-1)*86400 + W*3600 + X*60)
f:
	z = h + j
	goto g
h:
	w = i + -100
	P = 400
	Q = base.I64_div_s(w, P)
	x = w - Q*P
	D = base.I32_wrap_i64(x)
	if x < 0 {
		goto p
	}
	a = D
q:
	if a != 0 {
		goto r
	}
	p = 1
	q = 0
s:
	F = 0
	if c != 0 {
		r = p
		J = q
		K = F
		goto b
	}
	s = p
	t = q
	u = F
c:
	R = w*31536000 + base.I64_extend_i32_s(u+(t*24+(base.I32_wrap_i64(x>>63)+base.I32_wrap_i64(Q))*97)-s)*86400 + 946771200
	goto k
i:
	if c == 0 {
		o = n
		goto a
	}
	B = n
	C = 0
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = r
	t = J
	u = K
	goto c
t:
	G = int32(uint32(d) >> 2)
	H = 0
	I = base.B2i32(d&3 == H)
	if c == H {
		s = I
		t = e
		u = G
		goto c
	}
	r = I
	J = e
	K = G
	goto b
r:
	if a < 200 {
		goto u
	}
	if uint32(a) < 300 {
		goto v
	}
	d = a + -300
	e = 3
d:
	if d != 0 {
		goto t
	}
	p = 0
	q = e
	goto s
p:
	a = D + 400
	goto q
u:
	T = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	E = a
x:
	d = E
	e = T
	goto d
v:
	d = a + -200
	e = 2
	goto d
w:
	E = a + -100
	goto x
l:
	L = v + 86400
	goto m
n:
	N = L
	goto o
}
func Fn7131(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var d, c, e, a, b, f, g, h, i float64
	var j int64
	if l2&2147483648 != 0 {
		j = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(j)
		e = base.F64_mul(c, l0)
		a = base.F64_add(e, c)
		if base.F64_lt(base.F64_abs(a), float64(1)) == 0 {
			i = a
		} else {
			if base.F64_lt(a, float64(0)) != 0 {
				b = float64(-1)
			} else {
				b = float64(1)
			}
			f = base.F64_add(a, b)
			g = base.F64_sub(base.F64_add(f, base.F64_add(base.F64_add(e, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, f)))), b)
			if base.F64_eq(g, float64(0)) != 0 {
				h = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
			} else {
				h = g
			}
			i = h
		}
		return base.F64_mul(i, float64(2.2250738585072014e-308))
	}
	d = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(d, l0), d), float64(5.486124068793689e+303))
}
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, e, k, l, c, n, g, o, h, f, q, r, s, i, t int32
	var u, p int32
	j = *(*int32)(unsafe.Add(b, uint32(l3)+60))
	*(*int32)(unsafe.Add(b, uint32(l3)+60)) = j + -1 | j
	d = l2 * l1
	e = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if e != k {
		goto c
	}
	n = l0
	g = d
d:
	if l1 != 0 {
		goto e
	}
	o = 0
f:
	if g == 0 {
		goto a
	}
	h = n
	f = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn7153(m, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	m.StepsLeft = a - 1
	i = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l3, h, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i != 0 {
		goto i
	}
h:
	u = base.I32_div_u_s(d-f, l1)
	m.StepsLeft = a
	return u
c:
	l = k - e
	if uint32(l) < uint32(d) {
		goto j
	}
	c = d
k:
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, l0, e, c)
l:
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = e + c
	n = l0 + c
	g = d - c
	goto d
j:
	c = l
	goto k
e:
	o = l2
	goto f
a:
	m.StepsLeft = a
	return o
i:
	p = f - i
	if p != 0 {
		h = h + i
		f = p
		goto g
	}
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g int64
	var e, h, i, j, f, k, l, n, o, p, q, r int32
	_ = l
	if !(uint32(l2) < 3) {
		*(*int32)(unsafe.Add(a, _consts[94])) = 28
		m.StepsLeft = b
		return -1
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
		goto c
	}
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		m.StepsLeft = b
		return -1
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	g = m.T0[p].(func(*base.Module, int32, int64, int32) int64)(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if 0 <= g {
		goto d
	}
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r & -17
	m.StepsLeft = b
	return 0
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn7221(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var v, e, w, f, x, k, g, y, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, z, d int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if v != 0 {
		goto c
	}
	m.StepsLeft = a
	return l0 - l0
b:
	m.StepsLeft = a
	return d - l0
a:
	l = b + -5
	n = b + -4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto d
	}
	s = p
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if z != 0 {
		s = u
		j = j + t
		goto e
	}
	d = u
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if w == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if x == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if y == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
	goto a
}
